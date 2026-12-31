package main

import (
	"testing"
	"time"
)

func askingTask(at int64, perm bool) Todo {
	t := Todo{ID: "t1", Key: "hgm-aaaaaa", Text: "Fence", Skipped: "Shall I also paint the gate?",
		Events: []TaskEvent{{At: at, Kind: evAsked, Text: "Shall I also paint the gate?"}}}
	if perm {
		t.Skipped = "May I delete the production database?"
		t.Events = append(t.Events, TaskEvent{At: at + 5000, Kind: evAsked, Text: t.Skipped})
		t.Permits = []Permit{{Agent: "Claude", State: permitOpen, Tool: "Bash", Input: mustJSON(map[string]string{"command": "dropdb production"})}}
	}
	return t
}

// Words written under an older question arrive when the task asks whether a step may run.
func TestNoteLateYes(t *testing.T) {
	for _, way := range []string{"t", "w"} {
		t.Run(way, func(t *testing.T) {
			r := newNewsRig(t)
			r.hold()
			id := r.c.meta.ID
			at := time.Now().UnixMilli() - 60000
			old := askingTask(at, false)
			to := old.entry(id)
			if way == "w" {
				to = answerTo("w", id, "t1")
			}
			r.c.mu.Lock()
			now := askingTask(at, true)
			r.c.todos = append(r.c.todos, now)
			t.Logf("written to %s, open now %s", to, now.entry(id))
			r.c.mu.Unlock()
			st, resp := answerFromNote(mustJSON(map[string]any{"to": to, "client_id": "late-" + way, "text": "Да"}))
			r.c.mu.Lock()
			defer r.c.mu.Unlock()
			x := r.c.anyTask("t1")
			t.Logf("%d %v: %+v answer %q", st, resp, x.Permits, x.Answer)
			if len(x.Permits) > 0 && x.Permits[0].State == permitAllowed {
				t.Error("a yes to another question allowed the step")
			}
		})
	}
}

// "Go on" for a stop that is over, when the list has stopped anew for the same reason.
func TestNoteOldGoOn(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	id := r.c.meta.ID
	stop := func() string {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		r.c.autoStop("main is broken")
		for _, e := range r.c.entries() {
			if e.Kind == "stopped" {
				return e.ID
			}
		}
		return ""
	}
	first := stop()
	if st, resp := switchAuto(id, mustJSON(map[string]bool{"on": true})); st != 200 {
		t.Fatal(st, resp)
	}
	time.Sleep(5 * time.Millisecond)
	second := stop()
	t.Log(first, second)
	st, resp := answerFromNote(mustJSON(map[string]any{"to": first, "client_id": "go1", "allow": true}))
	t.Log(st, resp)
	if first == "" || st == 200 {
		t.Error("the old Go on started the list stopped anew")
	}
}
