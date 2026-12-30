package main

import (
	"encoding/json"
	"testing"
)

// What a switch has to be explained for only once: marked by the user's own switches, kept over a restart, and known of
// chats that switched before it was kept.
func TestSwitchedOnce(t *testing.T) {
	r := newAutoRig(t)
	reset := func() { switchedMu.Lock(); switchedNow = nil; switchedMu.Unlock() }
	addSwitched(Switched{})
	reset()
	r.add("a", "b") // b waits its turn
	is := func(what string, want Switched) {
		t.Helper()
		if s := switched(); s != want {
			t.Errorf("%s: %+v", what, s)
		}
		reset() // a restart
		if s := switched(); s != want {
			t.Errorf("%s, after a restart: %+v", what, s)
		}
	}
	editTodo(r.c.meta.ID, mustJSON(map[string]string{"id": "b", "model": "ag:gemini-helium-medium"}))
	is("an agent named a task's model", Switched{})
	r.call("PATCH", "todos", map[string]any{"id": "b", "model": "ag:gemini-helium-medium"})
	is("the user did", Switched{Google: true})
	patch := func(model string) {
		if st, resp := callAPI(rpcRequest{Method: "PATCH", Path: "/api/chats/" + r.c.meta.ID, Body: json.RawMessage(mustJSON(map[string]any{"model": model, "go_on": true}))}); st != 200 {
			t.Fatal(st, resp)
		}
	}
	patch("sonnet")
	is("the same agent", Switched{Google: true})
	patch("go:deepseek-v4.1-flash")
	is("another agent", Switched{Before: true, Google: true})
	patch("or:deepseek/deepseek-v4.1-flash")
	is("a paid model of the same agent", Switched{true, true, true})
}

func TestSwitchedBefore(t *testing.T) {
	emptyState(t)
	r := newAutoRig(t)
	r.c.mu.Lock()
	r.c.meta.Left = map[string]leftSession{agentID(engineAntigravity): {Session: "x"}}
	r.c.mu.Unlock()
	backfillSwitched()
	if s := switched(); s != (Switched{Before: true, Google: true}) {
		t.Errorf("%+v", s)
	}
}
