package main

import (
	"errors"
	"log"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A chat goes over to another model or agent (between agents since Dec 11; as it is now since Dec 24, hgm-g4z6fd: "I see it can't
// cope and want to switch: both the chat and the task", "my limit ran out, and the work must go on").
//
//   - Between agents: each keeps its own history, so the new one starts a session of its own in the same folder and
//     gets the conversation (handoff.go). One that was in the chat before goes on in its own session, which remembers
//     all of it, and gets what was said since (leftSession).
//   - In the middle of an answer, or after one that broke off with an error (a limit): what's under way is ended, and the
//     new one goes on with it by itself, as after a restart (cut.go).
//   - The project's tasks that go by the chat go over with it: those that wait by themselves (Todo.Model is ""), the
//     one being done from where it stopped. Those the user named an agent for stay with it.
//   - Nothing goes over by itself: the app offers those that can go on (moves), the user picks.

const fromSwitch = "After the switch"

// leftSession is where an agent was in this chat when it was switched away from.
type leftSession struct {
	Session string `json:"session"`
	Upto    string `json:"upto"` // the last item it knows of
	Dir     string `json:"dir"`

	PromptRev   int     `json:"prompt_rev,omitempty"`
	Told        choices `json:"told,omitzero"`
	ThreadRev   int     `json:"thread_rev,omitempty"`
	ThreadTold  choices `json:"thread_told,omitzero"`
	Heard       *having `json:"heard,omitempty"`
	ThreadHeard *having `json:"thread_heard,omitempty"`
	Tokens      int     `json:"tokens,omitempty"`
	Window      int     `json:"window,omitempty"`
}

func agentID(engine string) string {
	if engine == "" {
		return agentClaude
	}
	return engine
}

// keepLeft notes the session the chat leaves, if it's worth coming back to. Caller holds c.mu.
func (c *Chat) keepLeft() {
	if c.meta.Session == "" && c.meta.Engine != "" || !c.meta.Started || c.meta.Handoff != "" {
		return // nothing was said to it since the last switch: what's noted of it, if anything, holds
	}
	id := agentID(c.meta.Engine)
	left := map[string]leftSession{} // never changed in place: events hold on to the meta
	for k, v := range c.meta.Left {
		left[k] = v
	}
	// Up to its last answer that went well: whether it kept what came after isn't sure, so that's told again.
	upto := ""
	for it := range c.backward() {
		if it.Kind == "fresh" || it.ID == c.meta.Joined {
			break
		}
		if it.Kind == "turn" && it.Error == "" {
			upto = it.ID
			break
		}
	}
	if upto == "" {
		if left[id].Session != c.session() {
			delete(left, id)
		}
	} else {
		left[id] = leftSession{Session: c.session(), Upto: upto, Dir: c.projectDir(), PromptRev: c.meta.PromptRev, Told: c.meta.Told,
			ThreadRev: c.meta.ThreadRev, ThreadTold: c.meta.ThreadTold, Heard: c.meta.Heard, ThreadHeard: c.meta.ThreadHeard, Tokens: c.meta.ContextTokens, Window: c.meta.ContextWindow}
	}
	c.meta.Left = left
}

// leftOf is the session the engine can go on with here: not from before a fresh start, nor in a folder that has
// moved since. Caller holds c.mu.
func (c *Chat) leftOf(engine string) (leftSession, bool) {
	l, ok := c.meta.Left[agentID(engine)]
	if !ok || l.Dir != c.projectDir() || c.find(l.Upto) == nil {
		return l, false
	}
	for it := range c.backward() {
		if it.ID == l.Upto {
			break
		}
		if it.Kind == "fresh" {
			return l, false
		}
	}
	if engine == "" { // Claude Code clears old ones away by itself; the others say so when it's opened
		files, _ := filepath.Glob(filepath.Join(homeDir, ".claude", "projects", "*", l.Session+".jsonl"))
		return l, len(files) > 0
	}
	return l, true
}

// unfinished is what a switch has to take up: what goes on now, or what the last answer broke off with an error.
// Caller holds c.mu.
func (c *Chat) unfinished() *Cut {
	cut := c.underWay()
	if !c.busy() {
		for i := len(c.items) - 1; i >= 0; i-- {
			it := c.items[i]
			if it.Kind == "notice" || it.Kind == "task" {
				continue
			}
			if it.Kind == "turn" && it.Error != "" {
				c.whatWasCut(&cut, i, it.Error)
			}
			break
		}
	}
	if !c.isRoom() && cut.Turn && cut.Early { // nothing was done about the message: it's sent again, whole
		if it := c.lastMessage(); it != nil && !appSaid(it.From) && !slices.Contains(cut.Queued, it.ID) {
			cut.Turn, cut.Early = false, false
			cut.Queued = append([]string{it.ID}, cut.Queued...)
		}
	}
	// Commands of one agent mean nothing to another.
	cut.Queued = slices.DeleteFunc(cut.Queued, func(id string) bool {
		it := c.item(id)
		return it == nil || strings.TrimSpace(it.Text) == "/compact"
	})
	if !cut.Turn && len(cut.Queued)+len(cut.Background) == 0 {
		return nil
	}
	return &cut
}

// lastMessage is the last one taken. Caller holds c.mu.
func (c *Chat) lastMessage() *Item {
	for it := range c.backward() {
		if it.Kind == "user" && it.State == "sent" {
			return it
		}
	}
	return nil
}

// cutOff ends what the chat's agent is doing, at once, and lets go of its session. What it returns waits till it has
// really ended, so that two don't work in one folder. Caller holds c.mu.
func (c *Chat) cutOff() (gone func()) {
	busy, p, ag := c.busy(), c.proc, c.ag.p
	other := c.cx.srv != nil || c.oc.srv != nil
	if p != nil {
		c.proc = nil
		p.stopped = true
		p.stop()
		if busy || len(c.state.Background) > 0 {
			endAgent(p.leash, p.cmd, p.done)
		}
		c.endBackground()
	}
	c.letGo()
	c.dropReviews()
	c.finishOpenItems("interrupted")
	if len(c.queued) > 0 {
		c.markSent(len(c.queued))
	}
	c.state.TurnStart = nil
	if busy {
		c.setStatus("idle", "")
	}
	c.emitState()
	return func() {
		late := time.After(leashMost)
		if p != nil {
			select {
			case <-p.done:
			case <-late:
			}
		}
		if ag != nil {
			select {
			case <-ag.gone:
			case <-late:
			}
		}
		if other && busy { // it's asked to stop, apart
			time.Sleep(time.Second)
		}
	}
}

// changeModel: the user picked another model for the chat. goOn: what's under way, or broke off with an error, is
// taken up by it at once; else a chat at work can't go over to another agent. Caller holds c.mu.
func (c *Chat) changeModel(model, effort string, goOn bool) (int, any) {
	model, effort = leveled(model, effort)
	if model == c.meta.Model && effort == c.meta.Effort {
		c.emitMeta()
		return 200, c.summary().wire()
	}
	was := c.meta.Model
	if engineOf(model) != c.meta.Engine {
		if c.busy() && !goOn {
			return 409, coded(whyBusy, errBody("It's working: stop it first, then switch"))
		}
		var cut *Cut
		if goOn {
			cut = c.unfinished()
		}
		gone := c.switchEngine(model, effort, cut)
		c.tasksFollow(was)
		go func() {
			gone()
			c.goOn() // if there's something to take up
			c.autoStep()
		}()
		return 200, c.summary().wire()
	}
	var cut *Cut
	if goOn && !c.busy() {
		cut = c.unfinished()
	}
	if err := c.setModel(model, effort); err != nil {
		return 502, errBody(err.Error())
	}
	c.tasksFollow(was)
	if cut != nil && (cut.Turn || len(cut.Queued) > 0) { // it broke off with an error: the new one goes on with it
		cut.To = doerLabel(model, effort, c.meta.Engine)
		cut.Background = nil // it still runs
		c.meta.Cut = cut
		go c.goOn()
	}
	go c.autoStep()
	return 200, c.summary().wire()
}

// setModel is another model of the same agent, or another level of it, in the same session, for a turn that goes on too. Caller holds c.mu.
func (c *Chat) setModel(model, effort string) error {
	if c.meta.Engine == engineOpenCode {
		if err := c.ocSetModel(model, effort); err != nil {
			return err
		}
	}
	payer := isGo(model) != isGo(c.meta.Model)
	was, wasEffort := c.meta.Model, c.meta.Effort
	c.meta.Model, c.meta.Effort = model, effort
	if model != was {
		c.meta.ModelID = "" // what Claude reported was the old one; the next answer says the new one
	}
	if c.proc != nil && effort != wasEffort {
		c.proc.setEffort(effort)
	}
	if c.proc != nil && model != was {
		m := any(claudeRuns(model))
		if m == "" {
			m = nil
		}
		c.proc.control(map[string]any{"subtype": "set_model", "model": m})
	}
	label := doerLabel(model, effort, c.meta.Engine)
	if model == "" {
		label = defaultLabel(effort)
	}
	text := "Switched to " + label
	if effort != wasEffort && model == was || isAG(model) && modelLabel(model, "") == modelLabel(was, "") { // only the level
		if _, name, ok := strings.Cut(label, " · "); ok {
			text = "Effort: " + name
		} else {
			text = "Effort: the model's usual"
		}
	}
	switch { // within OpenCode the bill may go elsewhere
	case payer && isGo(model):
		text = "Switched to " + label + ", on the OpenCode Go subscription"
	case payer:
		text = "Switched to " + label + ", paid from the OpenRouter balance"
	}
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: text})
	c.emitMeta()
	return nil
}

// switchEngine moves the chat to model's agent; the conversation goes over with the next message, or at once where
// there's something to take up (cut, which goOn does once what it returns has come back). Called with the lock held.
func (c *Chat) switchEngine(model, effort string, cut *Cut) (gone func()) {
	from := doerLabel(c.meta.Model, "", c.meta.Engine)
	var ended []string
	for _, b := range c.state.Background {
		ended = append(ended, b.name())
	}
	c.endWait()
	c.keepLeft()
	c.compacting, c.naming, c.heldBack, c.heldWords, c.state.Compacting = nil, nil, nil, nil, false // what came meanwhile is in cut
	gone = c.cutOff()
	engine := engineOf(model)
	left, back := c.leftOf(engine)
	var again []string
	if cut != nil {
		again = cut.Queued
	}
	takesUp := cut != nil && (cut.Turn || len(cut.Queued) > 0)
	conv := c.conversation(map[bool]string{true: left.Upto}[back], again...)
	if len(ended) > 0 && conv != "" && !takesUp { // else it's told with what to take up
		conv += "\n\n(This ran in the background and was ended by the switch, it doesn't run any more: " + strings.Join(ended, "; ") + ". Start it again if it's still needed.)"
	}
	c.meta.Handoff, c.meta.AfterCompact, c.meta.NextCompact = "", "", 0
	switch {
	case conv == "":
	case back:
		c.meta.Handoff = backNote(from, conv)
	default:
		c.meta.Handoff = handoffNote(from, conv)
	}
	c.meta.Engine, c.meta.Model, c.meta.Effort, c.meta.ModelID = engine, model, effort, ""
	c.meta.TasksTold, c.meta.MovedFrom = "", ""
	if back {
		c.meta.Session, c.meta.Started = left.Session, true
		c.meta.Told, c.meta.PromptRev = left.Told, left.PromptRev
		c.meta.ThreadTold, c.meta.ThreadRev = left.ThreadTold, left.ThreadRev
		c.meta.Heard, c.meta.ThreadHeard = left.Heard, left.ThreadHeard
		c.meta.ContextTokens, c.meta.ContextWindow = left.Tokens, left.Window
	} else {
		c.meta.Session = "" // ocSend, cxSend and agSend start one
		if engine == "" {
			c.meta.Session = newUUID()
		}
		c.meta.Started, c.meta.Told, c.meta.Heard, c.meta.ThreadHeard = false, choices{}, nil, nil
		c.meta.ContextTokens, c.meta.ContextWindow = 0, 0
	}
	where := map[string]string{"": "Claude Code"}[engine]
	if where == "" {
		where = agentName(engine)
	}
	text := "Switched to " + doerLabel(model, effort, "") + " on " + where
	switch {
	case c.isRoom(): // the task goes on by itself
	case takesUp:
		text += ": it has this conversation and goes on from here"
	case c.meta.Handoff == "":
	case back:
		text += ": its conversation from before goes on, and with your next message it gets what was said since"
	default:
		text += ": a new conversation, it gets what was said here with your next message"
	}
	it := &Item{ID: c.newID("n"), Kind: "notice", Text: text}
	c.put(it)
	c.meta.Joined = it.ID
	if takesUp {
		cut.To = doerLabel(model, effort, "")
		c.meta.Cut = cut
	}
	c.emitMeta()
	c.scheduleSave()
	listChanged()
	return gone
}

// ---- the project's tasks ----

// goesBy is the model a task would start on now, whatever it's being done on. Caller holds c.mu.
func (c *Chat) goesBy(t Todo) (model, effort string) {
	t.Running = false
	return c.doer(t)
}

// tasksFollow: the chat went over from the model was, and its tasks go along, but those an agent was picked for.
// Says so in the chat. Caller holds c.mu.
func (c *Chat) tasksFollow(was string) {
	if c.isRoom() {
		return
	}
	n, stay := 0, []string{}
	other := engineOf(was) != c.meta.Engine
	for i := range c.todos {
		t := &c.todos[i]
		want, effort := c.goesBy(*t)
		if t.Model != "" { // on the new agent already, maybe: it stays as it is all the same
			stay = append(stay, t.Key+" ("+agentName(engineOf(want))+")")
			continue
		}
		n++
		if t.Running {
			if err := c.moveRunning(t.ID, want, effort); err != nil {
				log.Printf("chat %s: task %s stays on its model: %v", c.meta.ID[:8], t.Key, err)
			}
		} else if t.Failed && t.Model == "" && payer(was) != payer(want) && agentsFault(t.Skipped) {
			c.unblock(i) // its agent was signed out, or had no money: that's over
		}
	}
	if other && n > 0 {
		text := "The project's tasks go over with it: " + strconv.Itoa(n)
		if len(stay) > 0 {
			text += ". These stay with the agent picked for them: " + strings.Join(stay, ", ")
		}
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: text})
	} else if other && len(stay) > 0 {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "The project's tasks stay with the agent picked for them: " + strings.Join(stay, ", ")})
	}
	c.todosChanged()
}

// agentsFault: the task failed for what only its agent lacks.
func agentsFault(why string) bool {
	return strings.HasPrefix(why, agClosedText) ||
		slices.Contains([]string{claudeTaskSignedOut, cxTaskSignedOut, agTaskSignedOut, goTaskSignedOut, goNoModel, orTaskNoMoney, orTaskKeyLimit, orTaskNoKey}, why)
}

// moveRunning has a task under way go on with the model, from where it is: its folder or copy, its steps and its
// conversation stay. Those done in the same session go along. Caller holds c.mu.
func (c *Chat) moveRunning(id, model, effort string) error {
	j, on := c.auto().lead(id)
	if !on {
		return nil
	}
	id = j.Task
	i := c.todoAt(id)
	if i < 0 {
		return nil
	}
	if c.openingOf(id) {
		return errors.New(justStarting)
	}
	r := getChat(c.todos[i].Room)
	if r == nil {
		return errors.New(justStarting)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.meta.Model == model && r.meta.Effort == effort:
		return nil
	case j.Report != "": // it has reported, the turn is about to end
		return nil
	case engineOf(model) == r.meta.Engine:
		other := r.meta.Model != model
		if err := r.setModel(model, effort); err != nil {
			return err
		}
		if j.Until > 0 && other { // on another limit, maybe
			c.setJob(id, func(j *Job) { j.Until, j.Tries, j.Own = 0, 0, false })
			go c.autoStep()
		}
		return nil
	}
	cut := r.unfinished()
	if cut != nil {
		cut.Queued = nil // the user's words are in the conversation it gets
	}
	gone := r.switchEngine(model, effort, cut)
	// It gets the task again, whole, with its rules (startTask); not before the other has ended.
	c.setJob(id, func(j *Job) {
		j.Sent, j.Err, j.Tries, j.Nudges, j.Asks, j.Checks, j.Cut, j.Spare, j.Own = false, "", 0, 0, 0, 0, false, false, false
		j.Until = time.Now().Add(10 * time.Second).UnixMilli()
	})
	log.Printf("chat %s: task %s goes over to %s", c.meta.ID[:8], c.todos[i].Key, doerLabel(model, effort, ""))
	go func() {
		gone()
		c.mu.Lock()
		c.setJob(id, func(j *Job) { j.Until = 0 })
		c.emitTodos()
		c.mu.Unlock()
		c.autoStep()
	}()
	return nil
}

// ---- who could go on ----

// move is an agent that could take a chat or a task over now, for the app to offer when a limit runs out.
type move struct {
	Engine string `json:"engine"` // "" is Claude
	Model  string `json:"model"`
	Name   string `json:"name"`
	Low    bool   `json:"low,omitempty"` // too little left for a task (spare.go)
}

// moves are the agents that are signed in and have something left of their limits, each with the model it would
// start on. Never one that takes money: that the user picks themselves.
func moves() []move {
	out := []move{}
	for _, a := range currentAgents() {
		if a.State != agentReady {
			continue
		}
		engine := a.ID
		if engine == agentClaude {
			engine = ""
		}
		models := []string{firstModel(engine)}
		if engine == engineAntigravity { // its Gemini and its Claude have a limit each
			for _, m := range antigravityModels() {
				models = append(models, m.Value)
			}
		}
		for _, m := range models {
			if m == "" && engine != "" {
				continue
			}
			if why, _ := unfit(m); why != "" || paid(m) {
				continue
			}
			if _, hit := limitOf(m); hit {
				continue
			}
			out = append(out, move{Engine: engine, Model: m, Name: doerLabel(m, "", engine), Low: lowOf(m) != nil})
			break
		}
	}
	return out
}

// isLimit: the error is a used-up limit, of whichever agent.
func isLimit(failed string) bool { return failed != "" && limitError.MatchString(failed) }

// noteLimit marks an answer that a limit broke off, with when it's back if that's known. Caller holds c.mu.
func (c *Chat) noteLimit(turn *Item) {
	if turn.Limit = isLimit(turn.Error); !turn.Limit || turn.Until > 0 {
		return
	}
	if until, hit := limitOf(c.meta.Model); hit {
		turn.Until = until.Unix()
		if turn.GoesOn > 0 { // it waits already, for a time that wasn't known
			turn.GoesOn = goesOnAt(turn.Until)
		}
	}
}

// modelLabel names a model as the menu does: "Sonnet 5.5", "DeepSeek Flash".
func modelLabel(model, engine string) string {
	for _, m := range slices.Concat(availableModels(), codexModels(), agNames(), goPicked, ocModels) {
		if m.Value == model && m.Value != "default" {
			return m.Name
		}
	}
	if model == "" {
		if engine == "opencode" {
			return "a model on OpenCode"
		}
		if engine == engineCodex {
			return "Codex"
		}
		if engine == engineAntigravity {
			return "Antigravity"
		}
		return "Claude"
	}
	return strings.TrimPrefix(strings.TrimPrefix(ocModelID(model), cxPrefix), agPrefix)
}
