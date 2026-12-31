package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The user's file that git ignores stands where the task has made a folder.
func TestSeamIgnoredUnderFolder(t *testing.T) {
	main := gitRig(t)
	write(t, filepath.Join(main, ".gitignore"), ".env\nbuild/\n*.log\n/notes\n")
	gitRun(t, main, "commit", "-qam", "ignored")
	write(t, filepath.Join(main, "notes"), "the user's own notes\n")
	w := workIn(t, main, 1, "hgm-aaaaaa")
	os.Remove(filepath.Join(w.Dir, "notes"))
	write(t, filepath.Join(w.Dir, ".gitignore"), ".env\nbuild/\n*.log\n")
	commit(t, w.Dir, "notes/one.md", "task\n", "a folder of notes")
	was := gitHead(main)
	if _, err := land(w); err == nil || !strings.Contains(err.Error(), "stays where it was") {
		t.Errorf("landed: %v", err)
	}
	if read(filepath.Join(main, "notes")) != "the user's own notes\n" || gitHead(main) != was {
		t.Error("the user's notes are gone")
	}
}

// Undoing brings back a folder where the user has an ignored file by now.
func TestSeamUndoIgnored(t *testing.T) {
	r := undoRig(t)
	r.put(".gitignore", "/data\n")
	r.git("add", "-f", ".gitignore")
	r.put("data/x", "1\n")
	r.git("add", "-f", "data/x")
	r.commit()
	os.RemoveAll(filepath.Join(r.dir, "data"))
	r.task(r.own(r.commit()))
	write(t, filepath.Join(r.dir, "data"), "the user's own\n")
	status, resp := callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + r.c.meta.ID + "/undotodo", Body: mustJSON(map[string]any{"id": "A"})})
	if read(filepath.Join(r.dir, "data")) != "the user's own\n" {
		t.Errorf("the user's file is gone: %d %v", status, resp)
	}
}

func TestSeamCRLFMarks(t *testing.T) {
	main := gitRig(t)
	commit(t, main, "c.txt", "1\r\n2\r\n3\r\n", "crlf")
	write(t, filepath.Join(main, "c.txt"), "1\r\nMINE\r\n3\r\n")
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "c.txt", "1\r\nTASK\r\n3\r\n", "x")
	for range 2 {
		if _, err := land(w); err == nil {
			t.Error("landed with nothing settled")
		}
	}
	if s := read(filepath.Join(main, "c.txt")); s != "1\r\nMINE\r\n3\r\n" {
		t.Errorf("%q", s)
	}
}

// Main is checked out in another folder of the user's, the project's folder is on something else.
func TestSeamMainElsewhere(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "a.txt", "one\ntask\n", "task")
	gitRun(t, main, "switch", "-q", "-c", "feature")
	other := filepath.Join(conf().ProjectsDir, "one-main")
	gitRun(t, main, "worktree", "add", "-q", other, "main")
	write(t, filepath.Join(other, "a.txt"), "the user's\n")
	if _, err := land(w); err == nil || read(filepath.Join(other, "a.txt")) != "the user's\n" || gitHead(other) == gitHead(w.Dir) {
		t.Fatalf("over the user's change: %v", err)
	}
	gitRun(t, other, "checkout", "-q", "a.txt")
	if _, err := land(w); err != nil {
		t.Fatal(err)
	}
	if s := gitRun(t, other, "status", "--porcelain"); strings.TrimSpace(s) != "" || read(filepath.Join(other, "a.txt")) != "one\ntask\n" {
		t.Errorf("the folder with main is behind it: %q", s)
	}
}

// One landing of over a hundred commits, of which a hundred are kept, then another.
func TestSeamUndoMany(t *testing.T) {
	r := undoRig(t)
	r.put("a.txt", "0\n")
	r.commit()
	var cs []Commit
	for i := range 103 {
		r.put("a.txt", strings.Repeat("x\n", i+1))
		cs = append([]Commit{r.commit()}, cs...)
	}
	r.put("last.txt", "l")
	last := r.commit()
	r.task(r.own(append([]Commit{last}, cs[:100]...)...))
	was := gitHead(r.dir)
	callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + r.c.meta.ID + "/undotodo", Body: mustJSON(map[string]any{"id": "A"})})
	if gitHead(r.dir) != was {
		t.Errorf("a part of the task was taken out as if it were all: a.txt %q", read(filepath.Join(r.dir, "a.txt")))
	}
}

// What once went through with nobody asked, and does something else than it seems to.
func TestSeamPlainTricks(t *testing.T) {
	_, dir := plainRig(t)
	ask := func(s string) bool {
		ok, _ := gateAction{Action: "shell", Dir: dir, Cwd: dir, Open: []string{"/tmp"}, Resources: []string{s}}.plainStep()
		return ok
	}
	for _, s := range []string{
		`hegemon heavy -- 'rm -rf ~/x; /bin/ls'`, `hegemon heavy -- ./evil/ls`, `hegemon heavy -- /tmp/evil/make test`,
		"hegemon task done <<-'X'\n\tX\nrm x\nX", "hegemon task done <<'X'\nX\nrm x\nX",
		`printf -v 'a[$(rm -rf ~/x)]' y`, `printf -v PATH /tmp/evil; ls`,
		`python/deploy.sh -m pytest`, `python3/../../other/x.sh -m pytest`,
		`sed 's/[/]/;s/w src/../9' main.go`, `sed 's|[|]|;s|w /etc/x||' main.go`,
		`diff -N conf src`, `diff conf src`, `git diff conf /tmp/x`, `awk -F * '{print}' main.go`,
		`xcodebuild -scheme -scheme LD=x build`, `xcodebuild -destination -destination LD=/tmp/x build`,
	} {
		if ask(s) {
			t.Errorf("goes through: %q", s)
		}
	}
	for _, s := range []string{
		"hegemon task done <<'X'\nall done\nX", `printf '%s' x`, `hegemon heavy -- go test ./...`, `python3 -m pytest`, `python3.12 -m pytest`,
		`sed 's/[0-9 ]*x/y/' main.go`, `diff main.go main.go`, `git diff HEAD~1`, `awk -F : '{print}' main.go`,
		`xcodebuild -scheme App -destination generic/platform=iOS build`,
	} {
		if !ask(s) {
			t.Errorf("isn't plain any more: %q", s)
		}
	}
}
