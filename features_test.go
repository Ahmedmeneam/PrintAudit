package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeThumb(t *testing.T) {
	d := t.TempDir()
	im := image.NewNRGBA(image.Rect(0, 0, 800, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 800; x++ {
			im.Set(x, y, color.NRGBA{200, 30, 30, 255})
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, im)
	p := filepath.Join(d, "a.png")
	os.WriteFile(p, buf.Bytes(), 0600)
	b, ok := nativeThumb(p)
	if !ok {
		t.Fatal("png not handled")
	}
	out, err := jpeg.Decode(bytes.NewReader(b))
	if err != nil || out.Bounds().Dx() != 128 || out.Bounds().Dy() != 64 {
		t.Fatalf("bad thumbnail: %v %v", err, out.Bounds())
	}
	if r, _, _, _ := out.At(64, 32).RGBA(); r>>8 < 150 {
		t.Fatal("colours lost")
	}
	os.WriteFile(filepath.Join(d, "x.psd"), []byte("8BPS"), 0600)
	if _, ok := nativeThumb(filepath.Join(d, "x.psd")); ok {
		t.Fatal("psd must go to the Windows helper")
	}
	os.WriteFile(filepath.Join(d, "bad.png"), []byte("not an image"), 0600)
	if _, ok := nativeThumb(filepath.Join(d, "bad.png")); ok {
		t.Fatal("garbage accepted")
	}
}

func TestSourceAttribution(t *testing.T) {
	a := newAudit(`D:\shop`)
	now := time.Now()
	a.recs = []record{
		{at: now, path: `D:\shop\a.psd`, source: "10.0.0.5", host: "DTF", mask: 0x10000},
		{at: now, path: `D:\shop\sub`, source: "10.0.0.9", host: "UV", mask: 0x40},
	}
	if ip, host, c := a.source(`D:\shop\a.psd`); ip != "10.0.0.5" || host != "DTF" || c != "Verified" {
		t.Fatalf("exact: %v %v %v", ip, host, c)
	}
	if ip, _, c := a.source(`D:\shop\sub\b.psd`); ip != "10.0.0.9" || c != "Inferred" {
		t.Fatalf("folder match: %v %v", ip, c)
	}
	if _, _, c := a.source(`D:\shop\other\z.psd`); c != "Unknown" {
		t.Fatal("two computers active and no match must stay Unknown")
	}
	a.recs = a.recs[:1] // only one computer active in that moment
	if ip, _, c := a.source(`D:\shop\other\z.psd`); ip != "10.0.0.5" || c != "Inferred" {
		t.Fatalf("single active source: %v %v", ip, c)
	}
	a.recs = []record{{at: now, path: `D:\shop\q.psd`, source: "Local", host: "PC1"}}
	if ip, _, c := a.source(`D:\shop\q.psd`); ip != "Local" || c != "Verified" {
		t.Fatal("local deletion")
	}
}

func TestPreviewsPurgeAndQueueLimit(t *testing.T) {
	d := t.TempDir()
	save(filepath.Join(d, "config.json"), Config{PassHash: hashPW("correct-horse-1"), RecoveryHash: hashPW("rk")})
	s, _ := openStore(d)
	s.cfg.Devices["d1"] = &Device{ID: "d1", Name: "UV", State: "active", TokenHash: sum("tok")}
	c := tc{t, s}
	var jb bytes.Buffer
	jpeg.Encode(&jb, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil)
	h := map[string]string{"Authorization": "Bearer tok", "X-Device": "d1"}
	ev, _ := json.Marshal([]Event{
		{ID: "aaaaaaaa01", Kind: "delete", Path: "D:\\x.jpg", Time: 1, Thumb: base64.StdEncoding.EncodeToString(jb.Bytes())},
		{ID: "../../etc", Kind: "delete", Path: "evil", Time: 1},
		{ID: "aaaaaaaa02", Kind: "modify", Path: "D:\\y.jpg", Time: 2, Thumb: "AAAA"},
	})
	if w, _ := c.do("POST", "/api/events", string(ev), h); w.Code != 200 || len(s.events) != 2 {
		t.Fatalf("ingest: %d events", len(s.events))
	}
	if !s.events[0].HasThumb || s.events[1].HasThumb || s.events[0].Thumb != "" {
		t.Fatal("preview kept only for deleted files, never inside the event")
	}
	if _, err := os.Stat(s.thumbPath("aaaaaaaa01")); err != nil {
		t.Fatal("preview file missing")
	}
	// the dashboard session can fetch it, others cannot
	s.sess["S"] = time.Now().Add(time.Hour)
	ck := &httpCookie{Name: "pa_session", Value: "S"}
	if w, _ := c.do("GET", "/api/thumb?id=aaaaaaaa01", "", nil, ck.c()); w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatal("thumb endpoint")
	}
	if w, _ := c.do("GET", "/api/thumb?id=aaaaaaaa01", "", nil); w.Code != 401 {
		t.Fatal("thumb without session")
	}
	if w, _ := c.do("GET", "/api/thumb?id=../config", "", nil, ck.c()); w.Code != 404 {
		t.Fatal("path traversal")
	}
	// busy manager answers 429 + Retry-After instead of piling up
	for i := 0; i < cap(ingestSem); i++ {
		ingestSem <- struct{}{}
	}
	if w, _ := c.do("POST", "/api/events", "[]", h); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal("no back-pressure")
	}
	for i := 0; i < cap(ingestSem); i++ {
		<-ingestSem
	}
	// purge: wrong password refused, "older" keeps recent, "all" empties, thumbs go, chain stays valid
	s.events[0].Received = time.Now().AddDate(0, 0, -40).Unix()
	if w, _ := c.do("POST", "/api/purge", `{"Mode":"older","Days":30,"Password":"wrong"}`, map[string]string{"X-PA": "1"}, ck.c()); w.Code != 400 {
		t.Fatal("purge without password")
	}
	if w, m := c.do("POST", "/api/purge", `{"Mode":"older","Days":30,"Password":"correct-horse-1"}`, map[string]string{"X-PA": "1"}, ck.c()); w.Code != 200 || m["deleted"].(float64) != 1 || len(s.events) != 1 {
		t.Fatalf("purge older: %v", m)
	}
	if _, err := os.Stat(s.thumbPath("aaaaaaaa01")); err == nil {
		t.Fatal("preview of purged event still on disk")
	}
	if s.verify(); s.integrity != "" {
		t.Fatal("chain broken by purge: " + s.integrity)
	}
	c.do("POST", "/api/purge", `{"Mode":"all","Password":"correct-horse-1"}`, map[string]string{"X-PA": "1"}, ck.c())
	if len(s.events) != 0 {
		t.Fatal("purge all")
	}
	if r, _ := openStore(d); r.integrity != "" || len(r.events) != 0 {
		t.Fatal("reopen after purge: " + r.integrity)
	}
	if !strings.Contains(string(mustRead(filepath.Join(d, "security.jsonl"))), "purge") {
		t.Fatal("purge not in the security log")
	}
}
