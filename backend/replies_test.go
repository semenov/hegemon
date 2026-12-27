package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSplitReplies(t *testing.T) {
	body, r := splitReplies("Restart the server?\n\n```replies\nYes, restart\n- No\n```\n")
	if body != "Restart the server?" || !reflect.DeepEqual(r, []string{"Yes, restart", "No"}) {
		t.Fatalf("got %q %q", body, r)
	}
	body, r = splitReplies("Go on?\n```replies\nYes")
	if body != "Go on?" || !reflect.DeepEqual(r, []string{"Yes"}) {
		t.Fatalf("streaming: got %q %q", body, r)
	}
	if body, r = splitReplies("```replies\nA\n```\nmore text"); r != nil || body == "" {
		t.Fatalf("text after the block: got %q %q", body, r)
	}
	if _, r = splitReplies("plain answer"); r != nil {
		t.Fatal("no block")
	}
}

func TestSplitArrows(t *testing.T) {
	for _, c := range []struct {
		in, body string
		r        []string
	}{
		{"Done.\n\nRestart?\n\n- → Yes, restart it\n- → No, later\n", "Done.\n\nRestart?", []string{"Yes, restart it", "No, later"}},
		{"Restart?\n- → Yes\n\n* → No", "Restart?", []string{"Yes", "No"}},
		{"Restart?\n\n- → Yes\n- ", "Restart?", []string{"Yes"}}, // still being written
		{"Restart?\n\n- →", "Restart?", nil},
		{"Changed:\n\n- one\n- two", "Changed:\n\n- one\n- two", nil},
		{"- one\n- → two", "- one", []string{"two"}},
		{"- → one\n\nMore text", "- → one\n\nMore text", nil},
		{"Like this:\n\n```text\n- → Yes", "Like this:\n\n```text\n- → Yes", nil},
		{"```\ncode\n```\n\nOK?\n\n- → Да", "```\ncode\n```\n\nOK?", []string{"Да"}},
	} {
		if body, r := splitReplies(c.in); body != c.body || !reflect.DeepEqual(r, c.r) {
			t.Errorf("%q: got %q %q", c.in, body, r)
		}
	}
}

// How a question is to be written: once in every chat's instructions, by a note once in those that go on, never in a task's session.
func TestWholeTold(t *testing.T) {
	newNewsRig(t)
	const mark = "for someone who has read nothing else"
	for _, project := range []string{"one", ""} {
		c := newChat(ChatMeta{Project: project, Started: true, PromptRev: wholeRev - 1})
		if note := c.promptNote(); !c.needsNote() || strings.Count(note, mark) != 1 || strings.Contains(note, "hegemon task") {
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
