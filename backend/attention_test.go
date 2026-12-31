package main

import "testing"

// What an app asks a computer whose chats aren't on its screen (attention.go).
func TestAttention(t *testing.T) {
	emptyState(t)
	was := versionNow(nil)
	add := func(id string, set func(*Chat)) {
		c := testChat(t, id)
		c.state.Status = "idle"
		set(c)
		chatsMu.Lock()
		chats[id] = c
		chatsMu.Unlock()
		t.Cleanup(func() { chatsMu.Lock(); delete(chats, id); chatsMu.Unlock() })
	}
	add("at-quiet", func(c *Chat) {})
	add("at-asks", func(c *Chat) {
		c.state.Status = "waiting"
		c.items = []*Item{{ID: "q", Kind: "ask", State: "pending"}}
	})
	add("at-unread", func(c *Chat) { c.meta.AnsweredAt, c.meta.ReadAt = 2, 1 })
	add("at-works", func(c *Chat) { c.state.Status = "working" })
	add("at-archived", func(c *Chat) { c.meta.Archived, c.meta.AnsweredAt = true, 2 })
	add("at-task", func(c *Chat) { c.todos = []Todo{{ID: "T-1", Skipped: "Which port?"}, {ID: "T-2"}} })
	_, body := callAPI(rpcRequest{Method: "GET", Path: "/api/version"})
	now := body.(versionInfo)
	if w, u, r := now.Waiting-was.Waiting, now.Unread-was.Unread, now.Working-was.Working; w != 2 || u != 1 || r != 1 || now.API != apiVersion {
		t.Fatalf("waiting %d, unread %d, working %d: %+v", w, u, r, now)
	}
}
