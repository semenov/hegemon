package main

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestForecast(t *testing.T) {
	const resets, week, hour = int64(1798902000), 10080, int64(3600)
	start := resets - 7*daySeconds
	// Hours since the window began and the percent then.
	type at struct {
		h    float64
		used float64
	}
	for _, x := range []struct {
		name    string
		minutes int
		rows    []at
		later   float64 // hours from the last reading to now
		state   string
		ends    float64 // hours before the reset
		lately  bool
		slower  bool
	}{
		// Dec 30, 19:12: Claude's week at 62%.
		{name: "short", minutes: week, rows: []at{{99.2, .62}}, state: "short", ends: 8},
		{name: "enough", minutes: week, rows: []at{{99.2, .4}}, state: "lasts"},
		{name: "about enough", minutes: week, rows: []at{{99.2, .59}}, state: "tight"},
		{name: "used up", minutes: week, rows: []at{{99.2, 1}}, state: "full"},
		{name: "used up, not asked since", minutes: week, rows: []at{{50, 1}}, later: 48, state: "full"},
		{name: "nothing spent", minutes: week, rows: []at{{99.2, 0}}, state: "unused"},
		{name: "just begun", minutes: week, rows: []at{{10, .3}}, state: "early"},
		{name: "old", minutes: week, rows: []at{{99.2, .62}}, later: 13, state: "stale"},
		{name: "not so old", minutes: week, rows: []at{{99.2, .62}}, later: 7, state: "short", ends: 8},
		{name: "reset since", minutes: week, rows: []at{{160, .9}}, later: 9, state: "over"},
		{name: "slower lately", minutes: week, rows: []at{{60, .60}, {75, .61}, {99.2, .62}}, state: "short", ends: 8, slower: true},
		{name: "faster lately", minutes: week, rows: []at{{60, .05}, {75, .1}, {99.2, .45}}, state: "lasts", lately: true},
		{name: "a day isn't known", minutes: week, rows: []at{{90, .1}, {99.2, .45}}, state: "lasts"},
		// Given back in the middle: from there on.
		{name: "given back", minutes: week, rows: []at{{70, .8}, {80, .1}, {110, .2}}, state: "lasts"},
		{name: "given back, fast", minutes: week, rows: []at{{70, .8}, {80, .1}, {110, .6}}, state: "short", ends: 34},
		{name: "given back just now", minutes: week, rows: []at{{70, .8}, {80, .1}, {85, .2}}, state: "early"},
	} {
		var j journal
		var last int64
		for _, r := range x.rows {
			last = start + int64(r.h*float64(hour))
			j.sawQuota(quota{Pool: "Claude", At: last, codexWindow: codexWindow{Used: r.used, Minutes: x.minutes, Resets: resets}})
		}
		got := j.limits(last + int64(x.later*float64(hour)))
		if len(got) != 1 {
			t.Fatal(x.name, got)
		}
		v := got[0]
		ends := 0.0
		if v.Ends > 0 {
			ends = float64(resets-v.Ends) / float64(hour)
		}
		if v.State != x.state || math.Abs(ends-x.ends) > .3 || (v.Lately > 0) != x.lately || v.Slower != x.slower {
			t.Errorf("%s: %s, ends %.1f h before, lately %d, slower %v", x.name, v.State, ends, v.Lately, v.Slower)
		}
	}
}

// What the providers really said on Dec 30.
func TestForecastWindows(t *testing.T) {
	see := func(rows ...quota) quotaView {
		var j journal
		for _, q := range rows {
			j.sawQuota(q)
		}
		return j.limits(rows[len(rows)-1].At)[0]
	}
	codex := func(at, resets int64, used float64) quota {
		return quota{Pool: "Codex", Plan: "plus", At: at, codexWindow: codexWindow{Used: used, Minutes: 10080, Resets: resets}}
	}
	// The week was changed before its time, and slid while nothing was spent; its reset wavers by a second or two.
	v := see(codex(1798586939, 1799144924, .12), codex(1798604097, 1799208897, 0), codex(1798606889, 1799211689, 0),
		codex(1798607129, 1799211904, .01), codex(1798616842, 1799211905, .03), codex(1798654280, 1799211904, .04))
	if v.State != "early" || v.Used != .04 {
		t.Fatalf("%+v", v)
	}
	day := codex(1799211904-5*daySeconds, 1799211904, .1)
	if v = see(codex(1798586939, 1799144924, .9), day); v.State != "lasts" { // not of the window before
		t.Fatalf("%+v", v)
	}
	// Claude: "nothing yet" beside the same second's 1%, and the word of a window that's over.
	claude := func(at, resets int64, used float64) quota {
		return quota{Pool: "Claude", At: at, codexWindow: codexWindow{Used: used, Minutes: 300, Resets: resets}}
	}
	if v = see(claude(1798626307, 1798644000, .5), claude(1798639000, 1798644000, .6), claude(1798639010, 0, 0), claude(1798639020, 1798626000, .2)); v.State != "lasts" || v.Used != .6 {
		t.Fatalf("%+v", v)
	}
	if v = see(claude(1798626307, 1798644000, .5), claude(1798644300, 0, 0)); v.State != "unused" {
		t.Fatalf("%+v", v)
	}
	// Two groups of models of one subscription, and a limit that's gone from it.
	var j journal
	now := time.Now().Unix()
	for _, q := range []quota{{Pool: "Antigravity · gemini", At: now}, {Pool: "Antigravity · others", At: now}, {Pool: "Claude", At: now}, {Pool: "Claude", At: now - 2*daySeconds, codexWindow: codexWindow{Group: "opus"}}} {
		j.sawQuota(q)
	}
	if got := j.limits(now); len(got) != 3 {
		t.Fatalf("%+v", got)
	}
}

// Jan 1: Claude told the 5 hours till 06:07, they ended at 10:50, and from then on it told only the week: the plan had become Ultra, which has no 5 hours.
func TestForecastLeftOut(t *testing.T) {
	const ended, week = int64(1798797000), int64(1798902000)
	five := func(at, resets int64, used float64) quota {
		return quota{Pool: "Claude", At: at, codexWindow: codexWindow{Used: used, Minutes: 300, Resets: resets}}
	}
	long := func(at int64) quota {
		return quota{Pool: "Claude", At: at, codexWindow: codexWindow{Used: .3, Minutes: 10080, Resets: week}}
	}
	var j journal
	check := func(name string, now int64, want ...string) {
		t.Helper()
		got := []string{}
		for _, v := range j.limits(now) {
			got = append(got, v.Pool+" "+v.State)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	j.sawQuota(five(ended-17000, ended, .06))
	j.sawQuota(long(ended - 17000))
	j.sawQuota(quota{Pool: "Codex", At: ended + 60, codexWindow: codexWindow{Minutes: 300}})
	j.sawQuota(long(ended - 60))
	check("still on", ended-50, "Claude stale", "Claude lasts", "Codex unused")
	check("nothing heard of this subscription since", ended+70, "Claude over", "Claude lasts", "Codex unused")
	j.sawQuota(long(ended + 80))
	check("measured without it", ended+90, "Claude lasts", "Codex unused")
	j.sawQuota(five(ended+4000, ended+18000, .1))
	check("told again", ended+4000, "Claude lasts", "Claude lasts", "Codex stale")
}

// What the list has: rounded, so that a reading alone is no news, and told by a used-up Go as well.
func TestForecastList(t *testing.T) {
	startTestMeter(t)
	resets := time.Now().Unix() + 3*3600
	recordLimits("Claude", "max", []codexWindow{{Used: .3, Minutes: 300, Resets: resets}})
	v := meter.views()
	if len(v) != 1 || v[0].State != "lasts" || v[0].At%viewStep != 0 || v[0].Old < time.Now().Unix()+3600 || v[0].Old > time.Now().Unix()+3600+viewStep || v[0].Resets != resets {
		t.Fatalf("%+v", v)
	}
	if !strings.Contains(listNow().rest["forecast"], `"state":"lasts"`) {
		t.Fatal(listNow().rest["forecast"])
	}
	was := currentGo()
	setGo(&goPlan{Windows: []codexWindow{{Used: .5, Minutes: 300, Resets: resets}}})
	defer setGo(was)
	goUsedUp(time.Unix(resets, 0))
	if v = meter.views(); len(v) != 2 || v[1].Pool != "OpenCode Go" || v[1].State != "full" {
		t.Fatalf("%+v", v)
	}
}
