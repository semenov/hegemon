package main

import (
	"strings"
	"testing"
	"time"
)

// The names people say, over a list like the real one.
func pickModels(t *testing.T) {
	effortModels(t)
	withGo(t, 0, 0, 0)
	pickLists(t)
}

func pickLists(t *testing.T) {
	claude, codex := modelsList, cxModelsList
	t.Cleanup(func() { modelsList, cxModelsList = claude, codex })
	all := levelsOf([]string{"low", "medium", "high", "xhigh", "max"})
	m := func(value, resolved, name, engine string, ls []level) modelInfo {
		return modelInfo{Value: value, Resolved: resolved, Name: name, Engine: engine, Levels: ls, Level: "medium"}
	}
	modelsList = []modelInfo{m("default", "claude-opus-5-6", "Default (recommended)", "", all), m("opus", "claude-opus-5-6", "Opus 5.6", "", all),
		m("claude-opus-5-5", "claude-opus-5-5", "Opus 5.5", "", all), m("claude-opus-5", "claude-opus-5", "Opus 5", "", all),
		{Value: "claude-haiku-4-5", Resolved: "claude-haiku-4-5", Name: "Haiku 4.5"}}
	cxModelsList = nil
	for _, n := range []string{"6-Astra", "6.3-Astra", "6.2-Sol", "6-Luna", "5.6-Luna"} {
		id := "gpt-" + strings.ToLower(n)
		cxModelsList = append(cxModelsList, m("cx:"+id, id, "GPT-"+strings.Replace(n, "-", " ", 1), engineCodex, all))
	}
}

func TestFindModel(t *testing.T) {
	pickModels(t)
	for _, x := range [][4]string{ // said, the agent named -> the model, the level in the name
		{"Carbon", "", "ag:gemini-4-carbon-medium", ""},
		{"gemini carbon", "", "ag:gemini-4-carbon-medium", ""},
		{"Gemini Carbon (High)", "", "ag:gemini-4-carbon-medium", "high"},
		{"gemini-4-neon-xhigh", "", "ag:gemini-4-neon-high", "xhigh"},
		{"Neon extra high", "", "ag:gemini-4-neon-high", "xhigh"},
		{"Orchestrator (Carbon)", "", "ag:gemini-pro-orchestrator", ""},
		{"orchestrator neon", "", "ag:gemini-pro-orchestrator-neon", ""},
		{"astra", "", "cx:gpt-6.3-astra", ""},
		{"GPT-6 Astra", "", "cx:gpt-6-astra", ""},
		{"astra 6", "", "cx:gpt-6-astra", ""},
		{"Luna", "", "cx:gpt-6-luna", ""},
		{"opus", "", "opus", ""},
		{"Claude Opus", "", "opus", ""},
		{"Opus 5.6 · Max", "", "opus", "max"},
		{"opus 5", "", "claude-opus-5", ""},
		{"Claude Opus 5.5", "", "claude-opus-5-5", ""}, // not Antigravity's, where Google keeps what it's told
		{"opus", "antigravity", "ag:claude-opus-5-5-medium", ""},
		{"Qwen4 Max", "", "go:qwen4-max", ""},
		{"kimi", "", "go:kimi-k3.1-pro", ""},
		{"DeepSeek Flash", "", "go:deepseek-v4.1-flash", ""}, // OpenRouter's has just that name
	} {
		m, effort, err := findModel(x[0], x[1])
		if err != nil || m.Value != x[2] || effort != x[3] {
			t.Errorf("%q %s: %q at %q, %v", x[0], x[1], m.Value, effort, err)
		}
	}
	for name, want := range map[string]string{
		"gemini": "Gemini Carbon (--antigravity): low, medium (its usual), high", "flash": "several", "orchestrator": "several",
		"mistral": "no model", "": "no model", "DeepSeek Pro": "OpenRouter", "or:~deepseek/deepseek-pro-latest": "OpenRouter", "карбон": "Gemini Carbon", "high": "no model",
	} {
		if m, _, err := findModel(name, ""); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %q, %v", name, m.Value, err)
		}
	}
	if m, _, err := findModel("DeepSeek Pro", "", "or:~deepseek/deepseek-pro-latest"); err != nil || !paid(m.Value) {
		t.Error("the chat's own paid model", m, err)
	}
	out, err := modelsText("")
	if err != nil || !strings.Contains(out, "- Opus 5.6: low, medium (its usual), high, xhigh, max") || strings.Contains(out, "Default") || !strings.Contains(out, "GPT-5.6 Luna (older") || strings.Contains(out, "GPT-6 Luna (older") {
		t.Error(out, err)
	}
	if _, err := modelsText("grok"); err == nil {
		t.Error("an agent there isn't")
	}
}

func TestPickDoer(t *testing.T) {
	pickModels(t)
	c := testChat(t, newUUID())
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	t.Cleanup(func() {
		chatsMu.Lock()
		delete(chats, c.meta.ID)
		chatsMu.Unlock()
	})
	c.mu.Lock()
	defer c.mu.Unlock()
	c.meta.Auto = &Auto{Paused: true}
	add := func(req localRequest) (Todo, string, error) {
		c.todos = nil
		req.Text, req.Title = "x", "x"
		out, err := c.claudeAdds(req, "chat")
		if err != nil {
			if len(c.todos) > 0 {
				t.Errorf("%+v: refused, but added", req)
			}
			return Todo{}, "", err
		}
		return c.todos[0], out, nil
	}
	for _, x := range []struct {
		on, level     string // the chat
		req           localRequest
		model, effort string // of the task, as it'll be done
		says          string
	}{
		{"", "", localRequest{Model: "carbon", Effort: "high"}, "ag:gemini-4-carbon-high", "", "Gemini Carbon · High, Antigravity"},
		{"", "", localRequest{Engine: "codex", Model: "astra", Effort: "Extra High"}, "cx:gpt-6.3-astra", "xhigh", "GPT-6.3 Astra · XHigh, Codex"},
		{"", "", localRequest{Model: "opus 5.5"}, "claude-opus-5-5", "", "Opus 5.5, Claude"},
		{"", "", localRequest{Effort: "high"}, "", "high", "Opus 5.6 · High, Claude"},
		{"opus", "max", localRequest{Effort: "low"}, "opus", "low", "Opus 5.6 · Low"},
		{"opus", "max", localRequest{Effort: "usual"}, "opus", "", "Opus 5.6, Claude"},
		{"", "max", localRequest{Effort: "usual"}, "", "medium", "Medium"},
		{"opus", "max", localRequest{Model: "opus"}, "opus", "", "Opus 5.6, Claude"},
		{"cx:gpt-6-luna", "", localRequest{Engine: "claude", Effort: "high"}, "", "high", "Claude"},
		{"cx:gpt-6-luna", "", localRequest{Effort: "high"}, "cx:gpt-6-luna", "high", "GPT-6 Luna · High, Codex"},
		{"ag:gemini-4-neon-low", "", localRequest{Effort: "high"}, "ag:gemini-4-neon-high", "", "Gemini Neon · High"},
		{"or:~z-ai/glm-flash-latest", "", localRequest{Effort: "high"}, "or:~z-ai/glm-flash-latest", "high", "GLM Flash · High"}, // the user's own choice
	} {
		c.meta.Model, c.meta.Effort, c.meta.Engine = x.on, x.level, engineOf(x.on)
		got, out, err := add(x.req)
		model, effort := c.doer(got)
		if err != nil || model != x.model || effort != x.effort || !strings.Contains(out, "done by") || !strings.Contains(out, x.says) {
			t.Errorf("%+v: %q at %q, %q, %v", x, model, effort, out, err)
		}
	}
	c.meta.Model, c.meta.Effort, c.meta.Engine = "", "", ""
	for want, req := range map[string]localRequest{
		"It has: low, medium (its usual), high": {Model: "carbon", Effort: "max"},
		"no levels":                             {Model: "haiku 4.5", Effort: "high"},
		"no level \"hard\"":                     {Effort: "hard"},
		"only the user can pick":                {Model: "DeepSeek Pro"},
		"no model":                              {Engine: "codex", Model: "opus"},
	} {
		if _, _, err := add(req); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: %v", req, err)
		}
	}

	// One that's there already.
	task, _, _ := add(localRequest{Hold: true})
	set := func(req localRequest) string {
		t.Helper()
		req.To, req.Key = "model", task.Key
		out, err := c.modelOfTask(req)
		if err != nil {
			return "error: " + err.Error()
		}
		return out
	}
	has := func(out, want, model, effort string) {
		t.Helper()
		if x := c.todos[0]; !strings.Contains(out, want) || x.Model != model || x.Effort != effort {
			t.Errorf("%q; %q at %q", out, x.Model, x.Effort)
		}
	}
	has(set(localRequest{Model: "astra", Effort: "high"}), "hegemon task start "+task.Key, "cx:gpt-6.3-astra", "high")
	has(set(localRequest{Model: "luna"}), "GPT-6 Luna · High", "cx:gpt-6-luna", "high") // the level stays with one agent
	has(set(localRequest{Effort: "max"}), "GPT-6 Luna · Max", "cx:gpt-6-luna", "max")
	has(set(localRequest{Model: "nope"}), "error: no model", "cx:gpt-6-luna", "max")
	if s := c.showTask(&c.todos[0]); !strings.Contains(s, "Done by: GPT-6 Luna · Max") {
		t.Error(s)
	}
	has(set(localRequest{Model: "neon"}), "Gemini Neon · High", "ag:gemini-4-neon-high", "")
	has(set(localRequest{Engine: "claude"}), "Opus 5.6, Claude", claudeNamed, "")
	has(set(localRequest{AsChat: true}), "Opus 5.6, Claude", "", "")
}

// Those who know the rules from before hear of it once.
func TestModelsNote(t *testing.T) {
	r := newAutoRig(t)
	for rev, want := range map[int]bool{pickRev - 1: true, pickRev: false} {
		r.c.mu.Lock()
		r.c.meta.Started, r.c.meta.PromptRev = true, rev
		if got := r.c.needsNote() && strings.Contains(r.c.promptNote(), modelsWords(r.c.hasNow())); got != want {
			t.Errorf("%d: %v", rev, got)
		}
		for _, engine := range []string{"", engineCodex, engineOpenCode, engineAntigravity} {
			r.c.meta.Engine = engine
			if strings.Count(r.c.tasksPart(), modelsWords(r.c.hasNow())) != 1 {
				t.Errorf("%q isn't told", engine)
			}
		}
		r.c.meta.Engine = ""
		r.c.mu.Unlock()
	}
}

func TestWhoFlags(t *testing.T) {
	var r localRequest
	for n, args := range map[int][]string{1: {"--model=Gemini Carbon"}, 2: {"--effort", "high"}, 0: {"--model", "--effort"}} {
		if got := r.whoFlag(args); got != n {
			t.Errorf("%q: %d", args, got)
		}
	}
	if r.Model != "Gemini Carbon" || r.Effort != "high" {
		t.Errorf("%+v", r)
	}
	for _, s := range []string{"hegemon models", "hegemon models codex", `hegemon models && hegemon task model hgm-k7f3xq --model "Gemini Carbon" --effort high && hegemon task start hgm-k7f3xq`} {
		if !ownCommand(s) {
			t.Error(s)
		}
	}
	for _, s := range []string{"hegemon models > x", "hegemon models; rm x"} {
		if ownCommand(s) {
			t.Error(s)
		}
	}
}

// One under way goes over to the model named in the chat, in its own session.
func TestModelOfRunningTask(t *testing.T) {
	codexLimit(t, 1, time.Now().Add(time.Hour)) // Codex isn't started here
	r := newAutoRig(t)
	pickLists(t)
	r.add("a")
	r.c.autoStep()
	room := r.at()
	r.line(`{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"Half of it is there"}]}}`)
	r.c.mu.Lock()
	key := r.c.todos[0].Key
	r.c.mu.Unlock()
	r.c.autoMu.Lock() // nor by the queue: the step the change leaves behind (`go autoStep`) waits here
	defer func() {
		r.c.mu.Lock()
		r.c.deleted = true // and then finds nothing to do; else it started the real Codex, whose limits came into the next test
		r.c.mu.Unlock()
		r.c.autoMu.Unlock()
	}()
	out, err := r.c.chatCommand(localRequest{Cmd: "task", To: "model", Key: key, Model: "astra", Effort: "low"})
	if m := r.meta(room); err != nil || !strings.Contains(out, "GPT-6.3 Astra · Low, Codex. Tell the user: its limit is used up") || !strings.Contains(out, "It's being done") ||
		m.Model != "cx:gpt-6.3-astra" || m.Effort != "low" || !strings.Contains(m.Handoff, "Half of it") {
		t.Errorf("%q %v %+v", out, err, m)
	}
}
