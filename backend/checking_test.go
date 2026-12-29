package main

import (
	"strings"
	"testing"
)

// Once in every chat's instructions and in every task's rules, by a note once in chats that go on; and no text of ours asks for the opposite.
func TestCheckTold(t *testing.T) {
	newNewsRig(t)
	for _, project := range []string{"one", "", "topic/1a2b3c4d"} {
		for _, rev := range []int{checkRev - 1, inboxRev, inboxRev - 1} {
			c := newChat(ChatMeta{Project: project, Started: true, PromptRev: rev})
			if note := c.promptNote(); !c.needsNote() || strings.Count(note, checkPrompt) != 1 {
				t.Errorf("%q, %d: %s", project, rev, note)
			}
			if c.meta.PromptRev = promptRev; c.needsNote() {
				t.Errorf("%q: told again", project)
			}
			for engine, text := range map[string]string{"claude": c.claudeInstructions(), "codex": c.cxInstructions(), "opencode": c.ocInstructions(), "antigravity": c.agInstructions()} {
				if strings.Count(text, checkPrompt) != 1 {
					t.Errorf("%s, %q: there %d times", engine, project, strings.Count(text, checkPrompt))
				}
				for _, old := range []string{"Still broken", "It works", "install it and try", "does it end without errors"} {
					if strings.Contains(text, old) {
						t.Errorf("%s, %q: still says %q", engine, project, old)
					}
				}
			}
		}
	}
	for name, rules := range map[string]string{"autoRules": autoRules, "readRules": readRules, "copyRules": copyRulesText} {
		if strings.Count(rules, checkTask) != 1 || strings.Contains(rules, "what to check") {
			t.Error(name)
		}
	}
}
