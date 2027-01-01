package main

import (
	"cmp"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The inbox (hgm-bhm8v2; the user, Dec 27: "let's make an inbox in the app… full context… everything from all projects"): what
// waits for the user, wherever it was asked, and the few things they have to know.
//
// What's open isn't kept: it's read each time from where it lives, the chats' questions, the requests for a permission, the tasks that need
// the user, a list that stopped. So an answer given anywhere closes it everywhere, and nothing can stay here that's no longer asked there.
// Kept is the history (inbox.json): an entry that's gone from there goes into it, with how it ended; and the notices, which live nowhere else.

// Entry is a line of the inbox.
type Entry struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"` // question | ask | task | stopped | notice | signin
	Need      string    `json:"need"` // decide | allow | do | know
	At        int64     `json:"at"`   // unix ms
	Chat      string    `json:"chat"`
	Project   string    `json:"project"`
	ProjectRu string    `json:"project_ru,omitempty"`
	Topic     bool      `json:"topic,omitempty"`
	Item      string    `json:"item,omitempty"` // in the chat: a jump there
	Task      string    `json:"task,omitempty"`
	Key       string    `json:"key,omitempty"`
	Title     string    `json:"title,omitempty"` // the task's
	Failed    bool      `json:"failed,omitempty"`
	Question  string    `json:"question"`
	Ru        string    `json:"question_ru,omitempty"`
	Replies   []string  `json:"replies,omitempty"`
	Brief     *Brief    `json:"brief,omitempty"`
	Pictures  []Picture `json:"pictures,omitempty"` // question_pictures.go
	Command   string    `json:"command,omitempty"`  // what would run
	SignIn    string    `json:"signin,omitempty"`   // the agent to sign in to (agent_login.go)
	By        Author    `json:"by"`
	Comments  int       `json:"comments,omitempty"`
	Busy      bool      `json:"busy,omitempty"` // a comment is being answered

	Closed int64   `json:"closed,omitempty"` // unix ms
	How    string  `json:"how,omitempty"`
	Answer string  `json:"answer,omitempty"` // the user's words, or whose
	Who    *Author `json:"who,omitempty"`    // answered, if not the user
	Why    string  `json:"why,omitempty"`
	WhyRu  string  `json:"why_ru,omitempty"`
}

// How an entry ended.
const (
	closedAnswered = "answered"
	closedAllowed  = "allowed"
	closedDenied   = "denied"
	closedDropped  = "dropped" // put away by the user
	closedTaken    = "taken"   // by the agent, with why
	closedGone     = "gone"    // it's no longer needed, as the server knows
	closedRead     = "read"
)

const (
	maxHistory  = 500
	inboxAtOnce = 50
)

type ending struct {
	how, text string
	at        int64
}

var inbox struct {
	run sync.Mutex // one inboxNow at a time, before any chat's mu

	mu      sync.Mutex // after a chat's
	read    bool
	closing map[string]ending
	inboxFile
}

type inboxFile struct {
	Open    []Entry  `json:"open"` // as it was last: what's gone since has ended
	History []Entry  `json:"history"`
	Notices []Entry  `json:"notices"`         // not read yet
	Taken   []string `json:"taken,omitempty"` // the client_ids of answers from notifications, the latest last (note_answer.go)
}

func inboxPath() string { return filepath.Join(stateDir, "inbox.json") }

func questionEntry(chat, item string) string { return "q/" + chat + "/" + item }

func askEntry(chat, item string) string { return "a/" + chat + "/" + item }

func (t *Todo) entry(chat string) string {
	return "t/" + chat + "/" + t.ID + "/" + time.UnixMilli(t.asking()).Format("20060102150405.000")
}

// readInbox: caller holds inbox.mu.
func readInbox() {
	if inbox.read {
		return
	}
	inbox.read, inbox.closing = true, map[string]ending{}
	data, err := os.ReadFile(inboxPath())
	if err == nil {
		err = json.Unmarshal(data, &inbox.inboxFile)
	}
	if err != nil && !os.IsNotExist(err) {
		log.Printf("%s can't be read: %v", inboxPath(), err)
	}
}

// saveInbox: what the disk doesn't take is written later (late.go). Caller holds inbox.mu.
func saveInbox() {
	keepFile(inboxPath(), mustJSON(inbox.inboxFile), "the inbox", lateInbox, func() *Chat { return chatOf("") })
}

// entryClosed notes how it ends, a moment before it's gone from where it lives. Callers may hold a chat's mu.
func (c *Chat) entryClosed(id, how, text string) {
	inbox.mu.Lock()
	defer inbox.mu.Unlock()
	readInbox()
	inbox.closing[id] = ending{how, text, time.Now().UnixMilli()}
}

func (c *Chat) entry() Entry {
	e := Entry{Chat: c.meta.ID, Project: c.name(), Topic: c.isTopic(), By: c.chatAuthor()}
	if ru := c.nameRu(); ru != e.Project {
		e.ProjectRu = ru
	}
	return e
}

// entries is what's open in the chat. Caller holds c.mu.
func (c *Chat) entries() (out []Entry) {
	if c.isRoom() || c.deleted || c.meta.Archived {
		return nil
	}
	for _, q := range c.meta.Questions {
		e := c.entry()
		e.ID, e.Kind, e.Need, e.At, e.Item = questionEntry(c.meta.ID, q.ID), "question", needDecide, q.At, q.ID
		e.Question, e.Replies, e.Brief = q.Text, q.Replies, q.Brief.bare()
		e.Pictures = q.pictures()
		if q.Brief.ask() != nil {
			e.Ru = russian(q.Text)
		}
		if q.Brief != nil && q.Brief.Kind != "" && q.Brief.Kind != needKnow {
			e.Need = q.Brief.Kind
		}
		e.Comments, e.Busy = c.threadState(q.ID)
		out = append(out, e)
	}
	for _, it := range c.items {
		if it.Kind != "ask" || it.State != "pending" && it.State != askHeld {
			continue
		}
		e := c.entry()
		e.ID, e.Kind, e.Need, e.At, e.Item = askEntry(c.meta.ID, it.ID), "ask", needAllow, it.TS.UnixMilli(), it.ID
		if it.Tool == "AskUserQuestion" {
			e.Need, e.Question = needDecide, askWhat(it)
		} else {
			e.Command = clip(askWhat(it), maxPermitShow)
			e.Question, e.Ru = "May the agent do this?", "Разрешить агенту этот шаг?"
			if it.Tool == "Bash" {
				e.Question, e.Ru = "May the agent run this command?", "Разрешить агенту эту команду?"
			}
			if it.Text != "" {
				e.Brief = &Brief{Happened: it.Text}
			}
		}
		e.Comments, e.Busy = c.threadState(it.ID)
		out = append(out, e)
	}
	for i := range c.todos {
		if e, ok := c.taskEntry(&c.todos[i]); ok {
			out = append(out, e)
		}
	}
	if a := c.auto(); a.Paused && a.Why != "" {
		e := c.entry()
		e.Kind, e.Need, e.By = "stopped", needDecide, Author{Kind: auApp}
		e.ID = "s/" + c.meta.ID + "/" + clip(safeName(a.Why), 40)
		if a.WhyAt > 0 { // an old notification's "Go on" isn't for a stop that came after it
			e.ID += "/" + strconv.FormatInt(a.WhyAt, 10)
		}
		e.Question, e.Ru = "The tasks stopped: "+a.Why, "Задачи остановились: "+russian(a.Why)
		for it := range c.backward() {
			if it.Kind == "notice" && strings.HasPrefix(it.Text, "The tasks stopped: ") {
				e.At, e.Item = it.TS.UnixMilli(), it.ID
				break
			}
		}
		out = append(out, e)
	}
	return out
}

// taskEntry: caller holds c.mu.
func (c *Chat) taskEntry(t *Todo) (Entry, bool) {
	if t.waitsForSignIn() != "" { // one line for all of them (loginEntries)
		return Entry{}, false
	}
	if t.Skipped == "" || t.Running || t.Relay != "" || t.answered() {
		return Entry{}, false
	}
	e := c.entry()
	e.ID, e.Kind, e.Need, e.At = t.entry(c.meta.ID), "task", needDecide, t.asking()
	e.Task, e.Key, e.Title, e.Failed = t.ID, t.Key, t.name(), t.Failed
	e.Question, e.Replies = theQuestion(t.Skipped), t.Replies
	model, _ := c.doer(*t)
	e.By = agentAuthor(engineOf(model))
	switch {
	case t.asksPermit():
		e.Need = needAllow
		var steps []string
		for _, p := range t.permits(permitOpen) {
			steps = append(steps, cmp.Or(strings.TrimSpace(p.str("command")), p.brief()))
		}
		e.Command = clip(strings.Join(steps, "\n\n"), maxPermitShow)
	case t.Failed:
		e.Question, e.Ru, e.By = t.Skipped, russian(t.Skipped), Author{Kind: auApp}
	}
	if t.Need != nil {
		b := *t.Need
		if a := b.ask(); a != nil {
			e.Question, e.Ru = keyIsNeeded+a.Name, russian(keyIsNeeded+a.Name)
		}
		if e.Brief, e.Pictures = b.bare(), b.Pictures; !t.asksPermit() && b.Kind != "" && b.Kind != needKnow {
			e.Need = b.Kind
		}
	} else if !t.Failed {
		body := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(t.Skipped), e.Question))
		if body != "" {
			e.Brief = &Brief{Happened: clip(body, 3000)}
		}
	}
	for _, x := range t.Events {
		if x.At >= e.At && slices.Contains([]string{evSaid, evReplied, evAnswered, evPassed}, x.Kind) {
			e.Comments++
		}
	}
	e.Busy = t.Talking != nil
	return e, true
}

// threadState counts what was said under a question, and whether the agent is at an answer. Caller holds c.mu.
func (c *Chat) threadState(id string) (n int, busy bool) {
	for it := range c.backward() {
		if it.ID == id {
			break
		}
		if it.Thread != id || it.Parent != "" || it.Kind != "user" && it.Kind != "text" {
			continue
		}
		if n++; n == 1 {
			busy = it.Kind == "user" && it.State != "failed" || it.State == "streaming"
		}
	}
	return n, busy && c.busy()
}

// inboxNow is what's open, the latest first, the notices after what waits for an answer. No lock held.
func inboxNow() []Entry {
	inbox.run.Lock()
	defer inbox.run.Unlock()
	open := []Entry{}
	for _, c := range append(allChats(), allTopics()...) {
		open = append(open, seen(c, "entries", c.entries)...)
	}
	open = append(open, loginEntries()...)
	slices.SortFunc(open, func(a, b Entry) int { return cmp.Or(cmp.Compare(b.At, a.At), strings.Compare(a.ID, b.ID)) })
	is := map[string]bool{}
	for _, e := range open {
		is[e.ID] = true
	}
	inbox.mu.Lock()
	readInbox()
	var gone []Entry
	for _, e := range inbox.Open {
		if !is[e.ID] {
			gone = append(gone, e)
		}
	}
	inbox.mu.Unlock()
	for i := range gone {
		gone[i].how() // it looks into the chat
	}
	inbox.mu.Lock()
	defer inbox.mu.Unlock()
	changed := len(gone) > 0 || !slices.EqualFunc(inbox.Open, open, func(a, b Entry) bool { return string(mustJSON(a)) == string(mustJSON(b)) })
	for _, e := range gone {
		if n, ok := inbox.closing[e.ID]; ok {
			e.How, e.Answer, e.Why, e.WhyRu, e.Closed, e.Who = n.how, "", "", "", n.at, nil
			if n.how == closedTaken {
				e.Why = n.text
			} else {
				e.Answer = clip(n.text, 2000)
			}
			delete(inbox.closing, e.ID)
		}
		inbox.keep(e)
	}
	if inbox.Open = open; changed {
		saveInbox()
	}
	return append(slices.Clone(open), inbox.Notices...)
}

// keep puts an ended entry into the history.
func (f *inboxFile) keep(e Entry) {
	e.Busy = false
	f.History = slices.DeleteFunc(f.History, func(o Entry) bool { return o.ID == e.ID })
	f.History = append([]Entry{e}, f.History...)
	f.History = f.History[:min(len(f.History), maxHistory)]
}

// how finds out why an entry is gone, where nobody has said it. No lock held.
func (e *Entry) how() {
	e.Closed, e.How = time.Now().UnixMilli(), closedGone
	because := func(s string) { e.Why, e.WhyRu = s, russian(s) }
	if e.Kind == "signin" {
		if because("Signed in again"); stateOf(e.SignIn) == agentOut {
			because("The sign-in has ended")
		}
		return
	}
	c := getChat(e.Chat)
	if c == nil {
		because("The chat was deleted")
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.meta.Archived {
		because("The project is in the archive")
		return
	}
	switch e.Kind {
	case "stopped":
		because("The tasks go on")
	case "question":
		because("The question isn't needed any more")
	case "ask":
		it := c.find(e.Item)
		switch {
		case it == nil:
			because("The question isn't needed any more")
		case it.State == "allowed":
			e.How = closedAllowed
		case it.State == "answered":
			e.How, e.Answer = closedAnswered, it.Answer
		case it.State == "denied":
			e.How, e.Answer = closedDenied, it.Answer
		default:
			because("The agent doesn't wait for it any more")
		}
	case "task":
		t := c.anyTask(e.Task)
		if t == nil {
			because("The task was deleted")
			return
		}
		for _, x := range t.since(e.At) {
			switch x.Kind {
			case evAnswered, evPassed:
				who := x.author(t, "")
				if e.How, e.Answer = closedAnswered, x.Text; who.Kind != auUser {
					e.Who = &who
				}
				if e.Need == needAllow {
					switch permitWord(x.Text, talkNone) {
					case permitAllowed:
						e.How = closedAllowed
					case permitDenied:
						e.How = closedDenied
					}
				}
				return
			case evAsked:
				because("The agent has asked it another way")
				return
			case evCancelled:
				because("The task was cancelled")
				return
			case evDone:
				because("The task is done")
				return
			}
		}
		because("The task goes on")
	}
}

// since is what came after the question asked at that time. By the events' order: an answer in the same millisecond was
// passed over, and stood in the history as "The task goes on". By the time only where the question isn't among them.
func (t *Todo) since(asked int64) []TaskEvent {
	for i, x := range slices.Backward(t.Events) {
		if x.At == asked && (x.Kind == evAsked || x.Kind == evFailed) {
			return t.Events[i+1:]
		}
	}
	var out []TaskEvent
	for _, x := range t.Events {
		if x.At > asked {
			out = append(out, x)
		}
	}
	return out
}

// ---- notices ----

func noticesSince(chat string, since time.Time) (n int) {
	inbox.mu.Lock()
	defer inbox.mu.Unlock()
	readInbox()
	for _, e := range slices.Concat(inbox.Notices, inbox.History) {
		if e.Kind == "notice" && e.Chat == chat && e.At > since.UnixMilli() {
			n++
		}
	}
	return n
}

// addNotice: caller holds c.mu.
func addNotice(c *Chat, it *Item, b Brief) {
	e := c.entry()
	e.ID, e.Kind, e.Need, e.At, e.Item, e.Question, e.Brief = "n/"+c.meta.ID+"/"+it.ID, "notice", needKnow, it.TS.UnixMilli(), it.ID, it.Text, b.bare()
	e.Pictures = b.Pictures
	ru := it.Text
	if b.Secret != nil { // our own words
		ru = russian(it.Text)
		e.Ru = ru
	}
	inbox.mu.Lock()
	readInbox()
	inbox.Notices = append([]Entry{e}, inbox.Notices...)
	saveInbox()
	inbox.mu.Unlock()
	notifyIf(true, pushNote{Chat: c.meta.ID, Entry: e.ID, Title: c.name(), TitleRu: c.nameRu(), Body: it.Text, BodyRu: ru, Shots: &noteShots{folder: c.meta.ID, list: b.Pictures}})
	listChanged()
}

// readNotice: POST /api/inbox/read {id}: the user has opened it.
func readNotice(body json.RawMessage) (int, any) {
	var in struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	inbox.mu.Lock()
	defer inbox.mu.Unlock()
	readInbox()
	if i := slices.IndexFunc(inbox.Notices, func(e Entry) bool { return e.ID == in.ID }); i >= 0 {
		e := inbox.Notices[i]
		e.How, e.Closed = closedRead, time.Now().UnixMilli()
		inbox.Notices = slices.Delete(slices.Clone(inbox.Notices), i, i+1)
		inbox.keep(e)
		saveInbox()
		listChanged()
	}
	return 200, map[string]bool{"ok": true}
}

// ---- for the app ----

// inboxRows goes with the list (listNow).
func inboxRows() any {
	rows := inboxNow()
	inbox.mu.Lock()
	defer inbox.mu.Unlock()
	last := int64(0) // the history has something new
	if len(inbox.History) > 0 {
		last = inbox.History[0].Closed
	}
	return map[string]any{"open": rows, "history": last}
}

// inboxPage: GET /api/inbox?before=<id>, what has ended, the latest first.
func inboxPage(before string) any {
	inbox.mu.Lock()
	defer inbox.mu.Unlock()
	readInbox()
	list := inbox.History
	if before != "" {
		if i := slices.IndexFunc(list, func(e Entry) bool { return e.ID == before }); i >= 0 {
			list = list[i+1:]
		} else {
			list = nil // it was the oldest and is no longer kept (maxHistory): there's nothing before it
		}
	}
	n := min(len(list), inboxAtOnce)
	return map[string]any{"rows": append([]Entry{}, list[:n]...), "more": len(list) > n}
}

// inboxEntry: GET /api/inbox/entry?id=, one of them with its comments, open or not: a notification leads there.
func inboxEntry(id string) (int, any) {
	var e *Entry
	for _, x := range inboxNow() {
		if x.ID == id {
			e = &x
			break
		}
	}
	if e == nil {
		inbox.mu.Lock()
		if i := slices.IndexFunc(inbox.History, func(x Entry) bool { return x.ID == id }); i >= 0 {
			x := inbox.History[i]
			e = &x
		}
		inbox.mu.Unlock()
	}
	if e == nil {
		return 404, errBody("It isn't in the inbox any more")
	}
	out := map[string]any{"entry": e}
	c := getChat(e.Chat)
	if c == nil {
		return 200, out
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e.Item != "" {
		if it := c.find(e.Item); it != nil {
			out["item"] = it.forApp().signed().wire("")
		}
		out["comments"] = c.itemComments(e.Item)
	} else if t := c.anyTask(e.Task); t != nil {
		out["comments"] = c.taskComments(t)
	}
	return 200, out
}
