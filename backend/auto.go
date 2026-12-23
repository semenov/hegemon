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

// Auto mode (the user asked, Dec 23): tasks jotted down in the evening are done one after another
// overnight, with nobody there to ask. A switch in the chat's task list. While it's on, Claude
// takes the next task when it's done with one, in a new session, or in the same one if the task
// "continues the previous one". It decides ordinary things itself, and ends each task with
// `hegemon task done` or `hegemon task blocked`; a blocked one waits for the user's answer while
// the others go on (task_work.go). A push for each; at the end one summary in the chat.
//
// It turns itself off when the user writes, presses Stop or starts a new session, when two tasks
// in a row fail, and when nothing is left. A used-up limit is waited out.
//
// Everything happens in autoStep: called when a turn ends, and for every chat by autoLoop, which
// also covers waiting, restarts of the server and turns that ended without a report.

// Auto is in the chat's meta: saved, and sent to the app. Never changed in place (events and
// summaries hold on to it): setAuto puts a changed copy.
type Auto struct {
	On    bool   `json:"on"`
	Why   string `json:"why,omitempty"`   // why it turned itself off
	Now   string `json:"now,omitempty"`   // the task being done; it can outlive On, switched off meanwhile
	Until int64  `json:"until,omitempty"` // waiting till then (unix ms): a limit, or an error
	// The rest is for the server.
	Clean  bool       `json:"clean,omitempty"`  // the session is auto mode's own: its notes are saved
	Report string     `json:"report,omitempty"` // done | skip, said by Claude in this turn
	Said   string     `json:"said,omitempty"`
	Err    string     `json:"err,omitempty"` // the last turn ended with it
	Tries  int        `json:"tries,omitempty"`
	Nudges int        `json:"nudges,omitempty"`
	Fails  int        `json:"fails,omitempty"` // tasks failed in a row
	Done   []AutoDone `json:"done,omitempty"`
}

type AutoDone struct {
	Title string `json:"title"`
	How   string `json:"how"` // done | skipped | failed
	Text  string `json:"text,omitempty"`
}

const (
	autoTries  = 3 // of a turn that ends with an error
	autoNudges = 3 // turns that end with no report, per task
	autoFails  = 2 // tasks failed in a row
	// A limit that resets later than this (the week's) ends auto mode instead of being waited for.
	autoMaxWait = 12 * time.Hour
)

var (
	autoRetry = 5 * time.Minute  // after an error
	autoQuiet = 20 * time.Second // nothing from Claude for this long: the turn is really over
)

// setAuto changes the chat's auto state. Caller holds c.mu.
func (c *Chat) setAuto(f func(*Auto)) {
	var a Auto
	if c.meta.Auto != nil {
		a = *c.meta.Auto
	}
	f(&a)
	c.meta.Auto = &a
	c.emitMeta()
	c.scheduleSave()
	go keepAwake()
}

// inAuto: Claude works on a task with nobody to ask. Caller holds c.mu.
func (c *Chat) inAuto() bool { return c.meta.Auto != nil && c.meta.Auto.Now != "" }

// switchAuto: POST /api/chats/:id/auto {on}.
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
		return 409, errBody("Auto mode works only with Claude, not in OpenRouter chats")
	}
	if in.On {
		open := c.inAuto() || c.busy() // while Claude works, tasks may still be added
		for _, t := range c.todos {
			open = open || t.Skipped == "" || t.Failed
		}
		if !open && len(c.todos) > 0 {
			return 409, errBody("Every task here was skipped. Edit one, and auto mode takes it again; or press Start.")
		}
		if !c.inAuto() { // another go at what failed; what Claude skipped needs the user's word
			for i := range c.todos {
				if c.todos[i].Failed {
					c.unblock(i)
					c.todos[i].Session = nil // from the start: the session may be what broke
				}
			}
			c.todosChanged()
		}
		c.setAuto(func(a *Auto) {
			if a.Now == "" {
				*a = Auto{Clean: a.Clean}
			}
			a.On, a.Why, a.Fails = true, "", 0
		})
	} else if c.meta.Auto != nil {
		c.setAuto(func(a *Auto) { a.On, a.Why = false, "" })
		if !c.inAuto() || c.meta.Auto.Until > 0 { // nothing running: over at once
			c.autoRelease()
			c.autoEnd("")
		}
	}
	go c.autoStep()
	return 200, map[string]bool{"ok": true}
}

// autoRelease lets go of the running task: back to waiting, to go on from where it was. Caller
// holds c.mu.
func (c *Chat) autoRelease() {
	if !c.inAuto() {
		return
	}
	now := c.meta.Auto.Now
	c.setAuto(func(a *Auto) {
		a.Now, a.Report, a.Said, a.Err, a.Until, a.Tries, a.Nudges = "", "", "", "", 0, 0, 0
	})
	if i := c.todoAt(now); i >= 0 {
		c.todos[i].Running, c.todos[i].Session = false, c.taskSession()
		c.todos[i].runEnd(c.projectDir(), "stopped", c.sessionOf(&c.todos[i]))
		c.todosChanged()
	}
}

// autoTaken: the user is here (wrote, stopped Claude, started a new session): the chat is theirs.
// Caller holds c.mu.
func (c *Chat) autoTaken(why string, taken bool) {
	a := c.meta.Auto
	if a == nil {
		return
	}
	if a.Clean {
		c.setAuto(func(a *Auto) { a.Clean = false })
	}
	if !a.On && a.Now == "" {
		return
	}
	now := a.Now
	c.autoRelease()
	if i := c.todoAt(now); i >= 0 && taken { // they went on with it themselves: it's not lost
		c.blockTask(i, "You went on with it in the chat", false)
		c.todosChanged()
	}
	c.autoEnd(why)
}

// autoEnd turns auto mode off and tells what came of the tasks: a summary in the chat and a push,
// or, with nothing done yet, only why. Caller holds c.mu.
func (c *Chat) autoEnd(why string) {
	done := c.meta.Auto.Done
	c.setAuto(func(a *Auto) { *a = Auto{Why: why, Clean: a.Clean} })
	log.Printf("chat %s: auto mode off (%s), %d tasks", c.meta.ID[:8], why, len(done))
	if len(done) == 0 {
		if why != "" {
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Auto mode is off: " + why})
		}
		return
	}
	n := map[string]int{}
	var lines []string
	for _, d := range done {
		n[d.How]++
		l := "- **" + strings.ReplaceAll(d.Title, "*", "") + "**"
		if d.How != "done" {
			l += " (" + d.How + ")"
		}
		if d.Text != "" {
			l += ": " + oneLine(d.Text)
		}
		lines = append(lines, l)
	}
	var counts []string
	for _, how := range []string{"done", "needs you", "failed"} {
		if n[how] > 0 {
			counts = append(counts, fmt.Sprintf("%d %s", n[how], how))
		}
	}
	head := "Auto mode: " + strings.Join(counts, ", ")
	text := "**" + head + "**\n\n" + strings.Join(lines, "\n")
	if why != "" {
		text += "\n\nIt's off: " + why + "."
	}
	c.put(&Item{ID: c.newID("auto"), Kind: "text", Text: text, State: "done"})
	if c.meta.Handoff == "" { // the tasks ran in sessions of their own: this one knows only its own
		c.meta.Handoff = "<hegemon-note>\nAuto mode did the user's tasks one after another, each in a session of its own. It's over, and the user is back. The app showed them this summary:\n\n" + text + "\n</hegemon-note>"
	}
	c.scheduleSave()
}

// autoTurnEnded: a turn of the chat ended, with an error or by Stop perhaps. Caller holds c.mu
// and calls autoStep after.
func (c *Chat) autoTurnEnded(failed string, stopped bool) {
	a := c.meta.Auto
	if a == nil || !a.On && a.Now == "" {
		return
	}
	switch {
	case stopped:
		c.autoTaken("you stopped Claude", false)
	case failed != "":
		wait, tries := autoRetry, a.Tries+1
		if until, hit := limitHit(); hit {
			wait, tries = time.Until(until)+time.Minute, a.Tries
		} else if limitError.MatchString(failed) {
			wait = 30 * time.Minute
			tries = a.Tries // the reset isn't known: look again
		}
		log.Printf("chat %s: auto: %s; waiting %s", c.meta.ID[:8], failed, wait.Round(time.Second))
		c.setAuto(func(a *Auto) {
			a.Err, a.Tries, a.Until = failed, tries, time.Now().Add(wait).UnixMilli()
		})
	case a.Err != "" || a.Tries > 0:
		c.setAuto(func(a *Auto) { a.Err, a.Tries, a.Until = "", 0, 0 })
	}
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

// autoStep does the next thing, if there is one. Not with c.mu held.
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
	a := c.meta.Auto
	if !c.taskWork() || c.deleted || restarting.Load() ||
		c.busy() || len(c.queued) > 0 || c.nextTodo != "" || c.freshTask != "" {
		return false
	}
	if c.meta.Engine == "opencode" {
		c.autoRelease()
		c.autoStop("the chat went over to OpenRouter")
		return false
	}
	bg := len(c.state.Background)
	if a == nil {
		a = &Auto{}
	}

	if a.Now != "" && a.Report != "" {
		if c.autoFinish(map[string]string{"done": "done"}[a.Report], a.Said); a.Report == "stop" {
			c.autoStop("Claude stopped the tasks: " + a.Said)
			return false
		}
		return true
	}
	if a.Until > time.Now().UnixMilli() {
		if a.Until > time.Now().Add(autoMaxWait).UnixMilli() {
			c.autoRelease()
			c.autoStop("Claude's limit is used up until " + time.UnixMilli(a.Until).Format("Jan 2, 15:04"))
		}
		return false
	}
	if a.Tries > autoTries {
		if a.Now == "" { // not even the notes before the first task
			c.autoStop("Claude doesn't answer (" + clip(oneLine(a.Err), 120) + ")")
			return false
		}
		c.autoFinish("failed", a.Err)
		return true
	}

	if a.Now != "" {
		text := "Go on with the task."
		if a.Err == "" {
			if bg > 0 || time.Since(c.lastUse) < autoQuiet {
				return false // Claude goes on by itself when what runs in the background ends
			}
			if a.Nudges >= autoNudges {
				c.autoFinish("failed", "Claude ended it without saying what came of it")
				return true
			}
		}
		if !c.meta.Started { // Claude never got it
			now := a.Now
			unlock()
			if status, resp := c.sendTodo(now); status != 200 {
				c.autoSendFailed(status, resp)
			}
			return false
		}
		c.setAuto(func(a *Auto) {
			if a.Err == "" {
				a.Nudges++
			}
			a.Err, a.Until = "", 0
		})
		unlock()
		c.autoSend(messageIn{Text: text, From: "Auto mode", note: autoNudge, noLong: true})
		return false
	}

	// Between tasks.
	if a.Fails >= autoFails {
		c.autoStop("two tasks in a row failed")
		return false
	}
	if until, hit := limitHit(); hit {
		c.setAuto(func(a *Auto) { a.Until = until.Add(time.Minute).UnixMilli() })
		return true
	}
	next := c.nextTask()
	if next < 0 {
		c.autoEnd("")
		return false
	}
	t := c.todos[next]
	here := c.inSession(t) || t.Session == nil && (t.Follows && t.Ready || !c.hasConversation())
	switch {
	case here:
	case a.Clean || !c.hasConversation():
		c.openFor(t)
	case bg > 0:
		return false // the user's own, from before: a new session would stop it
	default: // the user's conversation: its notes first, then runFresh sends the task
		c.holdQuestion()
		unlock()
		c.autoSend(messageIn{Text: saveText, From: saveFrom, note: saveNote, next: t.ID, noLong: true})
		return false
	}
	unlock()
	if status, resp := c.sendTodo(t.ID); status != 200 {
		c.autoSendFailed(status, resp)
	}
	return false
}

func (c *Chat) autoSend(in messageIn) {
	if status, resp := c.send(in); status != 200 {
		c.autoSendFailed(status, resp)
	}
}

// autoSendFailed: counted as a turn that failed, so it isn't tried forever.
func (c *Chat) autoSendFailed(status int, resp any) {
	why := fmt.Sprint(status)
	if e, ok := resp.(map[string]string); ok {
		why = e["error"]
	}
	c.mu.Lock()
	c.autoTurnEnded(why, false)
	c.mu.Unlock()
}

// autoStop ends auto mode with the tasks not all done, and nobody there to see it. Caller holds c.mu.
func (c *Chat) autoStop(why string) {
	c.autoEnd(why)
	c.notifyTask("stop", Todo{}, why)
}

// autoFinish: the running task is over: done (to the finished ones), blocked ("") or failed (it
// stays, with why). Caller holds c.mu.
func (c *Chat) autoFinish(how, text string) {
	i, stop := c.todoAt(c.meta.Auto.Now), c.meta.Auto.Report == "stop"
	t := Todo{}
	if i >= 0 {
		t = c.todos[i]
	}
	if how == "" {
		how = "needs you"
	}
	said, _ := splitReplies(text)
	log.Printf("chat %s: auto: %s: %s", c.meta.ID[:8], how, t.name())
	c.setAuto(func(a *Auto) {
		a.Done = append(append([]AutoDone{}, a.Done...), AutoDone{Title: t.name(), How: how, Text: said})
		if how == "failed" {
			a.Fails++
		} else {
			a.Fails = 0
		}
		a.Now, a.Report, a.Said, a.Err, a.Until, a.Tries, a.Nudges = "", "", "", "", 0, 0, 0
	})
	switch {
	case i < 0:
	case how == "done":
		c.finishTask(t.ID, text)
		c.notifyTask("done", t, text)
	default:
		c.blockTask(i, text, how == "failed")
		c.todosChanged()
		if !stop { // that has a push of its own
			c.notifyTask("blocked", t, text)
		}
	}
	if !c.meta.Auto.On && c.nextTask() < 0 { // switched off meanwhile, or only an answered task
		if len(c.meta.Auto.Done) > 1 {
			c.autoEnd("")
		} else {
			c.setAuto(func(a *Auto) { a.Done, a.Fails = nil, 0 })
		}
	}
}

// name is a task's, for the summary.
func (t Todo) name() string {
	switch {
	case t.Title != "":
		return t.Title
	case t.Text != "":
		return clip(oneLine(t.Text), 60)
	}
	return "A task without text"
}

const autoRules = `The user's tasks are done one after another by themselves, each in a session of its own, while the user is busy with something else or asleep; then they come and check. The aim is that as much as possible gets done. Nobody reads your questions or answers permission requests while you work.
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
<what is done already and where the rest is; then, as the last paragraph, the one question they need to answer. If short answers will do, end with a list of 2 to 4 of them, each item like "- → Yes, buy it">
EOF

Only if no other task could go on here either (the project is broken and you can't put it back into a working state), instead of these: hegemon task stop, with why on standard input in the same way. It stops the whole list.

Then end your turn.`

// autoNote goes with a task. back: into the session where it was worked on before.
func autoNote(t Todo, back bool) string {
	s := keyNote(t) + "The user put this task aside on " + time.UnixMilli(t.Created).Format("Jan 2, 15:04") + "; the project may have changed since then."
	switch {
	case t.Reopened && t.Answer != "" && back:
		s = "You finished the task of this session, and the user has something to add: the message below."
	case t.Answer != "" && back:
		s = "The message below is the user's answer to what you asked here"
		if t.Asked != "" {
			s += fmt.Sprintf(" (%q)", clip(oneLine(t.Asked), 300))
		}
		s += ". Go on with it from where it stopped."
	case back:
		s = "The task of this session was stopped and is taken up again now. Go on from where it stopped."
	case t.Answer != "" && t.Asked != "":
		s += fmt.Sprintf(" It was tried before and stopped with this: %q. The last part of the message below is the user's answer to that.", clip(oneLine(t.Asked), 300))
	}
	if back {
		s += " Meanwhile other tasks may have been done in this folder: look at what changed (git log, git status) before you rely on what you remember, take up your unfinished work from where you put it, and merge."
	}
	if t.Brief != "" {
		s += "\n\nWhat it needs from the previous session, written by Claude there:\n" + t.Brief
	}
	return "<hegemon-note>\n" + s + "\n\n" + autoRules + "\n</hegemon-note>"
}

// talkNote goes with what the user writes in the chat into a task's session.
const talkNote = `<hegemon-note>
The user is here now and writes in the chat themselves: you can ask them again, and answer them in your messages. This session's task stays in their list until it's settled: when it is, report it with ` + "`hegemon task done`" + ` as before, and tell them in your answer too.
</hegemon-note>`

const autoNudge = "<hegemon-note>\nThis message is from the app. The last turn ended, or was cut off, before you reported on the task. If it's finished, report now; if not, go on with it from where it stopped.\n\n" + autoRules + "\n</hegemon-note>"

const autoDenied = "Nobody is here to answer: auto mode is on. Decide it yourself or do it another way; if the task can't go on without the user, report it with `hegemon task blocked`."

// autoLater is for the user's own conversation, with tasks waiting behind it.
const autoLater = "The user may be away, and their other tasks wait for this turn to end. Do what you can without this, then ask in plain text at the very end of your answer: the question is kept for them, and they can answer it later."

// autoAnswer answers Claude's permission request or question itself. Caller holds c.mu.
func (c *Chat) autoAnswer(ask *Item) {
	resp := map[string]any{"behavior": "deny", "message": autoDenied}
	if !c.inAuto() {
		resp["message"] = autoLater
	}
	ask.State, ask.Answer = "denied", "Auto mode: nobody is here to answer"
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

// keepAwake holds the Mac from idle sleep while any chat is in auto mode (it turns itself off
// when nothing is left). A closed lid still puts a laptop to sleep.
func keepAwake() {
	awakeMu.Lock()
	defer awakeMu.Unlock()
	want := false
	for _, c := range allChats() {
		c.mu.Lock()
		if !c.deleted && c.taskWork() {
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
