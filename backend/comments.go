package main

import (
	"slices"
	"strconv"
	"strings"
)

// Comments as the app shows them, the same under a question and on a task's page (hgm-bhm8v2): what was said, by whom and when, and
// between it what happened. For a task it's its whole history, nothing is kept twice: the user, Dec 27, wanted to see "what the task was at
// first, and how we have changed it now", so what a chat passed on and what the text was before belong to it.
type Comment struct {
	ID      string     `json:"id"`
	At      int64      `json:"at"`
	By      Author     `json:"by"`
	Kind    string     `json:"kind"` // say | ask | report | failed | edit | event | step
	Text    string     `json:"text,omitempty"`
	Ru      string     `json:"text_ru,omitempty"`
	Was     string     `json:"was,omitempty"`   // edit: before; Text is after
	With    *Attached  `json:"with,omitempty"`  // what came with it
	State   string     `json:"state,omitempty"` // of the user's: queued, failed
	Passed  bool       `json:"passed,omitempty"`
	Decided bool       `json:"decided,omitempty"` // the user's word that decided it
	Event   *TaskEvent `json:"event,omitempty"`
}

// maxText of a comment: a report is maxReport at most.
const maxText = maxReport + 4000

// itemComments is what was said under an item of the chat. Caller holds c.mu.
func (c *Chat) itemComments(root string) []Comment {
	out := []Comment{}
	me := c.chatAuthor()
	for it := range c.backward() {
		if it.ID == root {
			break
		}
		if it.Thread != root && it.Answers != root || it.Parent != "" {
			continue
		}
		cm := Comment{ID: it.ID, At: it.TS.UnixMilli(), By: me, Kind: "say", Text: it.forApp().Text}
		switch it.Kind {
		case "text":
			if it.State == "streaming" || strings.TrimSpace(cm.Text) == "" {
				continue
			}
			cm.Text, _ = splitReplies(cm.Text)
		case "user":
			cm.By, cm.Decided = Author{Kind: auUser}, it.Answers == root
			if it.State == "queued" || it.State == "failed" {
				cm.State = it.State
			}
			if n := len(it.Images) + len(it.Files) + len(it.Secrets); n > 0 {
				cm.With = &Attached{Pictures: len(it.Images), Files: it.Files, Secrets: len(it.Secrets)}
			}
		case "notice":
			cm.By, cm.Kind, cm.Ru = Author{Kind: auApp}, "event", russian(it.Text)
		default:
			continue
		}
		out = append(out, cm)
	}
	slices.Reverse(out)
	return out
}

// taskComments is all that was said and done about a task, the oldest first. Caller holds c.mu.
func (c *Chat) taskComments(t *Todo) []Comment {
	out := []Comment{}
	engine := ""
	if m, _ := c.doer(*t); m != "" {
		engine = engineOf(m)
	}
	for _, e := range t.Events {
		if e.Kind == evStarted && e.Text != "" && e.Text != "here" {
			engine = e.Text
			break
		}
	}
	for i, e := range t.Events {
		if e.Kind == evStarted {
			engine = cmp0(e.Text)
		}
		cm := Comment{ID: strconv.Itoa(i) + "-" + strconv.FormatInt(e.At, 36), At: e.At, By: e.author(t, engine), Kind: "say", Text: clip(e.Text, maxText), With: e.With}
		switch e.Kind {
		case evSaid, evReplied:
		case evAnswered:
			cm.Decided, cm.Passed = true, cm.By.Kind != auUser && cm.By.Kind != auUnknown
		case evPassed:
			cm.Passed = true
		case evAsked:
			cm.Kind = "ask"
		case evDone:
			cm.Kind = "report"
		case evFailed:
			cm.Kind, cm.By, cm.Ru = "failed", Author{Kind: auApp}, russian(e.Text)
		case evStep:
			cm.Kind = "step"
		case evEdited:
			cm.Kind, cm.Was = "edit", clip(e.Was, maxText)
		default:
			ev := e
			ev.By, ev.Was, ev.Text = nil, "", clip(keysOnce(ev.Text), maxEntry)
			cm.Kind, cm.Text, cm.Event = "event", "", &ev
		}
		out = append(out, cm)
	}
	return out
}

func cmp0(engine string) string {
	if engine == "" || engine == "here" {
		return "claude"
	}
	return engine
}

// commentsOf: GET /api/chats/:id/comments?item= or ?todo=.
func commentsOf(id, item, todo string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if item != "" {
		return 200, map[string]any{"comments": c.itemComments(item)}
	}
	t := c.anyTask(todo)
	if t == nil {
		return 404, errBody("No such task")
	}
	return 200, map[string]any{"comments": c.taskComments(t)}
}

// ---- from before the author was kept ----

// learnAuthors finds out, once, who wrote the answers and changes that tasks have from before Dec 27: those a chat passed on are in its
// conversation, as commands. Where the conversation doesn't reach back so far it stays unknown.
func (c *Chat) learnAuthors() {
	hq := chatOf("")
	type said struct {
		by  Author
		cmd string
		at  int64
	}
	var cmds []said
	from := int64(0) // both conversations are there from then on
	look := func(c *Chat) {
		c.mu.Lock()
		defer c.mu.Unlock()
		by := c.chatAuthor()
		if len(c.items) > 0 {
			from = max(from, c.items[0].TS.UnixMilli())
		}
		for _, it := range c.items {
			if it.Kind != "tool" {
				continue
			}
			if s := string(it.Input); strings.Contains(s, "lunokod task answer") || strings.Contains(s, "lunokod task edit") {
				cmds = append(cmds, said{by, askWhat(it), it.TS.UnixMilli()})
			}
		}
	}
	c.mu.Lock()
	skip := c.meta.Authors || !c.ofProject() || c.isPlanning() || c.isRoom()
	c.mu.Unlock()
	if skip {
		return
	}
	look(c)
	if hq != nil && hq != c {
		look(hq)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for i := range list {
			t := &list[i]
			was := ""
			t.Events = slices.Clone(t.Events) // copies of the task are about
			for j := range t.Events {
				e := &t.Events[j]
				if e.Kind == evEdited {
					if e.Was == "" {
						e.Was = was
					}
					was = e.Text
				}
				if e.By != nil || e.Kind != evAnswered && e.Kind != evEdited {
					continue
				}
				head := strings.TrimSpace(clip(strings.TrimSpace(e.Text), 60))
				head = strings.TrimSpace(strings.TrimSuffix(strings.Split(head, "\n")[0], "…"))
				for _, x := range cmds {
					if x.at > e.At-10*60e3 && x.at < e.At+60e3 && strings.Contains(strings.ToLower(x.cmd), strings.ToLower(t.Key)) && strings.Contains(x.cmd, head) {
						by := x.by
						e.By = &by
						break
					}
				}
				if e.By == nil && e.At > from && from > 0 {
					e.By = &Author{Kind: auUser}
				}
			}
		}
	}
	c.meta.Authors = true
	c.saveTasks()
	c.scheduleSave()
}

// fromTalk: this answer without an author was said in a talk and turned out to be the decision (answeredBy), so it's the user's. An
// answer given outright to a task that waits is followed by its start; one that the agent replies to before the task has started was a
// comment. If another comment stands right before it, the reply may be to that one, and it isn't told.
func fromTalk(events []TaskEvent, i int) bool {
	if e := events[i]; e.Kind != evAnswered || e.By != nil || i == 0 || events[i-1].Kind == evSaid || i+1 == len(events) || events[i+1].Kind != evReplied {
		return false
	}
	for _, e := range slices.Backward(events[:i]) {
		if e.reports() || e.Kind == evWaits {
			return true
		}
		if e.Kind == evStarted {
			return false // to a session at work: a chat may have passed it on
		}
	}
	return false
}

// signTalks gives the user back the decisions from talks that were saved without an author (hgm-be5fqp: Dec 27's version did it too),
// in the tasks and in the inbox's history. At every start: it finds nothing once they're signed. No lock held.
func (c *Chat) signTalks() {
	type word struct{ task, text string }
	var signed []word
	c.mu.Lock()
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for i := range list {
			t := &list[i]
			for j := range t.Events {
				if fromTalk(t.Events, j) {
					t.Events = slices.Clone(t.Events)
					t.Events[j].By = &Author{Kind: auUser}
					signed = append(signed, word{t.ID, t.Events[j].Text})
				}
			}
		}
	}
	if len(signed) > 0 {
		c.saveTasks()
	}
	c.mu.Unlock()
	if len(signed) == 0 {
		return
	}
	inbox.mu.Lock()
	defer inbox.mu.Unlock()
	readInbox()
	for i := range inbox.History {
		e := &inbox.History[i]
		if e.Chat == c.meta.ID && e.Who != nil && e.Who.Kind == auUnknown && slices.Contains(signed, word{e.Task, e.Answer}) {
			e.Who = nil
		}
	}
	saveInbox()
}
