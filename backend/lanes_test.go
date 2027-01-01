package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// room is the conversation of a task, which may be one of several being done.
func (r *autoRig) room(id string) *Chat { return getChat(r.todo(id).Room) }

func (r *autoRig) look(ids ...string) {
	for _, id := range ids {
		r.call("POST", "todos", map[string]any{"text": "look at " + id, "client_id": id, "readonly": true})
	}
}

// doing waits until exactly these are being done, each with Claude at it, and take words: just before that an answer is refused ("just
// starting"), and a turn's end finds nobody (TestReportBeforeReading, on a busy computer). They begin one after another: it gives up when none
// has come or gone for as long as patience, not when twelve of them together take longer.
func (r *autoRig) doing(ids ...string) {
	r.t.Helper()
	var got, before []string
	for end := time.Now().Add(patience); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if !sameSet(got, before) {
			end = time.Now().Add(patience)
		}
		before, got = got, nil
		r.c.mu.Lock()
		jobs := r.c.auto().Jobs
		busy := len(r.c.opening) == 0
		r.c.mu.Unlock()
		for _, j := range jobs {
			got = append(got, j.Task)
			room := r.room(j.Task)
			if room == nil {
				busy = false
				continue
			}
			room.mu.Lock()
			busy = busy && room.busy() && room.proc != nil
			room.mu.Unlock()
		}
		if busy && sameSet(got, ids) {
			return
		}
	}
	r.t.Fatalf("being done: %v, not %v", got, ids)
}

func sameSet(a, b []string) bool {
	m := map[string]int{}
	for _, x := range a {
		m[x]++
	}
	for _, x := range b {
		m[x]--
	}
	for _, n := range m {
		if n != 0 {
			return false
		}
	}
	return true
}

func (r *autoRig) reportIn(id, how, text string) {
	r.t.Helper()
	c := r.room(id)
	r.given(c)
	readsAll(c)
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: c.meta.ID, To: how, Text: text}); err != nil {
		r.t.Fatal(err)
	}
	r.lineIn(c, turnDone)
}

func needSandbox(t *testing.T) {
	if !canGuard() {
		t.Skip("no sandbox here")
	}
}

// Those that change nothing go beside the queue, at most maxAside at once, each on its own.
func TestAside(t *testing.T) {
	needSandbox(t)
	r := newAutoRig(t)
	r.call("POST", "messages", map[string]any{"text": "hello"}) // Claude in the chat is busy
	r.add("A", "B")
	r.look("P", "Q", "R", "S", "T")
	r.doing("P", "Q", "R", "S") // not waiting for the chat; no room for T
	r.lineIn(r.c, turnDone)
	r.doing("P", "Q", "R", "S", "A")
	for id, want := range map[string]bool{"R": true, "A": false} {
		c := r.room(id)
		c.mu.Lock()
		if c.proc.readOnly != want || c.meta.ReadOnly != want || strings.Contains(c.proc.cmd.Path, sandboxProgram) != want {
			t.Fatalf("%s: read only %v", id, c.proc.readOnly)
		}
		c.mu.Unlock()
	}
	r.got("one that changes nothing in the project")

	// One waits for a limit: only that one.
	r.lineIn(r.room("R"), `{"type":"result","subtype":"error","is_error":true,"result":"API Error: 529"}`)
	waitFor(t, "R's wait", func() bool { return listed(r.c, "R").Until > 0 })
	if listed(r.c, "A").Until != 0 || listed(r.c, "S").Until != 0 {
		t.Fatal("the others wait too")
	}
	r.call("POST", "answertodo", map[string]any{"id": "S", "text": "and there"})
	if lastOf(r.room("S"), "user").Text != "and there" {
		t.Fatal("not to S")
	}

	// Done: the next of its kind, whatever the queue is at. It can't stop the queue.
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.room("S").meta.ID, To: "stop", Text: "x"}); err == nil {
		t.Fatal("stopped the queue")
	}
	if s, err := handleLocal(localRequest{Cmd: "task", Chat: r.room("S").meta.ID, To: "list"}); err != nil || !strings.Contains(s, "changes nothing in the files") {
		t.Fatal(s, err)
	}
	r.reportIn("S", "done", "saw S")
	waitFor(t, "T", func() bool { return r.todo("T").Running })
	if s := r.todo("S"); s.Result != "saw S" || len(s.Runs) != 1 || s.Runs[0].Repos != nil {
		t.Fatalf("%+v", s)
	}
	r.reportIn("A", "done", "did A")
	waitFor(t, "B", func() bool { return r.todo("B").Running && !r.todo("A").Running })

	// Stop is each one's own.
	r.lineIn(r.room("T"), `{"type":"result","subtype":"error_during_execution","is_error":true}`)
	waitFor(t, "T stopped", func() bool { return !r.todo("T").Running })
	if x := r.todo("T"); x.Auto || !r.todo("B").Running || !r.todo("R").Running {
		t.Fatalf("%+v", x)
	}
	// The mark is changed while it isn't being done: now it takes its turn.
	if r.call("PATCH", "todos", map[string]any{"id": "B", "readonly": true}) != 409 {
		t.Fatal("changed while it's being done")
	}
	r.call("PATCH", "todos", map[string]any{"id": "T", "readonly": false})
	r.call("POST", "starttodo", map[string]any{"id": "T"})
	time.Sleep(50 * time.Millisecond)
	if r.todo("T").Running {
		t.Fatal("two that change files at once")
	}
	r.reportIn("B", "done", "did B")
	waitFor(t, "T again", func() bool { return r.todo("T").Running })
	r.got("for this task it can")
}

// listed is the task as the app gets it.
func listed(c *Chat, id string) Todo {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, x := range c.todoList() {
		if x.ID == id {
			return x
		}
	}
	return Todo{}
}

// What continues a task stays its own, whatever is being done beside it and however the list is put.
func TestAsideFollows(t *testing.T) {
	needSandbox(t)
	r := newAutoRig(t)
	r.held()
	r.look("R")
	r.add("fix", "A", "next")
	r.call("PATCH", "todos", map[string]any{"id": "fix", "follows": true})
	r.call("PATCH", "todos", map[string]any{"id": "next", "follows": true})
	r.call("POST", "auto", map[string]any{"on": true})
	r.doing("R", "A")
	r.call("POST", "ordertodos", map[string]any{"ids": []string{"R", "A", "next", "fix"}})
	r.call("POST", "starttodo", map[string]any{"id": "fix"}) // waits for R all the same
	first := r.room("R")
	r.reportIn("A", "done", "did A")
	waitFor(t, "next", func() bool { return r.todo("next").Running })
	if r.todo("next").Room != r.todo("A").Room {
		t.Fatal("next isn't in A's conversation")
	}
	r.reportIn("R", "done", "found")
	waitFor(t, "R done", func() bool { return r.todo("R").Done > 0 })
	r.reportIn("next", "done", "did next")
	r.doing("fix")
	if r.room("fix") != first {
		t.Fatal("fix isn't in R's conversation")
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	if first.proc.readOnly || first.meta.ReadOnly {
		t.Fatal("it still can't write")
	}
}

// Both go on after a restart; and one saved before there could be several.
func TestAsideRestart(t *testing.T) {
	needSandbox(t)
	r := newAutoRig(t)
	r.add("A")
	r.look("R")
	r.doing("A", "R")
	os.MkdirAll(chatsDir(), 0o755)
	waitFor(t, "sent", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return r.job("A").Sent && r.job("R").Sent
	})
	for _, c := range []*Chat{r.room("A"), r.room("R"), r.c} {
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
	r.c = getChat("aaaaaaaa-2222-4333-8444-555555555555")
	for _, id := range []string{"A", "R"} {
		c := r.room(id)
		c.mu.Lock()
		c.lastUse = time.Now().Add(-2 * autoQuiet)
		c.mu.Unlock()
	}
	r.c.autoStep()
	r.doing("A", "R")
	c := r.room("R")
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.proc.readOnly {
		t.Fatal("it can write after the restart")
	}
}

func TestAutoFromBefore(t *testing.T) {
	var a Auto
	if err := json.Unmarshal([]byte(`{"on":true,"now":"A","until":5,"sent":true,"tries":2,"nudges":1,"fails":1}`), &a); err != nil {
		t.Fatal(err)
	}
	if len(a.Jobs) != 1 || !reflect.DeepEqual(a.Jobs[0], Job{Task: "A", Until: 5, Sent: true, Tries: 2, Nudges: 1}) || a.Until != 0 || a.Fails != 1 {
		t.Fatalf("%+v", a)
	}
	data, _ := json.Marshal(a)
	var b Auto
	if err := json.Unmarshal(data, &b); err != nil || len(b.Jobs) != 1 || !reflect.DeepEqual(b.Jobs[0], a.Jobs[0]) {
		t.Fatalf("%s: %+v %v", data, b, err)
	}
}

// The guard itself: nothing in the folder can be written, a worktree's repository neither; the rest can.
func TestGuard(t *testing.T) {
	needSandbox(t)
	base := t.TempDir()
	main, tree, link := filepath.Join(base, `ma"in`), filepath.Join(base, "tree"), filepath.Join(base, "link")
	os.MkdirAll(main, 0o755)
	git := func(args ...string) {
		if out, err := exec.Command("git", append([]string{"-C", main, "-c", "user.name=x", "-c", "user.email=x@x"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("commit", "-q", "--allow-empty", "-m", "one")
	git("worktree", "add", "-q", "-b", "other", tree)
	os.Symlink(main, link)
	try := func(dir, script string) error {
		bin, args, err := guarded(dir, "/bin/sh", []string{"-c", script})
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		return cmd.Run()
	}
	for _, dir := range []string{main, link, tree} {
		for _, bad := range []string{"echo x > f", "mkdir d", "git branch new", "git -c user.name=x -c user.email=x@x commit --allow-empty -m two", "rm -rf .git"} {
			if try(dir, bad) == nil {
				t.Errorf("%s: went through: %s", dir, bad)
			}
		}
		if err := try(dir, "git status && git log && echo x > "+filepath.Join(base, "outside")); err != nil {
			t.Errorf("%s: %v", dir, err)
		}
	}
}

// The list shows the order they really go in: what the user answered or started is right after the one
// being done, before what continues that one, which still goes on in its own conversation.
func TestAskedNext(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B", "B2", "B3", "C", "D", "D2", "E")
	for _, id := range []string{"B2", "B3", "D2"} {
		r.call("PATCH", "todos", map[string]any{"id": id, "follows": true})
	}
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,B2,B3,C,D,D2,E|true")
	r.report("blocked", "Which?")
	r.want("B|A!,B,B2,B3,C,D,D2,E|true")
	b := r.session()

	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "This"})
	r.want("B|B,A,B2,B3,C,D,D2,E|true")
	r.call("POST", "starttodo", map[string]any{"id": "D"}) // with what continues it
	r.want("B|B,A,D,D2,B2,B3,C,E|true")
	r.call("POST", "starttodo", map[string]any{"id": "E"}) // between D and D2
	r.want("B|B,A,D,E,D2,B2,B3,C|true")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "And that"}) // keeps its place
	r.call("POST", "starttodo", map[string]any{"id": "D"})
	r.want("B|B,A,D,E,D2,B2,B3,C|true")
	// What's dragged before them stays there (order.go), and doesn't mix up what continues what.
	r.call("POST", "ordertodos", map[string]any{"ids": []string{"B", "C", "A", "D", "E", "D2", "B2", "B3"}})
	r.want("B|B,C,A,D,E,D2,B2,B3|true")
	r.call("PATCH", "todos", map[string]any{"id": "D", "auto": false})
	r.call("POST", "starttodo", map[string]any{"id": "D"})
	r.want("B|B,C,A,E,D,D2,B2,B3|true")
	r.c.mu.Lock()
	s := r.c.tasksText(50)
	r.c.mu.Unlock()
	if strings.Contains(s, "waits for the user to start it") {
		t.Fatal(s)
	}

	rooms := map[string]string{}
	left := []string{"B", "C", "A", "E", "D", "D2", "B2", "B3"}
	for i, id := range left {
		r.want(id + "|" + strings.Join(left[i:], ",") + "|true")
		rooms[id] = r.session()
		r.report("done", "did "+id)
	}
	r.want("||true")
	if rooms["B"] != b || rooms["B2"] != b || rooms["B3"] != b || rooms["D2"] != rooms["D"] || rooms["A"] == b || rooms["C"] == rooms["D"] {
		t.Fatalf("%v", rooms)
	}
}

// Started before the one it was to continue, a task goes on its own, and isn't taken for a continuation
// of the one it's put after; what's added after the one being done doesn't come before those asked for.
func TestStartedBeforeItsTask(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B", "C", "D")
	r.call("PATCH", "todos", map[string]any{"id": "C", "follows": true})
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C,D|true")
	r.call("POST", "starttodo", map[string]any{"id": "C"})
	r.want("A|A,C,B,D|true")
	if x := r.todo("C"); x.After != "B" {
		t.Fatalf("%+v", x)
	}
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "add", Key: r.todo("A").Key, Text: "more"}); err != nil {
		t.Fatal(err)
	}
	r.c.mu.Lock()
	more := r.c.todos[2]
	r.c.mu.Unlock()
	if more.Text != "more" || more.After != "A" {
		t.Fatalf("%s: %+v", r.state(), more)
	}
	a := r.session()
	r.report("done", "did A")
	r.want("C|C," + more.ID + ",B,D|true")
	if x := r.todo("C"); x.Follows || r.session() == a {
		t.Fatalf("%+v", x)
	}
	r.report("done", "did C")
	r.want(more.ID + "|" + more.ID + ",B,D|true")
	if r.session() != a {
		t.Fatal("not in A's conversation")
	}
	r.report("done", "did more")
	r.want("B|B,D|true")
}
