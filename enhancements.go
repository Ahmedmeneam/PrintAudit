package main

import (
	"net"
	"path/filepath"
	"strings"
)

func normHost(h string) string { return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(h), ".")) }
func (s *store) sourceAgent(device, src, host string) string {
	if strings.EqualFold(src, "Local") {
		return device
	}
	ip := net.ParseIP(strings.TrimSpace(src))
	host = normHost(host)
	found := ""
	for _, d := range s.cfg.Devices {
		if d.State == "removed" || d.State == "pending" {
			continue
		}
		dip := net.ParseIP(d.IP)
		match := ip != nil && dip != nil && ip.Equal(dip)
		hm := host != "" && d.Host != "" && normHost(d.Host) == host
		if match || hm {
			if found != "" && found != d.ID {
				return ""
			}
			found = d.ID
		}
	}
	return found
}
func previewType(p string) bool { return !noise(filepath.Base(p)) }

// Late previews are sidecar files; the original tamper-evident event is never rewritten.
func (s *store) acceptLatePreview(device string, e Event) { s.indexedLatePreview(device, e) }
func (s *store) reusePreview(e *Event)                    { s.indexedReusePreview(e) }

func retryPreviewType(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".pdf", ".tif", ".tiff", ".jpg", ".jpeg", ".png", ".psd", ".psb", ".cdr", ".gif":
		return true
	}
	return false
}
