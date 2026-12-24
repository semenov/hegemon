package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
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
	Now    string `json:"now,omitempty"`    // the task being done
	Until  int64  `json:"until,omitempty"`  // waiting till then (unix ms): a limit, or an error
	Behind string `json:"behind,omitempty"` // the next one waits for this, which the chat left running in the background
	// The rest is for the server.
	Sent   bool   `json:"sent,omitempty"`   // Claude has Now's text
	Report string `json:"report,omitempty"` // done | blocked | stop, said by Claude in this turn
	Said   string `json:"said,omitempty"`
	Err    string `json:"err,omitempty"` // the last turn ended with it
	Tries  int    `json:"tries,omitempty"`
	Nudges int    `json:"nudges,omitempty"`
	Checks int    `json:"checks,omitempty"` // times asked about what hangs in the background, per task
	Fails  int    `json:"fails,omitempty"`  // tasks failed in a row
}

const (
	autoTries  = 3 // of a turn that ends with an error
	autoNudges = 3 // turns that end with no report, per task
	autoFails  = 2 // tasks failed in a row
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
		return Auto{On: true}
	}
	return *c.meta.Auto
}

// setAuto changes it. Caller holds c.mu.
func (c *Chat) setAuto(f func(*Auto)) {
	a := c.auto()
	f(&a)
	a.On = !a.Paused
	c.meta.Auto = &a
	c.emitMeta()
	c.scheduleSave()
	go keepAwake()
}

// clearNow: no task is being done.
func (a *Auto) clearNow() {
	a.Now, a.Report, a.Said, a.Err, a.Until, a.Tries, a.Nudges, a.Checks, a.Sent = "", "", "", "", 0, 0, 0, 0, false
}

// switchAuto: POST /api/chats/:id/auto {on}: the project's whole queue. Off, the running task is
// finished first.
func switchAuto(id string, body json.RawMessage) (int, any) {
	var in struct {
		On bool `json:"on"`
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if in.On && c.meta.Engine == "opencode" {
		return 409, errBody("In an OpenRouter chat tasks don't start by themselves: start each by hand")
	}
	if in.On {
		if c.auto().Paused { // another go at what failed; what Claude asked needs the user's word
			for i := range c.todos {
				if c.todos[i].Failed {
					c.unblock(i)
				}
			}
			c.todosChanged()
		}
		c.setAuto(func(a *Auto) { a.Paused, a.Why, a.Fails = false, "", 0 })
	} else {
		c.setAuto(func(a *Auto) { a.Paused, a.Why = true, "" })
		if a := c.auto(); a.Now != "" && a.Until > 0 { // between tries: over at once
			c.releaseTask()
		}
	}
	go c.autoStep()
	return 200, map[string]bool{"ok": true}
}

// releaseTask lets go of the running task: back to waiting, to go on from where it was. Caller
// holds c.mu.
func (c *Chat) releaseTask() {
	now := c.auto().Now
	c.setAuto((*Auto).clearNow)
	if i := c.todoAt(now); i >= 0 {
		t := &c.todos[i]
		t.Running = false
		t.runEnd(c.projectDir(), "stopped", c.sessionOf(t))
		c.todosChanged()
	}
}

// roomTurnEnded: a turn in a task's conversation ended, with an error or by Stop perhaps. No lock held.
func (c *Chat) roomTurnEnded(task, failed string, stopped bool) {
	c.mu.Lock()
	if c.auto().Now == task {
		c.taskTurnEnded(failed, stopped)
	}
	c.mu.Unlock()
	c.autoStep()
}

// taskTurnEnded: caller holds c.mu.
func (c *Chat) taskTurnEnded(failed string, stopped bool) {
	a := c.auto()
	switch {
	case stopped && a.Report == "": // it waits for Start now, or it would begin again at once
		if i := c.todoAt(a.Now); i >= 0 {
			c.todos[i].Auto = false
			c.todos[i].event("stopped", "Stopped")
		}
		c.releaseTask()
	case failed != "":
		wait, tries := autoRetry, a.Tries+1
		if until, hit := limitHit(); hit {
			wait, tries = time.Until(until)+time.Minute, a.Tries
		} else if limitError.MatchString(failed) {
			wait = 30 * time.Minute
			tries = a.Tries // the reset isn't known: look again
		}
		log.Printf("chat %s: task: %s; waiting %s", c.meta.ID[:8], failed, wait.Round(time.Second))
		c.setAuto(func(a *Auto) { a.Err, a.Tries = failed, tries })
		c.waitUntil(time.Now().Add(wait))
	case a.Err != "" || a.Tries > 0:
		c.setAuto(func(a *Auto) { a.Err, a.Tries, a.Until = "", 0, 0 })
	}
}

// waitUntil: nothing starts by itself before that. Caller holds c.mu.
func (c *Chat) waitUntil(t time.Time) {
	if time.Until(t) > autoLongWait && c.auto().Until < time.Now().UnixMilli() {
		c.notifyTask("wait", Todo{}, "Claude's limit is used up until "+t.Format("Jan 2, 15:04")+". The tasks go on then.")
	}
	c.setAuto(func(a *Auto) { a.Until = t.UnixMilli() })
}

var limitError = regexp.MustCompile(`(?i)(hit|reached) your .*limit|(usage|session|weekly) limit`)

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

// autoStep does the next thing, if there is one. With no chat's lock held.
func (c *Chat) autoStep() {
	c.autoMu.Lock() // one at a time: it lets go of c.mu to send
	defer c.autoMu.Unlock()
	for c.autoOne() {
	}
}

// autoOne is one step; true to look again at once.
func (c *Chat) autoOne() bool {
	c.mu.Lock()
	locked := true
	unlock := func() {
		if locked {
			locked = false
			c.mu.Unlock()
		}
	}
	defer unlock()
	if c.deleted || c.isRoom() || restarting.Load() || !c.taskWork() {
		return false
	}
	a := c.auto()
	if a.Now == "" {
		return c.nextOne(unlock)
	}

	i := c.todoAt(a.Now)
	if i < 0 {
		c.setAuto((*Auto).clearNow)
		return true
	}
	r := getChat(c.todos[i].Room)
	var hangs []BgTask // still running, and nothing heard of it for long
	if r == nil {      // none yet, or its file is gone
		a.Sent = false
	} else {
		r.mu.Lock()
		busy, bg, last := r.busy() || len(r.queued) > 0, r.state.Background, r.lastUse
		if !r.meta.Started {
			a.Sent = false
		}
		r.mu.Unlock()
		if busy {
			return false
		}
		if a.Report == "" && a.Err == "" && a.Sent {
			if time.Since(last) < autoQuiet || len(bg) > 0 && !hanging(bg, last, a.Checks) {
				return false // Claude goes on by itself when what runs in the background ends
			}
			hangs = bg
		}
	}
	switch {
	case a.Report != "":
		c.taskOver(map[string]string{"done": "done"}[a.Report], a.Said)
		if a.Report == "stop" {
			c.autoStop("Claude stopped the tasks: " + a.Said)
		}
		return true
	case a.Until > time.Now().UnixMilli():
		return false
	case a.Tries > autoTries:
		c.taskOver("failed", a.Err)
		return true
	case !a.Sent:
		unlock()
		c.startTask(a.Now)
		return false
	case len(hangs) > 0:
		c.setAuto(func(a *Auto) { a.Checks++ })
		unlock()
		if status, resp := r.send(messageIn{Text: "How is it going in the background?", From: "Tasks", note: hangNote(hangs), noLong: true}); status != 200 {
			c.sendFailed(status, resp)
		}
		return false
	case a.Err == "" && a.Nudges >= autoNudges:
		c.taskOver("failed", "Claude ended it without saying what came of it")
		return true
	}
	var now Todo
	if i := c.todoAt(a.Now); i >= 0 {
		now = c.todos[i]
	}
	c.setAuto(func(a *Auto) {
		if a.Err == "" {
			a.Nudges++
		}
		a.Err, a.Until = "", 0
	})
	unlock()
	if status, resp := r.send(messageIn{Text: "Go on with the task.", From: "Tasks", note: autoNudge(now), noLong: true}); status != 200 {
		c.sendFailed(status, resp)
	}
	return false
}

// nextOne starts the next task, if one may start now. Caller holds c.mu, which unlock lets go of.
func (c *Chat) nextOne(unlock func()) bool {
	// After the chat's own turn: Claude may be about to add to the task, or finishing something in
	// the folder. One that waits for the user's answer holds nothing up.
	if c.busy() && c.state.Status != "waiting" || len(c.queued) > 0 {
		return false
	}
	next, behind := c.nextTask(), ""
	if next >= 0 && !c.todos[next].asked() {
		// The turn is over, the work may not be: a build in this folder, an agent at the files.
		behind = c.worksOn()
		if was := c.auto().Behind; behind == "" && was != "" && time.Since(c.lastUse) < autoQuiet {
			behind = was // it has just ended: Claude is about to go on with what came of it
		}
	}
	if behind != c.auto().Behind {
		c.setAuto(func(a *Auto) { a.Behind = behind })
	}
	if next < 0 || behind != "" {
		return false
	}
	t, a := c.todos[next], c.auto()
	if !t.asked() { // the user isn't here: paid extra usage isn't for that either
		if a.Until > time.Now().UnixMilli() {
			return false
		}
		if a.Fails >= autoFails {
			c.autoStop("two tasks in a row failed")
			return true
		}
		if until, hit := limitHit(); hit {
			c.waitUntil(until.Add(time.Minute))
			return false
		}
	}
	unlock()
	c.startTask(t.ID)
	return false
}

// startTask sends the task to its conversation; it's the one being done from here on. Also again,
// when the first time didn't go through. With no chat's lock held.
func (c *Chat) startTask(id string) {
	c.mu.Lock()
	i := c.todoAt(id)
	if i < 0 {
		c.mu.Unlock()
		return
	}
	r := c.roomFor(&c.todos[i])
	t := &c.todos[i]
	t.Tries++
	t.Running, t.Go = true, false
	c.unblock(i)
	if c.auto().Now != id {
		t.runStart(c.projectDir())
		t.event(evStarted, "")
	}
	r.mu.Lock()
	back := t.Sent && r.meta.Started
	r.meta.Task = id
	t.Session = &TaskSession{ID: r.session()}
	r.mu.Unlock()
	now := *t
	c.setAuto(func(a *Auto) { a.Now, a.Sent, a.Err, a.Until, a.Report, a.Said = id, false, "", 0, "", "" })
	c.todosChanged()
	c.mu.Unlock()

	x, err := readTodoExtra(id)
	if err != nil {
		c.sendFailed(500, errBody("Couldn't read what's attached to the task: "+err.Error()))
		return
	}
	in := now.message(x)
	if now.Answer != "" {
		if back {
			in = messageIn{Text: now.Answer, ClientID: in.ClientID, noLong: true}
		} else {
			in.Text += "\n\n" + now.Answer
		}
	}
	if !strings.HasPrefix(in.Text, "/") { // nothing may go before a command
		in.note = autoNote(now, back)
	}
	if status, resp := r.send(in); status != 200 {
		c.sendFailed(status, resp)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.setAuto(func(a *Auto) { a.Sent = true })
	if i := c.todoAt(id); i >= 0 {
		c.todos[i].Sent = true
		if now.Answer != "" && c.todos[i].Answer == now.Answer {
			c.todos[i].Answer, c.todos[i].Asked = "", ""
		}
		c.todosChanged()
	}
}

// sendFailed: counted as a turn that failed, so it isn't tried forever.
func (c *Chat) sendFailed(status int, resp any) {
	why := fmt.Sprint(status)
	if e, ok := resp.(map[string]string); ok {
		why = e["error"]
	}
	c.mu.Lock()
	c.taskTurnEnded(why, false)
	c.mu.Unlock()
}

// autoStop holds the queue, with nobody there to see it. Caller holds c.mu.
func (c *Chat) autoStop(why string) {
	log.Printf("chat %s: tasks stopped: %s", c.meta.ID[:8], why)
	c.setAuto(func(a *Auto) { a.Paused, a.Why, a.Fails = true, why, 0 })
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "The tasks stopped: " + why})
	c.notifyTask("stop", Todo{}, why)
}

// taskOver: the running task is over: done (to the finished ones), blocked ("") or failed (it
// stays, with why). Caller holds c.mu.
func (c *Chat) taskOver(how, text string) {
	a := c.auto()
	i, stop := c.todoAt(a.Now), a.Report == "stop"
	c.setAuto(func(a *Auto) {
		a.clearNow()
		if a.Fails++; how != "failed" {
			a.Fails = 0
		}
	})
	if i < 0 {
		return
	}
	t := c.todos[i]
	log.Printf("chat %s: task %s: %s", c.meta.ID[:8], t.Key, map[bool]string{true: "needs the user", false: how}[how == ""])
	if how == "done" {
		c.finishTask(t.ID, text)
		c.notifyTask("done", t, text)
	} else {
		c.blockTask(i, text, how == "failed")
		c.todosChanged()
		if !stop { // that has a push of its own
			c.notifyTask("blocked", t, text)
		}
	}
	c.showOutcome(t.ID)
	if n := c.nextTask(); n < 0 || c.todos[n].Room != t.Room {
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

const autoRules = `This session does one of the user's tasks. They're done one after another by themselves, each in a session of its own, while the user is busy with something else or asleep; then they come and check. The aim is that as much as possible gets done. Nobody answers questions or permission requests here while you work.
- Decide ordinary things yourself, the way the project's notes and code suggest, and name what you assumed in the report. No questions and no quick replies in your messages.
- Log the main steps as you take them, a few per task, a short line each, in the user's language: hegemon task step "<what is done or found>"
- A clear bug or a clearly needed piece of work you come across that isn't part of this task: don't ask whether to fix it and don't do it here, add it to the list (it's done in its turn, by a session that knows only this text). What the user might not want: only mention it in the report.
hegemon task add <<'EOF'
<the task, with what's needed to know>
EOF
- The task is blocked if it can't be finished without the user: it needs a purchase or anything paid, a password or access you don't have, something irreversible or public that the task doesn't ask for by itself, work that belongs to another project, or a choice where a wrong guess would waste the whole work. Then first finish everything that doesn't depend on their answer. The user's standing rules hold as always.
- A blocked task doesn't hold up the others: the next one starts in this folder right after your report. So commit what is finished and works as usual; put unfinished work on a branch of its own (named after the task), and go back to the branch you started on, with the project working. Without git, put the unfinished files in a separate folder next to the originals, and restore the originals. Say in the report where it is. When the user answers, you go on in this same session.
- Uncommitted changes that aren't yours stay as they are. Commit your work by itself, apart from other tasks, if the project is in git.
- Check the result as you would with the user there. Wait for your background commands; they wake you when they end.
- Then save to the project's notes what a later session needs and isn't there yet: the next task knows nothing of this one.
- Last, exactly one of these, in the user's language. They read it on a phone, in the task and in a notification: the first sentence says the main thing.

hegemon task done <<'EOF'
<what changed, what you assumed, what to check>
EOF

hegemon task blocked <<'EOF'
<what is done already and where the rest is; then, as the last paragraph, the one question they need to answer: concrete, ending with a question mark, clear without the text above, since the app and the notification show it first, apart from the rest. If short answers will do, end with a list of 2 to 4 of them, each item like "- → Yes, buy it">
EOF

Only if no other task could go on here either (the project is broken and you can't put it back into a working state), instead of these: hegemon task stop, with why on standard input in the same way. It stops the whole list.

Then end your turn.`

// autoNote goes with a task. back: into the session where it was worked on before.
func autoNote(t Todo, back bool) string {
	s := keyNote(t) + "The user put this task aside on " + time.UnixMilli(t.Created).Format("Jan 2, 15:04") + "; the project may have changed since then."
	switch {
	case t.Reopened && t.Answer != "" && back:
		s = "You finished this task (" + t.Key + ") in this session, and the user has something to add: the message below."
	case t.Answer != "" && back:
		s = "The message below is the user's answer to what you asked here about the task " + t.Key
		if t.Asked != "" {
			s += fmt.Sprintf(" (%q)", clip(oneLine(theQuestion(t.Asked)), 600))
		}
		s += ". Go on with it from where it stopped."
	case back:
		s = "The task " + t.Key + " of this session was stopped and is taken up again now. Go on from where it stopped."
	case t.Follows && t.Ready:
		s += " It continues the work of this session."
	case t.Answer != "" && t.Asked != "":
		s += fmt.Sprintf(" It was tried before and stopped with this: %q. The last part of the message below is the user's answer to that.", clip(oneLine(theQuestion(t.Asked)), 600))
	}
	if back {
		s += " Meanwhile other tasks may have been done in this folder: look at what changed (git log, git status) before you rely on what you remember, take up your unfinished work from where you put it, and merge."
	}
	if t.Brief != "" {
		s += "\n\nWhat it needs from the previous session, written by Claude there:\n" + t.Brief
	}
	return "<hegemon-note>\n" + s + "\n\n" + inLanguage(autoRules, settings()) + "\n</hegemon-note>"
}

// userNote goes with what the user writes into a task's conversation while Claude is at it.
const userNote = `<hegemon-note>
The user writes this while you work on the task: take it into account and go on. You can answer them in your messages. The task still ends with ` + "`hegemon task done`" + ` or ` + "`hegemon task blocked`" + `.
</hegemon-note>`

// autoNudge names the task again: one short enough to be done in a word was taken for talk, and
// "the task" for something Claude had never been given.
func autoNudge(t Todo) string {
	return "<hegemon-note>\nThis message is from the app. The last turn ended, or was cut off, before you reported on the task. If it's finished, report now; if not, go on with it from where it stopped.\nThe task, " + t.Key + ", as the user gave it earlier in this session:\n" + clip(t.Text, 2000) + "\n\n" + inLanguage(autoRules, settings()) + "\n</hegemon-note>"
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

// autoLoop looks at every chat now and then: a wait that's over, a turn that ended without a
// report, a server that started again in the middle of a task.
func autoLoop() {
	for {
		time.Sleep(10 * time.Second)
		for _, c := range allChats() {
			c.mu.Lock()
			on := c.taskWork()
			c.mu.Unlock()
			if on {
				go c.autoStep()
			}
		}
		keepAwake()
	}
}

var (
	awakeMu sync.Mutex
	awake   *exec.Cmd
)

// keepAwake holds the Mac from idle sleep while any project has tasks to do, but not through a long
// wait. A closed lid still puts a laptop to sleep.
func keepAwake() {
	awakeMu.Lock()
	defer awakeMu.Unlock()
	want := false
	for _, c := range allChats() {
		c.mu.Lock()
		if !c.deleted && c.taskWork() && time.Until(time.UnixMilli(c.auto().Until)) < autoLongWait {
			want = true
		}
		c.mu.Unlock()
	}
	switch {
	case want && awake == nil:
		cmd := exec.Command("/usr/bin/caffeinate", "-i", "-w", fmt.Sprint(os.Getpid()))
		if err := cmd.Start(); err != nil {
			log.Printf("caffeinate: %v", err)
			return
		}
		awake = cmd
	case !want && awake != nil:
		awake.Process.Kill()
		awake.Wait()
		awake = nil
	}
}
