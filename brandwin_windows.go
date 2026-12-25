//go:build windows

package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// Best effort: apply the selected icon to the dedicated app-mode browser window. Never touch other browser processes.
func launchBrandWindow(pid int, profile string) {
	u := syscall.NewLazyDLL("user32.dll")
	enum := u.NewProc("EnumWindows")
	getpid := u.NewProc("GetWindowThreadProcessId")
	visible := u.NewProc("IsWindowVisible")
	load := u.NewProc("LoadImageW")
	send := u.NewProc("SendMessageTimeoutW")
	destroy := u.NewProc("DestroyIcon")
	client := &http.Client{Timeout: 2 * time.Second}
	var last []byte
	var large, small uintptr
	// Launcher remains alive while its dedicated browser process is active, refreshing on logo changes.
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("OpenProcess")
	wait := syscall.NewLazyDLL("kernel32.dll").NewProc("WaitForSingleObject")
	closeh := syscall.NewLazyDLL("kernel32.dll").NewProc("CloseHandle")
	ph, _, _ := proc.Call(0x100000, 0, uintptr(pid))
	if ph == 0 {
		return
	}
	defer closeh.Call(ph)
	cb := syscall.NewCallback(func(hwnd, lp uintptr) uintptr {
		var p uint32
		getpid.Call(hwnd, uintptr(unsafe.Pointer(&p)))
		v, _, _ := visible.Call(hwnd)
		if p == uint32(pid) && v != 0 {
			var result uintptr
			send.Call(hwnd, 0x80, 0, small, 2, 100, uintptr(unsafe.Pointer(&result)))
			send.Call(hwnd, 0x80, 1, large, 2, 100, uintptr(unsafe.Pointer(&result)))
		}
		return 1
	})
	for {
		state, _, _ := wait.Call(ph, 0)
		if state != 258 {
			break
		}
		r, e := client.Get("http://localhost:8081/icon-192.png")
		if e == nil {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 2<<20))
			r.Body.Close()
			if r.StatusCode == 200 && len(b) > 8 && string(b) != string(last) {
				p := filepath.Join(profile, "brand.ico")
				if os.WriteFile(p, iconICO(b), 0600) == nil {
					n, _ := syscall.UTF16PtrFromString(p)
					l, _, _ := load.Call(0, uintptr(unsafe.Pointer(n)), 1, 48, 48, 0x10)
					sm, _, _ := load.Call(0, uintptr(unsafe.Pointer(n)), 1, 16, 16, 0x10)
					if l != 0 && sm != 0 {
						oldL, oldS := large, small
						large, small = l, sm
						last = b
						enum.Call(cb, 0)
						if oldL != 0 {
							destroy.Call(oldL)
						}
						if oldS != 0 {
							destroy.Call(oldS)
						}
					} else {
						if l != 0 {
							destroy.Call(l)
						}
						if sm != 0 {
							destroy.Call(sm)
						}
					}
				}
			}
		}
		if large != 0 {
			enum.Call(cb, 0)
		}
		time.Sleep(3 * time.Second)
	}
	if large != 0 {
		destroy.Call(large)
	}
	if small != 0 {
		destroy.Call(small)
	}
}
