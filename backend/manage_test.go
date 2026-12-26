package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// from is `hegemon task ...` in the project's chat, in its words "do X". Chat is r.c's, or HQ's.
func (r *autoRig) from(how, id, part, text string) (string, error) {
	return handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: how, Key: r.todo(id).Key, Part: part, Text: text})
}

func (r *autoRig) manages(how, id, part, text string, want ...string) string {
	r.t.Helper()
	out, err := r.from(how, id, part, text)
	if err != nil {
		r.t.Fatal(how, err)
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			r.t.Fatalf("%s: no %q in %s", how, w, out)
		}
	}
	return out
}

func numberOf(t *testing.T, l Link, cmd string) int {
	t.Helper()
	pid := 0
	waitFor(t, cmd+" runs", func() bool {
		for _, p := range processesOf(l, processes()) {
			if p.cmd == cmd {
				pid = p.pid
			}
		}
		return pid > 0
	})
	return pid
}

// As it was on Dec 26: the measurements are over, a command in the script never ends, and the rest of the script would go on without it.
func TestHaltOneProcess(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	l := r.run("A", "echo measured; sleep 7177; echo collected", false)
	r.run("A", "sleep 7178", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	pid := numberOf(t, l, "sleep 7177")
	out := r.manages("runs", "A", "", "", "r1: Tests of A", "last line", "measured", strconv.Itoa(pid)+"  ", "sleep 7177", "sleep 7178")
	if all, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "runs"}); err != nil || !strings.Contains(all, "sleep 7177") {
		t.Fatal(all, err, out)
	}
	if _, err := r.from("halt", "A", strconv.Itoa(pid), ""); err == nil {
		t.Fatal("ended without a word why")
	}
	for _, not := range []string{"1", strconv.Itoa(parentOf(t, parentOf(t, pid))), "r7", "-1", "0"} { // the system's first, the runner itself, nothing
		if out, err := r.from("halt", "A", not, "x"); err == nil {
			t.Fatal(not, out)
		}
	}
	r.manages("halt", "A", strconv.Itoa(pid), "The measurements are over, it hung", "is ended (sleep 7177)", "come to its end")
	runs := linksWhere(func(o *Link) bool { return o.ID == l.ID })
	if len(runs) != 1 || runs[0].Run.How != "done" || !strings.Contains(runs[0].Replies[0].Text, "collected") || !strings.Contains(runs[0].Replies[0].Text, "that hung: sleep 7177: The measurements are over, it hung") {
		t.Fatalf("%+v %+v", runs[0].Run, runs[0].Replies)
	}
	if left := longRuns("A"); len(left) != 1 || left[0].Run.No != 2 {
		t.Fatal("the other command isn't left alone")
	}
	if ev := r.todo("A").Events; !slices.ContainsFunc(ev, func(e TaskEvent) bool { return e.Kind == evFreed && e.Who == byChat }) {
		t.Fatalf("%+v", ev)
	}
}

// What the task's sandbox can write doesn't name whom the server ends.
func TestHaltNotByItsWord(t *testing.T) {
	r, _ := longRig(t, "A")
	l := r.run("A", "sleep 7179", false)
	numberOf(t, l, "sleep 7179")
	stranger := r.run("A", "sleep 7180", false)
	pid := numberOf(t, stranger, "sleep 7180")
	if err := (runnerState{Pid: pid}).write(l.Run.Folder); err != nil {
		t.Fatal(err)
	}
	if name, err := endProcess(l, pid); name != "" || err != nil {
		t.Fatal(name, err)
	}
}

func TestHaltWhole(t *testing.T) {
	r, _ := longRig(t, "A")
	r.run("A", "echo half; sleep 7181", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	waitFor(t, "aside", func() bool { return r.parked("A") })
	if _, err := r.from("stop", "A", "", "x"); err == nil || !strings.Contains(err.Error(), "hegemon task halt") {
		t.Fatal(err)
	}
	r.manages("halt", "A", "r1", "It hung on the stand", "r1 is stopped")
	r.ended("A", "stopped")
	r.doing("A")
	r.got("The project's manager stopped it, after")
	r.got("(why: It hung on the stand)")
	r.got("since it hung or was in the way")
}

func TestStopFromChat(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	r.run("A", "sleep 7182", false)
	was := stopWait
	stopWait = 300 * time.Millisecond // the stand-in for the agent doesn't hear Stop
	t.Cleanup(func() { stopWait = was })
	r.manages("stop", "A", "", "It goes round in circles", "is stopped where it was")
	r.ended("A", "stopped")
	a := r.todo("A")
	if who, why, ok := a.stoppedBy(); a.Running || a.Auto || !ok || who != byChat || why != "It goes round in circles" {
		t.Fatalf("%+v", a)
	}
	r.doing("B")
	r.c.mu.Lock()
	list := r.c.tasksText(5)
	told := slices.ContainsFunc(r.c.meta.News, func(n TaskNews) bool { return n.What == newsStopped })
	r.c.mu.Unlock()
	if !strings.Contains(list, "stopped by its manager") || told {
		t.Fatal(list, told)
	}
	if _, err := r.from("stop", "A", "", "again"); err == nil {
		t.Fatal("stopped twice")
	}
	r.manages("start", "A", "", "", "Passed on")
	r.report("done", "ok")
	r.doing("A")
	r.got("had stopped it: “It goes round in circles”")

	// One that hasn't begun.
	r.add("C")
	r.manages("stop", "C", "", "Not now", "hadn't begun")
	if c := r.todo("C"); c.Auto || c.Running {
		t.Fatalf("%+v", c)
	}
}

// By itself the chat starts neither what the user stopped nor the list they put on hold; what has stopped by itself it does.
func TestManagerLeavesUsers(t *testing.T) {
	r := newNewsRig(t)
	r.add("A")
	r.told()
	r.c.mu.Lock()
	r.c.markSent(1)
	r.c.taskTurnEnded("A", "", true)
	key := r.c.todos[r.c.todoAt("A")].Key
	r.c.mu.Unlock()
	do := func(how, key, text string) error {
		_, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: how, Key: key, Text: text})
		return err
	}
	for _, how := range []string{"start", "answer"} {
		if err := do(how, key, "go on"); err == nil || !strings.Contains(err.Error(), "the user stopped") {
			t.Fatal(how, err)
		}
	}
	r.call("POST", "auto", map[string]any{"on": false})
	if err := do("start", "all", ""); err == nil || !strings.Contains(err.Error(), "on hold themselves") {
		t.Fatal(err)
	}
	r.c.mu.Lock()
	r.c.setAuto(func(a *Auto) { a.Why = "two tasks in a row failed" })
	r.c.mu.Unlock()
	if err := do("start", "all", ""); err != nil {
		t.Fatal(err)
	}
	r.c.mu.Lock()
	paused := r.c.auto().Paused
	r.c.mu.Unlock()
	if paused {
		t.Fatal("still on hold")
	}
}

// The task's session can't look at its quiet command, since it has no place: its project's chat hears, once.
func TestQuietToManager(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	l := r.run("A", "echo begun; sleep 7183", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	old := time.Now().Add(-3 * bgHangs)
	waitFor(t, "output", func() bool { s, _ := longTail(l.Run.Folder, 100); return s == "begun" })
	quiet(t, l, old)
	heard := func() (n int) {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		for _, x := range slices.Concat(r.c.meta.News, r.c.meta.Telling) {
			if x.What == newsQuiet {
				n++
				if w := x.words(); !strings.Contains(w, "r1, Tests of A") || !strings.Contains(w, "hegemon task runs "+r.c.todos[r.c.todoAt("A")].Key) {
					t.Error(w)
				}
			}
		}
		return
	}
	lookAll()
	if n := heard(); n != 0 {
		t.Fatal("told at once, before its session could look")
	}
	editLink(l.ID, func(l *Link) { l.Replies[0].At -= (2 * unseenQuiet).Milliseconds() })
	lookAll()
	lookAll()
	if n := heard(); n != 1 {
		t.Fatal(n)
	}
}

func quiet(t *testing.T, l Link, since time.Time) {
	t.Helper()
	if err := os.Chtimes(filepath.Join(l.Run.Folder, "output"), since, since); err != nil {
		t.Fatal(err)
	}
	lookLong(editLink(l.ID, func(l *Link) { l.Created = since.UnixMilli() }))
}

func TestManageTold(t *testing.T) {
	newNewsRig(t)
	for _, engine := range []string{"", engineCodex, engineOpenCode, engineAntigravity} {
		c := newChat(ChatMeta{Project: "one", Engine: engine, Started: true, PromptRev: manageRev - 1})
		for rev, before := range map[int]bool{manageRev - 1: true, managerRev - 1: false, 2: false} {
			c.meta.PromptRev = rev
			note := c.promptNote()
			if !c.needsNote() || strings.Count(note, "is yours to put right") != 1 || strings.Contains(note, "you now have the means") != before {
				t.Error(fmt.Sprintf("%q, rev %d:", engine, rev), note)
			}
		}
		if c.meta.PromptRev = promptRev; c.needsNote() || strings.Count(c.ownPrompt(), "is yours to put right") != 1 {
			t.Error(engine, "told again, or not at the start")
		}
	}
	hq := newChat(ChatMeta{Started: true, PromptRev: manageRev - 1})
	if n := hq.promptNote(); strings.Count(n, "you put right yourself") != 1 || strings.Contains(n, "is yours to put right") {
		t.Error(n)
	}
	hq.meta.PromptRev = planningRev - 1
	if n := hq.promptNote(); strings.Count(n, "you put right yourself") != 1 {
		t.Error("an older one hears it", strings.Count(n, "you put right yourself"), "times")
	}
}

// The task's session does it too: its own kill may need the user's leave (OpenCode's gate), and halting all of it loses the rest.
func TestHaltOneProcessOfOwn(t *testing.T) {
	r, _ := longRig(t, "A", "B")
	l := r.run("A", "echo measured; sleep 7177; echo collected", false)
	pid := numberOf(t, l, "sleep 7177")
	r.mustSay("A", "runs", "", strconv.Itoa(pid)+"  ")
	room := r.room("A").meta.ID
	halt := func(what string) (string, error) {
		return handleLocal(localRequest{Cmd: "task", Chat: room, To: "halt", Key: what})
	}
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	other := r.run("B", "sleep 7178", false)
	for _, not := range []string{"1", "0", "-1", strconv.Itoa(numberOf(t, other, "sleep 7178")), strconv.Itoa(parentOf(t, parentOf(t, pid)))} { // the system's, another task's, the runner
		if out, err := halt(not); err == nil {
			t.Fatal(not, out)
		}
	}
	if out, err := halt(strconv.Itoa(pid)); err != nil || !strings.Contains(out, "is ended (sleep 7177)") {
		t.Fatal(out, err)
	}
	runs := linksWhere(func(o *Link) bool { return o.ID == l.ID })
	if len(runs) != 1 || runs[0].Run.How != "done" || !strings.Contains(runs[0].Replies[0].Text, "collected") {
		t.Fatalf("%+v", runs)
	}
	if len(longRuns("B")) != 1 {
		t.Fatal("the other task's command isn't left alone")
	}
}
