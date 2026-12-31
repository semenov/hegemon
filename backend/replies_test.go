package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// The cases every app's tests read too (protocol/README.md).
func TestSplitReplies(t *testing.T) {
	raw, err := os.ReadFile(examplesDir + "replies.json")
	if err != nil {
		t.Fatal(err)
	}
	var all struct {
		Cases []struct {
			Text, Body string
			Replies    []string
		}
	}
	if err := json.Unmarshal(raw, &all); err != nil || len(all.Cases) < 13 {
		t.Fatal(err, len(all.Cases))
	}
	for _, c := range all.Cases {
		if body, r := splitReplies(c.Text); body != c.Body || !slices.Equal(r, c.Replies) {
			t.Errorf("%q: got %q %q", c.Text, body, r)
		}
	}
}

// How a question is to be written: once in every chat's instructions, by a note once in those that go on, never in a task's session.
func TestWholeTold(t *testing.T) {
	newNewsRig(t)
	const mark = "for someone who has read nothing else"
	for _, project := range []string{"one", ""} {
		c := newChat(ChatMeta{Project: project, Started: true, PromptRev: wholeRev - 1})
		if note := c.promptNote(); !c.needsNote() || strings.Count(note, mark) != 1 {
			t.Errorf("%q: %s", project, note)
		}
		if c.meta.PromptRev = promptRev; c.needsNote() {
			t.Errorf("%q: told again", project)
		}
		for engine, text := range map[string]string{"claude": c.claudeInstructions(), "codex": c.cxInstructions(), "opencode": c.ocInstructions(), "antigravity": c.agInstructions()} {
			if strings.Count(text, mark) != 1 {
				t.Errorf("%s, %q: there %d times", engine, project, strings.Count(text, mark))
			}
		}
	}
	if c := newChat(ChatMeta{Of: "a", Started: true, PromptRev: wholeRev - 1}); c.needsNote() {
		t.Error("a task's session is told: ", c.promptNote())
	}
}
