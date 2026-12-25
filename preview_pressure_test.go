package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestPreviewPressure164(t *testing.T) {
	if os.Getenv("PA_PREVIEW_LOAD") != "1" {
		t.Skip("set PA_PREVIEW_LOAD=1")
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
	im := image.NewRGBA(image.Rect(0, 0, 128, 128))
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			p := im.PixOffset(x, y)
			im.Pix[p] = byte(x*19 + y*7)
			im.Pix[p+1] = byte(x*7 + y*19)
			im.Pix[p+2] = byte(x * y)
			im.Pix[p+3] = 255
		}
	}
	img, ok := smallJPEG(im)
	if !ok {
		t.Fatal("encode")
	}
	b64 := base64.StdEncoding.EncodeToString(img)
	sv := httptest.NewTLSServer(s.handler())
	defer sv.Close()
	cl := sv.Client()
	cl.Timeout = 10 * time.Second
	const seconds = 12
	const rate = 20
	const previews = 18
	start := time.Now().Add(100 * time.Millisecond)
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for j := 0; j < 20; j++ {
		wg.Add(1)
		go func(j int) {
			defer wg.Done()
			id := fmt.Sprint(j)
			post := func(es []Event, late bool) error {
				b, _ := json.Marshal(es)
				rq, _ := http.NewRequest("POST", sv.URL+"/api/events", bytes.NewReader(b))
				rq.Header.Set("Authorization", "Bearer secret"+id)
				rq.Header.Set("X-Device", id)
				if late {
					rq.Header.Set("X-PA-Preview-Only", "1")
				}
				r, e := cl.Do(rq)
				if e != nil {
					return e
				}
				r.Body.Close()
				if r.StatusCode != 200 {
					return fmt.Errorf("status %d", r.StatusCode)
				}
				return nil
			}
			for sec := 0; sec < seconds; sec++ {
				time.Sleep(time.Until(start.Add(time.Duration(sec) * time.Second)))
				es := make([]Event, rate)
				for i := range es {
					key := fmt.Sprintf("%02x%04x%04x", j, sec, i)
					es[i] = Event{ID: key, Kind: "create", Path: "D:/test/" + key + ".tif", Time: time.Now().Unix(), PreviewKey: key}
				}
				if e := post(es, false); e != nil {
					errs <- e
					return
				}
				es = es[:previews]
				for i := range es {
					es[i].Thumb = b64
				}
				if e := post(es, true); e != nil {
					errs <- e
					return
				}
			}
		}(j)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	want := 20 * seconds * rate
	wp := 20 * seconds * previews
	if len(s.events) != want || len(s.lateThumbs) != wp {
		t.Fatalf("events %d previews %d want %d", len(s.events), len(s.lateThumbs), want)
	}
	r, e := openStore(d)
	if e != nil || r.integrity != "" || len(r.lateThumbs) != wp {
		t.Fatalf("reload err=%v previews=%d integrity=%s", e, len(r.lateThumbs), r.integrity)
	}
	for _, ev := range r.events {
		if !r.lateThumbs[ev.ID] {
			continue
		}
		b, e := os.ReadFile(r.thumbPath(ev.ID))
		if e != nil || !validJPEG(b) {
			t.Fatal("invalid preview", ev.ID)
		}
	}
	t.Logf("%d events and %d late JPEGs (%d bytes each), 20 clients at 20 events / 18 previews per second each; all persisted", want, wp, len(img))
}

// Run the actual changed-file worker pool on distinct, valid full-size files.
func TestNativePreviewPool164(t *testing.T) {
	if os.Getenv("PA_PREVIEW_LOAD") != "1" {
		t.Skip("set PA_PREVIEW_LOAD=1")
	}
	d := t.TempDir()
	im := image.NewRGBA(image.Rect(0, 0, 3000, 2000))
	for y := 0; y < 2000; y++ {
		for x := 0; x < 3000; x++ {
			p := im.PixOffset(x, y)
			im.Pix[p] = byte(x*19 + y*7)
			im.Pix[p+1] = byte(x*7 + y*19)
			im.Pix[p+2] = byte(x * y)
			im.Pix[p+3] = 255
		}
	}
	var jpg, pngbuf bytes.Buffer
	jpeg.Encode(&jpg, im, &jpeg.Options{Quality: 90})
	png.Encode(&pngbuf, im)
	th := startThumbs(d)
	var jobs []thumbJob
	for i := 0; i < 72; i++ {
		ext := ".jpg"
		b := jpg.Bytes()
		if i%3 == 1 {
			ext = ".jpeg"
		} else if i%3 == 2 {
			ext = ".png"
			b = pngbuf.Bytes()
		}
		p := filepath.Join(d, fmt.Sprintf("img-%d%s", i, ext))
		if e := os.WriteFile(p, b, 0600); e != nil {
			t.Fatal(e)
		}
		jobs = append(jobs, thumbJob{path: p, fid: currentPreviewKey(p)})
	}
	start := time.Now()
	for _, j := range jobs {
		th.add(j.path, j.fid, false)
		th.add(j.path, j.fid, false)
	}
	for {
		n := 0
		for _, j := range jobs {
			if b, e := os.ReadFile(th.file(j.fid)); e == nil && len(b) <= maxThumbBytes && validJPEG(b) {
				n++
			}
		}
		if n == len(jobs) {
			break
		}
		if time.Since(start) > 60*time.Second {
			t.Fatalf("%d/%d", n, len(jobs))
		}
		time.Sleep(50 * time.Millisecond)
	}
	elapsed := time.Since(start)
	t.Logf("%d distinct 3000x2000 JPG/JPEG/PNG files generated using %d workers in %s (%.2f previews/sec)", len(jobs), th.workers, elapsed, float64(len(jobs))/elapsed.Seconds())
}
func TestPreviewOnlyAndDiskRetry164(t *testing.T) {
	d := t.TempDir()
	save(filepath.Join(d, "config.json"), Config{})
	s, err := openStore(d)
	if err != nil {
		t.Fatal(err)
	}
	s.cfg.Devices["a"] = &Device{ID: "a", State: "active", TokenHash: sum("secret")}
	c := tc{t, s}
	im := image.NewRGBA(image.Rect(0, 0, 32, 32))
	img, ok := smallJPEG(im)
	if !ok {
		t.Fatal("encode")
	}
	e := Event{ID: "abcdef123456", Kind: "create", Path: "x.jpg", PreviewKey: "key", Time: time.Now().Unix()}
	b, _ := json.Marshal([]Event{e})
	headers := map[string]string{"Authorization": "Bearer secret", "X-Device": "a"}
	if w, _ := c.do("POST", "/api/events", string(b), headers); w.Code != 200 {
		t.Fatal(w.Code)
	}
	e.Thumb = base64.StdEncoding.EncodeToString(img)
	b, _ = json.Marshal([]Event{e})
	headers["X-PA-Preview-Only"] = "1"
	p := filepath.Join(d, "thumbs")
	os.RemoveAll(p)
	if err := os.WriteFile(p, []byte("obstruction"), 0600); err != nil {
		t.Fatal(err)
	}
	if w, _ := c.do("POST", "/api/events", string(b), headers); w.Code != 500 {
		t.Fatalf("expected retry: %d", w.Code)
	}
	os.Remove(p)
	if w, _ := c.do("POST", "/api/events", string(b), headers); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if !s.lateThumbs[e.ID] {
		t.Fatal("late thumbnail not persisted")
	}
	e.ID = "abcdef123457"
	b, _ = json.Marshal([]Event{e})
	if w, _ := c.do("POST", "/api/events", string(b), headers); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if len(s.events) != 1 {
		t.Fatal("preview-only request recreated a missing event")
	}
}
