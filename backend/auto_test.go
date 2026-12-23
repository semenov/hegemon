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
	quiet := autoQuiet
	autoQuiet = 0
	limitsMu.Lock()
	was := limits
	limits = nil
	limitsMu.Unlock()
	t.Cleanup(func() {
		autoQuiet = quiet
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

// line: Claude says it (its messages were taken first).
func (r *autoRig) line(l string) {
	r.c.mu.Lock()
	p := r.c.proc
	r.c.markSent(len(r.c.queued))
	r.c.mu.Unlock()
	r.c.handleLine(p, []byte(l))
}

func (r *autoRig) report(how, text string) {
	r.t.Helper()
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: how, Text: text}); err != nil {
		r.t.Fatal(err)
	}
	r.line(turnDone)
}

// state: "now | the list, ! for skipped | on".
func (r *autoRig) state() string {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	var l []string
	for _, x := range r.c.todos {
		l = append(l, x.ID+map[bool]string{true: "!"}[x.Skipped != ""]+map[bool]string{true: "~"}[x.Waits != ""])
	}
	a := r.c.meta.Auto
	if a == nil {
		a = &Auto{}
	}
	return fmt.Sprintf("%s|%s|%v", a.Now, strings.Join(l, ","), a.On)
}

func (r *autoRig) want(s string) {
	r.t.Helper()
	for i := 0; i < 150; i++ {
		if r.state() == s && (strings.HasPrefix(s, "|") || r.busy()) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	r.t.Fatalf("%q, want %q", r.state(), s)
}

func (r *autoRig) busy() bool {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.c.busy()
}

func (r *autoRig) last(kind string) Item {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for i := len(r.c.items) - 1; i >= 0; i-- {
		if r.c.items[i].Kind == kind {
			return *r.c.items[i]
		}
	}
	return Item{}
}

func (r *autoRig) session() string {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.c.session()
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
	r.add("A", "B", "C", "D", "E", "F")
	r.call("PATCH", "todos", map[string]any{"id": "B", "follows": true})
	r.call("PATCH", "todos", map[string]any{"id": "E", "follows": true})
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("|A,B,C,D,E,F|true") // Claude is still on the user's own

	// The user's conversation: its notes are saved before the first task.
	r.line(turnDone)
	waitFor(t, "the notes", func() bool { return r.last("user").Text == saveText && r.busy() })
	first := r.session()
	r.line(turnDone)
	r.want("A|A,B,C,D,E,F|true")
	if r.session() == first {
		t.Fatal("the same session")
	}
	r.got("hegemon task done")
	if r.call("DELETE", "todos?todo=A", nil) != 409 || r.call("PATCH", "todos", map[string]any{"id": "A", "text": "x"}) != 409 {
		t.Fatal("changed while it's being done")
	}

	// B continues A: the same session. C doesn't: a new one, and no turn for notes.
	second := r.session()
	r.report("done", "did A")
	r.want("B|B,C,D,E,F|true")
	if r.session() != second {
		t.Fatal("B isn't in A's session")
	}
	r.report("done", "did B")
	r.want("C|C,D,E,F|true")
	if r.session() == second || r.last("user").Text != "do C" {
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
	waitFor(t, "a nudge", func() bool { return r.last("user").Text == "Go on with the task." && r.busy() })
	r.report("done", "did C")

	// Skipped: it stays, and E, which continues it, isn't done either.
	r.want("D|D,E,F|true")
	r.report("skip", "needs a password")
	r.want("F|D!,E~,F|true")
	r.report("done", "did F")
	r.want("|D!,E~|false")
	sum := r.last("text").Text
	for _, s := range []string{"4 done, 1 needs you", "- **do A**: did A", "- **do D** (needs you): needs a password"} {
		if !strings.Contains(sum, s) {
			t.Fatalf("no %q in %s", s, sum)
		}
	}

	// On again: D waits for the user's word, and so does E after it.
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("|D!,E~|false")
	// Edited, it's taken again: a second message, not the first one's ID.
	r.call("PATCH", "todos", map[string]any{"id": "D", "text": "do D, the password is there"})
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("D|D,E|true")
	if r.last("user").Text != "do D, the password is there" {
		t.Fatalf("%+v", r.last("user"))
	}
	r.got("Auto mode did the user's tasks") // the summary, with the next message

	// The user writes: the chat is theirs.
	r.call("POST", "messages", map[string]any{"text": "wait"})
	r.want("|D!,E~|false")
	r.line(turnDone)
	time.Sleep(50 * time.Millisecond)
	r.want("|D!,E~|false")
	// It's settled there: Claude reports it, and what waited for it is free.
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "done", Text: "did D"}); err != nil {
		t.Fatal(err)
	}
	r.want("|E|false")
}

func TestAutoStopAndOff(t *testing.T) {
	r := newAutoRig(t)
	r.add("A", "B")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B|true")
	// Stop: off, the task stays.
	r.line(`{"type":"result","subtype":"error_during_execution","is_error":true}`)
	r.want("|A,B|false")
	if n := r.last("notice"); !strings.Contains(n.Text, "you stopped Claude") {
		t.Fatalf("%+v", n)
	}
	// Switched off in the middle: this one is finished, the next doesn't start.
	r.call("POST", "auto", map[string]any{"on": true})
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B|true")
	r.call("POST", "auto", map[string]any{"on": false})
	r.want("A|A,B|false")
	r.report("done", "did A")
	r.want("|B|false")
}

func TestAutoErrors(t *testing.T) {
	r := newAutoRig(t)
	retry := autoRetry
	autoRetry = 0
	defer func() { autoRetry = retry }()
	const failed = `{"type":"result","subtype":"error","is_error":true,"result":"API Error: 529"}`
	step := func() { r.c.autoStep() }
	r.add("A", "B", "C")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C|true")

	// A limit is waited out, and the task goes on from there.
	limit := func(status string, resets time.Time) {
		raw, _ := json.Marshal(map[string]any{"status": status, "resetsAt": resets.Unix()})
		setLimits(raw)
	}
	limit("rejected", time.Now().Add(time.Hour))
	r.line(`{"type":"result","subtype":"success","is_error":true,"result":"You've hit your session limit"}`)
	step()
	r.c.mu.Lock()
	until, busy := time.UnixMilli(r.c.meta.Auto.Until), r.c.busy()
	r.c.setAuto(func(a *Auto) { a.Until = 1 }) // an hour later
	r.c.mu.Unlock()
	if busy || time.Until(until) < 50*time.Minute {
		t.Fatalf("busy %v, until %s", busy, until)
	}
	limit("allowed", time.Now().Add(5*time.Hour))
	step()
	r.want("A|A,B,C|true")
	if r.last("user").Text != "Go on with the task." {
		t.Fatalf("%+v", r.last("user"))
	}

	// Errors: tried again a few times, then the next task; two failed in a row end it.
	for i := 0; i < 2*(autoTries+1); i++ {
		waitFor(t, "another try", func() bool { step(); return r.busy() })
		r.line(failed)
	}
	r.want("|A!,B!,C|false")
	if s := r.last("text").Text; !strings.Contains(s, "2 failed") || !strings.Contains(s, "two tasks in a row failed") {
		t.Fatal(s)
	}
	// What failed is tried again next time.
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C|true")

	// The week's limit isn't waited for.
	limit("rejected", time.Now().Add(72*time.Hour))
	r.line(`{"type":"result","subtype":"success","is_error":true,"result":"You've hit your weekly limit"}`)
	r.want("|A,B,C|false")
}

// The server stopped in the middle of a task: it goes on after the start.
func TestAutoRestart(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")
	r.c.mu.Lock()
	r.c.meta.Started = true
	os.MkdirAll(chatsDir(), 0o755)
	r.c.writeLocked()
	r.c.proc.stop()
	r.c.mu.Unlock()
	chatsMu.Lock()
	chats = map[string]*Chat{}
	chatsMu.Unlock()
	loadChats()
	if r.c = getChat("aaaaaaaa-2222-4333-8444-555555555555"); r.c == nil {
		t.Fatal("not saved")
	}
	r.c.autoStep()
	r.want("A|A|true")
	if r.last("user").Text != "Go on with the task." {
		t.Fatalf("%+v", r.last("user"))
	}
	r.report("done", "did A")
	r.want("||false")
}
