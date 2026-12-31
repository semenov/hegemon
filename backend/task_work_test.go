package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"unicode/utf8"
)

func (r *autoRig) todo(id string) Todo {
	r.c.gitOver() // what's looked up after a task's end is part of it here
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, t := range append(append([]Todo{}, r.c.todos...), r.c.doneTodos...) {
		if t.ID == id {
			return t
		}
	}
	return Todo{}
}

func (r *autoRig) command(how, text string) (string, error) {
	return handleLocal(localRequest{Cmd: "task", Chat: r.at().meta.ID, To: how, Text: text})
}

// held adds tasks with the queue held, to set them up; auto on then starts it.
func (r *autoRig) held(ids ...string) {
	r.call("POST", "auto", map[string]any{"on": false})
	r.add(ids...)
}

// A long entry is kept whole for the task's page, and is short on the cards.
func TestLongStep(t *testing.T) {
	r := newAutoRig(t)
	r.held("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")
	long := strings.TrimSpace(strings.Repeat("found it ", 180))
	r.command("step", long)
	r.command("step", strings.Repeat("a log ", 5000))
	a := r.todo("A").forApp()
	var got []string
	for _, e := range a.Events {
		if e.Kind == evStep {
			got = append(got, e.Text)
		}
	}
	if len(got) != 2 || got[0] != long || utf8.RuneCountInString(got[1]) != maxEntry+1 {
		t.Fatalf("%q", got)
	}
	if n := utf8.RuneCountInString(a.Steps[0].Text); n != 301 {
		t.Fatal(n)
	}
}

// A blocked task doesn't hold up the next; the answer brings it back in its own session.
func TestTaskBlocked(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B", "C")
	r.call("PATCH", "todos", map[string]any{"id": "B", "follows": true})
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C|true")
	first := r.session()
	r.command("step", "Looked at\nthe code")
	if s := r.todo("A").steps(); len(s) != 1 || s[0].Text != "Looked at the code" {
		t.Fatalf("%+v", s)
	}
	r.report("blocked", "The rest is on branch a.\n\nBuy it?\n\n- → Yes\n- → No")
	r.want("C|A!,B~,C|true")
	if a := r.todo("A"); a.Skipped != "The rest is on branch a.\n\nBuy it?" || strings.Join(a.Replies, ",") != "Yes,No" || a.Session.ID != first {
		t.Fatalf("%+v", a)
	}
	if r.session() == first {
		t.Fatal("C is in A's session")
	}
	// Answered while C is being done: next, with what continues it; the same request twice is one.
	r.add("D")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "Yes"})
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "Yes"})
	r.want("C|C,A,B,D|true")
	if r.call("POST", "answertodo", map[string]any{"id": "C", "text": "do it so"}) != 200 {
		t.Fatal("not passed on to the one being done")
	}
	r.got("do it so")
	r.report("done", "did C")
	r.want("A|A,B,D|true")
	if r.session() != first || r.last("user").Text != "Yes" {
		t.Fatalf("not A's session, or %q", r.last("user").Text)
	}
	r.got("Buy it?")
	r.report("done", "did A")
	r.want("B|B,D|true")
	if r.session() != first {
		t.Fatal("B isn't in A's session")
	}
	r.report("done", "did B")
	r.want("D|D|true")
	r.report("done", "did D")
	r.want("||true")
	if a := r.todo("A"); a.Result != "did A" || a.Done == 0 || len(a.steps()) != 1 {
		t.Fatalf("%+v", a)
	}

	// Something more on a finished one, the queue held: only that one is done.
	r.held("E")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "And in blue"})
	waitFor(t, "A again", func() bool { return strings.HasPrefix(r.state(), "A|") && r.busy() })
	if r.session() != first {
		t.Fatal("not A's session")
	}
	r.got("the user has something to add")
	r.report("done", "blue")
	r.want("|E|false")
	r.call("DELETE", "todos?todo=A", nil)
	if r.todo("A").ID != "" {
		t.Fatal("still there")
	}
}

// The project's chat files what the user asks for: with the message's picture, after another task,
// or to wait; it passes on answers, and can't report on tasks.
func TestChatTasks(t *testing.T) {
	r := newAutoRig(t)
	cmd := func(how, key, text string, hold bool) string {
		t.Helper()
		out, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: how, Key: key, Text: text, Hold: hold})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	r.call("POST", "messages", map[string]any{"text": "make it blue, and later the icon", "client_id": "m1",
		"images": []imageIn{{Data: "aGk=", MediaType: "image/jpeg", Thumb: "dGh1bWI="}}})
	cmd("add", "", "make it blue", false)
	cmd("add", "", "the icon", true)
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "done", Text: "x"}); err == nil {
		t.Fatal("the chat reported on a task")
	}
	r.c.mu.Lock()
	blue, icon, n := r.c.todos[0], r.c.todos[1], len(r.c.todos)
	r.c.mu.Unlock()
	if n != 2 || !blue.Auto || icon.Auto || blue.By != "chat" || blue.Pictures != 1 || blue.Thumb == "" {
		t.Fatalf("%+v %+v", blue, icon)
	}
	if r.at() != r.c {
		t.Fatal("started in the middle of the chat's turn")
	}
	r.line(turnDone)
	waitFor(t, "the task", func() bool { return r.at() != r.c && r.busy() })
	if u := r.last("user"); u.Text != "make it blue" || len(u.Images) != 1 {
		t.Fatalf("%+v", u)
	}
	room := r.at().meta.ID
	if _, err := handleLocal(localRequest{Cmd: "fresh", Chat: room, Text: "x"}); err == nil {
		t.Fatal("a task's session started over")
	}
	r.report("blocked", "Which blue?")
	waitFor(t, "a question", func() bool { return r.todo(blue.ID).Skipped != "" })
	r.call("POST", "messages", map[string]any{"text": "the light one"})
	r.got("needs the user")
	cmd("answer", strings.ToUpper(blue.Key), "the light one", false)
	r.line(turnDone)
	waitFor(t, "the answer", func() bool { return r.at() != r.c && r.busy() && r.last("user").Text == "the light one" })
	r.report("done", "blue")
	waitFor(t, "done", func() bool { return r.todo(blue.ID).Done > 0 })
	cmd("add", blue.Key, "a bit darker", false)
	waitFor(t, "what continues it", func() bool { return r.at() != r.c && r.busy() })
	if r.at().meta.ID != room || r.last("user").Text != "a bit darker" {
		t.Fatal("not in its conversation")
	}
	if s := cmd("list", "", "", false); !strings.Contains(s, "being done now") || !strings.Contains(s, "waits for the user to start it") {
		t.Fatal(s)
	}
}

func TestTaskStopAndAdd(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B|true")
	for i := 0; i < maxClaudeTasks; i++ {
		if _, err := r.command("add", "a bug"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.command("add", "one more"); err == nil {
		t.Fatal("no end to Claude's own tasks")
	}
	r.report("stop", "The build is broken")
	waitFor(t, "a stop", func() bool { return strings.HasPrefix(r.state(), "|A!,B,") && strings.HasSuffix(r.state(), "false") })
}

// The folder is left on the branch the task began on, or the next one starts on the unfinished work.
func TestTaskBranch(t *testing.T) {
	r := newAutoRig(t)
	r.c.mu.Lock()
	dir := r.c.projectDir()
	r.c.mu.Unlock()
	git := func(args ...string) {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	git("init", "-q", "-b", "main")
	defer os.RemoveAll(dir + "/.git")
	r.add("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")
	git("checkout", "-q", "-b", "task-a")
	if _, err := r.command("blocked", "Which?"); err == nil || !strings.Contains(err.Error(), "main") {
		t.Fatal(err)
	}
	git("checkout", "-q", "-b", "main")
	r.report("blocked", "Which?")
	r.want("|A!|true")
}

// The question and its answers come through whole, however long the report (Dec 24: cut at 1000, they
// were lost), and a report without a question is refused.
func TestBlockedQuestion(t *testing.T) {
	r := newAutoRig(t)
	r.held("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")
	for _, bad := range []string{"", "It's all on branch a.", "May I?\n\n- one\n- two", "What now?\n\n" + strings.Repeat("long ", 200) + "?"} {
		if _, err := r.command("blocked", bad); err == nil {
			t.Fatalf("taken: %q", bad)
		}
	}
	long := strings.Repeat("What was found. ", 200)
	r.report("blocked", long+"\n\nMay I apply it to base?\n\n- → Yes\n- → No")
	r.want("|A!|true")
	a := r.todo("A")
	if !strings.HasPrefix(a.Skipped, long) || !strings.HasSuffix(a.Skipped, "\n\nMay I apply it to base?") || strings.Join(a.Replies, ",") != "Yes,No" {
		t.Fatalf("%q %q", a.Skipped, a.Replies)
	}
	if s := a.short().Skipped; len(s) > 700 || theQuestion(s) != "May I apply it to base?" {
		t.Fatalf("the card: %q", s)
	}
	if ev := a.forApp().Events; ev[len(ev)-1].Text != "May I apply it to base?" {
		t.Fatalf("the history: %+v", ev)
	}
	s := clipReport(strings.Repeat("я", 20000)+"\n\nГде?\n\n- → Тут", 1000)
	if q, re := splitReplies(s); theQuestion(q) != "Где?" || len(re) != 1 || utf8.RuneCountInString(s) > 1100 {
		t.Fatalf("%q", s)
	}
}

func TestAllTasks(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B|true")
	r.report("done", "did A")
	r.want("B|B|true")
	var got []string
	for _, x := range allTasks() {
		if x.Chat == r.c.meta.ID {
			got = append(got, fmt.Sprintf("%s %s %v %v", x.ID, x.Project, x.Running, x.Done > 0))
		}
	}
	if strings.Join(got, ",") != "B one true false,A one false true" {
		t.Fatal(got)
	}
}

// The open tasks come in the same order every time, whatever the map of chats gives: by project name,
// each project's in its queue's order.
func TestAllTasksOrder(t *testing.T) {
	focusSetup(t)
	var want []string
	for i, name := range []string{"alpha", "Beta", "delta", "Gamma", "zeta"} {
		c := addChat(fmt.Sprintf("bbbbbbb%d-2222-4333-8444-555555555555", 9-i), name)
		c.mu.Lock()
		c.todos = []Todo{{ID: name + "2", Text: "x", Created: 2}, {ID: name + "1", Text: "x", Created: 1}}
		c.mu.Unlock()
		want = append(want, name+"2", name+"1")
	}
	for range 50 {
		var got []string
		for _, x := range allTasks() {
			got = append(got, x.ID)
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("%v, not %v", got, want)
		}
	}
}
