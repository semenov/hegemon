package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// After its folder moved, Claude hears of it once, with the next message; a sketch made a project
// also gets a project's rules.
func TestMovedNote(t *testing.T) {
	sent := focusSetup(t)
	sketch := filepath.Join(cfg.SketchesDir, "rough")
	os.MkdirAll(sketch, 0o755)
	c := addChat("aaaaaaaa-moved", "rough")
	c.meta.Idea = true
	read := func() string { b, _ := os.ReadFile(sent); return string(b) }
	say := func(text string) string {
		before := len(read())
		if status, resp := c.send(messageIn{Text: text}); status != 200 {
			t.Fatal(status, resp)
		}
		waitFor(t, text, func() bool { return strings.Contains(read()[before:], text) })
		c.mu.Lock()
		c.setStatus("idle", "")
		c.mu.Unlock()
		return read()[before:]
	}
	if s := say("first"); strings.Contains(s, "moved this chat's folder") {
		t.Fatal("nothing moved yet:", s)
	}
	name := func(n string) json.RawMessage { return mustJSON(map[string]string{"name": n}) }
	if status, resp := renameChat(c.meta.ID, name("rough2")); status != 200 {
		t.Fatal(status, resp)
	}
	if status, resp := promoteIdea(c.meta.ID, name("grown")); status != 200 {
		t.Fatal(status, resp)
	}
	if s := say("/context"); strings.Contains(s, "hegemon-note") {
		t.Fatal("a command goes alone:", s)
	}
	s := say("second")
	if !strings.Contains(s, "it was "+sketch+", now it's "+filepath.Join(cfg.ProjectsDir, "grown")+",") {
		t.Fatal("not told of the move, from where it knew the folder:", s)
	}
	if !strings.Contains(s, "The work itself is done as tasks") {
		t.Fatal("not told a project's rules:", s)
	}
	if s := say("third"); strings.Contains(s, "moved this chat's folder") || strings.Contains(s, "The work itself") {
		t.Fatal("told twice:", s)
	}

	// There and back is no move; a new session has nothing to unlearn.
	renameChat(c.meta.ID, name("other"))
	renameChat(c.meta.ID, name("grown"))
	if c.meta.MovedFrom != "" {
		t.Fatal("back where it was:", c.meta.MovedFrom)
	}
	renameChat(c.meta.ID, name("other"))
	c.mu.Lock()
	c.startOver()
	c.mu.Unlock()
	if c.meta.MovedFrom != "" {
		t.Fatal("a new session:", c.meta.MovedFrom)
	}
}
