package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// focusSetup: a state folder of its own, and a stand-in for Claude that keeps what it's sent.
func focusSetup(t *testing.T) (sent string) {
	// Not t.TempDir: a stand-in that has only just started may still make its file while the folder is emptied, and the test failed for it.
	dir, err := os.MkdirTemp("", "lunokod-focus")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for range 50 {
			if os.RemoveAll(dir) == nil {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	})
	sent = filepath.Join(dir, "sent")
	fake := filepath.Join(dir, "claude")
	os.WriteFile(fake, []byte("#!/bin/sh\nexec cat >> '"+sent+"'\n"), 0o755)
	projects := filepath.Join(dir, "projects")
	for _, p := range []string{"one", "two"} {
		os.MkdirAll(filepath.Join(projects, p), 0o755)
	}
	conf() // read once: put ours in its place
	oldCfg := cfg
	cfg = Config{ProjectsDir: projects, SketchesDir: filepath.Join(dir, "sketches"), PermissionMode: "auto"}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	emptyState(t)
	t.Cleanup(func() {
		for _, c := range append(allChats(), openRooms()...) {
			c.mu.Lock()
			c.deleted = true // a step that comes from now on starts nothing
			c.mu.Unlock()
		}
		serving.Lock() // one under way (`go autoStep`) ends first: it reads cfg, and may still start a Claude
		defer serving.Unlock()
		keeping.Wait() // it reads cfg too
		for _, c := range append(allChats(), openRooms()...) {
			c.mu.Lock()
			c.deleted = true // a room it has just made
			c.down = true    // its Claude's end, which comes during the next test, does nothing either
			c.gitWork = nil  // nor what's put off and hasn't begun
			if c.proc != nil {
				c.proc.stop()
			}
			if c.saveTimer != nil {
				c.saveTimer.Stop()
			}
			c.file.flush() // a save under way ends before the folder is emptied
			c.mu.Unlock()
		}
		chatsMu.Lock()
		chats, rooms = map[string]*Chat{}, map[string]*Chat{}
		chatsMu.Unlock()
		cfg = oldCfg
	})
	return sent
}

func addChat(id, project string) *Chat {
	c := newChat(ChatMeta{ID: id, Project: project, Started: true, PromptRev: promptRev})
	chatsMu.Lock()
	chats[id] = c
	chatsMu.Unlock()
	return c
}

// patience is how long a test waits for what has to come. It costs time only where it fails, and a busy computer is ten times slower: a task's
// start takes 3 s there instead of 0.3 (TestTwelveAtOnce), taking a task's changes out 4 s (TestUndoInTurn).
const patience = 30 * time.Second

// waitFor waits until it's so, patience at most.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(patience); ; time.Sleep(20 * time.Millisecond) {
		late := time.Now().After(end) // before the look: the last one is after the time is over
		if ok() {
			return
		}
		if late {
			t.Fatal("never: " + what)
		}
	}
}

func TestHandoff(t *testing.T) {
	sent := focusSetup(t)
	a := addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")

	for _, r := range []localRequest{{To: "nope"}, {To: "one"}, {To: "../one"}} {
		r.Cmd, r.Chat, r.Text = "handoff", a.meta.ID, "do it"
		if out, err := handleLocal(r); err == nil {
			t.Fatalf("%q went: %s", r.To, out)
		}
	}
	// "two" has no chat yet: it gets one; a second task goes to the same.
	for i := 0; i < 2; i++ {
		if _, err := handleLocal(localRequest{Cmd: "handoff", Chat: a.meta.ID, To: "two", Text: "compare voices"}); err != nil {
			t.Fatal(err)
		}
	}
	b := chatOf("two")
	if b == nil || len(allChats()) != 2 {
		t.Fatalf("%d chats", len(allChats()))
	}
	if it := b.items[0]; it.Text != "compare voices" || it.From != "Moved from one" {
		t.Fatalf("%+v", it)
	}
	if it := a.items[len(a.items)-1]; it.Kind != "notice" || it.Chat != b.meta.ID || it.Text != "Moved to two" {
		t.Fatalf("%+v", it)
	}
	waitFor(t, "Claude told where it's from", func() bool {
		data, _ := os.ReadFile(sent)
		return strings.Contains(string(data), "moved this task here") && strings.Contains(string(data), "compare voices")
	})
}

func TestLocalSocket(t *testing.T) {
	focusSetup(t)
	t.Setenv("LUNOKOD_SOCKET", "") // run from a Lunokod chat, it's the real server's
	go serveLocal(socketPath())
	waitFor(t, "the socket", func() bool {
		c, err := net.Dial("unix", socketPath())
		if err == nil {
			c.Close()
		}
		return err == nil
	})
	defer os.Remove(socketPath())
	t.Setenv("LUNOKOD_CHAT", "")
	if err := askServer(localRequest{Cmd: "projects"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LUNOKOD_CHAT", "nope")
	if err := askServer(localRequest{Cmd: "handoff", To: "one", Text: "x"}); err == nil {
		t.Fatal("no such chat, and it went")
	}
}
