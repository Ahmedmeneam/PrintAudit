package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

type agentCfg struct{ DeviceID, Folder, Server, Token, Pin string }

// what the agent watches: writes, creations and deletions only (reads would flood the log)
const sacl = `$sid=New-Object Security.Principal.SecurityIdentifier 'S-1-1-0'
$r=New-Object Security.AccessControl.FileSystemAuditRule($sid,'CreateFiles,CreateDirectories,Delete,DeleteSubdirectoriesAndFiles','ContainerInherit,ObjectInherit','None','Success,Failure')
$d=Get-Item -LiteralPath $env:PA_FOLDER
$acl=$d.GetAccessControl('Audit')
`
const applyAudit = `foreach($i in '921D','9223','9215'){ auditpol /set /subcategory:"{0CCE$i-69AE-11D9-BED3-505054503030}" /success:enable /failure:enable | Out-Null; if($LASTEXITCODE){throw 'auditpol failed'} }
wevtutil sl Security /ms:209715200
` + sacl + `$acl.AddAuditRule($r); $d.SetAccessControl($acl)`

const agentPrincipal = `$t=New-ScheduledTaskTrigger -AtStartup
$p=New-ScheduledTaskPrincipal -UserId 'S-1-5-18' -LogonType ServiceAccount -RunLevel Highest`

func agent(cmd string, args []string) error {
	dir := dataDir("agent")
	cfgPath := filepath.Join(dir, "config.json")
	backup := filepath.Join(dir, "auditpol.csv")
	var c agentCfg
	switch cmd {
	case "install":
		f := flag.NewFlagSet("install", flag.ContinueOnError)
		code := f.String("code", "", "")
		f.StringVar(&c.Folder, "folder", "", "")
		f.StringVar(&c.Server, "server", "", "")
		if err := f.Parse(args); err != nil {
			return err
		}
		i, err := os.Stat(c.Folder)
		if err != nil || !i.IsDir() || c.Server == "" || *code == "" {
			return fmt.Errorf("need -server, -code (from the manager's Devices page) and an existing -folder")
		}
		c.Server = strings.TrimRight(c.Server, "/")
		if !strings.HasPrefix(c.Server, "http") {
			c.Server = "https://" + c.Server
		}
		c.Folder = filepath.Clean(c.Folder)
		if _, err = os.Stat(cfgPath); err == nil {
			return fmt.Errorf("already installed, run: agent uninstall")
		}
		if err = pair(&c, *code); err != nil {
			return err
		}
		if err = save(cfgPath, c); err != nil {
			return err
		}
		if err = ps(`auditpol /backup /file:$env:PA_BACKUP | Out-Null
`+applyAudit, "PA_FOLDER="+c.Folder, "PA_BACKUP="+backup); err != nil {
			return err
		}
		return install("agent", agentPrincipal)
	case "upgrade": // a newer program over an existing install: keep pairing, records and queue
		if err := load(cfgPath, &c); err != nil {
			return err
		}
		if c.Pin == "" {
			install("agent", agentPrincipal) // still update the files
			return errRepair
		}
		if err := ps(applyAudit, "PA_FOLDER="+c.Folder); err != nil {
			return err
		}
		return install("agent", agentPrincipal)
	case "uninstall":
		if err := load(cfgPath, &c); err != nil {
			return err
		}
		if err := ps(`Stop-ScheduledTask PrintAudit-agent -ErrorAction SilentlyContinue
Unregister-ScheduledTask PrintAudit-agent -Confirm:$false -ErrorAction SilentlyContinue
`+sacl+`$acl.RemoveAuditRuleSpecific($r); $d.SetAccessControl($acl)
auditpol /restore /file:$env:PA_BACKUP | Out-Null`, "PA_FOLDER="+c.Folder, "PA_BACKUP="+backup); err != nil {
			return err
		}
		os.Remove(filepath.Join(dir, "snapshot.json"))
		os.Remove(filepath.Join(dir, "queue.json"))
		os.RemoveAll(filepath.Join(dir, "thumbs"))
		return os.Remove(cfgPath)
	case "run":
		if err := load(cfgPath, &c); err != nil {
			return err
		}
		runAgent(c, dir)
	}
	return nil
}

func runAgent(c agentCfg, dir string) {
	snapPath, qPath := filepath.Join(dir, "snapshot.json"), filepath.Join(dir, "queue.json")
	var base, prev Snap
	var queue []Event
	load(qPath, &queue)
	if load(snapPath, &base) != nil {
		for base == nil {
			if s, err := scan(c.Folder, nil); err == nil {
				base = s
				save(snapPath, base)
			} else {
				time.Sleep(10 * time.Second)
			}
		}
	}
	for p, m := range base { // forget working files recorded by older versions, without reporting them deleted
		if !m.Dir && noise(filepath.Base(p)) {
			delete(base, p)
		}
	}
	prev = base
	au := newAudit(c.Folder)
	client := pinned(c.Pin, nil)
	th := startThumbs(dir)
	var old []thumbJob // a private copy: the loop below changes base while this runs
	for p, m := range base {
		if !m.Dir {
			old = append(old, thumbJob{p, m.ID, false})
		}
	}
	go func() { // existing files get their preview slowly, in the background
		for _, j := range old {
			th.addSlow(j)
			time.Sleep(300 * time.Millisecond)
		}
	}()
	var nextTry time.Time
	var fails, acks int
	wasDown := true
	time.Sleep(time.Duration(rand.Intn(5000)) * time.Millisecond)
	for n := 0; ; n++ {
		time.Sleep(time.Second)
		if n%3 == 0 { // look at the folder every 3 seconds
			if cur, err := scan(c.Folder, prev); err == nil {
				ev := diff(base, prev, cur)
				prev = cur
				if len(ev) > 0 || n%30 == 0 {
					au.read()
					ev = append(ev, au.denied()...)
				}
				for i := range ev {
					e := &ev[i]
					e.ID, e.Device, e.Time = token(12), c.DeviceID, time.Now().Unix()
					if e.Source == "" {
						e.Source, e.SourceHost, e.Certainty = au.source(e.Path, e.OldPath)
					}
					if e.Kind == "delete" && e.fid != "" {
						if _, err := os.Stat(th.file(e.fid)); err == nil {
							e.TF = e.fid
						}
					} else if e.Kind != "denied" && e.Kind != "tamper" {
						if st, err := os.Stat(e.Path); err == nil && !st.IsDir() && e.fid != "" {
							e.TF = e.fid
							th.add(e.Path, e.fid, e.Kind == "create" || e.Kind == "modify")
						}
					}
				}
				if len(ev) > 0 {
					queue = append(queue, ev...)
					if save(qPath, queue) == nil {
						save(snapPath, base)
					}
				}
			}
			if n > 0 && n%3600 == 0 { // hourly: put auditing back if someone switched it off, tidy previews
				ps(applyAudit, "PA_FOLDER="+c.Folder)
				live := map[string]bool{}
				for _, m := range base {
					live[m.ID] = true
				}
				th.prune(live, queue)
			}
		}
		if (len(queue) > 0 || n%30 == 0) && time.Now().After(nextTry) { // empty batch = heartbeat
			k := 0 // oldest first; a brand new event waits a few seconds for its picture
			for k < min(len(queue), 50) && th.ready(queue[k], time.Now().Unix()) {
				k++
			}
			if k == 0 && len(queue) > 0 && n%30 != 0 {
				continue
			}
			if wasDown { // after an outage, stagger so 15 devices do not flood the manager together
				nextTry, wasDown = time.Now().Add(time.Duration(rand.Intn(10000))*time.Millisecond), false
				continue // waiting must not stop the folder from being watched
			}
			batch := queue[:k] // small steady batches
			out := make([]Event, len(batch))
			for i, e := range batch {
				out[i] = e
				if e.TF != "" {
					if b, err := os.ReadFile(th.file(e.TF)); err == nil && len(b) <= 150000 {
						out[i].Thumb = base64.StdEncoding.EncodeToString(b)
					}
				}
			}
			b, _ := json.Marshal(out)
			req, err := http.NewRequest("POST", c.Server+"/api/events", bytes.NewReader(b))
			if err != nil {
				continue
			}
			req.Header.Set("Authorization", "Bearer "+c.Token)
			req.Header.Set("X-Device", c.DeviceID)
			status, retry := 0, 0
			var reply struct {
				Preview bool
				MaxMB   int
			}
			if res, err := client.Do(req); err == nil {
				status = res.StatusCode
				retry, _ = strconv.Atoi(res.Header.Get("Retry-After"))
				if status == 200 && json.NewDecoder(res.Body).Decode(&reply) == nil {
					th.on.Store(reply.Preview)
					if reply.MaxMB > 0 {
						th.maxMB.Store(int64(reply.MaxMB))
					}
				}
				res.Body.Close()
			}
			switch {
			case status == 200:
				for _, e := range batch {
					if e.TF != "" && e.Kind == "delete" {
						os.Remove(th.file(e.TF))
					}
				}
				queue, fails = queue[len(batch):], 0
				if acks++; len(queue) == 0 || acks%10 == 0 { // a crash only means a re-send, which the manager ignores
					save(qPath, queue)
				}
				if len(queue) > 0 {
					nextTry = time.Now().Add(time.Second) // pace: never a flood
				}
			case status == 429: // manager busy: do what it asks
				nextTry = time.Now().Add(time.Duration(max2(retry, 2)) * time.Second)
			default:
				wasDown, fails = true, min(fails+1, 3)
				wait := time.Duration(3<<fails) * time.Second
				nextTry = time.Now().Add(wait + time.Duration(rand.Int63n(int64(wait)/2+1)))
			}
		}
	}
}

// pinned returns a client that only talks to a manager whose certificate fingerprint starts with pin.
func pinned(pin string, got *string) *http.Client {
	tc := &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12,
		VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
			h := sha256.Sum256(raw[0])
			fp := hex.EncodeToString(h[:])
			if pin == "" || !strings.HasPrefix(fp, strings.ToLower(pin)) {
				return errors.New("manager certificate does not match the pairing code")
			}
			if got != nil {
				*got = fp
			}
			return nil
		}}
	return &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{TLSClientConfig: tc, DialContext: (&net.Dialer{Timeout: 4 * time.Second}).DialContext}}
}

// pair exchanges the manager's one-time code (123456-ABCDEF123456: digits + certificate pin) for this device's token.
func pair(c *agentCfg, code string) error {
	code = strings.ToLower(strings.NewReplacer(" ", "", "_", "").Replace(code))
	digits, pin, _ := strings.Cut(code, "-")
	pin = strings.ReplaceAll(pin, "-", "")
	if len(digits) != 6 || len(pin) < 12 {
		return fmt.Errorf("the code looks like 123456-9F3A1C0B77D2, copy it exactly from the manager")
	}
	var fp string
	b, _ := json.Marshal(map[string]string{"code": digits})
	res, err := pinned(pin, &fp).Post(c.Server+"/api/pair", "application/json", bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("cannot reach a manager that matches this code at %s: %v", c.Server, err)
	}
	defer res.Body.Close()
	var r struct{ ID, Token, Name string }
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&r) != nil || r.Token == "" {
		return fmt.Errorf("pairing refused (wrong or expired code, or too many attempts)")
	}
	c.DeviceID, c.Token, c.Pin = r.ID, r.Token, fp
	fmt.Println("Paired as:", r.Name)
	return nil
}

// ---- who did it: Windows audit log (Security) joined with network logons ----

type record struct {
	at                      time.Time
	path, source, host, key string
	mask                    uint32
	failed                  bool
}
type logon struct{ ip, host string }
type audit struct {
	folder string
	logons map[string]logon // logon id -> where it came from
	recs   []record
	seen   map[string]bool
	first  bool
	tamper []Event
	names  map[string]string
}

func newAudit(f string) *audit {
	return &audit{folder: strings.ToLower(f), logons: map[string]logon{}, seen: map[string]bool{}, first: true, names: map[string]string{}}
}

func decode(b []byte) string {
	if len(b) > 1 && (b[0] == 0xff && b[1] == 0xfe || b[1] == 0) {
		u := make([]uint16, len(b)/2)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(b[2*i:])
		}
		return strings.TrimPrefix(string(utf16.Decode(u)), "\ufeff")
	}
	return string(b)
}

type xev struct {
	System struct {
		EventID  int
		Keywords string
		Record   string `xml:"EventRecordID"`
		Created  struct {
			At string `xml:"SystemTime,attr"`
		} `xml:"TimeCreated"`
	}
	Data []struct {
		Name  string `xml:"Name,attr"`
		Value string `xml:",chardata"`
	} `xml:"EventData>Data"`
}

func query(q string) []xev {
	cmd := exec.Command("wevtutil", "qe", "Security", "/q:"+q, "/f:xml", "/uni:true")
	hide(cmd)
	out, err := cmd.Output()
	if err != nil {
		fmt.Println("wevtutil:", err)
		return nil
	}
	var r struct {
		E []xev `xml:"Event"`
	}
	xml.Unmarshal([]byte("<r>"+decode(out)+"</r>"), &r)
	return r.E
}

func (a *audit) read() {
	window := "120000"
	if a.first {
		window, a.first = "86400000", false
	}
	logons := "*[System[EventID=4624 and TimeCreated[timediff(@SystemTime)<=" + window + "]]] and *[EventData[Data[@Name='LogonType']='3']]"
	files := "*[System[(EventID=4663 or EventID=4656) and TimeCreated[timediff(@SystemTime)<=120000]]]"
	all := append(query(logons), query(files)...)
	for _, x := range all {
		d := map[string]string{}
		for _, v := range x.Data {
			d[v.Name] = v.Value
		}
		if x.System.EventID == 4624 {
			ws := strings.TrimSpace(d["WorkstationName"])
			if ws == "-" {
				ws = ""
			}
			a.logons[d["TargetLogonId"]] = logon{strings.TrimSpace(d["IpAddress"]), ws}
			continue
		}
		p, r := d["ObjectName"], x.System.Record
		if a.seen[r] || !strings.HasPrefix(strings.ToLower(p), a.folder) {
			continue
		}
		a.seen[r] = true
		failed := strings.HasPrefix(x.System.Keywords, "0x801") // audit failure
		if x.System.EventID == 4656 && !failed {
			continue
		}
		src, host := "", ""
		if l, ok := a.logons[d["SubjectLogonId"]]; ok && l.ip != "" && l.ip != "-" {
			src, host = l.ip, l.host
			if src == "::1" || src == "127.0.0.1" {
				src = "Local"
			}
		} else if d["ProcessId"] != "0x4" && d["ProcessName"] != "" { // not the SMB server: someone at this very computer
			src = "Local"
		}
		var m uint32
		fmt.Sscanf(d["AccessMask"], "0x%x", &m)
		at, _ := time.Parse(time.RFC3339Nano, x.System.Created.At)
		a.recs = append(a.recs, record{at, p, src, host, p + src, m, failed})
	}
	for _, x := range query("*[System[EventID=1102 and TimeCreated[timediff(@SystemTime)<=120000]]]") {
		if !a.seen["t"+x.System.Record] {
			a.seen["t"+x.System.Record] = true
			a.tamper = append(a.tamper, Event{Kind: "tamper", Path: "Security log cleared", Certainty: "Verified"})
		}
	}
	for len(a.recs) > 0 && time.Since(a.recs[0].at) > 5*time.Minute {
		a.recs = a.recs[1:]
	}
}

func (a *audit) hostOf(ip string) string {
	if ip == "" || ip == "Local" {
		h, _ := os.Hostname()
		return h
	}
	if h, ok := a.names[ip]; ok {
		return h
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	h := ""
	if n, err := net.DefaultResolver.LookupAddr(ctx, ip); err == nil && len(n) > 0 {
		h = strings.TrimSuffix(n[0], ".")
	}
	a.names[ip] = h
	return h
}

// source names the computer behind a change. Verified: the audit log names the very file.
// Inferred: it names its folder, or only one computer was active there at that moment. Otherwise Unknown, never a guess.
func (a *audit) source(paths ...string) (ip, host, certainty string) {
	pick := func(match func(record) bool) map[string]record {
		m := map[string]record{}
		for _, r := range a.recs {
			if !r.failed && r.source != "" && time.Since(r.at) < 2*time.Minute && match(r) {
				m[r.source] = r
			}
		}
		return m
	}
	same := func(x, y string) bool { return x != "" && strings.EqualFold(x, y) }
	done := func(m map[string]record, c string) (string, string, string) {
		for _, r := range m {
			h := r.host
			if h == "" {
				h = a.hostOf(r.source)
			}
			return r.source, h, c
		}
		return "", "", "Unknown"
	}
	if m := pick(func(r record) bool {
		for _, p := range paths {
			if same(r.path, p) {
				return true
			}
		}
		return false
	}); len(m) == 1 {
		return done(m, "Verified")
	} else if len(m) > 1 {
		return "", "", "Unknown"
	}
	if m := pick(func(r record) bool { // the folder holding the file was opened for delete/write at that moment
		for _, p := range paths {
			if p != "" && same(r.path, parentOf(p)) {
				return true
			}
		}
		return false
	}); len(m) == 1 {
		return done(m, "Inferred")
	}
	if m := pick(func(r record) bool { return time.Since(r.at) < 20*time.Second }); len(m) == 1 {
		return done(m, "Inferred")
	}
	return "", "", "Unknown"
}

var reported = map[string]time.Time{}

func (a *audit) denied() (ev []Event) {
	ev, a.tamper = a.tamper, nil
	for _, r := range a.recs {
		if r.failed && r.mask&0x10040 != 0 && !noise(filepath.Base(r.path)) && time.Since(reported[r.key]) > time.Minute {
			reported[r.key] = time.Now()
			c, h := "Verified", r.host
			if r.source == "" {
				c = "Unknown"
			} else if h == "" {
				h = a.hostOf(r.source)
			}
			ev = append(ev, Event{Kind: "denied", Path: r.path, Source: r.source, SourceHost: h, Certainty: c})
		}
	}
	return
}

// parentOf is the containing folder, for Windows paths with either kind of slash.
func parentOf(p string) string {
	if i := strings.LastIndexAny(p, `\/`); i > 0 {
		return p[:i]
	}
	return ""
}
