package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const seven = "1\n2\n3\n4\n5\n6\n7\n"

// stagedRig: a copy whose task has changed the last line of long.txt.
func stagedRig(t *testing.T) (main string, w workplace) {
	t.Helper()
	main = gitRig(t)
	commit(t, main, "long.txt", seven, "long")
	w = workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "long.txt", "1\n2\n3\n4\n5\n6\n7, the task's\n", "long")
	return main, w
}

// stage puts text in the index, and disk in the folder.
func stage(t *testing.T, main, file, text, disk string) {
	t.Helper()
	write(t, filepath.Join(main, file), text)
	gitRun(t, main, "add", "-f", file)
	write(t, filepath.Join(main, file), disk)
}

func staged(main, file string) string {
	b, _ := git(main, "show", ":"+file)
	return b + "\n"
}

// What the user has staged isn't lost, though the file itself is as it was before.
func TestLandStagedOnly(t *testing.T) {
	main, w := stagedRig(t)
	stage(t, main, "long.txt", "1, staged\n2\n3\n4\n5\n6\n7\n", seven)
	l, err := land(w)
	if err != nil || !slices.Equal(l.Over, []string{"long.txt"}) {
		t.Fatal(l, err)
	}
	if s := staged(main, "long.txt"); s != "1, staged\n2\n3\n4\n5\n6\n7, the task's\n" {
		t.Fatalf("the staged version is lost: %q", s)
	}
	if s := read(filepath.Join(main, "long.txt")); s != "1\n2\n3\n4\n5\n6\n7, the task's\n" || gitHead(main) != gitHead(w.Dir) {
		t.Fatal(s)
	}
	if s := read(filepath.Join(l.Was, stagedFolder, "long.txt")); s != "1, staged\n2\n3\n4\n5\n6\n7\n" {
		t.Fatalf("it isn't kept as it was: %q", s)
	}
	if s := l.said(); !strings.Contains(s, "staged") {
		t.Fatal(s)
	}
}

// git add -p: a part is staged, the rest isn't.
func TestLandStagedPart(t *testing.T) {
	main, w := stagedRig(t)
	stage(t, main, "long.txt", "1, staged\n2\n3\n4\n5\n6\n7\n", "1, staged\n2\n3\n4, more\n5\n6\n7\n")
	stage(t, main, "other.txt", "staged\n", "more\n") // not the task's: untouched
	if _, err := land(w); err != nil {
		t.Fatal(err)
	}
	if s := staged(main, "long.txt"); s != "1, staged\n2\n3\n4\n5\n6\n7, the task's\n" {
		t.Fatalf("staged: %q", s)
	}
	if s := read(filepath.Join(main, "long.txt")); s != "1, staged\n2\n3\n4, more\n5\n6\n7, the task's\n" {
		t.Fatalf("in the folder: %q", s)
	}
	if s := gitRun(t, main, "status", "--porcelain"); s != "MM long.txt\nAM other.txt" {
		t.Fatal(s)
	}
}

// Three versions of the same line: the task's session settles both the folder's and the staged one.
func TestLandStagedMeets(t *testing.T) {
	main, w := stagedRig(t)
	stage(t, main, "long.txt", "1\n2\n3\n4\n5\n6\n7, staged\n", "1\n2\n3\n4\n5\n6\n7, in the folder\n")
	was, before := gitHead(main), gitRun(t, main, "ls-files", "-s")
	for range 2 {
		if _, err := land(w); err == nil || !strings.Contains(err.Error(), "staged") {
			t.Fatal(err)
		}
		if gitHead(main) != was || gitRun(t, main, "ls-files", "-s") != before || read(filepath.Join(main, "long.txt")) != "1\n2\n3\n4\n5\n6\n7, in the folder\n" {
			t.Fatal("something moved")
		}
	}
	if s, _ := w.dirty(); s != "" {
		t.Fatal("the task would commit it:", s)
	}
	at := filepath.Join(w.Dir, joinFolder)
	if s := read(filepath.Join(at, stagedFolder, "files", "long.txt")); !strings.Contains(s, "7, staged") || !strings.Contains(s, "7, the task's") {
		t.Fatal(s)
	}
	write(t, filepath.Join(at, "files", "long.txt"), "folder and task\n")
	if _, err := land(w); err == nil || !strings.Contains(err.Error(), "staged") {
		t.Fatal("the staged one isn't settled yet:", err)
	}
	write(t, filepath.Join(at, stagedFolder, "files", "long.txt"), "staged and task\n")
	l, err := land(w)
	if err != nil {
		t.Fatal(err)
	}
	if staged(main, "long.txt") != "staged and task\n" || read(filepath.Join(main, "long.txt")) != "folder and task\n" {
		t.Fatal(staged(main, "long.txt"), read(filepath.Join(main, "long.txt")))
	}
	if read(filepath.Join(l.Was, stagedFolder, "long.txt")) != "1\n2\n3\n4\n5\n6\n7, staged\n" || read(filepath.Join(l.Was, "long.txt")) != "1\n2\n3\n4\n5\n6\n7, in the folder\n" {
		t.Fatal("not kept as they were")
	}
}

// git can't move main: all is as it was, the index too.
func TestLandStagedFails(t *testing.T) {
	main, w := stagedRig(t)
	commit(t, w.Dir, "gone.txt", "x\n", "gone")
	stage(t, main, "long.txt", "1, staged\n2\n3\n4\n5\n6\n7\n", "1, staged\n2, more\n3\n4\n5\n6\n7\n")
	gitRun(t, main, "rm", "-q", "--cached", "a.txt")
	commit(t, w.Dir, "a.txt", "one, the task's\n", "a")
	was, before, status := gitHead(main), gitRun(t, main, "ls-files", "-s"), gitRun(t, main, "status", "--porcelain")
	write(t, filepath.Join(main, ".git", "hooks", "reference-transaction"), "#!/bin/sh\nexit 1\n")
	os.Chmod(filepath.Join(main, ".git", "hooks", "reference-transaction"), 0o755)
	if _, err := land(w); err == nil {
		t.Fatal("it went through")
	}
	os.Remove(filepath.Join(main, ".git", "hooks", "reference-transaction"))
	if gitHead(main) != was || gitRun(t, main, "ls-files", "-s") != before || gitRun(t, main, "status", "--porcelain") != status || read(filepath.Join(main, "long.txt")) != "1, staged\n2, more\n3\n4\n5\n6\n7\n" {
		t.Fatalf("not as it was:\n%s\n%s", before, gitRun(t, main, "ls-files", "-s"))
	}
	if _, err := land(w); err != nil { // and nothing left behind stops the next one
		t.Fatal(err)
	}
	if s := gitRun(t, main, "status", "--porcelain"); s != "D  a.txt\nMM long.txt\n?? a.txt" {
		t.Fatal(s)
	}
}

// New in both; removed by the task; the right to be run; a name git would take for a pattern.
func TestLandStagedKinds(t *testing.T) {
	main := gitRig(t)
	commit(t, main, "drop.txt", "drop\n", "drop")
	commit(t, main, "run.sh", "echo 1\n", "run")
	commit(t, main, "[id].txt", "id\n", "id")
	commit(t, main, "i.txt", "i\n", "i")
	w := workIn(t, main, 1, "hgm-aaaaaa")
	os.Remove(filepath.Join(w.Dir, "drop.txt"))
	write(t, filepath.Join(w.Dir, "run.sh"), "echo 2\n")
	write(t, filepath.Join(w.Dir, "[id].txt"), "id, the task's\n")
	commit(t, w.Dir, "new.txt", "new\n", "all")

	stage(t, main, "new.txt", "new\n", "new, more\n")
	stage(t, main, "drop.txt", "drop, staged\n", "drop\n")
	os.Chmod(filepath.Join(main, "run.sh"), 0o755)
	gitRun(t, main, "add", "run.sh")
	stage(t, main, "i.txt", "i, staged\n", "i, more\n")
	write(t, filepath.Join(main, "[id].txt"), "id, the task's\n")
	if _, err := land(w); err == nil || !strings.Contains(err.Error(), "drop.txt") {
		t.Fatal(err)
	}
	at := filepath.Join(w.Dir, joinFolder)
	if there(filepath.Join(at, "files", "new.txt")) {
		write(t, filepath.Join(at, "files", "new.txt"), "new, more\n")
	}
	write(t, filepath.Join(at, stagedFolder, "files", "drop.txt"), "drop, still staged\n")
	if _, err := land(w); err != nil {
		t.Fatal(err)
	}
	if s := gitRun(t, main, "status", "--porcelain"); s != "AD drop.txt\nMM i.txt\n M new.txt\nM  run.sh" {
		t.Fatal(s)
	}
	if staged(main, "drop.txt") != "drop, still staged\n" || staged(main, "i.txt") != "i, staged\n" || read(filepath.Join(main, "i.txt")) != "i, more\n" || read(filepath.Join(main, "run.sh")) != "echo 2\n" {
		t.Fatal("lost")
	}
}

// The server is killed in the middle: finished at the next start or landing, or undone if main hadn't moved.
func TestLandCut(t *testing.T) {
	for i, name := range []string{"kept", "reset", "aside", "merged", "on top", "all but the note"} {
		t.Run(name, func(t *testing.T) {
			main, w := stagedRig(t)
			stage(t, main, "long.txt", "1, staged\n2\n3\n4\n5\n6\n7\n", "1\n2\n3, more\n4\n5\n6\n7\n")
			before, status := gitRun(t, main, "ls-files", "-s"), gitRun(t, main, "status", "--porcelain")
			l := landing{From: gitHead(main), Head: gitHead(w.Dir), Was: wasDir(main)}
			over, err := w.joinOver(&l)
			if err != nil || len(over) != 1 || noteCut(w, l, over) != nil {
				t.Fatal(over, err)
			}
			o := &over[0]
			if i == 1 {
				gitRun(t, main, "reset", "-q", "HEAD", "--", "long.txt")
			}
			if i >= 2 {
				err = o.aside(main, l.Was)
			}
			if i >= 3 {
				gitRun(t, main, "merge", "-q", "--ff-only", l.Head)
			}
			if i >= 4 {
				err = o.onTop(main)
			}
			if i >= 5 {
				err = o.stage(main)
			}
			if err != nil {
				t.Fatal(err)
			}
			pickUpAll()
			if there(filepath.Join(l.Was, cutFile)) {
				t.Fatal("not over")
			}
			if i < 3 && (gitRun(t, main, "ls-files", "-s") != before || gitRun(t, main, "status", "--porcelain") != status || read(filepath.Join(main, "long.txt")) != "1\n2\n3, more\n4\n5\n6\n7\n") {
				t.Fatal("not undone:", gitRun(t, main, "diff", "HEAD"))
			}
			if l, err := land(w); err != nil || len(l.Left) > 0 || (l.Head == "") != (i >= 3) {
				t.Fatal(l, err)
			}
			if staged(main, "long.txt") != "1, staged\n2\n3\n4\n5\n6\n7, the task's\n" || read(filepath.Join(main, "long.txt")) != "1\n2\n3, more\n4\n5\n6\n7, the task's\n" {
				t.Fatalf("lost: %q %q", staged(main, "long.txt"), read(filepath.Join(main, "long.txt")))
			}
		})
	}
}

// The user has gone on with the file since: it's left as it is, and the next landing says so, once.
func TestLandCutChangedSince(t *testing.T) {
	main, w := stagedRig(t)
	stage(t, main, "long.txt", "1, staged\n2\n3\n4\n5\n6\n7\n", seven)
	l := landing{From: gitHead(main), Head: gitHead(w.Dir), Was: wasDir(main)}
	over, err := w.joinOver(&l)
	if err != nil || noteCut(w, l, over) != nil || over[0].aside(main, l.Was) != nil {
		t.Fatal(err)
	}
	gitRun(t, main, "merge", "-q", "--ff-only", l.Head)
	stage(t, main, "long.txt", "newer\n", "newest\n")
	pickUpAll()
	again, err := land(w)
	if err != nil || len(again.Left) != 1 || !strings.Contains(again.said(), l.Was) {
		t.Fatal(again, err)
	}
	if staged(main, "long.txt") != "newer\n" || read(filepath.Join(main, "long.txt")) != "newest\n" {
		t.Fatal("the newer one was written over")
	}
	if again, err = land(w); err != nil || len(again.Left) > 0 {
		t.Fatal(again, err)
	}
}
