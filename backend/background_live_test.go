package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLastLine(t *testing.T) {
	for in, want := range map[string]string{
		"one\ntwo\n\n":                        "two",
		"\x1b[32mok\x1b[0m  37/200\r\n":       "ok 37/200",
		"load\n 10%\r 50%\r 90%":              "90%",
		"\x1b]0;title\x07\x1b[2K\x1b[1Gbuilt": "built",
		"…\n":                                 "",
	} {
		if got := lastLine(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestHanging(t *testing.T) {
	ago := func(d time.Duration) time.Time { return time.Now().Add(-d) }
	bg := func(start, wrote time.Duration) []BgTask {
		return []BgTask{{Start: ago(start).UnixMilli(), Wrote: ago(wrote).UnixMilli()}}
	}
	for i, x := range []struct {
		bg     []BgTask
		last   time.Duration
		checks int
		want   bool
	}{
		{bg(time.Hour, time.Second), time.Hour, 0, false},          // it writes
		{bg(time.Hour, 20*time.Minute), time.Hour, 0, true},        // it stopped
		{bg(time.Hour, 20*time.Minute), 5 * time.Minute, 0, false}, // Claude has just looked
		{bg(time.Hour, 20*time.Minute), 20 * time.Minute, 1, false},
		{bg(9*time.Hour, time.Second), 3 * time.Hour, 0, true}, // a server that logs on and on
	} {
		if got := hanging(x.bg, ago(x.last), x.checks); got != x.want {
			t.Errorf("%d: %v", i, got)
		}
	}
}

const (
	bgStarts = `{"type":"system","subtype":"background_tasks_changed","tasks":[{"task_id":"b1","task_type":"local_bash","description":"Build the app","start_time":`
	bgEnds   = `{"type":"system","subtype":"background_tasks_changed","tasks":[]}`
)

func startsNow() string { return bgStarts + strconv.FormatInt(time.Now().UnixMilli(), 10) + `}]}` }

// A task's turn is over while its build runs: it isn't finished, the card says what runs, and only what
// hangs is asked about.
func TestAutoBackground(t *testing.T) {
	r := newAutoRig(t)
	r.add("a", "b")
	r.want("a|a,b|true")
	room := r.at()
	out := filepath.Join(t.TempDir(), "b1.output")
	os.WriteFile(out, []byte("step 1/9\nstep 2/9\n"), 0o600)
	r.line(startsNow())
	r.line(`{"type":"user","message":{"role":"user","content":[]},"tool_use_result":{"backgroundTaskId":"b1","backgroundOutputPath":"` + out + `"}}`)
	r.line(turnDone)
	r.quiet()
	r.want0("a|a,b|true")
	room.watchOnce()
	room.mu.Lock()
	b := room.state.Background[0]
	room.mu.Unlock()
	if b.Last != "step 2/9" || b.Wrote == 0 {
		t.Fatalf("%+v", b)
	}
	if status, resp := backgroundOutput(room.meta.ID, "b1"); status != 200 || resp.(map[string]string)["output"] != "step 1/9\nstep 2/9" {
		t.Fatal(status, resp)
	}
	if rows := allTasks(); len(rows[0].Background) != 1 || rows[0].Background[0].Description != "Build the app" {
		t.Fatalf("%+v", rows[0])
	}
	// Quiet for long: Claude is asked, and it's no nudge.
	room.mu.Lock()
	b.Start, b.Wrote = 1, time.Now().Add(-bgHangs*2).UnixMilli()
	room.state.Background = []BgTask{b}
	room.lastUse = time.Now().Add(-bgHangs * 2)
	room.mu.Unlock()
	r.c.autoStep()
	r.got("isn't reported on, and this still runs")
	r.c.mu.Lock()
	if a := r.c.auto(); a.Checks != 1 || a.Nudges != 0 || a.Now != "a" {
		t.Fatalf("%+v", a)
	}
	r.c.mu.Unlock()
	r.line(bgEnds)
	r.report("done", "built")
	r.want("b|b|true")
}

// What the chat itself left running holds the next task up while it's alive; Start doesn't wait.
func TestAutoBehindChat(t *testing.T) {
	r := newAutoRig(t)
	set := func(b ...BgTask) {
		r.c.mu.Lock()
		r.c.state.Background = b
		r.c.lastUse = time.Now().Add(-time.Hour)
		r.c.mu.Unlock()
		r.c.autoStep()
	}
	behind := func(want string) {
		t.Helper()
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		if got := r.c.auto().Behind; got != want {
			t.Fatalf("behind %q, want %q", got, want)
		}
	}
	now := time.Now().UnixMilli()
	set(BgTask{Task: "b1", Description: "Build the app", Start: now})
	r.add("a", "b")
	r.c.autoStep()
	r.want0("|a,b|true")
	behind("Build the app")

	// It ends: Claude is about to answer, so not yet; then it's the task's turn.
	r.c.mu.Lock()
	r.c.state.Background, r.c.lastUse = nil, time.Now()
	r.c.mu.Unlock()
	r.c.autoStep()
	r.want0("|a,b|true")
	set()
	r.want("a|a,b|true")
	behind("")
	r.report("done", "ok")
	r.want("b|b|true")
	r.report("done", "ok")
	r.want("||true")

	// A server that says nothing holds nothing up.
	set(BgTask{Task: "b2", Description: "Dev server", Start: now - (bgAlive + time.Minute).Milliseconds()})
	r.add("c")
	r.want("c|c|true")
	r.report("done", "ok")
	r.want("||true")

	set(BgTask{Task: "b3", Start: time.Now().UnixMilli()})
	r.add("d")
	r.c.autoStep()
	r.want0("|d|true")
	r.call("POST", "starttodo", map[string]any{"id": "d"})
	r.want("d|d|true")
	behind("")
}

// want0: it's so, and stays so.
func (r *autoRig) want0(s string) {
	r.t.Helper()
	time.Sleep(150 * time.Millisecond)
	if got := r.state(); got != s {
		r.t.Fatalf("%q, want %q", got, s)
	}
}

func TestHangNote(t *testing.T) {
	n := hangNote([]BgTask{{Task: "b1", Description: "Dev server", Start: time.Now().Add(-time.Hour).UnixMilli()}})
	if !strings.Contains(n, "- Dev server (b1), running for 1h0m0s\n") {
		t.Fatal(n)
	}
}
