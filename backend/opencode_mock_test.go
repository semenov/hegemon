package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Nothing goes over to another agent or model by itself.
func TestWhoDoesIt(t *testing.T) {
	emptyState(t)
	c := addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	t.Cleanup(func() { // else TestPlanning, run after it, counts it
		chatsMu.Lock()
		delete(chats, c.meta.ID)
		chatsMu.Unlock()
	})
	c.mu.Lock()
	defer c.mu.Unlock()
	on := func(model string) { c.meta.Model, c.meta.Engine = model, engineOf(model) }
	c.meta.Auto = &Auto{Paused: true}
	c.todos = []Todo{{ID: "chat"}, {ID: "claude", Model: claudeNamed}, {ID: "codex", Model: "cx:x"}}
	for _, x := range []struct {
		chat string
		want [3]string
	}{
		{"", [3]string{"", "", "cx:x"}},
		{"haiku", [3]string{"haiku", "haiku", "cx:x"}},
		{"cx:y", [3]string{"cx:y", "", "cx:x"}},
		{"go:x", [3]string{"go:x", "", "cx:x"}},
		{"ag:z", [3]string{"ag:z", "", "cx:x"}},
	} {
		on(x.chat)
		for i, got := range c.todoList() {
			if got.Model != x.want[i] || got.Chosen != (i > 0) {
				t.Errorf("on %q, %s: %q %v", x.chat, got.ID, got.Model, got.Chosen)
			}
		}
	}
	// One that Claude did is Claude's when there's more to it, whatever the chat is on.
	on("cx:y")
	done := time.Now().UnixMilli()
	for _, x := range [][2]string{{"", claudeNamed}, {"cx:y", ""}, {"cx:old", "cx:old"}} {
		if got, _ := c.onceMore(Todo{Done: done, Model: x[0]}); got != x[1] {
			t.Errorf("%q goes on as %q", x[0], got)
		}
	}
	on("haiku")
	if m, _ := c.onceMore(Todo{Done: done}); m != "" {
		t.Error("Claude's in a chat on Claude goes by the chat")
	}
	for sent, want := range map[string]string{"": "", "default": claudeNamed, "chat": "", "go:x": "go:x", "or:x/y": goUsual, "cx:x": "cx:x"} {
		c.mu.Unlock()
		status, resp := editTodo(c.meta.ID, mustJSON(map[string]string{"id": "chat", "model": sent}))
		c.mu.Lock()
		if status != 200 || c.todos[0].Model != want {
			t.Errorf("%q: %q %v", sent, c.todos[0].Model, resp)
		}
	}
}

// opencodeRig is a chat on the real `opencode` with a stand-in for the subscription's models, so nothing of it is used; reqs is all
// that it was asked.
func opencodeRig(t *testing.T, port string) (c *Chat, reqs string) {
	if os.Getenv("LUNOKOD_OPENCODE") == "" {
		t.Skip("LUNOKOD_OPENCODE=1 runs it")
	}
	emptyState(t)
	home, _ := os.MkdirTemp("", "lunokod-or")
	home = realPath(home)
	t.Cleanup(func() { os.RemoveAll(home) })
	for _, d := range []string{"DATA", "CONFIG", "STATE", "CACHE"} { // not the user's OpenCode: no login there
		t.Setenv("XDG_"+d+"_HOME", filepath.Join(home, d))
	}
	reqs = filepath.Join(home, "requests.jsonl")
	mock := exec.Command("python3", "-u", "../tools/opencode-mock.py", port, reqs)
	if err := mock.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mock.Process.Kill(); mock.Wait() })
	t.Setenv("OPENCODE_API_KEY", "stand-in")
	withGo(t, 0, 0, 0)
	withAgents(t, map[string]string{engineOpenCode: agentReady}) // the only judge, too
	softGateJudge = defaultSoftGateJudges
	t.Cleanup(func() { softGateJudge = nil })
	t.Setenv("OPENCODE_CONFIG_CONTENT", `{"provider":{"opencode-go":{"options":{"baseURL":"http://127.0.0.1:`+port+`/v1"}}}}`)
	bin := filepath.Join(home, "bin", "lunokod")
	if err := buildServer(bin); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(bin)+":"+os.Getenv("PATH"))
	os.MkdirAll(filepath.Join(home, "p"), 0o755)
	was := conf()
	cfg.ProjectsDir = home
	t.Cleanup(func() { cfg = was })
	go serveLocal(socketPath())
	c = testChat(t, newUUID())
	c.meta.Project, c.meta.Model, c.meta.Engine = "p", goUsual, engineOpenCode
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	t.Cleanup(func() {
		if s := ocRunning(); s != nil {
			s.stop()
			<-s.gone
		}
		chatsMu.Lock()
		delete(chats, c.meta.ID)
		chatsMu.Unlock()
	})
	if s, err := ocUp(nil); err != nil { // its models take a moment, the first time in an empty home some seconds
		t.Fatal(err)
	} else {
		waitFor(t, "the models", func() bool { ms, _ := s.models(); return len(ms) > 0 })
	}
	return c, reqs
}

// LUNOKOD_OPENCODE=1 go test -run TestOpenCodeRestarts
func TestOpenCodeRestarts(t *testing.T) {
	c, reqs := opencodeRig(t, "8794")
	(&autoRig{t: t, c: c}).agentRestarts(reqs, goUsual, false) // the stand-in asks no questions
}

// LUNOKOD_OPENCODE=1 go test -run TestOpenCodeTask (10 s)
func TestOpenCodeTask(t *testing.T) {
	c, _ := opencodeRig(t, "8796")
	add := func(title, script string) string {
		c.mu.Lock()
		defer c.mu.Unlock()
		if _, err := c.claudeAdds(localRequest{Title: title, Text: "<<<" + script + ">>>"}, "chat"); err != nil {
			t.Fatal(err)
		}
		return c.todos[len(c.todos)-1].ID
	}
	over := func(id string) (x Todo) {
		t.Helper()
		for end := time.Now().Add(40 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
			c.mu.Lock()
			for _, l := range [][]Todo{c.doneTodos, c.todos} {
				for _, y := range l {
					if y.ID == id {
						x = c.withDoer(y)
					}
				}
			}
			c.mu.Unlock()
			if x.Done > 0 || x.Skipped != "" {
				return x.forApp()
			}
			c.autoStep()
		}
		t.Fatalf("not over: %+v", x)
		return x
	}
	done := `{"cmd":"lunokod task done <<'EOF'\nAll right\nEOF"},{"say":"ok"}`

	x := over(add("One", `[{"cmd":"lunokod task step 'Half way'"},{"cmd":"echo x > a.txt"},`+done+`]`))
	if x.Result != "All right" || x.Model != goUsual {
		t.Errorf("%q on %q: %+v", x.Result, x.Model, x)
	}
}

// What was saved while OpenRouter was there opens, and goes on with the subscription's models.
func TestOffRouter(t *testing.T) {
	emptyState(t)
	settingsMu.Lock()
	was := settingsNow
	settingsNow = nil
	settingsMu.Unlock()
	t.Cleanup(func() { settingsMu.Lock(); settingsNow = was; settingsMu.Unlock() })
	old := orPrefix + "~z-ai/glm-flash-latest"
	os.WriteFile(settingsPath(), []byte(`{"model":"`+old+`","effort":"high"}`), 0o600)
	os.WriteFile(schedulesPath(), []byte(`[{"id":"sch-1","project":"p","model":"or:x/y","effort":"max"}]`), 0o600)
	os.MkdirAll(tasksDir(), 0o755)
	for key, more := range map[string]string{"hgm-222222": `"status":"new"`, "hgm-333333": `"status":"done","done":5,"runs":[{"started":1,"cost":0.12,"cost_from":0.5}]`} {
		os.WriteFile(taskFile(key), []byte(`{"id":"`+key+`","key":"`+key+`","project":"p","text":"x","model":"`+old+`","effort":"high",`+more+`}`), 0o600)
	}
	if s := settings(); s.Model != "go:glm-5.3-flash" || s.Effort != "" {
		t.Errorf("the settings: %+v", s)
	}
	if l := schedulesOf("p"); len(l) != 1 || l[0].Model != goUsual || l[0].Effort != "" {
		t.Errorf("the schedules: %+v", l)
	}
	open, done := projectTasks("p")
	if len(open) != 1 || open[0].Model != "go:glm-5.3-flash" || open[0].Effort != "" {
		t.Errorf("an open task: %+v", open)
	}
	if len(done) != 1 || done[0].Model != old || done[0].forApp().Cost != 0.12 || doerLabel(done[0].Model, "", "") != "GLM Flash" || done[0].by() != "OpenCode" {
		t.Errorf("a finished one: %+v", done)
	}
	c := newChat(ChatMeta{ID: "c", Project: "p", Engine: engineOpenCode, Session: "ses_1", Model: orPrefix + "~deepseek/deepseek-flash-latest", ModelID: "x", Effort: "high", Started: true, CostUSD: 0.3})
	if m := c.meta; m.Model != goUsual || m.Effort != "" || m.ModelID != "" || m.Session != "ses_1" || m.CostUSD != 0.3 {
		t.Errorf("a chat: %+v", m)
	}
	if m, _ := c.onceMore(done[0]); m != "go:glm-5.3-flash" {
		t.Errorf("a finished one goes on as %q", m)
	}
	for id, m := range fromRouter {
		if !slices.ContainsFunc(goPicked, func(g modelInfo) bool { return g.Value == m.now }) {
			t.Errorf("%s goes to %s, which isn't offered", id, m.now)
		}
	}
}
