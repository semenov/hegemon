package main

import (
	"strings"
	"testing"
)

// What the app calls things is told once: in the instructions, and by a note in the chats that go on.
func TestWordsTold(t *testing.T) {
	emptyState(t)
	for project, mark := range map[string]string{"one": wordsPrompt, "": "«Общий чат»"} {
		for _, engine := range []string{"", engineCodex} {
			for _, rev := range []int{cleanRev, planningRev, 20} {
				c := newChat(ChatMeta{Project: project, Engine: engine, Started: true, PromptRev: rev})
				if n := strings.Count(strings.Join(c.taskNotes(), "\n"), mark); n != 1 {
					t.Errorf("%q, %q, %d: told %d times", project, engine, rev, n)
				}
			}
			c := newChat(ChatMeta{Project: project, Engine: engine, Started: true, PromptRev: promptRev})
			if c.needsNote() || strings.Count(c.ownPrompt()+c.placePrompt(), mark) < 1 {
				t.Errorf("%q, %q: told again, or not in the instructions", project, engine)
			}
		}
	}
	if newChat(ChatMeta{Project: "topic/1a2b3c4d", Started: true, PromptRev: cleanRev}).tellWords() {
		t.Error("a topic is told")
	}
	if a, all := appWords(having{}), appWords(having{Others: true}); strings.Contains(a, planningName) || !strings.Contains(all, planningName) {
		t.Error("the general chat is there from the second project on")
	}
	for _, from := range []string{"From HQ", "From Planning", "From " + planningName} {
		it := &Item{ID: "u-1", Kind: "user", From: from}
		if by := it.author(); by == nil || by.Kind != auHQ || it.byUser() {
			t.Errorf("%s: %+v", from, by)
		}
	}
}
