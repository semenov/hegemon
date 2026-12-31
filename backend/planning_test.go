package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanning(t *testing.T) {
	sent := focusSetup(t)
	start := func(id string) wireRow {
		body, _ := json.Marshal(map[string]any{"project": planningProject, "text": "an idea", "client_id": id})
		status, resp := createChat(body)
		s, ok := resp.(wireRow)
		if status != 200 || !ok {
			t.Fatalf("%d %v", status, resp)
		}
		return s
	}
	// One chat, whichever device starts it.
	s := start("a")
	if again := start("b"); again.ID != s.ID || len(allChats()) != 1 {
		t.Fatalf("%d chats", len(allChats()))
	}
	c := getChat(s.ID)
	c.mu.Lock()
	if c.name() != planningName || c.projectDir() != cfg.ProjectsDir || !strings.HasPrefix(c.placePrompt(), planningPrompt) || len(c.items) != 2 {
		t.Fatalf("%q in %s, %d items", c.name(), c.projectDir(), len(c.items))
	}
	c.mu.Unlock()

	// It starts new projects; not over what's there, not outside the projects folder.
	ask := func(chat, name string) error {
		_, err := handleLocal(localRequest{Cmd: "handoff", Chat: chat, To: name, New: true, Text: "build it"})
		return err
	}
	for _, n := range []string{"one", "../x", "brand new"} {
		if ask(s.ID, n) == nil {
			t.Fatalf("%q was made", n)
		}
	}
	if err := ask(s.ID, "brand-new"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.ProjectsDir, "brand-new")); err != nil {
		t.Fatal(err)
	}
	b := chatOf("brand-new")
	if b == nil || b.items[0].From != "From "+planningName || b.placePrompt() != focusPrompt {
		t.Fatal("the new project's chat")
	}
	waitFor(t, "Claude told it was planned", func() bool {
		data, _ := os.ReadFile(sent)
		return strings.Contains(string(data), "talked this over in "+planningName)
	})
	// So does a project's chat, for work that belongs to none.
	if err := ask(b.meta.ID, "another"); err != nil || chatOf("another") == nil {
		t.Fatal("no project from a project's chat:", err)
	}
	if status, _ := deleteChat(s.ID, true); status == 200 {
		t.Fatal("the projects folder went to the Trash")
	}
}
