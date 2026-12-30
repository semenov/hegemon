package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenRouterErrors(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "k")
	for raw, want := range map[string]string{
		`{"type":"provider.quota","status":402,"message":"Insufficient credits. Add more using https://openrouter.ai/settings/credits"}`:                orNoMoney,
		`{"type":"provider.api","message":"This request requires more credits, or fewer max_tokens. You requested up to 65536, but can only afford 9"}`: orNoMoney,
		`{"type":"provider.api","status":403,"message":"Key limit exceeded (total limit). Manage it using https://openrouter.ai/settings/keys"}`:        orKeyLimit,
		`{"type":"provider.auth","status":401,"message":"Missing Authentication header"}`:                                                               orNoKey,
		`{"type":"provider.api","status":429,"message":"Rate limited"}`:                                                                                 "Rate limited",
	} {
		if got := orError(json.RawMessage(raw), ocError(json.RawMessage(raw))); got != want {
			t.Errorf("%s: %s", raw, got)
		}
	}
}

func setBalance(t *testing.T, total, used float64) {
	balanceMu.Lock()
	balance = &balanceInfo{Total: total, Used: used}
	balanceMu.Unlock()
}

// The money is gone: the task fails with what to do, which stops nobody else's; the others on OpenRouter wait until
// there's more.
func TestTaskOutOfMoney(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "k")
	setBalance(t, 10, 9.99)
	t.Cleanup(func() { orHalt(""); balanceMu.Lock(); balance = nil; balanceMu.Unlock() })
	r := newAutoRig(t)
	r.add("a")
	r.c.autoStep()
	orHalt(orNoMoney) // as ocTurnEnded does
	r.c.mu.Lock()
	r.c.taskTurnEnded("a", orNoMoney, false)
	x, a := r.c.todos[0], r.c.auto()
	other := r.c.canRun(Todo{Model: "or:x/y"})
	r.c.mu.Unlock()
	if !x.Failed || x.Skipped != orTaskNoMoney || a.Fails != 0 || other {
		t.Errorf("%+v, fails %d, another may start: %v", x, a.Fails, other)
	}
	if _, hit := limitOf("or:x/y"); hit {
		t.Error("there's no limit that ends by itself")
	}
	setBalance(t, 20, 9.99)
	if orHalted() != "" {
		t.Error("still halted with credits added")
	}
}

// What a task has taken from the balance: its runs' alone, a subagent's money too.
func TestTaskCost(t *testing.T) {
	r := newAutoRig(t)
	r.add("a")
	r.c.autoStep()
	room := r.at()
	r.c.mu.Lock()
	r.c.todos[0].Runs[0].CostFrom = 0.5
	room.mu.Lock()
	room.meta.Model, room.meta.Engine, room.meta.Session, room.meta.CostUSD = "or:x/y", engineOpenCode, "ses_1", 0.7
	s := &ocServer{chats: map[string]*Chat{"ses_1": room, "ses_2": room}}
	room.oc.srv = s
	room.mu.Unlock()
	r.c.mu.Unlock()
	s.dispatch([]byte(`{"type":"session.step.ended","data":{"sessionID":"ses_1","cost":0.02}}`))
	s.dispatch([]byte(`{"type":"session.step.ended","data":{"sessionID":"ses_2","cost":0.01}}`))
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	r.c.finishTask("a", "done")
	d := r.c.doneTodos[0]
	if got := d.forApp(); got.Cost < 0.2299 || got.Cost > 0.2301 || got.Model != "or:x/y" || d.short().Cost != got.Cost {
		t.Errorf("%v on %q", got.Cost, got.Model)
	}
	room.mu.Lock()
	room.oc.srv = nil
	room.mu.Unlock()
}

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
		{"or:x/y", [3]string{"or:x/y", "", "cx:x"}},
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
	for sent, want := range map[string]string{"": "", "default": claudeNamed, "chat": "", "or:x/y": "or:x/y", "cx:x": "cx:x"} {
		c.mu.Unlock()
		status, resp := editTodo(c.meta.ID, mustJSON(map[string]string{"id": "chat", "model": sent}))
		c.mu.Lock()
		if status != 200 || c.todos[0].Model != want {
			t.Errorf("%q: %q %v", sent, c.todos[0].Model, resp)
		}
	}
}

// Tasks of a chat on a paid model, with the real OpenCode and a stand-in for OpenRouter, so nothing is spent:
// openrouterRig is a chat on the real `opencode` with a stand-in for OpenRouter; reqs is all that it was asked.
func openrouterRig(t *testing.T, port string) (c *Chat, reqs string, credits func(string)) {
	if os.Getenv("TOWER_OPENROUTER_TASKS") == "" {
		t.Skip("TOWER_OPENROUTER_TASKS=1 runs it")
	}
	emptyState(t)
	home, _ := os.MkdirTemp("", "hegemon-or")
	home = realPath(home)
	t.Cleanup(func() { os.RemoveAll(home) })
	for _, d := range []string{"DATA", "CONFIG", "STATE", "CACHE"} { // not the user's OpenCode: no login there
		t.Setenv("XDG_"+d+"_HOME", filepath.Join(home, d))
	}
	reqs = filepath.Join(home, "requests.jsonl")
	credits = func(s string) { os.WriteFile(reqs+".credits", []byte(s), 0o600) }
	credits("10")
	mock := exec.Command("python3", "-u", "../tools/openrouter-mock.py", port, reqs)
	if err := mock.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mock.Process.Kill(); mock.Wait() })
	t.Setenv("OPENROUTER_API_KEY", "stand-in")
	t.Setenv("TOWER_OPENROUTER", "http://127.0.0.1:"+port+"/v1/")
	softGateJudge = defaultSoftGateJudges // the stand-in is asked first, the chat being on it
	t.Cleanup(func() { softGateJudge = nil })
	t.Setenv("OPENCODE_CONFIG_CONTENT", `{"provider":{"openrouter":{"options":{"baseURL":"http://127.0.0.1:`+port+`/v1"}}}}`)
	bin := filepath.Join(home, "bin", "hegemon")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	t.Setenv("PATH", filepath.Dir(bin)+":"+os.Getenv("PATH"))
	os.MkdirAll(filepath.Join(home, "p"), 0o755)
	was := conf()
	cfg.ProjectsDir = home
	t.Cleanup(func() { cfg = was; orHalt("") })
	go serveLocal(socketPath())
	c = testChat(t, newUUID())
	c.meta.Project, c.meta.Model, c.meta.Engine = "p", standInModel, engineOpenCode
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
	if s, err := ocUp(); err != nil { // its models take a moment, the first time in an empty home some seconds
		t.Fatal(err)
	} else {
		waitFor(t, "the models", func() bool { ms, _ := s.models(); return len(ms) > 0 })
	}
	refreshBalance()
	return c, reqs, credits
}

const standInModel = "or:~deepseek/deepseek-flash-latest"

// TOWER_OPENROUTER_TASKS=1 go test -run TestOpenCodeRestarts
func TestOpenCodeRestarts(t *testing.T) {
	c, reqs, _ := openrouterRig(t, "8794")
	(&autoRig{t: t, c: c}).agentRestarts(reqs, standInModel, false) // the stand-in asks no questions
}

// TOWER_OPENROUTER_TASKS=1 go test -run TestOpenRouterTask (10 s)
func TestOpenRouterTask(t *testing.T) {
	c, _, credits := openrouterRig(t, "8796")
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
	done := `{"cmd":"hegemon task done <<'EOF'\nAll right\nEOF"},{"say":"ok"}`

	x := over(add("Paid", `[{"cmd":"hegemon task step 'Half way'"},{"cmd":"echo x > a.txt"},`+done+`]`))
	// Four answers and the gate for the one command that isn't ours, a cent each.
	if x.Result != "All right" || x.Model != standInModel || x.Cost < 0.0499 || x.Cost > 0.0501 {
		t.Errorf("%q on %q for $%.4f", x.Result, x.Model, x.Cost)
	}

	credits("0") // it runs out
	a := add("Runs out", `[`+done+`]`)
	b := add("Waits", `[`+done+`]`)
	if x = over(a); !x.Failed || x.Skipped != orTaskNoMoney {
		t.Errorf("without money: %+v", x)
	}
	c.autoStep()
	c.mu.Lock()
	if i := c.todoAt(b); i < 0 || c.todos[i].Running || c.todos[i].Skipped != "" || c.auto().Paused {
		t.Errorf("the other one: %+v", c.todos)
	}
	c.mu.Unlock()
	credits("20")
	refreshBalance()
	if x = over(b); x.Result != "All right" { // by itself
		t.Errorf("with money again: %+v", x)
	}
	if status, resp := answerTodo(c.meta.ID, mustJSON(map[string]string{"id": a, "text": "Go on"})); status != 200 {
		t.Fatal(resp)
	}
	if x = over(a); x.Result == "" && !x.Failed {
		t.Errorf("after Continue: %+v", x)
	}
	t.Logf("after Continue: %q %q $%.2f", x.Result, x.Skipped, x.Cost)
}
