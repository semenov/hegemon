package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func (r *autoRig) todo(id string) Todo {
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
	return handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: how, Text: text})
}

// A blocked task doesn't hold up the next; the answer brings it back in its own session.
func TestTaskBlocked(t *testing.T) {
	r := newAutoRig(t)
	r.add("A", "B", "C")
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
	if r.call("POST", "answertodo", map[string]any{"id": "C", "text": "x"}) != 409 {
		t.Fatal("answered while it's being done")
	}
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
	r.want("||false")
	if a := r.todo("A"); a.Result != "did A" || a.Done == 0 || len(a.steps()) != 1 {
		t.Fatalf("%+v", a)
	}

	// Something more on a finished one, auto mode off: only that one is done.
	r.add("E")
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

// A question at the end of the user's own conversation isn't run over by the next task.
func TestTaskKeepsQuestion(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "messages", map[string]any{"text": "look for bugs in the parser, please", "client_id": "m1"})
	r.add("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.line(`{"type":"control_request","request_id":"q1","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","input":{}}}`)
	r.got("the question is kept for them")
	first := r.session()
	r.line(`{"type":"assistant","message":{"id":"x1","content":[{"type":"text","text":"Found two.\n\nFix them?\n\n- → Yes\n- → No"}]}}`)
	r.line(turnDone)
	waitFor(t, "the notes", func() bool { return r.last("user").Text == saveText && r.busy() })
	r.line(turnDone)
	r.want("A|A,q-u-m1!|true")
	q := r.todo("q-u-m1")
	if q.Skipped != "Fix them?" || len(q.Replies) != 2 || q.Session.ID != first {
		t.Fatalf("%+v", q)
	}
	r.call("POST", "answertodo", map[string]any{"id": q.ID, "text": "Yes"})
	r.report("done", "did A")
	r.want("q-u-m1|q-u-m1|true")
	if r.session() != first || r.last("user").Text != "Yes" {
		t.Fatal("not that conversation")
	}
	r.report("done", "fixed")
	r.want("||false")
}

func TestTaskStopAndAdd(t *testing.T) {
	r := newAutoRig(t)
	r.add("A", "B")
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
	r.want("|A!|false")
}

func TestAllTasks(t *testing.T) {
	r := newAutoRig(t)
	r.add("A", "B")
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
