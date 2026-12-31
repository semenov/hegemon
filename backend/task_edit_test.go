package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func (r *autoRig) taskCmd(req localRequest) (string, error) {
	req.Cmd, req.Chat = "task", r.c.meta.ID
	return handleLocal(req)
}

// heard: a message with this text went to where the task is worked on.
func (r *autoRig) heard(id, text string) bool {
	room := getChat(r.todo(id).Room)
	if room == nil {
		return false
	}
	room.mu.Lock()
	defer room.mu.Unlock()
	return slices.ContainsFunc(room.items, func(it *Item) bool { return it.Kind == "user" && it.Text == text })
}

func TestEditTask(t *testing.T) {
	r := newAutoRig(t)
	do := func(req localRequest) string {
		t.Helper()
		out, err := r.taskCmd(req)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	pic := func(id, data string) {
		r.call("POST", "messages", map[string]any{"text": "a picture", "client_id": id, "images": []imageIn{{Data: data, MediaType: "image/jpeg", Thumb: "dGh1bWI="}}})
	}
	pic("m1", "aGk=")
	do(localRequest{To: "add", Text: "make it blue", Title: "Make it blue", Hold: true})
	r.line(turnDone)
	r.c.mu.Lock()
	x := r.c.todos[0]
	cards := len(r.c.items)
	r.c.mu.Unlock()

	// It waits: a new text and title, what's attached stays and the message's own is added, once.
	pic("m2", "aG8=")
	for range 2 {
		do(localRequest{To: "edit", Key: strings.ToUpper(x.Key), Text: "make it green", Title: "Make it green"})
	}
	now := r.todo(x.ID)
	if now.Text != "make it green" || now.Title != "Make it green" || now.Pictures != 2 || now.Changed {
		t.Fatalf("%+v", now)
	}
	r.c.mu.Lock()
	n := 0
	for _, it := range r.c.items[cards:] {
		if it.Kind == "task" && it.Todo.Title == "Make it green" {
			n++
		}
	}
	r.c.mu.Unlock()
	if n != 1 {
		t.Errorf("%d new cards", n)
	}
	r.line(turnDone)
	do(localRequest{To: "edit", Key: x.Key, Text: "make it red"}) // the title stays
	if s := do(localRequest{To: "show", Key: x.Key}); !strings.Contains(s, "make it red") || !strings.Contains(s, "Make it green") || !strings.Contains(s, "2 pictures") || !strings.Contains(s, "not started") {
		t.Fatal(s)
	}

	// Being done: its session gets the new text.
	do(localRequest{To: "start", Key: x.Key})
	waitFor(t, "the start", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.job(x.ID).Sent && len(r.c.opening) == 0 })
	if out := do(localRequest{To: "edit", Key: x.Key, Text: "make it white"}); !strings.Contains(out, "its session gets") || !r.heard(x.ID, "make it white") || r.todo(x.ID).Changed {
		t.Fatal(out)
	}

	// It needs the user, or is done: their words go on, the text stays.
	r.report("blocked", "Which white?")
	waitFor(t, "a question", func() bool { return r.todo(x.ID).Skipped != "" })
	if _, err := r.taskCmd(localRequest{To: "edit", Key: x.Key, Text: "no"}); err == nil || !strings.Contains(err.Error(), "task answer") {
		t.Fatal(err)
	}
	// Answered, not on yet, and changed as well: it hears of both.
	r.call("POST", "auto", map[string]any{"on": false})
	r.c.mu.Lock()
	i := r.c.todoAt(x.ID)
	r.c.todos[i].Skipped, r.c.todos[i].Answer = "", "the warm one"
	_, err := r.c.editTask(localRequest{Key: x.Key, Text: "make it cream"})
	note := autoNote(r.c.todos[i], true, false, false, nil, "", projectRules{})
	r.c.mu.Unlock()
	if err != nil || !r.todo(x.ID).Changed || !strings.Contains(note, "make it cream") {
		t.Fatal(err, note)
	}
	r.c.autoMu.Lock() // as autoStep, or a step under way starts it too
	r.c.startTask(x.ID)
	r.c.autoMu.Unlock()
	if !r.heard(x.ID, "the warm one") || r.todo(x.ID).Changed {
		t.Fatalf("%+v", r.todo(x.ID))
	}
	r.report("done", "white")
	waitFor(t, "done", func() bool { return r.todo(x.ID).Done > 0 })
	if _, err := r.taskCmd(localRequest{To: "edit", Key: x.Key, Text: "no"}); err == nil || !strings.Contains(err.Error(), "task answer") {
		t.Fatal(err)
	}
	if s := do(localRequest{To: "show", Key: x.Key}); !strings.Contains(s, "What came of it") {
		t.Fatal(s)
	}
	if _, err := r.taskCmd(localRequest{To: "edit", Key: "hgm-zzzzzz", Text: "no"}); err == nil {
		t.Fatal("changed a task that isn't there")
	}
}

// Changed at the moment it starts: whichever comes first, its session has the new text in the end.
func TestEditAsItStarts(t *testing.T) {
	r := newAutoRig(t)
	r.c.lookOneByOne()
	r.call("POST", "auto", map[string]any{"on": false})
	for n := range 25 {
		id, text := fmt.Sprintf("T%d", n), fmt.Sprintf("the new text %d", n)
		r.add(id)
		key := r.todo(id).Key
		started := make(chan bool)
		go func() { r.c.startTask(id); close(started) }()
		if _, err := r.taskCmd(localRequest{To: "edit", Key: key, Text: text}); err != nil {
			t.Fatal(err)
		}
		<-started
		if !r.heard(id, text) || r.todo(id).Changed {
			t.Fatalf("%d: %+v", n, r.todo(id))
		}
		r.c.mu.Lock()
		r.c.finishTask(id, "ok")
		r.c.setAuto(func(a *Auto) { a.dropJob(id) })
		r.c.mu.Unlock()
		closeRoom(r.todo(id).Room)
	}
}
