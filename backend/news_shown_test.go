package main

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// The chat does something about news and writes nothing: the message says what happened to which task.
func TestNewsShown(t *testing.T) {
	r := newNewsRig(t)
	was := r.summary().Preview
	r.add("A")
	r.told()
	r.lineIn(r.c, `{"type":"assistant","message":{"id":"m1","content":[{"type":"tool_use","id":"b1","name":"Bash","input":{"command":"ls"}}]}}`)
	r.c.mu.Lock()
	snap := string(r.c.snapshot())
	r.c.mu.Unlock()
	if !strings.Contains(snap, `"news":[{"what":"started","key":"`+r.keyOf("A")+`"`) {
		t.Fatal(snap)
	}
	if now := r.summary().Preview; now != was { // not "You: A"
		t.Fatal(now)
	}
}

func TestNewsLines(t *testing.T) {
	got := newsLines([]TaskNews{{What: newsStarted, ID: "1", Key: "hgm-aaaaaa", Title: "A"}, {What: newsDone, ID: "2", Key: "hgm-bbbbbb", Title: "B"},
		{What: newsDone, ID: "1", Key: "hgm-aaaaaa", Title: "A"}, {What: newsHeld}, {What: newsSaid, ID: "p", By: "Backup", Text: "All is well"}})
	want := []NewsLine{{What: "done", Key: "hgm-aaaaaa", Title: "A"}, {What: "done", Key: "hgm-bbbbbb", Title: "B"}, {What: "held"}, {What: "said", Title: "Backup", Text: "All is well"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}

// Those from before Dec 27 have the titles alone.
func TestOldNews(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.add("A")
	r.c.mu.Lock()
	r.c.todos[0].Events = []TaskEvent{{At: 1000, Kind: evAdded}, {At: 2000, Kind: evStarted}, {At: 2500, Kind: evStep}, {At: 9000, Kind: evDone}}
	r.c.todosChanged()
	key := r.c.todos[0].Key
	r.c.mu.Unlock()
	for _, c := range []struct {
		from, text string
		want       []NewsLine
	}{
		{"A task is done", "**Roof (red)** (hgm-aaaaaa)", []NewsLine{{What: "done", Key: "hgm-aaaaaa", Title: "Roof (red)"}}},
		{"Tasks", "**A** (" + key + ")\n\n**Gone** (hgm-zzzzzz)\n\nThe tasks go on", []NewsLine{{What: "started", Key: key, Title: "A"}, {Key: "hgm-zzzzzz", Title: "Gone"}, {What: "let go"}}},
		{"Done in site", "**site**: Put it up (hgm-bbbbbb)", []NewsLine{{What: "given", Key: "hgm-bbbbbb", Title: "Put it up", Project: "site", How: "done"}}},
		{"Message from Backup", "All is well", nil},
	} {
		it := &Item{ID: "u-" + newsPrefix + "x", Kind: "user", From: c.from, Text: c.text, TS: time.UnixMilli(5000)}
		items := []*Item{it}
		if got := withNews(items)[0].News; !reflect.DeepEqual(got, c.want) || it.News != nil {
			t.Errorf("%q: %+v", c.from, got)
		}
	}
}
