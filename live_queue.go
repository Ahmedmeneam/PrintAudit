package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const liveBatchLimit = 12 << 20

var onStress func(stressOrder) // set by the running agent
const maxBatchEvents = 200

type liveQueue struct {
	dir  string
	mu   sync.Mutex
	last int64
}

func (q *liveQueue) put(es []Event) error {
	if len(es) == 0 {
		return nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if err := os.MkdirAll(q.dir, 0700); err != nil {
		return err
	}
	n := time.Now().UnixNano()
	if n <= q.last {
		n = q.last + 1
	}
	q.last = n
	return save(filepath.Join(q.dir, fmt.Sprintf("%020d-%s.json", n, token(5))), es)
}
func (q *liveQueue) files() []string {
	p, _ := filepath.Glob(filepath.Join(q.dir, "*.json"))
	sort.Strings(p)
	return p
}
func (q *liveQueue) batch() (files []string, es []Event, err error) { return q.batchReady(0) }
func (q *liveQueue) batchReady(delay time.Duration) (files []string, es []Event, err error) {
	size := 2
	for _, p := range q.files() {
		if delay > 0 {
			if st, e := os.Stat(p); e != nil {
				continue
			} else if time.Since(st.ModTime()) < delay {
				break
			}
		}
		var a []Event
		if err = load(p, &a); err != nil {
			return nil, nil, err
		}
		b, e := json.Marshal(a)
		if e != nil {
			return nil, nil, e
		}
		if len(files) > 0 && (len(es)+len(a) > maxBatchEvents || size+len(b) > liveBatchLimit) {
			break
		}
		if len(b) > liveBatchLimit {
			return nil, nil, fmt.Errorf("queue item exceeds request limit: %s", p)
		}
		files = append(files, p)
		es = append(es, a...)
		size += len(b)
		if len(es) >= maxBatchEvents {
			break
		}
	}
	return files, es, nil
}
func liveLog(dir, msg string) {
	f, e := os.OpenFile(filepath.Join(dir, "agent-errors.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e == nil {
		fmt.Fprintln(f, time.Now().Format(time.RFC3339), msg)
		f.Close()
	}
}
func liveSubmit(q *liveQueue, c agentCfg, dir string, es []Event) {
	var group []Event
	size := 2
	flush := func() {
		if len(group) == 0 {
			return
		}
		for {
			if e := q.put(group); e == nil {
				break
			} else {
				liveLog(dir, "queue write failed: "+e.Error())
				time.Sleep(time.Second)
			}
		}
		group = nil
		size = 2
	}
	for _, e := range es {
		if e.ID == "" {
			e.ID = token(12)
		}
		e.Device = c.DeviceID
		if e.Time == 0 {
			e.Time = time.Now().Unix()
		}
		if e.Certainty == "" {
			e.Certainty = "Unknown"
		}
		e.TF = e.PreviewKey
		if e.TF != "" && !retryPreviewType(e.Path) {
			e.TF = ""
			e.PreviewKey = ""
		}
		b, _ := json.Marshal(e)
		if len(group) >= maxBatchEvents || size+len(b)+1 > liveBatchLimit {
			flush()
		}
		group = append(group, e)
		size += len(b) + 1
	}
	flush()
}

type liveEvidence struct{ records map[string][]record }

func newLiveEvidence(rs []record) *liveEvidence {
	v := &liveEvidence{records: map[string][]record{}}
	for _, r := range rs {
		v.records[liveKey(r.path)] = append(v.records[liveKey(r.path)], r)
	}
	return v
}
func (v *liveEvidence) source(e Event) (string, string, string) {
	if v == nil {
		return "", "", "Unknown"
	}
	src := map[string]record{}
	check := func(p string, mask uint32) {
		if p == "" {
			return
		}
		for _, r := range v.records[liveKey(p)] {
			if r.failed || r.source == "" || r.at.Unix() < e.Time-3 || r.at.Unix() > e.Time+3 || mask != 0 && r.mask&mask == 0 {
				continue
			}
			src[r.source] = r
		}
	}
	mask := uint32(0)
	if e.Kind == "delete" {
		mask = 0x10040
	}
	check(e.Path, mask)
	check(e.OldPath, mask)
	c := "Verified"
	if len(src) == 0 && e.Kind == "delete" {
		check(parentOf(e.Path), 0x10040)
		c = "Inferred"
	}
	if len(src) == 1 {
		for _, r := range src {
			return r.source, r.host, c
		}
	}
	return "", "", "Unknown"
}

// Merge repeated Photoshop create/delete cycles only with evidence of one process and logon.
func (v *liveEvidence) normalize(es []Event) []Event {
	if v == nil {
		return es
	}
	byPath := map[string][]int{}
	for i, e := range es {
		if !e.Folder && (e.Kind == "create" || e.Kind == "delete") {
			byPath[liveKey(e.Path)] = append(byPath[liveKey(e.Path)], i)
		}
	}
	skip := map[int]bool{}
	for p, idx := range byPath {
		if len(idx) < 3 || len(idx)%2 == 0 {
			continue
		}
		good := true
		for j, i := range idx {
			if (j%2 == 0 && es[i].Kind != "create") || (j%2 == 1 && es[i].Kind != "delete") {
				good = false
				break
			}
		}
		if !good {
			continue
		}
		first, last := es[idx[0]], es[idx[len(idx)-1]]
		if last.Time-first.Time > 10 {
			continue
		}
		who := ""
		var wr, del bool
		for _, r := range v.records[p] {
			if r.failed || r.at.Unix() < first.Time-2 || r.at.Unix() > last.Time+2 || r.mask&0x10006 == 0 {
				continue
			}
			if !strings.EqualFold(filepath.Base(strings.ReplaceAll(r.process, `\`, "/")), "photoshop.exe") || r.pid == "" || r.logon == "" {
				good = false
				break
			}
			id := r.pid + "/" + r.logon
			if who != "" && who != id {
				good = false
				break
			}
			who = id
			wr = wr || r.mask&6 != 0
			del = del || r.mask&0x10000 != 0
		}
		if good && wr && del {
			for _, i := range idx[:len(idx)-1] {
				skip[i] = true
			}
		}
	}
	var out []Event
	for i, e := range es {
		if !skip[i] {
			out = append(out, e)
		}
	}
	return out
}
func stringsEqualPath(a, b string) bool { return a != "" && b != "" && liveKey(a) == liveKey(b) }

func runLiveAgent(c agentCfg, dir string) {
	q := &liveQueue{dir: filepath.Join(dir, "queue-v163", "events")}
	pq := &liveQueue{dir: filepath.Join(dir, "queue-v163", "previews")}
	th := startThumbs(dir)
	// Move legacy unsent batches without changing their IDs. Never remove the source before fsync.
	for _, m := range []struct {
		name string
		dest *liveQueue
	}{{"queue.json", q}, {"preview-queue.json", pq}} {
		p := filepath.Join(dir, m.name)
		var es []Event
		if load(p, &es) == nil && len(es) > 0 {
			liveSubmit(m.dest, c, dir, es)
			os.Rename(p, p+".migrated")
		}
	}
	var evidence atomic.Pointer[liveEvidence]
	go func() {
		a := newAudit(c.Folder)
		for {
			a.read()
			evidence.Store(newLiveEvidence(a.recs))
			liveSubmit(q, c, dir, a.denied())
			time.Sleep(2 * time.Second)
		}
	}()
	go liveSend(c, dir, q, pq, th, &evidence)
	go livePreviews(c, dir, pq, th)
	os.RemoveAll(filepath.Join(c.Folder, stressDir)) // left over from an interrupted stress test
	sp := filepath.Join(dir, "snapshot.json")
	var old Snap
	load(sp, &old)
	for {
		base, err := scan(c.Folder, old)
		if err != nil {
			liveLog(dir, err.Error())
			time.Sleep(2 * time.Second)
			continue
		}
		if old != nil {
			liveSubmit(q, c, dir, diff(old, base, base))
		}
		old = base
		break
	}
	idx := newLiveIndex(old)
	if err := save(sp, idx.files); err != nil {
		liveLog(dir, err.Error())
	}
	// Seed existing files slowly, on a private list, without blocking capture.
	jobs := []thumbJob{}
	for p, m := range idx.files {
		if key := previewKey(p, m); key != "" && retryPreviewType(p) {
			jobs = append(jobs, thumbJob{path: p, fid: key})
		}
	}
	go func() {
		for _, j := range jobs {
			th.addSlow(j)
			time.Sleep(100 * time.Millisecond)
		}
	}()
	notices := make(chan []fileNotice, 4096)
	fault := make(chan error, 1)
	resume := make(chan struct{})
	go func() {
		for {
			err := watchRaw(c.Folder, func(ns []fileNotice) { notices <- ns })
			fault <- err
			<-resume
		}
	}()
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	sweeper := time.NewTicker(15 * time.Second)
	defer sweeper.Stop()
	missing := map[string]bool{}
	moves := &mover{}
	onStress = func(o stressOrder) { startStress(c.Folder, o, 4*time.Minute) }
	submit := func(es []Event) {
		liveSubmit(q, c, dir, es)
		for _, e := range es {
			if e.PreviewKey != "" && e.Kind != "delete" && retryPreviewType(e.Path) {
				th.add(e.Path, e.PreviewKey, false)
			}
		}
	}
	checkpoint := time.NewTicker(30 * time.Second)
	defer checkpoint.Stop()
	var pending []fileNotice
	flush := func() {
		var es []Event
		if len(pending) > 0 {
			es = idx.mapBatch(pending, time.Now(), nil)
			pending = nil
			for i := range es {
				es[i].Time = time.Now().Unix()
			}
		} else if idx.old != "" && time.Since(idx.oldAt) > time.Second {
			p := idx.old
			idx.old = ""
			m, ok := idx.lookup(p)
			e := eventMeta("delete", p, m)
			if !ok {
				e.PreviewKey = ""
			}
			if m.Dir {
				e.Contents, e.ContentsCount = folderEntries(idx.files, p)
			}
			idx.remove(p, m.Dir)
			if !noise(filepath.Base(p)) {
				es = []Event{e}
			}
		}
		for _, e := range es { // picture at once; the record waits for the file to settle
			if e.PreviewKey != "" && e.Kind != "delete" && retryPreviewType(e.Path) {
				th.add(e.Path, e.PreviewKey, false)
			}
		}
		submit(moves.pair(es, time.Now()))
	}
	for {
		select {
		case ns := <-notices:
			pending = append(pending, ns...)
			if len(pending) >= 4096 {
				flush()
			}
		case <-tick.C:
			flush()
		case <-sweeper.C:
			if len(pending) == 0 && len(notices) == 0 {
				submit(moves.pair(sweep(idx, missing), time.Now()))
			}
		case <-checkpoint.C:
			flush()
			if e := save(sp, idx.files); e != nil {
				liveLog(dir, e.Error())
			}
		case err := <-fault:
			// Explicitly report that the native stream may have lost changes. Recover the final state,
			// not fictional intermediate changes. The watcher is restarted after reconciliation.
			for len(notices) > 0 {
				pending = append(pending, (<-notices)...)
			}
			flush()
			liveLog(dir, "WATCH GAP: "+err.Error())
			liveSubmit(q, c, dir, []Event{{Kind: "gap", Path: c.Folder, Certainty: "Unknown"}})
			for {
				cur, e := scan(c.Folder, idx.files)
				if e == nil {
					ev := diff(idx.files, cur, cur)
					liveSubmit(q, c, dir, ev)
					idx = newLiveIndex(cur)
					save(sp, idx.files)
					break
				}
				time.Sleep(2 * time.Second)
			}
			time.Sleep(time.Second)
			resume <- struct{}{}
		}
	}
}

func livePost(client *http.Client, c agentCfg, host string, es []Event, backlog ...int) (int, int, bool, int) {
	b, err := json.Marshal(es)
	if err != nil {
		return 0, 0, false, 0
	}
	if es == nil {
		b = []byte("[]")
	}
	req, err := http.NewRequest("POST", c.Server+"/api/events", bytes.NewReader(b))
	if err != nil {
		return 0, 0, false, 0
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("X-Device", c.DeviceID)
	req.Header.Set("X-PA-Host", host)
	if len(backlog) > 0 && backlog[0] >= 0 {
		req.Header.Set("X-PA-Version", version)
		req.Header.Set("X-PA-Queue-Batches", strconv.Itoa(backlog[0]))
		if len(backlog) > 1 {
			req.Header.Set("X-PA-Preview-Batches", strconv.Itoa(backlog[1]))
		}
	}
	if v, ok := stressStatus.Load().(string); ok {
		req.Header.Set("X-PA-Stress", v)
	}
	if len(backlog) > 0 && backlog[0] == -1 {
		req.Header.Set("X-PA-Preview-Only", "1")
	}
	r, err := client.Do(req)
	if err != nil {
		return 0, 0, false, 0
	}
	defer r.Body.Close()
	retry, _ := strconv.Atoi(r.Header.Get("Retry-After"))
	var out struct {
		Preview bool
		MaxMB   int
		Stress  *stressOrder
	}
	json.NewDecoder(r.Body).Decode(&out)
	if out.Stress != nil && onStress != nil && r.StatusCode == 200 {
		onStress(*out.Stress)
	}
	return r.StatusCode, retry, out.Preview, out.MaxMB
}

type preparedBatch struct {
	Files  []string
	Events []Event
}

func liveSend(c agentCfg, dir string, q, pq *liveQueue, th *thumbs, evidence *atomic.Pointer[liveEvidence]) {
	client := pinned(c.Pin, nil)
	host, _ := os.Hostname()
	last := time.Time{}
	fails := 0
	path := filepath.Join(dir, "queue-v163", "prepared.json")
	for {
		var prep preparedBatch
		err := load(path, &prep)
		if err != nil && !os.IsNotExist(err) {
			liveLog(dir, "prepared queue unreadable: "+err.Error())
			time.Sleep(time.Second)
			continue
		}
		if os.IsNotExist(err) {
			files, es, e := q.batchReady(3 * time.Second)
			if e != nil {
				liveLog(dir, e.Error())
				time.Sleep(time.Second)
				continue
			}
			if len(files) == 0 && time.Since(last) < 20*time.Second {
				time.Sleep(200 * time.Millisecond)
				continue
			}
			v := evidence.Load()
			es = v.normalize(es)
			for i := range es {
				e := &es[i]
				if e.Source == "" && e.Kind != "gap" {
					e.Source, e.SourceHost, e.Certainty = v.source(*e)
				}
				e.Thumb = ""
			}
			prep = preparedBatch{files, es}
			if len(files) > 0 {
				if e := save(path, prep); e != nil {
					liveLog(dir, e.Error())
					time.Sleep(time.Second)
					continue
				}
			}
		}
		status, retry, on, mb := livePost(client, c, host, prep.Events, len(q.files()), len(pq.files()))
		if status != 200 {
			fails = min(fails+1, 5)
			wait := time.Duration(max(max(retry, 1), 1<<fails)) * time.Second
			liveLog(dir, fmt.Sprintf("event upload status %d, retry", status))
			time.Sleep(wait + time.Duration(rand.Intn(500))*time.Millisecond)
			continue
		}
		fails = 0
		last = time.Now()
		th.on.Store(on)
		if mb > 0 {
			th.maxMB.Store(int64(mb))
		}
		if on {
			var ps []Event
			for _, e := range prep.Events {
				if e.TF != "" && retryPreviewType(e.Path) {
					e.Contents = nil
					e.ContentsCount = 0
					ps = append(ps, e)
				}
			}
			liveSubmit(pq, c, dir, ps)
		}
		removed := true
		for _, p := range prep.Files {
			if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
				liveLog(dir, e.Error())
				removed = false
			}
		}
		if len(prep.Files) > 0 && removed {
			if e := os.Remove(path); e != nil && !os.IsNotExist(e) {
				liveLog(dir, e.Error())
			}
		}
		if !removed {
			time.Sleep(time.Second)
		}
	}
}

// Independent durable preview jobs. Unavailable versions remain pending for one day;
// never attach an image of a different file version to an old event.
func livePreviews(c agentCfg, dir string, q *liveQueue, th *thumbs) {
	client := pinned(c.Pin, nil)
	host, _ := os.Hostname()
	cursor := 0
	for {
		if !th.on.Load() {
			time.Sleep(2 * time.Second)
			continue
		}
		files := q.files()
		if len(files) == 0 {
			time.Sleep(250 * time.Millisecond)
			continue
		}
		count := min(256, len(files))
		start := cursor % len(files)
		cursor = start
		// Collect ready images across spool files into a bounded HTTP batch. Persist
		// original spool files until all selected images have been acknowledged.
		type update struct {
			path    string
			remain  []Event
			changed bool
		}
		var updates []update
		var send []Event
		now := time.Now().Unix()
		size := 0
		for i := 0; i < count; i++ {
			if len(send) >= maxBatchEvents || size > 8<<20 {
				break
			}
			p := files[(start+i)%len(files)]
			cursor = (start + i + 1) % len(files)
			var es []Event
			if load(p, &es) != nil {
				liveLog(dir, "unreadable preview job "+p)
				continue
			}
			u := update{path: p}
			for _, e := range es {
				if len(send) < maxBatchEvents && size < 8<<20 {
					if b, er := os.ReadFile(th.file(e.TF)); er == nil && len(b) <= maxThumbBytes && validJPEG(b) {
						e.Thumb = base64.StdEncoding.EncodeToString(b)
						send = append(send, e)
						raw, _ := json.Marshal(e)
						size += len(raw) + 1
						u.changed = true
						continue
					}
				}
				// A file seen while it was still being copied has a new version by now:
				// for its creation, the finished file's picture is the right one.
				if e.Kind == "create" && now-e.Time < 600 && !fileBeingWritten(e.Path) {
					if k := currentPreviewKey(e.Path); k != "" && k != e.TF {
						if b, er := os.ReadFile(th.file(e.TF)); er != nil || !validJPEG(b) {
							e.PreviewKey, e.TF, u.changed = k, k, true
							th.add(e.Path, k, false)
							u.remain = append(u.remain, e)
							continue
						}
					}
				}
				if now-e.Time > 86400 {
					if b, er := os.ReadFile(th.file(e.TF)); er != nil || !validJPEG(b) || len(b) > maxThumbBytes {
						u.changed = true
						liveLog(dir, "preview expired (no valid image): "+e.ID)
						continue
					}
				}
				if currentPreviewKey(e.Path) == e.TF {
					th.add(e.Path, e.TF, false)
				}
				u.remain = append(u.remain, e)
			}
			if u.changed {
				updates = append(updates, u)
			}
		}
		if len(send) > 0 {
			status, _, on, mb := livePost(client, c, host, send, -1)
			if status != 200 {
				time.Sleep(time.Second)
				continue
			}
			th.on.Store(on)
			if mb > 0 {
				th.maxMB.Store(int64(mb))
			}
			if !on {
				time.Sleep(time.Second)
				continue
			}
		}
		for _, u := range updates {
			if len(u.remain) == 0 {
				if e := os.Remove(u.path); e != nil && !os.IsNotExist(e) {
					liveLog(dir, e.Error())
				}
			} else if e := save(u.path, u.remain); e != nil {
				liveLog(dir, e.Error())
			}
		}
		if len(send) == 0 {
			time.Sleep(500 * time.Millisecond)
		}
	}
}
