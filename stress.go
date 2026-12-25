package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Built-in stress test. The manager publishes an order; every agent creates real
// files in its watched folder, so capture, previews and upload are all measured.
// These events are counted but never enter the operations log or alerts.
const stressDir = "_PA_STRESS_TEST"

type stressOrder struct {
	ID            string
	Rate, Seconds int
}

type stressDev struct {
	Name, Version string
	Created       int
	files, pics   map[string]bool
	first, last   time.Time
	Events, Pics  int
	Done          bool
}

type stressRun struct {
	stressOrder
	started time.Time
	dev     map[string]*stressDev
}

func isStress(p string) bool { return strings.Contains(p, stressDir) }

// ---- manager side (all called with the store locked) ----

func (s *store) stressOrderFor() *stressOrder {
	// Agents check in at least every 20 s; later than 40 s nobody new joins.
	if s.stress == nil || time.Since(s.stress.started) > 40*time.Second {
		return nil
	}
	return &s.stress.stressOrder
}

func (s *store) stressDevice(d *Device) *stressDev {
	if s.stress == nil {
		return nil
	}
	v := s.stress.dev[d.ID]
	if v == nil {
		v = &stressDev{Name: d.Name, files: map[string]bool{}, pics: map[string]bool{}}
		s.stress.dev[d.ID] = v
	}
	v.Version = d.AgentVersion
	return v
}

func (s *store) stressProgress(d *Device, header string) {
	var id string
	var n int
	if _, err := fmt.Sscanf(header, "%s %d", &id, &n); err == nil && s.stress != nil && id == s.stress.ID {
		s.stressDevice(d).Created = n
	}
}

func (s *store) stressCount(d *Device, e Event, hasPicture bool) {
	v := s.stressDevice(d)
	if v == nil || e.Folder || !strings.Contains(e.Path, s.stress.ID) || e.Kind == "delete" {
		return
	}
	if v.first.IsZero() {
		v.first = time.Now()
	}
	// Count each file once for its record and once for its picture.
	k := liveKey(e.Path)
	if !v.files[k] {
		v.files[k], v.last = true, time.Now()
	}
	if hasPicture && !v.pics[k] {
		v.pics[k], v.last = true, time.Now()
	}
}

func (s *store) stressH(w http.ResponseWriter, r *http.Request) {
	if r.TLS != nil { // the manager PC only
		reply(w, 403, nil)
		return
	}
	var in struct{ Rate, Seconds int }
	if r.Method == "POST" {
		if !body(r, &in) || in.Rate < 1 || in.Rate > 50 || in.Seconds < 10 || in.Seconds > 300 {
			reply(w, 400, nil)
			return
		}
	}
	s.Lock()
	defer s.Unlock()
	if r.Method == "POST" {
		s.stress = &stressRun{stressOrder{token(4), in.Rate, in.Seconds}, time.Now(), map[string]*stressDev{}}
		for _, d := range s.cfg.Devices {
			if d.State == "active" {
				s.stressDevice(d)
			}
		}
	}
	if s.stress == nil {
		reply(w, 200, map[string]any{"run": false})
		return
	}
	var list []*stressDev
	var first, last time.Time
	total := 0
	for _, v := range s.stress.dev {
		v.Events, v.Pics = len(v.files), len(v.pics)
		v.Done = time.Since(s.stress.started) > time.Duration(s.stress.Seconds+25)*time.Second && v.Created > 0 && v.Events >= v.Created && v.Pics >= v.Created
		total += v.Events
		if !v.first.IsZero() && (first.IsZero() || v.first.Before(first)) {
			first = v.first
		}
		if v.last.After(last) {
			last = v.last
		}
		list = append(list, v)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	rate := 0.0
	if d := last.Sub(first).Seconds(); d > 0 {
		rate = float64(total) / d
	}
	reply(w, 200, map[string]any{"run": true, "rate": s.stress.Rate, "seconds": s.stress.Seconds, "elapsed": int(time.Since(s.stress.started).Seconds()), "perSecond": rate, "devices": list})
}

// ---- agent side ----

var (
	stressStatus atomic.Value // "<id> <files created>"
	stressBusy   atomic.Bool
	stressSeen   sync.Map
)

// stressSample returns a 1200x900 picture as JPEG or as an uncompressed TIFF (about 3 MB).
func stressSample(tif bool) []byte {
	const w, h = 1200, 900
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = byte(x/5), byte(y/4), byte((x+y)/9), 255
		}
	}
	var b bytes.Buffer
	if !tif {
		jpeg.Encode(&b, img, nil)
		return b.Bytes()
	}
	le16 := func(v int) { b.WriteByte(byte(v)); b.WriteByte(byte(v >> 8)) }
	le32 := func(v int) { le16(v); le16(v >> 16) }
	b.WriteString("II")
	le16(42)
	le32(8)
	const tags = 9
	bits := 8 + 2 + tags*12 + 4 // the three bit depths follow the directory
	le16(tags)
	for _, t := range [][4]int{{256, 4, 1, w}, {257, 4, 1, h}, {258, 3, 3, bits}, {259, 3, 1, 1}, {262, 3, 1, 2}, {273, 4, 1, bits + 6}, {277, 3, 1, 3}, {278, 4, 1, h}, {279, 4, 1, w * h * 3}} {
		le16(t[0])
		le16(t[1])
		le32(t[2])
		le32(t[3])
	}
	le32(0)
	le16(8)
	le16(8)
	le16(8)
	for i := 0; i < len(img.Pix); i += 4 {
		b.Write(img.Pix[i : i+3])
	}
	return b.Bytes()
}

// startStress runs an order once. Half the files are JPEG, half TIFF.
func startStress(folder string, o stressOrder, keep time.Duration) {
	if _, done := stressSeen.LoadOrStore(o.ID, true); done || o.Rate < 1 || o.Rate > 50 || o.Seconds > 300 || !idSafe(o.ID) || !stressBusy.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer stressBusy.Store(false)
		dir := filepath.Join(folder, stressDir)
		if os.MkdirAll(dir, 0700) != nil {
			return
		}
		samples := [][]byte{stressSample(false), stressSample(true)}
		n := 0
		tick := time.NewTicker(time.Second / time.Duration(o.Rate))
		for end := time.Now().Add(time.Duration(o.Seconds) * time.Second); time.Now().Before(end); <-tick.C {
			p := filepath.Join(dir, fmt.Sprintf("%s-%05d%s", o.ID, n, []string{".jpg", ".tif"}[n%2]))
			// Written under a working name first, so each file appears complete.
			if os.WriteFile(p+".tmp", samples[n%2], 0600) == nil && os.Rename(p+".tmp", p) == nil {
				n++
				stressStatus.Store(fmt.Sprintf("%s %d", o.ID, n))
			}
		}
		tick.Stop()
		time.Sleep(keep) // previews need the files to exist
		os.RemoveAll(dir)
	}()
}

func idSafe(s string) bool {
	return len(s) > 0 && len(s) <= 32 && strings.Trim(s, "0123456789abcdef") == ""
}
