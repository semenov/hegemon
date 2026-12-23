package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTodos(t *testing.T) {
	sent := focusSetup(t)
	id := "aaaaaaaa-2222-4333-8444-555555555555"
	c := addChat(id, "one")
	call := func(method, path string, body any) int {
		status, resp := callAPI(rpcRequest{Method: method, Path: "/api/chats/" + id + "/" + path, Body: mustJSON(body)})
		t.Log(method, path, status, resp)
		return status
	}
	list := func() string {
		c.mu.Lock()
		defer c.mu.Unlock()
		var s []string
		for _, x := range c.todoList() {
			s = append(s, x.Text+map[bool]string{true: "*"}[x.Starting])
		}
		return strings.Join(s, ",")
	}
	want := func(l string) {
		t.Helper()
		if list() != l {
			t.Fatalf("%q, want %q", list(), l)
		}
	}
	last := func() Item {
		c.mu.Lock()
		defer c.mu.Unlock()
		return *c.items[len(c.items)-1]
	}
	end := func(result string) {
		c.mu.Lock()
		p := c.proc
		c.markSent(len(c.queued))
		c.mu.Unlock()
		c.handleLine(p, []byte(result))
	}
	const done = `{"type":"result","subtype":"success"}`

	// Added while Claude works, it isn't sent; the same request twice adds one.
	call("POST", "messages", map[string]any{"text": "hello"})
	pic := imageIn{Data: "aGk=", MediaType: "image/jpeg", Thumb: "dGh1bWI="}
	for i := 0; i < 2; i++ {
		call("POST", "todos", map[string]any{"text": "a", "client_id": "A", "images": []imageIn{pic}})
	}
	call("POST", "todos", map[string]any{"text": "b", "client_id": "B"})
	call("POST", "todos", map[string]any{"text": "c", "client_id": "C"})
	if call("POST", "todos", map[string]any{"text": " "}) != 400 {
		t.Fatal("an empty one")
	}
	call("PATCH", "todos", map[string]any{"id": "B", "text": "bb"})
	call("POST", "ordertodos", map[string]any{"ids": []string{"C", "A", "gone"}})
	want("c,a,bb")
	call("DELETE", "todos?todo=C", nil)
	want("a,bb")
	if call("POST", "starttodo", map[string]any{"id": "A"}) != 409 {
		t.Fatal("started while Claude works")
	}
	end(done)
	if data, _ := os.ReadFile(sent); strings.Contains(string(data), `"bb"`) {
		t.Fatal("Claude saw a task")
	}

	// They're saved with the chat.
	os.MkdirAll(chatsDir(), 0o755)
	c.mu.Lock()
	c.writeLocked()
	data, _ := os.ReadFile(chatsDir() + "/" + id + ".json")
	c.mu.Unlock()
	var saved struct{ Todos []Todo }
	if json.Unmarshal(data, &saved); len(saved.Todos) != 2 || saved.Todos[0].Thumb != pic.Thumb || saved.Todos[0].Pictures != 1 {
		t.Fatalf("%+v", saved)
	}

	// Start: Claude saves the notes first. Stop keeps the task.
	call("POST", "starttodo", map[string]any{"id": "A"})
	want("a*,bb")
	if last().Text != saveText {
		t.Fatalf("%+v", last())
	}
	if call("DELETE", "todos?todo=A", nil) != 409 {
		t.Fatal("deleted while starting")
	}
	end(`{"type":"result","subtype":"error_during_execution","is_error":true}`)
	time.Sleep(50 * time.Millisecond)
	want("a,bb")

	// Another message calls it off too.
	call("POST", "starttodo", map[string]any{"id": "A"})
	call("POST", "messages", map[string]any{"text": "wait"})
	want("a,bb")
	end(done)
	time.Sleep(50 * time.Millisecond)
	want("a,bb")

	c.mu.Lock()
	was := c.session()
	c.mu.Unlock()
	call("POST", "starttodo", map[string]any{"id": "A"})
	end(done)
	waitFor(t, "the task in a new session", func() bool { return list() == "bb" })
	c.mu.Lock()
	it, before, session := *c.items[len(c.items)-1], c.items[len(c.items)-2].Kind, c.session()
	c.mu.Unlock()
	if it.Text != "a" || len(it.Images) != 1 || before != "fresh" || session == was {
		t.Fatalf("%+v after %s", it, before)
	}
	if _, err := os.Stat(todoPath("A")); err == nil {
		t.Fatal("its attachments stayed")
	}
	waitFor(t, "Claude got it with the picture", func() bool {
		data, _ := os.ReadFile(sent)
		return strings.Contains(string(data), "put this task aside") && strings.Count(string(data), "aGk=") == 1
	})
	end(done)

	// Here: the same session.
	call("POST", "starttodo", map[string]any{"id": "B", "here": true})
	want("")
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.session() != session || c.items[len(c.items)-1].Text != "bb" {
		t.Fatal("not in the same session")
	}
}

// With nothing to save, a task starts right away.
func TestTodoInNewChat(t *testing.T) {
	focusSetup(t)
	c := addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	addTodo(c.meta.ID, mustJSON(map[string]string{"text": "a", "client_id": "A"}))
	startTodo(c.meta.ID, mustJSON(map[string]string{"id": "A"}))
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.todos) != 0 || len(c.items) != 1 || c.items[0].Text != "a" {
		t.Fatalf("%+v %+v", c.todos, c.items)
	}
}
