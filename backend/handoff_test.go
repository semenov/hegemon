package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func saidIn(t *testing.T, items ...*Item) *Chat {
	emptyState(t)
	c := testChat(t, "cccccccc-2222-4333-8444-555555555555")
	for i, it := range items {
		if it.ID == "" {
			it.ID = fmt.Sprintf("i%d", i)
		}
		c.put(it)
	}
	return c
}

func TestConversation(t *testing.T) {
	c := saidIn(t, []*Item{
		{Kind: "user", Text: "old, before the fresh start"},
		{Kind: "fresh"},
		{Kind: "user", Text: "before the compact"},
		{Kind: "compact", Summary: "We set up the repo."},
		{Kind: "user", Text: "Add a README"},
		{Kind: "tool", Tool: "Write", Input: json.RawMessage(`{"file_path":"/p/README.md","content":"x"}`)},
		{Kind: "tool", Tool: "Bash", Parent: "sub", Input: json.RawMessage(`{"command":"ls"}`)},
		{Kind: "text", Text: "Done."},
	}...)
	got := c.conversation("")
	want := "Summary of the earlier part:\nWe set up the repo.\n\nUser: Add a README\n\n[Write: /p/README.md]\n\nAssistant: Done."
	if !strings.HasPrefix(got, want) || strings.Contains(got, "old, before") {
		t.Fatalf("got\n%s", got)
	}
	whole, err := os.ReadFile(filesDir(c.meta.ID) + "/conversation.md")
	if err != nil || !strings.Contains(got, "conversation.md") || !strings.Contains(string(whole), "before the compact") || strings.Contains(string(whole), "old, before") {
		t.Fatalf("the file: %v\n%s", err, whole)
	}
	c.put(&Item{ID: "x", Kind: "compact"}) // Codex's, without its summary: nothing is cut there
	if again := c.conversation(""); !strings.HasPrefix(again, want) {
		t.Fatalf("a compact without a summary:\n%s", again)
	}
	if since := c.conversation("i5"); since != "Assistant: Done." {
		t.Fatalf("since the item: %q", since)
	}
}

// In a long chat the summary and what the user said stay, though the messages themselves don't fit.
func TestConversationLong(t *testing.T) {
	c := saidIn(t, &Item{Kind: "compact", Summary: "SUMMARY-WORD"}, &Item{Kind: "user", Text: "Never use tabs: AGREED-WORD"},
		&Item{Kind: "text", Text: "on the way"}, &Item{Kind: "text", Text: "ANSWER-WORD"}, &Item{Kind: "turn"})
	for i := range 60 {
		c.put(&Item{ID: fmt.Sprint("u", i), Kind: "user", Text: fmt.Sprintf("question %d ", i) + strings.Repeat("слово ", 300)})
		c.put(&Item{ID: fmt.Sprint("a", i), Kind: "text", Text: "answer " + strings.Repeat("word ", 200)})
	}
	got := c.conversation("")
	for _, w := range []string{"SUMMARY-WORD", "question 59", "The latest messages, whole:", "conversation.md"} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q", w)
		}
	}
	if len(got) > handoffLatest+handoffSummary+handoffUser+handoffAnswers+2000 {
		t.Errorf("%d bytes", len(got))
	}
	short := inShort(c.saidParts(c.items[1:4], nil, true))
	if !strings.Contains(short, "AGREED-WORD") || !strings.Contains(short, "ANSWER-WORD") || strings.Contains(short, "on the way") {
		t.Errorf("in short: %s", short)
	}
	c.put(&Item{ID: "big", Kind: "user", Text: "BEGIN " + strings.Repeat("ж", handoffLatest) + " END"})
	if got = c.conversation(""); !strings.Contains(got, "BEGIN") || !strings.Contains(got, "END") || !strings.Contains(got, "SUMMARY-WORD") {
		t.Error("one long message")
	}
}

// What isn't in the messages' text: cards, attachments, how the last steps went.
func TestConversationMore(t *testing.T) {
	jpeg := []byte("\xff\xd8\xff\xe0 a picture")
	c := saidIn(t, &Item{ID: "u-1", Kind: "user", Text: "look", Images: []string{"thumb"}, Files: []FileRef{{Name: "report.pdf"}}, Secrets: []string{"S1"}},
		&Item{Kind: "ask", State: "answered", Answer: "Blue", Input: json.RawMessage(`{"questions":[{"question":"Which colour?","options":[{"label":"Red"},{"label":"Blue"}]}]}`)},
		&Item{Kind: "ask", Tool: "Bash", State: "denied", Answer: "not that one", Input: json.RawMessage(`{"command":"rm -rf build"}`)},
		&Item{Kind: "tool", Tool: "TodoWrite", Input: json.RawMessage(`{"todos":[{"content":"Paint","status":"in_progress"}]}`)},
		&Item{Kind: "tool", Tool: "Bash", State: "interrupted", Input: json.RawMessage(`{"command":"make test"}`), Result: "3 of 5 passed"},
		&Item{Kind: "turn", Error: "You've hit your session limit"})
	saveImages(c.meta.ID, "u-1", []imageIn{{Data: base64.StdEncoding.EncodeToString(jpeg)}})
	got := c.conversation("")
	for _, w := range []string{"u-1-0.jpg]", "u-1/report.pdf]", "secret list", "Which colour? (Red / Blue)", "User chose: Blue", "didn't allow Bash: rm -rf build. not that one",
		"Paint (in progress)", "[Bash: make test] (cut off)\n  3 of 5 passed", "broke off here: You've hit your session limit"} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in\n%s", w, got)
		}
	}
	if data, err := os.ReadFile(filesDir(c.meta.ID) + "/pictures/u-1-0.jpg"); err != nil || string(data) != string(jpeg) {
		t.Errorf("the picture: %v", err)
	}
	if strings.Contains(c.conversation("", "u-1"), "look") {
		t.Error("a message that's sent again is told too")
	}
}
