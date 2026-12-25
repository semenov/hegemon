package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestGoPlan(t *testing.T) {
	emptyState(t)
	defer setGo(nil)
	setGo(nil)
	if ms := goModels(); ms != nil {
		t.Fatalf("models without the subscription: %v", ms)
	}
	parse := func(s string) *goPlan {
		var u ocUsage
		if err := json.Unmarshal([]byte(s), &u); err != nil {
			t.Fatal(err)
		}
		return u.plan([]string{"glm-5.3", "hy4-flash", "deepseek-v4-pro"})
	}
	for _, s := range []string{`null`, `{"workspace":{"id":"org"},"budgets":[]}`} { // signed out; signed in without Go
		if p := parse(s); p != nil {
			t.Errorf("%s: %+v", s, p)
		}
	}
	setGo(parse(`{"go":{"rolling":{"percent":30,"limited":false,"resetsAt":1798117051045},"weekly":{"percent":99,"limited":true,"resetsAt":1798416000000},"monthly":{"percent":50,"limited":false,"resetsAt":1800772401000}}}`))
	w := currentGo().Windows
	if len(w) != 3 || w[0] != (codexWindow{Used: 0.3, Minutes: 300, Resets: 1798117051}) || w[1].Used != 1 || w[2] != (codexWindow{Used: 0.5, Minutes: 43200, Resets: 1800772401}) {
		t.Errorf("windows: %+v", w)
	}
	var names []string
	for _, m := range goModels() {
		names = append(names, m.Name)
	}
	if got := strings.Join(names, ", "); got != "Hy4.1 Flash, GLM-5.3" { // only those OpenCode has, and only the picked
		t.Errorf("models: %s", got)
	}
}

func TestGoModelRef(t *testing.T) {
	for m, want := range map[string]string{"go:glm-5.3": "opencode-go glm-5.3", "or:~z-ai/glm-flash-latest": "openrouter ~z-ai/glm-flash-latest"} {
		r := ocModelRef(m, "")
		if got := r["providerID"].(string) + " " + r["id"].(string); got != want || engineOf(m) != "opencode" {
			t.Errorf("%s: %s, engine %s", m, got, engineOf(m))
		}
	}
	if l := modelLabel("go:glm-5.3", ""); l != "GLM-5.3" {
		t.Error(l)
	}
}

// The events OpenCode 2.4.6 sends when a turn fails.
func TestGoErrors(t *testing.T) {
	emptyState(t)
	t.Setenv("OPENROUTER_API_KEY", "x")
	defer setGo(nil)
	fail := func(model, err string) *Item {
		c := testChat(t, "go-errors")
		c.mu.Lock()
		defer c.mu.Unlock()
		c.meta.Engine, c.meta.Model = "opencode", model
		c.ocEvent("session.execution.failed", &ocData{Error: json.RawMessage(err)})
		for i := len(c.items) - 1; i >= 0; i-- {
			if c.items[i].Kind == "turn" {
				return c.items[i]
			}
		}
		t.Fatal("no turn")
		return nil
	}
	limit := func(name string) string {
		return `{"type":"provider.go-limit","message":"OpenCode Go ` + name + ` usage limit reached.","status":429,"response":{"body":"{\"metadata\":{\"limitName\":\"` + name + `\",\"resetsAt\":\"2026-12-28T00:00:00.000Z\"}}"}}`
	}
	for name, want := range map[string]string{"5-hour": "The 5-hour OpenCode Go limit is used up", "weekly": "The weekly OpenCode Go limit is used up", "monthly": "The monthly OpenCode Go limit is used up", "odd": "The OpenCode Go limit is used up"} {
		if it := fail("go:glm-5.3", limit(name)); it.Error != want || it.Until != 1798416000 || russian(it.Error) == it.Error {
			t.Errorf("%s: %q until %d", name, it.Error, it.Until)
		}
	}
	// Without a time in the answer: from the header, else as the limits said last.
	it := fail("go:glm-5.3", `{"type":"provider.go-limit","retryAfterMs":3600000}`)
	if in := time.Until(time.Unix(it.Until, 0)); in < 59*time.Minute || in > time.Hour {
		t.Errorf("retryAfterMs: %v", in)
	}
	week := time.Now().Add(48 * time.Hour).Unix()
	setGo(&goPlan{Windows: []codexWindow{{Used: 0.4, Minutes: 300, Resets: week + 9}, {Used: 1, Resets: week}}})
	if it := fail("go:glm-5.3", `{"type":"provider.go-limit"}`); it.Until != week {
		t.Errorf("from the limits: %d, not %d", it.Until, week)
	}
	gone := `{"type":"unknown","message":"Model unavailable: opencode-go/glm-5.3"}`
	if it := fail("go:glm-5.3", gone); it.Error != goNoModel || it.Until != 0 {
		t.Errorf("a model gone: %q", it.Error)
	}
	setGo(nil)
	if it := fail("go:glm-5.3", gone); it.Error != goSignedOut || russian(it.Error) == it.Error {
		t.Errorf("signed out: %q", it.Error)
	}
	if it := fail("or:x/y", `{"message":"Model unavailable: openrouter/x/y"}`); it.Error != "Model unavailable: openrouter/x/y" {
		t.Errorf("OpenRouter's: %q", it.Error)
	}
}
