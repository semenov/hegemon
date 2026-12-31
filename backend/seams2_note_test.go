package main

import "testing"

// The chat, or the task, went over to another agent after the notification came: words the phone's user hasn't agreed to give it don't get there.
func TestSeam2NoteOtherAgent(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.c.mu.Lock()
	id := r.c.meta.ID
	r.c.todos = []Todo{{ID: "t1", Key: "hgm-aaaaaa", Text: "Fence", Model: "cx:gpt-6-luna"}}
	r.c.mu.Unlock()
	for _, x := range []struct {
		to     string
		agents []string
		want   string
	}{
		{"c/" + id, []string{"codex"}, "no_consent"},
		{"w/" + id + "/t1", []string{"claude"}, "no_consent"},
		{"c/" + id, []string{}, "no_consent"},
		{"c/" + id, []string{"claude"}, ""},
		{"c/" + id, nil, ""}, // an app from before
	} {
		m := map[string]any{"to": x.to, "client_id": newUUID(), "text": "Green"}
		if x.agents != nil {
			m["agents"] = x.agents
		}
		_, resp := answerFromNote(mustJSON(m))
		got := ""
		if e, ok := resp.(map[string]string); ok {
			got = e["code"]
		}
		if got != x.want {
			t.Errorf("%s %v: %v", x.to, x.agents, resp)
		}
	}
}
