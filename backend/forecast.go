package main

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"
)

// Will a subscription's limit last until it resets? Reckoned from the provider's own percent, which counts what's
// spent outside Lunokod too, never from tokens (docs/token-usage.md, The forecast).

const (
	windowSlack = 120 // seconds: the same window's reset comes a little different each time
	usedSlack   = .01 // what the providers round to
	usedDrop    = .1  // a fall this big within a window: the provider gave it back
	daySeconds  = 24 * 3600
)

// quotaView is a window as the app gets it. State:
//   - lasts, tight, short: at the average pace of this window there's enough, about enough, not enough (Ends says when)
//   - full: used up; unused: nothing spent
//   - with what the user has set for tasks (pace.go), else the words would say what the tasks don't let happen: held (new ones wait till
//     Ends, more is used than at an even pace), paced (it would end too early, but they're held back in time), stops (at this pace the tasks
//     reach their ceiling at Ends), capped (they have)
//   - early: too little of the window has passed; stale: not measured lately; over: it has reset since; unknown: no reset is told
type quotaView struct {
	quota
	State string `json:"state"`
	Ends  int64  `json:"ends,omitempty"`
	// When it would end at the pace of the last day, where that's before the reset and the average says it lasts.
	Lately int64 `json:"lately,omitempty"`
	// The average says short, but at the pace of the last day it would last.
	Slower bool `json:"slower,omitempty"`
	// From when on it's too old for a forecast: an app that hears nothing more says so by itself.
	Old int64 `json:"old,omitempty"`
	// The user's ceiling for tasks, in percent of the window (pace.go).
	Cap int `json:"cap,omitempty"`
	// At before it was rounded.
	seen int64
}

// viewStep: the times go to the apps so rounded, or each reading while an agent works would be news for all of them.
const viewStep = 600

type quotaKey struct {
	pool, group string
	minutes     int
}

// sawQuota keeps the readings of the window that's on now. Caller holds j.mu, or is start.
func (j *journal) sawQuota(q quota) {
	if j.quotas == nil {
		j.quotas = map[quotaKey][]quota{}
	}
	k := quotaKey{q.Pool, q.Group, q.Minutes}
	was := j.quotas[k]
	if len(was) == 0 {
		j.quotas[k] = []quota{q}
		return
	}
	last := was[len(was)-1]
	switch d := q.Resets - last.Resets; {
	case q.Resets == 0 && q.Used == 0 && last.Resets > q.At, // a window begun doesn't become one not begun
		q.Resets > 0 && q.Resets <= q.At && last.Resets > q.At: // of one that's over, from a chat that was late
		return
	case d > windowSlack || d < -windowSlack, q.Plan != last.Plan && q.Plan != "" && last.Plan != "", last.Used-q.Used >= usedDrop:
		if last.Used-q.Used >= usedDrop && d <= windowSlack && d >= -windowSlack {
			q.base = true
		}
		was = nil
	case len(was) > 1 && was[len(was)-2].Used == last.Used && last.Used == q.Used:
		was = was[:len(was)-1] // the first and the last of equal ones are enough
	}
	j.quotas[k] = append(was, q)
}

// paced is the forecast with what the user has set for the tasks.
func paced(rows []quota, now int64) quotaView {
	w := rows[len(rows)-1]
	engine, own := poolEngine(w.Pool)
	if own != "" {
		w.Group = own
	}
	p, ok := paceAt(engine, w.codexWindow, time.Unix(now, 0))
	if !ok {
		return forecast(rows, now, 1)
	}
	v := forecast(rows, now, p.Cap)
	if p.Cap < 1 {
		v.Cap = int(math.Round(100 * p.Cap))
	}
	if slices.Contains([]string{"over", "full", "stale", "unknown"}, v.State) {
		return v
	}
	say := func(state string, ends int64) { v.State, v.Ends, v.Lately, v.Slower = state, ends, 0, false }
	early := v.State == "short" || v.State == "tight" || v.Lately > 0
	switch {
	case p.Capped:
		say("capped", 0)
	case !p.Until.IsZero():
		say("held", p.Until.Unix())
	case p.Even && early:
		say("paced", 0)
	case p.Cap < 1 && v.State == "tight" && v.Lately == 0:
		say("lasts", 0)
	case p.Cap < 1 && early:
		say("stops", cmp.Or(v.Ends, v.Lately))
	}
	return v
}

// poolEngine is whose the journal's subscription is, and which of Antigravity's two.
func poolEngine(pool string) (engine, group string) {
	switch name, group, _ := strings.Cut(pool, " · "); name {
	case "Codex":
		return engineCodex, ""
	case "OpenCode Go":
		return engineOpenCode, ""
	case "Antigravity":
		return engineAntigravity, group
	}
	return "", ""
}

// forecast is of the readings of one window, the oldest first; most is what may be used of it, 1 for all.
func forecast(rows []quota, now int64, most float64) quotaView {
	w := rows[len(rows)-1]
	length := int64(w.Minutes) * 60
	v := quotaView{quota: w, Old: w.At + min(daySeconds, max(3600, length/14))}
	left := w.Resets - w.At
	switch {
	case w.Resets > 0 && w.Resets <= now:
		v.State = "over"
		return v
	case w.Used >= 1:
		v.State = "full"
		return v
	case now > v.Old:
		v.State = "stale"
		return v
	case w.Used <= 0:
		v.State = "unused"
		return v
	case w.Resets == 0 || length == 0 || left > length+windowSlack:
		v.State = "unknown"
		return v
	}
	// From the window's beginning, or from where the provider gave some back.
	from, had := w.Resets-length, 0.0
	if rows[0].base {
		from, had = rows[0].At, rows[0].Used
	}
	passed := w.At - from
	if passed < length/10 {
		v.State = "early"
		return v
	}
	ends := func(spent float64, passed int64) int64 { // 0: not before the reset
		if spent <= 0 || passed <= 0 {
			return 0
		}
		if s := (most - w.Used) / (spent / float64(passed)); s < float64(left) {
			return w.At + int64(math.Round(s))
		}
		return 0
	}
	spent := w.Used - had
	v.Ends = ends(spent, passed)
	switch {
	case v.Ends > 0 && ends(spent-usedSlack, passed) > 0:
		v.State = "short"
	case ends(spent+usedSlack, passed) > 0:
		v.State, v.Ends = "tight", 0
	default:
		v.State = "lasts"
	}
	// The last day against the average: a week begun slowly may end fast. A day and not less, since people sleep.
	if length < 3*daySeconds || passed < 2*daySeconds {
		return v
	}
	i := -1
	for n, r := range rows {
		if r.At <= w.At-daySeconds*5/6 && (i < 0 || r.At <= w.At-daySeconds) {
			i = n
		}
	}
	if i < 0 || w.At-rows[i].At > 2*daySeconds {
		return v
	}
	spent, passed = w.Used-rows[i].Used, w.At-rows[i].At
	switch v.State {
	case "lasts", "tight":
		if ends(spent-usedSlack, passed) > 0 {
			v.Lately = ends(spent, passed)
		}
	case "short":
		v.Slower = ends(spent+usedSlack, passed) == 0
	}
	return v
}

// views is limits for the list all apps have.
func (j *journal) views() []quotaView {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.limits(time.Now().Unix())
}

// limits are the windows on now, whatever period is looked at. Caller holds j.mu.
func (j *journal) limits(now int64) []quotaView {
	newest := map[string]int64{}
	for k, rows := range j.quotas {
		newest[k.pool] = max(newest[k.pool], rows[len(rows)-1].At)
	}
	out := []quotaView{}
	for k, rows := range j.quotas {
		at := rows[len(rows)-1].At
		if now-at > 7*daySeconds || newest[k.pool]-at > daySeconds { // the subscription, or this limit of it, is gone
			continue
		}
		// It has reset, and the subscription was measured since without it: not in force now (Claude's Ultra has no 5 hours).
		if ends := rows[len(rows)-1].Resets; ends > 0 && ends <= now && newest[k.pool] >= ends {
			continue
		}
		v := paced(rows, now)
		v.seen = v.At
		v.At -= v.At % viewStep
		v.Old += viewStep - v.Old%viewStep
		for _, t := range []*int64{&v.Ends, &v.Lately} {
			*t = (*t + viewStep/2) / viewStep * viewStep
		}
		out = append(out, v)
	}
	slices.SortFunc(out, func(a, b quotaView) int {
		return cmp.Or(strings.Compare(a.Pool, b.Pool), strings.Compare(a.Group, b.Group), cmp.Compare(a.Minutes, b.Minutes))
	})
	return out
}
