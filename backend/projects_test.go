package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Pinning and archiving are the folder's, with a chat or not; the chat's meta follows, archiving
// unpins, a message unarchives, and a rename takes the state along.
func TestFolderState(t *testing.T) {
	conf()
	oldState, oldCfg, oldFolders := stateDir, cfg, folders
	stateDir, folders = t.TempDir(), nil
	cfg.ProjectsDir = t.TempDir()
	defer func() { stateDir, cfg, folders = oldState, oldCfg, oldFolders }()
	os.MkdirAll(filepath.Join(stateDir, "chats"), 0o755)
	for _, p := range []string{"alone", "talked"} {
		os.MkdirAll(filepath.Join(cfg.ProjectsDir, p), 0o755)
	}
	id := "21111111-2222-4333-8444-555555555555"
	c := newChat(ChatMeta{ID: id, Project: "talked"})
	chatsMu.Lock()
	chats[id] = c
	chatsMu.Unlock()
	defer func() { chatsMu.Lock(); delete(chats, id); chatsMu.Unlock() }()

	body := func(k string, v bool) json.RawMessage { b, _ := json.Marshal(map[string]bool{k: v}); return b }
	if s, _ := pinProject("alone", body("pinned", true)); s != 200 {
		t.Fatal("pin a project without a chat:", s)
	}
	pinChat(id, body("pinned", true))
	if !c.meta.Pinned {
		t.Fatal("the chat's meta isn't pinned")
	}
	archiveProject("talked", body("archived", true))
	if !c.meta.Archived || c.meta.Pinned {
		t.Fatalf("archived %v pinned %v, want archived and not pinned", c.meta.Archived, c.meta.Pinned)
	}
	byName := map[string]Project{}
	for _, p := range listProjects() {
		byName[p.Name] = p
	}
	if !byName["alone"].Pinned || !byName["talked"].Archived || byName["talked"].Chat != id {
		t.Fatalf("listProjects: %+v", byName)
	}
	c.unarchive()
	if c.meta.Archived || getFolder("talked").Archived {
		t.Fatal("a message didn't bring it back")
	}
	if s, b := renameProject("alone", json.RawMessage(`{"name":"alone2"}`)); s != 200 {
		t.Fatal("rename:", s, b)
	}
	if !getFolder("alone2").Pinned || getFolder("alone").Pinned {
		t.Fatal("the pin didn't follow the rename")
	}
	folders = nil // read back from the file
	if !getFolder("alone2").Pinned {
		t.Fatal("not saved")
	}
}

// ~/Ideas moves to ~/Sketches once: its folders with Claude's files, the old note goes.
func TestIdeasToSketches(t *testing.T) {
	conf()
	oldHome, oldCfg := homeDir, cfg
	homeDir = t.TempDir()
	cfg.SketchesDir = filepath.Join(homeDir, "Sketches")
	defer func() { homeDir, cfg = oldHome, oldCfg }()
	ideas := filepath.Join(homeDir, "Ideas")
	os.MkdirAll(filepath.Join(ideas, "purple-unicorn"), 0o755)
	os.WriteFile(filepath.Join(ideas, "purple-unicorn", "NOTES.md"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(ideas, "CLAUDE.md"), []byte("# Ideas"), 0o644)
	transcripts := claudeProjectDir(filepath.Join(ideas, "purple-unicorn"))
	os.MkdirAll(transcripts, 0o755)
	os.WriteFile(filepath.Join(transcripts, "s.jsonl"), []byte("{}"), 0o644)

	moveIdeasToSketches()

	if _, err := os.Stat(filepath.Join(homeDir, "Sketches", "purple-unicorn", "NOTES.md")); err != nil {
		t.Fatal("the folder didn't move")
	}
	if _, err := os.Stat(ideas); err == nil {
		t.Fatal("~/Ideas is still there")
	}
	if _, err := os.Stat(filepath.Join(claudeProjectDir(filepath.Join(homeDir, "Sketches", "purple-unicorn")), "s.jsonl")); err != nil {
		t.Fatal("Claude's files didn't follow")
	}
}
