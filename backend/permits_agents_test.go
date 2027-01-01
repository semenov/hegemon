package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Auto mode refuses a step of a task's Claude: the hook tells us, the user is asked, and their yes lets that very step through once.
func TestClaudePermit(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	hook := func(event, command string) string {
		out, err := handleLocal(localRequest{Cmd: "permit", Chat: r.at().meta.ID, Text: string(mustJSON(map[string]any{"hook_event_name": event, "tool_name": "Bash",
			"tool_input": map[string]any{"command": command, "description": "Deploy the shop", "timeout": 9000}, "reason": "[Production Deploy] It puts the shop online"}))})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	at := func() Todo { r.c.mu.Lock(); defer r.c.mu.Unlock(); return *r.c.anyTask("A") }
	if hook("PreToolUse", "make deploy") != "" {
		t.Fatal("allowed with nobody asked")
	}
	hook("PermissionDenied", "make deploy")
	if a := r.last("ask"); len(at().permits(permitOpen)) != 1 || a.State != "denied" || a.Text != stepLeft {
		t.Fatalf("%+v %+v", at().Permits, a)
	}
	room := r.at()
	report := func(text string) error {
		_, err := r.c.taskCommand(room, localRequest{Cmd: "task", To: "blocked", Text: text})
		return err
	}
	if err := report("It's for the shop.\n\nMay I deploy?\n\n- → Yes"); err == nil || !strings.Contains(err.Error(), "unask") {
		t.Fatal("its own question stands for the user's Allow:", err)
	}
	if err := report("The shop has to go online."); err != nil {
		t.Fatal(err)
	}
	r.line(turnDone)
	r.want("|A!|true")
	if q := at().Skipped; !strings.Contains(q, "It puts the shop online") || !strings.Contains(q, "make deploy") || !strings.Contains(q, "Claude's own automatic review") {
		t.Fatal(q)
	}
	// Another agent's yes, and one passed on by the chat, are none.
	for _, in := range []messageIn{{Text: "Allow", by: "x"}, {Text: "Allow", inChat: true}} {
		if status, _ := answerTask(r.c.meta.ID, "A", in); status != 409 {
			t.Errorf("%+v is taken", in)
		}
	}
	answerTask(r.c.meta.ID, "A", messageIn{Text: "Allow"})
	r.want("A|A|true")
	r.got("Run exactly this, to the letter")
	if hook("PreToolUse", "make deploy-all") != "" {
		t.Error("a yes to one step lets another through")
	}
	if hook("PreToolUse", "make deploy") != permitAllowed {
		t.Error("the user's yes changes nothing")
	}
	if hook("PreToolUse", "make deploy") != "" {
		t.Error("it holds twice")
	}
	// Refused, and not needed after all.
	hook("PermissionDenied", "rm -rf build")
	if _, err := r.c.taskCommand(room, localRequest{Cmd: "task", To: "unask", Text: "It's cleaned another way"}); err != nil || len(at().permits(permitOpen)) != 0 {
		t.Error(err)
	}
	// Where Claude asks and waits.
	r.line(`{"type":"control_request","request_id":"q7","request":{"subtype":"can_use_tool","tool_name":"Bash","input":{"command":"make push"}}}`)
	r.got("The app will ask the user")
	if len(at().permits(permitOpen)) != 1 {
		t.Errorf("%+v", at().Permits)
	}
}

// With Codex itself, and a stand-in for its model and reviewer: LUNOKOD_CODEX=1 go test -run 'TestCodexPermit$'
func TestCodexPermit(t *testing.T) {
	c, home, _, _ := codexRig(t, "8797")
	type m = map[string]any
	steps := func(s ...m) string { return "<<<" + string(mustJSON(s)) + ">>>" }
	file := filepath.Join(home, "DENY.txt")
	step := m{"cmd": "touch " + file, "ask": "It's outside"}
	c.mu.Lock()
	c.todos = append(c.todos, Todo{ID: "T-c", Text: "Поставь " + steps(step, m{"say": "Left."}), Created: time.Now().UnixMilli(), Auto: true, Model: "cx:gpt-5.6-sol"})
	c.saveTasks()
	c.mu.Unlock()
	go c.autoStep()
	at := func() *Todo { return c.anyTask("T-c") }
	agWait(t, c, "the step noted", func() bool { return len(at().permits(permitOpen)) == 1 })
	c.mu.Lock()
	room := getChat(at().Room)
	c.mu.Unlock()
	agWait(t, room, "its turn over", func() bool { return !room.busy() })
	if _, err := c.taskCommand(room, localRequest{Cmd: "task", To: "blocked", Text: "Нужно положить файл."}); err != nil {
		t.Fatal(err)
	}
	go c.autoStep()
	agWait(t, c, "the question", func() bool { return at().asksPermit() })
	c.mu.Lock()
	if q := at().Skipped; !strings.Contains(q, "The stand-in refuses.") || !strings.Contains(q, "touch "+file) {
		t.Error(q)
	}
	c.mu.Unlock()
	if _, err := os.Stat(file); err == nil {
		t.Fatal("it ran before the user's yes")
	}
	if status, resp := answerTask(c.meta.ID, "T-c", messageIn{Text: "Разрешить\n\n" + steps(step, m{"say": "Put."})}); status != 200 {
		t.Fatal(resp)
	}
	agWait(t, c, "the step run", func() bool { _, err := os.Stat(file); return err == nil })
	agWait(t, c, "the yes used up", func() bool { return len(at().Permits) == 0 })
}
