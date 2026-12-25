package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMultiFilterAndAgentNames(t *testing.T) {
	s := &store{dir: t.TempDir(), cfg: Config{Devices: map[string]*Device{
		"a": {ID: "a", Name: "DTF", State: "active", IP: "192.168.1.20", Host: "PC-DTF"},
		"b": {ID: "b", Name: "SUBLIMATION", State: "active", IP: "192.168.1.21", Host: "DESKTOP-A"},
	}, Alert: map[string]bool{"delete": true}}, events: []Event{
		{ID: "12345678", Device: "a", Kind: "modify", Path: `D:\طلبات\a.tif`, Source: "Local", Time: 3},
		{ID: "12345679", Device: "a", Kind: "delete", Path: `D:\طلبات\b.tif`, Source: "192.168.1.21", SourceHost: "DESKTOP-A", Time: 4},
		{ID: "1234567a", Device: "a", Kind: "create", Path: "c.tif", SourceHost: "DESKTOP-A", Time: 5},
	}}
	r := s.filter(url.Values{"kind": {"modify,delete"}}, 0, 100)
	if len(r) != 2 || r[0].SourceName != "SUBLIMATION" || r[1].SourceName != "DTF" {
		t.Fatalf("filtered: %+v", r)
	}
	if r = s.filter(url.Values{"kind": {"create", "alerts"}}, 0, 100); len(r) != 2 || r[0].SourceName != "SUBLIMATION" {
		t.Fatalf("union: %+v", r)
	}
	if a := s.sourceAgent("a", "192.168.1.20", "DESKTOP-A"); a != "" {
		t.Fatal("conflicting source evidence must not map")
	}
}
func TestFolderManifestNested(t *testing.T) {
	d := t.TempDir()
	old := filepath.Join(d, "طلبات العملاء")
	newp := filepath.Join(d, "منقول")
	os.MkdirAll(filepath.Join(old, "داخل"), 0700)
	os.WriteFile(filepath.Join(old, "داخل", "a.tif"), []byte("a"), 0600)
	os.WriteFile(filepath.Join(old, "b.pdf"), []byte("bb"), 0600)
	base, _ := scan(d, nil)
	prev, _ := scan(d, nil)
	if err := os.Rename(old, newp); err != nil {
		t.Fatal(err)
	}
	cur, _ := scan(d, nil)
	diff(base, prev, cur)
	next, _ := scan(d, cur)
	ev := diff(base, cur, next)
	if len(ev) != 1 || ev[0].Kind != "rename" || !ev[0].Folder || len(ev[0].Contents) != 3 || ev[0].ContentsCount != 3 {
		t.Fatalf("move manifest: %+v", ev)
	}
	if err := os.RemoveAll(newp); err != nil {
		t.Fatal(err)
	}
	cur, _ = scan(d, nil)
	diff(base, next, cur)
	next, _ = scan(d, cur)
	ev = diff(base, cur, next)
	found := false
	for _, e := range ev {
		if e.Path == newp {
			found = true
			if !e.Folder || len(e.Contents) != 3 {
				t.Fatalf("delete manifest: %+v", e)
			}
		}
	}
	if !found {
		t.Fatal("missing folder deletion")
	}
}
func TestLatePreviewAndDeletionReuse(t *testing.T) {
	d := t.TempDir()
	save(filepath.Join(d, "config.json"), Config{})
	s, err := openStore(d)
	if err != nil {
		t.Fatal(err)
	}
	s.cfg.Devices["d1"] = &Device{ID: "d1", Name: "DTF", State: "active", TokenHash: sum("tok")}
	s.cfg.Devices["d2"] = &Device{ID: "d2", Name: "OUT", State: "active", TokenHash: sum("tok2")}
	c := tc{t, s}
	h := map[string]string{"Authorization": "Bearer tok", "X-Device": "d1"}
	h2 := map[string]string{"Authorization": "Bearer tok2", "X-Device": "d2"}
	p := `D:\طلبات\a.tif`
	k := "v1"
	var b bytes.Buffer
	jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil)
	img := base64.StdEncoding.EncodeToString(b.Bytes())
	post := func(e Event, headers map[string]string) {
		t.Helper()
		j, _ := json.Marshal([]Event{e})
		if w, _ := c.do("POST", "/api/events", string(j), headers); w.Code != 200 {
			t.Fatalf("ingest %d", w.Code)
		}
	}
	now := time.Now().Unix()
	a := Event{ID: "aaaaaaaa01", Kind: "create", Path: p, PreviewKey: k, Time: now}
	post(a, h)
	hash := s.events[0].Hash
	a.Thumb = img
	post(a, h2)
	if _, err := os.Stat(s.thumbPath(a.ID)); err == nil {
		t.Fatal("other device uploaded preview")
	}
	post(a, h)
	if len(s.events) != 1 || s.events[0].Hash != hash || s.events[0].HasThumb {
		t.Fatal("late preview mutated original event")
	}
	if r := s.filter(url.Values{}, 0, 10); !r[0].HasThumb {
		t.Fatal("late preview not visible")
	}
	post(Event{ID: "aaaaaaaa02", Kind: "delete", Path: p, PreviewKey: k, Time: now + 1}, h)
	if !s.events[1].HasThumb {
		t.Fatal("delete did not reuse same version")
	}
	post(Event{ID: "aaaaaaaa03", Kind: "delete", Path: p, PreviewKey: "v2", Time: now + 2}, h)
	if s.events[2].HasThumb {
		t.Fatal("wrong version reused")
	}
	r, err := openStore(d)
	if err != nil || r.integrity != "" || !r.filter(url.Values{"kind": {"create"}}, 0, 10)[0].HasThumb {
		t.Fatalf("restart: %v", err)
	}
	r.purge(now + 10)
	if _, err := os.Stat(r.thumbPath(a.ID)); !os.IsNotExist(err) {
		t.Fatal("late preview survived purge")
	}
}
func TestPreviewEncodingAndDenial(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 350, 350))
	for y := 0; y < 350; y++ {
		for x := 0; x < 350; x++ {
			im.SetRGBA(x, y, color.RGBA{uint8(x * y), uint8(x * y * 7), uint8(x * y * 13), 255})
		}
	}
	b, ok := smallJPEG(im)
	if !ok || len(b) > 8192 || !validJPEG(b) {
		t.Fatal("invalid preview")
	}
	if validJPEG(b[:len(b)/2]) {
		t.Fatal("truncated image accepted")
	}
	if deleteOnly(0x1f01ff) || deleteOnly(0x10002) || !deleteOnly(0x10000) || !deleteOnly(0x110000) {
		t.Fatal("ambiguous versus explicit delete access")
	}
	if !inAuditFolder(`D:\foo\bar`, `d:\foo`) || inAuditFolder(`D:\foobar\bar`, `d:\foo`) {
		t.Fatal("wrong audit boundary")
	}
	if previewKey("a.tif", Meta{ID: "1", Size: 100, Mod: 1}) == previewKey("a.tif", Meta{ID: "1", Size: 100, Mod: 2}) {
		t.Fatal("preview versions conflated")
	}
}
func TestPasswordCompatibility(t *testing.T) {
	if !bytes.Equal(passwordKey("test", []byte("salt")), mustHex(t, "21b31f7f678ac2b6a41a2d1b6edc1e661a1e878f186faaff3d777a77f8052f0a")) {
		t.Fatal("PBKDF2 compatibility")
	}
}
func mustHex(t *testing.T, s string) []byte {
	b, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
