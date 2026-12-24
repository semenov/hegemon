package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHandoffText(t *testing.T) {
	c := &Chat{items: []*Item{
		{Kind: "user", Text: "old, before the fresh start"},
		{Kind: "fresh"},
		{Kind: "user", Text: "before the compact"},
		{Kind: "compact", Summary: "We set up the repo."},
		{Kind: "user", Text: "Add a README"},
		{Kind: "tool", Tool: "Write", Input: json.RawMessage(`{"file_path":"/p/README.md","content":"x"}`)},
		{Kind: "tool", Tool: "Bash", Parent: "sub", Input: json.RawMessage(`{"command":"ls"}`)},
		{Kind: "text", Text: "Done."},
	}}
	got := c.handoffText()
	want := "Summary of the earlier part:\nWe set up the repo.\n\nUser: Add a README\n\n[Write: /p/README.md]\n\nAssistant: Done."
	if got != want {
		t.Fatalf("got\n%s", got)
	}
	c.items = append(c.items, &Item{Kind: "compact"}) // Codex's, without its summary: nothing is cut there
	if again := c.handoffText(); again != want {
		t.Fatalf("a compact without a summary:\n%s", again)
	}
	big := strings.Repeat("word ", handoffLimit/4)
	c.items = append(c.items, &Item{Kind: "user", Text: big}, &Item{Kind: "text", Text: "short"})
	got = c.handoffText()
	if !strings.HasPrefix(got, "(Earlier messages left out.)") || !strings.HasSuffix(got, "Assistant: short") || strings.Contains(got, "README") {
		t.Fatalf("clipped: %q…", got[:80])
	}
}
