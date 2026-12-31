package main

import (
	"encoding/json"
	"testing"
	"time"
)

type notesMsg struct {
	T     string
	At    int64
	Notes []struct{ Title, Body, Chat, Task, Entry, Done, Quiet, Do, To string }
	Waits []string
	Asks  int
}

// An app that stays connected is told what the phones are, once, and after a break what it has missed.
func TestNotesOverTheConnection(t *testing.T) {
	emptyState(t)
	noted.Lock()
	noted.all, noted.last = nil, 0
	noted.Unlock()
	got := make(chan notesMsg, 20)
	open := func(after int64) *subscriber {
		s := subscribeNotes(after, "ru", func(b []byte) error {
			var m notesMsg
			json.Unmarshal(b, &m)
			got <- m
			return nil
		})
		s.start()
		return s
	}
	next := func() notesMsg {
		t.Helper()
		select {
		case m := <-got:
			return m
		case <-time.After(5 * time.Second):
			t.Fatal("nothing came")
		}
		return notesMsg{}
	}
	silent := func(what string) {
		t.Helper()
		select {
		case m := <-got:
			t.Fatalf("%s: %+v", what, m)
		case <-time.After(700 * time.Millisecond):
		}
	}

	notify(pushNote{Chat: "c0", Title: "before"})
	s := open(0)
	first := next()
	if first.T != "notes" || first.At == 0 || len(first.Notes) != 0 || first.Waits == nil {
		t.Fatalf("the first message: %+v", first)
	}
	n := pushNote{Chat: "c1", Title: "a", TitleRu: "а", Body: "b", BodyRu: "б", Done: true}
	n.asks(doSay, "c/c1", nil)
	notify(n)
	m := next()
	if len(m.Notes) != 1 || m.Notes[0].Title != "а" || m.Notes[0].Body != "б" || m.Notes[0].Done != "1" || m.Notes[0].To != "c/c1" || m.At <= first.At {
		t.Fatalf("a note: %+v", m)
	}
	listChanged()
	silent("the list changed, nothing for it in that")
	s.stop()

	// Missed: of each matter the last, and no question that's over
	notify(pushNote{Chat: "c1", Title: "one"})
	notify(pushNote{Chat: "c1", Title: "two"})
	notify(pushNote{Chat: "c1", Task: "t1", Title: "of a task", Quiet: true})
	notify(pushNote{Chat: "c2", Title: "answered since", Entry: "q/c2/i1"})
	silent("it's stopped")
	s = open(m.At)
	back := next()
	if len(back.Notes) != 2 || back.Notes[0].Title != "two" || back.Notes[1].Task != "t1" || back.Notes[1].Quiet != "1" {
		t.Fatalf("after a break: %+v", back)
	}
	s.stop()
	s = open(back.At)
	defer s.stop()
	if again := next(); len(again.Notes) != 0 {
		t.Fatalf("told twice: %+v", again)
	}
}
