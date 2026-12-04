package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Deleting a chat takes it out of the list and keeps everything on disk.
func TestDeleteKeepsFiles(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	defer func() { stateDir = old }()

	id := "11111111-2222-4333-8444-555555555555"
	c := newChat(ChatMeta{ID: id, Project: "p"})
	c.mu.Lock()
	c.put(&Item{ID: "u1", Kind: "user", Text: "hi"})
	c.writeLocked()
	c.mu.Unlock()
	chatsMu.Lock()
	chats[id] = c
	chatsMu.Unlock()
	for _, d := range []string{imagesDir(id), filesDir(id)} {
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, "x"), []byte("x"), 0o600)
	}

	deleteChat(id)

	if getChat(id) != nil {
		t.Fatal("still listed")
	}
	if _, err := os.Stat(filepath.Join(chatsDir(), id+".json")); err == nil {
		t.Fatal("still in chats/, it would come back after a restart")
	}
	for _, p := range []string{filepath.Join(deletedDir(), id+".json"), filepath.Join(imagesDir(id), "x"), filepath.Join(filesDir(id), "x")} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("removed: %s", p)
		}
	}
}
