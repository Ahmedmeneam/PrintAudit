package main

import (
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func (s *store) ensureEventIndexes() {
	last := ""
	if len(s.events) > 0 {
		last = s.events[len(s.events)-1].ID
	}
	if s.byID != nil && s.indexLen == len(s.events) && s.indexLast == last {
		return
	}
	s.byID = map[string]int{}
	s.previewByKey = map[string]string{}
	s.secondStats = map[int64]statBucket{}
	for i, e := range s.events {
		s.indexEvent(e, i)
	}
	s.indexLen = len(s.events)
	s.indexLast = last
}
func (s *store) indexEvent(e Event, i int) {
	if s.byID == nil {
		s.byID = map[string]int{}
	}
	if s.previewByKey == nil {
		s.previewByKey = map[string]string{}
	}
	s.byID[e.ID] = i
	s.indexLen = i + 1
	s.indexLast = e.ID
	if s.secondStats == nil {
		s.secondStats = map[int64]statBucket{}
	}
	now := time.Now().Unix()
	if e.Time > now-86400 && e.Time <= now+86400 {
		b := s.secondStats[e.Time]
		b.count++
		if e.Kind == "delete" {
			b.deleted++
		}
		s.secondStats[e.Time] = b
	}
	if e.PreviewKey != "" && (e.HasThumb || s.lateThumbs[e.ID]) {
		s.previewByKey[e.Device+"/"+e.PreviewKey] = e.ID
	}
}
func (s *store) eventContents(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		reply(w, 405, nil)
		return
	}
	s.Lock()
	if !s.phoneCanLocked(r, "operations") {
		s.Unlock()
		reply(w, 403, nil)
		return
	}
	s.ensureEventIndexes()
	i, ok := s.byID[r.URL.Query().Get("id")]
	if !ok {
		s.Unlock()
		reply(w, 404, nil)
		return
	}
	e := s.events[i]
	s.Unlock()
	reply(w, 200, map[string]any{"Contents": e.Contents, "ContentsCount": e.ContentsCount})
}
func (s *store) deviceAllowed(id, tok string) bool {
	s.Lock()
	defer s.Unlock()
	d := s.cfg.Devices[id]
	return d != nil && d.State != "removed" && d.State != "pending" && tok != "" && eq(d.TokenHash, sum(tok))
}

// stagePreviews durably writes the valid pictures of one upload to temporary
// files. An entry left empty falls back to the ordinary write under the lock.
func (s *store) stagePreviews(in []Event) []string {
	out := make([]string, len(in))
	dir := filepath.Join(s.dir, "thumbs")
	var wg sync.WaitGroup
	for i := range in {
		if in[i].Thumb == "" || len(in[i].Thumb) > 2*maxThumbBytes || !idRe.MatchString(in[i].ID) {
			continue
		}
		wg.Add(1)
		stageSem <- struct{}{}
		go func(i int) {
			defer func() { <-stageSem; wg.Done() }()
			b, err := base64.StdEncoding.DecodeString(in[i].Thumb)
			if err != nil || len(b) > maxThumbBytes || !validJPEG(b) || os.MkdirAll(dir, 0700) != nil {
				return
			}
			f, err := os.CreateTemp(dir, "preview-*.tmp")
			if err != nil {
				return
			}
			_, err = f.Write(b)
			if err == nil {
				err = f.Sync()
			}
			if f.Close() != nil || err != nil {
				os.Remove(f.Name())
				return
			}
			out[i] = f.Name()
		}(i)
	}
	wg.Wait()
	return out
}

var stageSem = make(chan struct{}, 64) // bound on concurrent picture writes

func (s *store) indexedLatePreview(device string, e Event, staged ...string) bool {
	if s.cfg.PreviewOff || e.Thumb == "" || e.PreviewKey == "" {
		return true
	}
	s.ensureEventIndexes()
	i, ok := s.byID[e.ID]
	if !ok {
		return true
	}
	old := s.events[i]
	if old.Device != device || old.PreviewKey != e.PreviewKey && old.Kind != "create" || old.Kind == "denied" || old.Kind == "tamper" {
		return true
	}
	if s.lateThumbs[e.ID] || old.HasThumb {
		return true
	}
	b, err := base64.StdEncoding.DecodeString(e.Thumb)
	if err != nil || !validJPEG(b) || len(b) > maxThumbBytes {
		return true
	}
	os.MkdirAll(filepath.Join(s.dir, "thumbs"), 0700)
	place := func() error {
		if len(staged) > 0 && staged[0] != "" && os.Rename(staged[0], s.thumbPath(e.ID)) == nil {
			return nil
		}
		return writePreviewAtomic(s.thumbPath(e.ID), b)
	}
	if place() == nil {
		if s.lateThumbs == nil {
			s.lateThumbs = map[string]bool{}
		}
		s.lateThumbs[e.ID] = true
		s.previewByKey[old.Device+"/"+old.PreviewKey] = e.ID
		return true
	}
	return false
}
func (s *store) indexedReusePreview(e *Event) {
	s.ensureEventIndexes()
	id := s.previewByKey[e.Device+"/"+e.PreviewKey]
	if id == "" {
		return
	}
	if b, err := os.ReadFile(s.thumbPath(id)); err == nil && validJPEG(b) {
		os.MkdirAll(filepath.Join(s.dir, "thumbs"), 0700)
		e.HasThumb = os.WriteFile(s.thumbPath(e.ID), b, 0600) == nil
	}
}

type statBucket struct{ count, deleted int }

func (s *store) dayStats(now int64) (day, dels int, hours []int) {
	s.ensureEventIndexes()
	hours = make([]int, 24)
	for at, b := range s.secondStats {
		age := max(now-at, 0)
		if age >= 86400 {
			delete(s.secondStats, at)
			continue
		}
		day += b.count
		dels += b.deleted
		hours[23-age/3600] += b.count
	}
	return
}
