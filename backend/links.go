package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Links between chats and tasks of different projects (hgm-37gxkd; the user, Dec 25: "I want them to agree
// among themselves… it all hung and came to nothing"). A link is who asked whom for what:
//
//	handoff  a chat moved work to another project's chat: what comes of it goes back to that chat
//	ask      a task asked a chat something: its answer goes back to the task
//	need     a task asked for work in another project: a task there, which it waits for
//	wait     a task waits for one that was there already
//	given    the chat over all the projects put a task on a project's list
//	run      a task waits for a long command of its own (long.go)
//
// Nobody coordinates: the server does. stepLinks compares each link with how things stand (the task it's about,
// the chat asked), and what's new it writes down as a Reply and takes to whoever asked, waking a task that waits
// (Todo.Parked). It looks at the state rather than being told of events, so a restart or a crash loses nothing,
// and a task that failed, was stopped, held or deleted wakes the other as surely as one that's done.
//
// The matter belongs to the project where the user asked for it: a task done for another's asks that one, not
// the user (Todo.Relay), sends no notification, and gets the user's agreement (Agreed) passed down with it.
//
// Locks: linkStore is the innermost, nothing is locked under it; never two projects' chats at once.

const (
	linkHandoff = "handoff"
	linkAsk     = "ask"
	linkNeed    = "need"
	linkWait    = "wait"
	linkGiven   = "given" // planning_tasks.go
)

// LinkSide is a chat, or a task of its project.
type LinkSide struct {
	Chat    string `json:"chat,omitempty"`    // the project's chat, not the task's own conversation
	Project string `json:"project,omitempty"` // folderKey: finds the chat that came after a deleted one
	Name    string `json:"name,omitempty"`
	Task    string `json:"task,omitempty"` // Todo.ID
	Key     string `json:"key,omitempty"`
	Title   string `json:"title,omitempty"`
}

// LinkTask is a task that does what was asked for.
type LinkTask struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Title string `json:"title"`
	Told  string `json:"told,omitempty"` // its state as last told of; "" while it goes well
	Over  bool   `json:"over,omitempty"` // done or gone
	Now   string `json:"now,omitempty"`  // how it stands, and what it asks of the one that waits: for the app (noteEnds)
	Asks  string `json:"asks,omitempty"`
}

// Reply is a piece of news for whoever asked.
type Reply struct {
	At    int64  `json:"at"`
	How   string `json:"how"` // done | asks | blocked | failed | paused | held | cancelled | gone | late
	Key   string `json:"key,omitempty"`
	Title string `json:"title,omitempty"`
	Text  string `json:"text"`
	Sent  bool   `json:"sent,omitempty"`
	Quick int    `json:"quick,omitempty"` // times asked out of turn (links_asked.go)
}

type Link struct {
	ID      string     `json:"id"`
	Kind    string     `json:"kind"`
	Created int64      `json:"created"` // unix ms
	From    LinkSide   `json:"from"`
	To      LinkSide   `json:"to"`
	Text    string     `json:"text"`
	Note    string     `json:"note,omitempty"`   // handoff: what the agent there is told with it
	Agreed  string     `json:"agreed,omitempty"` // need: what the user agreed to for the whole matter
	Up      []string   `json:"up,omitempty"`     // need: the links the task that asks is itself done for
	Sent    bool       `json:"sent,omitempty"`   // ask: the chat has it
	Settled bool       `json:"settled,omitempty"`
	Told    string     `json:"told,omitempty"` // handoff: how the chat's own turn ended badly, once
	Tasks   []LinkTask `json:"tasks,omitempty"`
	Replies []Reply    `json:"replies,omitempty"`
	Late    int        `json:"late,omitempty"`     // times told that nothing comes
	Answers int        `json:"answers,omitempty"`  // need: given by the one that asked to the questions of the one that does it
	Tries   int        `json:"tries,omitempty"`    // of taking a reply
	Next    int64      `json:"next,omitempty"`     // not before then
	Closed  int64      `json:"closed,omitempty"`   // nothing more is expected
	FromNow string     `json:"from_now,omitempty"` // how the one that asked stands (noteEnds)
	Run     *LongRun   `json:"run,omitempty"`      // run
}

var (
	askWait  = 10 * time.Minute // for a chat's answer, while the task holds its place
	linkLong = 24 * time.Hour   // with no news at all: told once more, so that nothing hangs unsaid
)

const (
	linkKeep     = 30 * 24 * time.Hour
	maxAsks      = 5  // what a task may ask of others, since the user's last word on it
	maxAsksOf    = 20 // questions to one chat in a day
	maxRelayed   = 5  // questions of a task to the one it's done for, and its answers
	maxDepth     = 4  // a task for a task for a task…
	maxLinkTries = 6
	maxNews      = 8000
)

var linkStore struct {
	sync.Mutex
	dir  string
	byID map[string]*Link
}

func linksDir() string { return filepath.Join(stateDir, "links") }

// loadLinks: caller holds linkStore.
func loadLinks() {
	if linkStore.dir == linksDir() && linkStore.byID != nil {
		return
	}
	linkStore.dir, linkStore.byID = linksDir(), map[string]*Link{}
	files, _ := filepath.Glob(filepath.Join(linksDir(), "*.json"))
	old := time.Now().Add(-linkKeep).UnixMilli()
	for _, f := range files {
		data, err := os.ReadFile(f)
		var l Link
		if err == nil {
			err = json.Unmarshal(data, &l)
		}
		if err != nil || l.ID == "" {
			log.Printf("links: %s: %v", filepath.Base(f), err)
			continue
		}
		if l.Closed > 0 && l.Closed < old {
			os.Remove(f)
			continue
		}
		linkStore.byID[l.ID] = &l
	}
}

// writeLink: what the disk doesn't take is written later (late.go). Caller holds linkStore.
func writeLink(l *Link) {
	data, _ := json.MarshalIndent(l, "", " ")
	keepLink(l, data)
}

func keepLink(l *Link, data []byte) {
	chat := l.From.Chat
	keepFile(filepath.Join(linksDir(), l.ID+".json"), data, "link "+l.ID, lateTasks, func() *Chat { return getChat(chat) })
}

func addLink(l Link) {
	linkStore.Lock()
	defer linkStore.Unlock()
	loadLinks()
	linkStore.byID[l.ID] = &l
	writeLink(&l)
}

func dropLink(id string) {
	linkStore.Lock()
	defer linkStore.Unlock()
	loadLinks()
	if l := linkStore.byID[id]; l != nil {
		delete(linkStore.byID, id)
		keepLink(l, nil)
	}
}

// editLink changes one, and gives a copy of it as it is then.
func editLink(id string, f func(*Link)) Link {
	linkStore.Lock()
	defer linkStore.Unlock()
	loadLinks()
	l := linkStore.byID[id]
	if l == nil {
		return Link{}
	}
	f(l)
	writeLink(l)
	return l.copy()
}

func (l *Link) copy() Link {
	c := *l
	c.Tasks, c.Replies = slices.Clone(l.Tasks), slices.Clone(l.Replies)
	if l.Run != nil {
		c.Run = new(*l.Run)
	}
	return c
}

// linksWhere is copies, the oldest first.
func linksWhere(ok func(*Link) bool) []Link {
	linkStore.Lock()
	defer linkStore.Unlock()
	loadLinks()
	var out []Link
	for _, l := range linkStore.byID {
		if ok(l) {
			out = append(out, l.copy())
		}
	}
	slices.SortFunc(out, func(a, b Link) int {
		if a.Created != b.Created {
			return int(a.Created - b.Created)
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

func linkByID(id string) (Link, bool) {
	l := linksWhere(func(l *Link) bool { return l.ID == id })
	if len(l) == 0 {
		return Link{}, false
	}
	return l[0], true
}

func (l *Link) unsent() bool {
	return slices.ContainsFunc(l.Replies, func(r Reply) bool { return !r.Sent })
}

func (l *Link) does(task string) bool {
	return slices.ContainsFunc(l.Tasks, func(t LinkTask) bool { return t.ID == task })
}

// awaited is what the task waits for: its open links.
func awaited(task string) []Link {
	if task == "" {
		return nil
	}
	return linksWhere(func(l *Link) bool { return l.Closed == 0 && l.From.Task == task })
}

// neededBy is the open links another task asked for this one by.
func neededBy(task string) []Link {
	return linksWhere(func(l *Link) bool { return l.Closed == 0 && l.Kind == linkNeed && l.does(task) })
}

// neededTasks is those that another one waits for.
func neededTasks() map[string]bool {
	out := map[string]bool{}
	for _, l := range linksWhere(func(l *Link) bool { return l.Closed == 0 && (l.Kind == linkNeed || l.Kind == linkWait) }) {
		for _, t := range l.Tasks {
			out[t.ID] = out[t.ID] || !t.Over
		}
	}
	return out
}

// goesAhead: something waits for the task now, so it's done before those not begun. No lock held.
func (s LinkSide) goesAhead() {
	if c := s.chat(); c != nil {
		c.mu.Lock()
		c.askedFirst("")
		c.todosChanged()
		c.mu.Unlock()
	}
}

// A link's messages are told by their IDs, which stay when one is sent again (cut.go).
const (
	askItem   = "ln-" // + the link's ID: what's asked, to the chat
	replyItem = "re-" // + the link's ID: news, to who asked
)

func linkItem(itemID string) bool {
	return strings.HasPrefix(itemID, "u-"+askItem) || strings.HasPrefix(itemID, "u-"+replyItem)
}

// linkNotTaken: the agent didn't get a link's message after a restart. Who asked hears so; news is told again in a while, by
// stepLinks. No lock held.
func (c *Chat) linkNotTaken(it Item, why string) {
	if id, ok := strings.CutPrefix(it.ID, "u-"+askItem); ok {
		if l, ok := linkByID(id); ok && l.Closed == 0 && !l.Settled && len(l.Tasks) == 0 {
			l.close(func(l *Link) { l.add("failed", why, LinkTask{}) })
		}
		return
	}
	id, ok := strings.CutPrefix(it.ID, "u-"+replyItem)
	at := strings.LastIndex(id, "-")
	if !ok || at < 0 {
		return
	}
	first, err := strconv.Atoi(id[at+1:])
	if err != nil {
		return
	}
	next := time.Now().Add(time.Minute).UnixMilli()
	l := editLink(id[:at], func(l *Link) {
		for i := range l.Replies {
			if i >= first {
				l.Replies[i].Sent = false
			}
		}
		l.Next = next
	})
	if l.From.Task == "" {
		return
	}
	// The same message may have had the news of others in it, whose IDs it doesn't tell.
	for _, o := range linksWhere(func(o *Link) bool {
		n := len(o.Replies) - 1
		return o.ID != l.ID && o.From.Task == l.From.Task && n >= 0 && o.Replies[n].Sent && o.Replies[n].Text != "" && strings.Contains(it.Text, o.Replies[n].Text)
	}) {
		editLink(o.ID, func(o *Link) { o.Replies[len(o.Replies)-1].Sent, o.Next = false, next })
	}
}

// linksLeft: after a crash nothing was noted, and a link's message that wasn't taken yet stands there unanswered. No lock held.
func (c *Chat) linksLeft() {
	var left []Item
	c.mu.Lock()
	for _, it := range slices.Clone(c.items) {
		if it.Kind == "user" && it.State == "failed" && it.Error == serverStopped && linkItem(it.ID) && time.Since(it.TS) < 24*time.Hour &&
			(c.meta.Cut == nil || !slices.Contains(c.meta.Cut.Queued, it.ID)) {
			left = append(left, c.notTaken(it.ID, agentRefused)) // seen to, once
		}
	}
	c.mu.Unlock()
	for _, it := range left {
		c.linkNotTaken(it, "The server stopped before it was answered")
	}
}

// whyNot is what a request was refused with.
func whyNot(status int, resp any) string {
	if e, ok := resp.(map[string]string); ok {
		return e["error"]
	}
	return fmt.Sprint(status)
}

// ---- how things stand ----

func (s LinkSide) chat() *Chat {
	if c := getChat(s.Chat); c != nil {
		return c
	}
	for _, c := range allChats() { // the one that came after it
		c.mu.Lock()
		same := c.folderKey() == s.Project
		c.mu.Unlock()
		if same {
			return c
		}
	}
	return nil
}

// taskAt is how a task stands, for whoever waits for it. How is "" while it goes its way.
type taskAt struct {
	how, text, key, title, relay string
	stands                       string
	running, parked, answering   bool
}

func (a taskAt) over() bool { return a.how == "done" || a.how == "gone" || a.how == "cancelled" }

// stuck: it won't go on by itself, and the user hasn't been asked.
func (a taskAt) stuck() bool {
	return a.how == "failed" || a.how == "paused" || a.how == "held" || a.how == "gone" || a.how == "cancelled"
}

// stateOf: with no chat's lock held.
func (s LinkSide) stateOf(task string) taskAt {
	c := s.chat()
	if c == nil {
		return taskAt{how: "gone", text: "The chat was deleted"}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.todoAt(task)
	if i < 0 {
		if j := slices.IndexFunc(c.doneTodos, func(t Todo) bool { return t.ID == task }); j >= 0 {
			t := c.doneTodos[j]
			if t.Cancelled {
				return taskAt{how: "cancelled", text: cmp.Or(t.Result, "The task was cancelled"), key: t.Key, title: t.name()}
			}
			return taskAt{how: "done", text: t.Result, key: t.Key, title: t.name()}
		}
		return taskAt{how: "gone", text: "The task was deleted"}
	}
	t := c.todos[i]
	a := taskAt{key: t.Key, title: t.name(), running: t.Running, parked: t.Parked, relay: t.Relay, answering: t.Answering != nil, stands: c.stands(t)}
	switch {
	case t.Running:
	case t.Relay != "":
		a.how, a.text = "asks", t.Asked
	case t.Skipped != "" && t.Failed:
		a.how, a.text = "failed", t.Skipped
	case t.Skipped != "":
		a.how, a.text = "blocked", t.Skipped
	case t.asked():
	case c.auto().Paused:
		a.how, a.text = "paused", "The tasks there are on hold"
		if why := c.auto().Why; why != "" {
			a.text = "The tasks there stopped: " + why
		}
	case t.Waits != "":
		a.how, a.text = "held", "It continues a task that needs the user"
	case !t.Auto && !t.Parked:
		a.how, a.text = "held", "It waits for the user to start it"
	}
	return a
}

// circle: whether waiting for the task `to` comes back to the task `me`. No chat's lock held.
func circle(me string, to LinkSide, task string) bool {
	seen := map[string]bool{}
	var walk func(s LinkSide, id string) bool
	walk = func(s LinkSide, id string) bool {
		if id == me {
			return true
		}
		if id == "" || seen[id] {
			return false
		}
		seen[id] = true
		for _, l := range awaited(id) {
			for _, t := range l.Tasks {
				if !t.Over && walk(l.To, t.ID) {
					return true
				}
			}
		}
		c := s.chat()
		if c == nil {
			return false
		}
		c.mu.Lock()
		var before []string
		if i := c.todoAt(id); i >= 0 && !c.todos[i].Running {
			t := c.todos[i]
			before = append(before, t.Waits, t.After)
			if t.Follows && !t.Ready && t.After == "" && i > 0 {
				before = append(before, c.todos[i-1].ID)
			}
		}
		c.mu.Unlock()
		return slices.ContainsFunc(before, func(b string) bool { return walk(s, b) })
	}
	return walk(to, task)
}

// ---- the server's step ----

var linkStep sync.Mutex // one at a time

// stepLinks takes every open link where it can go. With no lock held.
func stepLinks() {
	if !serving.TryRLock() { // stopping: after the start
		return
	}
	defer serving.RUnlock()
	linkStep.Lock()
	defer linkStep.Unlock()
	if restarting.Load() {
		return
	}
	for _, l := range linksWhere(func(l *Link) bool { return l.Closed == 0 }) {
		switch l.Kind {
		case linkAsk:
			stepAsk(l)
		case linkRun:
			stepRun(l)
		default:
			stepTasks(l)
		}
	}
	told := map[string]bool{}
	for _, l := range linksWhere((*Link).unsent) {
		if l.From.Task == "" {
			tellChat(l)
		} else if !told[l.From.Task] {
			told[l.From.Task] = true
			tellTask(l.From)
		}
	}
}

func (l *Link) add(how, text string, t LinkTask) {
	l.Replies = append(l.Replies, Reply{At: time.Now().UnixMilli(), How: how, Key: t.Key, Title: t.Title, Text: cutReport(text, maxNews, cutHere)})
	l.Tries, l.Next = 0, 0
}

// close: nothing more comes of it. The apps showed it on both sides.
func (l Link) close(f func(*Link)) {
	editLink(l.ID, func(l *Link) {
		if f != nil {
			f(l)
		}
		l.Closed = time.Now().UnixMilli()
	})
	l.show()
}

// show sends the tasks of both sides to the apps again.
func (l Link) show() {
	for i, s := range []LinkSide{l.From, l.To} {
		if i == 1 && l.Kind == linkRun {
			break
		}
		if c := s.chat(); c != nil && (i == 0 || s.Project != l.From.Project) {
			c.mu.Lock()
			c.showTasks()
			c.emitTodos()
			c.mu.Unlock()
		}
	}
}

// unanswered marks what's still to be told as told: nobody is there to hear it.
func (l *Link) unheard() {
	for i := range l.Replies {
		l.Replies[i].Sent = true
	}
}

func stepAsk(l Link) {
	from := l.From.stateOf(l.From.Task)
	to := l.To.chat()
	age := time.Since(time.UnixMilli(l.Created))
	switch {
	case from.over():
		l.close((*Link).unheard)
	case to == nil:
		l.close(func(l *Link) { l.add("gone", "The chat was deleted", LinkTask{}) })
	case !l.Sent:
		to.mu.Lock()
		free := !to.busy() && len(to.queued)+len(to.heldBack) == 0 && to.compacting == nil && !to.deleted
		if free {
			to.askedNow, to.newsUpdated = true, to.meta.Updated
		}
		to.mu.Unlock()
		if !free { // in a turn of its own, or its last message would answer the user, not the task
			break
		}
		status, resp := to.send(messageIn{Text: l.Text, ClientID: askItem + l.ID, From: "Question from task " + l.From.Key + " of " + l.From.Name, note: l.note(), quiet: true})
		if status != 200 {
			why := whyNot(status, resp)
			to.mu.Lock()
			to.askedNow, to.newsUpdated = false, time.Time{}
			to.mu.Unlock()
			l.close(func(l *Link) { l.add("failed", why, LinkTask{}) })
			return
		}
		editLink(l.ID, func(l *Link) { l.Sent = true })
		return
	}
	if from.over() || to == nil {
		return
	}
	if l.Late == 0 && age > askWait && from.running || l.Late < 2 && age > linkLong {
		editLink(l.ID, func(l *Link) {
			l.Late = 1
			if age > linkLong {
				l.Late = 2
			}
			l.add("late", "No answer yet", LinkTask{})
		})
	}
}

// stepTasks: a handoff, a need or a wait, by the tasks that do it.
func stepTasks(l Link) {
	from := taskAt{}
	if l.From.Task != "" {
		from = l.From.stateOf(l.From.Task)
	} else if l.From.chat() == nil {
		from.how = "gone"
	}
	if from.over() {
		for _, t := range l.Tasks {
			if from.how == "cancelled" {
				l.To.cancelNeeded(l, t.ID)
			}
			l.To.orphan(l, t.ID)
		}
		l.close((*Link).unheard)
		return
	}
	over := len(l.Tasks) > 0
	ends := make([]taskAt, len(l.Tasks))
	for i, t := range l.Tasks {
		if t.Over {
			ends[i].how = "done"
			continue
		}
		at := l.To.stateOf(t.ID)
		if at.how == "asks" && at.relay == l.ID && from.stuck() { // nobody there to answer it
			l.To.askUser(t.ID)
			at = l.To.stateOf(t.ID)
		}
		ends[i] = at
		told := at.how
		if at.how == "asks" && at.relay != l.ID { // it asked another that waits for it
			told, at.how = "", ""
		}
		if told == "asks" || told == "blocked" || told == "failed" {
			told += ": " + clip(at.text, 200)
		}
		news := l.Created
		if n := len(l.Replies); n > 0 {
			news = l.Replies[n-1].At
		}
		late := at.how == "" && !at.running && l.Late < 1 && time.Since(time.UnixMilli(news)) > linkLong && (l.From.Task != "" || l.Kind == linkGiven)
		if told != t.Told || late {
			editLink(l.ID, func(l *Link) {
				x := &l.Tasks[i]
				x.Told, x.Over = told, at.over()
				if at.key != "" {
					x.Key, x.Title = at.key, at.title
				}
				if late {
					l.Late++
					l.add("late", "Nothing has come of it in a day", *x)
				} else if at.how != "" {
					l.add(at.how, at.text, *x)
				}
			})
			if late {
				tellApart(l, t)
			}
			log.Printf("link %s (%s): %s is %q", l.ID, l.Kind, cmp.Or(at.key, t.Key), cmp.Or(at.how, "going on"))
		}
		over = over && at.over()
	}
	if over && (l.Kind != linkHandoff || l.Settled) {
		l.close(nil)
	} else if l.From.Task != "" {
		l.noteEnds(from, ends)
	}
}

// tellChat takes what came of moved work to the chat it was moved from.
func tellChat(l Link) {
	c := l.From.chat()
	if c == nil {
		editLink(l.ID, (*Link).unheard)
		return
	}
	if l.Next > time.Now().UnixMilli() {
		return
	}
	c.mu.Lock()
	above := c.isPlanning()
	free := !c.busy() && len(c.queued)+len(c.heldBack) == 0 && c.compacting == nil && !c.deleted
	c.mu.Unlock()
	if above {
		if c.hearsOf(l) {
			editLink(l.ID, (*Link).unheard)
		}
		return
	}
	if !free {
		return
	}
	n := newsOf([]Link{l})
	status, resp := c.send(messageIn{Text: n.text, ClientID: n.id, From: n.from, note: n.note, byAgent: true})
	if status != 200 {
		log.Printf("link %s: the chat it came from didn't take the news: %v", l.ID, resp)
		editLink(l.ID, func(l *Link) {
			l.Tries++
			l.Next = time.Now().Add(time.Duration(l.Tries*l.Tries) * time.Minute).UnixMilli()
			if l.Tries >= maxLinkTries {
				l.unheard()
			}
		})
		return
	}
	n.told()
	if to := l.To.chat(); to != nil && to != c {
		to.mu.Lock()
		to.put(&Item{ID: to.newID("n"), Kind: "notice", Text: "What came of it was sent to " + l.From.Name, Chat: c.meta.ID})
		to.mu.Unlock()
	}
}

// tellTask takes the news to a task: into its session if it's being done, else it's woken for them. One that
// waits for the user, or for its turn, gets them as it starts (startTask).
func tellTask(s LinkSide) {
	c := s.chat()
	if c == nil {
		return
	}
	links := linksWhere(func(l *Link) bool { return l.From.Task == s.Task && l.unsent() })
	c.mu.Lock()
	locked := true
	defer func() {
		if locked {
			c.mu.Unlock()
		}
	}()
	i := c.todoAt(s.Task)
	if i < 0 || c.deleted {
		return
	}
	t := &c.todos[i]
	if c.answersNow(t, links) {
		return
	}
	switch {
	case t.Running:
		j, on := c.auto().lead(t.ID)
		r := getChat(t.Room)
		if !on || r == nil || !j.Sent || j.Report != "" || j.Until > 0 || j.Err != "" || c.opening == j.Task {
			return
		}
		if len(links) == 0 || links[0].Next > time.Now().UnixMilli() {
			return
		}
		n := newsOf(links)
		note := c.aboutTask(t.ID, n.note)
		c.mu.Unlock()
		locked = false
		if status, resp := r.send(messageIn{Text: n.text, ClientID: n.id, From: n.from, note: note}); status != 200 {
			log.Printf("link: the news didn't go to task %s: %v", s.Key, resp)
			editLink(links[0].ID, func(l *Link) { l.Next = time.Now().Add(time.Minute).UnixMilli() })
			return
		}
		n.told()
		c.heard(s.Task, n)
		if j.Waits != "" {
			c.mu.Lock()
			c.setJob(j.Task, func(j *Job) { j.Waits = "" })
			c.todosChanged()
			c.mu.Unlock()
		}
	case t.Parked && t.Relay == "":
		bad := slices.ContainsFunc(links, func(l Link) bool {
			return slices.ContainsFunc(l.Replies, func(r Reply) bool { return !r.Sent && r.How != "done" })
		})
		if !bad && len(awaited(t.ID)) > 0 { // the rest is still to come: one start for all of it
			return
		}
		if _, hit := taskLimit(c.modelFor(*t)); hit || c.auto().Paused {
			return // it's asked again in a moment
		}
		log.Printf("chat %s: task %s: what it waited for has come", c.meta.ID[:8], t.Key)
		c.wake(s.Task)
	}
}

// heard writes the news into the task's history.
func (c *Chat) heard(task string, n news) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := c.todoAt(task); i >= 0 {
		c.todos[i].Events = append(c.todos[i].Events, n.events...)
		for _, e := range n.events {
			if e.Kind == evRan { // the chat hears that the task goes on
				continue
			}
			c.tell(newsOthers, c.todos[i], "has heard from "+e.Who+": "+e.Text)
		}
		c.todosChanged()
	}
}

// expects: an answer from a chat is on its way to the task that's being done, or news waits to be passed on.
func (c *Chat) expects(task string) bool {
	return len(linksWhere(func(l *Link) bool {
		return l.From.Task == task && (l.unsent() || l.Closed == 0 && l.Kind == linkAsk && l.Late == 0)
	})) > 0
}

// takeNews is what came for a task that's about to start. No lock held.
func takeNews(task string) (news, bool) {
	links := linksWhere(func(l *Link) bool { return l.From.Task == task && l.unsent() })
	if len(links) == 0 {
		return news{}, false
	}
	return newsOf(links), true
}

// ---- a task done for another's ----

// askUser: the question of a task done for another goes to the user after all.
func (s LinkSide) askUser(task string) {
	c := s.chat()
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.todoAt(task)
	if i < 0 || c.todos[i].Relay == "" {
		return
	}
	t := &c.todos[i]
	t.Relay, t.Parked = "", false
	t.Skipped, t.Replies = splitReplies(t.Asked)
	c.todosChanged()
	c.notifyTask("blocked", *t, t.Asked, t.Asked)
	c.tell(newsAsks, *t, t.Asked)
	c.showOutcome(task)
}

// orphan: nobody waits for the task any more. What it asked, or what broke, is the user's then.
func (s LinkSide) orphan(l Link, task string) {
	if l.Kind != linkNeed {
		return
	}
	at := s.stateOf(task)
	if at.how == "asks" && at.relay == l.ID {
		s.askUser(task)
	}
	if c := s.chat(); c != nil && at.how == "failed" {
		c.mu.Lock()
		if i := c.todoAt(task); i >= 0 {
			c.notifyTask("blocked", c.todos[i], at.text, russian(at.text))
		}
		c.mu.Unlock()
	}
}

// relayTask: the task needs an answer, and another waits for it: that one is asked, and the user only if it
// can't tell (then stepTasks brings the question to them). Caller holds c.mu.
func (c *Chat) relayTask(i int, question string, l Link) {
	t := &c.todos[i]
	c.countCost(t)
	t.Running, t.Failed, t.Skipped, t.Replies = false, false, "", nil
	t.Parked, t.Relay, t.Asked = true, l.ID, question
	t.event(evAsked, question)
	t.runEnd(c.projectDir(), "blocked", c.sessionOf(t))
	c.tell(newsWaits, *t, "an answer from "+l.From.Key+" of "+l.From.Name+", which it's done for, to this: "+theQuestion(question))
	c.chainWaits(i)
	c.todosChanged()
}

// relayTo is the link by which the task may ask the one it's done for.
func relayTo(task string) (Link, bool) {
	for _, l := range neededBy(task) {
		if l.Answers < maxRelayed {
			return l, true
		}
	}
	return Link{}, false
}

// parkTask: the task waits for others' work. It takes no place meanwhile and holds no copy of the project, as one
// that waits for the user. Caller holds c.mu.
func (c *Chat) parkTask(i int) {
	t := &c.todos[i]
	c.countCost(t)
	t.Running, t.Parked, t.Failed = false, true, false
	var what, who, runs []string
	for _, l := range awaited(t.ID) {
		if l.Kind == linkRun {
			runs = append(runs, l.Run.Title)
			continue
		}
		if len(l.Tasks) > 0 {
			what = append(what, l.Tasks[0].Key+" "+l.Tasks[0].Title)
		}
		if !slices.Contains(who, l.To.Name) {
			who = append(who, l.To.Name)
		}
	}
	if len(who) > 0 || len(runs) == 0 {
		t.event(evWaits, strings.Join(what, "; "))
		t.Events[len(t.Events)-1].Who = strings.Join(who, ", ")
	}
	t.runEnd(c.projectDir(), "waiting", c.sessionOf(t))
	var waits []string
	if len(who) > 0 {
		waits = append(waits, cmp.Or(strings.Join(what, "; "), "an answer")+" of "+strings.Join(who, ", "))
	}
	if len(runs) > 0 {
		waits = append(waits, "a long command of its own: "+strings.Join(runs, "; "))
	}
	c.tell(newsWaits, *t, strings.Join(waits, "; and for "))
	c.chainWaits(i)
	c.todosChanged()
}

// chainWaits: what continues the task waits with it. Caller holds c.mu.
func (c *Chat) chainWaits(i int) {
	for _, j := range c.chain(i) {
		c.todos[j].Waits = c.todos[i].ID
	}
}

// Linked is the other end of a link, for the app.
type Linked struct {
	Kind    string `json:"kind"`
	Project string `json:"project"`
	Key     string `json:"key,omitempty"`
	Title   string `json:"title,omitempty"`
	Now     string `json:"now,omitempty"`  // how that one stands (taskAt.now)
	Asks    string `json:"asks,omitempty"` // the question between them: of that one if this one waits for it, else of this one
}

// linked is what the task waits for, and what goes on after it.
func (t Todo) linked() (awaits, next []Linked) {
	if t.Done > 0 {
		return nil, nil
	}
	for _, l := range linksWhere(func(l *Link) bool { return l.Closed == 0 && l.Kind != linkRun && (l.From.Task == t.ID || l.does(t.ID)) }) {
		if l.From.Task != t.ID {
			kind := l.Kind
			if kind == linkGiven {
				kind = linkHandoff // which the apps know
			}
			next = append(next, Linked{Kind: kind, Project: l.From.Name, Key: l.From.Key, Title: l.From.Title, Now: l.FromNow})
			if t.Relay == l.ID {
				next[len(next)-1].Asks = clip(theQuestion(t.Asked), 400)
			}
			continue
		}
		o := Linked{Kind: l.Kind, Project: l.To.Name}
		if len(l.Tasks) > 0 {
			o.Key, o.Title, o.Now, o.Asks = l.Tasks[0].Key, l.Tasks[0].Title, l.Tasks[0].Now, l.Tasks[0].Asks
		}
		awaits = append(awaits, o)
	}
	return awaits, next
}

// waitsFor names it for the project's chat.
func (t Todo) waitsFor() string {
	aw, next := t.linked()
	if t.Relay != "" && len(next) > 0 {
		return "an answer from the task of " + next[0].Project + " it's done for"
	}
	var out []string
	for _, a := range aw {
		s := strings.TrimSpace(a.Key + " of " + a.Project)
		if a.Asks != "" {
			s += " (which has asked it something)"
		}
		out = append(out, s)
	}
	for _, l := range longRuns(t.ID) {
		out = append(out, "its long command: "+l.Run.Title)
	}
	return cmp.Or(strings.Join(out, ", "), "other projects' work")
}

// ---- in the chat asked ----

// linkTurn: a turn of the chat ended. If it was about something asked from elsewhere, its last message is the
// answer; moved work that became tasks is answered by them. Called as the turn is put, with c.mu held.
func (c *Chat) linkTurn(turn *Item) {
	if c.isRoom() {
		return
	}
	open := linksWhere(func(l *Link) bool {
		return l.Closed == 0 && !l.Settled && (l.Kind == linkAsk || l.Kind == linkHandoff) && (l.To.Chat == c.meta.ID || l.To.Chat == "")
	})
	if len(open) == 0 || c.turnBy(turn) == "tasks" {
		return
	}
	text, stopped := "", false
	for it := range c.backward() {
		if it.ID == turn.ID {
			continue
		}
		if it.Kind == "turn" && it.State != "quiet" || it.Kind == "fresh" {
			break
		}
		if it.Kind == "notice" && it.Text == "Interrupted" {
			stopped = true
		}
		if text == "" && it.Kind == "text" && it.Parent == "" {
			text = strings.TrimSpace(it.Text)
		}
	}
	if turn.State == "quiet" && !stopped {
		return
	}
	for _, l := range open {
		it := c.find("u-" + askItem + l.ID)
		if it == nil || it.State == "failed" || l.Kind == linkHandoff && it.State != "sent" {
			continue
		}
		how, say := "done", cmp.Or(text, nothingToAdd)
		switch {
		case turn.Error != "":
			how, say = "failed", turn.Error
		case stopped:
			how, say = "failed", "The user stopped it"
		}
		editLink(l.ID, func(l *Link) {
			if l.Kind == linkAsk {
				if body, _ := splitReplies(say); how == "done" {
					say = body
				}
				l.add(how, say, LinkTask{})
				l.Settled, l.Closed = true, time.Now().UnixMilli()
				return
			}
			switch {
			case len(l.Tasks) > 0: // they answer; what's added later isn't about this
				l.Settled = true
			case how != "done": // it may go on: only once
				if l.Told != how {
					l.Told = how
					l.add(how, say, LinkTask{})
				}
			case len(c.state.Background) > 0 || asksClearly(text): // not over: with the user, or in the background
			default:
				l.add(how, say, LinkTask{})
				l.Settled, l.Closed = true, time.Now().UnixMilli()
			}
		})
	}
	go stepLinks()
}

// linkMoved: the task does what was moved here from another chat, if that's what the chat is at. Caller holds
// c.mu.
func (c *Chat) linkMoved(t *Todo) {
	open := linksWhere(func(l *Link) bool {
		if l.Kind != linkHandoff || l.Closed > 0 || l.Settled || l.To.Chat != c.meta.ID && l.To.Chat != "" {
			return false
		}
		it := c.find("u-" + askItem + l.ID)
		return it != nil && it.State == "sent"
	})
	if len(open) == 0 {
		return
	}
	l := open[len(open)-1]
	if i := slices.IndexFunc(open, func(l Link) bool { return len(l.Tasks) == 0 }); i >= 0 { // several at once: one after another
		l = open[i]
	}
	if l.does(t.ID) {
		return
	}
	editLink(l.ID, func(l *Link) { l.Tasks = append(l.Tasks, LinkTask{ID: t.ID, Key: t.Key, Title: t.name()}) })
	t.For = append(slices.Clone(t.For), l.ID)
}

// turnBy tells whose words a turn of the chat is about, the one under way or (over) the one that has just ended:
// "ask" when only a task's question, "news" when only what came back from others, "tasks" when only what happened to
// the project's own (manager.go), "" when the user has a part in
// it. Caller holds c.mu.
func (c *Chat) turnBy(over *Item) string {
	by, next := "", false
	for it := range c.backward() {
		if over != nil && it.ID == over.ID {
			continue
		}
		if it.Kind == "turn" && it.State != "quiet" {
			break
		}
		if it.Kind == "user" && it.From == fromCheck {
			by = cmp.Or(by, "tasks")
			continue
		}
		if it.Kind != "user" || appSaid(it.From) {
			continue
		}
		id, asked := strings.CutPrefix(it.ID, "u-"+askItem)
		if l, _ := linkByID(id); asked && l.Kind == linkAsk {
			by = cmp.Or(by, "ask")
		} else if strings.HasPrefix(it.ID, "u-"+replyItem) {
			by = "news"
		} else if newsItem(it.ID) {
			by = cmp.Or(by, "tasks")
		} else if it.State == "queued" { // not taken yet: the turn may still be about the news alone
			next = true
		} else {
			return ""
		}
	}
	if next && by != "tasks" {
		return ""
	}
	return by
}

// forAgents refuses what only the user's word allows, in a turn with no word of theirs. Caller holds c.mu.
func (c *Chat) forAgents(r localRequest) error {
	by := c.turnBy(nil)
	switch {
	case by == "":
	case r.Cmd == "handoff":
		return errors.New("the user has said nothing here since: another agent's message doesn't move work to other projects. If it's needed, offer it to the user")
	case r.Cmd == "task" && r.Agreed != "":
		return errors.New("the user has said nothing here since: only they can agree to something")
	case r.Cmd == "repos" && r.Agreed != "":
		return errors.New("the user has said nothing here since: only they can agree to that")
	case by != "ask" && c.byItself(r) && c.meta.ByItself >= maxByItself:
		return fmt.Errorf("you've set %d tasks going since the user's last word: that's the limit. Tell them what you would do next, and wait for their answer", maxByItself)
	case by == "ask" && (r.Cmd == "parallel" || r.Cmd == "repos" && r.To != "" || r.Cmd == "task" && r.To != "list" && r.To != "show" && r.To != "runs" && r.To != "line" && r.To != "unask" && r.To != "context" && (r.To != "schedule" || r.Schedule == nil || r.Schedule.Do != "list" && r.Schedule.Do != "show")):
		return errors.New("this is a question from another agent: only answer it. Say in the answer what work it would take; that task tells the user, or asks for it by hegemon task need")
	}
	return nil
}
