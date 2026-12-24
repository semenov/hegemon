package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// Codex "couldn't load workspace requirements" (Dec 24): the chat lets the server go, and the end of the turn
// then asked it for the limits: the whole of hegemon went down.
func TestCodexTurnEndsWithoutServer(t *testing.T) {
	emptyState(t)
	c := testChat(t, "cx-gone")
	c.meta.Engine = engineCodex
	var p cxParams
	json.Unmarshal([]byte(`{"turn":{"id":"1","status":"failed","error":{"message":"failed to load workspace requirements: x"}}}`), &p)
	c.mu.Lock()
	c.cxTurnEnded(&p)
	last := c.items[len(c.items)-1]
	c.mu.Unlock()
	time.Sleep(50 * time.Millisecond)
	if last.Kind != "turn" || !strings.Contains(last.Error, "workspace requirements") {
		t.Fatalf("%+v", last)
	}
}

// What Claude is told of its place, the others are too, and of a change in the settings in words as well.
func TestEnginesRules(t *testing.T) {
	emptyState(t)
	for engine, rules := range map[string]func(*Chat) string{
		engineCodex: func(c *Chat) string { return c.cxInstructions(c.cxChoices()) }, engineOpenCode: (*Chat).ocInstructions, engineAntigravity: (*Chat).agInstructions,
	} {
		c := testChat(t, "rules-"+engine)
		c.meta.Engine = engine
		text := rules(c)
		for _, s := range []string{"hegemon handoff", "hegemon task add"} {
			if !strings.Contains(text, s) {
				t.Errorf("%s isn't told of %q", engine, s)
			}
		}
		if strings.Contains(text, "Claude there") || strings.Contains(text, "hegemon fresh") {
			t.Errorf("%s: %s", engine, text)
		}
		p := testChat(t, "planning-"+engine)
		p.meta.Engine, p.meta.Project = engine, planningProject
		if text := rules(p); !strings.Contains(text, "--new") {
			t.Errorf("%s doesn't know what Planning is", engine)
		}
		c.meta.Session, c.meta.Told = "s", choices{Plain: true}
		if s := c.changedWord("s", choices{}); !strings.Contains(s, "Quick replies are off") {
			t.Errorf("%s: %q", engine, s)
		}
		if s := c.changedWord("old", choices{}); s != "" { // a new session has the new rules alone
			t.Errorf("%s: %q", engine, s)
		}
	}
}

// Work that stays in the chat: no word of "never change it yourself".
func TestWorkRuleOff(t *testing.T) {
	emptyState(t)
	c := testChat(t, "work-off")
	c.meta.Engine = engineAntigravity
	if !strings.Contains(c.agInstructions(), ocWorkPrompt) {
		t.Fatal("work becomes tasks by default")
	}
	patchSettings(json.RawMessage(`{"work_tasks":false}`))
	if s := c.agInstructions(); strings.Contains(s, ocWorkPrompt) || !strings.Contains(s, "hegemon task add") {
		t.Fatal(s)
	}
}
