package main

import (
	"bytes"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// gitRun is git, or the test fails.
func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := git(dir, args...)
	if err != nil {
		t.Fatalf("in %s: %v", dir, err)
	}
	return out
}

func write(t *testing.T, path, text string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(path string) string {
	b, _ := os.ReadFile(path)
	return string(b)
}

func commit(t *testing.T, dir, file, text, subject string) {
	t.Helper()
	write(t, filepath.Join(dir, file), text)
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "-m", subject)
}

// makeRepo makes the folder a repository on main with a file, and .env and build/ out of git.
func makeRepo(t *testing.T, dir string) {
	t.Helper()
	os.MkdirAll(dir, 0o755)
	gitRun(t, dir, "init", "-q", "-b", "main")
	gitRun(t, dir, "config", "user.name", "T")
	gitRun(t, dir, "config", "user.email", "t@localhost")
	write(t, filepath.Join(dir, ".gitignore"), ".env\nbuild/\n*.log\n")
	commit(t, dir, "a.txt", "one\n", "first")
	write(t, filepath.Join(dir, ".env"), "KEY=1\n")
	write(t, filepath.Join(dir, "build", "big"), "made\n")
	write(t, filepath.Join(dir, "x.log"), "noise\n")
}

func whyOneByOne(dir string) string {
	why, err := oneByOne(dir)
	if err != nil {
		return err.Error()
	}
	return why
}

func gitRig(t *testing.T) (main string) {
	focusSetup(t)
	main = filepath.Join(conf().ProjectsDir, "one")
	makeRepo(t, main)
	return main
}

func workIn(t *testing.T, main string, n int, branch string) workplace {
	t.Helper()
	w, err := openCopy(main, n, branch, "")
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestCopyOpens(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	if gitBranch(w.Dir) != "hgm-aaaaaa" || w.Base != "main" || w.Resumed || read(filepath.Join(w.Dir, "a.txt")) != "one\n" {
		t.Fatalf("%+v on %s", w, gitBranch(w.Dir))
	}
	if !slices.Equal(w.Brought, []string{".env"}) || read(filepath.Join(w.Dir, ".env")) != "KEY=1\n" {
		t.Fatalf("brought %q", w.Brought)
	}
	// Newer in the project: brought again. Changed in the copy: kept.
	write(t, filepath.Join(main, ".env"), "KEY=22\n")
	if w = workIn(t, main, 1, "hgm-aaaaaa"); read(filepath.Join(w.Dir, ".env")) != "KEY=22\n" {
		t.Fatal("the newer .env didn't come")
	}
	write(t, filepath.Join(w.Dir, ".env"), "KEY=mine\n")
	write(t, filepath.Join(main, ".env"), "KEY=333\n")
	if w = workIn(t, main, 1, "hgm-aaaaaa"); !slices.Equal(w.Kept, []string{".env"}) || read(filepath.Join(w.Dir, ".env")) != "KEY=mine\n" {
		t.Fatalf("kept %q", w.Kept)
	}
	// Its folder is taken by something else: not touched.
	write(t, filepath.Join(copyDir(main, 2), "theirs"), "x")
	if _, err := openCopy(main, 2, "hgm-bbbbbb", ""); err == nil || read(filepath.Join(copyDir(main, 2), "theirs")) != "x" {
		t.Fatal("a folder that isn't a copy was taken", err)
	}
}

// One task's unfinished work stays with it when another takes the copy.
func TestCopyParks(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "b.txt", "half\n", "half of it")
	write(t, filepath.Join(w.Dir, "a.txt"), "one, changed\n")
	write(t, filepath.Join(w.Dir, "new.txt"), "new\n")

	o := workIn(t, main, 1, "hgm-bbbbbb")
	if o.Resumed || read(filepath.Join(o.Dir, "a.txt")) != "one\n" || read(filepath.Join(o.Dir, "new.txt")) != "" {
		t.Fatal("the other task sees unfinished work")
	}
	w = workIn(t, main, 2, "hgm-aaaaaa")
	if s := gitRun(t, w.Dir, "status", "--porcelain"); !w.Resumed || !strings.Contains(s, "M a.txt") || !strings.Contains(s, "?? new.txt") || gitRun(t, w.Dir, "log", "-1", "--format=%s") != "half of it" {
		t.Fatalf("not as it was: %q", s)
	}
}

func TestCopyParksRebase(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "a.txt", "mine\n", "mine")
	head := gitHead(w.Dir)
	commit(t, main, "a.txt", "theirs\n", "theirs")
	if _, err := git(w.Dir, "rebase", "main"); err == nil || underWay(w.Dir) != "rebase" {
		t.Fatal("no conflict")
	}
	write(t, filepath.Join(w.Dir, "a.txt"), "both\n")
	workIn(t, main, 1, "hgm-bbbbbb")
	if gitRun(t, main, "rev-parse", "hgm-aaaaaa") != head {
		t.Fatal("the branch isn't where it was")
	}
	w = workIn(t, main, 1, "hgm-aaaaaa")
	if w.Cut == "" || gitRun(t, w.Dir, "show", w.Cut+":a.txt") != "both" {
		t.Fatalf("the half-done rebase is lost: %q", w.Cut)
	}
}

func TestLand(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "b.txt", "b\n", "b\n\nTask: hgm-aaaaaa")
	at := func() string { return gitRun(t, main, "rev-parse", "main") }
	was := at()
	stays := func(what, says string) {
		t.Helper()
		if _, err := land(w); err == nil || !strings.Contains(err.Error(), says) || at() != was {
			t.Fatalf("%s: %v", what, err)
		}
	}

	write(t, filepath.Join(w.Dir, "loose.txt"), "x")
	stays("not committed", "loose.txt")
	os.Remove(filepath.Join(w.Dir, "loose.txt"))

	commit(t, main, "c.txt", "c\n", "c")
	was = at()
	stays("main moved on", "moved on")
	gitRun(t, w.Dir, "rebase", "-q", "main")

	// The user's own changes in the project's folder stay, where they aren't in the way.
	write(t, filepath.Join(main, "a.txt"), "the user's\n")
	if l, err := land(w); err != nil || len(l.Commits) != 1 || l.Commits[0].Subject != "b" || len(l.Over) > 0 {
		t.Fatal(l, err)
	}
	if at() != gitHead(w.Dir) || read(filepath.Join(main, "b.txt")) != "b\n" || read(filepath.Join(main, "a.txt")) != "the user's\n" || gitRun(t, main, "status", "--porcelain") != " M a.txt" {
		t.Fatal("not merged as it should be:", gitRun(t, main, "status", "--porcelain"))
	}
	commit(t, w.Dir, "a.txt", "the task's\n", "a")
	gitRun(t, main, "checkout", "-q", "a.txt")

	// The folder on another branch: only main moves.
	gitRun(t, main, "switch", "-q", "-c", "else")
	if l, err := land(w); err != nil || len(l.Commits) != 1 || at() != gitHead(w.Dir) || gitBranch(main) != "else" || read(filepath.Join(main, "a.txt")) != "one\n" {
		t.Fatal(l, err)
	}
	if notLanded(w) != nil {
		t.Fatal(notLanded(w))
	}
	tidyCopy(w)
	if gitOK(main, "rev-parse", "-q", "--verify", "refs/heads/hgm-aaaaaa") || gitBranch(w.Dir) != "" {
		t.Fatal("the branch is still there")
	}
}

// What the user hasn't committed in the project's folder neither holds up the merge nor is lost.
func TestLandOver(t *testing.T) {
	main := gitRig(t)
	commit(t, main, "long.txt", "1\n2\n3\n4\n5\n6\n7\n", "long")
	commit(t, main, "gone.txt", "gone\n", "gone")
	commit(t, main, "same.txt", "s\n", "same")
	w := workIn(t, main, 1, "hgm-aaaaaa")
	in := func(f string) string { return read(filepath.Join(main, f)) }
	commit(t, w.Dir, "long.txt", "1\n2\n3\n4\n5\n6\n7, the task's\n", "long")
	commit(t, w.Dir, "same.txt", "both\n", "same")
	write(t, filepath.Join(main, "long.txt"), "1, the user's\n2\n3\n4\n5\n6\n7\n")
	gitRun(t, main, "add", "long.txt")
	write(t, filepath.Join(main, "same.txt"), "both\n")
	write(t, filepath.Join(main, "mine.txt"), "the user's own\n")
	l, err := land(w)
	if err != nil || !slices.Equal(l.Over, []string{"long.txt"}) {
		t.Fatal(l, err)
	}
	if in("long.txt") != "1, the user's\n2\n3\n4\n5\n6\n7, the task's\n" || gitHead(main) != gitHead(w.Dir) || gitRun(t, main, "status", "--porcelain") != "M  long.txt\n?? mine.txt" {
		t.Fatal(in("long.txt"), gitRun(t, main, "status", "--porcelain"))
	}
	if read(filepath.Join(l.Was, "long.txt")) != "1, the user's\n2\n3\n4\n5\n6\n7\n" {
		t.Fatal("it isn't kept as it was")
	}

	// In the same lines, new in both, one ignored there, one removed there: the task's session settles them, once.
	commit(t, w.Dir, "a.txt", "one, the task's\n", "a")
	commit(t, w.Dir, "new.txt", "new, the task's\n", "new")
	commit(t, w.Dir, "gone.txt", "gone, changed\n", "gone")
	write(t, filepath.Join(w.Dir, "keep.log"), "the task's\n")
	gitRun(t, w.Dir, "add", "-f", "keep.log")
	gitRun(t, w.Dir, "commit", "-q", "-m", "log")
	write(t, filepath.Join(main, "a.txt"), "one, the user's\n")
	write(t, filepath.Join(main, "new.txt"), "new, the user's\n")
	write(t, filepath.Join(main, "keep.log"), "the user's\n")
	os.Remove(filepath.Join(main, "gone.txt"))
	was, before := gitHead(main), gitRun(t, main, "status", "--porcelain")
	for range 2 { // not made right yet, it says the same
		if _, err = land(w); err == nil || !strings.Contains(err.Error(), "a.txt, gone.txt, keep.log, new.txt") {
			if err == nil || !strings.Contains(err.Error(), "a.txt, ") {
				t.Fatal(err)
			}
		}
		if gitHead(main) != was || gitRun(t, main, "status", "--porcelain") != before || in("a.txt") != "one, the user's\n" {
			t.Fatal("something moved")
		}
	}
	at := filepath.Join(w.Dir, joinFolder, "files")
	if s := read(filepath.Join(at, "a.txt")); !strings.Contains(s, joinMark) || !strings.Contains(s, "one, the task's") {
		t.Fatal(s)
	}
	if s, _ := w.dirty(); s != "" {
		t.Fatal("the task would commit it:", s)
	}
	write(t, filepath.Join(at, "a.txt"), "one, of both\n")
	write(t, filepath.Join(at, "new.txt"), "new, of both\n")
	write(t, filepath.Join(at, "keep.log"), "of both\n")
	os.Remove(filepath.Join(at, "gone.txt")) // stays removed
	// The user goes on in one meanwhile: that one is asked about again, the others aren't.
	write(t, filepath.Join(main, "a.txt"), "one, the user's more\n")
	if _, err = land(w); err == nil || !strings.Contains(err.Error(), "yours: a.txt (git") {
		t.Fatal(err)
	}
	write(t, filepath.Join(at, "a.txt"), "one, of both at last\n")
	if l, err = land(w); err != nil || len(l.Over) != 4 {
		t.Fatal(l, err)
	}
	if in("a.txt") != "one, of both at last\n" || in("new.txt") != "new, of both\n" || in("keep.log") != "of both\n" || there(filepath.Join(main, "gone.txt")) || in("mine.txt") != "the user's own\n" ||
		gitHead(main) != gitHead(w.Dir) || read(filepath.Join(l.Was, "a.txt")) != "one, the user's more\n" || there(filepath.Join(w.Dir, joinFolder)) {
		t.Fatal(gitRun(t, main, "status", "--porcelain"))
	}
	if s := gitRun(t, main, "show", "HEAD:a.txt"); s != "one, the task's" {
		t.Fatal("the user's change was committed:", s)
	}
}

// The user is in the middle of a merge in the folder: left alone.
func TestLandWhileMerging(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "b.txt", "b\n", "b")
	gitRun(t, main, "switch", "-q", "-c", "side")
	commit(t, main, "a.txt", "side\n", "side")
	gitRun(t, main, "switch", "-q", "main")
	commit(t, main, "a.txt", "main\n", "main")
	gitRun(t, w.Dir, "rebase", "-q", "main")
	git(main, "merge", "side")
	was := gitHead(main)
	if _, err := land(w); err == nil || !strings.Contains(err.Error(), "merge is under way") || gitHead(main) != was || underWay(main) != "merge" {
		t.Fatal(err)
	}
	git(main, "merge", "--abort")
	gitRun(t, main, "switch", "-q", "side")
	git(main, "rebase", "main") // stops too, and the folder is on no branch
	if b := mergeBase(main); b != "side" {
		t.Fatal(b)
	}
	if l, err := land(w); err != nil || l.Head == "" || gitRun(t, main, "rev-parse", "main") != gitHead(w.Dir) || underWay(main) != "rebase" {
		t.Fatal(err)
	}
}

// What the copy hasn't got is told.
func TestCopyLacks(t *testing.T) {
	main := gitRig(t)
	write(t, filepath.Join(main, ".gitignore"), ".env\nbuild/\n*.log\n*.db\n__pycache__/\n")
	write(t, filepath.Join(main, "x.db"), strings.Repeat("x", bringMost+1))
	write(t, filepath.Join(main, "__pycache__", "a.pyc"), "x")
	write(t, filepath.Join(main, "half.txt"), "x")
	w := workIn(t, main, 1, "hgm-aaaaaa")
	if !slices.Equal(w.Lacks, []string{"build/", "x.db"}) || !slices.Equal(w.Open, []string{".gitignore", "half.txt"}) {
		t.Fatalf("%q %q", w.Lacks, w.Open)
	}
	if s := w.note(); !strings.Contains(s, "build/, x.db") || !strings.Contains(s, "half.txt") {
		t.Fatal(s)
	}
	write(t, filepath.Join(w.Dir, "build", "big"), "made here\n")
	if w = workIn(t, main, 1, "hgm-aaaaaa"); !slices.Equal(w.Lacks, []string{"x.db"}) {
		t.Fatalf("%q", w.Lacks)
	}
}

// There's no limit of three, a folder that isn't ours is passed by, and one moved along with its project is found.
func TestPickCopy(t *testing.T) {
	main := gitRig(t)
	for n, want := range []int{1, 2, 3, 4} {
		used := []int{1, 2, 3}[:n]
		if got := pickCopy(main, "hgm-x", 0, used); got != want {
			t.Fatal(n, got)
		}
		workIn(t, main, want, "hgm-aaaaa"+string(rune('a'+n)))
	}
	write(t, filepath.Join(copyDir(main, 5), "theirs"), "x")
	if got := pickCopy(main, "hgm-x", 0, []int{1, 2, 3, 4}); got != 6 {
		t.Fatal(got)
	}
	if got := pickCopy(main, "hgm-aaaaac", 1, nil); got != 3 {
		t.Fatal("not where its branch is:", got)
	}
	if !slices.Equal(copiesOf(main), []int{1, 2, 3, 4}) {
		t.Fatal(copiesOf(main))
	}
	if w, err := leaveCopies(main, "hgm-aaaaad"); err != nil || w == nil || gitBranch(copyDir(main, 4)) != "" {
		t.Fatal(w, err)
	}
}

// A week without a task, and a copy goes, with nothing lost.
func TestOldCopiesGo(t *testing.T) {
	r, main := twoRig(t)
	r.add("A")
	r.doing("A")
	w := workIn(t, main, 2, "hgm-bbbbbb")
	write(t, filepath.Join(w.Dir, "half.txt"), "half\n")
	write(t, filepath.Join(w.Dir, ".env"), "KEY=mine\n")
	write(t, filepath.Join(w.Dir, "build", "big"), "made\n")
	r.c.dropOldCopies(time.Now().Add(copyIdle / 2))
	if !there(w.Dir) {
		t.Fatal("gone too early")
	}
	r.c.dropOldCopies(time.Now().Add(2 * copyIdle))
	if !there(copyDir(main, 1)) || there(w.Dir) {
		t.Fatal("A's copy is gone, or the other isn't")
	}
	if was, _ := filepath.Glob(filepath.Join(keptDir(main), "was", "*", ".env")); len(was) != 1 || read(was[0]) != "KEY=mine\n" {
		t.Fatal("the changed .env is lost", was)
	}
	if strings.Contains(gitRun(t, main, "worktree", "list"), w.Dir) {
		t.Fatal("git still lists it")
	}
	if w = workIn(t, main, 2, "hgm-bbbbbb"); read(filepath.Join(w.Dir, "half.txt")) != "half\n" || !w.Resumed {
		t.Fatal("its work is lost")
	}
	r.c.dropOldCopies(time.Now().Add(100 * 24 * time.Hour))
	if was, _ := filepath.Glob(filepath.Join(keptDir(main), "was", "*")); len(was) != 0 {
		t.Fatal("kept for good", was)
	}
}

// A program nobody waits for keeps the copy it works in, for as long as it runs, and the log says so once.
func TestOldCopyInUse(t *testing.T) {
	r, main := twoRig(t)
	r.add("A")
	r.doing("A")
	dir := workIn(t, main, 2, "hgm-bbbbbb").Dir
	write(t, filepath.Join(dir, "build", "vm", "disk"), "made\n")
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	for _, x := range []struct{ what, dir, script string }{
		{"working in it", filepath.Join(dir, "build", "vm"), "echo; cat"},
		{"holding a file of it", t.TempDir(), `exec 5<"$0/build/vm/disk"; echo; cat`},
		{"told of it", t.TempDir(), "echo; cat"},
	} {
		cmd := exec.Command("/bin/sh", "-c", x.script, dir)
		cmd.Dir = x.dir
		in, _ := cmd.StdinPipe()
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		io.ReadFull(out, make([]byte, 1)) // it's up
		said.Reset()
		r.c.dropOldCopies(time.Now().Add(2 * copyIdle))
		r.c.dropOldCopies(time.Now().Add(2 * copyIdle))
		stays := there(filepath.Join(dir, "build", "vm", "disk"))
		in.Close()
		cmd.Wait()
		if !stays {
			t.Fatal("gone under a program " + x.what)
		}
		if n := strings.Count(said.String(), "copy "+dir+" stays: program "); n != 1 {
			t.Fatalf("%s: said %d times: %s", x.what, n, said.String())
		}
	}
	r.c.dropOldCopies(time.Now().Add(2 * copyIdle))
	if there(dir) {
		t.Fatal("it stays with no program in it")
	}
}

// No copy can be made: after a second try the task is done in the folder, and the queue goes on.
func TestNoCopy(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	write(t, copiesRoot(), "a file where the copies' folder should be")
	r.add("A", "B")
	waitFor(t, "the first try", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return len(r.c.auto().Jobs) == 1 && r.c.auto().Jobs[0].Tries == 1
	})
	r.c.mu.Lock()
	r.c.setJob("A", func(j *Job) { j.Until = 1 })
	r.c.mu.Unlock()
	r.c.autoStep()
	r.doing("A")
	if a := r.todo("A"); r.room("A").projectDir() != main || a.NoCopy != "" || !slices.ContainsFunc(a.Events, func(e TaskEvent) bool { return strings.Contains(e.Text, "a copy couldn't be made") }) {
		t.Fatalf("%s %+v", r.room("A").projectDir(), a)
	}
	r.got("They're done one after another by themselves, each in a session of its own")
	os.Remove(copiesRoot())
	r.reportIn("A", "done", "ok")
	r.doing("B")
	if r.room("B").projectDir() == main {
		t.Fatal("a copy wasn't tried again")
	}
}

// One at a time, and in a copy all the same; without git or commits in the folder.
func TestOneByOne(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, filepath.Join(main, "api")) // deeper in it doesn't count
	r.add("A", "B", "C")
	r.doing("A")
	if r.room("A").projectDir() != main {
		t.Fatal("not in the folder")
	}
	r.c.mu.Lock()
	why, most := r.c.auto().Serial, r.c.atOnce()
	r.c.mu.Unlock()
	if !strings.Contains(why, "no git in the project's own folder") || most != 1 || r.call("POST", "auto", map[string]any{"at_once": 2}) != 409 {
		t.Fatal(why, most)
	}
	// Git, but no commit.
	gitRun(t, main, "init", "-q", "-b", "main")
	r.reportIn("A", "done", "ok")
	r.doing("B")
	if r.room("B").projectDir() != main {
		t.Fatal("a copy of nothing")
	}
	makeRepo(t, main)
	r.reportIn("B", "done", "ok")
	r.doing("C")
	if r.room("C").projectDir() != copyDir(main, 1) {
		t.Fatal("C isn't in a copy")
	}
	r.got("They're done one after another by themselves, each in a session and a copy of the project")
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if r.c.auto().Serial != "" {
		t.Fatal(r.c.auto().Serial)
	}
}

// A new project has git from the start, also where git knows no name for commits.
func TestNewProjectGit(t *testing.T) {
	focusSetup(t)
	home := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	at := func(name string) string { return filepath.Join(conf().ProjectsDir, name) }
	if err := newProjectFolder("nameless"); err != nil || whyOneByOne(at("nameless")) != "" {
		t.Fatal("no git without a name for commits", err)
	}
	write(t, filepath.Join(home, "gitconfig"), "[user]\n\tname = T\n\temail = t@localhost\n")
	if err := newProjectFolder("fresh"); err != nil || whyOneByOne(at("fresh")) != "" || gitBranch(at("fresh")) != "main" || !isEmptyProject(at("fresh")) {
		t.Fatal(err, whyOneByOne(at("fresh")))
	}
	write(t, filepath.Join(home, "gitconfig"), "[user]\n\tname = T\n\temail = t@localhost\n[init]\n\tdefaultBranch = trunk\n")
	if err := newProjectFolder("theirs"); err != nil || gitBranch(at("theirs")) != "trunk" {
		t.Fatal(err, gitBranch(at("theirs")))
	}
	t.Setenv("PATH", home)
	if err := newProjectFolder("gitless"); err != nil || !isDir(at("gitless")) {
		t.Fatal(err)
	}
}

func TestTidyKeepsWork(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "b.txt", "b\n", "b")
	tidyCopy(w)
	if gitBranch(w.Dir) != "hgm-aaaaaa" {
		t.Fatal("a branch that isn't merged was let go")
	}
}

func TestCantCopy(t *testing.T) {
	r := newAutoRig(t)
	two := func(on bool) int { return r.call("POST", "auto", map[string]any{"two": on}) }
	if two(true) != 409 || r.c.auto().Two {
		t.Fatal("on without git")
	}
	main := r.c.projectDir()
	makeRepo(t, main)
	if two(true) != 200 || !r.c.auto().Two || !r.c.auto().On {
		t.Fatal("not on")
	}
	if two(false) != 200 || r.c.auto().Two || !r.c.auto().On {
		t.Fatal("not off, or the queue with it")
	}
}

// twoRig is a project where two go at once.
func twoRig(t *testing.T) (*autoRig, string) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	if r.call("POST", "auto", map[string]any{"two": true}) != 200 {
		t.Fatal("two at once didn't go on")
	}
	return r, main
}

func (r *autoRig) say(id, how, text string) (string, error) {
	return handleLocal(localRequest{Cmd: "task", Chat: r.room(id).meta.ID, To: how, Text: text})
}

func (r *autoRig) mustSay(id, how, text, wants string) {
	r.t.Helper()
	if out, err := r.say(id, how, text); err != nil || !strings.Contains(out, wants) {
		r.t.Fatalf("%s %s: %q %v", id, how, out, err)
	}
}

// idle ends the task's turn, long enough ago.
func (r *autoRig) idle(id string) {
	c := r.room(id)
	r.lineIn(c, turnDone)
	c.mu.Lock()
	c.lastUse = time.Now().Add(-2 * autoQuiet)
	c.mu.Unlock()
	r.c.autoStep()
}

func (r *autoRig) stage(id string) (merge string) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.job(id).Merge
}

func TestTwoAtOnce(t *testing.T) {
	r, main := twoRig(t)
	r.add("A", "B", "C")
	r.doing("A", "B")
	a, b := r.room("A").projectDir(), r.room("B").projectDir()
	if a == b || a == main || b == main || gitBranch(a) != r.todo("A").Key || gitBranch(b) != r.todo("B").Key {
		t.Fatal(a, b)
	}
	r.got("You work in a copy of the project: " + a)
	r.got("hegemon task merge")

	commit(t, a, "a2.txt", "a\n", "from A\n\nTask: "+r.todo("A").Key)
	commit(t, b, "b2.txt", "b\n", "from B\n\nTask: "+r.todo("B").Key)
	if _, err := r.say("A", "done", "ready"); err == nil {
		t.Fatal("done before it's merged")
	}
	if _, err := r.say("A", "land", ""); err == nil {
		t.Fatal("landed out of turn")
	}
	r.mustSay("A", "merge", "", "your turn")
	r.mustSay("B", "merge", "", "in line")
	r.idle("B")
	if r.stage("B") != mergeWaits || r.room("B").busy() {
		t.Fatal("B isn't left to wait")
	}
	r.mustSay("A", "land", "", "Merged into main: 1 commit")
	if read(filepath.Join(main, "a2.txt")) != "a\n" {
		t.Fatal("not in the project's folder")
	}
	waitFor(t, "B's turn", func() bool { return r.stage("B") == mergeNow }) // A may be installing: that holds up nobody
	if r.stage("A") != "" {
		t.Fatal("A still has the turn")
	}
	r.got("main has 1 commits you don't have")
	r.mustSay("A", "merge", "", "in main already") // asked once more, it doesn't stand in line for nothing
	if _, err := r.say("A", "land", ""); err == nil {
		t.Fatal("landed out of turn")
	}
	r.reportIn("A", "done", "ready")
	r.doing("B", "C")
	if r.stage("B") != mergeNow || r.room("C").projectDir() != a {
		t.Fatal("B isn't merging, or C isn't in A's copy")
	}
	if gitOK(main, "rev-parse", "-q", "--verify", "refs/heads/"+r.doneTodo("A").Key) {
		t.Fatal("A's branch is still there")
	}
	if w := r.doneTodo("A").work(); len(w.Parts) != 1 || w.Parts[0].Commits[0].Subject != "from A" {
		t.Fatalf("A's commits: %+v", w)
	}
	if _, err := r.say("B", "land", ""); err == nil || !strings.Contains(err.Error(), "moved on") {
		t.Fatal(err)
	}
	gitRun(t, b, "rebase", "-q", "main")
	r.mustSay("B", "land", "", "Merged into main")
	r.reportIn("B", "done", "ready")
	if s := gitRun(t, main, "log", "--format=%s"); s != "from B\nfrom A\nfirst" {
		t.Fatal(s)
	}
}

// The first in line has a command running in the background: the next one, ready, merges before it, and it goes after that.
func TestMergePastBackground(t *testing.T) {
	r, _ := twoRig(t)
	if r.call("POST", "auto", map[string]any{"at_once": 3}) != 200 {
		t.Fatal("three at once didn't go on")
	}
	r.add("A", "B", "C")
	r.doing("A", "B", "C")
	for _, id := range []string{"A", "B", "C"} {
		commit(t, r.room(id).projectDir(), id+".txt", "x\n", "from "+id+"\n\nTask: "+r.todo(id).Key)
	}
	land := func(id string) {
		t.Helper()
		gitRun(t, r.room(id).projectDir(), "rebase", "-q", "main")
		r.mustSay(id, "land", "", "Merged into main")
	}
	one := func(id string) {
		t.Helper()
		waitFor(t, id+"'s turn", func() bool { return r.stage(id) == mergeNow })
		for _, o := range []string{"A", "B", "C"} {
			if o != id && r.stage(o) == mergeNow {
				t.Fatal("two merge at once:", id, o)
			}
		}
	}
	r.mustSay("C", "merge", "", "your turn")
	r.mustSay("A", "merge", "", "in line")
	r.lineIn(r.room("A"), startsNow())
	r.idle("A")
	r.mustSay("B", "merge", "", "in line")
	r.idle("B")
	land("C")
	one("B")
	if r.stage("A") != mergeWaits {
		t.Fatal("A lost its place:", r.stage("A"))
	}
	// Its command ends while B merges: it waits for its turn, and gets it.
	r.lineIn(r.room("A"), bgEnds)
	r.idle("A")
	one("B")
	land("B")
	one("A")
	land("A")
}

// Alone in line, a task whose command never ends gets its turn all the same, and not at once: it may be its checks.
func TestMergePastServer(t *testing.T) {
	r, _ := twoRig(t)
	r.add("A", "B")
	r.doing("A", "B")
	for _, id := range []string{"A", "B"} {
		commit(t, r.room(id).projectDir(), id+".txt", "x\n", "from "+id+"\n\nTask: "+r.todo(id).Key)
	}
	r.mustSay("B", "merge", "", "your turn")
	r.mustSay("A", "merge", "", "in line")
	a := r.room("A")
	r.lineIn(a, startsNow())
	r.idle("A")
	r.mustSay("B", "land", "", "Merged into main")
	r.c.autoStep()
	if r.stage("A") != mergeWaits {
		t.Fatal("A's checks aren't waited for")
	}
	a.mu.Lock()
	a.lastUse = time.Now().Add(-mergeAlone - time.Second)
	a.mu.Unlock()
	r.c.autoStep()
	if r.stage("A") != mergeNow {
		t.Fatal("A never gets its turn")
	}
	r.got("still runs in the background")
}

// A project whose deploy wants nobody to merge meanwhile: the turn is kept until the report, or given away before it. And
// one that has given it away may fix something and merge again.
func TestLandHold(t *testing.T) {
	r, main := twoRig(t)
	r.add("A", "B")
	r.doing("A", "B")
	a := r.room("A").projectDir()
	commit(t, a, "a2.txt", "a\n", "from A\n\nTask: "+r.todo("A").Key)
	commit(t, r.room("B").projectDir(), "b2.txt", "b\n", "from B\n\nTask: "+r.todo("B").Key)
	r.mustSay("A", "merge", "", "land --hold")
	r.mustSay("B", "merge", "", "in line")
	r.idle("B")
	out, err := handleLocal(localRequest{Cmd: "task", Chat: r.room("A").meta.ID, To: "land", Hold: true})
	if err != nil || !strings.Contains(out, "nobody else merges until you report") {
		t.Fatal(out, err)
	}
	r.c.autoStep()
	if r.stage("A") != mergeNow || r.stage("B") != mergeWaits {
		t.Fatal(r.stage("A"), r.stage("B"))
	}
	r.mustSay("A", "merge", "", "finish what you kept it for")
	r.mustSay("A", "land", "", "gone to the next")
	waitFor(t, "B's turn", func() bool { return r.stage("B") == mergeNow })

	commit(t, a, "a3.txt", "a\n", "more of A\n\nTask: "+r.todo("A").Key)
	if _, err := r.say("A", "done", "ready"); err == nil {
		t.Fatal("done before the rest is merged")
	}
	r.mustSay("A", "merge", "", "in line")
	gitRun(t, r.room("B").projectDir(), "rebase", "-q", "main")
	r.mustSay("B", "land", "", "Merged into main")
	r.idle("A")
	waitFor(t, "A's turn", func() bool { return r.stage("A") == mergeNow })
	gitRun(t, a, "rebase", "-q", "main")
	r.mustSay("A", "land", "", "Merged into main: 1 commit")
	// It deploys from the newest main, which has moved on since.
	commit(t, main, "c.txt", "c\n", "from the chat")
	gitRun(t, a, "merge", "-q", "--ff-only", "main")
	r.reportIn("A", "done", "ready")
	if w := r.doneTodo("A").work(); len(w.Parts) != 1 || len(w.Parts[0].Commits) != 2 {
		t.Fatalf("A's commits: %+v", w)
	}
}

func (r *autoRig) doneTodo(id string) Todo {
	r.t.Helper()
	for end := time.Now().Add(patience); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		r.c.gitOver()
		r.c.mu.Lock()
		i := slices.IndexFunc(r.c.doneTodos, func(t Todo) bool { return t.ID == id })
		var t Todo
		if i >= 0 {
			t = r.c.doneTodos[i]
		}
		r.c.mu.Unlock()
		if i >= 0 {
			return t
		}
	}
	r.t.Fatal(id + " isn't done")
	return Todo{}
}

// A question in the middle gives the copy to the next task; the answer brings the work back, maybe in the
// other copy, with Claude's session.
func TestTwoBlocked(t *testing.T) {
	r, main := twoRig(t)
	r.add("A", "B", "C")
	r.doing("A", "B")
	a := r.room("A").projectDir()
	session := r.room("A").session()
	write(t, filepath.Join(claudeProjectDir(a), session+".jsonl"), "{}\n")
	t.Cleanup(func() {
		for _, d := range []string{main, copyDir(main, 1), copyDir(main, 2)} {
			os.RemoveAll(claudeProjectDir(d))
		}
	})
	write(t, filepath.Join(a, "half.txt"), "half\n")
	if _, err := r.say("A", "blocked", "Which one?"); err == nil || !strings.Contains(err.Error(), "half.txt") {
		t.Fatal("blocked with work not committed", err)
	}
	gitRun(t, a, "add", "-A")
	gitRun(t, a, "commit", "-q", "-m", "half of A")
	r.reportIn("A", "blocked", "Which one?")
	r.doing("B", "C")
	if r.room("C").projectDir() != a {
		t.Fatal("C isn't in A's copy")
	}
	if w := r.todo("A").work(); len(w.Parts) != 1 || w.Parts[0].Branch != r.todo("A").Key {
		t.Fatalf("A's unfinished work isn't shown: %+v", w)
	}
	r.reportIn("B", "done", "nothing to change")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "the blue one"})
	r.doing("A", "C")
	now := r.room("A").projectDir()
	if now == a || read(filepath.Join(now, "half.txt")) != "half\n" || gitBranch(now) != r.todo("A").Key {
		t.Fatal("its work isn't there:", now)
	}
	if _, err := os.Stat(filepath.Join(claudeProjectDir(now), session+".jsonl")); err != nil {
		t.Fatal("the session didn't come along:", err)
	}
}

func TestTwoStopped(t *testing.T) {
	r, _ := twoRig(t)
	r.add("A", "B")
	r.doing("A", "B")
	r.mustSay("A", "merge", "", "your turn")
	r.mustSay("B", "merge", "", "in line")
	r.idle("B")
	interrupt(r.room("B").meta.ID) // it does nothing now, but it's being done
	r.doing("A")
	if r.todo("B").Auto {
		t.Fatal("it would start again at once")
	}
	// Failing in the middle of a merge gives the turn back.
	r.c.mu.Lock()
	r.c.taskOver(r.job("A"), "failed", "broke")
	r.c.mu.Unlock()
	r.call("POST", "starttodo", map[string]any{"id": "B"})
	r.doing("B")
	r.mustSay("B", "merge", "", "your turn")
}

func TestAlone(t *testing.T) {
	r, _ := twoRig(t)
	r.add("A")
	r.doing("A")
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "add", Text: "all over the place", Alone: true}); err != nil {
		t.Fatal(err)
	}
	r.add("C")
	time.Sleep(200 * time.Millisecond)
	r.doing("A") // the one that goes alone waits, and C doesn't overtake it
	r.c.mu.Lock()
	next := r.c.todos[1].ID
	r.c.mu.Unlock()
	r.few("next", next)
	r.reportIn("A", "done", "ok")
	var alone string
	waitFor(t, "alone", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		jobs := r.c.auto().Jobs
		if len(jobs) == 1 {
			alone = jobs[0].Task
		}
		return len(jobs) == 1 && alone != "A"
	})
	r.doing(alone)
	if !r.todo(alone).Alone {
		t.Fatal("C went first")
	}
	time.Sleep(200 * time.Millisecond)
	r.doing(alone)
	r.few("alone", alone)
	r.reportIn(alone, "done", "ok")
	r.doing("C")
	r.few("", "") // nothing else waits
}

// few: the app is told why fewer go than the user set.
func (r *autoRig) few(why, task string) {
	r.t.Helper()
	var f *Few
	waitFor(r.t, "why fewer go: "+why, func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		if f = r.c.auto().Few; why == "" {
			return f == nil
		}
		return f != nil && *f == Few{why, task}
	})
}

// The number changed while tasks are being done: they end as they began.
func TestTwoSwitched(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	r.add("A", "B", "C", "D")
	r.doing("A")
	r.few("", "")
	a := r.room("A").projectDir()
	r.call("POST", "auto", map[string]any{"two": true})
	r.doing("A", "B")
	if a == main || a != r.room("A").projectDir() || r.room("B").projectDir() == main {
		t.Fatal("not where they should be")
	}
	r.reportIn("A", "done", "ok")
	r.doing("B", "C")
	r.call("POST", "auto", map[string]any{"two": false})
	r.reportIn("B", "done", "ok")
	r.doing("C")
	r.reportIn("C", "done", "ok")
	r.doing("D")
	if r.room("D").projectDir() == main {
		t.Fatal("D is in the project's folder")
	}
}

// The project loses its git: what a task had on its branch goes on in the folder as far as it can, and nothing hangs.
func TestGitGone(t *testing.T) {
	r, main := twoRig(t)
	r.add("A", "B")
	r.doing("A", "B")
	r.reportIn("A", "done", "ok")
	r.doing("B") // A is over
	os.Rename(filepath.Join(main, ".git"), filepath.Join(main, ".git-away"))
	r.add("C")
	time.Sleep(100 * time.Millisecond)
	r.doing("B")
	r.lineIn(r.room("B"), turnDone)
	r.c.roomTurnEnded("B", "", true)
	r.doing("C")
	if r.room("C").projectDir() != main {
		t.Fatal("C isn't in the folder")
	}
}

func TestCopiesFollow(t *testing.T) {
	r, main := twoRig(t)
	r.add("A")
	r.doing("A")
	r.reportIn("A", "done", "ok")
	waitFor(t, "over", func() bool { return r.state() == "||true" })
	if r.call("POST", "rename", map[string]any{"name": "uno"}) != 200 {
		t.Fatal("not renamed")
	}
	to := filepath.Join(filepath.Dir(main), "uno")
	if len(copiesOf(to)) != 1 || filepath.Base(copyDir(to, 1)) != "uno-1" {
		t.Fatal("the copy didn't follow", copiesOf(to))
	}
	if _, err := os.Stat(copyDir(main, 1)); err == nil {
		t.Fatal("the old one is still there")
	}
	if got := outOfCopy(filepath.Join(copyDir(to, 1))); realPath(got) != realPath(to) {
		t.Fatal("secrets would be looked for in", got)
	}
	r.add("B")
	r.doing("B")
}

func TestUse(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "hegemon")
	if err := buildServer(bin); err != nil {
		t.Skip("no go here: ", err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	use := func(what, script string) *exec.Cmd {
		cmd := exec.Command(bin, "use", what, "--", "/bin/sh", "-c", script)
		cmd.Env = append(os.Environ(), "HEGEMON_LOCKS="+filepath.Join(dir, "locks"))
		return cmd
	}
	free := filepath.Join(dir, "free") // the first holds them till then, however slow the computer
	first := use("phone,sim", "echo a >> "+log+"; while [ ! -e "+free+" ]; do sleep 0.1; done; echo b >> "+log)
	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { write(t, free, "") })
	waitFor(t, "first", func() bool { return read(log) != "" })
	out, err := use("other", "echo free").CombinedOutput()
	if err != nil || string(out) != "free\n" || read(log) != "a\n" {
		t.Fatal(string(out), err)
	}
	said, err := os.Create(filepath.Join(dir, "said"))
	if err != nil {
		t.Fatal(err)
	}
	defer said.Close()
	second := use("phone", "echo c >> "+log+"; exit 3")
	second.Stdout, second.Stderr = said, said
	if err := second.Start(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the second waits", func() bool { return strings.Contains(read(said.Name()), "waiting for phone") })
	if read(log) != "a\n" {
		t.Fatal("it didn't wait: ", read(log))
	}
	write(t, free, "")
	if err := second.Wait(); err == nil || second.ProcessState.ExitCode() != 3 || read(log) != "a\nb\nc\n" {
		t.Fatal(read(log), read(said.Name()), err)
	}
	first.Wait()
}

func lookGit() (string, error) { return exec.LookPath("git") }

// lockIn leaves in the copy the lock of a git killed halfway, that old.
func lockIn(t *testing.T, dir string, old time.Duration) string {
	t.Helper()
	p := filepath.Join(gitRun(t, dir, "rev-parse", "--absolute-git-dir"), "index.lock")
	write(t, p, "")
	at := time.Now().Add(-old)
	if err := os.Chtimes(p, at, at); err != nil {
		t.Fatal(err)
	}
	return p
}

// A git killed in the middle of a commit leaves its lock: an old one goes when the copy is opened, with nothing of the unfinished work
// lost; a fresh one stays, and one in a copy where a program works.
func TestCopyLeftLocked(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	write(t, filepath.Join(w.Dir, "half.txt"), "half")
	lock := lockIn(t, w.Dir, 0)
	if _, err := openCopy(main, 1, "hgm-bbbbbb", ""); err == nil || !there(lock) {
		t.Fatal("a fresh lock was removed", err)
	}
	lockIn(t, w.Dir, time.Hour)
	cmd := exec.Command("/bin/sh", "-c", "echo; cat")
	cmd.Dir = w.Dir
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	io.ReadFull(out, make([]byte, 1)) // it's up
	_, err := openCopy(main, 1, "hgm-bbbbbb", "")
	in.Close()
	cmd.Wait()
	if err == nil || !there(lock) {
		t.Fatal("a lock was removed under a program", err)
	}
	workIn(t, main, 1, "hgm-bbbbbb")
	if there(lock) || there(filepath.Join(w.Dir, "half.txt")) {
		t.Fatal("the lock or the other's work is still there")
	}
	lockIn(t, w.Dir, time.Hour) // also where the branch is there already
	workIn(t, main, 1, "hgm-bbbbbb")
	if there(lock) {
		t.Fatal("the lock is still there")
	}
	workIn(t, main, 1, "hgm-aaaaaa")
	if read(filepath.Join(w.Dir, "half.txt")) != "half" {
		t.Fatal("the unfinished work is lost")
	}
}

// A copy that doesn't open: the task begins in another at once, not in the project's folder, so merging goes on; the one that didn't
// open stays as it is, and the next task isn't given it.
func TestCopyBroken(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	bad := workIn(t, main, 1, "hgm-zzzzzz")
	write(t, filepath.Join(bad.Dir, "half.txt"), "half")
	lock := lockIn(t, bad.Dir, 0)
	r.add("A", "B")
	r.doing("A")
	if got := r.room("A").projectDir(); got != copyDir(main, 2) {
		t.Fatal(got)
	}
	r.c.mu.Lock()
	j, _ := r.c.auto().job("A")
	a := r.c.todos[r.c.todoAt("A")]
	free := r.c.mergeFree("A")
	r.c.mu.Unlock()
	if j.Copy != 2 || a.lastRun().Repos[0].Copy != 2 || a.NoCopy != "" || !free {
		t.Fatalf("%+v %+v %v", j, a.lastRun().Repos, free)
	}
	if read(filepath.Join(bad.Dir, "half.txt")) != "half" || gitBranch(bad.Dir) != "hgm-zzzzzz" || !there(lock) {
		t.Fatal("the copy that didn't open was changed")
	}
	if n := pickCopy(main, "hgm-x", 1, []int{2}); n != 3 {
		t.Fatal("it's given out again:", n)
	}
	if n := pickCopy(main, "hgm-zzzzzz", 0, []int{2}); n != 1 {
		t.Fatal("its own task doesn't find it:", n)
	}
	r.reportIn("A", "done", "ok")
	r.doing("B")
	if got := r.room("B").projectDir(); got != copyDir(main, 2) {
		t.Fatal(got)
	}
}

// The task's own unfinished work is in the copy that doesn't open: it isn't begun elsewhere without it.
func TestCopyBrokenOwn(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	write(t, filepath.Join(w.Dir, "half.txt"), "half")
	workIn(t, main, 2, "hgm-bbbbbb")
	why := io.ErrUnexpectedEOF
	got, j, err := r.c.otherPlace(r.c, Todo{ID: "A", Key: "hgm-aaaaaa"}, Job{Task: "A", Copy: 1, Base: "main"}, why)
	if got != nil || j.Copy != 1 || err != why || gitBranch(copyDir(main, 2)) != "hgm-bbbbbb" {
		t.Fatal(got, j, err)
	}
}
