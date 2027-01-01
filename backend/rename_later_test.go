package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Asked for while somebody works in the project, it's done once they have ended, and is kept until then.
func TestRenameLater(t *testing.T) {
	focusSetup(t)
	folder := filepath.Join(cfg.ProjectsDir, "rough")
	os.MkdirAll(folder, 0o755)
	os.MkdirAll(filepath.Join(cfg.ProjectsDir, "taken"), 0o755)
	c := addChat("aaaaaaaa-later", "rough")
	status := func(s string) { c.mu.Lock(); c.setStatus(s, ""); c.mu.Unlock() }
	for _, bad := range [][2]string{{"rough", "taken"}, {"nobody", "grown"}, {"rough", "a/b"}, {"rough", ""}} {
		if out, err := renameLater(bad[0], bad[1]); err == nil {
			t.Fatal(bad, out)
		}
	}
	status("working")
	if _, err := renameLater("rough", "grown"); err != nil {
		t.Fatal(err)
	}
	renamesDue()
	if !isDir(folder) || readRenames()["rough"] != "grown" {
		t.Fatal("it's at work there, and the name has to wait")
	}
	status("idle")
	renamesDue()
	if isDir(folder) || !isDir(filepath.Join(cfg.ProjectsDir, "grown")) || chatOf("grown") != c || len(readRenames()) != 0 {
		t.Fatal("not renamed when it was quiet")
	}
	renameLater("grown", "other")
	renameLater("grown", "grown")
	renamesDue()
	if chatOf("grown") != c {
		t.Fatal("renamed though it was taken back")
	}
}
