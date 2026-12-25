package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The index is owned only by the capture loop. Missing files can still generate create/delete events.
type liveIndex struct {
	files     Snap
	old       string
	oldAt     time.Time
	created   map[string]time.Time
	removed   Snap
	removedAt map[string]time.Time
}

func liveKey(p string) string { return strings.ToLower(filepath.Clean(p)) }
func liveStat(p string) (Meta, bool) {
	s, e := os.Stat(p)
	if e != nil {
		return Meta{}, false
	}
	return Meta{Size: s.Size(), Mod: s.ModTime().UnixNano(), Dir: s.IsDir(), ID: fileID(p)}, true
}
func (x *liveIndex) lookup(p string) (Meta, bool) { m, ok := x.files[p]; return m, ok }
func (x *liveIndex) remove(p string, dir bool) {
	delete(x.files, p)
	if dir {
		for k := range x.files {
			if isChild(k, p) {
				delete(x.files, k)
			}
		}
	}
}
func isChild(p, root string) bool {
	return strings.HasPrefix(liveKey(p), liveKey(root)+string(filepath.Separator))
}
func (x *liveIndex) addMeta(p string, m Meta, ok bool) {
	if ok {
		x.files[p] = m
	}
}
func newLiveIndex(base Snap) *liveIndex {
	if base == nil {
		base = Snap{}
	}
	return &liveIndex{files: base, created: map[string]time.Time{}, removed: Snap{}, removedAt: map[string]time.Time{}}
}
func eventMeta(kind, p string, m Meta) Event {
	return Event{Kind: kind, Path: p, Folder: m.Dir, PreviewKey: previewKey(p, m), fid: m.ID}
}

// One short burst of OS notifications. Keep explicit create/delete cycles; coalesce only
// duplicate metadata writes and proven temp-file replacement sequences. Folder summaries retain children.
func (x *liveIndex) mapBatch(ns []fileNotice, now time.Time, stat func(string) (Meta, bool)) []Event {
	realFS := stat == nil
	if stat == nil {
		stat = liveStat
	}
	var es []Event
	before := map[string]Meta{}
	removed := x.removed
	for p, t := range x.removedAt {
		if now.Sub(t) > 30*time.Second {
			delete(x.removed, p)
			delete(x.removedAt, p)
		}
	}
	for _, n := range ns {
		if m, ok := x.lookup(n.path); ok {
			before[n.path] = m
		}
	}
	for p, t := range x.created {
		if now.Sub(t) > 3*time.Second {
			delete(x.created, p)
		}
	}
	for _, n := range ns {
		p := n.path
		k := liveKey(p)
		old, known := x.lookup(p)
		var m Meta
		var ok bool
		if n.action != 2 && n.action != 4 {
			m, ok = stat(p)
		}
		if x.old != "" && n.action != 5 {
			o := x.old
			x.old = ""
			om, _ := x.lookup(o)
			if !noise(filepath.Base(o)) {
				e := eventMeta("delete", o, om)
				if om.Dir {
					e.Contents, e.ContentsCount = folderEntries(x.files, o)
				}
				es = append(es, e)
			}
			x.remove(o, om.Dir)
		}
		switch n.action {
		case 1:
			if ok {
				x.addMeta(p, m, true)
				if m.Dir && realFS {
					if tree, err := scan(p, nil); err == nil {
						for k, v := range tree {
							x.files[k] = v
						}
					}
				}
			} else if !known {
				x.files[p] = Meta{}
			}
			x.created[k] = now
			delete(x.removed, p)
			delete(x.removedAt, p)
			if !noise(filepath.Base(p)) {
				e := eventMeta("create", p, m)
				if !ok {
					e.PreviewKey = ""
				}
				es = append(es, e)
			}
		case 2:
			// Child deletes may arrive before their parent. Preserve their prior metadata.
			if known {
				removed[p] = old
				x.removedAt[p] = now
			}
			if old.Dir {
				for q, v := range x.files {
					if isChild(q, p) {
						removed[q] = v
						x.removedAt[q] = now
					}
				}
			}
			e := eventMeta("delete", p, old)
			if !known {
				e.PreviewKey = ""
			}
			if old.Dir {
				e.Contents, e.ContentsCount = folderEntries(removed, p)
			}
			x.remove(p, old.Dir)
			delete(x.created, k)
			if !noise(filepath.Base(p)) {
				es = append(es, e)
			}
		case 3:
			if !ok || m.Dir || noise(filepath.Base(p)) {
				continue
			}
			x.addMeta(p, m, true)
			if known && same(old, m) {
				continue
			}
			if _, newFile := x.created[k]; newFile && fileBeingWritten(p) {
				continue
			}
			e := eventMeta("modify", p, m)
			es = append(es, e)
		case 4:
			x.old = p
			x.oldAt = now
		case 5:
			from := x.old
			x.old = ""
			if from == "" {
				x.addMeta(p, m, ok)
				if !noise(filepath.Base(p)) {
					es = append(es, eventMeta("create", p, m))
				}
				continue
			}
			prior, _ := x.lookup(from)
			if !ok {
				m = prior
			}
			if prior.Dir {
				m.Dir = true
			}
			kind := "rename"
			if !strings.EqualFold(filepath.Dir(from), filepath.Dir(p)) {
				kind = "move"
			}
			e := eventMeta(kind, p, m)
			e.OldPath = from
			if m.Dir {
				e.Contents, e.ContentsCount = folderEntries(x.files, from)
				children := Snap{}
				for q, v := range x.files {
					if isChild(q, from) {
						children[p+q[len(from):]] = v
						delete(x.files, q)
					}
				}
				for q, v := range children {
					x.files[q] = v
				}
			}
			delete(x.files, from)
			x.files[p] = m
			delete(x.created, liveKey(from))
			if noise(filepath.Base(p)) {
				if !noise(filepath.Base(from)) {
					e.Kind = "delete"
					e.Path = from
					e.OldPath = ""
					e.PreviewKey = previewKey(from, prior)
					es = append(es, e)
				}
				continue
			}
			if noise(filepath.Base(from)) {
				e.Kind = "create"
				e.OldPath = ""
				if _, was := before[p]; was {
					e.Kind = "modify"
				}
				for i := len(es) - 1; i >= 0; i-- {
					if es[i].Path == p && es[i].Kind == "delete" {
						es = append(es[:i], es[i+1:]...)
						e.Kind = "modify"
						break
					}
				}
			}
			es = append(es, e)
		}
	}
	// Fill folder creation details and collapse only children of the same directory operation in this burst.
	for i := range es {
		e := &es[i]
		if e.Folder && e.Kind == "create" {
			e.Contents, e.ContentsCount = folderEntries(x.files, e.Path)
		}
	}
	type parentList struct {
		i     int
		e     Event
		paths map[string]bool
	}
	var parents []parentList
	for i, e := range es {
		if e.Folder && len(e.Contents) > 0 {
			p := parentList{i: i, e: e, paths: map[string]bool{}}
			for _, f := range e.Contents {
				p.paths[liveKey(filepath.Join(e.Path, f.Path))] = true
			}
			parents = append(parents, p)
		}
	}
	var out []Event
	for i, e := range es {
		covered := false
		for _, parent := range parents {
			if i == parent.i || parent.e.Kind != e.Kind || !parent.paths[liveKey(e.Path)] {
				continue
			}
			if (e.Kind == "move" || e.Kind == "rename") && !isChild(e.OldPath, parent.e.OldPath) {
				continue
			}
			covered = true
			break
		}
		if !covered {
			out = append(out, e)
		}
	}
	// A final stat cannot identify an older incarnation of the same path. Do not attach
	// the final version's picture to operations preceding a delete or recreation.
	invalid := map[string]bool{}
	for i := len(out) - 1; i >= 0; i-- {
		e := &out[i]
		k := liveKey(e.Path)
		if invalid[k] && e.Kind != "delete" {
			e.PreviewKey = ""
		}
		if e.Kind == "delete" || e.Kind == "create" {
			invalid[k] = true
		}
	}
	return out
}
