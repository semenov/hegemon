package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// liveModel is the model a live test runs on: an agent's name (claude, codex, opencode, antigravity) or nothing gives
// that agent's cheap one (cheapModels), a model stays as named. For a test where it matters how clever the answer is
// (a real piece of work, not a card, Stop or a compact) name the model it takes, and write beside it why.
func liveModel(named string) string {
	switch named {
	case "", "1", agentClaude:
		return cheapModels[""][0]
	case engineCodex, engineOpenCode, engineAntigravity:
		return cheapModels[named][0]
	}
	return named
}

// rulesModels are for the tests in which a chat has to follow our rules by itself (work asked for becomes a task), where
// the cheap model doesn't: Haiku 5.5 did the work in the chat, 3 times of 3, Sonnet 5.6 filed it 3 times of 3 (Dec 24,
// the follow-* probes of TestParity; docs/testing.md). The other agents' cheap ones are up to it.
var rulesModels = map[string]string{"": "sonnet"}

// liveRulesModel is liveModel for such a test.
func liveRulesModel(named string) string {
	m := liveModel(named)
	if better := rulesModels[engineOf(m)]; better != "" && m != named {
		return better
	}
	return m
}

// cheapOther is another model of the same agent, for tests that change it: no dearer than has to be.
func cheapOther(model string) string {
	other := map[string]string{"": "claude-haiku-4-5-20251001", engineCodex: cxPrefix + "gpt-5.6-luna",
		engineOpenCode: goPrefix + "glm-5.3-flash", engineAntigravity: agPrefix + "gemini-helium-low"}[engineOf(model)]
	if other == model {
		return cheapModels[engineOf(model)][0]
	}
	return other
}

// liveModels fails the test when the account has no such model: better than an agent's own choice, which is a dear one.
func liveModels(t *testing.T, models ...string) {
	for _, m := range models {
		var list []modelInfo
		switch engineOf(m) {
		case engineCodex:
			list = codexModels()
		case engineOpenCode:
			list = goModels()
		case engineAntigravity:
			list = antigravityModels()
		default:
			continue
		}
		if !slices.ContainsFunc(list, func(x modelInfo) bool { return x.Value == m }) {
			var names []string
			for _, x := range list {
				names = append(names, x.Value)
			}
			t.Fatalf("there's no %s any more: look at cheapModels (cheap.go). There are: %s", m, strings.Join(names, ", "))
		}
	}
}

func TestCheapModels(t *testing.T) {
	emptyState(t)
	t.Setenv("TOWER_MODELS", "")
	list := func(engine string, values ...string) (ms []modelInfo) {
		for _, v := range values {
			ms = append(ms, modelInfo{Value: v, Engine: engine})
		}
		return ms
	}
	cxModelsMu.Lock()
	cx := cxModelsList
	cxModelsList = list(engineCodex, "cx:gpt-6.3-astra", "cx:gpt-5.6-luna", "cx:gpt-6-luna")
	cxModelsMu.Unlock()
	agMu.Lock()
	ag := agModelsList
	agModelsList = list(engineAntigravity, "ag:gemini-4-neon-high", "ag:gemini-helium-low")
	agMu.Unlock()
	t.Cleanup(func() {
		cxModelsMu.Lock()
		cxModelsList = cx
		cxModelsMu.Unlock()
		agMu.Lock()
		agModelsList = ag
		agMu.Unlock()
	})
	withGo(t, 0, 0, 0)

	c := testChat(t, newUUID())    // a chat on the default, which names other agents for its tasks
	for _, x := range [][3]string{ // the agent, on a scratch server, in the app
		{engineCodex, "cx:gpt-6-luna", "cx:gpt-6.3-astra"},
		{engineOpenCode, "go:deepseek-v4.1-flash", "go:deepseek-v4.1-flash"},
		{engineAntigravity, "ag:gemini-helium-low", "ag:gemini-4-neon-high"},
		{agentClaude, "haiku", ""},
	} {
		for i, mode := range []string{"", "app"} {
			os.Setenv("TOWER_MODELS", mode)
			c.mu.Lock()
			c.todos = nil
			_, err := c.claudeAdds(localRequest{Text: "x", Title: "x", Engine: x[0], Hold: true}, "chat")
			got := ""
			if err == nil {
				got = c.modelFor(c.todos[0])
			}
			c.mu.Unlock()
			if x[0] == agentClaude {
				got = claudeRuns(got)
			}
			if err != nil || got != x[1+i] {
				t.Errorf("a task for %s, TOWER_MODELS=%q: on %q, want %q (%v)", x[0], mode, got, x[1+i], err)
			}
		}
	}
	os.Setenv("TOWER_MODELS", "")
	if got := claudeRuns("opus"); got != "opus" {
		t.Errorf("a named model became %q", got)
	}
	for named, want := range map[string]string{"claude": "sonnet", "": "sonnet", "haiku": "haiku", "opus": "opus", "codex": "cx:gpt-6-luna", "cx:x": "cx:x"} {
		if got := liveRulesModel(named); got != want {
			t.Errorf("a test of the rules on %q: %q, want %q", named, got, want)
		}
	}
	was := stateDir
	stateDir = ownState() // nothing is written here
	real := onCheap()
	stateDir = was
	if real {
		t.Error("the real server is on the cheap models")
	}
}
