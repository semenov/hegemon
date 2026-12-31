package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// gitTimes makes git's time short.
func gitTimes(t *testing.T, looks, works time.Duration) {
	set := func(a, b, c time.Duration) {
		serving.Lock() // a step under way reads them
		defer serving.Unlock()
		gitLooks, gitWorks, gitGrace = a, b, c
	}
	a, b, c := gitLooks, gitWorks, gitGrace
	set(looks, works, 300*time.Millisecond)
	t.Cleanup(func() { set(a, b, c) })
}

// hangs is a script that leaves the ids of itself and of what it started, and never ends, nor listens to a word.
func hangs(t *testing.T) (script, pids string) {
	dir := t.TempDir()
	script, pids = filepath.Join(dir, "hangs"), filepath.Join(dir, "pids")
	write(t, script, fmt.Sprintf("#!/bin/sh\ntrap '' TERM\necho $$ >> %[1]s\n(trap '' TERM; while :; do sleep 0.1; done) &\necho $! >> %[1]s\nwhile :; do sleep 0.1; done\n", pids))
	os.Chmod(script, 0o755)
	return script, pids
}

func allGone(t *testing.T, pids string) {
	t.Helper()
	ids := strings.Fields(read(pids))
	if len(ids) < 2 {
		t.Fatalf("it never ran: %q", ids)
	}
	for _, id := range ids {
		pid, _ := strconv.Atoi(id)
		waitFor(t, "process "+id+" is gone", func() bool { return syscall.Kill(pid, 0) != nil })
	}
}

func TestGitTime(t *testing.T) {
	for args, long := range map[string]bool{
		"status --porcelain": false, "rev-parse HEAD": false, "worktree add x": true, "-c merge.autoStash=false merge x": true, "--literal-pathspecs reset -q": true,
		"cat-file -e x": false, "cat-file --filters x": true, "-c user.name=x -c user.email=y commit -m merge": true, "log merge": false,
	} {
		if got := gitTime(strings.Fields(args)); (got == gitWorks) != long {
			t.Errorf("%s: %v", args, got)
		}
	}
}

// A filter that hangs: git is over in its time, with all it had started, and no "no" is made of that.
func TestGitHangs(t *testing.T) {
	main := gitRig(t)
	script, pids := hangs(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "b.txt", "b\n", "its work")
	gitRun(t, main, "config", "filter.slow.clean", script)
	write(t, filepath.Join(main, ".git", "info", "attributes"), "*.txt filter=slow\n")
	write(t, filepath.Join(w.Dir, "a.txt"), "two\n")
	gitTimes(t, 3*time.Second, 3*time.Second) // on a loaded computer git needs a second to come to the filter
	began := time.Now()
	if _, err := w.dirty(); !errors.Is(err, errGitLate) || time.Since(began) > 15*time.Second {
		t.Fatal(err, time.Since(began))
	}
	allGone(t, pids)
	if err := notLanded(w); !errors.Is(err, errGitLate) {
		t.Fatal(err)
	}
	tidyCopy(w)
	if !hasBranch(main, "hgm-aaaaaa") {
		t.Fatal("the branch went with its work")
	}
}

// A git that doesn't end at all: what isn't known isn't taken for "there's no such branch", which would begin it anew.
func TestGitNoAnswer(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "b.txt", "b\n", "its work")
	head := gitHead(w.Dir)
	script, pids := hangs(t)
	bin := t.TempDir()
	os.Symlink(script, filepath.Join(bin, "git"))
	path := os.Getenv("PATH")
	os.Setenv("PATH", bin+":"+path)
	defer os.Setenv("PATH", path)
	gitTimes(t, 700*time.Millisecond, 700*time.Millisecond)
	if err := w.open("main"); !errors.Is(err, errGitLate) {
		t.Error(err)
	}
	if _, err := oneByOne(main); !errors.Is(err, errGitLate) {
		t.Error(err)
	}
	if _, err := baseOf(main); !errors.Is(err, errGitLate) {
		t.Error(err)
	}
	if err := keepChanged(main, w.Dir, t.TempDir()); !errors.Is(err, errGitLate) {
		t.Error(err)
	}
	dropEmpty(main, "hgm-aaaaaa")
	allGone(t, pids)
	os.Setenv("PATH", path)
	if gitRun(t, main, "rev-parse", "hgm-aaaaaa") != head {
		t.Fatal("the branch has moved")
	}
}

// Something a hook leaves running, with git's output still open, doesn't hold git.
func TestHookLeaves(t *testing.T) {
	main := gitRig(t)
	gitTimes(t, 20*time.Second, 20*time.Second)
	write(t, filepath.Join(main, ".git", "hooks", "post-commit"), "#!/bin/sh\nsleep 8 &\n")
	os.Chmod(filepath.Join(main, ".git", "hooks", "post-commit"), 0o755)
	began := time.Now()
	if _, err := git(main, "commit", "-q", "--allow-empty", "-m", "x"); err != nil || time.Since(began) > 5*time.Second {
		t.Fatal(err, time.Since(began))
	}
}

// A merge stopped in the middle, with some files written already: the project's folder is as it was, what isn't committed there too.
func TestMergeStopped(t *testing.T) {
	main := gitRig(t)
	commit(t, main, "gone.txt", "gone\n", "one that goes")
	commit(t, main, "z.slow", "slow\n", "slow")
	commit(t, main, "z2.txt", "z\n", "more")
	w := workIn(t, main, 1, "hgm-aaaaaa")
	write(t, filepath.Join(w.Dir, "a.txt"), "one\ntwo\n")
	write(t, filepath.Join(w.Dir, "new", "deep", "n.txt"), "n\n")
	write(t, filepath.Join(w.Dir, "z.slow"), "slower\n")
	os.Remove(filepath.Join(w.Dir, "gone.txt"))
	gitRun(t, w.Dir, "add", "-A")
	gitRun(t, w.Dir, "commit", "-q", "-m", "its work")
	write(t, filepath.Join(main, "a.txt"), "zero\none\n") // the user's, in the same file
	write(t, filepath.Join(main, "z2.txt"), "staged\n")
	gitRun(t, main, "add", "z2.txt")
	was, head := gitRun(t, main, "status", "--porcelain"), gitHead(main)

	script, pids := hangs(t)
	only := filepath.Join(t.TempDir(), "only") // while git holds the index, so in the merge itself and not in what's looked at before
	write(t, only, fmt.Sprintf("#!/bin/sh\n[ -e '%s' ] && exec '%s'\nexec cat\n", filepath.Join(main, ".git", "index.lock"), script))
	os.Chmod(only, 0o755)
	gitRun(t, main, "config", "filter.slow.smudge", only)
	write(t, filepath.Join(main, ".git", "info", "attributes"), "*.slow filter=slow\n")
	gitTimes(t, 20*time.Second, 4*time.Second)
	go func() { // the user, while it hangs
		for range 600 {
			if n := filepath.Join(main, "new", "deep", "n.txt"); there(pids) && there(n) {
				os.WriteFile(n, []byte("the user's\n"), 0o644)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	_, err := land(w)
	if !errors.Is(err, errGitLate) || !strings.Contains(err.Error(), "git merge: ") || !strings.Contains(err.Error(), "new/deep/n.txt. Name them") {
		t.Fatal(err)
	}
	if kept, _ := filepath.Glob(filepath.Join(keptDir(main), "was", "*", "new", "deep", "n.txt")); len(kept) != 1 || read(kept[0]) != "the user's\n" {
		t.Fatal("what the user wrote meanwhile is gone", kept)
	}
	allGone(t, pids)
	write(t, filepath.Join(main, ".git", "info", "attributes"), "")
	if now := gitRun(t, main, "status", "--porcelain"); now != was || gitHead(main) != head || there(filepath.Join(main, ".git", "index.lock")) || there(filepath.Join(main, "new")) {
		t.Fatalf("%q, it was %q", now, was)
	}
	if read(filepath.Join(main, "a.txt")) != "zero\none\n" || read(filepath.Join(main, "gone.txt")) != "gone\n" || read(filepath.Join(main, "z.slow")) != "slow\n" {
		t.Fatal("not as it was")
	}
	gitTimes(t, 20*time.Second, 20*time.Second)
	if l, err := land(w); err != nil || gitHead(main) != l.Head || read(filepath.Join(main, "a.txt")) != "zero\none\ntwo\n" {
		t.Fatal(err)
	}
}

// Only a hook after the merge hangs: it's merged.
func TestMergeHookHangs(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "b.txt", "b\n", "its work")
	script, pids := hangs(t)
	os.Symlink(script, filepath.Join(main, ".git", "hooks", "post-merge"))
	gitTimes(t, 20*time.Second, 3*time.Second)
	if l, err := land(w); err != nil || gitHead(main) != l.Head || gitRun(t, main, "status", "--porcelain") != "" {
		t.Fatal(err)
	}
	allGone(t, pids)
}

// While git hangs as a task ends and the next one is to begin, the chat answers; the one that can't begin says why in the end.
func TestChatAnswersWhileGitHangs(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	r.add("A")
	r.doing("A")
	commit(t, r.room("A").projectDir(), "b.txt", "b\n", "work of A")
	script, pids := hangs(t)
	bin := t.TempDir()
	path := os.Getenv("PATH")
	defer os.Setenv("PATH", path)
	gitTimes(t, time.Second, time.Second)
	retry := autoRetry
	autoRetry = 0
	defer func() { autoRetry = retry }()
	quick := func(what string) {
		t.Helper()
		began := time.Now()
		r.c.mu.Lock()
		r.c.mu.Unlock()
		if d := time.Since(began); d > 300*time.Millisecond {
			t.Fatalf("%s: the chat didn't answer for %v", what, d)
		}
	}
	os.Symlink(script, filepath.Join(bin, "git"))
	os.Setenv("PATH", bin+":"+path)
	r.c.mu.Lock()
	began := time.Now()
	r.c.taskOver(r.job("A"), "failed", "broke")
	r.c.mu.Unlock()
	if d := time.Since(began); d > 300*time.Millisecond {
		t.Fatalf("the end took %v", d)
	}
	r.add("B")
	for range 40 {
		quick("B begins")
		time.Sleep(50 * time.Millisecond)
	}
	for end := time.Now().Add(60 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		r.c.mu.Lock()
		b := r.c.todos[r.c.todoAt("B")]
		jobs := len(r.c.auto().Jobs)
		r.c.mu.Unlock()
		if b.Failed {
			if !strings.Contains(b.Skipped, "Git doesn't answer in the project's folder") || !strings.Contains(russian(b.Skipped), "Git не отвечает") || jobs != 0 || b.Running {
				t.Fatalf("%q %d", b.Skipped, jobs)
			}
			break
		}
		if time.Now().After(end) {
			t.Fatal("B never said why it can't begin")
		}
		r.c.autoStep()
	}
	os.Setenv("PATH", path)
	r.c.gitOver()
	allGone(t, pids)
}

// A hook that hangs as the copy is made ready: the task says so after some tries, and never goes to work in the project's folder, where the
// same hook waits and nothing could be merged meanwhile.
func TestHookHangsAtStart(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	script, pids := hangs(t)
	os.Symlink(script, filepath.Join(main, ".git", "hooks", "post-checkout"))
	gitTimes(t, 20*time.Second, 3*time.Second)
	retry := autoRetry
	autoRetry = 0
	defer func() { autoRetry = retry }()
	r.add("A")
	for end := time.Now().Add(60 * time.Second); !r.todo("A").Failed; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("it never said why: %+v", r.todo("A"))
		}
		r.c.autoStep()
	}
	if a := r.todo("A"); !strings.Contains(a.Skipped, "git didn't finish in time") || a.NoCopy != "" || len(copiesOf(main)) != 0 || there(copyDir(main, 1)) {
		t.Fatalf("%q, %q, %v", a.Skipped, a.NoCopy, copiesOf(main))
	}
	allGone(t, pids)
}

// The server ended before a run's commits were looked up: the next start does it.
func TestLookAfterStart(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	r.add("A")
	r.doing("A")
	commit(t, r.room("A").projectDir(), "b.txt", "b\n", "work of A")
	r.c.settleMu.Lock() // nobody gets to it
	r.c.mu.Lock()
	r.c.taskOver(r.job("A"), "failed", "broke")
	work := r.c.gitWork
	r.c.gitWork = nil // as if it had ended
	look := r.c.todos[r.c.todoAt("A")].Runs[0].Look
	r.c.mu.Unlock()
	r.c.settleMu.Unlock()
	if !look || len(work) == 0 {
		t.Fatal("nothing left to look at")
	}
	r.c.lookAfterStart()
	if run := r.todo("A").Runs[0]; run.Look || len(run.Repos[0].Unfinished) != 1 {
		t.Fatalf("%+v", run)
	}
}

// How the computer stands is measured beside the queue.
func TestLoadBeside(t *testing.T) {
	reset := func() {
		overload.Lock()
		overload.at, overload.seen, overload.since, overload.calm, overload.held, overload.looking = time.Time{}, time.Time{}, time.Time{}, time.Time{}, nil, false
		overload.Unlock()
	}
	focusSetup(t)
	was := os.Getenv(machineEnv)
	os.Unsetenv(machineEnv)
	reset()
	t.Cleanup(func() { os.Setenv(machineEnv, was); reset() })
	// While one look is under way nothing is known, and no other begins. Set by hand: a real one may end at any moment.
	overload.Lock()
	overload.looking = true
	overload.Unlock()
	known := loadKnown(time.Now())
	overload.Lock()
	begun := !overload.at.IsZero()
	overload.Unlock()
	if known || begun {
		t.Fatal("known before it was measured, or measured twice at once", known, begun)
	}
	reset()
	began := time.Now()
	if loadKnown(began) || time.Since(began) > 100*time.Millisecond {
		t.Fatal("it waited, or made it up", time.Since(began))
	}
	for end := time.Now().Add(20 * time.Second); !loadKnown(time.Now()); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("never measured")
		}
	}
}
