package main

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Tasks stop before their agent's limit is used up, and go on by themselves once it's back (the user, Dec 27: "put all
// the tasks on pause when we see the agent is at some 95% of its limit, so that it doesn't die at 0; then, when the limit
// resets, take them up again automatically"). What's left stays for the user's chats, so this is for tasks alone: all else
// goes by limitOf, the limit that is really used up.
//
// A task being done is broken off between two steps (ease), its session, copy and background commands stay, and its Job
// waits as it does for a used-up limit (Until, with Spare). What the user starts or writes to meanwhile goes on (Own).

const (
	spareFrom     = 0.95 // of the 5 hours
	spareFromLong = 0.98 // of a week or a month: 5% of it are hours of work, and its end may be days away
	// From here on subagents aren't waited for: they use up the limit while they work.
	spareLast     = 0.98
	spareLastLong = 0.99
	// So long after its reset a window known only from before it still holds the tasks, unless the agent says how it is now.
	// Then they go on all the same: it can't be asked, and its time is over.
	spareTrust = 30 * time.Minute
)

// lowLimit is a limit almost used up, or wholly.
type lowLimit struct {
	Until   time.Time // its reset
	Left    int       // percent; 0 only once nothing is left
	Minutes int       // the window's length
	Last    bool      // subagents aren't waited for any more
	Stale   bool      // it has reset by the clock, and the agent hasn't said so yet
	Cap     int       // the user's ceiling for tasks, in percent, where that's why (pace.go)
}

func (l *lowLimit) long() bool { return l.Minutes > 24*60 }

// again is when tasks look at it next.
func (l *lowLimit) again() time.Time {
	if l.Stale {
		return time.Now().Add(time.Minute)
	}
	return l.Until.Add(time.Minute)
}

// limitWindows are the windows the model is counted in; none for one that takes money.
func limitWindows(model string) []codexWindow {
	switch engineOf(model) {
	case engineCodex:
		if l := currentCodexLimits(); l != nil {
			return l.Windows
		}
	case engineOpenCode:
		if p := currentGo(); p != nil {
			return p.Windows
		}
	case engineAntigravity:
		return agWindows(model)
	default:
		return claudeWindows(model)
	}
	return nil
}

// claudeWindows: the 5 hours, the week, and the model's own week where the plan has one.
func claudeWindows(model string) (ws []codexWindow) {
	var l struct {
		Windows map[string]struct {
			Used   float64 `json:"utilization"`
			Resets int64   `json:"resetsAt"`
		} `json:"unifiedWindows"`
	}
	json.Unmarshal(currentLimits(), &l)
	name := strings.ToLower(model)
	for _, m := range availableModels() {
		if m.Value == model || model == "" && m.Value == "default" {
			name += " " + strings.ToLower(m.Resolved)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(l.Windows)) { // five_hour, seven_day, seven_day_<model>
		x, minutes := l.Windows[key], 7*24*60
		own, is := strings.CutPrefix(key, "seven_day_")
		switch {
		case key == "five_hour":
			minutes, own = 5*60, ""
		case key == "seven_day":
			own = ""
		case !is || !strings.Contains(name, own):
			continue
		}
		ws = append(ws, codexWindow{Used: x.Used, Minutes: minutes, Resets: x.Resets, Group: own})
	}
	return ws
}

// lowStaged is a test's word for it, with a real agent that has plenty.
var lowStaged atomic.Pointer[func(model string) *lowLimit]

// lowOf: too little is left of the model's limit for tasks to go on by themselves; nil if there's enough. Of several
// windows the one that ends last.
func lowOf(model string) (low *lowLimit) {
	if f := lowStaged.Load(); f != nil {
		return (*f)(model)
	}
	now := time.Now()
	engine := engineOf(model)
	for _, w := range limitWindows(model) {
		l := lowLimit{Until: time.Unix(w.Resets, 0), Minutes: w.Minutes, Left: max(1, int(math.Round(100-100*w.Used)))}
		from, last := spareFrom, spareLast
		if l.long() {
			from, last = spareFromLong, spareLastLong
			if engine == engineAntigravity {
				w.Group = agGroup(model)
			}
			if p, ok := paceSeen(engine, w, now); ok && p.Capped {
				l.Cap = int(math.Round(100 * p.Cap))
				from, last = 0, min(last, p.Cap+.01)
			}
		}
		if w.Used >= 1 { // used up, though the agent hasn't refused anything yet: no ceiling's doing
			l.Left, l.Cap = 0, 0
		}
		if w.Resets == 0 || w.Used < from || now.After(l.Until.Add(spareTrust)) {
			continue
		}
		l.Last, l.Stale = w.Used >= last, !now.Before(l.Until)
		if low == nil || l.Until.After(low.Until) {
			low = &l
		}
	}
	return low
}

// taskLimit is limitOf for a task that goes by itself: it stops a little before the end.
func taskLimit(model string) (until time.Time, held bool) {
	until, held = limitOf(model)
	if low := lowOf(model); low != nil && (!held || low.Until.After(until)) {
		return low.Until, true
	}
	return until, held
}

// spareLeft is what's left of the limit, in percent, where that's why a task waits; 0 where it's used up, or there's enough.
func spareLeft(model string) int {
	if _, hit := limitOf(model); hit {
		return 0
	}
	if low := lowOf(model); low != nil {
		return low.Left
	}
	return 0
}

// cappedAt is the ceiling the tasks stand at, 0 where it isn't that.
func cappedAt(model string) int {
	if _, hit := limitOf(model); hit {
		return 0
	}
	if low := lowOf(model); low != nil {
		return low.Cap
	}
	return 0
}

// usersWord: the user themselves wants it done now, whatever is left.
func (t Todo) usersWord() bool { return t.Go || t.answered() && t.AnswerBy == "" }

// pressing: it's asked for, and goes before the others. What another agent has asked for waits for the limit like them.
// Caller holds c.mu.
func (c *Chat) pressing(t Todo) bool {
	return t.asked() && (t.usersWord() || lowOf(c.modelFor(t)) == nil)
}

// mayGoOn: nothing keeps the job from working on what's left. One that merges is let finish: the others wait for it.
func (j Job) mayGoOn() bool { return j.Own || j.Merge == mergeNow || j.Report != "" || j.StopBy != "" }

// ---- breaking off ----

const sparePaused = "Paused: little is left of the agent's limit, and it's kept for your chats. The task goes on by itself once the limit is back"

const sparePausedCap = "Paused: the tasks have used as much of the agent's limit as you let them. The task goes on by itself once the limit is back, or when you raise the ceiling"

const spareNote = "The app had paused you here because of your limit; you can go on now, and the user didn't stop you. Check what came of your last command before you run it again. Don't mention the pause."

var easing sync.Map // the rooms being watched for a good moment

// easeSoon breaks the task's turn off at the next good moment, if its agent's limit is almost used up. Caller holds c.mu.
func (c *Chat) easeSoon(j Job, r *Chat) {
	if j.mayGoOn() || lowOf(c.modelFor(c.todos[c.todoAt(j.Task)])) == nil {
		return
	}
	if _, on := easing.LoadOrStore(r.meta.ID, true); !on {
		go func() {
			defer easing.Delete(r.meta.ID)
			c.ease(j.Task, r)
		}()
	}
}

var easeAgain = 20 * time.Second // the agent didn't heed it

// ease waits for the moment between two steps, and has the agent stop there. No lock held.
func (c *Chat) ease(task string, r *Chat) {
	for {
		c.mu.Lock()
		j, on := c.auto().job(task)
		i := c.todoAt(task)
		var low *lowLimit
		if on && i >= 0 && !j.mayGoOn() && !c.opening[task] && !c.deleted && !restarting.Load() {
			low = lowOf(c.modelFor(c.todos[i]))
		}
		if low == nil {
			c.mu.Unlock()
			return
		}
		r.mu.Lock()
		busy, stopped := r.busy(), false
		if busy && r.betweenSteps(low.Last) {
			stopped = true
			if !r.easing {
				r.easing = true
				text := sparePaused
				if low.Cap > 0 {
					text = sparePausedCap
				}
				r.put(&Item{ID: r.newID("n"), Kind: "notice", Text: text})
			}
			log.Printf("chat %s: task %s: %d%% of its limit left, pausing", c.meta.ID[:8], c.todos[i].Key, low.Left)
			r.stopTurn()
		}
		r.mu.Unlock()
		c.mu.Unlock()
		if !busy {
			return
		}
		wait := 100 * time.Millisecond
		if stopped {
			wait = easeAgain
		}
		for end := time.Now().Add(wait); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
			r.mu.Lock()
			busy = r.busy() && r.easing == stopped // taken back by its end, or by the user's own Stop
			r.mu.Unlock()
			if !busy {
				return
			}
		}
	}
}

// betweenSteps: nothing would be cut in the middle now: no command, edit or question, and no message on its way. Subagents are
// waited for too, unless it's the last moment. What runs in the background goes on by itself. Caller holds c.mu.
func (c *Chat) betweenSteps(last bool) bool {
	if len(c.queued) > 0 || len(c.asks) > 0 || c.compacting != nil || c.state.Status == "waiting" {
		return false
	}
	for i := len(c.items) - 1; i >= 0 && c.items[i].Kind != "turn"; i-- {
		it := c.items[i]
		if it.Kind != "tool" || it.Parent != "" || it.Bg != nil || it.State != "running" && it.State != "streaming" {
			continue
		}
		if r := c.cx.runs[it.ID]; r != nil && r.process != "" { // Codex's commands outlive its turn (cxLeave)
			continue
		}
		if agent := it.Tool == "Agent" || it.Tool == "Task"; !agent || !last {
			return false
		}
	}
	return true
}

// noteInterrupted: a turn was broken off. By the app's own pause that has been said already. Caller holds c.mu.
func (c *Chat) noteInterrupted() {
	if !c.easing {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Interrupted"})
	}
}

// takeEased: whether it was the app that broke off the turn which has just ended. No lock held.
func (c *Chat) takeEased(task string) bool {
	c.mu.Lock()
	i, r := c.todoAt(task), (*Chat)(nil)
	if i >= 0 {
		r = getChat(c.todos[i].Room)
	}
	c.mu.Unlock()
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	was := r.easing
	r.easing = false
	return was
}

// easedEnded: such a turn's end; false if it's to be taken as any other. Caller holds c.mu.
func (c *Chat) easedEnded(task, failed string) bool {
	j, ok := c.auto().lead(task)
	i := c.todoAt(j.Task)
	if !ok || i < 0 || j.Report != "" || j.StopBy != "" || isLimit(failed) || noUseTrying(failed) != "" {
		return false
	}
	c.setJob(j.Task, func(j *Job) { j.Spare, j.Err, j.Until, j.Cut = true, "", 0, false })
	if low := lowOf(c.modelFor(c.todos[i])); low != nil && !j.Own {
		c.spareJob(j.Task, low)
	}
	return true
}

// spareJob: it waits till the limit is back. Caller holds c.mu.
func (c *Chat) spareJob(task string, low *lowLimit) {
	i := c.todoAt(task)
	if i < 0 {
		return
	}
	c.tellLow(c.modelFor(c.todos[i]), low)
	c.setJob(task, func(j *Job) {
		j.Until = low.again().UnixMilli()
		if !isLimit(j.Err) { // else it's used up, and shown so
			j.Spare, j.Err = true, ""
		}
	})
	c.emitTodos()
}

// holdsForSpare: the job would get a message now, and little is left for that: it waits. Caller holds c.mu.
func (c *Chat) holdsForSpare(j Job, t Todo) bool {
	low := lowOf(t.Model)
	if low == nil {
		if j.Own { // the limit it was let go past is over
			c.setJob(j.Task, func(j *Job) { j.Own = false })
		}
		return false
	}
	if j.mayGoOn() || c.expects(j.Task) || j.Nudges > 0 && len(t.permits(permitOpen)) > 0 { // the last asks the user, with no message
		return false
	}
	c.spareJob(j.Task, low)
	return true
}

// ownWord: the user starts a paused task themselves, or writes to it: it goes on with what's left. Caller holds c.mu.
func (c *Chat) ownWord(task string) {
	j, on := c.auto().lead(task)
	i := c.todoAt(j.Task)
	if !on || i < 0 || lowOf(c.modelFor(c.todos[i])) == nil {
		return
	}
	c.setJob(j.Task, func(j *Job) {
		if j.Own = true; j.Spare {
			j.Until = 0
		}
	})
	c.emitTodos()
}

// pausedWords is that for the list of tasks an agent reads. Caller holds c.mu.
func (c *Chat) pausedWords(t Todo) string {
	if j, _ := c.auto().lead(t.ID); j.Spare && j.Until > time.Now().UnixMilli() {
		if n := cappedAt(c.modelFor(t)); n > 0 {
			return fmt.Sprintf(" (paused: tasks have used the %d%% of its agent's limit that the user lets them; goes on by itself at %s, or when they raise that)", n, time.UnixMilli(j.Until).Format("Jan 2, 15:04"))
		}
		left := "its agent's limit is used up"
		if n := spareLeft(c.modelFor(t)); n > 0 {
			left = fmt.Sprintf("%d%% of its agent's limit is left", n)
		}
		return fmt.Sprintf(" (paused: %s; goes on by itself at %s)", left, time.UnixMilli(j.Until).Format("Jan 2, 15:04"))
	}
	return ""
}

// waitsWords is that for one that waits to begin. Caller holds c.mu.
func (c *Chat) waitsWords(t Todo) string {
	if n := cappedAt(c.modelFor(t)); n > 0 && !t.usersWord() {
		return fmt.Sprintf(" (waits: tasks have used the %d%% of its agent's limit that the user lets them)", n)
	}
	switch p := c.pacedTask(t); {
	case p == nil:
		return ""
	case p.Turn:
		return " (new tasks of its agent begin one at a time, the projects by turns: the user wants the limit used evenly)"
	default:
		return fmt.Sprintf(" (waits till about %s: the user wants the agent's limit used evenly, and it's ahead of that; the user can start it at once)", time.UnixMilli(p.Until).Format("Jan 2, 15:04"))
	}
}

// ---- telling the user ----

var (
	spareMu   sync.Mutex
	spareTold map[string]int64 // whose limit -> the reset (unix) of which the user was told
)

func sparePath() string { return filepath.Join(stateDir, "spare-told.json") }

// tellLow tells the user that tasks wait: for a limit that's used up as for any such, else for the little that's kept. Caller holds c.mu.
func (c *Chat) tellLow(model string, low *lowLimit) {
	switch {
	case low.Stale:
	case low.Left == 0:
		c.tellWait(engineOf(model), low.again())
	default:
		c.tellSpare(model, low)
	}
}

// tellSpare: one notification for each time a limit runs low, however many tasks and projects wait for it. Caller holds c.mu.
func (c *Chat) tellSpare(model string, low *lowLimit) {
	spareMu.Lock()
	defer spareMu.Unlock()
	if spareTold == nil {
		spareTold = map[string]int64{}
		if data, err := os.ReadFile(sparePath()); err == nil {
			json.Unmarshal(data, &spareTold)
		}
	}
	who, reset := payer(model), low.Until.Unix()
	if d := reset - spareTold[who]; d > -600 && d < 600 { // the same one: its time is given a little differently each time
		return
	}
	spareTold[who] = reset
	if err := writeAside(sparePath(), mustJSON(spareTold)); err != nil {
		log.Printf("spare: %v", err)
	}
	notify(spareNews(c.meta.ID, agentName(engineOf(model)), low, time.Now()))
}

func spareNews(chat, name string, low *lowLimit, now time.Time) pushNote {
	kind, kindRu := "", ""
	switch {
	case low.Minutes > 8*24*60:
		kind, kindRu = "monthly ", "месячного "
	case low.long():
		kind, kindRu = "weekly ", "недельного "
	}
	at, atRu := low.Until.Format("15:04"), low.Until.Format("в 15:04")
	if low.Until.Format(time.DateOnly) != now.Format(time.DateOnly) {
		at, atRu = low.Until.Format("Jan 2, 15:04"), ruMoment(low.Until)
	}
	if low.Cap > 0 {
		return pushNote{Chat: chat, Quiet: true,
			Title: name + "'s tasks are paused", TitleRu: "Задачи " + name + " на паузе",
			Body:   fmt.Sprintf("They've reached the ceiling you set, %d%% of the %slimit. They go on by themselves once it's back: %s.", low.Cap, kind, at),
			BodyRu: fmt.Sprintf("Дошли до вашего потолка: %d%% %sлимита. Когда лимит обновится, продолжатся сами: %s.", low.Cap, kindRu, atRu),
		}
	}
	return pushNote{Chat: chat, Quiet: true,
		Title: name + "'s tasks are paused", TitleRu: "Задачи " + name + " на паузе",
		Body:   fmt.Sprintf("%d%% of the %slimit is left, for your chats. The tasks go on by themselves once it's back: %s.", low.Left, kind, at),
		BodyRu: fmt.Sprintf("Осталось %d%% %sлимита, они для ваших чатов. Когда лимит обновится, задачи продолжатся сами: %s.", low.Left, kindRu, atRu),
	}
}

// ---- knowing how much is left ----

// askLimitsOf asks the agent how much is left; no model is called. Tests put their own.
var askLimitsOf = func(engine string) error {
	switch engine {
	case engineCodex:
		if s := cxRunning(); s != nil && !cxNoLogin.Load() {
			return s.askLimits()
		}
		_, err := refreshCodex()
		return err
	case engineOpenCode:
		return refreshGo(false)
	case engineAntigravity:
		if agClosed.Load() {
			return nil
		}
		return askAntigravityLimits()
	}
	_, err := askClaudeLimits()
	return err
}

// askEvery is how often: the nearer the end, the oftener, or three tasks at once would run past it unseen.
func askEvery(model string, working bool) time.Duration {
	low := lowOf(model)
	switch {
	case low != nil && low.Stale: // it should be back: they go on as soon as the agent says so
		return time.Minute
	case low != nil: // a better plan, or a reset before its time
		return 10 * time.Minute
	case !working && paceOf(engineOf(model)) != LimitPace{}: // chats and other computers use it too, and new tasks wait for it
		return 10 * time.Minute
	case !working:
		return 0
	}
	used := 0.0
	for _, w := range limitWindows(model) {
		if time.Unix(w.Resets, 0).After(time.Now()) {
			if p, ok := paceAt(engineOf(model), w, time.Now()); ok {
				w.Used /= p.Cap
			}
			used = max(used, w.Used)
		}
	}
	switch {
	case used >= 0.85:
		return time.Minute
	case used >= 0.7:
		return 2 * time.Minute
	}
	return 5 * time.Minute
}

// limitsDue are the agents to ask, each with how often: those that do tasks now, and those whose limit holds some up.
func limitsDue() map[string]time.Duration {
	due := map[string]time.Duration{}
	for _, c := range allChats() {
		if !c.lockSoon() {
			continue
		}
		a := c.auto()
		for _, t := range c.todos {
			waits := !t.Running && t.Skipped == "" && t.Waits == "" && (t.Auto && !a.Paused || t.asked())
			if c.deleted || !t.Running && !waits {
				continue
			}
			model := c.modelFor(t)
			j, _ := a.lead(t.ID)
			every := askEvery(model, t.Running && j.Until <= time.Now().UnixMilli())
			engine := engineOf(model)
			if was, ok := due[engine]; every > 0 && (!ok || every < was) {
				due[engine] = every
			}
		}
		c.mu.Unlock()
	}
	return due
}

// spareLoop keeps the limits fresh while tasks go by them.
func spareLoop() {
	if os.Getenv("LUNOKOD_AGENTS") == "staged" { // a scratch server: as the limits' files say
		return
	}
	asked := map[string]time.Time{}
	for {
		time.Sleep(10 * time.Second)
		askLimitsDue(asked)
	}
}

func askLimitsDue(asked map[string]time.Time) {
	var wg sync.WaitGroup
	due := limitsDue()
	for _, engine := range slices.Collect(maps.Keys(due)) {
		if time.Since(asked[engine]) < due[engine] {
			continue
		}
		asked[engine] = time.Now()
		wg.Go(func() {
			err := askLimitsOf(engine)
			paceAsked(engine, err)
			if err != nil {
				log.Printf("limits of %s: %v", agentName(engine), err)
			}
		})
	}
	wg.Wait()
}
