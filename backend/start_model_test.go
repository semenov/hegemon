package main

import (
	"strings"
	"testing"
)

// withAgents says which agents the Mac has, in their states; those not named aren't there.
func withAgents(t *testing.T, states map[string]string) {
	t.Helper()
	t.Setenv("TOWER_AGENTS", "staged")
	known := map[string]agentInfo{}
	for _, c := range agentChecks {
		known[c.id] = agentInfo{ID: c.id, State: agentAbsent}
		if s := states[c.id]; s != "" {
			known[c.id] = agentInfo{ID: c.id, State: s}
		}
	}
	agentsMu.Lock()
	was := agentsKnown
	agentsKnown = known
	agentsMu.Unlock()
	t.Cleanup(func() { agentsMu.Lock(); agentsKnown = was; agentsMu.Unlock() })
}

// withModels gives Codex and Antigravity a model each.
func withModels(t *testing.T) {
	cxModelsMu.Lock()
	cx := cxModelsList
	cxModelsList = []modelInfo{{Value: "cx:gpt-5.6-sol", Name: "GPT-5.6 Sol", Engine: engineCodex}}
	cxModelsMu.Unlock()
	agMu.Lock()
	ag := agModelsList
	agModelsList = []modelInfo{{Value: "ag:gemini-4-neon", Name: "Gemini Neon", Engine: engineAntigravity}}
	agMu.Unlock()
	t.Cleanup(func() {
		cxModelsMu.Lock()
		cxModelsList = cx
		cxModelsMu.Unlock()
		agMu.Lock()
		agModelsList = ag
		agMu.Unlock()
	})
}

func TestStartModel(t *testing.T) {
	emptyState(t)
	withModels(t)
	withGo(t, 0, 0, 0)
	t.Setenv("OPENROUTER_API_KEY", "k")
	orHalt("")
	ready, out := agentReady, agentOut
	all := map[string]string{"claude": ready, "codex": ready, "opencode": ready, "antigravity": ready}
	for _, x := range []struct {
		name, chosen string
		agents       map[string]string
		model, why   string
		none         bool
	}{
		{"nothing chosen", "", all, "", "", false},
		{"nothing asked yet", "cx:gpt-5.6-sol", map[string]string{"codex": agentUnknown}, "cx:gpt-5.6-sol", "", false},
		{"Codex chosen", "cx:gpt-5.6-sol", all, "cx:gpt-5.6-sol", "", false},
		{"Antigravity chosen", "ag:gemini-4-neon", all, "ag:gemini-4-neon", "", false},
		{"for money, chosen", "or:x/y", all, "or:x/y", "", false},
		{"only Codex here", "", map[string]string{"codex": ready}, "cx:gpt-5.6-sol", "", false},
		{"only OpenCode here", "", map[string]string{"opencode": ready}, "go:deepseek-v4.1-flash", "", false},
		{"only Antigravity here", "", map[string]string{"antigravity": ready}, "ag:gemini-4-neon", "", false},
		{"Claude signed out", "", map[string]string{"claude": out, "codex": ready}, "cx:gpt-5.6-sol", "Claude is signed out on the " + computer, false},
		{"Google isn't taken by itself", "", map[string]string{"claude": out, "antigravity": ready}, "", "Claude is signed out on the " + computer, true},
		{"Codex signed out", "cx:gpt-5.6-sol", map[string]string{"claude": ready, "codex": out}, "", "Codex is signed out on the " + computer, false},
		{"Codex gone", "cx:gpt-5.6-sol", map[string]string{"claude": ready}, "", "Codex isn't installed on the " + computer, false},
		{"its model gone", "cx:gpt-4", all, "cx:gpt-5.6-sol", "Codex doesn't have the model gpt-4 any more", false},
		{"none", "", nil, "", "Claude isn't installed on the " + computer, true},
	} {
		settingsMu.Lock()
		s := defaultSettings()
		s.Model = x.chosen
		settingsNow = &s
		settingsMu.Unlock()
		withAgents(t, x.agents)
		if got := startNow(); got != (startsOn{Model: x.model, Why: x.why, none: x.none}) {
			t.Errorf("%s: %+v", x.name, got)
		}
		_, err := startingModel()
		if (err != nil) != (x.name == "none") {
			t.Errorf("%s: %v", x.name, err)
		}
	}
	// OpenRouter alone isn't taken by itself, and without its money it isn't started on.
	goMu.Lock()
	goNow = nil
	goMu.Unlock()
	settingsMu.Lock()
	s := defaultSettings()
	settingsNow = &s
	settingsMu.Unlock()
	withAgents(t, map[string]string{"opencode": ready})
	if got := startNow(); !got.none || got.Model != "" {
		t.Errorf("OpenRouter by itself: %+v", got)
	}
	withAgents(t, all)
	patch(t, `{"model":"or:x/y"}`)
	orHalt(orNoMoney)
	defer orHalt("")
	if got := startNow(); got.Model != "" || got.Why != "There's no money left on OpenRouter" {
		t.Errorf("no money: %+v", got)
	}
	patch(t, `{"model":"cx:gpt-5.6-sol"}`)
	if claudeModel() != "" {
		t.Error("Claude on Codex's model")
	}
	patch(t, `{"model":"default"}`)
}

// A chat that starts on another agent than the one chosen says so, and with none at all nothing is made.
func TestStartElsewhere(t *testing.T) {
	focusSetup(t)
	withModels(t)
	patch(t, `{"model":"cx:gpt-5.6-sol"}`)
	defer patch(t, `{"model":"default"}`)
	withAgents(t, map[string]string{"claude": agentReady, "codex": agentOut})
	if err := newProjectFolder("elsewhere"); err != nil {
		t.Fatal(err)
	}
	status, resp := startNew("elsewhere", false, messageIn{Text: "hi"}, "", "")
	if status != 200 {
		t.Fatal(resp)
	}
	c := getChat(resp.(Summary).ID)
	c.mu.Lock()
	first, engine := *c.items[0], c.meta.Engine
	c.mu.Unlock()
	if engine != "" || first.Text != "Codex is signed out on the "+computer+", so this chat is on Claude" {
		t.Errorf("%q %+v", engine, first)
	}
	if s := russian(first.Text); !strings.Contains(s, "поэтому") {
		t.Error(s)
	}
	withAgents(t, nil)
	if status, resp := createChat(mustJSON(map[string]any{"project": "nothing-made", "create": true, "text": "x"})); status != 409 {
		t.Errorf("%d %v", status, resp)
	}
	if !nameFree("nothing-made") {
		t.Error("its folder was made")
	}
}
