package main

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

// A task that isn't being done is asked by one it waits for (relayTask), and answers at once, whatever the queue does
// (hgm-wyuscv; the user, Dec 25, of two tasks of different projects that waited for each other: "do we have a deadlock
// here by any chance?"). Until then the question only put it back in the queue, and it goes alone: both projects would
// have stood for an hour or two for want of one sentence.
//
// It's done as a talk with the user is (task_talk.go): in the task's own session, which can't write to the project
// meanwhile, not counted among those at once. The task stays as it was: it waits on, for the rest of what it asked for. If the
// answer takes work here (`lunokod task go`) it goes on in its turn; if only the user can tell (`lunokod task blocked`),
// they're asked. If it says nothing, the question comes to it again as its turn does, so it's never lost.

// Answering is another task's question that this one is at.
type Answering struct {
	At   int64  `json:"at"` // unix ms
	Link string `json:"link,omitempty"`
	Item string `json:"item,omitempty"` // in the task's conversation, once it's sent
	Done bool   `json:"done,omitempty"` // answered, or the other one isn't needed any more
	Go   bool   `json:"go,omitempty"`   // the agent: it has to work for it
	Ask  string `json:"ask,omitempty"`  // the agent: only the user can tell
}

const (
	quickItem  = "qa-" // + the link's ID, the reply, the try: the question, to the task's session
	quickTries = 2
)

// asking is the question for the one that waits, not passed on yet, -1 if there's none.
func (l *Link) asking() int {
	n := len(l.Replies) - 1
	if l.Closed > 0 || l.Kind != linkNeed || n < 0 || l.Replies[n].How != "asks" || l.Replies[n].Sent ||
		!slices.ContainsFunc(l.Tasks, func(t LinkTask) bool { return strings.HasPrefix(t.Told, "asks") }) {
		return -1
	}
	return n
}

// answersNow has the task answer a question that came to it, if that's possible now. wait: it's at one already, or will
// be in a moment, so nothing else is told to it. Caller holds c.mu.
func (c *Chat) answersNow(t *Todo, links []Link) (wait bool) {
	if t.Running {
		return false
	}
	if t.Answering != nil {
		return true
	}
	i := slices.IndexFunc(links, func(l Link) bool { n := l.asking(); return n >= 0 && l.Replies[n].Quick < quickTries })
	if i < 0 || t.Failed || t.answered() || !t.Sent || getChat(t.Room) == nil || c.atWork(t.Room) || c.auto().Paused {
		return false
	}
	if _, hit := taskLimit(c.modelFor(*t)); hit || t.Talking != nil {
		return true
	}
	l := links[i]
	editLink(l.ID, func(l *Link) {
		if n := l.asking(); n >= 0 {
			l.Replies[n].Quick++
		}
	})
	t.Answering = &Answering{At: time.Now().UnixMilli(), Link: l.ID}
	log.Printf("chat %s: task %s answers a question of another project, out of turn", c.meta.ID[:8], t.Key)
	c.todosChanged()
	go c.takeQuestion(t.ID)
	return true
}

// takeQuestion sends it to the task's conversation. No lock held.
func (c *Chat) takeQuestion(id string) {
	if !serving.TryRLock() { // stopping: after the start (resumeAnswering)
		return
	}
	defer serving.RUnlock()
	c.autoMu.Lock() // the session is got ready as a task's is
	defer c.autoMu.Unlock()
	c.mu.Lock()
	i := c.todoAt(id)
	if i < 0 || c.todos[i].Answering == nil || c.todos[i].Running || c.deleted {
		if i >= 0 {
			c.todos[i].Answering = nil
		}
		c.mu.Unlock()
		return
	}
	t := &c.todos[i]
	l, _ := linkByID(t.Answering.Link)
	n := l.asking()
	if n < 0 { // it was answered elsewhere, or is gone
		t.Answering = nil
		c.todosChanged()
		c.mu.Unlock()
		return
	}
	now := *t
	r := c.roomFor(&now)
	t.Room, t.Sent = now.Room, now.Sent
	in := messageIn{ClientID: fmt.Sprintf("%s%s-%d-%d", quickItem, l.ID, n, l.Replies[n].Quick)}
	item := *t.Answering
	item.Item = "u-" + in.ClientID
	t.Answering = &item
	main := c.mainDir()
	c.mu.Unlock()

	go stepLinks() // the other one's page says so
	r.settleIn(canGuard(), 0)
	r.mu.Lock()
	back := now.Sent && r.meta.Started
	r.meta.Task = id
	r.mu.Unlock()
	msg := newsOf([]Link{l})
	in.Text, in.From, in.note = msg.text, msg.from, questionNote(now, l, back, main)
	r.whenUp(c, func(err error) {
		status, resp := 500, any(err)
		if err == nil {
			status, resp = r.sayFirst(in)
		}
		if status != 200 {
			log.Printf("chat %s: task %s didn't get the question: %v", c.meta.ID[:8], now.Key, resp)
			go c.endAnswering(id, fmt.Sprint(status), true) // not under autoMu
			return
		}
		if l.Replies[n].Quick < 2 {
			c.heard(id, msg)
		}
	})
}

// answerTurnEnded: a turn ended in the conversation of this task. No lock held.
func (c *Chat) answerTurnEnded(task, failed string) {
	c.mu.Lock()
	id := ""
	if of := c.anyTask(task); of != nil && of.Room != "" {
		for _, t := range c.todos {
			if t.Answering != nil && t.Room == of.Room {
				id = t.ID
			}
		}
	}
	c.mu.Unlock()
	if id != "" {
		c.endAnswering(id, failed, false)
	}
}

// endAnswering puts down what came of it. lost: it never got there, or the server ended. No lock held.
func (c *Chat) endAnswering(id, failed string, lost bool) {
	c.mu.Lock()
	i := c.todoAt(id)
	if i < 0 || c.todos[i].Answering == nil {
		c.mu.Unlock()
		return
	}
	t, a := &c.todos[i], *c.todos[i].Answering
	if r := getChat(t.Room); r != nil && !lost {
		r.mu.Lock()
		on := r.find(a.Item) == nil || slices.Contains(r.queued, a.Item) // still on its way
		r.mu.Unlock()
		if on {
			c.mu.Unlock()
			return
		}
	}
	t.Answering = nil
	how, stops := "said nothing", false
	switch {
	case a.Ask != "" && !t.answered(): // else the user has just said something: that goes first, with the question
		how, stops = "asks on", true
		if t.asksPermit() {
			a.Ask = permitReport(*t, a.Ask)
		}
		l, _ := linkByID(a.Link)
		newsOf([]Link{l}).told() // it knows of the question
		if up, ok := relayTo(t.ID); ok && t.Skipped == "" {
			c.relayTask(i, a.Ask, up)
		} else {
			t.Parked, t.Relay = false, ""
			c.tell(newsAsks, *t, a.Ask)
			c.blockTask(i, a.Ask, false)
			c.notifyTask("blocked", c.todos[i], a.Ask, a.Ask)
		}
	case a.Done && !a.Go:
		how = "answered"
	case (lost || failed != "") && !a.Go && !a.Done: // once more, soon
		how = "broke off: " + failed
	default:
		if a.Go {
			how = "has to work for it"
		}
		editLink(a.Link, func(l *Link) {
			if n := l.asking(); n >= 0 {
				l.Replies[n].Quick = quickTries
			}
		})
		if t.Parked {
			c.wake(id)
		}
	}
	log.Printf("chat %s: task %s, asked by another project: %s", c.meta.ID[:8], c.todos[c.todoAt(id)].Key, how)
	c.todosChanged()
	if stops {
		c.showOutcome(id)
	}
	c.mu.Unlock()
	go stepLinks()
	c.autoStep() // it may have waited for this to end
}

// wake puts a task that waited back in the queue, before those not begun. Caller holds c.mu.
func (c *Chat) wake(id string) {
	c.askedFirst(id)
	i := c.todoAt(id)
	c.unblock(i)
	c.todos[i].Go = true
	c.todosChanged()
	c.stepSoon()
}

// answeringCommand is what the session says while it's at another task's question. false: it's about something else.
func (c *Chat) answeringCommand(r *Chat, how string, req localRequest) (out string, err error, ours bool) {
	if slices.Contains([]string{"show", "list", "add"}, how) {
		return "", nil, false
	}
	c.mu.Lock()
	i := slices.IndexFunc(c.todos, func(t Todo) bool { return t.Answering != nil && t.Room == r.meta.ID })
	if i < 0 {
		c.mu.Unlock()
		return "", nil, false
	}
	t := c.todos[i]
	talks := t.Talking != nil // the user has written meanwhile: that's what the rest is about
	me := LinkSide{Chat: c.meta.ID, Project: c.folderKey(), Name: c.name(), Task: t.ID, Key: t.Key, Title: t.name()}
	c.mu.Unlock()
	if talks && !slices.Contains([]string{"answer", "drop", "agreed"}, how) {
		return "", nil, false
	}
	note := func(f func(a *Answering)) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if i := c.todoAt(t.ID); i >= 0 && c.todos[i].Answering != nil {
			a := *c.todos[i].Answering
			f(&a)
			c.todos[i].Answering = &a
			c.todosChanged()
		}
	}
	const end = " End your turn now with one short sentence."
	l, _ := linkByID(t.Answering.Link)
	asker := func() bool { return len(l.Tasks) > 0 && strings.EqualFold(l.Tasks[0].Key, req.Key) }
	switch how {
	case "answer":
		heard := newsOf([]Link{l})
		if _, err = c.answerNeeded(t, me, req); err != nil {
			return "", err, true
		}
		if asker() {
			heard.told()
			note(func(a *Answering) { a.Done, a.Ask = true, "" })
		}
		return "Passed on: " + req.Key + " goes on with it, and this task as before." + end, nil, true
	case "drop":
		if out, err = c.dropNeed(t, req.Key); err != nil {
			return "", err, true
		}
		note(func(a *Answering) { a.Done, a.Go = a.Done || asker(), true }) // nothing may be left to wait for
		return out + " This task goes on in its turn." + end, nil, true
	case "agreed":
		out, err = c.agree(t, req.Text)
		return out, err, true
	case "go":
		if t.Skipped != "" {
			return "", errors.New("this task waits for the user's answer, so it can't go on now. Answer the question if you can; if it takes the user, lunokod task blocked with one question that holds both"), true
		}
		note(func(a *Answering) { a.Go = true })
		return "Noted. Change nothing yet: this task goes on in its turn, before those not begun, with the project open for writing, and has the question again then." + end, nil, true
	case "blocked":
		text, need, err := r.takeReport(req.Text, t.asksPermit(), &t, c.meta.Project)
		if err != nil {
			return "", err, true
		}
		if req.Text = text; need != nil {
			c.mu.Lock()
			if i := c.todoAt(t.ID); i >= 0 {
				c.todos[i].Need = need
			}
			c.mu.Unlock()
		}
		note(func(a *Answering) { a.Ask = clipReport(req.Text, maxReport) })
		return "Noted: it's asked once your turn is over, and this task goes on with the answer." + end, nil, true
	case "wait":
		if !t.Answering.Done {
			return "", fmt.Errorf("%s waits for your answer first: lunokod task answer %s", cmp.Or(l.askerKey(), "the other task"), l.askerKey()), true
		}
		return "It waits already." + end, nil, true
	}
	return "", errors.New("this task isn't being done now, you're only answering another task's question. If the answer takes work here: lunokod task go, and end your turn"), true
}

func (l Link) askerKey() string {
	if len(l.Tasks) == 0 {
		return ""
	}
	return l.Tasks[0].Key
}

// questionNote goes with the question. back: the session has the task; else it gets it here.
func questionNote(t Todo, l Link, back bool, main string) string {
	key := l.askerKey()
	stands := "waits for others' work"
	switch {
	case t.Skipped != "":
		stands = "waits for the user's answer to what you asked them"
	case t.Relay != "":
		stands = "waits for an answer from the task it's done for"
	case !t.Parked:
		stands = "waits for its turn"
	}
	s := fmt.Sprintf("This message is from the app, with a question of another agent: the one that does the task %s of the project %s, which your task %s (%q) asked for. It can't go on without an answer. Your task isn't being done now, it %s, and stays so: you are only asked. %s\n", key, l.To.Name, t.Key, t.name(), stands, notUser)
	s += "- If you know it, or the user has agreed to it for this matter, answer right now: lunokod task answer " + key + " <<'EOF' … EOF. That one goes on with it at once.\n"
	s += "- Change nothing: no edits, no commits, nothing installed, sent or published. You're in the project's own folder, " + main + ", closed to you for writing; your unfinished work, if there is any, is where you left it (a branch can be read with git show). Read what you need for the answer, not for long.\n"
	if t.Skipped == "" {
		s += "- If the answer takes work in this project first: lunokod task go. This task then goes on in its turn, and has the question again.\n"
		s += "- If only the user can tell: lunokod task blocked, a short report with one question that holds all you still need from them, on standard input; then pass their words on.\n"
	} else {
		s += "- If only the user can tell: lunokod task blocked, a short report on standard input, with one question that holds both this and what you had asked them; it takes the place of the former one. Then pass their words on.\n"
	}
	s += "- If that work isn't needed any more: lunokod task drop " + key + ".\n"
	s += "- Then end your turn with one short sentence. No lunokod task done, no steps."
	if !back {
		s += "\n\nYour task, as it was given:\n" + t.Text
	}
	return "<lunokod-note>\n" + s + "\n</lunokod-note>"
}

// resumeAnswering: the server ended meanwhile. What the agent had said by then holds; else it's asked again.
func resumeAnswering() {
	for _, c := range allChats() {
		var ids []string
		c.mu.Lock()
		for _, t := range c.todos {
			if t.Answering == nil {
				continue
			}
			ids = append(ids, t.ID)
			if r := getChat(t.Room); r != nil {
				r.mu.Lock()
				r.meta.Cut = nil // it isn't its work that was cut off
				r.mu.Unlock()
			}
		}
		c.mu.Unlock()
		for _, id := range ids {
			c.endAnswering(id, "the server stopped", true)
		}
	}
}

// ---- how the other end stands, for the app ----

// now is that in a word: running, answering, waits, you, failed, held, or why it doesn't start (stands).
func (a taskAt) now() string {
	switch {
	case a.over():
		return ""
	case a.answering:
		return "answering"
	case a.running:
		return "running"
	case a.how == "asks", a.how == "" && a.parked:
		return "waits"
	case a.how == "blocked":
		return "you"
	case a.how == "failed":
		return "failed"
	case a.how == "paused", a.how == "held":
		return "held"
	}
	return cmp.Or(a.stands, "queued")
}

// noteEnds writes down on the link how both ends stand, for each other's page: no chat's lock is taken with another's.
func (l Link) noteEnds(from taskAt, to []taskAt) {
	asks := func(a taskAt) string {
		if a.how == "asks" && a.relay == l.ID {
			return clip(theQuestion(a.text), 400)
		}
		return ""
	}
	same := l.FromNow == from.now()
	for i, a := range to {
		same = same && l.Tasks[i].Now == a.now() && l.Tasks[i].Asks == asks(a)
	}
	if same {
		return
	}
	editLink(l.ID, func(l *Link) {
		l.FromNow = from.now()
		for i, a := range to {
			l.Tasks[i].Now, l.Tasks[i].Asks = a.now(), asks(a)
		}
	})
	l.show()
}

// stands is why a task that's to go on, or was asked for, doesn't start yet: hold (the list is), alone (it goes alone, and
// waits for the others to end), one (the one under way goes alone), folder and merging (finished, to be merged after the one in
// the project's folder itself, or the one that merges now), place (all are taken), busy (not begun yet: the computer is overloaded, load.go), "" when it's only its turn. Caller holds c.mu.
func (c *Chat) stands(t Todo) string {
	switch {
	case c.tooBusy != "" && t.ID == c.tooBusy && !t.Running && t.Skipped == "":
		return "busy"
	case t.Running || t.Skipped != "" || t.Waits != "" || t.Parked && !t.asked() || !t.asked() && !(t.Auto && t.begun()):
		return ""
	case c.auto().Paused && !t.asked():
		return "hold"
	case t.toMerge() && c.inFolder() != nil:
		return "folder"
	case t.toMerge() && !c.mergeOpen():
		return "merging"
	case t.aside() || c.atOnce() == 1:
		if c.full(t.aside()) {
			return "place"
		}
		return ""
	case t.Alone && c.doing(false)+c.away() > 0:
		return "alone"
	}
	if f := c.unjoined(); f != nil && f.Why == "alone" {
		return "one"
	}
	if c.full(false) {
		return "place"
	}
	return ""
}

// begun: it was worked on already, and goes on.
func (t Todo) begun() bool { return t.Sent }
