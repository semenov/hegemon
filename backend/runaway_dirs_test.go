package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A session's folder is found once, and one that came since after a while.
func TestSessionOutputs(t *testing.T) {
	id := newUUID()
	if got := sessionOutputs(id); got != nil {
		t.Fatal(got)
	}
	dir := filepath.Join(claudeTmp(), "lunokod-test-"+id, id, "tasks")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(filepath.Dir(filepath.Dir(dir))) })
	os.WriteFile(filepath.Join(dir, "a.output"), nil, 0o600)
	if got := sessionOutputs(id); got != nil {
		t.Fatal("looked for again at once", got)
	}
	ago := func(d time.Duration) {
		outputs.Lock()
		at := outputs.dirs[id]
		at.looked = time.Now().Add(-d)
		outputs.dirs[id] = at
		outputs.Unlock()
	}
	ago(2 * outputFind)
	if got := sessionOutputs(id); len(got) != 1 {
		t.Fatal(got)
	}
	os.WriteFile(filepath.Join(dir, "b.output"), nil, 0o600)
	if got := sessionOutputs(id); len(got) != 2 { // a new command: at once
		t.Fatal(got)
	}
}
