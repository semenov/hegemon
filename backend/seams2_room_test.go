package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// Dictations that broke off while no program of speech ran (too little memory, a model removed, a program that died) stayed for good, their
// sound too, and after eight of them the computer said "too many at once" until the server's restart.
func TestSeamHeardForgotten(t *testing.T) {
	newHearRig(t)
	loadHearing(nil)
	hearingIs(t, "", "ready")
	was := heardLook
	heardLook = 10 * time.Millisecond
	t.Cleanup(func() {
		waitFor(t, "the sweeping is over", func() bool { heardMu.Lock(); defer heardMu.Unlock(); return !heardSwept })
		heardLook = was
	})
	t.Cleanup(func() { heardMu.Lock(); clear(heardNow); heardMu.Unlock() })
	stopHear("it can't start", hearFirst)
	prog := hearPath(hearProg + "/" + hearSystem() + "/hear")
	good, _ := os.ReadFile(prog)
	os.WriteFile(prog, []byte(strings.Repeat("#", len(good))), 0o700)
	sec := tone(bytesPerSec, 3000)
	for i := range hearAtOnce {
		if st, m := hearSay(t, "gone"+string(rune('a'+i)), 0, sec, false); st != 503 {
			t.Fatal(st, m)
		}
	}
	if st, _ := hearSay(t, "one more", 0, sec, false); st != 409 {
		t.Fatal(st)
	}
	os.WriteFile(prog, good, 0o700)
	heardMu.Lock()
	for _, h := range heardNow {
		h.used = time.Now().Add(-hearTTL - time.Second)
	}
	heardMu.Unlock()
	waitFor(t, "those whose device went away are forgotten", func() bool { heardMu.Lock(); defer heardMu.Unlock(); return len(heardNow) == 0 })
	if st, m := hearSay(t, "new", 0, sec, true); st != 200 {
		t.Fatal(st, m)
	}
}

// One of several tasks in a session is cancelled, and the server ends before its commits have a branch of its own. The others' session is then
// told to take them out of theirs ("commits of what was cancelled"): they'd be nowhere.
func TestSeamCancelTogetherCrash(t *testing.T) {
	r, main := twoRig(t)
	r.held("A", "B")
	k := r.keys("A", "B")
	r.call("POST", "starttodo", map[string]any{"id": "A"})
	r.want("A|A,B|false")
	r.letGoOne()
	r.mustCmd("A", "take", k[1], "")
	commit(t, r.room("A").projectDir(), "b", "b", "for B\n\nTask: "+k[1])
	waitFor(t, "sent", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.job("A").Sent })
	r.cancel("B", "not that")
	r.cleared()
	if !hasBranch(main, k[1]) {
		t.Fatal("no branch without a crash either")
	}
	// As it's on the disk if the server ends right after the cancelling: git's part isn't done.
	r.c.mu.Lock()
	x := r.c.anyTask("B")
	x.Runs = slices.Clone(x.Runs)
	x.lastRun().Look = true
	r.c.todosChanged()
	r.c.mu.Unlock()
	gitRun(t, main, "branch", "-D", k[1])
	r.saveAll()
	r.crash()
	if x := r.todo("B"); len(x.Runs) == 0 || !x.Runs[len(x.Runs)-1].Look {
		t.Fatal("the state wasn't kept")
	}
	r.c.lookAfterStart()
	r.c.gitOver()
	if !hasBranch(main, k[1]) || !strings.Contains(gitRun(t, main, "show", k[1]+":b"), "b") {
		t.Fatal("its commits have no branch of their own")
	}
	if s := subjects(r.todo("B")); !strings.Contains(s, "for B") {
		t.Fatal(s)
	}
}

// Two are to go on in the session of the one being done: the second put before the first and joined to it on its page. That one cancelled,
// neither may slip into the session of whatever stands above it, nor begin by itself.
func TestSeamCancelContinuedTwice(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	r.held("B")
	r.call("PATCH", "todos", map[string]any{"id": "B", "follows": true})
	r.held("X")
	r.call("POST", "ordertodos", map[string]any{"ids": []string{"A", "X", "B"}})
	r.call("PATCH", "todos", map[string]any{"id": "X", "follows": true})
	if x, b := r.todo("X"), r.todo("B"); x.After != "A" || b.After != "X" || !b.Follows {
		t.Errorf("X after %q, B after %q", x.After, b.After)
	}
	r.cancel("A", "not needed")
	if x := r.todo("X"); x.Follows || x.After != "" || x.Lost == nil || x.Auto {
		t.Errorf("X: follows %v, after %q, lost %v, by itself %v", x.Follows, x.After, x.Lost, x.Auto)
	}
	if b := r.todo("B"); !b.Follows || r.c.continues("B") == nil || r.c.continues("B").ID != "X" {
		t.Errorf("B: follows %v, after %q", b.Follows, b.After)
	}
}
