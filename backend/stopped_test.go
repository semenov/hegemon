package main

import "testing"

// An agent that went away in the middle of an answer is said by "An agent needs you", whichever it is; a
// task's isn't, it goes on by itself.
func TestStoppedNotified(t *testing.T) {
	emptyState(t)
	var got []pushNote
	onNotify.Store(new(func(n pushNote) { got = append(got, n) }))
	t.Cleanup(func() { onNotify.Store(nil); patch(t, `{"push_answers":true,"push_waiting":true}`) })
	crash := map[string]func(*Chat){
		"Codex": func(c *Chat) {
			s := &cxServer{threads: map[string]*Chat{"t": c}}
			c.meta.Engine, c.cx.srv = engineCodex, s
			s.lost()
		},
		"OpenCode": func(c *Chat) {
			s := &ocServer{chats: map[string]*Chat{"s": c}}
			c.meta.Engine, c.oc.srv = engineOpenCode, s
			s.lost()
		},
		"Antigravity": func(c *Chat) {
			c.meta.Engine = engineAntigravity
			c.mu.Lock()
			c.agOver(agDied, false)
			c.mu.Unlock()
		},
	}
	for name, die := range crash {
		for _, on := range []bool{true, false} {
			patch(t, map[bool]string{true: `{"push_answers":false,"push_waiting":true}`, false: `{"push_answers":true,"push_waiting":false}`}[on])
			got = nil
			c := testChat(t, "stopped-"+name+map[bool]string{true: "-on", false: "-off"}[on])
			c.state.Status = "working"
			die(c)
			if !on && len(got) == 0 {
				continue
			}
			if !on || len(got) != 1 || got[0].Body != name+" stopped unexpectedly" || got[0].BodyRu != name+" неожиданно остановился" {
				t.Errorf("%s, on %v: %+v", name, on, got)
			}
		}
	}
	room := testChat(t, "stopped-room")
	room.meta.Of, room.meta.Task, got = "x", "hgm-1", nil
	if !room.isRoom() {
		t.Fatal("not a task's room")
	}
	if room.notifyStopped("a", "a"); len(got) > 0 {
		t.Error(got)
	}
}
