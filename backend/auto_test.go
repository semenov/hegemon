package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

type autoRig struct {
	t    *testing.T
	c    *Chat
	sent string
}

func newAutoRig(t *testing.T) *autoRig {
	r := &autoRig{t: t, sent: focusSetup(t)}
	r.c = addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	limitsMu.Lock()
	was := limits
	limits = nil
	limitsMu.Unlock()
	t.Cleanup(func() {
		limitsMu.Lock()
		limits = was
		limitsMu.Unlock()
		keepAwake()
	})
	return r
}

func (r *autoRig) call(method, path string, body any) int {
	status, resp := callAPI(rpcRequest{Method: method, Path: "/api/chats/" + r.c.meta.ID + "/" + path, Body: mustJSON(body)})
	r.t.Log(method, path, status, resp)
	return status
}

func (r *autoRig) add(ids ...string) {
	for _, id := range ids {
		r.call("POST", "todos", map[string]any{"text": "do " + id, "client_id": id})
	}
}

const turnDone = `{"type":"result","subtype":"success"}`

// at is where Claude works: the running task's conversation, or the chat.
func (r *autoRig) at() *Chat {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if i := r.c.todoAt(r.c.auto().Now); i >= 0 {
		if room := getChat(r.c.todos[i].Room); room != nil {
			return room
		}
	}
	return r.c
}

// line: Claude says it (its messages were taken first).
func (r *autoRig) line(l string) { r.lineIn(r.at(), l) }

func (r *autoRig) lineIn(c *Chat, l string) {
	r.t.Helper()
	r.given(c)
	c.mu.Lock()
	p := c.proc
	c.markSent(len(c.queued))
	c.mu.Unlock()
	c.handleLine(p, []byte(l))
}

// given waits until the agent of a task that has just begun has been given it. Running is true a moment before: said then, a turn's end
// finds nobody, the task's text comes after it, and the task is busy for good (TestAside). No agent answers what it hasn't got yet.
func (r *autoRig) given(c *Chat) {
	r.t.Helper()
	c.mu.Lock()
	task := c.meta.Task
	c.mu.Unlock()
	waitFor(r.t, "its agent is given the task "+task, func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return !r.c.opening[task]
	})
}

// quiet: nothing from Claude for longer than autoQuiet, so a turn without a report is really over.
// autoQuiet itself stays as it is: at 0, a step left over from before could ask Claude to go on
// between a failed turn's end and the queue hearing of it (TestAutoErrors failed 6 times of 40).
func (r *autoRig) quiet() {
	c := r.at()
	c.mu.Lock()
	c.lastUse = time.Now().Add(-2 * autoQuiet)
	c.mu.Unlock()
	r.c.autoStep()
}

// report is from the first of the tasks being done, whichever that is just now: with several sessions at once, reportIn.
func (r *autoRig) report(how, text string) {
	r.t.Helper()
	c := r.at()
	r.given(c)
	readsAll(c)
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: c.meta.ID, To: how, Text: text}); err != nil {
		r.t.Fatal(err)
	}
	r.lineIn(c, turnDone)
}

// state: "now | the list, ! for skipped | on".
func (r *autoRig) state() string {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	var l []string
	for _, x := range r.c.todos {
		l = append(l, x.ID+map[bool]string{true: "!"}[x.Skipped != ""]+map[bool]string{true: "~"}[x.Waits != ""])
	}
	a := r.c.auto()
	return fmt.Sprintf("%s|%s|%v", a.Now, strings.Join(l, ","), a.On)
}

// job is a task's state in the queue. Caller holds the chat's mu.
func (r *autoRig) job(id string) Job {
	j, _ := r.c.auto().job(id)
	return j
}

func (r *autoRig) want(s string) {
	r.t.Helper()
	for end := time.Now().Add(patience); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if r.state() == s && (strings.HasPrefix(s, "|") || r.busy()) {
			return
		}
	}
	r.t.Fatalf("%q, want %q", r.state(), s)
}

func (r *autoRig) busy() bool {
	c := r.at()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.busy()
}

func (r *autoRig) last(kind string) Item { return lastOf(r.at(), kind) }

func lastOf(c *Chat, kind string) Item {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := len(c.items) - 1; i >= 0; i-- {
		if c.items[i].Kind == kind {
			return *c.items[i]
		}
	}
	return Item{}
}

func (r *autoRig) session() string {
	c := r.at()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.session()
}

func (r *autoRig) got(s string) {
	r.t.Helper()
	waitFor(r.t, "Claude got "+s, func() bool {
		data, _ := os.ReadFile(r.sent)
		return strings.Contains(string(data), s)
	})
}

func TestAuto(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "messages", map[string]any{"text": "hello"})
	chat := r.session()
	r.add("A", "B", "C", "D", "E", "F")
	r.call("PATCH", "todos", map[string]any{"id": "B", "follows": true})
	r.call("PATCH", "todos", map[string]any{"id": "E", "follows": true})
	time.Sleep(50 * time.Millisecond)
	r.want("|A,B,C,D,E,F|true") // Claude is still on the user's own

	// By itself once the chat is idle, in a conversation of its own; the chat stays as it was.
	r.line(turnDone)
	r.want("A|A,B,C,D,E,F|true")
	first := r.session()
	if first == chat || lastOf(r.c, "user").Text != "hello" || r.last("user").Text != "do A" {
		t.Fatal("not in a conversation of its own")
	}
	r.got("hegemon task done")
	if r.call("DELETE", "todos?todo=A", nil) != 409 || r.call("PATCH", "todos", map[string]any{"id": "A", "text": "x"}) != 409 {
		t.Fatal("changed while it's being done")
	}
	// The user talks in the chat meanwhile; the task goes on, and Claude there knows of it.
	r.call("POST", "messages", map[string]any{"text": "how is it going?"})
	r.got("being done now")
	r.lineIn(r.c, turnDone)
	r.want("A|A,B,C,D,E,F|true")

	// B continues A: the same conversation. C doesn't.
	r.report("done", "did A")
	r.want("B|B,C,D,E,F|true")
	if r.session() != first {
		t.Fatal("B isn't in A's session")
	}
	r.got("continues the work of this session")
	r.report("done", "did B")
	r.want("C|C,D,E,F|true")
	if r.session() == first || r.last("user").Text != "do C" {
		t.Fatal("C isn't in a new session")
	}

	// No questions: denied at once.
	r.line(`{"type":"control_request","request_id":"q1","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","input":{}}}`)
	if a := r.last("ask"); a.State != "denied" {
		t.Fatalf("%+v", a)
	}
	r.got("Nobody is here to answer")

	// A turn that ends with no report: Claude is asked to go on.
	r.line(turnDone)
	r.quiet()
	waitFor(t, "a nudge", func() bool { return r.last("user").Text == "Go on with the task." && r.busy() })
	r.got("as the user gave it earlier in this session:\\ndo C")
	r.report("done", "did C")

	// Blocked: it stays, and E, which continues it, isn't done either.
	r.want("D|D,E,F|true")
	r.report("skip", "What is the password?")
	r.want("F|D!,E~,F|true")
	r.report("done", "did F")
	r.want("|D!,E~|true")
	if card := lastOf(r.c, "task"); card.Todo == nil || card.Todo.Result != "did F" {
		t.Fatalf("%+v", card)
	}
	// Edited, it's taken again.
	r.call("PATCH", "todos", map[string]any{"id": "D", "text": "do D, the password is there"})
	r.want("D|D,E|true")

	// The user writes in its conversation: Claude goes on with that.
	room := r.at().meta.ID
	if status, _ := callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + room + "/messages", Body: mustJSON(map[string]any{"text": "and in blue"})}); status != 200 {
		t.Fatal(status)
	}
	r.got("The user writes this while you work on the task")
	r.report("done", "did D")
	r.want("E|E|true")
	if r.at().meta.ID != room {
		t.Fatal("E isn't in D's conversation")
	}
	if status, _ := callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + room + "/reset"}); status != 409 {
		t.Fatal("a task's conversation started over")
	}
	r.report("done", "did E")
	r.want("||true")
	// Something more, written there: E again.
	callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + room + "/messages", Body: mustJSON(map[string]any{"text": "one more thing"})})
	r.want("E|E|true")
	if r.at().meta.ID != room || r.last("user").Text != "one more thing" {
		t.Fatal(r.last("user").Text)
	}
	for _, s := range summaries() {
		if s.ID == room {
			t.Fatal("it's in the list of chats")
		}
		if s.ID == r.c.meta.ID && (s.Status != "working" || s.Activity != "do E") {
			t.Fatalf("%+v", s)
		}
	}
}

// Off for one task, off for all; Start goes over both.
func TestAutoSwitches(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "auto", map[string]any{"on": false})
	r.add("A", "B", "C")
	r.call("PATCH", "todos", map[string]any{"id": "A", "auto": false})
	r.call("PATCH", "todos", map[string]any{"id": "B", "follows": true})
	time.Sleep(50 * time.Millisecond)
	r.want("|A,B,C|false")
	// By hand: only that one, in a conversation of its own too.
	r.call("POST", "starttodo", map[string]any{"id": "C"})
	r.want("C|C,A,B|false")
	if r.at() == r.c {
		t.Fatal("in the chat")
	}
	r.report("done", "did C")
	r.want("|A,B|false")
	// B continues A, which waits for Start: so does B.
	r.call("POST", "auto", map[string]any{"on": true})
	time.Sleep(50 * time.Millisecond)
	r.want("|A,B|true")
	r.call("POST", "starttodo", map[string]any{"id": "A"})
	r.want("A|A,B|true")
	r.report("done", "did A")
	r.want("B|B|true")

	// Stop: it waits for Start; the others go on.
	r.add("D")
	r.line(`{"type":"result","subtype":"error_during_execution","is_error":true}`)
	r.want("D|B,D|true")
	// Off in the middle: this one is finished, the next doesn't start.
	r.add("E")
	r.call("POST", "auto", map[string]any{"on": false})
	r.report("done", "did D")
	r.want("|B,E|false")
	r.call("POST", "starttodo", map[string]any{"id": "B"})
	r.want("B|B,E|false")
	r.got("was stopped and is taken up again now")
}

func TestAutoErrors(t *testing.T) {
	r := newAutoRig(t)
	retry := autoRetry
	autoRetry = 0
	defer func() { autoRetry = retry }()
	const failed = `{"type":"result","subtype":"error","is_error":true,"result":"API Error: 529"}`
	step := func() { r.c.autoStep() }
	r.add("A", "B", "C")
	r.want("A|A,B,C|true")

	// A limit is waited out, and the task goes on from there.
	limit := func(status string, resets time.Time) {
		raw, _ := json.Marshal(map[string]any{"status": status, "resetsAt": resets.Unix()})
		setLimits(raw)
	}
	hit := func(text string) (until time.Time) {
		r.line(`{"type":"result","subtype":"success","is_error":true,"result":"` + text + `"}`)
		waitFor(t, "a wait", func() bool {
			r.c.mu.Lock()
			defer r.c.mu.Unlock()
			for _, j := range r.c.auto().Jobs {
				until = time.UnixMilli(j.Until)
			}
			return until.After(time.Now())
		})
		return until
	}
	over := func() {
		limit("allowed", time.Now().Add(5*time.Hour))
		r.c.mu.Lock()
		r.c.setAuto(func(a *Auto) {
			for i := range a.Jobs {
				a.Jobs[i].Until = 1
			}
		})
		r.c.mu.Unlock()
		step()
	}
	limit("rejected", time.Now().Add(time.Hour))
	if until := hit("You've hit your session limit"); r.busy() || time.Until(until) < 50*time.Minute {
		t.Fatal(until)
	}
	step()
	if r.busy() {
		t.Fatal("didn't wait")
	}
	over()
	r.want("A|A,B,C|true")
	if r.last("user").Text != "Go on with the task." {
		t.Fatalf("%+v", r.last("user"))
	}
	// So is the week's.
	limit("rejected", time.Now().Add(72*time.Hour))
	if until := hit("You've hit your weekly limit"); time.Until(until) < 70*time.Hour {
		t.Fatal(until)
	}
	over()
	r.want("A|A,B,C|true")

	// Errors: tried again a few times, then the next task; two failed in a row hold the queue.
	for i := 0; i < 2*(autoTries+1); i++ {
		waitFor(t, "another try", func() bool { step(); return r.busy() })
		r.line(failed)
		time.Sleep(50 * time.Millisecond) // told to the queue in a goroutine
	}
	r.want("|A!,B!,C|false")
	if s := lastOf(r.c, "notice").Text; !strings.Contains(s, "two tasks in a row failed") {
		t.Fatal(s)
	}
	// What failed is tried again next time.
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C|true")
	r.report("done", "did A")
	r.want("B|B,C|true")

	// Between tasks: the others wait for the limit, one the user starts doesn't.
	limit("rejected", time.Now().Add(time.Hour))
	r.report("done", "did B")
	time.Sleep(50 * time.Millisecond)
	r.want("|C|true")
	r.call("POST", "starttodo", map[string]any{"id": "C"})
	r.want("C|C|true")
}

// The server stopped in the middle of a task: it goes on after the start.
func TestAutoRestart(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	waitFor(t, "sent", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.job("A").Sent })
	room := r.at()
	os.MkdirAll(chatsDir(), 0o755)
	for _, c := range []*Chat{room, r.c} {
		c.mu.Lock()
		c.meta.Started = true
		c.writeLocked()
		c.down = true
		if c.proc != nil {
			c.proc.stop()
		}
		c.mu.Unlock()
	}
	loadAgain()
	if r.c = getChat("aaaaaaaa-2222-4333-8444-555555555555"); r.c == nil {
		t.Fatal("not saved")
	}
	if !r.todo("A").Running {
		t.Fatal("not running")
	}
	r.quiet()
	r.want("A|A|true")
	if r.at() == room || r.at().meta.ID != room.meta.ID || r.last("user").Text != "Go on with the task." {
		t.Fatalf("%+v", r.last("user"))
	}
	r.report("done", "did A")
	r.want("||true")
}

// A task from before rooms, done in the chat's own sessions, goes on in a room with its session.
func TestRoomAdopts(t *testing.T) {
	r := newAutoRig(t)
	r.c.mu.Lock()
	r.c.put(&Item{ID: "f1", Kind: "fresh", Session: "s1"})
	r.c.put(&Item{ID: "x1", Kind: "text", Text: "worked on it", State: "done"})
	r.c.put(&Item{ID: "f2", Kind: "fresh", Session: "s2"})
	r.c.meta.Session = "s2"
	r.c.doneTodos = []Todo{{ID: "O", Text: "old", Done: 5, Session: &TaskSession{ID: "s1"}}, {ID: "L", Text: "last", Done: 6, Session: &TaskSession{ID: "s2"}}}
	r.c.todosChanged()
	r.c.mu.Unlock()
	r.call("POST", "answertodo", map[string]any{"id": "O", "text": "more"})
	r.want("O|O|true")
	if r.session() != "s1" || r.last("user").Text != "more" || lastOf(r.at(), "text").Text != "worked on it" {
		t.Fatal(r.session(), r.last("user"))
	}
	r.report("done", "more done")
	// The chat itself was left in the last one's session: that moves to the room, the chat gets a new one.
	r.call("POST", "answertodo", map[string]any{"id": "L", "text": "more"})
	r.want("L|L|true")
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if r.c.session() == "s2" {
		t.Fatal("two in one session")
	}
}
