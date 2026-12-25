package main

import (
	"crypto/tls"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// End to end: order from the manager, real files, real upload and previews.
// The folder watcher is Windows only, so a scan loop stands in for it here. TIFF
// previews need Windows too, so only the JPEG half is expected elsewhere.
func TestBuiltInStress(t *testing.T) {
	mdir, dir, folder := t.TempDir(), t.TempDir(), t.TempDir()
	save(filepath.Join(mdir, "config.json"), Config{PassHash: "x", Devices: map[string]*Device{"d1": {ID: "d1", Name: "PC", State: "active", TokenHash: sum("k")}}})
	s, err := openStore(mdir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(s.handler())
	cert, _, _ := ensureCert(mdir)
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	srv.StartTLS()
	defer srv.Close()
	c := agentCfg{DeviceID: "d1", Server: srv.URL, Token: "k", Pin: s.fp}
	q, pq := &liveQueue{dir: filepath.Join(dir, "queue-v163", "events")}, &liveQueue{dir: filepath.Join(dir, "queue-v163", "previews")}
	th := startThumbs(dir)
	var ev atomic.Pointer[liveEvidence]
	onStress = func(o stressOrder) { startStress(folder, o, 30*time.Second) }
	defer func() { onStress = nil }()
	s.Lock()
	s.stress = &stressRun{stressOrder{"abcd1234", 5, 10}, time.Now(), map[string]*stressDev{}}
	s.Unlock()
	go liveSend(c, dir, q, pq, th, &ev)
	go livePreviews(c, dir, pq, th)
	seen := map[string]bool{}
	for end := time.Now().Add(28 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		files, _ := filepath.Glob(filepath.Join(folder, stressDir, "*"))
		for _, p := range files {
			if seen[p] || strings.HasSuffix(p, ".tmp") {
				continue
			}
			seen[p] = true
			m, _ := liveStat(p)
			e := eventMeta("create", p, m)
			liveSubmit(q, c, dir, []Event{e})
			th.add(p, e.PreviewKey, false)
		}
	}
	req := httptest.NewRequest("GET", "http://127.0.0.1:8081/api/stress", nil)
	w := httptest.NewRecorder()
	s.stressH(w, req)
	var out struct {
		Devices []stressDev
	}
	json.Unmarshal(w.Body.Bytes(), &out)
	t.Log(w.Body.String())
	if len(out.Devices) != 1 || out.Devices[0].Created < 40 || out.Devices[0].Events != out.Devices[0].Created || out.Devices[0].Pics < out.Devices[0].Created/2 {
		t.Fatal("stress run incomplete")
	}
	s.Lock()
	defer s.Unlock()
	if len(s.events) != 0 {
		t.Fatal("test events entered the log")
	}
}
