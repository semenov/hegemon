package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func (r *autoRig) meta(c *Chat) ChatMeta {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.meta
}

const claudeSays = `{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"Half of it is there"}]}}`

// The chat goes to another agent in the middle of its answer: Claude is ended, and what's cut off is to be taken up.
func TestSwitchInTheMiddle(t *testing.T) {
	r := newAutoRig(t)
	if st, _ := r.c.send(messageIn{Text: "paint it", ClientID: "1"}); st != 200 {
		t.Fatal(st)
	}
	r.lineIn(r.c, claudeSays)
	r.c.mu.Lock()
	p := r.c.proc
	if st, _ := r.c.changeModel("cx:gpt-5.6-sol", "", false); st != 409 {
		t.Error("an older app's switch in the middle of an answer went through")
	}
	cut := r.c.unfinished()
	if cut == nil || !cut.Turn || cut.Early || len(cut.Queued) > 0 {
		t.Fatalf("%+v", cut)
	}
	gone := r.c.switchEngine("cx:gpt-5.6-sol", "", cut)
	m := r.c.meta
	if r.c.busy() || r.c.proc != nil || m.Engine != engineCodex || m.Cut == nil || m.Cut.To == "" || !strings.Contains(m.Handoff, "Half of it") || !strings.Contains(m.Handoff, "paint it") {
		t.Errorf("%+v", m)
	}
	if !strings.Contains(m.Cut.note(false), "in the middle") {
		t.Error(m.Cut.note(false))
	}
	r.c.mu.Unlock()
	gone()
	select {
	case <-p.done:
	default:
		t.Error("the old one still runs")
	}
	if n := lastOf(r.c, "notice"); !strings.HasSuffix(n.Text, "goes on from here") {
		t.Error(n.Text)
	}
}

// The limit was there before anything was done: the message itself is sent again to the one that takes over.
func TestSwitchAtTheLimit(t *testing.T) {
	r := newAutoRig(t)
	r.c.meta.Engine, r.c.meta.Model, r.c.meta.Session = engineCodex, "cx:gpt-5.6-sol", "thread"
	r.c.put(&Item{ID: "u-1", Kind: "user", Text: "paint it green", State: "sent"})
	r.c.put(&Item{ID: "t-1", Kind: "turn", Error: "You've hit your usage limit.", Limit: true})
	if st, resp := patchChat(r.c.meta.ID, mustJSON(map[string]any{"model": "", "go_on": true})); st != 200 {
		t.Fatal(st, resp)
	}
	waitFor(t, "the message", func() bool { return strings.Contains(r.sentText(), "paint it green") })
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if r.c.meta.Engine != "" || r.c.item("u-1") == nil || r.c.items[len(r.c.items)-1].ID != "u-1" {
		t.Errorf("%+v", r.c.meta)
	}
	if n := strings.Count(r.sentText(), "paint it green"); n != 1 {
		t.Errorf("told %d times", n)
	}
	if r.c.meta.Cut != nil {
		t.Error("the cut stays")
	}
}

// Stopped by the user, or ended well: the switch itself starts nothing.
func TestSwitchStartsNothing(t *testing.T) {
	r := newAutoRig(t)
	r.c.meta.Engine, r.c.meta.Model = engineCodex, "cx:gpt-5.6-sol"
	r.c.put(&Item{ID: "u-1", Kind: "user", Text: "hello", State: "sent"})
	r.c.put(&Item{ID: "n-1", Kind: "notice", Text: "Interrupted"})
	r.c.put(&Item{ID: "t-1", Kind: "turn"})
	patchChat(r.c.meta.ID, mustJSON(map[string]any{"model": "", "go_on": true}))
	time.Sleep(200 * time.Millisecond)
	if m := r.meta(r.c); r.sentText() != "" || m.Cut != nil || !strings.Contains(m.Handoff, "hello") {
		t.Errorf("%q %+v", r.sentText(), m)
	}
}

// Back to an agent that was here: its own session, with what was said since.
func TestSwitchBack(t *testing.T) {
	r := newAutoRig(t)
	was := homeDir
	homeDir = t.TempDir()
	defer func() { homeDir = was }()
	c := r.c
	c.mu.Lock()
	defer c.mu.Unlock()
	c.meta.Session = "claudes"
	dir := filepath.Join(homeDir, ".claude", "projects", "x")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "claudes.jsonl"), nil, 0o644)
	c.put(&Item{ID: "u1", Kind: "user", Text: "first", State: "sent"})
	c.put(&Item{ID: "t1", Kind: "turn"})
	c.put(&Item{ID: "u2", Kind: "user", Text: "at the limit", State: "sent"})
	c.put(&Item{ID: "t2", Kind: "turn", Error: "You've hit your limit"})
	c.changeModel("cx:gpt-5.6-sol", "", false)
	if c.meta.Session != "" || !strings.Contains(c.meta.Handoff, "first") {
		t.Fatalf("%+v", c.meta)
	}
	c.changeModel("", "", false) // nothing was said to Codex
	if c.meta.Session != "claudes" || !c.meta.Started || strings.Contains(c.meta.Handoff, "first") || !strings.Contains(c.meta.Handoff, "at the limit") {
		t.Fatalf("back at once: %+v", c.meta)
	}
	c.changeModel("cx:gpt-5.6-sol", "", false)
	c.meta.Handoff, c.meta.Session, c.meta.Started = "", "codexs", true
	c.put(&Item{ID: "u3", Kind: "user", Text: "to codex", State: "sent"})
	c.put(&Item{ID: "t3", Kind: "turn"})
	c.changeModel("sonnet", "", false)
	if c.meta.Session != "claudes" || !strings.Contains(c.meta.Handoff, "to codex") || !strings.Contains(c.meta.Handoff, "now back to you") || strings.Contains(c.meta.Handoff, "first") {
		t.Fatalf("back: %+v", c.meta)
	}
	c.meta.Handoff = "" // told
	c.put(&Item{ID: "f", Kind: "fresh"})
	c.changeModel("cx:gpt-5.6-sol", "", false)
	if c.meta.Session != "" || c.meta.Started {
		t.Fatalf("a session from before a fresh start: %+v", c.meta)
	}
}

// The chat's tasks go over with it: the one that waits for its limit, those in the queue, not those given to an agent by name.
func TestTasksFollowTheChat(t *testing.T) {
	codexLimit(t, 1, time.Now().Add(time.Hour)) // nothing is started there
	r := newAutoRig(t)
	r.add("a", "b", "c", "d")
	r.call("PATCH", "todos", map[string]any{"id": "c", "model": "go:deepseek-v4.1-flash"})
	r.call("PATCH", "todos", map[string]any{"id": "d", "model": "cx:gpt-5.6-luna"}) // the agent the chat goes to, but picked
	r.want("a|a,b,c,d|true")
	room := r.at()
	r.line(claudeSays)
	r.line(`{"type":"result","subtype":"success","is_error":true,"result":"You've hit your session limit · resets 3pm"}`)
	waitFor(t, "the wait", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		l := r.c.todoList()
		return l[0].Limit && l[0].Until > 0
	})
	if x := lastOf(room, "turn"); !x.Limit {
		t.Errorf("%+v", x)
	}
	r.c.mu.Lock()
	r.c.setAuto(func(a *Auto) { a.Paused = true }) // the next stays where it is
	r.c.changeModel("cx:gpt-5.6-sol", "", true)
	models := map[string]string{}
	for _, x := range r.c.todoList() {
		models[x.ID] = x.Model
	}
	j := r.job("a")
	r.c.mu.Unlock()
	if models["a"] != "cx:gpt-5.6-sol" || models["b"] != "cx:gpt-5.6-sol" || models["c"] != "go:deepseek-v4.1-flash" || models["d"] != "cx:gpt-5.6-luna" {
		t.Error(models)
	}
	if j.Sent || j.Err != "" {
		t.Errorf("%+v", j)
	}
	m := r.meta(room)
	if m.Engine != engineCodex || !strings.Contains(m.Handoff, "Half of it") || m.Cut == nil || !strings.Contains(m.Cut.note(true), "in the middle") {
		t.Errorf("%+v", m)
	}
	if n := lastOf(r.c, "notice"); !strings.Contains(n.Text, "go over with it: 2. These stay") || !strings.Contains(n.Text, "(OpenCode)") || !strings.Contains(n.Text, "(Codex)") {
		t.Error(n.Text)
	}
	note := autoNote(Todo{Key: "k", Model: m.Model}, false, true, false, nil, "", projectRules{})
	if !strings.Contains(note, "you take it over") || !strings.Contains(note, "look at what changed") {
		t.Error(note)
	}
}

// One task alone goes to another agent from its page, while it's being done; and back to Claude it goes on at once.
func TestRunningTaskMoves(t *testing.T) {
	codexLimit(t, 1, time.Now().Add(time.Hour))
	r := newAutoRig(t)
	r.add("a")
	r.want("a|a|true")
	room := r.at()
	r.line(claudeSays)
	r.c.mu.Lock()
	r.c.opening = map[string]bool{"a": true} // not till it's set up
	r.c.mu.Unlock()
	if st := r.call("PATCH", "todos", map[string]any{"id": "a", "model": "cx:gpt-5.6-sol"}); st != 409 {
		t.Error("moved while it's just starting")
	}
	r.c.mu.Lock()
	r.c.opening = nil
	r.c.mu.Unlock()
	if st := r.call("PATCH", "todos", map[string]any{"id": "a", "model": "sonnet"}); st != 400 {
		t.Error("an unknown model of Claude's was taken")
	}
	r.c.mu.Lock()
	r.c.setAuto(func(a *Auto) { a.Paused = true })
	r.c.mu.Unlock()
	// It's Claude's by the chat; named, it's the same: nothing moves.
	if st := r.call("PATCH", "todos", map[string]any{"id": "a", "model": "default"}); st != 200 || r.meta(room).Engine != "" || !r.busy() {
		t.Error("the same agent")
	}
	r.c.autoMu.Lock() // the new one isn't started here
	if st := r.call("PATCH", "todos", map[string]any{"id": "a", "model": "cx:gpt-5.6-sol"}); st != 200 {
		t.Error("not moved")
	}
	if m := r.meta(room); m.Engine != engineCodex || !strings.Contains(m.Handoff, "Half of it") {
		t.Errorf("%+v", m)
	}
	before := len(r.sentText())
	if st := r.call("PATCH", "todos", map[string]any{"id": "a", "model": "chat"}); st != 200 {
		t.Error("not moved back")
	}
	r.c.autoMu.Unlock()
	waitFor(t, "Claude has it again", func() bool { return strings.Contains(r.sentText()[before:], "you take it over") })
	if s := r.sentText()[before:]; !strings.Contains(s, "do a") || !strings.Contains(s, "Half of it") {
		t.Error(s)
	}
	if now, _, _ := strings.Cut(r.state(), "|"); now != "a" {
		t.Error(r.state())
	}
}

func TestMoves(t *testing.T) {
	t.Setenv("LUNOKOD_AGENTS", "staged")
	emptyState(t)
	codexLimit(t, 1, time.Now().Add(time.Hour))
	cxModelsMu.Lock()
	was := cxModelsList
	cxModelsList = []modelInfo{{Value: "cx:gpt-5.6-sol", Name: "GPT-5.6 Sol", Engine: engineCodex}}
	cxModelsMu.Unlock()
	agentsMu.Lock()
	known := agentsKnown
	agentsKnown = map[string]agentInfo{agentClaude: {ID: agentClaude, State: agentReady}, engineCodex: {ID: engineCodex, State: agentReady},
		engineOpenCode: {ID: engineOpenCode, State: agentAbsent}, engineAntigravity: {ID: engineAntigravity, State: agentOut}}
	agentsMu.Unlock()
	defer func() {
		cxModelsMu.Lock()
		cxModelsList = was
		cxModelsMu.Unlock()
		agentsMu.Lock()
		agentsKnown = known
		agentsMu.Unlock()
	}()
	if m := moves(); len(m) != 1 || m[0].Engine != "" {
		t.Errorf("Codex at its limit: %+v", m)
	}
	codexLimit(t, 0.4, time.Now().Add(time.Hour))
	if m := moves(); len(m) != 2 || m[1].Model != "cx:gpt-5.6-sol" || m[1].Name != "GPT-5.6 Sol" {
		t.Errorf("%+v", m)
	}
}
