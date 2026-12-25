package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// What the user does, as the notices Windows raises, and what must be recorded.
// Each step is a separate read, half a second apart.
func TestOperationRecords(t *testing.T) {
	r := t.TempDir()
	p, q, far := filepath.Join(r, "a.psd"), filepath.Join(r, "b.psd"), filepath.Join(r, "x", "a.psd")
	tmp, bak := filepath.Join(r, "ps12AB.tmp"), filepath.Join(r, "~a.tmp")
	n := func(a uint32, path string) fileNotice { return fileNotice{a, path} }
	cases := []struct {
		name  string
		had   bool
		steps [][]fileNotice
		want  string
	}{
		{"new or copied file, many writes", false, [][]fileNotice{{n(1, p)}, {n(3, p)}, {n(3, p)}}, "create"},
		{"plain save", true, [][]fileNotice{{n(3, p)}, {n(3, p)}}, "modify"},
		{"photoshop: temp, delete, rename", true, [][]fileNotice{{n(1, tmp)}, {n(3, tmp)}, {n(2, p)}, {n(4, tmp), n(5, p)}}, "modify"},
		{"save: original to backup, write anew", true, [][]fileNotice{{n(4, p), n(5, bak)}, {n(1, p)}, {n(3, p)}, {n(2, bak)}}, "modify"},
		{"save: delete and recreate", true, [][]fileNotice{{n(2, p)}, {n(1, p)}, {n(3, p)}}, "modify"},
		{"delete or shift+delete", true, [][]fileNotice{{n(2, p)}}, "delete"},
		{"copy another file over it", true, [][]fileNotice{{n(3, p)}, {n(3, p)}}, "replace"},
		{"delete then copy over", true, [][]fileNotice{{n(2, p)}, {n(1, p)}, {n(3, p)}}, "replace"},
		{"move another file onto it", true, [][]fileNotice{{n(2, p)}, {n(2, far)}, {n(1, p)}}, "replace"},
		{"rename another file onto it", true, [][]fileNotice{{n(2, p), n(4, q), n(5, p)}}, "replace"},
		{"rename", true, [][]fileNotice{{n(4, p), n(5, q)}}, "rename"},
		{"move to another folder", true, [][]fileNotice{{n(2, p)}, {n(1, far)}}, "move"},
	}
	m := Meta{Size: 9, Mod: 5, ID: "7"}
	for _, c := range cases {
		base := Snap{}
		if c.had {
			base[p] = m
		}
		if c.name == "move another file onto it" {
			base[far] = Meta{Size: 4, Mod: 1, ID: "8"}
		}
		if c.name == "rename another file onto it" {
			base[q] = Meta{Size: 4, Mod: 1, ID: "8"}
		}
		x, mv, now := newLiveIndex(base), &mover{}, time.Now()
		saved := now // what the file's modification time reads afterwards
		if strings.Contains(c.name, "copy") {
			saved = now.Add(-24 * time.Hour)
		}
		mv.modTime = func(string) (time.Time, bool) { return saved, true }
		var got []string
		record := func(es []Event) {
			for _, e := range es {
				got = append(got, e.Kind)
			}
		}
		for _, step := range c.steps {
			now = now.Add(500 * time.Millisecond)
			record(mv.pair(x.mapBatch(step, now, func(string) (Meta, bool) {
				after := m
				if c.name == "move another file onto it" || c.name == "rename another file onto it" {
					after = Meta{Size: 4, Mod: 1, ID: "8"}
				}
				if c.name == "plain save" || c.name == "copy another file over it" {
					after.Mod = 6 // the content really changed
				}
				return after, true
			}), now))
		}
		record(mv.pair(nil, now.Add(5*time.Second)))
		if strings.Join(got, ",") != c.want {
			t.Errorf("%s: recorded %v, want %s", c.name, got, c.want)
		}
	}
}
