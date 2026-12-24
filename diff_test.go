package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiff(t *testing.T) {
	d := t.TempDir()
	p := func(n string) string { return filepath.Join(d, n) }
	w := func(n, s string) { os.WriteFile(p(n), []byte(s), 0600) }
	os.Mkdir(p("dir"), 0700)
	w("a", "1")
	w("b", "1")
	w("c", "1")
	w("dir/x", "1")
	base, _ := scan(d, nil)
	prev := base
	base, _ = scan(d, nil)
	step := func(want map[string]string) {
		t.Helper()
		time.Sleep(20 * time.Millisecond)
		got := map[string]string{}
		for i := 0; i < 2; i++ {
			cur, err := scan(d, prev)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range diff(base, prev, cur) {
				n, _ := filepath.Rel(d, e.Path)
				got[n] = e.Kind
			}
			prev = cur
		}
		if len(got) != len(want) {
			t.Fatalf("got %v want %v", got, want)
		}
		for k, v := range want {
			if got[k] != v {
				t.Fatalf("got %v want %v", got, want)
			}
		}
	}
	w("a", "22")
	os.Remove(p("b"))
	os.Rename(p("c"), p("c2"))
	w("new", "1")
	step(map[string]string{"a": "modify", "b": "delete", "c2": "rename", "new": "create"})
	os.Rename(p("dir"), p("dir2"))
	step(map[string]string{"dir2": "rename"})
	w("tmp", "333")
	os.Rename(p("tmp"), p("a"))
	step(map[string]string{"a": "modify"})
}
