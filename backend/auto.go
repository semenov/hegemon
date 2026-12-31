package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// The project's queue of tasks (the user asked, Dec 23: "as much as possible done by itself, and then
// I come and check"). Tasks are done one after another by themselves, each in a conversation of its
// own (rooms.go) beside the project's chat, which stays free to talk in. Since the last step of the
// plan every task goes by itself; one with its switch off (Todo.Auto) waits for Start, and the
// project's switch holds them all (Paused). Claude decides ordinary things itself, and ends each
// task with `hegemon task done` or `hegemon task blocked`; a blocked one waits for the user's answer
// while the others go on (task_work.go).
//
// A task that changes nothing in the project's files (Todo.ReadOnly) doesn't take a turn in the queue:
// it goes at once, beside the one being done, at most maxAside of them (lanes.go). Those that do take
// turns, or go as many at once as the project lets (AtOnce), each in a copy of its own (copies.go).
//
// The queue stops by itself when two tasks in a row fail or Claude says that none can go on. A
// used-up limit is waited out.
//
// Everything happens in autoStep: called when a turn ends, and for every chat by autoLoop, which
// also covers waiting, restarts of the server and turns that ended without a report. Locks: the
// project's chat first, then the task's conversation, never the other way.

// Auto is in the chat's meta: saved, and sent to the app. Never changed in place (events and
// summaries hold on to it): setAuto puts a changed copy.
type Auto struct {
	On     bool   `json:"on"`               // !Paused, for the app
	Paused bool   `json:"paused,omitempty"` // by the user, or by itself (Why)
	Why    string `json:"why,omitempty"`
	WhyAt  int64  `json:"why_at,omitempty"` // when it stopped by itself, unix ms: it may again, for the same reason
	Until  int64  `json:"until,omitempty"`  // no other task starts by itself till then (unix ms): a limit
	Spare  int    `json:"spare,omitempty"`  // with Until: it isn't used up, so much of it is left, in percent (spare.go)
	Cap    int    `json:"cap,omitempty"`    // with Spare: the user's ceiling for tasks is reached, in percent (pace.go)
	Pace   *Paced `json:"pace,omitempty"`   // the next one waits, for the limit to be used evenly (pace.go)
	Behind string `json:"behind,omitempty"` // the next one waits for this, which the chat left running in the background
	Fails  int    `json:"fails,omitempty"`  // tasks failed in a row
	Hold   *Hold  `json:"hold,omitempty"`   // the next one waits for the server's restart onto a new version (update.go)
	// How many tasks that change files go at once, 1 to maxTurns, each in a copy of the project
	// (copies.go). Serial: why they go one at a time in the project's folder itself all the same, "" where they don't (lookOneByOne). Always there: the app tells by it a server that can. Two: from before there was a number,
	// for apps from then.
	AtOnce int    `json:"at_once"`
	Two    bool   `json:"two"`
	Serial string `json:"serial,omitempty"`
	Few    *Few   `json:"few,omitempty"` // why fewer go than that, though others wait (lanes.go)
	// The tasks being done, each with a state of its own. Never null: the app tells by it a server
	// that does several at once.
	Jobs []Job  `json:"jobs"`
	Now  string `json:"now,omitempty"` // the first of them, for apps from before Jobs
}

// Job is a task being done. Except for Task and Until, it's for the server.
type Job struct {
	Task   string `json:"task"`
	Aside  bool   `json:"aside,omitempty"`  // it changes nothing: beside the queue (lanes.go)
	Lead   string `json:"lead,omitempty"`   // done in this one's session, whose job has the state of both (together.go)
	Until  int64  `json:"until,omitempty"`  // waiting till then (unix ms): a limit, or an error
	From   int64  `json:"from,omitempty"`   // when that was noted: by a clock far ahead it doesn't count (clock.go)
	Spare  bool   `json:"spare,omitempty"`  // paused by the app, with little left of the limit (spare.go)
	Ended  string `json:"ended,omitempty"`  // what of Codex's background commands ended in the pause: told when it goes on
	Own    bool   `json:"own,omitempty"`    // the user wants it to go on with what's left
	Sent   bool   `json:"sent,omitempty"`   // Claude has the task's text
	Report string `json:"report,omitempty"` // done | blocked | stop, said by Claude in this turn
	Said   string `json:"said,omitempty"`
	Before string `json:"before,omitempty"` // a "done" taken back by what was said after it (reported.go)
	Word   string `json:"word,omitempty"`   // the last thing said on it while it's being done: the message's item in the session
	Err    string `json:"err,omitempty"`    // the last turn ended with it
	Tries  int    `json:"tries,omitempty"`
	Nudges int    `json:"nudges,omitempty"` // in a row, with no work between them
	Asks   int    `json:"asks,omitempty"`   // nudges in all
	Cut    bool   `json:"cut,omitempty"`    // the server's stop came over it (noteCut), till the next message or a turn's end
	Checks int    `json:"checks,omitempty"` // times asked about what hangs in the background
	// In which copy of the project (copies.go; 0: in its folder), into which branch it's merged, and
	// its turn for that: "" | waits | now, asked for at MergeAt (unix ns).
	Copy    int    `json:"copy,omitempty"`
	Base    string `json:"base,omitempty"`
	Merge   string `json:"merge,omitempty"`
	MergeAt int64  `json:"merge_at,omitempty"`
	// It waits for a long command, and why its place isn't given to another: folder, copies, disk (keepsPlaceFor).
	Waits string `json:"waits,omitempty"`
	// Its turn is over and something it left in the background has run for long: another task may begin meanwhile (away).
	Away bool `json:"away,omitempty"`
	// The project's chat, or HQ, stops it (manage.go), and why.
	StopBy  string `json:"stop_by,omitempty"`
	StopWhy string `json:"stop_why,omitempty"`
}

// UnmarshalJSON also reads what was saved before Jobs, with the one task's state in Auto itself.
func (a *Auto) UnmarshalJSON(data []byte) error {
	type plain Auto
	if err := json.Unmarshal(data, (*plain)(a)); err != nil {
		return err
	}
	if a.AtOnce == 0 && a.Two {
		a.AtOnce = 2
	}
	a.AtOnce = a.atOnce()
	if a.Jobs == nil && a.Now != "" {
		var j Job
		if err := json.Unmarshal(data, &j); err != nil {
			return err
		}
		j.Task, a.Until = a.Now, 0
		a.Jobs = []Job{j}
	}
	return nil
}

// atOnce is how many tasks that change files may go at once, by the user's setting.
func (a Auto) atOnce() int { return min(max(a.AtOnce, 1), maxTurns) }

// job is the state of a task being done, false if it isn't.
func (a Auto) job(task string) (Job, bool) {
	i := a.at(task)
	if i < 0 {
		return Job{}, false
	}
	return a.Jobs[i], true
}

func (a Auto) at(task string) int {
	return slices.IndexFunc(a.Jobs, func(j Job) bool { return j.Task == task })
}

const (
	autoTries  = 3 // of a turn that ends with an error
	autoNudges = 3 // turns in a row that end with neither work nor a report; a restart's cut isn't one
	// All such turns of a task, with work in them too: else one that looks at the clock and ends its turn, over
	// and over, would use up the limit.
	autoAsks  = 20
	autoFails = 2 // tasks failed in a row
	// A wait longer than this (the week's limit) is told of, and doesn't keep the Mac awake.
	autoLongWait = 12 * time.Hour
)

var (
	autoRetry = 5 * time.Minute  // after an error
	autoQuiet = 20 * time.Second // nothing from Claude for this long: the turn is really over
)

// auto is the queue's state. Caller holds c.mu.
func (c *Chat) auto() Auto {
	if c.meta.Auto == nil {
		return Auto{On: true, AtOnce: 1, Jobs: []Job{}}
	}
	return *c.meta.Auto
}

// setAuto changes it. Caller holds c.mu.
func (c *Chat) setAuto(f func(*Auto)) {
	a := c.auto()
	a.Jobs = append([]Job{}, a.Jobs...)
	f(&a)
	a.settle()
	c.meta.Auto = &a
	c.notePauses()
	c.emitMeta()
	c.scheduleSave()
	go keepAwake()
}

// settle works out what's there for the app.
func (a *Auto) settle() {
	a.On, a.Now = !a.Paused, ""
	a.AtOnce = a.atOnce()
	a.Two = a.AtOnce > 1
	if a.Jobs == nil {
		a.Jobs = []Job{}
	}
	if len(a.Jobs) > 0 {
		a.Now = a.Jobs[0].Task
	}
}

// setJob changes the state of a task being done; nothing if it isn't. Caller holds c.mu.
func (c *Chat) setJob(task string, f func(*Job)) {
	c.setAuto(func(a *Auto) {
		if i := a.at(task); i >= 0 {
			j := &a.Jobs[i]
			was := j.Until
			if f(j); j.Until == 0 {
				j.From = 0
			} else if j.Until != was {
				j.From = time.Now().UnixMilli()
			}
		}
	})
}

// dropJob: the task isn't being done any more.
func (a *Auto) dropJob(task string) {
	a.Jobs = slices.DeleteFunc(a.Jobs, func(j Job) bool { return j.Task == task })
}

// switchAuto: POST /api/chats/:id/auto {on}: the project's whole queue. Off, the running tasks are
// finished first. {at_once}: how many that change files go at once; {two}: the same, from older apps.
func switchAuto(id string, body json.RawMessage) (int, any) {
	var in struct {
		On     bool  `json:"on"`
		AtOnce *int  `json:"at_once"`
		Two    *bool `json:"two"`
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	why := ""
	if in.Two != nil || in.AtOnce != nil {
		why = c.lookOneByOne()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if in.Two != nil && in.AtOnce == nil {
		n := 1
		if *in.Two {
			n = max(c.auto().atOnce(), 2)
		}
		in.AtOnce = &n
	}
	if in.AtOnce != nil {
		if err := c.setAtOnce(*in.AtOnce, why); err != nil {
			return 409, errBody(err.Error())
		}
		return 200, map[string]bool{"ok": true}
	}
	if on := !c.auto().Paused; on != in.On {
		c.tell(map[bool]string{true: newsLetGo, false: newsHeld}[in.On], Todo{}, "")
	}
	if in.On {
		c.unhold()
	} else {
		c.setAuto(func(a *Auto) { a.Paused, a.Why = true, "" })
		for _, j := range c.auto().Jobs {
			if j.Until > 0 { // between tries: over at once
				c.releaseTask(j.Task)
			}
		}
	}
	c.stepSoon()
	return 200, map[string]bool{"ok": true}
}

// releaseTask lets go of a running task, and of those done in its session: back to waiting, to go on from
// where they were. Caller holds c.mu.
func (c *Chat) releaseTask(id string) {
	for _, id := range c.together(id) {
		c.setAuto(func(a *Auto) { a.dropJob(id) })
		if i := c.todoAt(id); i >= 0 {
			t := &c.todos[i]
			t.Running = false
			c.endRun(t, "stopped", c.sessionOf(t))
		}
	}
	c.todosChanged()
}

// roomTurnEnded: a turn in a task's conversation ended, with an error or by Stop perhaps. No lock held.
func (c *Chat) roomTurnEnded(task, failed string, stopped bool) {
	c.answerTurnEnded(task, failed)
	c.talkTurnEnded(task, failed, stopped)
	eased := c.takeEased(task)
	c.mu.Lock()
	if !eased || !c.easedEnded(task, failed) {
		c.taskTurnEnded(task, failed, stopped)
	}
	c.mu.Unlock()
	c.autoStep()
}

// taskTurnEnded: caller holds c.mu.
func (c *Chat) taskTurnEnded(id, failed string, stopped bool) {
	j, ok := c.auto().lead(id)
	if !ok {
		return
	}
	id = j.Task
	model := ""
	if i := c.todoAt(id); i >= 0 {
		model = c.modelFor(c.todos[i])
	}
	engine := engineOf(model)
	switch {
	case noUseTrying(failed) != "" && j.Report != "" && j.Report != putAsideToMerge: // only the sentence after the report failed: what it reported holds
		if out := signedOutAgent(noUseTrying(failed)); out != "" {
			loginLost(out)
		}
	case noUseTrying(failed) != "":
		c.taskOver(j, "failed", noUseTrying(failed))
	case (stopped || j.StopBy != "") && (j.Report == "" || j.Report == putAsideToMerge): // it waits for Start now, or it would begin again at once
		for _, id := range c.together(id) {
			if i := c.todoAt(id); i >= 0 {
				c.todos[i].Auto = false
				c.todos[i].stopped(j.StopBy, j.StopWhy)
				stopRuns(id, cmp.Or(j.StopBy, "user"))
				if j.StopBy == "" {
					c.tell(newsStopped, c.todos[i], "")
				} else if j.StopBy != byChat {
					c.tell(newsStopped, c.todos[i], "from "+planningName+", the chat over all the projects: "+j.StopWhy)
				}
			}
		}
		c.releaseTask(id)
	case failed != "":
		wait, tries := autoRetry, j.Tries+1
		if until, hit := limitOf(model); hit {
			wait, tries = time.Until(until)+time.Minute, j.Tries
		} else if limitError.MatchString(failed) {
			wait = 30 * time.Minute
			tries = j.Tries // the reset isn't known: look again
		} else if engine == "codex" && tries == 1 {
			wait = min(wait, 30*time.Second) // its one-off errors, as "failed to load workspace requirements", are gone at once
		} else if tries == 1 && (strings.Contains(failed, "stopped unexpectedly") || strings.Contains(failed, "didn't answer and was ended")) {
			wait = min(wait, 30*time.Second) // its program fell; if it does again, there's more to it
		}
		log.Printf("chat %s: task: %s; waiting %s", c.meta.ID[:8], failed, wait.Round(time.Second))
		until := time.Now().Add(wait)
		c.tellWait(engine, until)
		c.setJob(id, func(j *Job) { j.Err, j.Tries, j.Until, j.Cut = failed, tries, until.UnixMilli(), false })
		c.emitTodos()
	case j.Err != "" || j.Tries > 0 || j.Cut || j.Spare:
		c.setJob(id, func(j *Job) { j.Err, j.Tries, j.Until, j.Cut, j.Spare = "", 0, 0, false, false })
		c.emitTodos()
	}
}

// tellWait tells the user of a long wait, once however many tasks run into it. Caller holds c.mu.
func (c *Chat) tellWait(engine string, t time.Time) {
	a, now := c.auto(), time.Now().UnixMilli()
	if time.Until(t) <= autoLongWait || a.Until > now || slices.ContainsFunc(a.Jobs, func(j Job) bool { return j.Until > now }) {
		return
	}
	who := agentName(engine)
	c.tell(newsLimit, Todo{}, who+"'s limit is used up until "+t.Format("Jan 2, 15:04")+". The tasks it does wait till then, and go on by themselves. The user has got a notification.")
	c.notifyTask("wait", Todo{}, who+"'s limit is used up until "+t.Format("Jan 2, 15:04")+". The tasks go on then.",
		fmt.Sprintf("Лимит %s исчерпан до %s. Потом задачи пойдут дальше.", who, ruMoment(t)))
}

// ruMoment: "24 декабря, 15:04".
func ruMoment(t time.Time) string {
	months := []string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"}
	return fmt.Sprintf("%d %s, %s", t.Day(), months[t.Month()-1], t.Format("15:04"))
}

var limitError = regexp.MustCompile(`(?i)(hit|reached) your .*limit|(usage|session|weekly) limit|(OpenCode Go|Antigravity) limit is used up`)

// limitHit: the subscription's limit is used up, or Claude runs on paid extra usage, which
// nobody agreed to for the night; until when.
func limitHit() (time.Time, bool) {
	var l struct {
		Status   string `json:"status"`
		ResetsAt int64  `json:"resetsAt"`
		Overage  bool   `json:"isUsingOverage"`
	}
	json.Unmarshal(currentLimits(), &l)
	until := time.Unix(l.ResetsAt, 0)
	return until, (l.Status == "rejected" || l.Overage) && until.After(time.Now())
}

// stepSoon has autoStep done beside; not again while one waits for its turn, which will see all there is.
func (c *Chat) stepSoon() {
	if c.stepDue.CompareAndSwap(false, true) {
		go c.autoStep()
	}
}

// autoStep does the next thing for each task being done, then starts what can start. With no chat's
// lock held.
func (c *Chat) autoStep() {
	if !serving.TryRLock() { // the server is stopping: after the start (update.go)
		c.stepDue.Store(false)
		return
	}
	defer serving.RUnlock()
	c.autoMu.Lock() // one at a time: it lets go of c.mu to send
	defer c.autoMu.Unlock()
	c.stepDue.Store(false) // what changes from here on needs another one
	c.mu.Lock()
	jobs := c.auto().Jobs
	c.mu.Unlock()
	for _, j := range jobs {
		c.stepJob(j.Task)
	}
	c.stepUndos()            // before the next one gets the turn
	for _, j := range jobs { // one of them may have given up its turn to merge just now
		if j.Merge == mergeWaits {
			c.stepJob(j.Task)
		}
	}
	for c.startNext() {
	}
}

// stepJob: what's next for a task being done.
func (c *Chat) stepJob(id string) {
	c.mu.Lock()
	locked := true
	unlock := func() {
		if locked {
			locked = false
			c.mu.Unlock()
		}
	}
	defer unlock()
	j, ok := c.auto().job(id)
	if !ok || j.Lead != "" || c.deleted || c.leaving || restarting.Load() || c.opening[id] {
		return
	}
	i := c.todoAt(id)
	if i < 0 {
		c.setAuto(func(a *Auto) { a.dropJob(id) })
		// The task is saved at once, its job and the news with the chat, a moment later: a job still here means the server
		// crashed in between, and nobody has been told.
		if at := slices.IndexFunc(c.doneTodos, func(t Todo) bool { return t.ID == id && !t.Cancelled }); at >= 0 {
			t := c.doneTodos[at]
			log.Printf("chat %s: task %s: done, and its report is told only now", c.meta.ID[:8], t.Key)
			c.tell(newsDone, t, t.Result)
			c.showOutcome(id)
		}
		return
	}
	now := c.withDoer(c.todos[i])
	r := getChat(now.Room)
	cut, idle, left := false, false, false
	line := holdsLine(now.Room)
	var hangs []BgTask // still running, and nothing heard of it for long
	if r == nil {      // none yet, or its file is gone
		j.Sent = false
	} else {
		r.mu.Lock()
		busy, bg, last := r.busy() || len(r.queued)+len(r.after) > 0, r.state.Background, r.lastUse
		cut = r.meta.Cut != nil
		if !r.meta.Started {
			j.Sent = false
		}
		r.mu.Unlock()
		if busy {
			c.setAway(j, false)
			c.easeSoon(j, r)
			return
		}
		idle, left = time.Since(last) >= autoQuiet, len(bg) > 0
		c.setAway(j, len(bg) > 0 && time.Since(last) >= bgAway && c.mayLeave(j))
		if j.Report == "" && j.Err == "" && j.Sent && !j.Spare { // broken off by the app, it goes on whatever runs beside it
			turn := j.Merge == mergeWaits && c.mergeReady(j) // whatever runs there still
			if time.Since(last) < autoQuiet && j.Merge != mergeWaits || len(bg) > 0 && !turn && !hanging(bg, last, j.Checks, line != "") {
				return // Claude goes on by itself when what runs in the background ends
			}
			hangs = bg
		}
		if j.Nudges > 0 && r.workedLast() {
			j.Nudges = 0
		}
	}
	if j.Report == putAsideToMerge {
		if c.inFolder() != nil {
			c.putAside(j)
			return
		}
		c.setJob(id, func(j *Job) { j.Report = "" }) // the folder is free meanwhile: in line, as with copies only
		j.Report = ""
	}
	if j.Report == "" && j.Err == "" && j.Sent && idle && len(hangs) == 0 && (!j.Cut || j.Waits != "") {
		if runs := longRuns(id); len(runs) > 0 {
			if c.expects(id) || j.Waits == "folder" { // there's news on its way; or nothing will change till then
				return
			}
			free := false
			if !needFiles(runs) { // git is slow: not under the lock
				unlock()
				free = c.leftFree(id)
				c.mu.Lock()
				locked = true
				again, on := c.auto().job(id)
				if !on || again != j && again.Away == j.Away {
					return
				}
			}
			if free {
				c.setJob(id, func(j *Job) { j.Report, j.Said, j.Waits = "wait", "", "" })
			} else if c.waitOnRuns(j) != "" {
				return
			}
			j, _ = c.auto().job(id)
		} else if j.Waits != "" && !c.expects(id) {
			c.setJob(id, func(j *Job) { j.Waits = "" })
		}
	}
	var short error // what a task reported as done hasn't merged
	if r != nil && j.Copy > 0 && (j.Report == "done" || j.Report == "" && j.Before != "" && j.Err == "" && j.Sent && j.Merge != mergeWaits) {
		w, _ := c.workplaceOf(id)
		was, _ := c.auto().job(id)
		unlock()
		short = leftOut(w)
		c.mu.Lock()
		locked = true
		if again, on := c.auto().job(id); !on || again != was { // something was said, or done, meanwhile
			return
		}
		r.mu.Lock()
		busy := r.busy() || len(r.queued) > 0
		r.mu.Unlock()
		if busy {
			return
		}
	}
	switch {
	case j.Report == "done" && short != nil: // it's asked to merge that, as one that ended its turn without a report
		log.Printf("chat %s: task %s: reported as done, and not all merged", c.meta.ID[:8], now.Key)
		c.setJob(id, func(j *Job) { j.takeBack() })
	case j.Report != "":
		if j.Report == "stop" { // the others of the session wait with the rest of the list
			ids := c.together(id)
			for _, o := range ids[1:] {
				c.setJob(o, func(j *Job) { j.Lead = "" })
				c.releaseTask(o)
			}
		}
		c.taskOver(j, map[string]string{"done": "done", "wait": "wait"}[j.Report], j.Said)
		if j.Report == "stop" {
			c.autoStop(now.by() + " stopped the tasks: " + j.Said)
		}
	case j.Until > time.Now().UnixMilli() && j.Err == agLimitText && agRoom(now.Model): // a better plan, say: no need to wait for the old one's reset
		c.setJob(id, func(j *Job) { j.Until = 0 })
	case j.Until > time.Now().UnixMilli() && j.Spare && (j.Own || lowOf(now.Model) == nil): // it's back already, or the user has said so
		c.setJob(id, func(j *Job) { j.Until = 0 })
		c.emitTodos()
		c.stepSoon()
	case j.Until > time.Now().UnixMilli():
		if !(j.Spare && left) && c.givesWay(j) { // its command in the background is let end // it's taken up again when its limit is back
			log.Printf("chat %s: task %s waits for its limit, another engine's goes first", c.meta.ID[:8], now.Key)
			c.releaseTask(id)
		}
	case j.Tries > autoTries:
		c.taskOver(j, "failed", j.Err)
	case c.holdsForSpare(j, now):
	case !j.Sent:
		unlock()
		c.startTask(id)
	case j.Merge == mergeWaits && j.Err == "":
		if !c.mergeFree(id) {
			return
		}
		w, _ := c.workplaceOf(id)
		c.setJob(id, func(j *Job) { j.Merge = mergeNow })
		c.todosChanged()
		unlock()
		still := ""
		if len(hangs) > 0 {
			still = "\nSomething of yours still runs in the background. Nobody else can merge while you have the turn, so don't wait for it if you can do without: stop it if it isn't needed."
		}
		c.tellRoom(r, id, messageIn{Text: "It's your turn to merge.", From: fromTasks, note: "<hegemon-note>\nThis message is from the app. " + mergeText(w) + still + "\n</hegemon-note>"})
	case j.Err == "" && (!j.Cut || !cut) && c.expects(id): // an answer from another chat, in minutes: it keeps its place
	case len(hangs) > 0:
		c.setJob(id, func(j *Job) { j.Checks++ })
		unlock()
		c.tellRoom(r, id, messageIn{Text: "How is it going in the background?", From: fromTasks, note: hangNote(hangs, line)})
	case j.Err == "" && !j.Cut && len(now.permits(permitOpen)) > 0 && (j.Nudges > 0 || j.Asks >= autoNudges): // the user is asked without its words
		c.taskOver(j, "", "")
	case j.Err == "" && !j.Cut && (j.Nudges >= autoNudges || j.Asks >= autoAsks) && j.Before != "": // it was done before that
		if short != nil {
			c.opens(id) // nobody writes in its conversation: its branch is taken from it
			unlock()
			c.endsShort(j, j.Before)
		} else {
			c.taskOver(j, "done", j.Before)
		}
	case j.Err == "" && !j.Cut && (j.Nudges >= autoNudges || j.Asks >= autoAsks):
		c.taskOver(j, "failed", now.by()+" stopped several times without saying whether the task is done. Nothing is lost: tap Continue in the task, and it goes on from where it stopped.")
	default:
		nudges, asks := j.Nudges, j.Asks
		if j.Err == "" && !j.Cut && !j.Spare {
			nudges, asks = nudges+1, asks+1
		}
		c.setJob(id, func(j *Job) {
			j.Nudges, j.Asks, j.Err, j.Until, j.Cut, j.Spare, j.Ended = nudges, asks, "", 0, false, false, ""
		})
		if j.Until > 0 || j.Spare {
			c.emitTodos()
		}
		var w *workplace
		if p, ok := c.workplaceOf(id); ok {
			w = &p
		}
		more, own := strings.TrimSpace(c.togetherNote(id, 2000)+after(permitNudge(now))), c.ownRules()
		if short != nil && w != nil {
			more = strings.TrimSpace(fmt.Sprintf(leftOutNote, w.Base, short) + after(more))
		}
		if j.Spare {
			more = strings.TrimSpace(spareNote + after(j.Ended) + after(more))
		}
		unlock()
		c.tellRoom(r, id, messageIn{Text: "Go on with the task.", From: fromTasks, note: autoNudge(now, w, j.Merge, more, own), rules: rulesFor(now, w, own)})
	}
}

// workedLast: whether anything was done since the last message in it: a step logged, a command, an edit.
// No lock held.
func (c *Chat) workedLast() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for it := range c.backward() {
		switch it.Kind {
		case "user":
			return false
		case "tool":
			return true
		}
	}
	return false
}

// startNext starts a task, if one may start now; true if it's to be called again: there may be room for another.
func (c *Chat) startNext() bool {
	c.mu.Lock()
	some := !c.isRoom() && !c.deleted && c.nextTask() >= 0
	c.mu.Unlock()
	known := true
	if some {
		c.lookOneByOne()
		known = loadKnown(time.Now())
	}
	hold := holdTasks() // the server is about to go over to a new version; not for what the user asked for
	c.mu.Lock()
	if c.deleted || c.isRoom() || restarting.Load() || c.clearing > 0 {
		c.mu.Unlock()
		return false
	}
	if !some && c.nextTask() >= 0 { // it came just now: where it's to work hasn't been looked at
		c.mu.Unlock()
		return true
	}
	if time.Now().Before(c.placeAgain) {
		c.mu.Unlock()
		return false
	}
	id, held, busy, unknown := "", (*Hold)(nil), "", false
	for _, aside := range []bool{true, false} {
		if id = c.startable(aside); id != "" && hold != nil && !c.pressing(c.todos[c.todoAt(id)]) {
			id, held = "", hold
		}
		if t := c.todoAt(id); id != "" && !c.todos[t].begun() && !c.pressing(c.todos[t]) { // load.go
			if !known { // it's being looked at, and then this is asked again
				id, unknown = "", true
			} else if tooBusy(id, time.Now()) {
				id, busy = "", id
			}
		}
		if id != "" {
			held, busy = nil, ""
			break
		}
	}
	if was := c.auto().Hold; !held.same(was) {
		if was == nil {
			log.Printf("update: the tasks of %s wait for the restart until %s at most", c.name(), time.UnixMilli(held.Until).Format("15:04:05"))
		}
		c.setAuto(func(a *Auto) { a.Hold = held })
	}
	if busy != c.tooBusy && !unknown {
		if busy != "" {
			log.Printf("load: the computer is overloaded, a task of %s waits, ten minutes at most", c.name())
		}
		c.tooBusy = busy
		c.emitTodos()
	}
	if id == "" { // else it's asked again right after
		if s := c.paceMark(); s != c.paceShown {
			c.paceShown = s
			c.emitTodos()
		}
		if c.auto().Pace != nil && !slices.ContainsFunc(c.todos, func(t Todo) bool { return !t.Running && t.Skipped == "" && t.Auto && c.pacedTask(t) != nil }) {
			c.setAuto(func(a *Auto) { a.Until, a.Pace = 0, nil }) // the last of those that waited is gone, or was started
		}
		if few := c.few(); !few.same(c.auto().Few) {
			c.setAuto(func(a *Auto) { a.Few = few })
		}
	}
	c.mu.Unlock()
	if id == "" {
		return false
	}
	p, err := c.findPlace(id)
	if err != nil {
		c.noPlaceFor(id, err)
		return false
	}
	c.mu.Lock() // meanwhile the user may have held the list, or changed, moved or cancelled this one
	if c.deleted || restarting.Load() || c.clearing > 0 {
		c.mu.Unlock()
		return false
	}
	if c.startable(true) != id && c.startable(false) != id || !c.takesTurn(c.todos[c.todoAt(id)]) { // the turn last: another project may have been quicker (pace.go)
		c.mu.Unlock()
		return true
	}
	c.beginTask(id, p)
	return true
}

// startable is the next task, aside or in the queue, if it may start now, else "". Caller holds c.mu.
func (c *Chat) startable(aside bool) string {
	next, limited := c.nextIn(aside), false
	if next >= 0 && !c.pressing(c.todos[next]) { // past those whose engine is at its limit
		if i := c.pick(aside, c.canRun); i >= 0 {
			next = i
		} else {
			limited = true
		}
	}
	if !aside && (next < 0 && c.copies() || next >= 0 && c.inCopy(c.todos[next])) { // in a copy: what goes on in the project's folder doesn't matter to it
		if c.auto().Behind != "" {
			c.setAuto(func(a *Auto) { a.Behind = "" })
		}
	} else if !aside {
		if next >= 0 && c.inFolder() != nil {
			return "" // the folder is taken, for one no copy could be made for
		}
		// After the chat's own turn: Claude may be about to add to the task, or finishing something in
		// the folder. One that waits for the user's answer holds nothing up.
		if c.busy() && c.state.Status != "waiting" && c.compacting == nil || len(c.queued) > 0 {
			return ""
		}
		behind := ""
		if next >= 0 && !c.pressing(c.todos[next]) {
			// The turn is over, the work may not be: a build in this folder, an agent at the files.
			behind = c.worksOn()
			if was := c.auto().Behind; behind == "" && was != "" && time.Since(c.lastUse) < autoQuiet {
				behind = was // it has just ended: Claude is about to go on with what came of it
			}
		}
		if behind != c.auto().Behind {
			c.setAuto(func(a *Auto) { a.Behind = behind })
		}
		if behind != "" {
			return ""
		}
	}
	if next < 0 {
		return ""
	}
	t, a := c.todos[next], c.auto()
	if !c.pressing(t) { // the user isn't here: paid extra usage isn't for that either
		if a.Fails >= autoFails {
			c.autoStop("two tasks in a row failed")
			return ""
		}
		if limited {
			model := c.modelFor(t)
			if until, hit := limitOf(model); hit {
				if until = until.Add(time.Minute); until.UnixMilli() != a.Until || a.Spare > 0 || a.Pace != nil {
					c.tellWait(engineOf(model), until)
					c.setAuto(func(a *Auto) { a.Until, a.Spare, a.Cap, a.Pace = until.UnixMilli(), 0, 0, nil })
				}
			} else if low := lowOf(model); low != nil && (!low.Stale || a.Until <= time.Now().UnixMilli()) {
				if until := low.again().UnixMilli(); until != a.Until || low.Left != a.Spare || low.Cap != a.Cap || a.Pace != nil {
					if !low.Stale {
						c.tellSpare(model, low)
					}
					c.setAuto(func(a *Auto) { a.Until, a.Spare, a.Cap, a.Pace = until, low.Left, low.Cap, nil })
				}
			} else if p := c.pacedTask(t); p != nil {
				if p.Turn {
					c.waitsTurn(model)
				}
				if !p.same(a.Pace) || a.Until != p.Until {
					c.setAuto(func(a *Auto) { a.Until, a.Spare, a.Cap, a.Pace = p.Until, 0, 0, p })
				}
			}
			return ""
		}
		if a.Until > 0 || a.Pace != nil {
			c.setAuto(func(a *Auto) { a.Until, a.Spare, a.Cap, a.Pace = 0, 0, 0, nil })
		}
	}
	return t.ID
}

// startTask sends the task to its conversation; it's the one being done from here on. Also again,
// when the first time didn't go through. With no chat's lock held.
func (c *Chat) startTask(id string) {
	p, err := c.findPlace(id)
	if err != nil {
		c.noPlaceFor(id, err)
		return
	}
	c.mu.Lock()
	c.beginTask(id, p)
}

// findPlace is where the task is to begin, once what git still has to do after others is done. No lock held but c.autoMu.
func (c *Chat) findPlace(id string) (taskPlace, error) {
	c.gitOver()
	return c.placeFor(id)
}

// beginTask: caller holds c.mu, and it's let go here.
func (c *Chat) beginTask(id string, p taskPlace) {
	i := c.todoAt(id)
	if _, on := c.auto().job(id); i >= 0 && !on && !p.fits(c, c.todos[i]) { // changed while a place was looked for: the next step looks anew
		c.mu.Unlock()
		return
	}
	c.placeTries = 0
	if i < 0 {
		c.mu.Unlock()
		return
	}
	r := c.roomFor(&c.todos[i])
	t := &c.todos[i]
	byUser := t.usersWord()
	t.Tries++
	t.Running, t.Go, t.Lost, t.Place = true, false, nil, nil
	if t.Follows && !t.Ready { // started before the one it was to continue: on its own
		t.Follows, t.After = false, ""
	}
	c.unblock(i)
	c.bindNext(i)
	c.saveTasks() // gives it its key, if it has none: its branch is named so
	aside := t.aside()
	r.mu.Lock()
	back := t.Sent && r.meta.Started
	handed := t.Sent && !back && r.meta.Handoff != "" // begun by another agent, whose conversation it gets
	opened := r.meta.ReadOnly && !aside
	r.meta.Task = id
	r.mu.Unlock()
	job, on := c.auto().job(id)
	merges := !on && t.MergeAt > 0 && !t.answered() && !t.Changed
	if !on {
		job = Job{Task: id, Aside: aside, Own: byUser && lowOf(c.modelFor(*t)) != nil}
		if c.inCopy(*t) && !aside {
			job.Copy, job.Base = p.copy, p.base
			if merges {
				job.Merge, job.MergeAt = mergeWaits, t.MergeAt
				if c.mergeFree(id) {
					job.Merge = mergeNow
				}
			}
		}
		t.MergeAt, t.Holds = 0, 0
		if t.NoCopy != "" { // told, and next time a copy is tried again
			t.event(evJoined, "Works in the project's folder itself, since a copy couldn't be made: "+t.NoCopy)
			t.NoCopy = ""
		}
		c.endRun(t, "stopped", "") // cut off
		t.runStart(p.repos)        // none for one aside: what's committed meanwhile is another's
		t.event(evStarted, engineOf(c.modelFor(*t)))
		switch {
		case len(t.Runs) > 1: // what the user said was told as they said it (tellAnswer)
			c.tell(newsGoesOn, *t, "")
		default:
			c.tell(newsStarted, *t, "")
		}
	}
	r.mu.Lock()
	t.Session = &TaskSession{ID: r.session()}
	r.mu.Unlock()
	now := c.withDoer(*t)
	c.setAuto(func(a *Auto) {
		if a.at(id) < 0 {
			a.Jobs = append(a.Jobs, job)
		}
		j := &a.Jobs[a.at(id)]
		j.Sent, j.Err, j.Until, j.Report, j.Said, j.Cut, j.Waits, j.Away, j.Spare = false, "", 0, "", "", false, "", false, false
	})
	if !on {
		c.rejoin(job)
		now = c.withDoer(c.todos[c.todoAt(id)])
	}
	most, more := 1<<16, ""
	if back {
		most = 2000
	}
	if more = c.togetherNote(id, most); more == "" && !back {
		more = c.offer(now)
	}
	if s := c.undoneBefore(now); s != "" {
		more = strings.TrimSpace(more + "\n\n" + s)
	}
	own := c.ownRules()
	c.opens(id) // nobody writes in its conversation until it's where it should be
	c.todosChanged()
	c.mu.Unlock()
	ready := false
	defer func() {
		if !ready {
			c.opened(id)
		}
	}()

	w, err := c.openPlace(r, now, job)
	if err != nil {
		w, job, err = c.otherPlace(r, now, job, err)
	}
	if err != nil {
		log.Printf("chat %s: task %s: no place to work: %v", c.meta.ID[:8], now.Key, err)
		c.noPlace(id, job, err)
		return
	}
	x, err := readTodoExtra(id)
	if err != nil {
		c.sendFailed(id, 500, errBody("Couldn't read what's attached to the task: "+err.Error()))
		return
	}
	in, err := now.withAnswer(now.message(x), back)
	if err != nil {
		c.sendFailed(id, 500, errBody("Couldn't read what's attached to the task: "+err.Error()))
		return
	}
	in.paths = lend(r.meta.ID, in.ClientID, in.paths)
	if !strings.HasPrefix(in.Text, "/") { // nothing may go before a command
		in.note, in.rules = autoNote(now, back, handed, opened, w, more, own), rulesFor(now, w, own)
		r.mu.Lock()
		said := permitNote(now, r.projectDir())
		r.mu.Unlock()
		if said != "" {
			in.note += "\n\n<hegemon-note>\nThis is from the app. " + said + "\n</hegemon-note>"
		}
		if job.Merge == mergeNow && w != nil {
			in.note += "\n\n<hegemon-note>\nIt's this task's turn to merge, and nobody else can meanwhile. " + mergeText(*w) + "\n</hegemon-note>"
		} else if job.Merge == mergeWaits && w != nil { // another has asked for it this very moment
			in.note += "\n\n<hegemon-note>\nAnother task is merging just now, and yours is next: end your turn, without a report. A message comes when it's your turn.\n</hegemon-note>"
		}
		if merges && back {
			in = messageIn{Text: "It's your turn to merge.", ClientID: in.ClientID, From: fromTasks, note: in.note, rules: in.rules}
		}
	}
	got, any := takeNews(id) // what it waited for, or what came while it lay
	if any {
		if back && !now.answered() && !now.Changed {
			in.Text, in.From = got.text, got.from
			in.note = strings.TrimSpace(in.note + "\n\n" + got.note)
		} else if !strings.HasPrefix(in.Text, "/") {
			in.note = strings.TrimSpace(in.note + "\n\n" + strings.Replace(got.note, "\n</hegemon-note>", "\n\nWhat they wrote:\n"+got.text+"\n</hegemon-note>", 1))
		} else {
			any = false
		}
	}
	if c.gone(id) { // cancelled while it was being got ready
		return
	}
	ready = true
	r.whenUp(c, func(err error) {
		defer c.opened(id)
		if !c.agentCame(id, err) {
			return
		}
		r.cxAllow(now)
		if status, resp := r.sayFirst(in); status != 200 {
			c.sendFailed(id, status, resp)
			return
		}
		if any {
			got.told()
			c.heard(id, got)
		}
		r.mu.Lock()
		session := r.session() // Codex gives a new one its name only now
		r.mu.Unlock()
		c.mu.Lock()
		defer c.mu.Unlock()
		c.setJob(id, func(j *Job) { j.Sent = true })
		if i := c.todoAt(id); i >= 0 {
			c.todos[i].Session = &TaskSession{ID: session}
			c.todos[i].Sent = true
			if now.answered() && c.todos[i].AnswerID == now.AnswerID && c.todos[i].Answer == now.Answer {
				c.todos[i].noAnswer()
				c.todos[i].Asked = ""
			}
			untold := now.Changed && in.note == "" // a command, which no note goes with
			c.todos[i].Changed = untold || c.todos[i].Text != now.Text || c.todos[i].Pictures+len(c.todos[i].Files) != now.Pictures+len(now.Files)
			delete(c.opening, id) // or a change that comes right now would find nobody to pass it on
			c.tellChanged(id)     // while it was being got ready
			c.todosChanged()
		}
	})
}

// opens: the task's conversation is being got ready, or its place given up, till opened. Caller holds c.mu.
func (c *Chat) opens(id string) {
	if c.opening == nil {
		c.opening = map[string]bool{}
	}
	c.opening[id] = true
}

// opened: the task's conversation is ready, or it came to nothing. No lock held.
func (c *Chat) opened(id string) {
	c.mu.Lock()
	delete(c.opening, id)
	c.mu.Unlock()
}

// gone: the task isn't being done any more. No lock held.
func (c *Chat) gone(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, on := c.auto().job(id)
	return !on || c.deleted
}

// agentCame: the start of the task's agent is over (whenUp), and it's to be written to. Under autoMu, no other lock.
func (c *Chat) agentCame(id string, err error) bool {
	switch {
	case c.gone(id):
	case err == nil:
		return true
	case err == errCalledOff: // Stop
		c.mu.Lock()
		c.taskTurnEnded(id, "", true)
		c.mu.Unlock()
	case err == errLetGo: // moved, say: it's taken up again with the next step
	default:
		c.sendFailed(id, 500, errBody(err.Error()))
	}
	return false
}

// tellRoom gives a task under way a message of the queue's, once its agent is up. Under autoMu, no other lock.
func (c *Chat) tellRoom(r *Chat, id string, in messageIn) {
	r.whenUp(c, func(err error) {
		if !c.agentCame(id, err) {
			return
		}
		if status, resp := r.sayFirst(in); status != 200 {
			c.sendFailed(id, status, resp)
		}
	})
}

// noPlace: no copy could be made ready for the task. Tried once more in some minutes; then it's done in the project's folder
// itself, as where there's no git, so that the queue goes on. Not where git hangs: it would there too, and the task says so. No lock held.
func (c *Chat) noPlace(id string, j Job, why error) {
	c.mu.Lock()
	now, _ := c.auto().job(id)
	i := c.todoAt(id)
	if i < 0 || j.Copy == 0 || errors.Is(why, errGitLate) || now.Tries == 0 && c.todos[i].branch() != j.Base {
		c.mu.Unlock()
		c.sendFailed(id, 500, errBody("Couldn't get a copy of the project ready: "+why.Error()))
		return
	}
	defer c.mu.Unlock()
	for _, id := range c.together(id) {
		c.setAuto(func(a *Auto) { a.dropJob(id) })
		t := &c.todos[c.todoAt(id)]
		t.Running = false
		c.endRun(t, "stopped", c.sessionOf(t))
	}
	c.todos[i].NoCopy = clip(oneLine(why.Error()), 300)
	c.todosChanged()
}

// sendFailed: counted as a turn that failed, so it isn't tried forever.
func (c *Chat) sendFailed(id string, status int, resp any) {
	why := fmt.Sprint(status)
	if e, ok := resp.(map[string]string); ok {
		why = e["error"]
	}
	c.mu.Lock()
	c.taskTurnEnded(id, why, false)
	c.mu.Unlock()
}

// autoStop holds the queue, with nobody there to see it. Caller holds c.mu.
func (c *Chat) autoStop(why string) {
	log.Printf("chat %s: tasks stopped: %s", c.meta.ID[:8], why)
	c.setAuto(func(a *Auto) { a.Paused, a.Why, a.WhyAt, a.Fails = true, why, time.Now().UnixMilli(), 0 })
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "The tasks stopped: " + why})
	c.tell(newsHalted, Todo{}, clip(why, 600))
	c.notifyTask("stop", Todo{}, why, russian(why))
}

// taskOver: a running task is over: done (to the finished ones), blocked ("") or failed (it
// stays, with why). Caller holds c.mu.
func (c *Chat) taskOver(j Job, how, text string) {
	if how == "failed" {
		c.endTogether(j.Task, text)
	}
	i, stop := c.todoAt(j.Task), j.Report == "stop"
	if how == "" && !stop {
		c.gatherPermits(j.Task)
	}
	out := "" // the agent that has to be signed in to first: not the task's failure, and all of them run into it
	if how == "failed" {
		out = signedOutAgent(text)
	}
	alone := len(c.together(j.Task)) < 2 // else its session goes on with the others
	c.setAuto(func(a *Auto) {
		a.dropJob(j.Task)
		if how != "failed" {
			a.Fails = 0
		} else if out == "" && !slices.Contains([]string{goNoModel, goNoPlan}, text) { // these say nothing of the others
			a.Fails++
		}
	})
	if i < 0 {
		return
	}
	asks := how == "" && !stop
	if asks {
		if asks = len(c.todos[i].permits(permitOpen)) > 0; asks {
			text = permitReport(c.todos[i], text)
		}
	}
	t := c.todos[i]
	w := j.place(c.mainDir(), t.branch())
	if (how == "" || how == "wait") && !stop && t.Group != "" { // asked, it goes on by itself, on a branch of its own
		c.todos[i].Group = ""
		if j.Copy > 0 && alone {
			c.later(func() { keepBranch(w, t.Key) })
		}
	}
	log.Printf("chat %s: task %s: %s", c.meta.ID[:8], t.Key, map[bool]string{true: "needs the user", false: how}[how == ""])
	if how == "done" {
		mute := len(neededBy(t.ID)) > 0
		c.tell(newsDone, t, text)
		c.finishTask(t.ID, text)
		if j.Copy > 0 && alone {
			c.later(func() { tidyCopy(w) })
		}
		if !mute { // one word at the end of the whole matter, from where it began
			c.notifyTask("done", t, text, text)
		}
	} else if how == "wait" {
		c.parkTask(i)
		go stepLinks()
		if !c.goesOnIn(t.Room) {
			closeRoom(t.Room)
		}
		return
	} else if l, ok := relayTo(t.ID); ok && how == "" && !stop && !asks { // a step to allow is the user's alone
		c.relayTask(i, text, l)
	} else {
		mute := how == "failed" && len(neededBy(t.ID)) > 0 // the one it's done for hears of it, and tells the user if need be
		told := text
		if asks {
			told += permitNews
		}
		if out == "" {
			c.tell(map[bool]string{true: newsFailed, false: newsAsks}[how == "failed"], t, told)
		}
		c.blockTask(i, text, how == "failed")
		c.todosChanged()
		if out != "" {
			loginLost(out)
		} else if !stop && !mute { // that has a push of its own
			ru := text
			if how == "failed" {
				ru = russian(text)
			}
			c.notifyTask("blocked", t, text, ru)
		}
	}
	c.showOutcome(t.ID)
	go stepLinks()
	if alone && !c.goesOnIn(t.Room) {
		closeRoom(t.Room)
	}
}

// name is what a task is called: its title, or its text.
func (t Todo) name() string {
	switch {
	case t.Title != "":
		return t.Title
	case t.Text != "":
		return clip(oneLine(t.Text), 60)
	}
	return "A task without text"
}

// nameRu is name for a phone in Russian.
func (t Todo) nameRu() string {
	if t.Title == "" && t.Text == "" {
		return russian(t.name())
	}
	return t.name()
}

// blockedWords is what a report that asks the user has to say (the user, Dec 25: "the agent asks me something, and I don't
// understand… I'm not in the context"; Dec 27: from each question it has to be clear what happened, what's needed from them, and what
// follows). The server checks it (brief.go).
const blockedWords = briefWords

const autoRules = `This session does one of the user's tasks. They're done one after another by themselves, each in a session of its own, while the user is busy with something else or asleep; then they come and read what came of it. The aim is that as much as possible gets done. Nobody answers questions here while you work.
{permits}
- Decide ordinary things yourself, the way the project's notes and code suggest, and name what you assumed in the report. No questions and no quick replies in your messages.
- Log the main steps as you take them, a few per task, a short line each, in the user's language: hegemon task step "<what is done or found>"
- A clear bug or a clearly needed piece of work you come across that isn't part of this task: don't ask whether to fix it and don't do it here, add it to the list (it's done in its turn, by a session that knows only this text; after add, --read-only if it only looks into something and changes no files), unless it's there already (hegemon task list). What the user might not want: only mention it in the report.
hegemon task add ` + titleArg + ` <<'EOF'
<the task, with what's needed to know; the user's own words as a quote, each line with "> " before it>
EOF
- The task is blocked if it can't be finished without the user: it needs a purchase or anything paid, a password or access you don't have, something irreversible or public that the task doesn't ask for by itself, or a choice where a wrong guess would waste the whole work. Then first finish everything that doesn't depend on their answer. The user's standing rules hold as always.
{links}
- A blocked task doesn't hold up the others: the next one starts in this folder right after your report. So commit what is finished and works as usual; put unfinished work on a branch of its own (named after the task), and go back to the branch you started on, with the project working. Without git, put the unfinished files in a separate folder next to the originals, and restore the originals. Log as a step where it is. The user may ask you something before they decide, and you answer that here; once they have decided, you go on in this same session.
- Uncommitted changes that aren't yours stay as they are. Commit your work by itself, apart from other tasks, if the project is in git.
- ` + checkTask + `
- Wait for your background commands; they wake you when they end.
{long}
- Then save to the project's notes what a later session needs and isn't there yet: the next task knows nothing of this one.
- ` + cleanTask + `
- Last, exactly one of these, in the user's language. They read it in the app, often on a phone, and in a notification: the first sentence says the main thing. ` + listPrompt + `

hegemon task done <<'EOF'
<what changed, what you assumed, what you couldn't check, if anything>
EOF

hegemon task blocked <<'EOF'
` + blockedWords + `
EOF
(The names of the parts stay in English, what's in them is in the user's language. What is done already, and where the rest of the work is, goes into a step instead. If something is missing it isn't taken, and you're told what.)

Only if no other task could go on here either (the project is broken and you can't put it back into a working state), instead of these: hegemon task stop, with why on standard input in the same way. It stops the whole list.

Then end your turn.`

// autoNote goes with a task. back: into the session where it was worked on before; handed: into a new one that takes
// over from another agent, with its conversation; opened: that session
// couldn't write to the project until now; w: the copy it works in, or nil; more: the other tasks it does or
// may take along (together.go);
// own: the project's rules.
func autoNote(t Todo, back, handed, opened bool, w *workplace, more string, own projectRules) string {
	s := keyNote(t) + "The user put this task aside on " + time.UnixMilli(t.Created).Format("Jan 2, 15:04") + "; the project may have changed since then."
	if t.answered() && t.AnswerBy != "" { // the cases below are for the user's word
		if back {
			s = "The message below, about the task " + t.Key
		} else {
			s += " It was begun before. The last part of the message below, after the task's text,"
		}
		s += " is from another agent, " + t.AnswerBy + ": its answer to what you asked, or what it has to say to how it went. " + notUser + " Go on from where it stopped."
	}
	switch {
	case t.AnswerBy != "" && t.answered():
	case t.Reopened && t.answered() && back && t.Talked:
		s = "You finished the task " + t.Key + ", and have just talked with the user about it here. They want more done, as you said: the message below is their words again. Do it now."
	case t.Reopened && t.answered() && back:
		s = "You finished this task (" + t.Key + ") in this session, and the user has something to add: the message below."
	case t.answered() && back && t.Talked:
		s = "You have just talked with the user here about the task " + t.Key + ", and as you said, they have decided: the message below is their words again. Go on with it from where it stopped."
	case t.answered() && back:
		s = "The message below is the user's answer to what you asked here about the task " + t.Key
		if t.Asked != "" {
			s += fmt.Sprintf(" (%q)", clip(oneLine(theQuestion(t.Asked)), 600))
		}
		s += ". Go on with it from where it stopped."
	case back:
		s = "The task " + t.Key + " of this session was stopped and is taken up again now. Go on from where it stopped."
		switch t.lastHow() {
		case "waiting":
			s = "The task " + t.Key + " of this session was put aside to wait, and goes on now."
		case putAsideToMerge:
			s = "You had finished the task " + t.Key + " in this session, and it was put aside until the one that worked in the project's folder itself ended. Now it has: bring your work in."
		}
	case handed && t.Reopened && t.answered():
		s = "The task " + t.Key + " was finished by another agent, whose conversation is above, and the user has something to add: the last part of the message below, after the task's text. Do that; the rest is done."
	case handed && t.answered():
		s = "The task " + t.Key + " was begun by another agent, whose conversation is above; you take it over. Go on from where it stopped. The message below is the task as the user gave it"
		if t.Asked != "" {
			s += fmt.Sprintf(", and after it their answer to what was asked (%q).", clip(oneLine(theQuestion(t.Asked)), 600))
		} else {
			s += ", and after it what they add."
		}
	case handed:
		s = "The task " + t.Key + " was begun by another agent, whose conversation is above; you take it over. Go on from where it stopped, don't begin anew: its commits, its files and the steps it logged stay (hegemon task show " + t.Key + "). The message below is the task as the user gave it, whole."
	case t.Follows && t.Ready:
		s += " It continues the work of this session."
	case t.answered() && t.Asked != "":
		s += fmt.Sprintf(" It was tried before and stopped with this: %q. The last part of the message below is the user's answer to that.", clip(oneLine(theQuestion(t.Asked)), 600))
	}
	if t.Sent {
		s += t.stoppedNote()
	}
	s += t.restoredNote() + t.undoNote()
	if back && t.Changed {
		if t.answered() {
			s += " The user has also changed the task's text since you got it. It's now, whole:\n\n" + t.Text + "\n\n"
		} else {
			s += " The user has changed the task's text since you got it: the message below is the new one, whole."
		}
	}
	if w := t.AnswerWith.words(); w != "" && (!back || t.Changed) && t.Pictures+len(t.Files)+t.Secrets > 0 {
		s += " With the answer came: " + w + ". They are the last ones attached to the message below; those before them belong to the task's text."
	}
	if opened {
		s += " Until now this session could change nothing in the project's folder; for this task it can."
	}
	if w != nil && w.Dir != "" {
		s += "\n\n" + w.note()
		if back || handed {
			s += " Meanwhile " + w.Base + " may have moved on (git log), and this may not be the folder you worked in before: use the paths given here."
		}
	} else if w != nil && w.Resumed {
		s += "\n\nYou work in the project's folder itself now, not in a copy: " + w.Main + ". Your earlier work on this task is on the branch " + w.Branch + ": bring it in from there (a commit \"" + wipSubject + "\" at its end is what wasn't committed; don't keep it as it is), and delete the branch once everything of it is in."
	} else if (back || handed) && t.ReadOnly {
		s += " Meanwhile the project may have changed: look again before you rely on what you remember."
	} else if back || handed {
		s += " Meanwhile other tasks may have been done in this folder: look at what changed (git log, git status) before you rely on what you remember, take up your unfinished work from where you put it, and merge."
	}
	if t.Brief != "" {
		s += "\n\nWhat it needs from the previous session, written by Claude there:\n" + t.Brief
	}
	return "<hegemon-note>\n" + s + after(matterNote(t)) + "\n\n" + rulesFor(t, w, own) + after(more) + "\n</hegemon-note>"
}

// after puts a part at the end, if there's one.
func after(s string) string {
	if s == "" {
		return ""
	}
	return "\n\n" + s
}

// lastHow is how the last go at it ended.
func (t Todo) lastHow() string {
	for _, r := range slices.Backward(t.Runs) {
		if r.Ended > 0 {
			return r.How
		}
	}
	return ""
}

// userNote goes with what the user writes into a task's conversation while Claude is at it.
const userNote = `<hegemon-note>
The user writes this while you work on the task: take it into account and go on. If they ask something, answer that first, in one message of its own, short and plain: they read it on the task's page. The task still ends with ` + "`hegemon task done`" + ` or ` + "`hegemon task blocked`" + `.
</hegemon-note>`

// agentNote is userNote for what another agent says to it.
func agentNote(by string, t Todo) string {
	s := "This message is from another agent, " + by + ". " + notUser
	if a := agreedOf(t); a != "" {
		s += " What the user has agreed to for the whole matter: “" + a + "”, and nothing else."
	}
	return "<hegemon-note>\n" + s + "\nTake it into account and go on. The task still ends with `hegemon task done` or `hegemon task blocked`.\n</hegemon-note>"
}

// autoNudge names the task again: one short enough to be done in a word was taken for talk, and
// "the task" for something Claude had never been given.
func autoNudge(t Todo, w *workplace, merge, more string, own projectRules) string {
	place, waits := "", ""
	if len(awaited(t.ID)) > 0 {
		waits = " If only waiting is left, for what you asked of others or for a long command: hegemon task wait."
	}
	if w != nil {
		place = "\nYou work in " + w.Dir + ", on the branch " + w.Branch + "."
		if merge == mergeNow {
			place += " It's your turn to merge, and nobody else can meanwhile. " + mergeText(*w)
		}
	}
	return "<hegemon-note>\nThis message is from the app. The last turn ended, or was cut off, before you reported on the task. If it's finished, report now; if not, go on with it from where it stopped." + waits + place + "\nThe task, " + t.Key + ", as the user gave it earlier in this session:\n" + clip(t.Text, 2000) + "\n\n" + rulesFor(t, w, own) + after(more) + "\n</hegemon-note>"
}

const autoDenied = "Nobody is here to answer. Decide it yourself or do it another way; if the task can't go on without the user, report it with `hegemon task blocked`."

// autoAnswer answers Claude's permission request or question in a task's conversation. Caller holds c.mu.
func (c *Chat) autoAnswer(ask *Item) {
	resp := map[string]any{"behavior": "deny", "message": autoDenied}
	ask.State, ask.Answer = "denied", "Nobody is here to answer"
	if ask.Tool == "ExitPlanMode" { // its plan is ready: go on with it
		input := map[string]any{}
		json.Unmarshal(ask.Input, &input)
		resp = map[string]any{"behavior": "allow", "updatedInput": input}
		ask.State, ask.Answer = "allowed", ""
	}
	c.proc.write(map[string]any{"type": "control_response", "response": map[string]any{
		"subtype": "success", "request_id": ask.RequestID, "response": resp}})
	c.put(ask)
}

// ---- for all chats ----

var linksLooked, schedulesLooked atomic.Bool

// besides runs f on its own, unless the last time isn't over yet: whoever hangs holds up nobody else, and doesn't pile up.
func besides(under *atomic.Bool, f func()) {
	if under.CompareAndSwap(false, true) {
		go func() {
			defer under.Store(false)
			f()
		}()
	}
}

// autoLoop looks at every chat now and then: a wait that's over, a turn that ended without a
// report, a server that started again in the middle of a task.
func autoLoop() {
	for {
		time.Sleep(10 * time.Second)
		for _, c := range allChats() {
			if !c.lockSoon() {
				continue
			}
			on := c.taskWork()
			c.mu.Unlock()
			if on {
				c.stepSoon()
			}
			besides(&c.looking, func() {
				c.compactIfDue()
				c.tellNews()
				c.watchTalks()
				c.askContexts()
				c.recheck()
			})
		}
		for _, c := range allTopics() {
			besides(&c.looking, func() {
				c.compactIfDue()
				c.askContexts()
				c.recheck()
			})
		}
		besides(&linksLooked, stepLinks)
		besides(&schedulesLooked, func() { stepSchedules(time.Now()) })
		inboxNow() // what has ended is noted also with no app there
		keepAwake()
		stayOnPower()
		lookAtSleep()
	}
}

var (
	awakeMu sync.Mutex
	awake   func() // lets it sleep again; nil: it may
)

// keepAwake holds the computer from idle sleep while any project has tasks to do, but not through a long
// wait.
func keepAwake() {
	awakeMu.Lock()
	defer awakeMu.Unlock()
	want := false
	for _, c := range append(allChats(), allTopics()...) {
		if !c.lockSoon() {
			continue
		}
		if !c.deleted && c.workSoon() || c.waitsNotLong() {
			want = true
		}
		c.mu.Unlock()
	}
	want = want || len(linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.Run.How == "" })) > 0
	switch {
	case want && awake == nil:
		stop, err := stayAwake()
		if err != nil {
			log.Print(err)
			return
		}
		awake = stop
	case !want && awake != nil:
		awake()
		awake = nil
	}
}
