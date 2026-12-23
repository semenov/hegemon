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
	dir := t.TempDir()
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
			c.deleted = true // a step still under way starts nothing
			if c.proc != nil {
				c.proc.stop()
			}
			if c.saveTimer != nil {
				c.saveTimer.Stop()
			}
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

func waitFor(t *testing.T, what string, ok func() bool) {
	for i := 0; i < 100; i++ {
		if ok() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("never: " + what)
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

func TestFresh(t *testing.T) {
	sent := focusSetup(t)
	c := addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	c.meta.ContextTokens = 150_000
	patchSettings(mustJSON(map[string]bool{"work_tasks": false})) // else a new task gets a session of its own anyway
	kinds := func() string {
		c.mu.Lock()
		defer c.mu.Unlock()
		var k []string
		for _, it := range c.items {
			k = append(k, it.Kind)
		}
		return strings.Join(k, " ")
	}
	ask := func() error {
		_, err := handleLocal(localRequest{Cmd: "fresh", Chat: c.meta.ID, Text: "the next task"})
		return err
	}
	end := func(result string) {
		c.mu.Lock()
		p := c.proc
		c.markSent(len(c.queued))
		c.mu.Unlock()
		c.handleLine(p, []byte(result))
	}
	if ask() == nil {
		t.Fatal("asked with no turn running")
	}
	c.send(messageIn{Text: "hello"})
	waitFor(t, "the long note", func() bool {
		data, _ := os.ReadFile(sent)
		return strings.Contains(string(data), "long now: 150.0k tokens")
	})
	if ask() == nil {
		t.Fatal("asked with a message unread")
	}
	c.mu.Lock()
	c.markSent(1)
	c.mu.Unlock()

	// Stop, or another message, calls it off.
	if err := ask(); err != nil {
		t.Fatal(err)
	}
	c.send(messageIn{Text: "no, wait"})
	end(`{"type":"result","subtype":"success"}`)
	time.Sleep(50 * time.Millisecond)
	if k := kinds(); strings.Contains(k, "fresh") {
		t.Fatal(k)
	}
	c.send(messageIn{Text: "again"})
	c.mu.Lock()
	c.markSent(1)
	c.mu.Unlock()
	ask()
	end(`{"type":"result","subtype":"error_during_execution","is_error":true}`)
	time.Sleep(50 * time.Millisecond)
	if k := kinds(); strings.Contains(k, "fresh") {
		t.Fatal(k)
	}

	// And with neither, the turn's end starts the task in a new session.
	c.send(messageIn{Text: "yes"})
	c.mu.Lock()
	c.markSent(1)
	was := c.session()
	c.mu.Unlock()
	ask()
	end(`{"type":"result","subtype":"success"}`)
	waitFor(t, "a new session with the task", func() bool { return strings.HasSuffix(kinds(), "turn fresh user") })
	c.mu.Lock()
	defer c.mu.Unlock()
	it := c.items[len(c.items)-1]
	if it.Text != "the next task" || it.From == "" || c.session() == was || c.meta.Started || c.proc == nil {
		t.Fatalf("%+v %+v", it, c.meta)
	}
}

func TestLocalSocket(t *testing.T) {
	focusSetup(t)
	t.Setenv("HEGEMON_SOCKET", "") // run from a Hegemon chat, it's the real server's
	go serveLocal(socketPath())
	waitFor(t, "the socket", func() bool {
		c, err := net.Dial("unix", socketPath())
		if err == nil {
			c.Close()
		}
		return err == nil
	})
	defer os.Remove(socketPath())
	t.Setenv("HEGEMON_CHAT", "")
	if err := askServer(localRequest{Cmd: "projects"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HEGEMON_CHAT", "nope")
	if err := askServer(localRequest{Cmd: "handoff", To: "one", Text: "x"}); err == nil {
		t.Fatal("no such chat, and it went")
	}
}
