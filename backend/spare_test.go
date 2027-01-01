package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// claudeUsed sets Claude's windows, each {used, resets}.
func claudeUsed(windows map[string][2]any) {
	ws := map[string]any{}
	for name, w := range windows {
		ws[name] = map[string]any{"utilization": w[0], "resetsAt": w[1].(time.Time).Unix()}
	}
	limitsMu.Lock()
	limits = mustJSON(map[string]any{"status": "allowed", "unifiedWindows": ws})
	limitsMu.Unlock()
}

func fiveHours(used float64, resets time.Time) {
	claudeUsed(map[string][2]any{"five_hour": {used, resets}})
}

func (r *autoRig) jobNow(id string) Job {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.job(id)
}

func (r *autoRig) inApp(id string) Todo {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, t := range r.c.todoList() {
		if t.ID == id {
			return t
		}
	}
	return Todo{}
}

const (
	turnBroken = `{"type":"result","subtype":"error_during_execution","is_error":true}`
	bashBegins = `{"type":"assistant","message":{"id":"m1","content":[{"type":"tool_use","id":"tu1","name":"Bash","input":{"command":"make"}}]}}`
	bashEnds   = `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"tu1","content":"ok"}]}}`
)

func TestLowLimit(t *testing.T) {
	r := newAutoRig(t)
	_ = r
	soon, later := time.Now().Add(time.Hour), time.Now().Add(72*time.Hour)
	for _, x := range []struct {
		name, model string
		w           map[string][2]any
		left        int
	}{
		{"plenty", "opus", map[string][2]any{"five_hour": {0.94, soon}}, 0},
		{"5 hours", "opus", map[string][2]any{"five_hour": {0.95, soon}}, 5},
		{"a week has more in it", "opus", map[string][2]any{"seven_day": {0.97, later}}, 0},
		{"the week", "opus", map[string][2]any{"five_hour": {0.96, soon}, "seven_day": {0.98, later}}, 2},
		{"the week alone is told", "opus", map[string][2]any{"seven_day": {0.98, later}}, 2},
		{"another model's week", "opus", map[string][2]any{"seven_day_sonnet": {0.99, later}}, 0},
		{"its own week", "claude-sonnet-5-6", map[string][2]any{"seven_day_sonnet": {0.99, later}}, 1},
		{"Fable's own week", "claude-fable-5-2", map[string][2]any{"seven_day": {0.3, later}, "seven_day_fable": {0.99, later}}, 1},
		{"Fable's week for another", "opus", map[string][2]any{"seven_day": {0.3, later}, "seven_day_fable": {0.99, later}}, 0},
		{"reset, by the clock only", "opus", map[string][2]any{"five_hour": {0.96, time.Now().Add(-time.Minute)}}, 4},
		{"reset long ago", "opus", map[string][2]any{"five_hour": {0.96, time.Now().Add(-time.Hour)}}, 0},
	} {
		claudeUsed(x.w)
		low := lowOf(x.model)
		if left := 0; low != nil && low.Left != x.left || low == nil && left != x.left {
			t.Errorf("%s: %+v, want %d left", x.name, low, x.left)
		}
		if _, hit := limitOf(x.model); hit {
			t.Errorf("%s: that's for tasks alone", x.name)
		}
	}
	codexLimit(t, 0.96, soon)
	if lowOf("cx:gpt-6-luna") == nil {
		t.Error("Codex's 5 hours")
	}
	setGo(&goPlan{Windows: []codexWindow{{Used: 0.3, Minutes: 300, Resets: soon.Unix()}, {Used: 0.985, Minutes: 43200, Resets: later.Unix()}}})
	t.Cleanup(func() { setGo(nil) })
	if l := lowOf("go:glm-5.3"); l == nil || l.Left != 2 || !l.long() { // 1.5, rounded
		t.Errorf("Go's month: %+v", l)
	}
	agMu.Lock()
	was := agLimitsNow
	agLimitsNow = &codexLimits{Windows: []codexWindow{{Used: 0.97, Minutes: 300, Resets: soon.Unix(), Group: agOthers}}}
	agMu.Unlock()
	t.Cleanup(func() { agMu.Lock(); agLimitsNow = was; agMu.Unlock() })
	if lowOf("ag:claude-opus") == nil || lowOf("ag:gemini-helium-low") != nil {
		t.Error("Antigravity counts them apart")
	}
}

// Little was left when the task was paused, and then the chats used up the rest: nothing says "1% is left".
func TestPausedThenUsedUp(t *testing.T) {
	for _, refused := range []bool{false, true} { // whether the agent has said so itself
		r := newAutoRig(t)
		r.add("a", "b")
		r.c.autoStep()
		r.want("a|a,b|true")
		resets := time.Now().Add(time.Hour)
		r.line(bashBegins)
		r.line(bashEnds)
		fiveHours(0.96, resets)
		r.c.autoStep()
		waitFor(t, "the interrupt", func() bool { return strings.Contains(r.allSent(), `"interrupt"`) })
		r.line(turnBroken)
		waitFor(t, "the pause", func() bool { return r.jobNow("a").Spare })
		if x := r.inApp("a"); x.Spare != 4 {
			t.Errorf("%+v", x)
		}
		fiveHours(1, resets)
		if refused {
			var l map[string]any
			json.Unmarshal(currentLimits(), &l)
			l["status"], l["resetsAt"] = "rejected", resets.Unix()
			limitsMu.Lock()
			limits = mustJSON(l)
			limitsMu.Unlock()
		}
		if _, hit := limitOf(""); hit != refused {
			t.Fatal(hit)
		}
		for _, id := range []string{"a", "b"} {
			if x := r.inApp(id); !x.Limit || x.Spare != 0 || x.Cap != 0 {
				t.Errorf("%s, refused %v: %+v", id, refused, x)
			}
		}
		r.c.mu.Lock()
		if s := r.c.pausedWords(r.c.todos[0]); !strings.Contains(s, "limit is used up;") {
			t.Error(s)
		}
		r.c.mu.Unlock()
	}
}

// The turn is broken off after the command, not in the middle of it; the task waits, and goes on only once the agent
// itself says that the limit is back.
func TestPauseBeforeLimit(t *testing.T) {
	r := newAutoRig(t)
	r.add("a", "b")
	r.c.autoStep()
	r.want("a|a,b|true")
	room := r.at()
	r.line(bashBegins)
	resets := time.Now().Add(time.Hour)
	fiveHours(0.96, resets)
	r.c.autoStep()
	time.Sleep(400 * time.Millisecond)
	if strings.Contains(r.allSent(), "interrupt") {
		t.Fatal("the command was cut off")
	}
	r.line(bashEnds)
	waitFor(t, "the interrupt", func() bool { return strings.Contains(r.allSent(), `"interrupt"`) })
	r.line(`{"type":"user","message":{"content":[{"type":"text","text":"[Request interrupted by user]"}]}}`)
	r.line(turnBroken)
	waitFor(t, "the pause", func() bool { return r.jobNow("a").Spare })
	j, x := r.jobNow("a"), r.inApp("a")
	if j.Until != resets.Truncate(time.Second).Add(time.Minute).UnixMilli() || !x.Limit || x.Spare != 4 || x.Until != j.Until || !x.Auto {
		t.Errorf("%+v, shown %+v", j, x)
	}
	if n := lastOf(room, "notice"); n.Text != sparePaused {
		t.Errorf("said there: %q", n.Text)
	}
	r.quiet()
	if r.state() != "a|a,b|true" || r.busy() {
		t.Error("nothing starts, nothing goes on: ", r.state())
	}
	if len(spareTold) != 1 {
		t.Errorf("told of %v", spareTold)
	}

	// The clock says it's over, the numbers are the old ones.
	fiveHours(0.96, time.Now().Add(-time.Second))
	r.c.mu.Lock()
	r.c.setJob("a", func(j *Job) { j.Until = time.Now().Add(-time.Second).UnixMilli() })
	r.c.mu.Unlock()
	r.quiet()
	if j := r.jobNow("a"); r.busy() || j.Until < time.Now().UnixMilli() {
		t.Errorf("woken by old numbers: %+v", j)
	}
	fiveHours(0.01, time.Now().Add(5*time.Hour))
	r.c.autoStep()
	waitFor(t, "going on", func() bool { r.c.autoStep(); return r.busy() })
	j = r.jobNow("a")
	if j.Spare || j.Until != 0 || j.Nudges != 0 {
		t.Errorf("going on: %+v", j)
	}
	// Busy comes first: the stand-in writes down what it was sent a moment later.
	waitFor(t, "why it had stopped", func() bool { return strings.Contains(r.allSent(), "The app had paused you") })
	if r.at() != room {
		t.Error("another session")
	}
	r.report("done", "It is done")
	r.want("b|b|true")
}

// New ones don't begin, and the list says why; what the user starts themselves does.
func TestSpareForUser(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "auto", map[string]any{"on": false})
	r.add("a", "b")
	resets := time.Now().Add(time.Hour)
	fiveHours(0.96, resets)
	r.call("POST", "auto", map[string]any{"on": true})
	r.c.autoStep()
	r.want("|a,b|true")
	r.c.mu.Lock()
	a := r.c.auto()
	r.c.mu.Unlock()
	if a.Spare != 4 || a.Until < resets.UnixMilli() {
		t.Errorf("%+v", a)
	}
	if x := r.inApp("a"); !x.Limit || x.Spare != 4 {
		t.Errorf("%+v", x)
	}
	startFrom(r.c.meta.ID, "b", true) // an agent, with no word of the user's
	r.c.autoStep()
	r.want("|b,a|true")
	r.call("POST", "starttodo", map[string]any{"id": "a"})
	r.want("a|a,b|true")
	r.c.autoStep()
	time.Sleep(300 * time.Millisecond)
	if !r.jobNow("a").Own || strings.Contains(r.allSent(), `"interrupt"`) {
		t.Error("it was put back on pause")
	}
	r.line(turnDone)
	r.quiet()
	if !r.busy() {
		t.Error("nor is it asked to go on")
	}
}

// Paused, it's let go on by the user; and a Stop of theirs is a Stop.
func TestSpareLetGo(t *testing.T) {
	r := newAutoRig(t)
	r.add("a")
	r.c.autoStep()
	r.want("a|a|true")
	fiveHours(0.96, time.Now().Add(time.Hour))
	pause := func() {
		t.Helper()
		r.line(`{"type":"assistant","message":{"id":"m2","content":[{"type":"text","text":"At work"}]}}`)
		waitFor(t, "its eyes on it", func() bool { r.c.autoStep(); c := r.at(); c.mu.Lock(); defer c.mu.Unlock(); return c.easing })
		r.line(turnBroken)
		waitFor(t, "the pause", func() bool { j := r.jobNow("a"); return j.Spare && j.Until > 0 })
	}
	pause()
	r.at().cxWake("A command", "make", "exit code 0", "Its output", "all built")
	if r.busy() || !strings.Contains(r.jobNow("a").Ended, "all built") {
		t.Error("woken in the pause")
	}
	r.call("POST", "starttodo", map[string]any{"id": "a"})
	waitFor(t, "going on", r.busy)
	waitFor(t, "hearing of the command", func() bool { return strings.Contains(r.allSent(), "all built") })
	r.c.autoStep()
	if !r.jobNow("a").Own {
		t.Error("not the user's")
	}
	r.c.mu.Lock()
	r.c.setJob("a", func(j *Job) { j.Own = false })
	r.c.mu.Unlock()
	pause()
	interrupt(r.at().meta.ID)
	waitFor(t, "the stop", func() bool { return r.inApp("a").Running == false })
	if x := r.inApp("a"); x.Auto {
		t.Error("it would begin again by itself")
	}
}

// Another agent's tasks go on meanwhile.
func TestSpareGivesWay(t *testing.T) {
	codexLimit(t, 0.1, time.Now().Add(time.Hour))
	r := newAutoRig(t)
	r.add("a")
	r.c.autoStep()
	r.want("a|a|true")
	fiveHours(0.96, time.Now().Add(time.Hour))
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	r.c.spareJob("a", lowOf(""))
	if r.c.givesWay(r.job("a")) {
		t.Error("there's nobody")
	}
	r.c.todos = append(r.c.todos, Todo{ID: "b", Text: "x", Auto: true})
	if r.c.givesWay(r.job("a")) {
		t.Error("b is on the same limit")
	}
	r.c.todos[1].Go = true
	if !r.c.givesWay(r.job("a")) {
		t.Error("the user wants b")
	}
	r.c.todos[1].Go, r.c.todos[1].Model = false, "cx:gpt-6-luna"
	if !r.c.givesWay(r.job("a")) {
		t.Error("Codex has enough")
	}
	r.c.setJob("a", func(j *Job) { j.Merge = mergeNow })
	if !r.job("a").mayGoOn() {
		t.Error("the others wait for its merge")
	}
}

func TestBetweenSteps(t *testing.T) {
	r := newAutoRig(t)
	c := r.c
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Status = "working"
	c.put(&Item{ID: "1", Kind: "tool", Tool: "Agent", ToolID: "x", State: "running"})
	c.put(&Item{ID: "2", Kind: "tool", Tool: "Bash", Parent: "x", State: "running"})
	if c.betweenSteps(false) || !c.betweenSteps(true) {
		t.Error("a subagent is waited for until the last moment")
	}
	c.put(&Item{ID: "3", Kind: "tool", Tool: "Write", State: "streaming"})
	if c.betweenSteps(true) {
		t.Error("an edit being written")
	}
	c.put(&Item{ID: "3", Kind: "tool", Tool: "Write", State: "done"})
	c.queued = []string{"u"}
	if c.betweenSteps(true) {
		t.Error("a message on its way")
	}
	c.queued, c.state.Status = nil, "idle"
}

func TestSpareNews(t *testing.T) {
	at := time.Date(2030, 12, 28, 15, 4, 0, 0, time.Local)
	low := &lowLimit{Until: at, Left: 2, Minutes: 10080}
	n := spareNews("c", "Claude", low, at.AddDate(0, 0, -3))
	if n.TitleRu != "Задачи Claude на паузе" || n.BodyRu != "Осталось 2% недельного лимита, они для ваших чатов. Когда лимит обновится, задачи продолжатся сами: 28 декабря, 15:04." || !strings.Contains(n.Body, "2% of the weekly limit") {
		t.Errorf("%+v", n)
	}
	// Only the time on the very day; the same day of another year isn't it.
	for now := at.AddDate(-5, 0, 0); now.Before(at.AddDate(1, 0, 1)); now = now.AddDate(0, 0, 1) {
		n, en, ru := spareNews("c", "Claude", low, now), "back: Dec 28, 15:04.", "сами: 28 декабря, 15:04."
		if now.Equal(at) {
			en, ru = "back: 15:04.", "сами: в 15:04."
		}
		if !strings.HasSuffix(n.Body, en) || !strings.HasSuffix(n.BodyRu, ru) {
			t.Errorf("on %s: %q %q", now.Format(time.DateOnly), n.Body, n.BodyRu)
		}
	}
	newAutoRig(t)
	spareMu.Lock()
	spareTold = nil
	spareMu.Unlock()
	c := &Chat{}
	for range 3 {
		c.tellSpare("", &lowLimit{Until: at, Left: 5, Minutes: 300})
		at = at.Add(time.Second)
	}
	was := spareTold[""]
	c.tellSpare("", &lowLimit{Until: at.Add(5 * time.Hour), Left: 5, Minutes: 300})
	if was == spareTold[""] || at.Unix()-was != 3 {
		t.Errorf("one for each reset: %d %v", was, spareTold)
	}
}

// Whose tasks are at work is asked, the oftener the nearer the end; the others aren't.
func TestAskLimits(t *testing.T) {
	r := newAutoRig(t)
	r.add("a")
	r.c.autoStep()
	r.want("a|a|true")
	var asked []string
	was := askLimitsOf
	askLimitsOf = func(e string) error { asked = append(asked, "<"+e+">"); return errors.New("no network") }
	t.Cleanup(func() { askLimitsOf = was })
	last := map[string]time.Time{}
	askLimitsDue(last)
	askLimitsDue(last)
	if fmt.Sprint(asked) != "[<>]" {
		t.Errorf("asked %v", asked)
	}
	for used, want := range map[float64]time.Duration{0.1: 5 * time.Minute, 0.75: 2 * time.Minute, 0.9: time.Minute, 0.96: 10 * time.Minute} {
		fiveHours(used, time.Now().Add(time.Hour))
		if got := limitsDue()[""]; got != want {
			t.Errorf("at %v every %v, want %v", used, got, want)
		}
	}
	fiveHours(0.96, time.Now().Add(-time.Second))
	if got := limitsDue()[""]; got != time.Minute {
		t.Errorf("after the reset: %v", got)
	}
}

// allSent is all that has been sent to the stand-in for Claude.
func (r *autoRig) allSent() string {
	data, _ := os.ReadFile(r.sent)
	return string(data)
}
