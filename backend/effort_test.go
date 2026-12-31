package main

import (
	"slices"
	"testing"
)

const agyList = `gemini-4-neon-high	Gemini Neon (High)
gemini-4-neon-xhigh	Gemini Neon (XHigh)
gemini-4-neon-medium	Gemini Neon (Medium)
gemini-4-neon-low	Gemini Neon (Low)
gemini-4-carbon-medium	Gemini Carbon (Medium)
gemini-4-carbon-high	Gemini Carbon (High)
gemini-4-carbon-low	Gemini Carbon (Low)
gemini-pro-orchestrator-neon	Orchestrator (Neon)
gemini-pro-orchestrator	Orchestrator (Carbon)
claude-opus-5-5-low	Claude Opus 5.5 (Low)
claude-opus-5-5-medium	Claude Opus 5.5 (Medium)
claude-opus-5-5-high	Claude Opus 5.5 (High)
`

func effortModels(t *testing.T) {
	emptyState(t)
	claude, codex, ag, oc := modelsList, cxModelsList, agModelsList, ocLevelsNow
	all := levelsOf([]string{"low", "medium", "high", "xhigh", "max"})
	modelsList = []modelInfo{{Value: "default", Resolved: "claude-opus-5-6", Name: "Default", Levels: all, Level: "medium"},
		{Value: "opus", Resolved: "claude-opus-5-6", Name: "Opus 5.6", Levels: all, Level: "medium"},
		{Value: "old", Resolved: "claude-haiku-4-5", Name: "Haiku 4.5"}}
	cxModelsList = []modelInfo{{Value: "cx:astra", Name: "Astra", Levels: levelsOf([]string{"persistent", "ultra", "low", "medium"}), Level: "medium"},
		{Value: "cx:luna", Name: "Luna", Levels: levelsOf([]string{"low", "medium"}), Level: "low"}}
	agModelsList = parseAgyModels(agyList)
	withGo(t)
	ocLevelsNow = map[string][]string{"go:glm-5.3-flash": {"low", "high", "max"}}
	t.Cleanup(func() {
		modelsList, cxModelsList, agModelsList, ocLevelsNow = claude, codex, ag, oc
	})
}

func TestAntigravityMerged(t *testing.T) {
	ms := agMerged(parseAgyModels(agyList))
	var got []string
	for _, m := range ms {
		s := m.Name + "|" + m.Value + "|" + m.Level
		for _, l := range m.Levels {
			s += " " + l.ID
		}
		got = append(got, s)
	}
	want := []string{
		"Gemini Neon|ag:gemini-4-neon-high|high low medium high xhigh",
		"Gemini Carbon|ag:gemini-4-carbon-medium|medium low medium high",
		"Orchestrator (Neon)|ag:gemini-pro-orchestrator-neon|",
		"Orchestrator (Carbon)|ag:gemini-pro-orchestrator|",
		"Claude Opus 5.5|ag:claude-opus-5-5-medium|medium low medium high",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestLeveled(t *testing.T) {
	effortModels(t)
	for _, c := range [][4]string{ // model, level -> what's kept
		{"opus", "high", "opus", "high"},
		{"", "max", "", "max"},
		{"old", "high", "old", ""},
		{"cx:astra", "ultra", "cx:astra", "ultra"},
		{"cx:luna", "ultra", "cx:luna", ""},
		{"cx:astra", "persistent", "cx:astra", ""},
		{"go:glm-5.3-flash", "max", "go:glm-5.3-flash", "max"},
		{"go:glm-5.3-flash", "medium", "go:glm-5.3-flash", ""},
		{"or:~z-ai/glm-flash-latest", "", "go:glm-5.3-flash", ""}, // from an older app
		{"ag:gemini-4-neon-high", "low", "ag:gemini-4-neon-low", ""},
		{"ag:gemini-4-carbon-medium", "xhigh", "ag:gemini-4-carbon-medium", ""},
		{"ag:gemini-4-neon-high", "", "ag:gemini-4-neon-high", ""},
	} {
		if m, e := leveled(c[0], c[1]); m != c[2] || e != c[3] {
			t.Errorf("%s at %s: %s, %q", c[0], c[1], m, e)
		}
	}
	for want, got := range map[string]string{
		"Gemini Neon · XHigh": doerLabel("ag:gemini-4-neon-xhigh", "", ""),
		"Opus 5.6 · Max":      defaultLabel("max"),
		"Opus 5.6":            doerLabel("opus", "", ""),
	} {
		if got != want {
			t.Errorf("%q, not %q", got, want)
		}
	}
	if ref := ocModelRef("go:glm-5.3", "max"); ref["variant"] != "max" || ref["id"] != "glm-5.3" {
		t.Error(ref)
	}
	if _, there := ocModelRef("go:glm-5.3", "")["variant"]; there {
		t.Error("a level nobody chose")
	}
}

func TestChatEffort(t *testing.T) {
	effortModels(t)
	c := newChat(ChatMeta{ID: newUUID(), Project: "p", Model: "cx:astra", Engine: engineCodex})
	c.deleted = true // nothing is saved
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.cxEffort(); e != "" {
		t.Fatalf("said %q though nobody chose", e)
	}
	c.todos = []Todo{{ID: "1", Text: "as the chat"}, {ID: "2", Text: "its own", Model: "opus", Effort: "low"}}
	c.setModel("cx:astra", "ultra")
	if last := c.items[len(c.items)-1].Text; last != "Effort: Ultra" || c.cxEffort() != "ultra" {
		t.Fatal(last, c.cxEffort())
	}
	if m, e := c.doer(c.todos[0]); m != "cx:astra" || e != "ultra" {
		t.Error(m, e)
	}
	if m, e := c.doer(c.todos[1]); m != "opus" || e != "low" {
		t.Error(m, e)
	}
	// Luna has no Ultra: its usual one, and that has to be said now.
	m, e := leveled("cx:luna", keepsLevel(c.meta.Effort, c.meta.Model, "cx:luna"))
	c.setModel(m, e)
	if c.meta.Effort != "" || c.cxEffort() != "low" {
		t.Error(c.meta.Effort, c.cxEffort())
	}
	if keepsLevel("max", "opus", "cx:astra") != "" {
		t.Error("another agent takes the level over")
	}
}
