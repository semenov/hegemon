package main

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// linkRig: three projects with chats, a stand-in for Claude that says nothing by itself, and the notifications.
type linkRig struct {
	*autoRig
	site, home, heg *Chat
	mu              sync.Mutex
	pushes          []string
}

func newLinkRig(t *testing.T) *linkRig {
	r := &linkRig{autoRig: newAutoRig(t)}
	os.MkdirAll(cfg.ProjectsDir+"/three", 0o755)
	r.site, r.home = r.c, addChat("bbbbbbbb-2222-4333-8444-555555555555", "two")
	r.heg = addChat("cccccccc-2222-4333-8444-555555555555", "three")
	onNotify.Store(new(func(n pushNote) {
		r.mu.Lock()
		r.pushes = append(r.pushes, n.Title)
		r.mu.Unlock()
	}))
	t.Cleanup(func() { onNotify.Store(nil) })
	return r
}

func (r *linkRig) pushed() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.pushes, "|")
}

func (r *linkRig) addTo(c *Chat, id string) {
	callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + c.meta.ID + "/todos", Body: mustJSON(map[string]any{"text": "do " + id, "client_id": id})})
}

func (r *linkRig) task(c *Chat, id string) Todo {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, l := range [][]Todo{c.todos, c.doneTodos} {
		for _, t := range l {
			if t.ID == id || t.Title == id {
				return t
			}
		}
	}
	return Todo{}
}

// room is where the task runs, once it does and has its text.
func (r *linkRig) room(c *Chat, id string) *Chat {
	r.t.Helper()
	var room *Chat
	waitFor(r.t, id+" runs", func() bool {
		c.mu.Lock()
		i := -1
		for k, t := range c.todos {
			if t.ID == id || t.Title == id {
				i = k
			}
		}
		ok := false
		if i >= 0 && c.todos[i].Running {
			j, _ := c.auto().job(c.todos[i].ID)
			ok = j.Sent && j.Report == "" && len(c.opening) == 0
			room = getChat(c.todos[i].Room)
		}
		c.mu.Unlock()
		return ok && room != nil
	})
	return room
}

// says: a lunokod command in the task's session.
func (r *linkRig) says(room *Chat, req localRequest) error {
	req.Cmd, req.Chat = "task", room.meta.ID
	out, err := handleLocal(req)
	r.t.Log(req.To, req.Key, out, err)
	return err
}

func (r *linkRig) must(room *Chat, req localRequest) {
	r.t.Helper()
	if err := r.says(room, req); err != nil {
		r.t.Fatal(err)
	}
}

func (r *linkRig) ends(room *Chat, req localRequest) {
	r.t.Helper()
	r.must(room, req)
	r.lineIn(room, turnDone)
}

func (r *linkRig) lastIn(room *Chat) Item { return lastOf(room, "user") }

func answers(c *Chat, r *autoRig, text string) {
	c.mu.Lock()
	c.markSent(len(c.queued))
	c.put(&Item{ID: c.newID("t"), Kind: "text", Text: text, State: "done"})
	c.mu.Unlock()
	r.lineIn(c, turnDone)
}

// The user's case: "put the site online" takes homebase to split the domain, then lunokod to free its root.
func TestLinksSite(t *testing.T) {
	r := newLinkRig(t)
	r.addTo(r.site, "S")
	s := r.room(r.site, "S")
	r.must(s, localRequest{To: "need", Key: "two", Title: "Split the domain", Text: "let two apps share it"})
	if err := r.says(s, localRequest{To: "done", Text: "ready, it only has to be put online"}); err == nil || !strings.Contains(err.Error(), "isn't there yet") {
		t.Fatal("done without what it needs:", err)
	}
	// Another project's task is shown too: once this held the chat's lock and went through all the chats.
	r.must(s, localRequest{To: "show", Key: r.task(r.home, "Split the domain").Key})
	r.must(s, localRequest{To: "show", Key: r.task(r.site, "S").Key})
	r.addTo(r.site, "Other")
	r.ends(s, localRequest{To: "wait"})
	waitFor(t, "the place is free for the next", func() bool { return r.task(r.site, "Other").Running })
	if x := r.task(r.site, "S"); !x.Parked || x.Running || x.Skipped != "" {
		t.Fatalf("%+v", x)
	}
	if x := r.task(r.site, "S").forApp(); len(x.Awaits) != 1 || x.Awaits[0].Project != "two" || x.Awaits[0].Title != "Split the domain" || x.Awaits[0].Key == "" {
		t.Fatalf("%+v", x.Awaits)
	}
	if x := r.task(r.home, "Split the domain").forApp(); len(x.Next) != 1 || x.Next[0].Project != "one" || x.Next[0].Key != r.task(r.site, "S").Key {
		t.Fatalf("%+v", x.Next)
	}
	r.ends(r.room(r.site, "Other"), localRequest{To: "done", Text: "other"})

	// A restart while it waits.
	r.site.mu.Lock()
	r.site.saveTasks()
	r.site.mu.Unlock()
	linkStore.Lock()
	linkStore.byID = nil
	linkStore.Unlock()

	h := r.room(r.home, "Split the domain")
	r.got("asked for by another agent")
	r.ends(h, localRequest{To: "done", Text: "two apps can share it now"})
	s = r.room(r.site, "S")
	if it := r.lastIn(s); !strings.Contains(it.Text, "two apps can share it now") || it.From != "Done in two" {
		t.Fatalf("%+v", it)
	}
	r.must(s, localRequest{To: "need", Key: "three", Title: "Free the root", Text: "the site takes it"})
	r.ends(s, localRequest{To: "wait"})
	r.ends(r.room(r.heg, "Free the root"), localRequest{To: "done", Text: "the root is free"})
	s = r.room(r.site, "S")
	if it := r.lastIn(s); !strings.Contains(it.Text, "the root is free") || strings.Contains(it.Text, "share it now") {
		t.Fatalf("%+v", it)
	}
	r.ends(s, localRequest{To: "done", Text: "it's online"})
	waitFor(t, "done", func() bool { return r.task(r.site, "S").Done > 0 })
	time.Sleep(50 * time.Millisecond)
	if p := r.pushed(); p != "one: Claude has finished|one: Claude has finished" { // Other's and the site's
		t.Fatalf("notifications: %s", p)
	}
}

// What breaks, is stopped, held or deleted wakes the one that waits, with why.
func TestLinksBreaks(t *testing.T) {
	r := newLinkRig(t)
	wait := func(title string) (h *Chat) {
		s := r.room(r.site, "S")
		r.must(s, localRequest{To: "need", Key: "two", Title: title, Text: "x"})
		h = r.room(r.home, title)
		r.ends(s, localRequest{To: "wait"})
		waitFor(t, "it waits", func() bool { return r.task(r.site, "S").Parked })
		return h
	}
	woken := func(what string) {
		t.Helper()
		if it := r.lastIn(r.room(r.site, "S")); !strings.Contains(it.Text, what) {
			t.Fatalf("%q: %+v", what, it)
		}
	}
	r.addTo(r.site, "S")

	h := wait("fails")
	h.mu.Lock()
	id := h.meta.Task
	h.mu.Unlock()
	r.home.mu.Lock()
	j, _ := r.home.auto().job(id)
	r.home.taskOver(j, "failed", "it broke")
	r.home.mu.Unlock()
	woken("it broke")
	s := r.room(r.site, "S")
	if err := r.says(s, localRequest{To: "wait"}); err == nil {
		t.Fatal("waits for one that failed")
	}
	// It has it go on; the words aren't the user's.
	r.must(s, localRequest{To: "answer", Key: r.task(r.home, "fails").Key, Text: "try the other way"})
	r.ends(s, localRequest{To: "wait"})
	h = r.room(r.home, "fails")
	if it := r.lastIn(h); !strings.Contains(it.Text, "try the other way") {
		t.Fatalf("%+v", it)
	}
	r.got("from another agent, the one that does the task")
	if e := r.task(r.home, "fails").Events; e[len(e)-2].Kind != evPassed || e[len(e)-2].Who != "one" {
		t.Fatalf("%+v", e)
	}
	r.home.taskTurnEndedForTest(id)
	woken("It waits for the user to start it")
	r.must(r.room(r.site, "S"), localRequest{To: "drop", Key: r.task(r.home, "fails").Key})

	wait("deleted")
	x := r.task(r.home, "deleted")
	r.home.taskTurnEndedForTest(x.ID)
	woken("It waits for the user")
	deleteTodo(r.home.meta.ID, x.ID)
	stepLinks()
	woken("The task was deleted")
	if p := r.pushed(); p != "" {
		t.Fatalf("notifications: %s", p)
	}
}

// taskTurnEndedForTest: the user pressed Stop.
func (c *Chat) taskTurnEndedForTest(id string) {
	c.mu.Lock()
	c.taskTurnEnded(id, "", true)
	c.mu.Unlock()
	stepLinks()
}

// Two that would wait for each other: the second is told.
func TestLinksCircle(t *testing.T) {
	r := newLinkRig(t)
	r.addTo(r.site, "A")
	r.addTo(r.home, "B")
	a, b := r.room(r.site, "A"), r.room(r.home, "B")
	r.ends(a, localRequest{To: "wait", Key: r.task(r.home, "B").Key})
	waitFor(t, "A waits", func() bool { return r.task(r.site, "A").Parked })
	if err := r.says(b, localRequest{To: "wait", Key: r.task(r.site, "A").Key}); err == nil || !strings.Contains(err.Error(), "wait forever") {
		t.Fatal(err)
	}
	// Through a third, too: C is asked for by B and would wait for A.
	r.must(b, localRequest{To: "need", Key: "three", Title: "C", Text: "c"})
	if err := r.says(r.room(r.heg, "C"), localRequest{To: "wait", Key: r.task(r.site, "A").Key}); err == nil || !strings.Contains(err.Error(), "wait forever") {
		t.Fatal(err)
	}
	if err := r.says(b, localRequest{To: "wait", Key: r.task(r.home, "B").Key}); err == nil {
		t.Fatal("waits for itself")
	}
}

// A question goes to the one it's done for, the user's yes is asked once and goes along; the question comes to the
// user when nobody else is there to answer.
func TestLinksAsks(t *testing.T) {
	r := newLinkRig(t)
	r.addTo(r.site, "S")
	s := r.room(r.site, "S")
	if err := r.says(s, localRequest{To: "agreed", Text: "everything"}); err == nil {
		t.Fatal("agreed with no word of the user's")
	}
	r.must(s, localRequest{To: "need", Key: "two", Title: "H", Text: "x"})
	r.ends(s, localRequest{To: "wait"})
	r.ends(r.room(r.home, "H"), localRequest{To: "blocked", Text: "May I publish it?"})
	s = r.question("May I publish it?") // out of turn (links_asked.go)
	if it := r.lastIn(s); it.From != "Question from two" || !strings.Contains(it.Text, "May I publish it?") {
		t.Fatalf("%+v", it)
	}
	if x := r.task(r.home, "H"); x.Skipped != "" || !x.Parked || r.pushed() != "" {
		t.Fatalf("the user was asked: %+v %s", x, r.pushed())
	}
	key := r.task(r.home, "H").Key
	if err := r.says(s, localRequest{To: "wait"}); err == nil || !strings.Contains(err.Error(), "waits for your answer first") {
		t.Fatal(err)
	}
	r.ends(s, localRequest{To: "blocked", Text: "Put it online?"})
	waitFor(t, "asked once", func() bool { return r.pushed() == "one: Claude asks you" })
	answerTask(r.site.meta.ID, "S", messageIn{Text: "Yes, put it online"})
	s = r.room(r.site, "S")
	r.must(s, localRequest{To: "agreed", Text: "put the site online"})
	r.must(s, localRequest{To: "answer", Key: key, Text: "yes, publish"})
	r.ends(s, localRequest{To: "wait"})
	h := r.room(r.home, "H")
	r.got("The user has agreed to this, for the whole matter: “put the site online”")
	// The one it's done for is deleted: its next question is the user's.
	waitFor(t, "S is deleted", func() bool { // not while it's still being done: its turn has just ended
		status, _ := deleteTodo(r.site.meta.ID, "S")
		return status == 200
	})
	r.ends(h, localRequest{To: "blocked", Text: "And now?"})
	waitFor(t, "the user is asked", func() bool { stepLinks(); return r.task(r.home, "H").Skipped == "And now?" })
	if r.pushed() != "one: Claude asks you|two: Claude asks you" {
		t.Fatal(r.pushed())
	}
}

// A task asks a chat: it keeps its place, isn't nudged, and gets the chat's last message.
func TestLinksAskChat(t *testing.T) {
	r := newLinkRig(t)
	r.addTo(r.site, "S")
	s := r.room(r.site, "S")
	r.must(s, localRequest{To: "ask", Key: "two", Text: "Is the domain in use?"})
	if err := r.says(s, localRequest{To: "ask", Key: "two", Text: "again"}); err == nil {
		t.Fatal("asked twice")
	}
	r.lineIn(s, turnDone)
	waitFor(t, "the chat is asked", func() bool { return r.lastIn(r.home).Text == "Is the domain in use?" })
	if it := r.lastIn(r.home); !strings.HasPrefix(it.From, "Question from task hgm-") {
		t.Fatalf("%+v", it)
	}
	r.got("This message is from another agent, not from the user")
	for _, q := range []localRequest{{Cmd: "task", To: "add", Title: "x", Text: "x"}, {Cmd: "handoff", To: "three", Text: "x"}} {
		q.Chat = r.home.meta.ID
		if _, err := handleLocal(q); err == nil {
			t.Fatal("a question started work: ", q.Cmd)
		}
	}
	r.quiet()
	if it := r.lastIn(s); it.Text != "do S" {
		t.Fatalf("nudged: %+v", it)
	}
	answers(r.home, r.autoRig, "It is, by the relay.")
	waitFor(t, "the answer", func() bool { return r.lastIn(s).Text == "It is, by the relay." })
	if it := r.lastIn(s); it.From != "Answer from two" {
		t.Fatalf("%+v", it)
	}
	if r.pushed() != "" {
		t.Fatal(r.pushed())
	}
	// Now the user writes there: the chat may do as always.
	r.home.send(messageIn{Text: "add a task", ClientID: "x"})
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.home.meta.ID, To: "add", Title: "x", Text: "x"}); err != nil {
		t.Fatal(err)
	}
	// The limit.
	for range maxAsks {
		linkID := linkName()
		addLink(Link{ID: linkID, Kind: linkAsk, Created: time.Now().UnixMilli(), Closed: 1, From: LinkSide{Task: "S"}})
	}
	if err := r.says(s, localRequest{To: "ask", Text: "and?"}); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatal(err)
	}
}

// Moved work reports back to the chat it came from: by its task, or by the chat's own answer.
func TestLinksHandoff(t *testing.T) {
	r := newLinkRig(t)
	move := func(text string) {
		t.Helper()
		if _, err := handleLocal(localRequest{Cmd: "handoff", Chat: r.site.meta.ID, To: "two", Text: text}); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "moved", func() bool { return r.lastIn(r.home).Text == text })
		r.home.mu.Lock()
		r.home.markSent(len(r.home.queued))
		r.home.mu.Unlock()
	}
	move("free the domain")
	answers(r.home, r.autoRig, "Which one do you mean?") // not over: it asks the user
	r.home.send(messageIn{Text: "the first", ClientID: "u1"})
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.home.meta.ID, To: "add", Title: "Free it", Text: "free it"}); err != nil {
		t.Fatal(err)
	}
	answers(r.home, r.autoRig, "It's on the list.")
	h := r.room(r.home, "Free it")
	if len(r.site.items) != 1 {
		t.Fatalf("too early: %+v", r.lastIn(r.site))
	}
	r.ends(h, localRequest{To: "blocked", Text: "Really?"})
	waitFor(t, "told that it asks", func() bool { return r.lastIn(r.site).From == "Waits for you in two" })
	if _, err := handleLocal(localRequest{Cmd: "handoff", Chat: r.site.meta.ID, To: "three", Text: "x"}); err == nil {
		t.Fatal("news from an agent moved work on")
	}
	answers(r.site, r.autoRig, "It waits for you.")
	answerTask(r.home.meta.ID, r.task(r.home, "Free it").ID, messageIn{Text: "Really"})
	r.ends(r.room(r.home, "Free it"), localRequest{To: "done", Text: "it's free"})
	waitFor(t, "the result", func() bool { return strings.Contains(r.lastIn(r.site).Text, "it's free") })
	answers(r.site, r.autoRig, "Going on.")

	move("just say it")
	answers(r.home, r.autoRig, "Said.")
	waitFor(t, "the chat's own answer", func() bool { return r.lastIn(r.site).Text == "Said." })
	if n := len(linksWhere(func(l *Link) bool { return l.Closed == 0 })); n != 0 {
		t.Fatalf("%d links open", n)
	}
	if e := r.lastIn(r.site); e.From != "Done in two" {
		t.Fatalf("%+v", e)
	}
}

// Every engine's tasks hear of it.
func TestLinksRules(t *testing.T) {
	emptyState(t)
	for _, model := range []string{"", "cx:x", "go:x", "ag:x"} {
		for _, w := range []*workplace{nil, {Dir: "/x"}} {
			for _, ro := range []bool{false, true} {
				if s := rulesFor(Todo{Model: model, ReadOnly: ro}, w, projectRules{}); !strings.Contains(s, "lunokod task need <project>") || strings.Contains(s, "work that belongs to another project") {
					t.Errorf("%q %v %v isn't told", model, w != nil, ro)
				}
			}
		}
	}
	for _, s := range []string{"lunokod task wait", "lunokod task ask two <<'EOF'\nx\nEOF"} {
		if !ownCommand(s) {
			t.Error(s)
		}
	}
}
