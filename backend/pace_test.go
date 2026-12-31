package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

const weekLong = 7 * 24 * time.Hour

// weekUsed has so much of Claude's week used, when such a share of its time has passed.
func weekUsed(used, passed float64) time.Time {
	resets := time.Now().Add(time.Duration(float64(weekLong) * (1 - passed)))
	claudeUsed(map[string][2]any{"seven_day": {used, resets}})
	return resets
}

func (r *autoRig) seesPace(id string) *Paced { return r.inApp(id).Pace }

func TestPaceLine(t *testing.T) {
	newAutoRig(t)
	now := time.Now()
	week := func(used, passed float64) codexWindow {
		return codexWindow{Used: used, Minutes: 10080, Resets: now.Add(time.Duration(float64(weekLong) * (1 - passed))).Unix()}
	}
	at := func(w codexWindow) (pacing, bool) { return paceSeen("", w, now) }
	if _, ok := at(week(.9, .1)); ok {
		t.Error("nothing is set")
	}
	patch(t, `{"pace":{"claude":{"even":true}}}`)
	for _, x := range []struct {
		name         string
		used, passed float64
		held, turns  bool
	}{
		{"the first day has something to begin with", .09, 0, false, true},
		{"and not all", .11, 0, true, false},
		{"behind", .4, .5, false, false},
		{"a little ahead", .55, .5, false, true},
		{"too far", .61, .5, true, false},
		{"the last day all may go", .97, .95, false, true},
	} {
		if p, ok := at(week(x.used, x.passed)); !ok || p.Until.IsZero() == x.held || p.Turns != x.turns {
			t.Errorf("%s: %+v", x.name, p)
		}
		paceMu.Lock()
		delete(paceState().Holds, "claude//10080")
		paceMu.Unlock()
	}
	// Stopped at ten points ahead, it goes on at six, about when it said.
	w := week(.61, .5)
	p, _ := at(w)
	if want := time.Unix(w.Resets, 0).Add(-weekLong * 45 / 100); p.Until.Before(want) || p.Until.Sub(want) > 10*time.Minute || p.Capped {
		t.Errorf("till %s, not %s", p.Until, want)
	}
	if p, _ = paceSeen("", w, now.Add(3*time.Hour)); p.Until.IsZero() {
		t.Error("it goes and stands at every percent")
	}
	if p, _ = paceSeen("", w, p.Until); !p.Until.IsZero() || !p.Turns {
		t.Errorf("it doesn't go on: %+v", p)
	}
	// The provider gave some back, or began the week anew.
	at(week(.61, .5))
	if p, _ = at(week(.3, .5)); !p.Until.IsZero() {
		t.Error("given back")
	}
	at(week(.61, .5))
	if p, _ = at(week(.07, 0)); !p.Until.IsZero() {
		t.Error("a new week")
	}
	// Past its reset nobody waits for the pace, whatever the numbers.
	if p, _ = paceSeen("", w, now.Add(weekLong)); !p.Until.IsZero() {
		t.Error("held after the reset")
	}
	// The 5 hours have no pace, a month has.
	if _, ok := at(codexWindow{Used: .9, Minutes: 300, Resets: now.Add(4 * time.Hour).Unix()}); ok {
		t.Error("5 hours")
	}
	if p, ok := at(codexWindow{Used: .5, Minutes: 43200, Resets: now.Add(20 * 24 * time.Hour).Unix()}); !ok || p.Until.IsZero() {
		t.Error("a month")
	}
	// With a ceiling its share is what's spread: 35% is half of 70.
	patch(t, `{"pace":{"claude":{"even":true,"cap":70}}}`)
	if p, _ = at(week(.35, .5)); !p.Until.IsZero() || p.Due < .349 || p.Due > .351 {
		t.Errorf("%+v", p)
	}
	if p, _ = at(week(.43, .5)); p.Until.IsZero() {
		t.Error("ahead of its share")
	}
	if p, _ = at(week(.70, .8)); !p.Capped {
		t.Error("the ceiling")
	}
	if p, _ = at(week(.69, .8)); !p.Capped {
		t.Error("a point back at the ceiling")
	}
	if p, _ = at(week(.68, .8)); p.Capped {
		t.Error("two points back are something given back")
	}
}

func TestPaceSettings(t *testing.T) {
	newAutoRig(t)
	s := patch(t, `{"pace":{"claude":{"even":true},"codex":{"cap":70}}}`)
	was := s.Pace
	s = patch(t, `{"pace":{"codex":{"cap":100}}}`)
	if len(s.Pace) != 1 || !s.Pace["claude"].Even || len(was) != 2 {
		t.Errorf("%+v, before %+v", s.Pace, was)
	}
	for _, bad := range []string{`{"pace":{"claude":{"cap":101}}}`, `{"pace":{"claude":{"cap":-1}}}`, `{"pace":{"gpt":{"cap":50}}}`} {
		if status, _ := patchSettings(json.RawMessage(bad)); status != 400 {
			t.Error(bad, status)
		}
	}
	if len(settings().Pace) != 1 {
		t.Error("a refused change stayed")
	}
}

// New ones wait, what's begun goes on, the user's own word goes before, and back in the pace they go by themselves.
func TestPaceHoldsNew(t *testing.T) {
	r := newAutoRig(t)
	r.add("a", "b", "c")
	r.c.autoStep()
	r.want("a|a,b,c|true")
	patch(t, `{"pace":{"claude":{"even":true}}}`)
	weekUsed(.65, .5)
	r.c.autoStep()
	time.Sleep(200 * time.Millisecond)
	if strings.Contains(r.allSent(), `"interrupt"`) || r.jobNow("a").Spare {
		t.Fatal("what's begun was broken off")
	}
	if p := r.seesPace("b"); p == nil || p.Used != 65 || p.Due != 50 || p.Days != 7 || p.Until < time.Now().UnixMilli() || r.inApp("b").Limit {
		t.Fatalf("%+v", p)
	}
	if r.seesPace("a") != nil {
		t.Error("said of the one being done")
	}
	r.report("done", "ok")
	r.line(turnDone)
	r.quiet()
	r.want("|b,c|true")
	r.c.mu.Lock()
	a, list := r.c.auto(), r.c.waitsWords(r.c.todos[0])
	r.c.mu.Unlock()
	if a.Pace == nil || a.Until != a.Pace.Until || a.Spare != 0 || !strings.Contains(list, "waits till about") {
		t.Errorf("%+v, %q", a, list)
	}
	startFrom(r.c.meta.ID, "b", true) // an agent
	r.c.autoStep()
	r.want("|b,c|true")
	r.call("POST", "starttodo", map[string]any{"id": "c"})
	r.want("c|c,b|true")
	r.report("done", "ok")
	r.line(turnDone)
	r.quiet()
	r.want("|b|true")
	paceOn := func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.c.auto().Pace != nil }
	if !paceOn() {
		t.Error("it isn't said that they wait")
	}
	r.call("PATCH", "todos", map[string]any{"id": "b", "auto": false})
	r.c.autoStep()
	if paceOn() {
		t.Error("said still, with none that waits")
	}
	r.call("PATCH", "todos", map[string]any{"id": "b", "auto": true})
	weekUsed(.4, .5)
	r.c.autoStep()
	r.want("b|b|true")
}

// At the ceiling those being done are paused too, as before a limit's end, and raised it lets them go at once.
func TestPaceCeiling(t *testing.T) {
	r := newAutoRig(t)
	r.add("a", "b")
	r.c.autoStep()
	r.want("a|a,b|true")
	patch(t, `{"pace":{"claude":{"cap":70}}}`)
	weekUsed(.69, .2)
	if lowOf("opus") != nil {
		t.Fatal("too early")
	}
	r.line(bashBegins)
	r.line(bashEnds)
	resets := weekUsed(.70, .2)
	if _, hit := limitOf("opus"); hit {
		t.Fatal("chats are held")
	}
	r.c.autoStep()
	waitFor(t, "the interrupt", func() bool { return strings.Contains(r.allSent(), `"interrupt"`) })
	room := r.at()
	r.line(turnBroken)
	waitFor(t, "the pause", func() bool { return r.jobNow("a").Spare })
	if x := r.inApp("a"); !x.Limit || x.Cap != 70 || x.Spare != 30 || x.Until < resets.UnixMilli() {
		t.Errorf("%+v", x)
	}
	if x := r.inApp("b"); !x.Limit || x.Cap != 70 {
		t.Errorf("%+v", x)
	}
	if n := lastOf(room, "notice"); n.Text != sparePausedCap {
		t.Error(n.Text)
	}
	if russian(sparePausedCap) == sparePausedCap {
		t.Error("not in Russian")
	}
	patch(t, `{"pace":{"claude":{"cap":90}}}`)
	waitFor(t, "going on", func() bool { r.c.autoStep(); return !r.jobNow("a").Spare && r.busy() })
}

// One subscription's pace holds nobody else's tasks.
func TestPaceOthers(t *testing.T) {
	r := newAutoRig(t)
	patch(t, `{"pace":{"claude":{"even":true},"antigravity":{"even":true}}}`)
	weekUsed(.65, .5)
	codexLimit(t, .65, time.Now().Add(80*time.Hour))
	agMu.Lock()
	was, half := agLimitsNow, time.Now().Add(weekLong/2).Unix()
	agLimitsNow = &codexLimits{Windows: []codexWindow{{Used: .8, Minutes: 10080, Resets: half, Group: agOthers}, {Used: .1, Minutes: 10080, Resets: half, Group: agGemini}}}
	agMu.Unlock()
	t.Cleanup(func() { agMu.Lock(); agLimitsNow = was; agMu.Unlock() })
	for model, waits := range map[string]bool{"opus": true, "cx:gpt-6-luna": false, "ag:claude-opus": true, "ag:gemini-helium-low": false} {
		if p := pacedBy(model); (p != nil) != waits {
			t.Errorf("%s: %+v", model, p)
		}
	}
	_ = r
}

// A little ahead they begin one at a time, and the projects take turns.
func TestPaceTurns(t *testing.T) {
	r := newAutoRig(t)
	now := time.Now()
	may := func(chat string, after time.Duration, take bool) bool {
		return paceTurn("", chat, now.Add(after), take)
	}
	wait := func(chat string, after time.Duration) {
		paceMu.Lock()
		defer paceMu.Unlock()
		paceWaits[""] = map[string]time.Time{chat: now.Add(after)}
	}
	if !may("long", 0, true) || may("other", 5*time.Minute, true) {
		t.Fatal("one, and then a gap")
	}
	wait("other", 11*time.Minute)
	if may("long", 11*time.Minute, true) || !may("other", 11*time.Minute, true) {
		t.Fatal("the other's turn")
	}
	wait("long", 22*time.Minute)
	if may("other", 22*time.Minute, true) || !may("long", 22*time.Minute, true) {
		t.Fatal("and back")
	}
	wait("other", 33*time.Minute)
	if !may("long", 35*time.Minute, true) {
		t.Fatal("one that no longer waits holds nobody")
	}

	paceMu.Lock()
	paceNow, paceWaits = &pacer{Holds: map[string]paceHold{}, Begun: map[string]map[string]int64{}}, map[string]map[string]time.Time{}
	paceMu.Unlock()
	patch(t, `{"pace":{"claude":{"even":true}}}`)
	weekUsed(.55, .5)
	other := addChat("bbbbbbbb-2222-4333-8444-555555555555", "two")
	r.add("a")
	r.c.autoStep()
	r.want("a|a|true")
	callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + other.meta.ID + "/todos", Body: mustJSON(map[string]any{"text": "x", "client_id": "x"})})
	other.autoStep()
	other.mu.Lock()
	jobs, p := len(other.auto().Jobs), other.auto().Pace
	other.mu.Unlock()
	if jobs != 0 || p == nil || !p.Turn {
		t.Errorf("%d being done, %+v", jobs, p)
	}
	paceMu.Lock() // the step the new task began may still be looking
	paceState().Begun[""][r.c.meta.ID] -= paceGap.Milliseconds()
	paceMu.Unlock()
	other.autoStep()
	other.mu.Lock()
	defer other.mu.Unlock()
	if len(other.auto().Jobs) != 1 || other.auto().Pace != nil {
		t.Errorf("%+v", other.auto())
	}
}

// Numbers that can't be had any more hold nobody for good.
func TestPaceUnknown(t *testing.T) {
	newAutoRig(t)
	patch(t, `{"pace":{"claude":{"even":true,"cap":60}}}`)
	weekUsed(.65, .1)
	if lowOf("opus") == nil {
		t.Fatal("not held")
	}
	for range paceMisses {
		paceAsked("", errors.New("no network"))
	}
	if lowOf("opus") != nil || pacedBy("opus") != nil {
		t.Error("held by old numbers")
	}
	paceAsked("", nil)
	if lowOf("opus") == nil {
		t.Error("known again, and not held")
	}
	limitsMu.Lock()
	limits = nil
	limitsMu.Unlock()
	if lowOf("opus") != nil || pacedBy("opus") != nil {
		t.Error("nothing is known")
	}
}

// What's said of the limit doesn't argue with what the tasks do.
func TestPaceForecast(t *testing.T) {
	newAutoRig(t)
	const resets = int64(1798902000)
	start := resets - 7*daySeconds
	for _, x := range []struct {
		name, set string
		h, used   float64
		state     string
		ends      bool
	}{
		{"as before", `{}`, 99.2, .62, "short", true},
		{"held back in time", `{"even":true}`, 99.2, .62, "paced", false},
		{"ahead", `{"even":true}`, 99.2, .75, "held", true},
		{"behind", `{"even":true}`, 99.2, .4, "lasts", false},
		{"will reach the ceiling", `{"cap":70}`, 99.2, .55, "stops", true},
		{"won't", `{"cap":70}`, 99.2, .3, "lasts", false},
		{"about", `{"cap":70}`, 99.2, .413, "lasts", false},
		{"at the ceiling", `{"cap":70}`, 99.2, .71, "capped", false},
		{"used up all the same", `{"cap":70}`, 99.2, 1, "full", false},
		{"both", `{"even":true,"cap":70}`, 99.2, .43, "paced", false},
	} {
		patch(t, `{"pace":{"claude":`+x.set+`}}`)
		at := start + int64(x.h*3600)
		var j journal
		j.sawQuota(quota{Pool: "Claude", At: at, codexWindow: codexWindow{Used: x.used, Minutes: 10080, Resets: resets}})
		v := j.limits(at)[0]
		if v.State != x.state || (v.Ends > 0) != x.ends || (v.Cap == 70) != strings.Contains(x.set, "70") {
			t.Errorf("%s: %+v", x.name, v)
		}
		if x.state == "stops" && (v.Ends <= at || v.Ends >= resets) {
			t.Errorf("%s: at %d", x.name, v.Ends)
		}
	}
}
