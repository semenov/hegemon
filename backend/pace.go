package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// How much of a subscription the tasks may use (the user, Dec 31: "do everything at once, or hold the tasks back so that the
// subscription is spent evenly over the week… maybe they want not 100% of the limit to be spent"). Two settings for each
// agent, of all projects together, both off unless the user sets them:
//   - Even: new tasks don't start while more is used than the time that has passed of the week or month allows, and a little.
//   - Cap: from this percent of the week or month on tasks stand, as they do before a limit's end (spare.go).
//
// Both go by the provider's percent, so what's spent in chats and outside Hegemon counts. Chats are never held. docs/pace.md.

// LimitPace is one agent's.
type LimitPace struct {
	Even bool `json:"even,omitempty"`
	Cap  int  `json:"cap,omitempty"` // percent, 0: none
}

func (p LimitPace) wrong() bool { return p.Cap < 0 || p.Cap > 100 || p.Cap > 0 && p.Cap < 5 }

const (
	// Shares of the window's time. So far ahead of an even use new tasks stop, and so near to it they go on: with one line for
	// both they'd stand and go at every percent.
	paceStop = 0.10
	paceGo   = 0.06
	capSlack = 0.02 // the same for the ceiling: what's measured wavers by a point
	// While ahead, but not so far, new tasks begin one at a time, the projects by turns.
	paceGap = 10 * time.Minute
	// So often in a row the agent couldn't be asked how much is left (every 10 minutes): its numbers hold nobody any more.
	paceMisses = 18
	paceStep   = 10 * time.Minute // it isn't known better
)

type paceHold struct {
	Resets int64 `json:"resets"` // of the window it's for
	Cap    bool  `json:"cap,omitempty"`
}

// pacer remembers what the numbers alone don't tell. Kept over a restart: they're often.
type pacer struct {
	Holds map[string]paceHold         `json:"holds"`
	Begun map[string]map[string]int64 `json:"begun"` // payer -> project's chat -> when a new task of it last began (unix ms)
}

var (
	paceMu     sync.Mutex // a leaf: nothing else is locked under it
	paceNow    *pacer
	paceMissed = map[string]int{}                  // agent -> asked in vain, in a row
	paceWaits  = map[string]map[string]time.Time{} // payer -> project's chat -> when it last could have begun one, if it were its turn
)

func pacePath() string { return filepath.Join(stateDir, "pace.json") }

// paceState: caller holds paceMu.
func paceState() *pacer {
	if paceNow == nil {
		paceNow = &pacer{}
		if data, err := os.ReadFile(pacePath()); err == nil {
			json.Unmarshal(data, paceNow)
		}
		if paceNow.Holds == nil {
			paceNow.Holds = map[string]paceHold{}
		}
		if paceNow.Begun == nil {
			paceNow.Begun = map[string]map[string]int64{}
		}
	}
	return paceNow
}

// savePace: caller holds paceMu.
func savePace() {
	if err := writeAside(pacePath(), mustJSON(paceNow)); err != nil {
		log.Printf("pace: %v", err)
	}
}

// paceEngine is an agent's name in the settings.
func paceEngine(engine string) string {
	if engine == "" {
		return agentClaude
	}
	return engine
}

func paceOf(engine string) LimitPace { return settings().Pace[paceEngine(engine)] }

func longWindow(w codexWindow) bool { return w.Minutes > 24*60 }

// pacing is how a window stands against the settings.
type pacing struct {
	Even   bool
	Cap    float64   // 1: none
	Capped bool      // the tasks have used what they may
	Until  time.Time // new ones wait till about then; zero: they don't
	Turns  bool      // they begin one at a time
	Due    float64   // so much would be used by now at an even pace
	key    string
}

func sameReset(a, b int64) bool { return a-b <= windowSlack && b-a <= windowSlack }

// paceAt is that; false where nothing is set for the window, or nothing is known. Only weeks and months count: the 5 hours come
// back the same day. With both, each has its line and its ceiling, and the stricter one holds.
func paceAt(engine string, w codexWindow, now time.Time) (p pacing, ok bool) {
	set, length, resets := paceOf(engine), int64(w.Minutes)*60, time.Unix(w.Resets, 0)
	if !set.Even && set.Cap == 0 || !longWindow(w) || w.Resets == 0 {
		return p, false
	}
	p.Even, p.Cap = set.Even, 1
	if set.Cap > 0 {
		p.Cap = float64(set.Cap) / 100
	}
	p.key = fmt.Sprintf("%s/%s/%d", paceEngine(engine), w.Group, w.Minutes)
	paceMu.Lock()
	missed := paceMissed[paceEngine(engine)] >= paceMisses
	was, held := paceState().Holds[p.key]
	paceMu.Unlock()
	if missed {
		return p, false
	}
	held = held && sameReset(was.Resets, w.Resets)
	const near = 1e-9
	p.Capped = p.Cap < 1 && (w.Used >= p.Cap-near || held && was.Cap && w.Used > p.Cap-capSlack+near)
	if !set.Even || p.Capped || !now.Before(resets) {
		return p, true
	}
	start := w.Resets - length
	passed := min(1, max(0, float64(now.Unix()-start)/float64(length)))
	p.Due = passed * p.Cap
	gone := w.Used / p.Cap
	ahead := gone - passed
	if gone < 1 && (ahead >= paceStop-near || held && !was.Cap && ahead > paceGo+near) {
		p.Until = resets
		if t := time.Unix(start+int64((gone-paceGo)*float64(length)), 0); t.Before(resets) {
			p.Until = t
		}
		if t := p.Until.Truncate(paceStep); t.Before(p.Until) {
			p.Until = t.Add(paceStep)
		}
	} else {
		p.Turns = ahead > 0
	}
	return p, true
}

// paceSeen is paceAt for the queue: what it finds is remembered. The journal's forecast only looks (forecast.go): its readings
// may differ from these for a moment.
func paceSeen(engine string, w codexWindow, now time.Time) (pacing, bool) {
	p, ok := paceAt(engine, w, now)
	if !ok {
		return p, false
	}
	paceMu.Lock()
	defer paceMu.Unlock()
	s := paceState()
	was, held := s.Holds[p.key]
	switch holds := p.Capped || !p.Until.IsZero(); {
	case holds && (!held || was.Cap != p.Capped || !sameReset(was.Resets, w.Resets)):
		s.Holds[p.key] = paceHold{w.Resets, p.Capped}
	case !holds && held:
		delete(s.Holds, p.key)
	default:
		return p, true
	}
	savePace()
	go listChanged() // the forecast's words
	return p, true
}

// paceWindows are the model's windows with their groups named as in the journal.
func paceWindows(model string) []codexWindow {
	var out []codexWindow
	for _, w := range limitWindows(model) {
		if longWindow(w) {
			if engineOf(model) == engineAntigravity {
				w.Group = agGroup(model)
			}
			out = append(out, w)
		}
	}
	return out
}

// Paced is why a new task waits, though there's enough left: for the app too.
type Paced struct {
	Until int64 `json:"until,omitempty"` // about then they go on (unix ms)
	Used  int   `json:"used,omitempty"`  // percent of the window
	Due   int   `json:"due,omitempty"`   // and what it would be at an even pace
	Days  int   `json:"days,omitempty"`  // the window's length
	Turn  bool  `json:"turn,omitempty"`  // it's a little ahead: they begin one at a time
}

func (p *Paced) same(o *Paced) bool { return p == o || p != nil && o != nil && *p == *o }

// pacedBy is that for a model, nil if its new tasks begin without delay.
func pacedBy(model string) (out *Paced) {
	if !paceOf(engineOf(model)).Even {
		return nil
	}
	now := time.Now()
	for _, w := range paceWindows(model) {
		p, ok := paceSeen(engineOf(model), w, now)
		if !ok || p.Until.IsZero() && !p.Turns {
			continue
		}
		q := &Paced{Turn: p.Turns, Days: w.Minutes / (24 * 60)}
		if !p.Turns {
			q.Until, q.Used, q.Due = p.Until.UnixMilli(), int(w.Used*100+.5), int(p.Due*100+.5)
		}
		if out == nil || q.Until > out.Until {
			out = q
		}
	}
	return out
}

// pacedTask is that for a task: only one not begun waits, and not if the user wants it now. Caller holds c.mu.
func (c *Chat) pacedTask(t Todo) *Paced {
	if t.begun() || t.usersWord() {
		return nil
	}
	return pacedBy(c.modelFor(t))
}

// ---- by turns ----

// paceTurn: a new task of this project may begin now. The projects take turns, the one that began one the longest ago first, so
// that a long list doesn't take all there is. take: it does begin.
func paceTurn(payer, chat string, now time.Time, take bool) bool {
	paceMu.Lock()
	defer paceMu.Unlock()
	begun, last := paceState().Begun[payer], int64(0)
	for _, at := range begun {
		last = max(last, at)
	}
	if now.UnixMilli()-last < paceGap.Milliseconds() {
		return false
	}
	for other, seen := range paceWaits[payer] {
		if other != chat && now.Sub(seen) < 45*time.Second && begun[other] < begun[chat] { // seen anew every 10 seconds
			return false
		}
	}
	if take {
		paceBegan(payer, chat, now)
	}
	return true
}

// paceBegan: caller holds paceMu.
func paceBegan(payer, chat string, now time.Time) {
	s := paceState()
	if s.Begun[payer] == nil {
		s.Begun[payer] = map[string]int64{}
	}
	s.Begun[payer][chat] = now.UnixMilli()
	delete(paceWaits[payer], chat)
	savePace()
}

// inPace: the even pace lets the task begin now. Caller holds c.mu.
func (c *Chat) inPace(t Todo) bool {
	p := c.pacedTask(t)
	return p == nil || p.Turn && paceTurn(payer(c.modelFor(t)), c.meta.ID, time.Now(), false)
}

// takesTurn: it begins, unless another project's has just taken the turn. Caller holds c.mu.
func (c *Chat) takesTurn(t Todo) bool {
	model := c.modelFor(t)
	if t.begun() || t.usersWord() || !paceOf(engineOf(model)).Even {
		return true
	}
	p := pacedBy(model)
	switch {
	case p == nil:
		paceMu.Lock()
		paceBegan(payer(model), c.meta.ID, time.Now())
		paceMu.Unlock()
		return true
	case p.Turn:
		return paceTurn(payer(model), c.meta.ID, time.Now(), true)
	}
	return false
}

// waitsTurn: the project has a task that could begin now, were it its turn. Caller holds c.mu.
func (c *Chat) waitsTurn(model string) {
	paceMu.Lock()
	defer paceMu.Unlock()
	if who := payer(model); paceWaits[who] == nil {
		paceWaits[who] = map[string]time.Time{c.meta.ID: time.Now()}
	} else {
		paceWaits[who][c.meta.ID] = time.Now()
	}
}

// paceMark tells whether what's shown of the waiting tasks has changed: time alone changes it. Caller holds c.mu.
func (c *Chat) paceMark() string {
	if len(settings().Pace) == 0 {
		return ""
	}
	var b strings.Builder
	seen := map[string]bool{}
	for _, t := range c.todos {
		if model := c.modelFor(t); !t.Running && t.Skipped == "" && !seen[model] {
			seen[model] = true
			fmt.Fprintf(&b, "%s %s %d;", model, mustJSON(pacedBy(model)), cappedAt(model))
		}
	}
	return b.String()
}

// ---- the settings, and what can't be asked ----

// paceChanged: the user has set it otherwise, so nothing stands by the old numbers.
func paceChanged(was, now map[string]LimitPace) {
	changed := false
	paceMu.Lock()
	for _, engine := range []string{agentClaude, engineCodex, engineOpenCode, engineAntigravity} {
		if was[engine] == now[engine] {
			continue
		}
		changed = true
		for k := range paceState().Holds {
			if strings.HasPrefix(k, engine+"/") {
				delete(paceNow.Holds, k)
			}
		}
	}
	if changed {
		savePace()
	}
	paceMu.Unlock()
	if changed {
		for _, c := range allChats() {
			go c.autoStep()
		}
	}
}

// paceAsked: the agent was asked how much is left.
func paceAsked(engine string, err error) {
	engine = paceEngine(engine)
	paceMu.Lock()
	defer paceMu.Unlock()
	if err == nil {
		delete(paceMissed, engine)
		return
	}
	if paceMissed[engine]++; paceMissed[engine] == paceMisses {
		log.Printf("pace: the limits of %s can't be asked, its tasks go by none", engine)
	}
}
