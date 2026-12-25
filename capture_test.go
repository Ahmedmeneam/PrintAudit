package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMoveDeleteAndSweep(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a", "x.pdf"), filepath.Join(root, "b", "x.pdf")
	m := Meta{Size: 9, Mod: 5, ID: "7"}
	run := func(ns []fileNotice) []Event {
		x := newLiveIndex(Snap{a: m})
		mv := &mover{}
		now := time.Now()
		es := mv.pair(x.mapBatch(ns, now, func(string) (Meta, bool) { return m, true }), now)
		return append(es, mv.pair(nil, now.Add(2*time.Second))...)
	}
	if es := run([]fileNotice{{2, a}, {1, b}}); len(es) != 1 || es[0].Kind != "move" || es[0].OldPath != a || es[0].Path != b {
		t.Fatalf("move: %+v", es)
	}
	// Delete and Shift+Delete both arrive as a plain "removed" notice.
	if es := run([]fileNotice{{2, a}}); len(es) != 1 || es[0].Kind != "delete" || es[0].PreviewKey == "" {
		t.Fatalf("delete: %+v", es)
	}
	// No notice at all: the sweep records it on the second check.
	os.MkdirAll(filepath.Dir(a), 0700)
	x, missing := newLiveIndex(Snap{a: m}), map[string]bool{}
	if es := sweep(x, missing); len(es) != 0 {
		t.Fatal("reported too early")
	}
	if es := sweep(x, missing); len(es) != 1 || es[0].Kind != "delete" {
		t.Fatalf("sweep: %+v", es)
	}
}
