package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// run: the task hands a command over, as `lunokod task run` does it.
func (r *autoRig) run(id, cmd string, noFiles bool) Link {
	r.t.Helper()
	out, err := handleLocal(localRequest{Cmd: "task", Chat: r.room(id).meta.ID, To: "run", Title: "Tests of " + id,
		Run: &runAsk{Cmd: cmd, Then: "count them", Dir: r.room(id).projectDir(), NoFiles: noFiles, Pids: ownPids()}})
	if err != nil {
		r.t.Fatal(err)
	}
	var g runGiven
	if err := json.Unmarshal([]byte(out), &g); err != nil {
		r.t.Fatal(out, err)
	}
	if err := startRunner(g.Folder, []string{"/bin/sh", "-c", cmd}); err != nil {
		r.t.Fatal(err)
	}
	r.t.Cleanup(func() { os.WriteFile(filepath.Join(g.Folder, "stop"), nil, 0o600) })
	runs := longRuns(id)
	return runs[len(runs)-1]
}

func lookAll() {
	for _, l := range linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.Run.How == "" }) {
		lookLong(l)
	}
}

func (r *autoRig) ended(id, how string) {
	r.t.Helper()
	for end := time.Now().Add(20 * time.Second); len(longRuns(id)) > 0; time.Sleep(50 * time.Millisecond) { // in a container nobody buries the dead, and the runner waits for them
		if lookAll(); time.Now().After(end) {
			r.t.Fatal(id + "'s command isn't " + how)
		}
	}
	var last *LongRun
	for _, l := range linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.From.Task == id }) {
		if last == nil || l.Run.No > last.No {
			last = l.Run
		}
	}
	if last.How != how {
		r.t.Fatalf("%s, not %s", last.How, how)
	}
}

func longRig(t *testing.T, ids ...string) (r *autoRig, main string) {
	r = newAutoRig(t)
	main = r.c.projectDir()
	makeRepo(t, main)
	r.add(ids...)
	r.doing("A")
	return r, main
}

// placed: exactly these have their places, whether their agents are busy or not.
func (r *autoRig) placed(ids ...string) {
	r.t.Helper()
	waitFor(r.t, "in their places: "+strings.Join(ids, " "), func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		var got []string
		for _, j := range r.c.auto().Jobs {
			got = append(got, j.Task)
		}
		return sameSet(got, ids)
	})
}

func (r *autoRig) parked(id string) bool { t := r.todo(id); return t.Parked && !t.Running }

// In a copy: the place goes to the next at once, the copy stays with the one that waits, dirty as it is.
func TestLongInCopy(t *testing.T) {
	r, _ := longRig(t, "A", "B", "C")
	dir := r.room("A").projectDir()
	free := filepath.Join(t.TempDir(), "free")
	write(t, filepath.Join(dir, "half.txt"), "half\n")
	l := r.run("A", "echo 36/200; echo 37/200; while [ ! -e '"+free+"' ]; do sleep 0.1; done; cat '"+dir+"/half.txt'", false)
	r.mustSay("A", "runs", "", "r1: Tests of A")
	if _, err := r.say("A", "done", "ok"); err == nil || !strings.Contains(err.Error(), "r1 of this task still runs") {
		t.Fatal(err)
	}
	r.mustSay("A", "wait", "", "This copy stays yours")
	r.idle("A")
	r.doing("B")
	if !r.parked("A") || r.room("B").projectDir() == dir {
		t.Fatal("B is in A's copy")
	}
	waitFor(t, "its last line", func() bool { lookAll(); s := r.shown("A"); return len(s.Long) == 1 && s.Long[0].Last == "37/200" })
	if s := r.shown("A"); s.Long[0].Description != "Tests of A" || s.Long[0].Then != "count them" || s.Keeps != "" {
		t.Fatalf("%+v", s)
	}
	if status, x := callAPI(rpcRequest{Method: "GET", Path: "/api/chats/" + r.c.meta.ID + "/bgoutput?task=" + longTask + l.ID}); status != 200 || !strings.Contains(string(mustJSON(x)), "37/200") {
		t.Fatal(status, x)
	}
	// A script of its may log steps meanwhile.
	r.mustSay("A", "step", "half is done", "Logged")

	os.WriteFile(free, nil, 0o644)
	r.ended("A", "done")
	waitFor(t, "A has its news", func() bool { return r.todo("A").Go || r.todo("A").Running || !r.parked("A") || r.c.expects("A") })
	r.reportIn("B", "blocked", "Red or blue?")
	r.doing("A") // before C, that was never begun
	if r.room("A").projectDir() != dir || read(filepath.Join(dir, "half.txt")) != "half\n" {
		t.Fatal("not where it was")
	}
	r.got("It has ended well (exit code 0)")
	r.got("You had noted for then: count them")
	r.got("37/200")
}

// In the project's own folder nobody may change files under the command, unless it doesn't need them.
func TestLongInFolder(t *testing.T) {
	r := newAutoRig(t)
	r.add("A", "B")
	r.doing("A")
	r.run("A", "sleep 60", false)
	r.mustSay("A", "wait", "", "the project's own folder")
	r.idle("A")
	r.c.autoStep()
	r.placed("A")
	if s := r.shown("A"); s.Keeps != "folder" || len(s.Long) != 1 {
		t.Fatalf("%+v", s)
	}
	if strings.Contains(r.sentText(), "without saying") || strings.Contains(r.sentText(), "Go on with the task") {
		t.Fatal("it was nudged")
	}
	if out, err := handleLocal(localRequest{Cmd: "task", Chat: r.room("A").meta.ID, To: "halt", Key: "r1"}); err != nil {
		t.Fatal(out, err)
	}
	if s := r.shown("A"); len(s.Long) != 0 {
		t.Fatal("still there")
	}

	r.run("A", "sleep 60", true)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	r.c.mu.Lock()
	long := r.c.runsLong()
	r.c.mu.Unlock()
	if !r.parked("A") || !long {
		t.Fatal("not aside")
	}
	// The user stops the command: the task goes on and hears who did it.
	l := longRuns("A")[0]
	if r.call("POST", "stoptask", map[string]any{"task": longTask + l.ID}) != 200 {
		t.Fatal("not stopped")
	}
	r.ended("A", "stopped")
	r.reportIn("B", "blocked", "Red or blue?")
	r.doing("A")
	r.got("The user stopped it")
}

// The turn ended without a word: waiting is what it does.
func TestLongForgotToWait(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	r.run("A", "sleep 60", false)
	r.idle("A")
	r.c.autoStep()
	r.doing("B")
	if !r.parked("A") {
		t.Fatal("A keeps its place")
	}
}

func TestLongFails(t *testing.T) {
	r, _ := longRig(t, "A")
	r.run("A", "echo broken; exit 3", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.ended("A", "failed")
	r.doing("A")
	r.got("It failed, exit code 3")

	// The computer went down with it: the lock is free, and nothing says how it ended.
	l := r.run("A", "echo $$; sleep 60", false)
	waitFor(t, "it runs", func() bool { s, _ := longState(l.Run.Folder); return s.Pid > 0 && longAlive(l.Run.Folder) })
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	waitFor(t, "aside", func() bool { return r.parked("A") })
	s, _ := longState(l.Run.Folder)
	pg, _ := syscall.Getpgid(s.Pid)
	parent := parentOf(t, s.Pid)
	syscall.Kill(parent, syscall.SIGKILL)
	syscall.Kill(-pg, syscall.SIGKILL)
	editLink(l.ID, func(l *Link) { l.Created -= (2 * longStart).Milliseconds() })
	r.ended("A", "lost")
	r.doing("A")
	r.got("It was cut off")
}

// Quiet for long: the task looks at it, and it goes on running.
func TestLongQuiet(t *testing.T) {
	r, _ := longRig(t, "A")
	l := r.run("A", "echo begun; sleep 60", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	waitFor(t, "aside", func() bool { return r.parked("A") })
	waitFor(t, "output", func() bool { s, _ := longTail(l.Run.Folder, 100); return s == "begun" })
	old := time.Now().Add(-3 * bgHangs)
	os.Chtimes(filepath.Join(l.Run.Folder, "output"), old, old)
	l = editLink(l.ID, func(l *Link) { l.Created = old.UnixMilli() })
	lookLong(l)
	r.doing("A")
	r.got("Nothing new in its output for 45m")
	if len(longRuns("A")) != 1 {
		t.Fatal("it's over")
	}
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	waitFor(t, "aside again", func() bool { return r.parked("A") })
	lookAll()
	if !r.parked("A") {
		t.Fatal("woken at once again")
	}
}

// As many copies as may be, or a full disk: the place is kept, and given up as soon as it can be.
func TestLongLimits(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	was := diskFree
	t.Cleanup(func() { diskFree = was })
	r.c.mu.Lock()
	diskFree = func(string) int64 { return 1 << 30 }
	r.c.mu.Unlock()
	r.run("A", "sleep 60", false)
	r.mustSay("A", "wait", "", "The disk is nearly full")
	r.idle("A")
	r.c.autoStep()
	r.placed("A")
	if s := r.shown("A"); s.Keeps != "disk" {
		t.Fatal(s.Keeps)
	}
	r.c.mu.Lock()
	diskFree = func(string) int64 { return 1 << 40 }
	r.c.mu.Unlock()
	r.c.autoStep()
	r.doing("B")
	r.c.mu.Lock()
	held := r.c.heldCopies("")
	r.c.mu.Unlock()
	if len(held) != 1 {
		t.Fatal(held)
	}
}

// Deleted or stopped, a task takes its commands with it.
func TestLongEndsWithTask(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	r.run("A", "sleep 60", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	r.call("DELETE", "todos?todo=A", nil)
	r.ended("A", "stopped")

	l := r.run("B", "sleep 60", false)
	r.lineIn(r.room("B"), turnDone)
	r.c.roomTurnEnded("B", "", true)
	r.ended("B", "stopped")
	if s, _ := longState(l.Run.Folder); !s.Stopped {
		t.Fatalf("%+v", s)
	}
	if t2 := r.todo("B"); t2.Running {
		t.Fatal("B goes on")
	}
}

// One that waits the old way, for its own background work, doesn't hold the queue for hours either.
func TestAwayInBackground(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	a := r.room("A")
	r.lineIn(a, turnDone)
	a.mu.Lock()
	a.state.Background = []BgTask{{Task: "x", Type: "bash", Description: "tests", Wrote: time.Now().UnixMilli()}}
	a.lastUse = time.Now().Add(-bgAway - time.Minute)
	a.mu.Unlock()
	r.c.autoStep()
	r.placed("A", "B")
	r.c.mu.Lock()
	n, away := r.c.doing(false), r.c.away()
	r.c.mu.Unlock()
	if n != 1 || away != 1 || r.room("A").projectDir() == r.room("B").projectDir() {
		t.Fatal(n, away)
	}
}

// What starts another command isn't let through as our own.
func TestLongIsJudged(t *testing.T) {
	for _, s := range []string{"lunokod task run --title a --then b -- rm -rf /x", "cd /tmp && lunokod task run --title a -- ls"} {
		if ownCommand(s) {
			t.Error(s)
		}
	}
	if !ownCommand("lunokod task runs") || !ownCommand("lunokod task step 'run it'") {
		t.Error("ours are asked about")
	}
	if foldersGuarded && (homeSearch("lunokod task run --title a --then b -- find ~ -name x", "/tmp") == "" || homeSearch("lunokod use sim -- sh -c 'find ~ -name x'", "/tmp") == "") {
		t.Error("the search of home isn't seen")
	}
	if homeSearch("lunokod task run --title a --then b -- make test", "/tmp") != "" {
		t.Error("make test is stopped")
	}
	t.Setenv("LUNOKOD_CHAT", "x")
	t.Setenv(secretsOpen, "1")
	if err := cmdTaskRun([]string{"--title", "a", "--then", "b", "--", "ls"}); err == nil || !strings.Contains(err.Error(), "the other way round") {
		t.Error(err)
	}
	if got := shellLine([]string{"make", "a b", "it's"}); got != `make 'a b' 'it'\''s'` {
		t.Error(got)
	}
}

// A file the sandboxed command put a link in place of isn't read.
func TestLongReadsOnlyItsOwn(t *testing.T) {
	dir := t.TempDir()
	secret := filepath.Join(t.TempDir(), "key")
	os.WriteFile(secret, []byte("secret"), 0o600)
	os.Symlink(secret, filepath.Join(dir, "output"))
	if s, _ := longTail(dir, 100); s != "" {
		t.Fatal(s)
	}
	os.Remove(filepath.Join(dir, "output"))
	os.Link(secret, filepath.Join(dir, "output"))
	if s, _ := longTail(dir, 100); s != "" {
		t.Fatal(s)
	}
}

func TestSpareCopies(t *testing.T) {
	r, main := longRig(t, "A", "B")
	r.run("A", "sleep 60", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	old := time.Now().Add(-2 * spareIdle)
	for _, n := range copiesOf(main) {
		os.Chtimes(copyUsed(copyDir(main, n)), old, old)
	}
	r.c.dropOldCopies(time.Now())
	if n := copiesOf(main); !slices.Equal(n, []int{1, 2}) {
		t.Fatal("a copy in use is gone:", n)
	}
	r.reportIn("B", "blocked", "Red or blue?")
	waitFor(t, "B is over", func() bool { return !r.todo("B").Running })
	time.Sleep(100 * time.Millisecond)
	for _, n := range copiesOf(main) {
		os.Chtimes(copyUsed(copyDir(main, n)), old, old)
	}
	r.c.dropOldCopies(time.Now())
	if n := copiesOf(main); !slices.Equal(n, []int{1}) {
		t.Fatal("the spare one stays:", n)
	}
}

func parentOf(t *testing.T, pid int) int {
	out, err := exec.Command("ps", "-o", "ppid=", "-p", strconv.Itoa(pid)).Output()
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || n < 2 {
		t.Fatal("no parent", err)
	}
	return n
}

// A restart of the server, or its crash: the command goes on, and its end is heard of after it.
func TestLongOverRestart(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	free := filepath.Join(t.TempDir(), "free")
	l := r.run("A", "while [ ! -e '"+free+"' ]; do sleep 0.1; done; echo all of it", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	r.restart()
	linkStore.Lock()
	linkStore.byID = nil // as the next server has them: from the disk
	linkStore.Unlock()
	if !longAlive(l.Run.Folder) || !r.parked("A") || len(longRuns("A")) != 1 {
		t.Fatal("it's gone")
	}
	os.WriteFile(free, nil, 0o644)
	r.ended("A", "done")
	r.doing("B")
	r.reportIn("B", "blocked", "Red or blue?")
	r.doing("A")
	r.got("all of it")
}

// While it waits the user may ask how it goes: it's answered, and waits on.
func TestLongTalk(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	r.run("A", "echo 5/9; sleep 60", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	r.ask("A", "How is it going?", "t1")
	r.got("waits for a command that you left running")
	if out, err := r.commandIn("A", "runs", "", ""); err != nil || !strings.Contains(out, "5/9") {
		t.Fatal(out, err)
	}
	r.answers("A", "Five of nine.")
	waitFor(t, "answered", func() bool { return r.todo("A").Talking == nil })
	if !r.parked("A") || len(longRuns("A")) != 1 {
		t.Fatal("it waits no more")
	}
	if s := r.shown("A"); len(s.Thread) != 2 {
		t.Fatalf("%+v", s.Thread)
	}
}

// Nothing the tests start outlives them, whether they end or break off (main_test.go: endLeft, endWithTests).
func TestNothingLeft(t *testing.T) {
	if how := os.Getenv("LUNOKOD_LEAVES"); how != "" {
		folder := os.Getenv("LUNOKOD_LEAVES_IN")
		if err := startRunner(folder, []string{"/bin/sh", "-c", "sleep 7195 & while :; do sleep 0.1; done"}); err != nil {
			t.Fatal(err)
		}
		if err := exec.Command("/bin/sh", "-c", "exec sleep 7196").Start(); err != nil {
			t.Fatal(err)
		}
		if how == "breaks off" {
			os.Exit(3)
		}
		os.RemoveAll(folder) // as emptyState does, before the runner has looked for "stop"
		return
	}
	for _, how := range []string{"ends", "breaks off"} {
		folder := filepath.Join(t.TempDir(), "run")
		os.Mkdir(folder, 0o700)
		cmd := exec.Command(os.Args[0], "-test.run", "^TestNothingLeft$")
		cmd.Env = append(os.Environ(), "LUNOKOD_LEAVES="+how, "LUNOKOD_LEAVES_IN="+folder)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		out, err := cmd.CombinedOutput()
		if (err == nil) != (how == "ends") {
			t.Fatalf("%s: %v %s", how, err, out)
		}
		left := func() (all []string) {
			for _, p := range processes() {
				if strings.HasPrefix(p.stat, "Z") {
					continue
				}
				if strings.HasSuffix(p.cmd, " runner "+folder) || p.cmd == "sleep 7195" || how == "ends" && p.cmd == "sleep 7196" {
					all = append(all, p.cmd)
				}
			}
			return all
		}
		if how == "breaks off" { // the runner sees it a moment later
			waitFor(t, "the runner ends", func() bool { return len(left()) == 0 })
			syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // the other one, in the tests' own group
		} else if l := left(); len(l) > 0 {
			t.Fatal(how, l)
		}
	}
}
