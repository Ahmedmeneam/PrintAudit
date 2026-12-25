package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type FolderEntry struct {
	Path string
	Size int64
	Dir  bool `json:",omitempty"`
}

type Event struct {
	ID, Device, Kind, Path, OldPath, Source, Certainty, Prev, Hash string
	Time, Received                                                 int64
	SourceHost                                                     string        `json:",omitempty"`
	TF                                                             string        `json:",omitempty"` // agent only: preview cache file of a deleted file
	Thumb                                                          string        `json:",omitempty"` // agent to manager: base64 JPEG, never stored in the event
	HasThumb                                                       bool          `json:",omitempty"`
	Contents                                                       []FolderEntry `json:",omitempty"`
	ContentsCount                                                  int           `json:",omitempty"`
	Folder                                                         bool          `json:",omitempty"`
	PreviewKey                                                     string        `json:",omitempty"`
	SourceAgent                                                    string        `json:",omitempty"`
	fid                                                            string
}

const version = "1.6.10"

var errRepair = errors.New("needs re-pairing")

func dataDir(role string) string {
	base := os.Getenv("ProgramData")
	if base == "" {
		base = os.TempDir()
	}
	d := filepath.Join(base, "PrintAudit", role)
	os.MkdirAll(d, 0700)
	return d
}
func load(p string, v any) error {
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
func save(p string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(p+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync() // a power cut must not lose the waiting queue
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}
func token(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ps runs a PowerShell script; values go in environment variables, never in the script text.
func ps(script string, env ...string) error {
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", "$ErrorActionPreference='Stop';"+script)
	hide(c)
	c.Env = append(os.Environ(), env...)
	out, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, out)
	}
	return nil
}

// writeRetry replaces a file that may still be locked for a moment by a process that was just stopped.
func writeRetry(p string, b []byte) (err error) {
	for i := 0; i < 10; i++ {
		if err = os.WriteFile(p, b, 0700); err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return err
}

// install copies the exe to ProgramData and starts it as a scheduled task.
func install(role, principal string) error {
	src, err := os.Executable()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	dir := dataDir(role)
	// an older copy may still be running from this folder: stop it first
	ps(`Stop-ScheduledTask -TaskName ('PrintAudit-'+$env:PA_ROLE) -ErrorAction SilentlyContinue
Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.Path -and $_.Path.StartsWith($env:PA_DIR, [StringComparison]::OrdinalIgnoreCase) } | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep 1`, "PA_DIR="+dir, "PA_ROLE="+role)
	exe := filepath.Join(dir, "printaudit.exe")
	if err = writeRetry(exe, b); err != nil {
		return err
	}
	if w, err := os.ReadFile(filepath.Join(filepath.Dir(src), "printauditw.exe")); err == nil { // windowed build: no console flash
		exe = filepath.Join(dir, "printauditw.exe")
		if err = writeRetry(exe, w); err != nil {
			return err
		}
	}
	return ps(`icacls $env:PA_DIR /inheritance:r /grant '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' | Out-Null
$a=New-ScheduledTaskAction -Execute $env:PA_EXE -Argument ($env:PA_ROLE+' run')
$s=New-ScheduledTaskSettingsSet -ExecutionTimeLimit 0 -RestartCount 999 -RestartInterval (New-TimeSpan -Minutes 1) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
`+principal+`
Register-ScheduledTask -TaskName ('PrintAudit-'+$env:PA_ROLE) -Action $a -Trigger $t -Principal $p -Settings $s -Force | Out-Null
Start-ScheduledTask -TaskName ('PrintAudit-'+$env:PA_ROLE)`, "PA_DIR="+dataDir(role), "PA_EXE="+exe, "PA_ROLE="+role)
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage: printaudit manager install|uninstall   (set PA_PASSWORD first)\n       printaudit agent install -folder F -server URL -code 123456 | uninstall")
		return
	}
	var err error
	switch os.Args[1] {
	case "version":
		fmt.Println(version)
		return
	case "manager":
		err = manager(os.Args[2])
	case "agent":
		err = agent(os.Args[2], os.Args[3:])
	default:
		err = fmt.Errorf("unknown role")
	}
	if errors.Is(err, errRepair) {
		fmt.Println("NEEDS_REPAIR: this device was paired by an old version. Remove it in the manager and add it again.")
		os.Exit(2)
	}
	if err != nil {
		fmt.Println("ERROR:", err)
		os.Exit(1)
	}
}
