package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Meta struct {
	Size, Mod int64
	ID        string
	Dir       bool
}
type Snap map[string]Meta

func same(a, b Meta) bool {
	return a.Dir == b.Dir && (a.Dir || a.Size == b.Size && a.Mod == b.Mod) && a.ID == b.ID
}

// noise reports the working files design and office programs create and delete while saving.
func noise(name string) bool {
	n := strings.ToLower(name)
	if n == "thumbs.db" || n == "desktop.ini" || n == ".ds_store" {
		return true
	}
	for _, p := range []string{"~", "._", "backup_of_", "photoshop temp"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	for _, x := range []string{".tmp", ".temp", ".part", ".partial", ".crdownload", ".idlk", ".lck"} {
		if strings.HasSuffix(n, x) {
			return true
		}
	}
	return false
}

// scan lists the folder. IDs are read only for new or changed entries.
func scan(root string, known Snap) (Snap, error) {
	out := Snap{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == root {
				return err
			}
			// unreadable: keep what we knew, so it is not reported as deleted
			for k, m := range known {
				if k == p || strings.HasPrefix(k, p+string(os.PathSeparator)) {
					out[k] = m
				}
			}
			return nil
		}
		if p == root {
			return nil
		}
		if d.IsDir() && (strings.EqualFold(d.Name(), "$RECYCLE.BIN") || d.Name() == "System Volume Information") {
			return fs.SkipDir
		}
		if !d.IsDir() && noise(d.Name()) {
			return nil
		}
		i, err := d.Info()
		if err != nil {
			return nil
		}
		m := Meta{Size: i.Size(), Mod: i.ModTime().UnixNano(), Dir: d.IsDir()}
		if old, ok := known[p]; ok && old.Dir == m.Dir && (m.Dir || old.Size == m.Size && old.Mod == m.Mod) {
			m.ID = old.ID
		} else {
			m.ID = fileID(p)
		}
		out[p] = m
		return nil
	})
	return out, err
}

// diff reports changes only for paths that are identical in the last two scans (finished changing),
// and updates base for those paths.
func diff(base, prev, cur Snap) (ev []Event) {
	stable := func(p string) bool {
		a, x := prev[p]
		b, y := cur[p]
		return x == y && (!x || same(a, b))
	}
	gone, added := map[string]string{}, []string{}
	for p, m := range base {
		n, ok := cur[p]
		if stable(p) && (!ok || n.ID != m.ID) && m.ID != "" {
			gone[m.ID] = p
		}
	}
	for p, n := range cur {
		m, ok := base[p]
		if stable(p) && (!ok || !same(m, n)) {
			added = append(added, p)
		}
	}
	sort.Strings(added)
	moved := map[string]string{} // old dir -> new dir
	used := map[string]bool{}
	for _, p := range added {
		n := cur[p]
		old, renamed := gone[n.ID]
		_, existed := base[p]
		switch {
		case renamed && old != p && (n.Dir || base[old].Size == n.Size && base[old].Mod == n.Mod):
			used[old] = true
			if moved[filepath.Dir(old)] != filepath.Dir(p) || filepath.Base(old) != filepath.Base(p) {
				kind := "move"
				if filepath.Dir(old) == filepath.Dir(p) {
					kind = "rename"
				}
				ev = append(ev, Event{Kind: kind, Path: p, OldPath: old, fid: n.ID})
			}
			if n.Dir {
				moved[old] = p
			}
		case !existed:
			ev = append(ev, Event{Kind: "create", Path: p, fid: n.ID})
		case !n.Dir: // includes "safe save" (new file swapped in under the same name): the user saved it
			ev = append(ev, Event{Kind: "modify", Path: p, fid: n.ID})
		}
	}
	// children of a renamed folder are not reported one by one
	child := func(p string) bool {
		for o := range moved {
			if strings.HasPrefix(p, o+string(os.PathSeparator)) {
				return true
			}
		}
		return false
	}
	for p := range base {
		if _, ok := cur[p]; !ok && stable(p) {
			if !used[p] && !child(p) {
				ev = append(ev, Event{Kind: "delete", Path: p, fid: base[p].ID})
			}
			delete(base, p)
		}
	}
	for _, p := range added {
		base[p] = cur[p]
	}
	return ev
}
