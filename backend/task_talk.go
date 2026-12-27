package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

// A talk with the agent of a task that isn't being done: it waits for the user's decision, didn't go through, or is
// done (the user, Dec 25: "I'm not in the context… I want to talk to it before I give an answer"). Until then any word
// was the answer, and the task went to work on it.
//
// The ready answers are the decision (answerTask); what's written is a talk. The agent answers at once, whatever the
// queue does, in the task's own session, which can't write to the project meanwhile (as a task that changes nothing,
// lanes.go), and the task stays as it was. Whether the words are a question or the decision the agent tells itself:
// `hegemon task go`, and the task is taken up as after a ready answer; `hegemon task blocked`, and its question is
// another one from then on. No switch for that in the app: nobody wants to choose it before each word.
//
// To the session at work the words go as they did (answerTask), and what the agent says first after them is shown
// on the task's page as its answer (replied).

// TaskTalk is what the user said that the agent hasn't answered yet.
type TaskTalk struct {
	At    int64     `json:"at"` // unix ms
	Words []talkSay `json:"words,omitempty"`
	Go    bool      `json:"go,omitempty"`    // the agent: they have decided
	Ask   string    `json:"ask,omitempty"`   // the agent: what it asks from now on
	Tries int       `json:"tries,omitempty"` // sent again after a restart
}

type talkSay struct {
	Item string `json:"item"` // in the task's conversation
	Text string `json:"text,omitempty"`
}

const (
	talkTries = 2
	talkStuck = time.Minute // idle, and no answer was noted
)

const talkLost = "Not answered: the server stopped. Send it again"

// sayTodo: POST /api/chats/:id/saytodo, as answertodo: the user writes on the task's page.
func sayTodo(id string, body json.RawMessage) (int, any) {
	var in struct {
		messageIn
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		return 400, errBody("bad request")
	}
	in.talk = true
	return answerTask(id, in.ID, in.messageIn)
}

// anyTask is an open or finished task by its ID. Caller holds c.mu.
func (c *Chat) anyTask(id string) *Todo {
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for i := range list {
			if list[i].ID == id {
				return &list[i]
			}
		}
	}
	return nil
}

// talks: the user's words to it are a talk, not an answer.
func (t *Todo) talks() bool {
	return t != nil && !t.Running && (t.Skipped != "" || t.Done > 0 || t.awaitsRun()) && !t.answered() && !t.Cancelled
}

// talkingIn: somebody is being answered in this conversation, which can't write to the project meanwhile. Caller holds c.mu.
func (c *Chat) talkingIn(room string) bool {
	has := func(t Todo) bool { return (t.Talking != nil || t.Answering != nil) && t.Room == room }
	return room != "" && (slices.ContainsFunc(c.todos, has) || slices.ContainsFunc(c.doneTodos, has))
}

// atWork: tasks are being done in this conversation. Caller holds c.mu.
func (c *Chat) atWork(room string) bool {
	return room != "" && slices.ContainsFunc(c.todos, func(t Todo) bool { return t.Running && t.Room == room })
}

// talkOn notes the user's words and takes them to the agent. m has them with what's attached. Caller holds c.mu.
func (c *Chat) talkOn(t *Todo, m messageIn, with *Attached) {
	t.AnswerID = m.ClientID
	t.event(evSaid, m.Text)
	t.Events[len(t.Events)-1].With = with
	talk := TaskTalk{At: time.Now().UnixMilli()}
	if t.Talking != nil {
		talk = *t.Talking
	}
	talk.Words = append(slices.Clone(talk.Words), talkSay{Item: "u-" + m.ClientID, Text: m.Text})
	t.Talking = &talk
	c.todosChanged()
	go c.takeWord(t.ID, m)
}

// takeWord sends the user's words to the task's conversation. No lock held.
func (c *Chat) takeWord(id string, m messageIn) {
	if !serving.TryRLock() { // stopping: after the start (resumeTalks)
		return
	}
	defer serving.RUnlock()
	c.autoMu.Lock() // the session is got ready as a task's is
	defer c.autoMu.Unlock()
	c.mu.Lock()
	t := c.anyTask(id)
	if t == nil || t.Talking == nil || c.deleted {
		c.mu.Unlock()
		return
	}
	shared := c.atWork(t.Room)
	now, r := *t, getChat(t.Room)
	if !shared {
		if t.Done > 0 {
			now.Model, now.Effort = c.onceMore(now)
		}
		r = c.roomFor(&now)
		t.Room, t.Sent = now.Room, now.Sent
	}
	main := c.mainDir()
	c.mu.Unlock()

	in := m
	if !strings.HasPrefix(strings.TrimSpace(m.Text), "/") {
		in.note = sharedTalkNote(now)
	}
	if !shared {
		r.settleIn(canGuard(), 0)
		r.mu.Lock()
		back := now.Sent && r.meta.Started
		r.meta.Task = id
		r.mu.Unlock()
		if in.note != "" {
			in.note = talkNote(now, back, main)
		}
	}
	in.paths = lend(r.meta.ID, m.ClientID, m.paths)
	if shared {
		r.awaitReply("u-"+m.ClientID, id)
	}
	if status, resp := r.send(in); status != 200 {
		why := fmt.Sprint(status)
		if e, ok := resp.(map[string]string); ok {
			why = e["error"]
		}
		c.mu.Lock()
		if t := c.anyTask(id); t != nil {
			c.talkOver(t, "", why)
		}
		c.mu.Unlock()
		go c.afterTalk(id) // it takes autoMu
	}
}

// settleIn has the conversation opened in the project's folder, or in a copy of it, able to write there or not.
// Under autoMu, no other lock.
func (r *Chat) settleIn(readOnly bool, copy int) {
	r.endRoom(func(p *claudeProc) bool { return p.readOnly == readOnly && p.copy == copy })
	r.mu.Lock()
	defer r.mu.Unlock()
	from := r.projectDir()
	r.meta.ReadOnly, r.meta.Copy = readOnly, copy
	if r.meta.Started && r.meta.Engine == "" { // the others take the new folder when it's opened
		moveSession(r.session(), from, r.projectDir())
	}
	r.scheduleSave()
}

// ---- the agent's answer ----

// saidSince is what the agent said after this message: the longest of it, since the rest is "let me look" and "done".
// Caller holds c.mu of the conversation.
func (r *Chat) saidSince(item, not string) string {
	best := ""
	for it := range r.backward() {
		if it.ID == item {
			break
		}
		if it.Kind != "text" || it.Parent != "" {
			continue
		}
		if body, _ := splitReplies(it.Text); len(body) > len(best) && strings.TrimSpace(body) != strings.TrimSpace(not) {
			best = strings.TrimSpace(body)
		}
	}
	return best
}

// talkTurnEnded: a turn ended in the conversation of this task, or it broke off. What was said there is the answer to
// those who wait for one. No lock held.
func (c *Chat) talkTurnEnded(task, failed string, stopped bool) {
	c.mu.Lock()
	of := c.anyTask(task)
	if of == nil || of.Room == "" {
		c.mu.Unlock()
		return
	}
	room := of.Room
	var ids []string
	for _, t := range slices.Concat(c.todos, c.doneTodos) {
		if t.Talking != nil && t.Room == room {
			ids = append(ids, t.ID)
		}
	}
	r := getChat(room)
	if r == nil || len(ids) == 0 {
		c.mu.Unlock()
		return
	}
	for _, id := range ids {
		t := c.anyTask(id)
		talk := *t.Talking
		r.mu.Lock()
		var left []talkSay // on their way to it
		first := ""
		for _, w := range talk.Words {
			if it := r.find(w.Item); it == nil || slices.Contains(r.queued, w.Item) {
				left = append(left, w)
			} else if first == "" {
				first = w.Item
			}
		}
		text := ""
		if first != "" {
			text = r.saidSince(first, failed)
		}
		r.mu.Unlock()
		if first == "" {
			continue
		}
		why := failed
		if stopped {
			why = "Stopped"
		}
		c.talkOver(t, text, why)
		if len(left) > 0 && t.Talking == nil {
			t.Talking = &TaskTalk{At: time.Now().UnixMilli(), Words: left}
			c.todosChanged()
		}
	}
	c.mu.Unlock()
	for _, id := range ids {
		c.afterTalk(id)
	}
}

// talkOver puts down the agent's answer, or why there's none, and what follows from it: another question, or the
// decision (Go stays till afterTalk). Caller holds c.mu.
func (c *Chat) talkOver(t *Todo, text, why string) {
	talk := t.Talking
	if talk == nil {
		return
	}
	t.Talking = nil
	c.countTalk(t)
	asks := talk.Ask != "" && t.Skipped != ""
	decided := talk.Go && t.talks()
	switch {
	case text != "":
		t.event(evReplied, clip(text, maxReport))
	case !asks && !decided:
		if why == "" {
			why = "No answer came"
		}
		t.event(evSilent, why)
	}
	if asks {
		if t.asksPermit() {
			talk.Ask = permitReport(*t, talk.Ask)
		}
		t.Failed = false
		t.Skipped, t.Replies = splitReplies(talk.Ask)
		t.Skipped = strings.TrimSpace(t.Skipped)
		t.event(evAsked, t.Skipped)
		c.tell(newsTalked, *t, t.Skipped)
	}
	if decided {
		t.Talking = &TaskTalk{At: talk.At, Words: talk.Words, Go: true}
	} else if text != "" {
		c.notifyTask("reply", *t, text, text)
	}
	log.Printf("chat %s: task %s: talked with the user (answered: %v, asks anew: %v, decided: %v)", c.meta.ID[:8], t.Key, text != "", asks, decided)
	c.todosChanged()
}

// countTalk adds what a talk has taken to the last run. Caller holds c.mu.
func (c *Chat) countTalk(t *Todo) {
	if n := len(t.Runs) - 1; n >= 0 {
		if cost, ok := roomCost(t.Room); ok {
			t.Runs[n].Cost = max(t.Runs[n].Cost, cost-t.Runs[n].CostFrom)
		}
	}
}

// afterTalk: the user has decided, so the agent said: their words are the answer. No lock held.
func (c *Chat) afterTalk(id string) {
	c.mu.Lock()
	t := c.anyTask(id)
	words := []string(nil)
	if t != nil && t.Talking != nil && t.Talking.Go {
		for _, w := range t.Talking.Words {
			words = append(words, w.Text)
		}
		t.Talking = nil
	}
	c.mu.Unlock()
	if words != nil {
		text := strings.TrimSpace(strings.Join(words, "\n\n"))
		if text == "" {
			text = "Go on." // it was only something attached, which the session has
		}
		if status, resp := answerTask(c.meta.ID, id, messageIn{Text: text, decided: true}); status != 200 {
			log.Printf("chat %s: a talk's decision: %v", c.meta.ID[:8], resp)
		}
	}
	c.autoStep() // it may have waited for the talk to end
}

// ---- answers from a session at work ----

// awaitReply: what the agent says next after this message is its answer on the task's page.
func (r *Chat) awaitReply(item, task string) {
	r.mu.Lock()
	r.awaiting = append(r.awaiting, talkSay{Item: item, Text: task})
	r.mu.Unlock()
}

// replied looks whether a text just finished answers the user's words. Caller holds c.mu of the conversation.
func (r *Chat) replied(it *Item) {
	if len(r.awaiting) == 0 || it.Kind != "text" || it.State != "done" || it.Parent != "" || strings.TrimSpace(it.Text) == "" {
		return
	}
	at, tasks := r.index[it.ID], []string(nil)
	r.awaiting = slices.DeleteFunc(slices.Clone(r.awaiting), func(w talkSay) bool {
		i, ok := r.index[w.Item]
		if !ok || i > at || slices.Contains(r.queued, w.Item) {
			return false
		}
		if !slices.Contains(tasks, w.Text) {
			tasks = append(tasks, w.Text)
		}
		return true
	})
	c, body := getChat(r.meta.Of), it.Text
	if c == nil {
		return
	}
	if b, _ := splitReplies(body); strings.TrimSpace(b) != "" {
		body = strings.TrimSpace(b)
	}
	for _, id := range tasks {
		go c.repliedTo(id, body)
	}
}

func (c *Chat) repliedTo(id, text string) {
	c.mu.Lock()
	if t := c.anyTask(id); t != nil && t.Talking != nil {
		c.talkOver(t, text, "")
	} else if t != nil && t.Running {
		t.event(evReplied, clip(text, maxReport))
		c.notifyTask("reply", *t, text, text)
		c.todosChanged()
	}
	c.mu.Unlock()
	c.afterTalk(id)
}

// ---- what the agent may say of it ----

// talkCommand is `hegemon task go` and `hegemon task blocked` from a session that talks with the user. false: the
// command is about the work, not the talk.
func (c *Chat) talkCommand(r *Chat, how string, req localRequest) (answer string, err error, ours bool) {
	if !slices.Contains([]string{"go", "blocked", "done", "step", "stop", "merge", "land", "wait", "take", "leave"}, how) {
		return "", nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	room := r.meta.ID
	var with []*Todo
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for i := range list {
			if t := &list[i]; t.Talking != nil && t.Room == room && (req.Key == "" || strings.EqualFold(t.Key, strings.TrimSpace(req.Key))) {
				with = append(with, t)
			}
		}
	}
	work := c.atWork(room)
	if t := c.findTask(req.Key); work && how == "go" && len(with) == 0 && t.talks() && t.Room == room {
		// It answered first, and that was taken for the whole of it.
		if said := t.lastSaid(); said != "" {
			t.Talking = &TaskTalk{At: time.Now().UnixMilli(), Words: []talkSay{{Text: said}}, Go: true}
			go c.afterTalk(t.ID)
			return "Noted: " + t.Key + " is taken up again after this session's work, not now. Go on with your own.", nil, true
		}
	}
	if work && how != "go" && (req.Key == "" || len(with) == 0) {
		return "", nil, false
	}
	switch {
	case len(with) == 0 && how == "go":
		return "", errors.New("`go` is for when the user, in a talk about a task that isn't being done, has decided. Nobody waits for that now"), true
	case len(with) == 0:
		return "", nil, false
	case len(with) > 1:
		return "", fmt.Errorf("say which task: hegemon task %s <ID>", how), true
	}
	t := with[0]
	talk := *t.Talking
	switch how {
	case "go":
		talk.Go = true
		t.Talking = &talk
		c.todosChanged()
		if work {
			return "Noted: " + t.Key + " is taken up again after this session's work, not now. Tell the user so in a sentence, and go on with your own.", nil, true
		}
		return "Noted. Change nothing yet: tell the user in a sentence what you'll do, and end your turn. The app then takes " + t.Key + " up again in this session, with the project open for writing.", nil, true
	case "blocked":
		if t.Skipped == "" {
			return "", errors.New("this task is done and waits for nothing: answer the user in your message. If they want something more done, hegemon task go"), true
		}
		text, need, err := r.takeReport(req.Text, t.asksPermit())
		if err != nil {
			return "", err, true
		}
		if req.Text = text; need != nil {
			t.Need = need
		}
		talk.Ask, talk.Go = clipReport(req.Text, maxReport), false
		t.Talking = &talk
		c.todosChanged()
		return "Noted: the task's page shows this question once your turn is over. Answer the user in your message, and end your turn.", nil, true
	}
	return "", errors.New("this task isn't being done now, you're only talking about it with the user. If their words are the decision, or ask for work: hegemon task go, and end your turn; it's taken up again right after"), true
}

const noQuestion = "the user sees no question to answer. End the report with one concrete question, a short paragraph of its own with a question mark, clear without the rest of the text (it names the thing and what is proposed, not \"this\" or \"the second option\"); after it, if short answers will do, only the list of them (- → ...)"

// lastSaid is the user's words in the talk since the last report, "" if they've said nothing. Caller holds c.mu.
func (t *Todo) lastSaid() string {
	for _, e := range slices.Backward(t.Events) {
		if e.Kind == evSaid {
			return cmp.Or(e.Text, "Go on.")
		}
		if e.reports() {
			break
		}
	}
	return ""
}

// talkNote goes with the user's words. back: the session has the task; else it gets it here.
func talkNote(t Todo, back bool, main string) string {
	how, stays := "is done", "It stays done"
	if t.Skipped != "" {
		how, stays = "waits for their decision on what you asked them", "It goes on waiting"
		if t.Failed {
			how, stays = "didn't go through and stands still", "It stays so"
		}
	}
	if t.Skipped == "" && t.Done == 0 {
		how, stays = "waits for a command that you left running", "It goes on waiting, and the command goes on running"
	}
	s := fmt.Sprintf("The user writes to you about the task %s (%q), which %s. This is a talk before anything is decided. %s until they decide, and they read your answer on the task's page, often on a phone. They may have forgotten what it was about.\n", t.Key, t.name(), how, stays)
	s += "- Answer in one message, short and in plain words, in their language: what they ask, what it means for them, what you advise and why. No quick replies in it: your question and its ready answers stay on the page.\n"
	s += "- Change nothing now: no edits, no commits, nothing installed, bought, sent or published. You're in the project's own folder, " + main + ", closed to you for writing; your unfinished work, if there is any, is where you left it (a branch can be read with git show). Read and look up what you need for the answer.\n"
	s += "- If their words are the decision, or ask for work (\"the first one\", \"yes, go on\", \"then make it blue\"): hegemon task go. Then tell them in a sentence what you'll do, and end your turn; right after it the task is taken up again in this session, and you can write in the project. If you can't tell whether they have decided, don't guess: answer, and ask.\n"
	if t.asksPermit() {
		s += permitTalk
	}
	if t.awaitsRun() {
		s += "- How it goes: hegemon task runs, and the end of its output. Only if they want it stopped: hegemon task halt <r1>. The task then goes on by itself.\n"
	}
	if t.Skipped != "" {
		s += "- If after what was said the question is another one, or the answers to it: hegemon task blocked, with the new report on standard input. The page then shows that one.\n"
	}
	s += "- Nothing else is reported in a talk: no hegemon task done, no steps. A piece of work that isn't part of this task: hegemon task add, if they want it."
	if !back {
		s += "\n\nThe task as the user gave it:\n" + t.Text
		if t.Skipped != "" {
			s += "\n\nWhat was reported on it last:\n" + t.Skipped
		} else if t.Result != "" {
			s += "\n\nWhat came of it:\n" + t.Result
		}
	}
	return "<hegemon-note>\n" + s + "\n</hegemon-note>"
}

// sharedTalkNote: the session is at work on other tasks.
func sharedTalkNote(t Todo) string {
	permit := ""
	if t.asksPermit() {
		permit = "\n" + permitTalk
	}
	return fmt.Sprintf(`<hegemon-note>
The user writes to you about the task %s (%q) of this session, which isn't being done now: it %s. Answer them first, in one message of its own, short and plain: they read it on that task's page. Then go on with what you're doing.%s If their words are the decision on it, or ask for work: hegemon task go %s; it's taken up again after this session's work, so begin nothing of it now.
</hegemon-note>`, t.Key, t.name(), map[bool]string{true: "waits for their decision", false: "is done"}[t.Skipped != ""], permit, t.Key)
}

// ---- after a restart, and when something got lost ----

// resumeTalks: the server ended before the agent had answered: it's asked again.
func resumeTalks() {
	for _, c := range allChats() {
		type again struct {
			id string
			m  messageIn
		}
		var send []again
		var over []string
		c.mu.Lock()
		for _, t := range slices.Concat(c.todos, c.doneTodos) {
			if t.Talking == nil {
				continue
			}
			t := c.anyTask(t.ID)
			if t.Talking.Go {
				over = append(over, t.ID)
				continue
			}
			if c.atWork(t.Room) { // that goes on by itself (goOn), and its turn's end brings the answer
				continue
			}
			talk := *t.Talking
			talk.Tries++
			t.Talking = &talk
			if talk.Tries > talkTries {
				c.talkOver(t, "", talkLost)
				continue
			}
			r := getChat(t.Room)
			for _, w := range talk.Words {
				m := messageIn{Text: w.Text, ClientID: strings.TrimPrefix(w.Item, "u-")}
				if r != nil {
					r.mu.Lock()
					r.meta.Cut = nil // what it was cut off in is said anew
					if it := r.item(w.Item); it != nil {
						m = r.sentAgain(it)
						r.del(w.Item)
					}
					r.mu.Unlock()
				}
				send = append(send, again{t.ID, m})
			}
			c.scheduleSave()
		}
		c.saveTasks()
		c.mu.Unlock()
		for _, id := range over {
			c.afterTalk(id)
		}
		if len(send) > 0 {
			go func() {
				for _, s := range send {
					c.takeWord(s.id, s.m)
				}
			}()
		}
	}
}

// watchTalks: an answer that was never noted mustn't leave a task talking for good. No lock held.
func (c *Chat) watchTalks() {
	c.mu.Lock()
	var stuck []string
	for _, t := range slices.Concat(c.todos, c.doneTodos) {
		since := int64(0)
		if t.Talking != nil {
			since = t.Talking.At
		} else if t.Answering != nil {
			since = t.Answering.At
		}
		if since == 0 || time.Since(time.UnixMilli(since)) < talkStuck {
			continue
		}
		if r := getChat(t.Room); r != nil {
			r.mu.Lock()
			if !r.busy() && len(r.queued)+len(r.heldBack) == 0 && time.Since(r.lastUse) > talkStuck {
				stuck = append(stuck, t.ID)
			}
			r.mu.Unlock()
		}
	}
	c.mu.Unlock()
	for _, id := range stuck {
		c.answerTurnEnded(id, "")
		c.talkTurnEnded(id, "", false)
	}
}

// ---- for the page ----

// TalkLine is a part of what was said since the agent's last report, in its order: the task's page shows it so.
type TalkLine struct {
	At   int64     `json:"at"`
	Kind string    `json:"kind"` // an event's: asked, failed or done (the report), said, answered, passed, replied, silent
	Text string    `json:"text,omitempty"`
	With *Attached `json:"with,omitempty"`
	Who  string    `json:"who,omitempty"`
}

// thread is what the page shows under the task's text, from the last report on, or from the start of the work under way; rest is
// the timeline without it. nil if there's only the report, which the task has itself: Skipped or Result.
func (t Todo) thread() (out []TalkLine, rest []TaskEvent) {
	from := -1
	for i, e := range t.Events {
		switch e.Kind {
		case evStarted:
			from = i + 1
		case evAsked, evFailed, evDone:
			if from >= 0 && !slices.ContainsFunc(t.Events[from:i], TaskEvent.reports) {
				from = i
			}
		}
	}
	if from < 0 || t.Relay != "" || t.Cancelled {
		return nil, t.Events
	}
	rest = slices.Clone(t.Events[:from])
	said := false
	for _, e := range t.Events[from:] {
		l := TalkLine{At: e.At, Kind: e.Kind, Text: e.Text, With: e.With, Who: e.Who}
		switch {
		case e.reports():
			rest = append(rest, e)
		case slices.Contains([]string{evSaid, evAnswered, evPassed, evReplied, evSilent}, e.Kind):
			said = true
		default:
			rest = append(rest, e)
			continue
		}
		out = append(out, l)
	}
	if !said {
		return nil, t.Events
	}
	if t.Skipped != "" || t.Done > 0 { // the last report is there whole already
		for i := len(out) - 1; i >= 0; i-- {
			if k := out[i].Kind; k == evAsked || k == evFailed || k == evDone {
				out[i].Text = ""
				break
			}
		}
	}
	return out, rest
}

func (e TaskEvent) reports() bool { return e.Kind == evAsked || e.Kind == evFailed || e.Kind == evDone }
