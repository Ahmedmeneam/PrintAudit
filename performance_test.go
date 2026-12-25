package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestLiveRapidDistinct(t *testing.T) {
	idx := newLiveIndex(nil)
	now := time.Now()
	stat := func(string) (Meta, bool) { return Meta{}, false }
	ns := []fileNotice{}
	for i := 0; i < 1000; i++ {
		p := filepath.Join("root", fmt.Sprintf("%d.tif", i))
		ns = append(ns, fileNotice{1, p}, fileNotice{2, p})
	}
	es := idx.mapBatch(ns, now, stat)
	if len(es) != 2000 {
		t.Fatalf("got %d", len(es))
	}
	for i := range es {
		want := "create"
		if i%2 == 1 {
			want = "delete"
		}
		if es[i].Kind != want {
			t.Fatal(es[i])
		}
	}
}
func TestLiveFolderMove10000(t *testing.T) {
	root := filepath.Join("root", "orders")
	dst := filepath.Join("root", "done", "orders")
	base := Snap{root: {Dir: true, ID: "dir"}}
	for i := 0; i < 10000; i++ {
		base[filepath.Join(root, fmt.Sprintf("design-%05d.tif", i))] = Meta{ID: fmt.Sprint(i), Size: 100, Mod: 1}
	}
	idx := newLiveIndex(base)
	es := idx.mapBatch([]fileNotice{{4, root}, {5, dst}}, time.Now(), func(p string) (Meta, bool) { return Meta{Dir: true, ID: "dir"}, true })
	if len(es) != 1 || es[0].Kind != "move" || len(es[0].Contents) != 10000 || es[0].ContentsCount != 10000 || len(idx.files) != 10001 {
		t.Fatalf("move rows=%d contents=%d index=%d", len(es), len(es[0].Contents), len(idx.files))
	}
}
func TestLiveDeleteFolder50(t *testing.T) {
	root := filepath.Join("root", "orders")
	base := Snap{root: {Dir: true}}
	ns := []fileNotice{}
	for i := 0; i < 50; i++ {
		p := filepath.Join(root, fmt.Sprintf("%d.tif", i))
		base[p] = Meta{ID: fmt.Sprint(i)}
		ns = append(ns, fileNotice{2, p})
	}
	ns = append(ns, fileNotice{2, root})
	idx := newLiveIndex(base)
	es := idx.mapBatch(ns, time.Now(), func(string) (Meta, bool) { return Meta{}, false })
	if len(es) != 1 || len(es[0].Contents) != 50 {
		t.Fatalf("got %d %+v", len(es), es[len(es)-1])
	}
}
func TestLiveQueueRecovery(t *testing.T) {
	dir := t.TempDir()
	q := &liveQueue{dir: dir}
	var es []Event
	for i := 0; i < 5000; i++ {
		es = append(es, Event{ID: fmt.Sprintf("%012x", i), Kind: "create", Path: "file.tif"})
	}
	liveSubmit(q, agentCfg{DeviceID: "agent"}, dir, es)
	q = &liveQueue{dir: dir}
	seen := map[string]bool{}
	for {
		files, events, err := q.batch()
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			break
		}
		if len(events) > 200 {
			t.Fatal("batch too large")
		}
		for _, e := range events {
			if seen[e.ID] {
				t.Fatal("duplicate")
			}
			seen[e.ID] = true
		}
		for _, p := range files {
			if err = os.Remove(p); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(seen) != 5000 {
		t.Fatal(len(seen))
	}
}
func TestLiveFolderDetailsAPI(t *testing.T) {
	d := t.TempDir()
	save(filepath.Join(d, "config.json"), Config{})
	s, err := openStore(d)
	if err != nil {
		t.Fatal(err)
	}
	s.cfg.Devices["a"] = &Device{ID: "a", State: "active", TokenHash: sum("token")}
	items := make([]FolderEntry, 10000)
	for i := range items {
		items[i] = FolderEntry{Path: fmt.Sprintf("file-%d.tif", i)}
	}
	e := Event{ID: "aaaaaaaaabcd", Kind: "move", Path: "new", OldPath: "old", Folder: true, ContentsCount: len(items), Contents: items, Time: time.Now().Unix()}
	b, _ := json.Marshal([]Event{e})
	c := tc{t, s}
	if w, _ := c.do("POST", "/api/events", string(b), map[string]string{"Authorization": "Bearer token", "X-Device": "a"}); w.Code != 200 {
		t.Fatal(w.Code)
	}
	s.sess["admin"] = time.Now().Add(time.Hour)
	ck := &http.Cookie{Name: "pa_session", Value: "admin"}
	w, m := c.do("GET", "/api/eventcontents?id="+e.ID, "", nil, ck)
	if w.Code != 200 || len(m["Contents"].([]any)) != 10000 {
		t.Fatal(w.Code)
	}
	w, m = c.do("GET", "/api/data", "", nil, ck)
	if w.Code != 200 || len(m["events"].([]any)) != 1 {
		t.Fatal(w.Code)
	}
	if _, ok := m["events"].([]any)[0].(map[string]any)["Contents"]; ok {
		t.Fatal("manifest sent in polling response")
	}
	r, er := openStore(d)
	if er != nil || len(r.events) != 1 || len(r.events[0].Contents) != 10000 || r.integrity != "" {
		t.Fatal("restart failed", er)
	}
}
func TestLoad20Agents(t *testing.T) {
	if os.Getenv("PA_LOAD_TEST") != "1" {
		t.Skip("set PA_LOAD_TEST=1 for paced 20-client HTTPS benchmark")
	}
	d := t.TempDir()
	save(filepath.Join(d, "config.json"), Config{})
	s, err := openStore(d)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		id := fmt.Sprint(i)
		s.cfg.Devices[id] = &Device{ID: id, Name: id, State: "active", TokenHash: sum("secret" + id)}
	}
	sv := httptest.NewTLSServer(s.handler())
	defer sv.Close()
	client := sv.Client()
	client.Timeout = 10 * time.Second
	for _, rate := range []int{10, 20} {
		start := time.Now().Add(300 * time.Millisecond)
		const seconds = 20
		var wg sync.WaitGroup
		errs := make(chan error, 20)
		lat := make(chan time.Duration, 400)
		for j := 0; j < 20; j++ {
			wg.Add(1)
			go func(j int) {
				defer wg.Done()
				id := fmt.Sprint(j)
				for sec := 0; sec < seconds; sec++ {
					at := start.Add(time.Duration(sec) * time.Second)
					time.Sleep(time.Until(at))
					es := make([]Event, rate)
					for i := range es {
						es[i] = Event{ID: fmt.Sprintf("%02x%02x%04x%04x", rate, j, sec, i), Kind: "modify", Path: fmt.Sprintf("D:/orders/%d.tif", i), Time: time.Now().Unix()}
					}
					b, _ := json.Marshal(es)
					rq, _ := http.NewRequest("POST", sv.URL+"/api/events", bytes.NewReader(b))
					rq.Header.Set("Authorization", "Bearer secret"+id)
					rq.Header.Set("X-Device", id)
					t0 := time.Now()
					res, e := client.Do(rq)
					if e != nil {
						errs <- e
						return
					}
					res.Body.Close()
					if res.StatusCode != 200 {
						errs <- fmt.Errorf("status %d", res.StatusCode)
						return
					}
					lat <- time.Since(t0)
				}
			}(j)
		}
		wg.Wait()
		close(errs)
		close(lat)
		for e := range errs {
			t.Fatal(e)
		}
		var mx time.Duration
		for l := range lat {
			if l > mx {
				mx = l
			}
		}
		t.Logf("%d agents x %d events/sec for %d sec: %d events, max batch latency %s", 20, rate, seconds, 20*rate*seconds, mx)
	}
	if len(s.events) != 12000 {
		t.Fatalf("stored %d", len(s.events))
	}
	r, e := openStore(d)
	if e != nil || len(r.events) != 12000 || r.integrity != "" {
		t.Fatalf("reload %v len=%d integrity=%s", e, len(r.events), r.integrity)
	}
}
