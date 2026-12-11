package main

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// What Claude Code 2.1.341 streamed for a background command (sleep 4; echo bg-done) and a
// background agent ("reply with pong"), cut down (testdata/background.jsonl): the cards get
// the outcome when each task ends, the chat's state lists what runs meanwhile, and the idle
// reaper leaves Claude up while anything does.
func TestBackgroundTasks(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	defer func() { stateDir = old }()

	c := newChat(ChatMeta{ID: "11111111-2222-4333-8444-777777777777", Project: "p"})
	p := &claudeProc{}
	c.proc = p
	f, err := os.Open("testdata/background.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	var lines [][]byte
	for sc.Scan() {
		lines = append(lines, append([]byte(nil), sc.Bytes()...))
	}
	tool := func(name string) *Item {
		for _, it := range c.items {
			if it.Kind == "tool" && it.Tool == name && it.Parent == "" {
				return it
			}
		}
		t.Fatalf("no %s card", name)
		return nil
	}

	// Up to the agent's launch: both run, the cards say so, the state lists both.
	for _, l := range lines[:9] {
		c.handleLine(p, l)
	}
	c.mu.Lock()
	bash, agent := tool("Bash"), tool("Agent")
	if bash.Bg == nil || bash.Bg.Status != "running" || bash.Bg.Type != "bash" || bash.Result != "" {
		t.Fatalf("bash while running: %+v %q", bash.Bg, bash.Result)
	}
	if agent.Bg == nil || agent.Bg.Status != "running" || agent.Bg.Type != "agent" || agent.Result != "" {
		t.Fatalf("agent while running: %+v %q", agent.Bg, agent.Result)
	}
	if n := len(c.state.Background); n != 2 || c.state.Background[0].Item != bash.ID {
		t.Fatalf("state: %+v", c.state.Background)
	}
	if !c.busyInBackground() {
		t.Fatal("busy in the background")
	}
	c.mu.Unlock()

	for _, l := range lines[9:] {
		c.handleLine(p, l)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	bash, agent = tool("Bash"), tool("Agent")
	if bash.Bg.Status != "completed" || !strings.Contains(bash.Result, "bg-done") || !strings.Contains(bash.Result, "exited with code 0") {
		t.Fatalf("bash at the end: %+v %q", bash.Bg, bash.Result)
	}
	if bash.DurationMS < 4000 || !strings.Contains(bash.Bg.Summary, "completed (exit code 0)") {
		t.Fatalf("bash duration %d, summary %q", bash.DurationMS, bash.Bg.Summary)
	}
	if agent.Bg.Status != "completed" || agent.Result != "pong" || agent.Bg.Tokens == 0 || agent.Bg.Summary != "" {
		t.Fatalf("agent at the end: %+v %q", agent.Bg, agent.Result)
	}
	if len(c.state.Background) != 0 || c.busyInBackground() {
		t.Fatalf("nothing runs: %+v", c.state.Background)
	}

	// Claude going away ends what was still running.
	c.bgItems["x"] = bash.ID
	cp := *bash
	cp.Bg = &Background{Task: "x", Type: "bash", Status: "running"}
	c.put(&cp)
	c.state.Background = []BgTask{{Task: "x", Type: "bash"}}
	c.endBackground()
	if s := c.item(bash.ID).Bg.Status; s != "stopped" || len(c.state.Background) != 0 {
		t.Fatalf("after Claude went: %s", s)
	}

	// A task ending while Claude is idle leaves a line saying so (Claude answers by itself next);
	// mid-turn it doesn't.
	notices := func() (n []string) {
		for _, it := range c.items {
			if it.Kind == "notice" {
				n = append(n, it.Text)
			}
		}
		return
	}
	before := len(notices())
	end := func(task, status, summary string) {
		c.bgItems[task] = bash.ID
		c.state.Background = []BgTask{{Task: task, Type: "bash", Description: "Fail on purpose"}}
		c.mu.Unlock()
		c.handleLine(p, []byte(`{"type":"system","subtype":"task_notification","task_id":"`+task+`","status":"`+status+`","summary":"`+summary+`"}`))
		c.mu.Lock()
	}
	c.setStatus("working", "")
	end("y", "completed", "")
	if len(notices()) != before {
		t.Fatalf("mid-turn: %v", notices())
	}
	c.setStatus("idle", "")
	end("z", "failed", "Background command \\\"Fail on purpose\\\" failed with exit code 3")
	n := notices()
	if len(n) != before+1 || n[len(n)-1] != "Background command “Fail on purpose” failed (exit code 3)" {
		t.Fatalf("idle: %q", n)
	}

	// A foreground step reported as a task (a subagent's commands are) isn't background.
	c.tools["toolu_fg"] = bash.ID
	cp = *c.item(bash.ID)
	cp.Bg = nil
	c.put(&cp)
	c.mu.Unlock()
	c.handleLine(p, []byte(`{"type":"system","subtype":"background_tasks_changed","tasks":[{"task_id":"fg","task_type":"local_bash"}]}`))
	c.handleLine(p, []byte(`{"type":"system","subtype":"task_started","task_id":"fg","tool_use_id":"toolu_fg","is_backgrounded":false,"task_type":"local_bash"}`))
	c.handleLine(p, []byte(`{"type":"system","subtype":"task_notification","task_id":"fg","status":"completed","summary":"Sleep"}`))
	c.mu.Lock()
	if len(c.state.Background) != 0 || c.item(bash.ID).Bg != nil || len(notices()) != before+1 {
		t.Fatalf("foreground: %+v %+v %q", c.state.Background, c.item(bash.ID).Bg, notices())
	}
}
