package main

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Load test, run with: PA_LOAD=1 go test -run TestLoad -v
// Real manager over TLS; every simulated device runs the agent's own spool, thumbnail and upload code.
func loadEnv(k string, d int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return n
	}
	return d
}

func TestLoadAgent(t *testing.T) {
	if os.Getenv("PA_LOAD") == "" {
		t.Skip("set PA_LOAD=1")
	}
	devices, perSecond, seconds := loadEnv("PA_DEVICES", 1), loadEnv("PA_RATE", 20), 30
	mdir := t.TempDir()
	cfg := Config{PassHash: "x", Devices: map[string]*Device{}}
	for i := 0; i < devices; i++ {
		id := fmt.Sprintf("dev%02d", i)
		cfg.Devices[id] = &Device{ID: id, Name: id, State: "active", TokenHash: sum("tok-" + id)}
	}
	if err := save(filepath.Join(mdir, "config.json"), cfg); err != nil {
		t.Fatal(err)
	}
	var s *store
	var srv *http.Server
	addr := "127.0.0.1:0"
	start := func() {
		var err error
		if s, err = openStore(mdir); err != nil {
			t.Fatal(err)
		}
		cert, _, _ := ensureCert(mdir)
		l, err := net.Listen("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		addr = l.Addr().String()
		srv = &http.Server{Handler: s.handler(), TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
		go srv.ServeTLS(l, "", "")
	}
	start()
	fp := s.fp

	img := image.NewRGBA(image.Rect(0, 0, 600, 400))
	for i := range img.Pix {
		img.Pix[i] = byte(i / 977)
	}
	var made atomic.Int64
	var wg sync.WaitGroup
	var queues []*liveQueue
	begin := time.Now()
	for i := 0; i < devices; i++ {
		id := fmt.Sprintf("dev%02d", i)
		dir := t.TempDir()
		c := agentCfg{DeviceID: id, Server: "https://" + addr, Token: "tok-" + id, Pin: fp}
		q := &liveQueue{dir: filepath.Join(dir, "queue-v163", "events")}
		pq := &liveQueue{dir: filepath.Join(dir, "queue-v163", "previews")}
		queues = append(queues, q, pq)
		os.MkdirAll(q.dir, 0700)
		th := startThumbs(dir)
		var ev atomic.Pointer[liveEvidence]
		go liveSend(c, dir, q, pq, th, &ev)
		go livePreviews(c, dir, pq, th)
		wg.Add(1)
		go func() {
			defer wg.Done()
			files := t.TempDir()
			tick := time.NewTicker(time.Second / time.Duration(perSecond))
			defer tick.Stop()
			for n := 0; n < perSecond*seconds; n++ {
				<-tick.C
				p := filepath.Join(files, fmt.Sprintf("job-%05d.png", n))
				f, _ := os.Create(p)
				png.Encode(f, img)
				f.Close()
				m, _ := liveStat(p)
				e := eventMeta("create", p, m)
				liveSubmit(q, c, dir, []Event{e})
				th.add(p, e.PreviewKey, false)
				made.Add(1)
			}
		}()
	}
	// Restart the manager in the middle: nothing may be lost.
	time.Sleep(time.Duration(seconds) * time.Second / 2)
	srv.Close()
	time.Sleep(4 * time.Second)
	s.Lock()
	start()
	wg.Wait()
	produced := time.Since(begin)

	want := int(made.Load())
	got, thumbs := 0, 0
	deadline := time.Now().Add(150 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(time.Second)
		s.Lock()
		got, thumbs = len(s.events), 0
		for _, e := range s.events {
			if e.HasThumb || s.lateThumbs[e.ID] {
				thumbs++
			}
		}
		s.Unlock()
		if got >= want && thumbs >= want {
			break
		}
	}
	left := 0
	for _, q := range queues {
		left += len(q.files())
	}
	began := time.Now()
	s.Lock()
	s.filter(nil, 200, 5000)
	scan := time.Since(began)
	s.Unlock()
	t.Logf("made=%d received=%d thumbs=%d left=%d produced_in=%s all_in=%s rate=%.0f/s dashboard_query=%s", want, got, thumbs, left, produced.Round(time.Second), time.Since(begin).Round(time.Second), float64(got)/time.Since(begin).Seconds(), scan)
	if got != want || thumbs != want {
		t.Fatalf("lost: events %d, thumbnails %d", want-got, want-thumbs)
	}
}

// 25 devices hit the manager at once: event batches first, then their previews, as agents do.
func TestLoadManager(t *testing.T) {
	if os.Getenv("PA_LOAD") == "" {
		t.Skip("set PA_LOAD=1")
	}
	const devices, batches, size = 25, 12, 20
	dir := t.TempDir()
	cfg := Config{PassHash: "x", Devices: map[string]*Device{}}
	for i := 0; i < devices; i++ {
		id := fmt.Sprintf("dev%02d", i)
		cfg.Devices[id] = &Device{ID: id, Name: id, State: "active", TokenHash: sum("tok-" + id)}
	}
	save(filepath.Join(dir, "config.json"), cfg)
	s, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewTLSServer(s.handler())
	defer srv.Close()
	img := image.NewRGBA(image.Rect(0, 0, 128, 96))
	for i := range img.Pix {
		img.Pix[i] = byte(i * 7 / 131)
	}
	jp, _ := smallJPEG(img)
	thumb := base64.StdEncoding.EncodeToString(jp)
	var wg sync.WaitGroup
	var retries atomic.Int64
	shared := srv.Client()
	shared.Timeout = 20 * time.Second
	begin := time.Now()
	for i := 0; i < devices; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("dev%02d", i)
			c := agentCfg{DeviceID: id, Server: srv.URL, Token: "tok-" + id}
			client := shared
			for b := 0; b < batches; b++ {
				es := make([]Event, size)
				for n := range es {
					es[n] = Event{ID: token(12), Kind: "create", Path: fmt.Sprintf(`D:\Jobs\%s\%d-%d.tif`, id, b, n), Time: time.Now().Unix(), PreviewKey: fmt.Sprintf("%s-%d-%d", id, b, n)}
				}
				for _, preview := range []bool{false, true} {
					if preview {
						for n := range es {
							es[n].Thumb = thumb
						}
					}
					for {
						backlog := 0
						if preview {
							backlog = -1
						}
						if status, _, _, _ := livePost(client, c, "pc", es, backlog); status == 200 {
							break
						}
						retries.Add(1)
						time.Sleep(time.Second)
					}
				}
			}
		}(i)
	}
	wg.Wait()
	took := time.Since(begin)
	want, got, thumbs := devices*batches*size, len(s.events), 0
	for _, e := range s.events {
		if b, err := os.ReadFile(s.thumbPath(e.ID)); err == nil && validJPEG(b) {
			thumbs++
		}
	}
	t.Logf("manager: sent=%d received=%d thumbs=%d retries=%d in=%s rate=%.0f ops+previews/s", want, got, thumbs, retries.Load(), took.Round(100*time.Millisecond), float64(want)/took.Seconds())
	if got != want || thumbs != want {
		t.Fatal("lost data")
	}
}
