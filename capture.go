package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Windows reports a move between folders as "removed" then "added". A delete is
// therefore held briefly; if the same file (same file ID) shows up elsewhere,
// the pair is recorded as one move.
const moveWindow = 1500 * time.Millisecond

// Programs save in several steps (delete and recreate, rename to a temp name and
// back, many writes), and Windows reports a move between folders as "removed"
// then "added". Events are held until their file is quiet, then recorded as the
// one thing the user did.
const settleWindow = 1500 * time.Millisecond
const maxBusy = 2 * time.Minute // longest wait for a file that is still being written

type heldEvent struct {
	e           Event
	first, last time.Time
}

type mover struct {
	held    []*heldEvent
	modTime func(string) (time.Time, bool) // replaced in tests
}

// A save stamps the file with the current time. A copy keeps the source's older
// time, so old content arriving on an existing name is a replacement.
const copiedAge = 2 * time.Minute

func (m *mover) copiedOver(e Event) bool {
	stat := m.modTime
	if stat == nil {
		stat = func(p string) (time.Time, bool) {
			i, err := os.Stat(p)
			if err != nil {
				return time.Time{}, false
			}
			return i.ModTime(), true
		}
	}
	at, ok := stat(e.Path)
	return ok && time.Unix(e.Time, 0).Sub(at) > copiedAge
}

// replacement handles another file moved or renamed onto an existing name.
func (m *mover) replacement(e Event, now time.Time) bool {
	if e.Folder || e.Kind != "create" && e.Kind != "rename" && e.Kind != "move" {
		return false
	}
	k, target, source := liveKey(e.Path), -1, -1
	for i, h := range m.held {
		switch {
		case h.e.Kind != "delete" || h.e.Folder:
		case liveKey(h.e.Path) == k:
			target = i
		case e.Kind == "create" && samePhysical(h.e, e):
			source = i
		}
	}
	// A new file under this name needs a known source; otherwise it is a save.
	if target < 0 || e.Kind == "create" && source < 0 {
		return false
	}
	if source >= 0 {
		e.OldPath = m.held[source].e.Path
	}
	e.Kind = "replace"
	m.held[target].e, m.held[target].last = e, now
	if source >= 0 {
		m.held = append(m.held[:source], m.held[source+1:]...)
	}
	return true
}

func samePhysical(d, c Event) bool {
	if d.fid == "" || d.fid != c.fid || d.Folder != c.Folder || liveKey(d.Path) == liveKey(c.Path) {
		return false
	}
	// A reused file ID must not join two unrelated files.
	return d.Folder || d.PreviewKey == c.PreviewKey || strings.EqualFold(filepath.Base(d.Path), filepath.Base(c.Path))
}

func (m *mover) add(e Event, now time.Time) {
	if m.replacement(e, now) {
		return
	}
	k := liveKey(e.Path)
	for i := len(m.held) - 1; i >= 0; i-- {
		h := m.held[i]
		if liveKey(h.e.Path) != k || e.Folder || h.e.Folder {
			continue
		}
		switch {
		case h.e.Kind == "delete" && e.Kind == "create": // saved by replacing the file
			e.Kind = "modify"
			h.e, h.last = e, now
			for j := i - 1; j >= 0; j-- { // an earlier write of the same save
				if m.held[j].e.Kind == "modify" && liveKey(m.held[j].e.Path) == k {
					m.held = append(m.held[:j], m.held[j+1:]...)
				}
			}
			return
		case (h.e.Kind == "create" || h.e.Kind == "modify" || h.e.Kind == "replace") && (e.Kind == "modify" || e.Kind == "create"):
			if e.PreviewKey != "" {
				h.e.PreviewKey = e.PreviewKey
			}
			h.last = now
			return
		}
		break
	}
	if e.Kind == "create" || e.Kind == "delete" { // the other half of a move
		other := map[string]string{"create": "delete", "delete": "create"}[e.Kind]
		for _, h := range m.held {
			if h.e.Kind != other {
				continue
			}
			del, add := h.e, e
			if e.Kind == "delete" {
				del, add = e, h.e
			}
			if samePhysical(del, add) {
				add.Kind, add.OldPath = "move", del.Path
				if strings.EqualFold(filepath.Dir(del.Path), filepath.Dir(add.Path)) {
					add.Kind = "rename"
				}
				h.e, h.last = add, now
				return
			}
		}
	}
	m.held = append(m.held, &heldEvent{e, now, now})
}

// pair takes new events and returns those whose files have settled.
func (m *mover) pair(es []Event, now time.Time) []Event {
	for _, e := range es {
		if strings.Contains(strings.ToLower(e.Path), "$recycle.bin") {
			continue // the delete from the original place is the record
		}
		if e.Time == 0 {
			e.Time = now.Unix()
		}
		m.add(e, now)
	}
	var out []Event
	waiting := map[string]bool{} // keeps one file's events in order
	keep := m.held[:0]
	for _, h := range m.held {
		e, k := h.e, liveKey(h.e.Path)
		written := e.Kind == "create" || e.Kind == "modify" || e.Kind == "replace"
		if waiting[k] || now.Sub(h.last) < settleWindow || written && !e.Folder && now.Sub(h.first) < maxBusy && fileBeingWritten(e.Path) {
			waiting[k] = true
			keep = append(keep, h)
			continue
		}
		if written && e.PreviewKey != "" { // picture the finished file
			if key := currentPreviewKey(e.Path); key != "" {
				e.PreviewKey = key
			}
		}
		if e.Kind == "modify" && !e.Folder && m.copiedOver(e) {
			e.Kind = "replace"
		}
		out = append(out, e)
	}
	m.held = keep
	return out
}

// sweep is the safety net for deletes Windows never reported: a known file that
// is missing on two checks in a row is recorded as deleted.
func sweep(x *liveIndex, missing map[string]bool) []Event {
	var gone []string
	now := map[string]bool{}
	for p := range x.files {
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			if missing[p] {
				gone = append(gone, p)
			} else {
				now[p] = true
			}
		}
	}
	for p := range missing {
		delete(missing, p)
	}
	for p := range now {
		missing[p] = true
	}
	sort.Strings(gone) // parents before children
	var es []Event
	for _, p := range gone {
		m, ok := x.lookup(p)
		if !ok {
			continue // removed with its folder
		}
		e := eventMeta("delete", p, m)
		if m.Dir {
			e.Contents, e.ContentsCount = folderEntries(x.files, p)
		}
		x.remove(p, m.Dir)
		if !noise(filepath.Base(p)) {
			es = append(es, e)
		}
	}
	return es
}
