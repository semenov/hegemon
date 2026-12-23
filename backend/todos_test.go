package main

import (
	"os"
	"strings"
	"testing"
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
			s = append(s, x.Text)
		}
		return strings.Join(s, ",")
	}
	want := func(l string) {
		t.Helper()
		if list() != l {
			t.Fatalf("%q, want %q", list(), l)
		}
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
	if data, _ := os.ReadFile(sent); strings.Contains(string(data), `"bb"`) {
		t.Fatal("Claude saw a task")
	}
	end(done)

	// They're in the store, with the project, each with a key.
	c.mu.Lock()
	open, _ := projectTasks(c.folderKey())
	c.mu.Unlock()
	if len(open) != 2 || open[0].Thumb != pic.Thumb || open[0].Pictures != 1 || !strings.HasPrefix(open[0].Key, "hgm-") || len(open[0].Key) != 10 {
		t.Fatalf("%+v", open)
	}

	// Start: in a conversation of its own, with what's attached; it stays in the list until it's done.
	waitFor(t, "a by itself", func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.auto().Now == "A" && c.auto().Sent })
	want("a,bb")
	c.mu.Lock()
	room, last := getChat(c.todos[0].Room), c.items[len(c.items)-1]
	c.mu.Unlock()
	if u := lastOf(room, "user"); u.Text != "a" || len(u.Images) != 1 || last.Kind != "turn" {
		t.Fatalf("%+v %+v", u, last)
	}
	waitFor(t, "Claude got it with the picture", func() bool {
		data, _ := os.ReadFile(sent)
		return strings.Contains(string(data), "put this task aside") && strings.Count(string(data), "aGk=") == 1
	})
}
