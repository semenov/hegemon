package main

import (
	"fmt"
	"testing"
)

func (r *newsRig) own() bool {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.c.state.Own
}

// states is what the apps were told of the turn since: busy with something of the user's, or of its own.
func (r *newsRig) states(from int64) (out string) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, e := range r.c.ring {
		if e.Seq <= from || e.Op != "state" {
			continue
		}
		s := "user "
		if e.State.Own {
			s = "own "
		} else if e.State.Status == "idle" {
			s = "idle "
		}
		if len(out) < len(s) || out[len(out)-len(s):] != s {
			out += s
		}
	}
	return out
}

func TestOwnTurn(t *testing.T) {
	sent := func(in messageIn) func(r *newsRig) {
		return func(r *newsRig) {
			if st, resp := r.c.send(in); st != 200 {
				r.t.Fatal(st, resp)
			}
			r.taken()
		}
	}
	for name, k := range map[string]struct {
		begin func(r *newsRig)
		want  string
	}{
		"background":      {(*newsRig).bgEnds, "own idle "},
		"another project": {sent(messageIn{Text: "**A**", ClientID: replyItem + "x-0", From: "Done in two", byAgent: true}), "own idle "},
		"restart":         {sent(messageIn{Text: "Go on.", From: fromRestart}), "own idle "},
		"sign-in":         {sent(messageIn{Text: "Go on.", From: fromSignIn}), "user idle "},
		"switch":          {sent(messageIn{Text: "Go on.", From: fromSwitch}), "user idle "},
		"the user":        {sent(messageIn{Text: "hi", ClientID: "me"}), "user idle "},
	} {
		for _, words := range []string{"SILENT", "Something came of it."} {
			r := newNewsRig(t)
			from := r.seq()
			k.begin(r)
			r.says(words)
			if got := r.states(from); got != k.want {
				t.Errorf("%s, %s: %q, want %q", name, words, got, k.want)
			}
		}
	}
}

// Cut off in the middle of the user's own matter, it's still theirs after the restart.
func TestOwnTurnCut(t *testing.T) {
	r := newNewsRig(t)
	r.c.mu.Lock()
	r.c.put(&Item{ID: "u-2", Kind: "user", Text: "build it", State: "sent"})
	r.c.put(&Item{ID: "x-2", Kind: "text", Text: "Building.", State: "done"})
	r.c.mu.Unlock()
	r.c.send(messageIn{Text: "Go on.", From: fromRestart})
	if r.taken(); r.own() {
		t.Fatal("the user waits for it")
	}
}

// The user writes while the agent looks at the news: from there on it's their turn, also the one after it.
func TestOwnTurnUserWrites(t *testing.T) {
	for _, words := range []string{"SILENT", "The count is over."} {
		t.Run(words, func(t *testing.T) { userWrites(t, words) })
	}
}

func userWrites(t *testing.T, words string) {
	r := newNewsRig(t)
	r.bgEnds()
	r.lineIn(r.c, `{"type":"system","subtype":"status","status":"requesting"}`)
	if !r.own() {
		t.Fatal("not its own")
	}
	from := r.seq()
	r.c.send(messageIn{Text: "and now?", ClientID: "me"})
	if r.own() {
		t.Fatal("the user has written")
	}
	line := func(l string) { r.c.handleLine(r.c.proc, []byte(l)) } // the message still waits: lineIn would take it
	line(`{"type":"stream_event","event":{"type":"message_start","message":{"id":"m1"}}}`)
	line(`{"type":"stream_event","event":{"type":"content_block_start","index":0,"content_block":{"type":"text"}}}`)
	line(fmt.Sprintf(`{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}}`, words))
	line(`{"type":"stream_event","event":{"type":"content_block_stop","index":0}}`)
	line(turnDone)
	r.taken()
	r.c.mu.Lock()
	r.c.startTurnIfIdle()
	r.c.emitState()
	r.c.mu.Unlock()
	if got := r.states(from); got != "user " {
		t.Fatalf("%q", got)
	}
	r.says("All well.")
	if r.own() {
		t.Fatal("it's over")
	}
}

func TestOwnTurnRoom(t *testing.T) {
	r := newNewsRig(t)
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	r.c.meta.Of = "x"
	if r.c.isRoom() && r.c.ownTurn() {
		t.Fatal("a task's session is at its work")
	}
}
