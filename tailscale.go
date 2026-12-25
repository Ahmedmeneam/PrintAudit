package main

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var tsCache struct {
	sync.Mutex
	ip   string
	last time.Time
	busy bool
}

func tailscaleIP() string {
	tsCache.Lock()
	defer tsCache.Unlock()
	if !tsCache.busy && time.Since(tsCache.last) > 10*time.Second {
		tsCache.busy = true
		go func() {
			ip := detectTailscale()
			tsCache.Lock()
			tsCache.ip = ip
			tsCache.last = time.Now()
			tsCache.busy = false
			tsCache.Unlock()
		}()
	}
	return tsCache.ip
}
func detectTailscale() string {
	candidates := []string{}
	if p, e := exec.LookPath("tailscale"); e == nil {
		candidates = append(candidates, p)
	}
	for _, k := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		if b := os.Getenv(k); b != "" {
			candidates = append(candidates, filepath.Join(b, "Tailscale", "tailscale.exe"))
		}
	}
	for _, p := range candidates {
		if _, e := os.Stat(p); e != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		c := exec.CommandContext(ctx, p, "status", "--json")
		hide(c)
		b, e := c.Output()
		cancel()
		if e != nil {
			continue
		}
		var v struct {
			BackendState string
			TailscaleIPs []string
		}
		if json.Unmarshal(b, &v) != nil {
			continue
		}
		if v.BackendState != "Running" {
			return ""
		}
		for _, a := range v.TailscaleIPs {
			if validTailIP(a) {
				return a
			}
		}
	}
	// Only accept an explicitly named active Tailscale interface, not arbitrary carrier-grade NAT addresses.
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || !strings.Contains(strings.ToLower(i.Name), "tailscale") {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			ip, _, _ := net.ParseCIDR(a.String())
			if ip != nil && validTailIP(ip.String()) {
				return ip.String()
			}
		}
	}
	return ""
}
func validTailIP(s string) bool {
	ip := net.ParseIP(s)
	_, n, _ := net.ParseCIDR("100.64.0.0/10")
	return ip != nil && ip.To4() != nil && n.Contains(ip)
}
