package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A task's run sees the commits made in each repository of the project's folder; the store keeps the
// whole timeline and reads it back.
func TestTaskStore(t *testing.T) {
	emptyState(t)
	r := newAutoRig(t)
	r.c.mu.Lock()
	dir := r.c.projectDir()
	r.c.mu.Unlock()
	git := func(repo string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", filepath.Join(dir, repo)}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	for _, repo := range []string{"app", "libs/core"} { // two side by side, the folder itself none
		os.MkdirAll(filepath.Join(dir, repo), 0o755)
		git(repo, "init", "-q", "-b", "main")
		git(repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "start")
	}
	t.Cleanup(func() { os.RemoveAll(filepath.Join(dir, "app")); os.RemoveAll(filepath.Join(dir, "libs")) })

	r.add("A", "B")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B|true")
	r.command("step", "Read the code")
	git("app", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "Fix A\n\nTask: x")
	r.report("done", "did A")
	r.want("B|B|true")

	a := r.todo("A")
	if !strings.HasPrefix(a.Key, "hgm-") || len(a.Key) != 10 || strings.ContainsAny(a.Key[4:], "01oli") {
		t.Fatal(a.Key)
	}
	var kinds []string
	for _, e := range a.Events {
		kinds = append(kinds, e.Kind)
	}
	if strings.Join(kinds, ",") != "added,started,step,done" {
		t.Fatal(kinds)
	}
	if len(a.Runs) != 1 || a.Runs[0].How != "done" || len(a.Runs[0].Repos) != 2 {
		t.Fatalf("%+v", a.Runs)
	}
	for _, repo := range a.Runs[0].Repos {
		want := map[string]int{"app": 1, "libs/core": 0}[repo.Path]
		if repo.Branch != "main" || len(repo.Commits) != want {
			t.Fatalf("%+v", repo)
		}
	}
	if c := a.Runs[0].Repos[0].Commits; c[0].Subject != "Fix A" {
		t.Fatal(c)
	}

	// From the files, as after a restart.
	taskStore.Lock()
	taskStore.byID = nil
	taskStore.Unlock()
	open, done := projectTasks("one")
	if len(open) != 1 || open[0].ID != "B" || len(done) != 1 || done[0].Key != a.Key || done[0].Result != "did A" || len(done[0].Events) != 4 {
		t.Fatalf("%+v %+v", open, done)
	}
	if _, resp := listTasks("", "", strings.ToUpper(a.Key)); len(resp.([]storedTask)) != 1 {
		t.Fatal(resp)
	}

	// Deleted for good.
	r.call("POST", "auto", map[string]any{"on": false})
	r.report("done", "did B")
	r.call("DELETE", "todos?todo=A", nil)
	if _, err := os.Stat(taskFile(a.Key)); !os.IsNotExist(err) {
		t.Fatal("still there")
	}
}

// The tasks a chat's file had move to the store once, and the file keeps a copy as it was.
func TestTaskMigration(t *testing.T) {
	emptyState(t)
	os.MkdirAll(chatsDir(), 0o755)
	id := "bbbbbbbb-2222-4333-8444-555555555555"
	file := filepath.Join(chatsDir(), id+".json")
	data, _ := json.Marshal(map[string]any{
		"meta":       ChatMeta{ID: id, Project: "two"},
		"todos":      []Todo{{ID: "N", Text: "new one", Created: 1}, {ID: "Q", Text: "asks", Created: 2, Skipped: "Which?", Session: &TaskSession{ID: "s1"}}},
		"done_todos": []Todo{{ID: "D", Text: "done one", Created: 0, Done: 5, Result: "ok", Steps: []TaskStep{{At: 3, Text: "a step"}}}},
	})
	os.WriteFile(file, data, 0o600)
	loadChats()
	t.Cleanup(func() { chatsMu.Lock(); delete(chats, id); chatsMu.Unlock() })
	c := getChat(id)
	c.mu.Lock()
	open, done := c.todos, c.doneTodos
	c.mu.Unlock()
	if len(open) != 2 || open[0].ID != "N" || open[1].Skipped != "Which?" || len(done) != 1 || done[0].steps()[0].Text != "a step" || done[0].Key == "" {
		t.Fatalf("%+v %+v", open, done)
	}
	if b, _ := os.ReadFile(file); strings.Contains(string(b), "todos") {
		t.Fatal("the chat's file still has them")
	}
	if b, _ := os.ReadFile(filepath.Join(chatsDir(), "pre-tasks", id+".json")); !strings.Contains(string(b), "new one") {
		t.Fatal("no copy")
	}
	if n := len(storedTasks()); n != 3 {
		t.Fatal(n)
	}
}

func TestFindKeys(t *testing.T) {
	got := findKeys("Done (hgm-k7f3xq), see HGM-K7F3XQ and hgm-abc234.\nimg: AAA+hgm-zzzzzz== x hgm-short")
	if strings.Join(got, ",") != "hgm-k7f3xq,hgm-abc234" {
		t.Fatal(got)
	}
}

// A task Claude adds shows in the chat as a card, which follows it.
func TestTaskCard(t *testing.T) {
	emptyState(t)
	r := newAutoRig(t)
	if out, err := r.command("add", "Tidy the README"); err != nil || !strings.Contains(out, "hgm-") {
		t.Fatal(out, err)
	}
	card := func() Item {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		for _, it := range r.c.items {
			if it.Kind == "task" {
				return *it
			}
		}
		return Item{}
	}
	c := card()
	if c.Todo == nil || c.Todo.Text != "Tidy the README" || !strings.HasPrefix(c.Todo.Key, "hgm-") || c.State != "" {
		t.Fatalf("%+v", c)
	}
	id := c.Todo.ID
	r.call("POST", "auto", map[string]any{"on": true})
	waitFor(t, "running", func() bool { return card().Todo.Running })
	r.command("step", "Read it")
	if s := card().Todo.Steps; len(s) != 1 || s[0].Text != "Read it" {
		t.Fatalf("%+v", s)
	}
	r.report("done", "Tidied")
	waitFor(t, "done", func() bool { return card().Todo.Done > 0 && card().Todo.Result == "Tidied" })
	r.call("DELETE", "todos?todo="+id, nil)
	if c := card(); c.State != "deleted" || c.Todo.Result != "Tidied" {
		t.Fatalf("%+v", c)
	}
}
