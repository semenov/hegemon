package main

import (
	"strings"
	"testing"
)

func TestTaskTitle(t *testing.T) {
	for in, want := range map[string]string{
		"Fix the README.": "Fix the README",
		" Экран «Задачи»\n без сети": "Экран «Задачи» без сети",
		"Wait for it...":        "Wait for it...",
		"":                      "",
		strings.Repeat("a", 81): strings.Repeat("a", 80) + "…",
	} {
		if got := taskTitle(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestTodoTitles(t *testing.T) {
	focusSetup(t)
	c := addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	c.meta.Auto = &Auto{Paused: true}
	last := func() Todo {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.todos[len(c.todos)-1]
	}
	long := strings.Repeat("long ", 20) + "one"
	for _, by := range []string{"chat", "claude"} {
		c.mu.Lock()
		out, err := c.claudeAdds(localRequest{Text: long, Title: "A title.", Hold: true}, by)
		c.mu.Unlock()
		if x := last(); err != nil || x.Title != "A title" || x.name() != "A title" || strings.Contains(out, "no title") {
			t.Fatalf("%s: %+v %q %v", by, x, out, err)
		}
		c.mu.Lock()
		card := c.items[len(c.items)-1].Todo
		c.mu.Unlock()
		if card == nil || card.Title != "A title" {
			t.Fatalf("the card: %+v", card)
		}
	}
	if s := keyNote(last()); !strings.Contains(s, `("A title")`) {
		t.Error(s)
	}
	// Edited, it's still called that.
	editTodo(c.meta.ID, mustJSON(map[string]string{"id": last().ID, "text": "other"}))
	if x := last(); x.Title != "A title" || x.Text != "other" {
		t.Fatalf("%+v", x)
	}
	// A session that doesn't know of titles: added all the same, and told.
	c.mu.Lock()
	out, err := c.claudeAdds(localRequest{Text: long, Hold: true}, "chat")
	c.mu.Unlock()
	if x := last(); err != nil || x.Title != "" || !strings.HasPrefix(x.name(), "long long") || !strings.Contains(out, "--title") {
		t.Fatalf("%+v %q %v", x, out, err)
	}
}

// All who add tasks are told to title them.
func TestTitleRules(t *testing.T) {
	for i, x := range []string{autoRules, readRules, copyRules(workplace{}, 2), workPrompt, tasksPrompt} {
		if !strings.Contains(x, "hegemon task add "+titleArg+" <<'EOF'") {
			t.Errorf("%d has no title", i)
		}
	}
}
