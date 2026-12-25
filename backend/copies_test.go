package main

import (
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

func gitRig(t *testing.T) (main string) {
	focusSetup(t)
	main = filepath.Join(conf().ProjectsDir, "one")
	makeRepo(t, main)
	return main
}

func workIn(t *testing.T, main string, n int, branch string) workplace {
	t.Helper()
	w, err := openCopy(main, n, branch)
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
	if _, err := openCopy(main, 2, "hgm-bbbbbb"); err == nil || read(filepath.Join(copyDir(main, 2), "theirs")) != "x" {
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
	if len(w.Cut) != 1 || gitRun(t, w.Dir, "show", w.Cut[0]+":a.txt") != "both" {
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
		if _, _, err := land(w); err == nil || !strings.Contains(err.Error(), says) || at() != was {
			t.Fatalf("%s: %v", what, err)
		}
	}

	write(t, filepath.Join(w.Dir, "loose.txt"), "x")
	stays("not committed", "loose.txt")
	os.Remove(filepath.Join(w.Dir, "loose.txt"))

	write(t, filepath.Join(main, "b.txt"), "the user's\n")
	stays("a file in the way", "b.txt")
	os.Remove(filepath.Join(main, "b.txt"))

	commit(t, main, "c.txt", "c\n", "c")
	was = at()
	stays("main moved on", "moved on")
	gitRun(t, w.Dir, "rebase", "-q", "main")

	// The user's own changes in the project's folder stay, where they aren't in the way.
	write(t, filepath.Join(main, "a.txt"), "the user's\n")
	if cs, _, err := land(w); err != nil || len(cs) != 1 || cs[0].Commits[0].Subject != "b" {
		t.Fatal(cs, err)
	}
	if at() != gitHead(w.Dir) || read(filepath.Join(main, "b.txt")) != "b\n" || read(filepath.Join(main, "a.txt")) != "the user's\n" || gitRun(t, main, "status", "--porcelain") != " M a.txt" {
		t.Fatal("not merged as it should be:", gitRun(t, main, "status", "--porcelain"))
	}
	// In the way: main stays, and so do they.
	was = at()
	commit(t, w.Dir, "a.txt", "the task's\n", "a")
	stays("the user's change in the way", "a.txt")
	if read(filepath.Join(main, "a.txt")) != "the user's\n" {
		t.Fatal("the user's change is gone")
	}
	gitRun(t, main, "checkout", "-q", "a.txt")

	// The folder on another branch: only main moves.
	gitRun(t, main, "switch", "-q", "-c", "else")
	if cs, _, err := land(w); err != nil || len(cs) != 1 || at() != gitHead(w.Dir) || gitBranch(main) != "else" || read(filepath.Join(main, "a.txt")) != "one\n" {
		t.Fatal(cs, err)
	}
	if notLanded(w) != nil {
		t.Fatal(notLanded(w))
	}
	tidyCopy(w)
	if gitOK(main, "rev-parse", "-q", "--verify", "refs/heads/hgm-aaaaaa") || gitBranch(w.Dir) != "" {
		t.Fatal("the branch is still there")
	}
}

func TestLandIgnoredInTheWay(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	write(t, filepath.Join(w.Dir, "keep.log"), "the task's\n")
	gitRun(t, w.Dir, "add", "-f", "keep.log")
	gitRun(t, w.Dir, "commit", "-q", "-m", "log")
	write(t, filepath.Join(main, "keep.log"), "the user's\n")
	if _, _, err := land(w); err == nil || read(filepath.Join(main, "keep.log")) != "the user's\n" {
		t.Fatal("an ignored file was written over", err)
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
	makeRepo(t, filepath.Join(main, "sub", "x"))
	if two(true) != 409 {
		t.Fatal("on with a repository inside that would be committed")
	}
	os.RemoveAll(filepath.Join(main, "sub"))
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
	r.c.autoStep()
	if r.stage("B") != mergeWaits {
		t.Fatal("B got the turn while A has it") // A may be installing what it merged
	}
	r.reportIn("A", "done", "ready")
	r.doing("B", "C") // B was woken, C took A's copy
	if r.stage("B") != mergeNow || r.room("C").projectDir() != a {
		t.Fatal("B isn't merging, or C isn't in A's copy")
	}
	r.got("main has 1 commits you don't have")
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

func (r *autoRig) doneTodo(id string) Todo {
	r.t.Helper()
	for range 150 {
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
		time.Sleep(20 * time.Millisecond)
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

// Switched on or off while a task is being done: that one ends as it began, by itself.
func TestTwoSwitched(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	r.add("A", "B", "C", "D")
	r.doing("A")
	r.few("", "")
	r.call("POST", "auto", map[string]any{"two": true})
	r.few("folder", "A")
	time.Sleep(200 * time.Millisecond)
	r.doing("A")
	r.call("POST", "auto", map[string]any{"at_once": 1})
	r.few("", "")
	r.call("POST", "auto", map[string]any{"two": true})
	r.few("folder", "A")
	r.reportIn("A", "done", "ok")
	r.doing("B", "C")
	r.few("", "")
	r.call("POST", "auto", map[string]any{"two": false})
	c := r.room("C").projectDir()
	commit(t, c, "half.txt", "half\n", "half of C")
	write(t, filepath.Join(c, "more.txt"), "more\n")
	r.lineIn(r.room("C"), `{"type":"result","subtype":"success"}`)
	r.c.roomTurnEnded("C", "", true) // stopped
	r.reportIn("B", "done", "ok")
	r.doing("D")
	if r.room("D").projectDir() != main {
		t.Fatal("D isn't in the project's folder")
	}
	r.reportIn("D", "done", "ok")
	r.call("POST", "starttodo", map[string]any{"id": "C"})
	r.doing("C")
	key := r.todo("C").Key
	if r.room("C").projectDir() != main {
		t.Fatal("C isn't in the project's folder")
	}
	r.got("is on the branch " + key)
	gitRun(t, main, "merge", "-q", key) // it can: no copy holds the branch
	if read(filepath.Join(main, "more.txt")) != "more\n" {
		t.Fatal("what wasn't committed is lost")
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
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Skipf("no go here: %v %s", err, out)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	use := func(what, script string) *exec.Cmd {
		cmd := exec.Command(bin, "use", what, "--", "/bin/sh", "-c", script)
		cmd.Env = append(os.Environ(), "HEGEMON_LOCKS="+filepath.Join(dir, "locks"))
		return cmd
	}
	first := use("phone,sim", "echo a >> "+log+"; sleep 1.5; echo b >> "+log)
	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "first", func() bool { return read(log) != "" })
	out, err := use("other", "echo free").CombinedOutput()
	if err != nil || string(out) != "free\n" || read(log) != "a\n" {
		t.Fatal(string(out), err)
	}
	out, err = use("phone", "echo c >> "+log+"; exit 3").CombinedOutput()
	if err == nil || err.(*exec.ExitError).ExitCode() != 3 || read(log) != "a\nb\nc\n" || !strings.Contains(string(out), "waiting for phone") {
		t.Fatal(read(log), string(out), err)
	}
	first.Wait()
}
