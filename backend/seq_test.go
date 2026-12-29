package main

import (
	"fmt"
	"testing"
	"time"
)

// comesBack is what an app gets that has everything up to `after`: a snapshot or not, and the events' numbers.
func comesBack(t *testing.T, id string, after int64) (whole bool, seqs []int64) {
	t.Helper()
	s, err := subscribeChat(id, after, true, true, func([]byte) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	defer s.stop()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ev := range s.pending {
		seqs = append(seqs, ev.Seq)
	}
	return s.first != nil, seqs
}

// An app comes back with a number from before the server's restart: it gets the chat whole, however much has happened since.
// The numbers began at 0 in every run, and it silently lacked the first ones, or all.
func TestAppFromBeforeRestart(t *testing.T) {
	for kind, meta := range map[string]ChatMeta{
		"chat":  {ID: "seq-chat", Project: "p"},
		"task":  {ID: "seq-room", Of: "seq-chat", Project: "p"},
		"topic": {ID: "seq-topic", Project: topicMark + "seq-topic", Title: "t"},
	} {
		t.Run(kind, func(t *testing.T) {
			emptyState(t)
			run := firstSeq
			t.Cleanup(func() { firstSeq = run })
			var c *Chat
			forget := func() {
				chatsMu.Lock()
				defer chatsMu.Unlock()
				for _, m := range []map[string]*Chat{chats, rooms, topics} {
					delete(m, meta.ID)
				}
				delete(topicRows, meta.ID)
				delete(roomSeq, meta.ID)
			}
			t.Cleanup(forget)
			// start is a run of the server: the chat is read from disk, nothing else is left of the run before.
			start := func() {
				if c != nil {
					c.mu.Lock()
					if err := c.writeNow(true); err != nil {
						t.Fatal(err)
					}
					if c.saveTimer != nil {
						c.saveTimer.Stop()
						c.saveTimer = nil
					}
					c.released = true
					c.mu.Unlock()
					forget()
				}
				chatsMu.Lock()
				defer chatsMu.Unlock()
				switch {
				case c != nil && kind == "task":
					c = loadRoom(meta.ID)
				case c != nil && kind == "topic":
					topicRows[meta.ID] = topicRow{}
					c = loadTopic(meta.ID)
				default:
					c = newChat(meta)
					if kind == "chat" {
						chats[meta.ID] = c
					} else {
						c.among()[meta.ID] = c
					}
				}
				if c == nil {
					t.Fatal("it isn't back")
				}
			}
			work := func(n int) {
				c.mu.Lock()
				defer c.mu.Unlock()
				for i := range n {
					c.put(&Item{ID: fmt.Sprintf("i%d-%d", c.seq, i), Kind: "text", Text: "x"})
				}
			}
			seq := func() int64 { c.mu.Lock(); defer c.mu.Unlock(); return c.seq }

			start()
			work(5)
			had := seq()
			for since := range 9 { // fewer, as many and more than before the restart
				firstSeq += int64(time.Second / time.Millisecond)
				start()
				work(since)
				if whole, _ := comesBack(t, meta.ID, had); !whole {
					t.Fatalf("%d events since the restart: no snapshot", since)
				}
			}

			// Without a restart it's only what's new, as ever.
			now := seq()
			if whole, seqs := comesBack(t, meta.ID, now); whole || len(seqs) > 0 {
				t.Fatalf("has it all, got: %v %v", whole, seqs)
			}
			work(3)
			if whole, seqs := comesBack(t, meta.ID, now); whole || fmt.Sprint(seqs) != fmt.Sprint([]int64{now + 1, now + 2, now + 3}) {
				t.Fatalf("lacks three after %d, got: %v %v", now, whole, seqs)
			}
			if whole, _ := comesBack(t, meta.ID, 0); !whole {
				t.Fatal("a new app got no snapshot")
			}
		})
	}
}
