package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// heldAgent puts a stand-in in PATH before what's there. It notes its process and waits for the file "go" before it does anything.
func heldAgent(t *testing.T, name, first, run string) (letGo func(), pids func() []int) {
	dir := t.TempDir()
	go_, ran := filepath.Join(dir, "go"), filepath.Join(dir, "pids")
	os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nif [ \"$1\" = "+first+" ]; then\n  echo $$ >> '"+ran+"'\n"+
		"  while [ ! -e '"+go_+"' ]; do sleep 0.05; done\nfi\nexec "+run+" \"$@\"\n"), 0o755)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	open := func() { os.WriteFile(go_, nil, 0o644) }
	t.Cleanup(open)
	return open, func() (out []int) {
		data, _ := os.ReadFile(ran)
		for _, l := range strings.Fields(string(data)) {
			n, _ := strconv.Atoi(l)
			out = append(out, n)
		}
		return out
	}
}

// slowAG is agRig with an Antigravity that starts when it's let.
func slowAG(t *testing.T) (c *Chat, sent string, letGo func(), pids func() []int) {
	c, _, sent = agRig(t)
	mock, _ := filepath.Abs("../tools/agy-mock.py")
	letGo, pids = heldAgent(t, "agy", "acp", "'"+mock+"'")
	return c, sent, letGo, pids
}

func noneLeft(t *testing.T, pids func() []int) {
	t.Helper()
	waitFor(t, "a process at all", func() bool { return len(pids()) > 0 })
	for end := time.Now().Add(15 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		left := 0
		for _, p := range pids() {
			if syscall.Kill(p, 0) == nil {
				left++
			}
		}
		if left == 0 {
			return
		}
		if time.Now().After(end) {
			t.Fatalf("%d of %v still run", left, pids())
		}
	}
}

func post(t *testing.T, c *Chat, text, id string) {
	t.Helper()
	soon(t, "sending "+text, 2*time.Second, func() {
		if st, resp := callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + c.meta.ID + "/messages", Body: mustJSON(map[string]any{"text": text, "client_id": id})}); st != 200 {
			t.Errorf("%s: %d %v", text, st, resp)
		}
	})
}

// While the agent starts, the list and the version answer, the chat says what goes on, and two messages wait and go in their order.
func TestStartBesideTheChat(t *testing.T) {
	c, sent, letGo, _ := slowAG(t)
	post(t, c, "first", "a")
	post(t, c, "second", "b")
	soon(t, "the list and the version", time.Second, func() { summaries(); listNow(); versionNow(nil) })
	c.mu.Lock()
	if c.state.Status != "starting" || c.state.Activity != "Starting Antigravity" || c.state.ActivityRu == c.state.Activity {
		t.Errorf("%+v", c.state)
	}
	if cut := c.underWay(); cut.Turn || len(cut.Queued) != 2 { // the server's stop now sends both again
		t.Errorf("%+v", cut)
	}
	c.mu.Unlock()
	letGo()
	agWait(t, c, "both answered", func() bool {
		return c.state.Status == "idle" && len(c.heldBack)+len(c.queued) == 0 && c.item("u-b").State == "sent" && c.item("u-a").State == "sent"
	})
	data, _ := os.ReadFile(sent)
	if a, b := strings.Index(string(data), `"first"`), strings.Index(string(data), `"second"`); a < 0 || b < a {
		t.Errorf("another order: %d %d", a, b)
	}
}

// Stop during the start: the agent goes, the messages stay in the chat to be sent again, and the next one starts it anew.
func TestStopWhileStarting(t *testing.T) {
	c, _, letGo, pids := slowAG(t)
	post(t, c, "first", "a")
	waitFor(t, "a process", func() bool { return len(pids()) == 1 })
	soon(t, "Stop", time.Second, func() { interrupt(c.meta.ID) })
	c.mu.Lock()
	if c.state.Status != "idle" || c.item("u-a").State != "failed" || c.item("u-a").Error != startStopped || c.ag.p != nil {
		t.Error(agDump(c))
	}
	c.mu.Unlock()
	noneLeft(t, pids)
	letGo()
	post(t, c, "first", "a")
	agWait(t, c, "the answer", func() bool { return c.state.Status == "idle" && c.item("u-a").State == "sent" })
}

// A message taken back during the start is out of the chat, and never reaches the agent.
func TestTakenBackWhileStarting(t *testing.T) {
	c, sent, letGo, _ := slowAG(t)
	post(t, c, "first", "a")
	post(t, c, "second", "b")
	if st, resp := giveBack(c.meta.ID, mustJSON(map[string]string{"item": "u-a"})); st != 200 {
		t.Fatal(st, resp)
	}
	letGo()
	agWait(t, c, "the other one answered", func() bool {
		return c.state.Status == "idle" && len(c.heldBack)+len(c.queued) == 0 && c.item("u-b").State == "sent" && c.item("u-a") == nil
	})
	if data, _ := os.ReadFile(sent); strings.Contains(string(data), `"first"`) {
		t.Error("it went all the same")
	}
}

// A chat deleted while its agent starts.
func TestLeaveWhileStarting(t *testing.T) {
	c, _, _, pids := slowAG(t)
	post(t, c, "first", "a")
	waitFor(t, "a process", func() bool { return len(pids()) == 1 })
	soon(t, "the deletion", time.Second, func() {
		if st, resp := deleteChat(c.meta.ID, false); st != 200 {
			t.Error(st, resp)
		}
	})
	noneLeft(t, pids)
	if len(pids()) != 1 {
		t.Error("started again for a deleted chat")
	}
}

// An agent that doesn't start: the message isn't lost, and the chat says why.
func TestStartFails(t *testing.T) {
	c, _, _ := agRig(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "agy"), []byte("#!/bin/sh\nsleep 0.2\necho broken >&2\nexit 1\n"), 0o755)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	post(t, c, "first", "a")
	agWait(t, c, "the failure", func() bool { return c.state.Status == "idle" && c.item("u-a").State == "failed" })
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := agDump(c); !strings.Contains(s, "notice") || c.state.TurnStart != nil || len(c.heldBack) > 0 {
		t.Error(s)
	}
}

// A task's agent starts: the project's queue and its chat aren't held, what the user writes to the task comes after the task itself, and
// a cancelled one leaves no process.
func TestTaskStartsBesideTheQueue(t *testing.T) {
	c, sent, letGo, pids := slowAG(t)
	r := &autoRig{t: t, c: c}
	r.add("A")
	waitFor(t, "a process", func() bool { return len(pids()) == 1 })
	soon(t, "the queue", time.Second, func() { c.autoMu.Lock(); c.autoMu.Unlock() })
	soon(t, "the project's chat", time.Second, func() { c.mu.Lock(); c.mu.Unlock() })
	var room *Chat
	waitFor(t, "its conversation", func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		if i := c.todoAt("A"); i >= 0 && !c.gettingReady("A") {
			room = getChat(c.todos[i].Room)
		}
		return room != nil
	})
	post(t, room, "one more thing", "more")
	letGo()
	agWait(t, room, "both", func() bool {
		return room.item("u-more") != nil && room.item("u-more").State == "sent" && len(room.heldBack) == 0
	})
	waitFor(t, "the agent's note of it", func() bool { return strings.Contains(readAll(sent), "one more thing") })
	data, _ := os.ReadFile(sent)
	if a, b := strings.Index(string(data), "do A"), strings.Index(string(data), "one more thing"); a < 0 || b < a {
		t.Errorf("another order: %d %d", a, b)
	}
	c.mu.Lock()
	if j, on := c.auto().job("A"); !on || !j.Sent || len(c.opening) > 0 {
		t.Errorf("%+v %v %v", j, on, c.opening)
	}
	c.mu.Unlock()
}

func TestTaskCancelledWhileStarting(t *testing.T) {
	c, _, _, pids := slowAG(t)
	r := &autoRig{t: t, c: c}
	r.add("A")
	waitFor(t, "a process", func() bool { return len(pids()) == 1 })
	soon(t, "cancelling", time.Second, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if _, err := c.cancelTask("A", "", ""); err != nil {
			t.Error(err)
		}
	})
	noneLeft(t, pids)
	waitFor(t, "nothing is left of it", func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return len(c.opening) == 0 && len(c.auto().Jobs) == 0
	})
}

const fakeCodex = `import json, sys, threading, time
lock = threading.Lock()
def out(m):
    with lock:
        print(json.dumps(m), flush=True)
n = 0
for line in sys.stdin:
    m = json.loads(line)
    if "id" not in m: continue
    p, r = m.get("params") or {}, {}
    if m["method"] == "thread/start":
        n += 1
        r = {"thread": {"id": "thread-%d" % n, "path": ""}, "model": "x"}
    if m["method"] == "thread/resume": r = {"thread": {"id": p["threadId"], "path": ""}, "model": "x"}
    if m["method"] == "turn/start": r = {"turn": {"id": "turn-" + p["clientUserMessageId"]}}
    out({"id": m["id"], "result": r})
    if m["method"] == "turn/start":
        t, turn, item = p["threadId"], {"id": "turn-" + p["clientUserMessageId"], "status": "completed"}, {"type": "userMessage", "id": "m-" + p["clientUserMessageId"], "clientId": p["clientUserMessageId"]}
        out({"method": "turn/started", "params": {"threadId": t, "turn": turn}})
        out({"method": "item/started", "params": {"threadId": t, "turnId": turn["id"], "item": item}})
        out({"method": "turn/completed", "params": {"threadId": t, "turn": turn}})
`

// slowCX is two projects on a stand-in for Codex's server that starts when it's let.
func slowCX(t *testing.T) (a, b *Chat, letGo func(), pids func() []int) {
	r := newAutoRig(t)
	b = addChat("bbbbbbbb-2222-4333-8444-555555555555", "two")
	py := filepath.Join(t.TempDir(), "codex.py")
	os.WriteFile(py, []byte(fakeCodex), 0o644)
	letGo, pids = heldAgent(t, "codex", "app-server", "python3 -u '"+py+"'")
	for _, c := range []*Chat{r.c, b} {
		c.meta.Engine, c.meta.Model, c.meta.Session, c.meta.Started = engineCodex, "cx:gpt-5.6-sol", "", false
	}
	t.Cleanup(func() {
		if s := cxRunning(); s != nil {
			s.stop()
			<-s.gone
		}
	})
	return r.c, b, letGo, pids
}

func answeredCX(c *Chat, id string) func() bool {
	return func() bool {
		it := c.item("u-" + id)
		return it != nil && it.State == "sent" && c.state.Status == "idle"
	}
}

// Codex's common server: two chats wait for one start; one that's stopped doesn't end it for the other.
func TestSharedStart(t *testing.T) {
	a, b, letGo, pids := slowCX(t)
	claude := addChat("cccccccc-2222-4333-8444-555555555555", "two")
	post(t, a, "first", "a")
	post(t, b, "second", "b")
	post(t, claude, "to Claude", "c") // it waits for nobody
	claude.mu.Lock()
	if claude.proc == nil {
		t.Error("Claude waits for Codex")
	}
	claude.mu.Unlock()
	soon(t, "who else asks for the server", time.Second, func() { cxRunning(); reapCodex() })
	interrupt(a.meta.ID)
	letGo()
	agWait(t, b, "the other's answer", answeredCX(b, "b"))
	if n := len(pids()); n > 2 { // the second with our hook trusted
		t.Errorf("%d servers", n)
	}
	a.mu.Lock()
	if a.item("u-a").State != "failed" || a.starting != nil {
		t.Error(agDump(a))
	}
	a.mu.Unlock()
	post(t, a, "again", "a2")
	agWait(t, a, "its own answer", answeredCX(a, "a2"))
}

// Nobody waits for it any more: it goes.
func TestSharedStartCalledOff(t *testing.T) {
	a, b, _, pids := slowCX(t)
	post(t, a, "first", "a")
	post(t, b, "second", "b")
	waitFor(t, "a process", func() bool { return len(pids()) == 1 })
	interrupt(a.meta.ID)
	interrupt(b.meta.ID)
	noneLeft(t, pids)
	if cxRunning() != nil {
		t.Error("it's taken for running")
	}
}

// One chat that's held doesn't keep Codex's events from another.
func TestCodexEventsBesideOneAnother(t *testing.T) {
	a, b, letGo, _ := slowCX(t)
	letGo()
	post(t, a, "first", "a")
	agWait(t, a, "the first answer", answeredCX(a, "a"))
	a.mu.Lock()
	s, thread := a.cx.srv, a.meta.Session
	s.mu.Lock()
	s.inbox = append(s.inbox, cxLine{Method: "item/agentMessage/delta", Params: mustJSON(map[string]any{"threadId": thread, "itemId": "x", "delta": "y"})})
	s.more.Signal()
	s.mu.Unlock()
	defer a.mu.Unlock()
	post(t, b, "second", "b")
	agWait(t, b, "the other's answer", answeredCX(b, "b"))
}
