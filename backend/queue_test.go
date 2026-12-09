package main

import (
	"testing"
	"time"
)

// A message folded into a running turn isn't echoed back: the next echo is matched by its text,
// and an answer that ends with messages still "queued" settles them if Claude goes quiet.
func TestQueuedSettles(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	defer func() { stateDir = old }()
	oldSettle := settleAfter
	settleAfter = 50 * time.Millisecond
	defer func() { settleAfter = oldSettle }()

	c := newChat(ChatMeta{ID: "11111111-2222-4333-8444-666666666666", Project: "p"})
	p := &claudeProc{}
	c.proc = p
	state := func(id string) string { c.mu.Lock(); defer c.mu.Unlock(); return c.item(id).State }
	queue := func(id, text string) {
		c.mu.Lock()
		c.put(&Item{ID: id, Kind: "user", Text: text, State: "queued"})
		c.queued = append(c.queued, id)
		c.setStatus("thinking", "")
		c.mu.Unlock()
	}

	// u1's echo never comes; u2's does, by its text: both are sent.
	queue("u1", "first")
	queue("u2", "second")
	c.handleLine(p, []byte(`{"type":"user","isReplay":true,"message":{"role":"user","content":[{"type":"text","text":"second"}]}}`))
	if state("u1") != "sent" || state("u2") != "sent" {
		t.Fatalf("by text: u1 %s, u2 %s", state("u1"), state("u2"))
	}

	// u3's echo never comes and the answer ends: Thinking until Claude stays quiet, then idle.
	queue("u3", "third")
	c.handleLine(p, []byte(`{"type":"result","subtype":"success"}`))
	c.mu.Lock()
	st := c.state.Status
	c.mu.Unlock()
	if st != "thinking" {
		t.Fatalf("right after the answer: %s", st)
	}
	time.Sleep(200 * time.Millisecond)
	c.mu.Lock()
	st = c.state.Status
	c.mu.Unlock()
	if st != "idle" || state("u3") != "sent" {
		t.Fatalf("after the quiet: %s, u3 %s", st, state("u3"))
	}

	// Claude starting on a waiting message in time keeps it as it is.
	queue("u4", "fourth")
	queue("u5", "fifth")
	c.handleLine(p, []byte(`{"type":"result","subtype":"success"}`))
	c.handleLine(p, []byte(`{"type":"user","isReplay":true,"message":{"role":"user","content":[{"type":"text","text":"fourth"}]}}`))
	time.Sleep(200 * time.Millisecond)
	if state("u4") != "sent" || state("u5") != "queued" {
		t.Fatalf("in time: u4 %s, u5 %s", state("u4"), state("u5"))
	}
}
