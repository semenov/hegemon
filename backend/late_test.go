package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

// closeDir has the disk take nothing in the folder until the func is called.
func closeDir(t *testing.T, dir string) (open func()) {
	os.MkdirAll(dir, 0o700)
	os.Chmod(dir, 0o500)
	open = func() { os.Chmod(dir, 0o700) }
	t.Cleanup(open)
	return open
}

// fromDisk forgets what's in memory, as a restart does.
func fromDisk() {
	taskStore.Lock()
	taskStore.byID = nil
	taskStore.Unlock()
	linkStore.Lock()
	linkStore.byID = nil
	linkStore.Unlock()
}

func notices(c *Chat) (out []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, it := range c.items {
		if it.Kind == "notice" {
			out = append(out, it.State+":"+it.Text)
		}
	}
	return out
}

func waitSaved(t *testing.T) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); unsavedFiles() != ""; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("never saved: ", unsavedFiles())
		}
	}
}

// The disk takes no tasks for a while: a new one isn't said to be added, and what's done, cancelled and deleted meanwhile is there after a restart.
func TestLateTasks(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "auto", map[string]any{"paused": true})
	r.add("done", "off", "gone", "back")
	if losing() != "" {
		t.Fatal(losing())
	}
	was := lateRetry
	lateRetry = 100 * time.Millisecond
	t.Cleanup(func() { lateRetry = was })
	open := closeDir(t, tasksDir())

	st, resp := addTodo(r.c.meta.ID, mustJSON(map[string]string{"text": "new", "client_id": "new"}))
	if e, _ := resp.(map[string]string); st != 500 || !strings.Contains(e["error"], "can't be saved: its folder can't be written to") || russian(e["error"]) == e["error"] {
		t.Fatal(st, resp)
	}
	r.c.mu.Lock()
	if _, err := r.c.claudeAdds(localRequest{Text: "x", Title: "x"}, "claude"); err == nil {
		t.Error("an agent's is said to be added")
	}
	if len(r.c.todos) != 4 {
		t.Error("in the list: ", len(r.c.todos))
	}
	i := r.c.todoAt("done")
	d := r.c.todos[i]
	d.Done, d.Result = time.Now().UnixMilli(), "did it"
	r.c.todos = append(r.c.todos[:i:i], r.c.todos[i+1:]...)
	r.c.doneTodos = append([]Todo{d}, r.c.doneTodos...)
	r.c.todosChanged()
	r.c.mu.Unlock()
	if _, err := r.c.cancelTask("off", "no use", ""); err != nil {
		t.Fatal(err)
	}
	dropTask("gone")
	r.c.mu.Lock()
	r.c.removeTodo("gone")
	r.c.mu.Unlock()

	if !strings.HasPrefix(losing(), "task hgm-") || len(atWork()) == 0 {
		t.Error("a restart would lose it: ", losing())
	}
	for end := time.Now().Add(5 * time.Second); !strings.Contains(strings.Join(notices(r.c), "\n"), "error:This project's tasks aren't being saved: its folder"); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the user isn't told: ", notices(r.c))
		}
	}
	open()
	waitSaved(t)
	for end := time.Now().Add(5 * time.Second); !strings.HasSuffix(strings.Join(notices(r.c), "\n"), "tasks are saved again"); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("nor that it's over: ", notices(r.c))
		}
	}
	if n := strings.Count(strings.Join(notices(r.c), "\n"), "This project's tasks"); n != 2 {
		t.Error("told ", n, notices(r.c))
	}
	if losing() != "" {
		t.Error(losing())
	}
	fromDisk()
	o, dn := projectTasks("one")
	if len(o) != 1 || o[0].ID != "back" || len(dn) != 2 {
		t.Fatalf("%+v\n%+v", o, dn)
	}
	for _, x := range dn {
		if x.ID == "done" && x.Result != "did it" || x.ID == "off" && !x.Cancelled {
			t.Errorf("%+v", x)
		}
	}
	if st := r.call("POST", "todos", map[string]any{"text": "new", "client_id": "new"}); st != 200 {
		t.Error("sent again it isn't added")
	}
}

// Links and the inbox the same; and the server's last try as it stops.
func TestLateLinksInbox(t *testing.T) {
	emptyState(t)
	addLink(Link{ID: "l1", Kind: linkAsk, From: LinkSide{Task: "a"}})
	addLink(Link{ID: "l2", Kind: linkAsk, From: LinkSide{Task: "a"}})
	open := closeDir(t, linksDir())
	editLink("l1", func(l *Link) { l.Told = "first" })
	editLink("l1", func(l *Link) { l.Told = "last" })
	addLink(Link{ID: "l3", Kind: linkAsk, From: LinkSide{Task: "a"}})
	dropLink("l2")
	if losing() != "link l1, not saved yet" {
		t.Error(losing())
	}
	open()
	lastTry()
	if losing() != "" {
		t.Error(losing())
	}
	fromDisk()
	if l := linksWhere(func(*Link) bool { return true }); len(l) != 2 || l[0].Told != "last" || l[1].ID != "l3" {
		t.Errorf("%+v", l)
	}

	inbox.mu.Lock()
	was := inbox.inboxFile
	inbox.mu.Unlock()
	t.Cleanup(func() { inbox.mu.Lock(); inbox.inboxFile = was; inbox.mu.Unlock() })
	open = closeDir(t, stateDir)
	inbox.mu.Lock()
	readInbox()
	inbox.Notices = []Entry{{ID: "n/1"}}
	saveInbox()
	inbox.mu.Unlock()
	if losing() != "the inbox, not saved yet" {
		t.Error(losing())
	}
	saveLate()
	open()
	saveLate()
	data, _ := os.ReadFile(inboxPath())
	if losing() != "" || !strings.Contains(string(data), `"n/1"`) {
		t.Error(losing(), string(data))
	}
}

// A background command of Codex's that writes without end keeps only the end of it.
func TestCodexOutputCut(t *testing.T) {
	was := cxOutputMost
	cxOutputMost = 3 << 20
	t.Cleanup(func() { cxOutputMost = was })
	f, err := os.CreateTemp(t.TempDir(), "x")
	if err != nil {
		t.Fatal(err)
	}
	r := &cxRun{file: f}
	for range 100 {
		r.write(strings.Repeat("a", 100<<10))
		if st, _ := f.Stat(); st.Size() > cxOutputMost || st.Size() != r.size {
			t.Fatal(st.Size(), r.size)
		}
	}
	r.write("the end")
	if out, _ := readTail(f.Name(), 100); !strings.HasSuffix(out, "the end") {
		t.Fatal(out)
	}
	r.end()
}
