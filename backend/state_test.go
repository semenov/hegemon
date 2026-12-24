package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Deleting a chat takes it out of the list and keeps everything on disk.
func TestDeleteKeepsFiles(t *testing.T) {
	emptyState(t)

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

	deleteChat(id, false)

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

func TestTranscriptContext(t *testing.T) {
	old := homeDir
	homeDir = t.TempDir()
	defer func() { homeDir = old }()
	dir := filepath.Join(homeDir, ".claude", "projects", "-x")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "s1.jsonl"), []byte(
		`{"type":"assistant","message":{"usage":{"input_tokens":1,"cache_read_input_tokens":100,"output_tokens":9}}}`+"\n"+
			`{"type":"assistant","isSidechain":true,"message":{"usage":{"input_tokens":5000}}}`+"\n"+
			`{"type":"user","message":{"content":"hi"}}`+"\n"), 0o600)
	if n := transcriptContext("s1"); n != 110 {
		t.Fatalf("got %d", n)
	}
}

// A chat nobody has written in yet opens in the app too.
func TestEmptySnapshot(t *testing.T) {
	if s := string(newChat(ChatMeta{ID: "empty", Project: "p"}).snapshot()); !strings.Contains(s, `"items":[]`) || !strings.Contains(s, `"auto":{"on":true,"at_once":1,"two":false,"jobs":[]}`) {
		t.Fatal(s)
	}
}
