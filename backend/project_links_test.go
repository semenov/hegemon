package main

import (
	"strings"
	"testing"
)

func TestProjectLinksTold(t *testing.T) {
	// With only one project, a project chat hears nothing of project links, nor do its tasks.
	person(t, []string{"one"}, agentClaude)
	for _, engine := range fourAgents {
		c := newChat(ChatMeta{Project: "one", Engine: engine, Started: true, PromptRev: projectLinksRev - 1})
		if strings.Contains(c.instructions(), projectLinkPrompt) {
			t.Errorf("alone %q: got projectLinkPrompt in instructions", engine)
		}
		if c.tellProjectLinks() {
			t.Errorf("alone %q: tellProjectLinks should be false", engine)
		}
	}
	for _, rules := range []string{
		rulesFor(Todo{}, nil, projectRules{alone: true}),
		rulesFor(Todo{ReadOnly: true}, nil, projectRules{alone: true}),
		rulesFor(Todo{}, &workplace{Dir: "/tmp/c", Branch: "b", Copy: 1}, projectRules{alone: true}),
	} {
		if strings.Contains(rules, projectLinkPrompt) {
			t.Error("alone task got projectLinkPrompt")
		}
	}

	// With two projects, every chat kind and every engine gets it once, and ongoing chats hear it once.
	person(t, []string{"one", "two"}, agentClaude, engineCodex, engineOpenCode, engineAntigravity)
	for _, project := range []string{"one", "", "topic/1a2b3c4d"} {
		for _, rev := range []int{projectLinksRev - 1, inboxRev, inboxRev - 1} {
			c := newChat(ChatMeta{Project: project, Started: true, PromptRev: rev})
			if note := c.promptNote(); !c.needsNote() || strings.Count(note, projectLinkPrompt) != 1 {
				t.Errorf("%q, %d: expected once in note, got %d", project, rev, strings.Count(note, projectLinkPrompt))
			}
			if c.meta.PromptRev = promptRev; c.needsNote() {
				t.Errorf("%q: told again", project)
			}
			for engine, text := range map[string]string{
				"claude":      c.claudeInstructions(),
				"codex":       c.cxInstructions(),
				"opencode":    c.ocInstructions(),
				"antigravity": c.agInstructions(),
			} {
				if strings.Count(text, projectLinkPrompt) != 1 {
					t.Errorf("%s, %q: there %d times", engine, project, strings.Count(text, projectLinkPrompt))
				}
			}
		}
	}

	// Tasks with other projects get it once in all three rule variants.
	for _, rules := range []string{
		rulesFor(Todo{}, nil, projectRules{alone: false}),
		rulesFor(Todo{ReadOnly: true}, nil, projectRules{alone: false}),
		rulesFor(Todo{}, &workplace{Dir: "/tmp/c", Branch: "b", Copy: 1}, projectRules{alone: false}),
	} {
		if strings.Count(rules, projectLinkPrompt) != 1 {
			t.Errorf("task rules: expected once, got %d", strings.Count(rules, projectLinkPrompt))
		}
	}

	// A chat begun when alone gets projectLinkPrompt once (not twice) when a second project arrives.
	c := newChat(ChatMeta{Project: "one", Started: true, PromptRev: projectLinksRev - 1, Heard: &having{Claude: true}})
	if note := c.promptNote(); strings.Count(note, projectLinkPrompt) != 1 {
		t.Errorf("newly not alone: expected once in note, got %d", strings.Count(note, projectLinkPrompt))
	}
	top := newChat(ChatMeta{Project: "topic/1a2b3c4d", Started: true, PromptRev: projectLinksRev - 1, Heard: &having{Claude: true}})
	if note := top.promptNote(); strings.Count(note, projectLinkPrompt) != 1 {
		t.Errorf("topic newly has projects: expected once in note, got %d", strings.Count(note, projectLinkPrompt))
	}
}
