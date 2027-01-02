package main

import (
	"cmp"
	"encoding/json"
	"log"
	"slices"
	"strings"
	"sync"
	"time"
)

// Answering right from a notification (hgm-jeecrj; docs/lock-screen.md). The note says what may be done with it: To, where the answer goes; Picks,
// the ready answers; Do. The phone sends that back by one call, whatever the matter is, since its app isn't there then, only a moment of
// time iOS gives it.
//
// Nothing is lost and nothing done twice: the phone keeps an answer until it hears that it's here, and sends it again under the same
// client_id, hours later if need be, also to a server started anew. So what was taken is remembered on the disk. A button that comes when the question is
// over isn't pressed: by then it may have been answered otherwise. Words of the user's own are passed on all the same.

// What a note's buttons are.
const (
	doPick  = "pick"  // Picks, and words of one's own
	doAllow = "allow" // Allow, Deny, and words
	doGo    = "go"    // the tasks go on
	doSay   = "say"   // only words
)

const maxPicks = 4 // iOS shows no more; a part of the answers would mislead, so then it's none

// asks makes the note one that can be answered.
func (n *pushNote) asks(do, to string, picks []string) {
	if n.Do, n.To = do, to; do != doPick {
		return
	}
	n.Picks = picks
	if len(picks) == 0 || len(picks) > maxPicks {
		n.Do, n.Picks = doSay, nil
	}
}

// answerTo is where words go that aren't about an entry of the inbox: c/ to the chat, w/ a talk on a task, k/ a comment.
func answerTo(kind string, ids ...string) string { return kind + "/" + strings.Join(ids, "/") }

type noteAnswer struct {
	To       string `json:"to"`
	ClientID string `json:"client_id"`
	Text     string `json:"text"`  // the user's own words, or the button's
	Pick     *int   `json:"pick"`  // which of Picks
	Allow    *bool  `json:"allow"` // allow, go
	// The agents the phone's user has agreed to; nil from an app before Dec 31. The note named the one of then, and another may work there by now.
	Agents []string `json:"agents"`
	Member string   `json:"by_member"` // as messageIn.Member
}

// hearer is the agent words sent to this place go to now. No lock held.
func (c *Chat) hearer(kind, id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if kind == "w" || kind == "t" {
		id, _, _ = strings.Cut(id, "/")
		if t := c.anyTask(id); t != nil {
			model, _ := c.doer(*t)
			return engineName(engineOf(model))
		}
	}
	return engineName(c.meta.Engine)
}

// maxTaken: how many answers' IDs are remembered.
const maxTaken = 300

var answeringNote sync.Mutex // one at a time: the same one may come twice at once

// answerFromNote: POST /api/inbox/answer.
func answerFromNote(body json.RawMessage) (int, any) {
	var in noteAnswer
	if json.Unmarshal(body, &in) != nil || in.ClientID == "" {
		return 400, errBody("bad request")
	}
	kind, rest, _ := strings.Cut(in.To, "/")
	chat, id, _ := strings.Cut(rest, "/")
	c := getChat(chat)
	if c == nil {
		return 404, errBody("No such chat")
	}
	answeringNote.Lock()
	defer answeringNote.Unlock()
	inbox.mu.Lock()
	readInbox()
	had := slices.Contains(inbox.Taken, in.ClientID)
	inbox.mu.Unlock()
	if had {
		return 200, map[string]bool{"ok": true}
	}
	in.Text = strings.TrimSpace(in.Text)
	button := in.Pick != nil || in.Allow != nil
	if !button && in.Text == "" {
		return 400, errBody("Empty answer")
	}
	if to := c.hearer(kind, id); in.Allow == nil && in.Agents != nil && !slices.Contains(in.Agents, to) {
		return 409, coded(whyNoConsent, errBody("Another agent works there by now, and you haven't agreed that it gets your words"))
	}
	var status int
	var resp any
	msg := messageIn{Text: in.Text, ClientID: in.ClientID, Member: in.Member}
	switch kind {
	case "c":
		status, resp = c.say(msg)
	case "w":
		msg.talk, msg.late = true, true
		status, resp = answerTask(chat, id, msg)
	case "k":
		status, resp = comment(chat, mustJSON(map[string]any{"question": id, "text": in.Text, "client_id": in.ClientID, "by_member": in.Member}))
	case "q", "a", "t", "s":
		status, resp = c.answerEntry(in, button, msg)
	default:
		return 400, errBody("bad request")
	}
	if status == 200 {
		inbox.mu.Lock()
		inbox.Taken = append(inbox.Taken, in.ClientID)
		inbox.Taken = inbox.Taken[max(0, len(inbox.Taken)-maxTaken):]
		saveInbox()
		inbox.mu.Unlock()
	}
	log.Printf("chat %s: an answer from a notification (%s): %d", chat[:min(8, len(chat))], kind, status)
	return status, resp
}

// answerEntry is answerFromNote for what's in the inbox. No lock held.
func (c *Chat) answerEntry(in noteAnswer, button bool, msg messageIn) (int, any) {
	chat := c.meta.ID
	c.mu.Lock()
	open := c.entries()
	i := slices.IndexFunc(open, func(e Entry) bool { return e.ID == in.To })
	var e Entry
	var ask *Item
	var picks []string
	if i >= 0 {
		if e = open[i]; e.Kind == "ask" {
			ask = c.find(e.Item)
			_, picks = askPicks(ask)
		} else {
			picks = e.Replies
		}
	}
	c.mu.Unlock()
	kind, rest, _ := strings.Cut(in.To, "/")
	_, id, _ := strings.Cut(rest, "/")
	over := func() (int, any) {
		if c.landed(kind, id, in) {
			return 200, map[string]bool{"ok": true}
		}
		return 409, coded(whyOver, errBody("This question is over already"))
	}
	if button && i < 0 {
		return over()
	}
	if in.Pick != nil {
		if n := *in.Pick; n < 0 || n >= len(picks) || in.Text != "" && in.Text != picks[n] { // asked anew in other words
			return over()
		}
		msg.Text = picks[*in.Pick]
	}
	switch {
	case kind == "s":
		if in.Allow == nil || !*in.Allow {
			return 400, errBody("bad request")
		}
		return switchAuto(chat, mustJSON(map[string]bool{"on": true}))
	case kind == "q" && in.Pick != nil:
		msg.Answers = id
		return c.send(msg)
	case kind == "q":
		msg.Shown = id
		return c.send(msg)
	case kind == "t":
		id, _, _ = strings.Cut(id, "/")
		if in.Allow != nil {
			word := permitDenied
			if msg.Text = "Don't allow"; *in.Allow {
				word, msg.Text = permitAllowed, "Allow"
			}
			for _, r := range picks { // in the words the question had
				if permitWord(r, talkNone) == word {
					msg.Text = r
					break
				}
			}
		}
		msg.talk, msg.late = i < 0, i < 0 // words of the user's own for a task that no longer asks, or asks something else by now
		return answerTask(chat, id, msg)
	case kind == "a" && in.Allow != nil:
		return answer(chat, mustJSON(map[string]any{"request_id": ask.RequestID, "allow": *in.Allow}))
	case kind == "a":
		if q, _ := askPicks(ask); q != "" {
			return answer(chat, mustJSON(map[string]any{"request_id": ask.RequestID, "allow": true, "answers": map[string]string{q: msg.Text}}))
		}
		return comment(chat, mustJSON(map[string]any{"question": id, "text": in.Text, "client_id": in.ClientID, "by_member": in.Member}))
	}
	return 400, errBody("bad request")
}

// landed: it's over by this very answer, whose note was lost with the server that took it. No lock held.
func (c *Chat) landed(kind, id string, in noteAnswer) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch kind {
	case "q":
		return c.find("u-"+in.ClientID) != nil
	case "t":
		id, _, _ = strings.Cut(id, "/")
		t := c.anyTask(id)
		return t != nil && t.AnswerID == in.ClientID
	case "a":
		it := c.find(id)
		return it != nil && in.Allow != nil && it.State == map[bool]string{true: "allowed", false: "denied"}[*in.Allow]
	case "s":
		return !c.auto().Paused
	}
	return false
}

// askPicks: an agent's own question card with one question of which one answer is chosen, and its answers; "" for anything else.
func askPicks(it *Item) (question string, picks []string) {
	if it == nil || it.Tool != "AskUserQuestion" {
		return "", nil
	}
	var in struct {
		Questions []struct {
			Question    string `json:"question"`
			MultiSelect bool   `json:"multiSelect"`
			Options     []struct {
				Label string `json:"label"`
			} `json:"options"`
		} `json:"questions"`
	}
	if json.Unmarshal(it.Input, &in); len(in.Questions) != 1 || in.Questions[0].MultiSelect {
		return "", nil
	}
	for _, o := range in.Questions[0].Options {
		picks = append(picks, o.Label)
	}
	return in.Questions[0].Question, picks
}

// ---- how the work goes, for the lock screen and the widget ----

// Glance is what a phone shows without its app being open.
type Glance struct {
	At      int64        `json:"at"`              // unix s
	Since   int64        `json:"since,omitempty"` // when this stretch of work began
	Working int          `json:"working"`         // tasks being done
	Talking int          `json:"talking"`         // chats that are answering
	Waiting int          `json:"waiting"`         // questions for the user
	Tasks   []glanceTask `json:"tasks,omitempty"` // the first of them, then of the chats
	Asks    []glanceAsk  `json:"asks,omitempty"`
}

type glanceTask struct {
	Chat    string `json:"chat"`
	Task    string `json:"task,omitempty"` // "": the chat itself is answering
	Project string `json:"project"`
	Title   string `json:"title,omitempty"`
	Step    string `json:"step,omitempty"`
	Since   int64  `json:"since,omitempty"` // unix s
}

type glanceAsk struct {
	Entry   string `json:"entry"`
	Chat    string `json:"chat"`
	Project string `json:"project"`
	Text    string `json:"text"`
}

const glanceRows = 3

// glanceNow is in the phone's language. No lock held.
func glanceNow(lang string) Glance {
	g := Glance{At: time.Now().Unix(), Since: workSince()}
	own := func(en, ru string) string { return ownIn(lang, en, ru) }
	var talks []glanceTask
	for _, c := range append(allChats(), allTopics()...) {
		if !c.lockSoon() {
			continue
		}
		if c.deleted || c.meta.Archived || c.isRoom() {
			c.mu.Unlock()
			continue
		}
		name := clip(own(c.name(), c.nameRu()), 40)
		for _, t := range c.todos {
			if !t.Running {
				continue
			}
			g.Working++
			row := glanceTask{Chat: c.meta.ID, Task: t.ID, Project: name, Title: clip(own(t.name(), t.nameRu()), 60)}
			if s := t.steps(); len(s) > 0 {
				row.Step = clip(oneLine(s[len(s)-1].Text), 90)
			}
			if n := len(t.Runs); n > 0 {
				row.Since = t.Runs[n-1].Started / 1000
			}
			g.Tasks = append(g.Tasks, row)
		}
		if c.busy() {
			g.Talking++
			talks = append(talks, glanceTask{Chat: c.meta.ID, Project: name})
		}
		c.mu.Unlock()
	}
	// The one that moved last is told of first; the order stays while nothing begins or ends.
	slices.SortStableFunc(g.Tasks, func(a, b glanceTask) int {
		return cmp.Or(cmp.Compare(b.Since, a.Since), strings.Compare(a.Task, b.Task))
	})
	slices.SortFunc(talks, func(a, b glanceTask) int { return strings.Compare(a.Chat, b.Chat) })
	g.Tasks = append(g.Tasks, talks...)
	g.Tasks = g.Tasks[:min(len(g.Tasks), glanceRows)]
	for _, e := range inboxNow() {
		if e.Need == needKnow {
			continue
		}
		if g.Waiting++; len(g.Asks) < glanceRows {
			g.Asks = append(g.Asks, glanceAsk{Entry: e.ID, Chat: e.Chat, Project: clip(own(e.Project, e.ProjectRu), 40), Text: clip(oneLine(own(e.Question, e.Ru)), 120)})
		}
	}
	return g
}

// fit is the glance made short enough for a push.
func (g Glance) fit(most int) []byte {
	for n := glanceRows; ; n-- {
		g.Tasks, g.Asks = g.Tasks[:min(len(g.Tasks), n)], g.Asks[:min(len(g.Asks), n)]
		if b := mustJSON(g); len(b) <= most || n == 0 {
			return b
		}
	}
}
