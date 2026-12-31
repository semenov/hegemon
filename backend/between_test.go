package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// A task's question to a chat and the answer are no news for the user: the chat stays read, where it was in the list, with
// the line it had. What's for them in the same turn is told of as always.
func TestAskIsNotForUser(t *testing.T) {
	r := newLinkRig(t)
	h := r.home
	says := func(text string) { answers(h, r.autoRig, text) }
	look := func() Summary { h.mu.Lock(); defer h.mu.Unlock(); return h.summary() }
	h.send(messageIn{Text: "how is it?", ClientID: "one"})
	says("Fine. Shall I publish it?\n\n- → Yes\n- → No")
	waitFor(t, "idle", func() bool { return look().Status == "idle" })
	markRead(h.meta.ID)
	pushed, was := r.pushed(), look()

	r.addTo(r.site, "S")
	s := r.room(r.site, "S")
	ask := func(text string) {
		t.Helper()
		r.must(s, localRequest{To: "ask", Key: "two", Text: text})
		waitFor(t, "the chat is asked", func() bool { return r.lastIn(h).Text == text })
	}
	same := func(when string) {
		t.Helper()
		if now := look(); now.Unread || now.Preview != was.Preview || !now.Updated.Equal(was.Updated) || r.pushed() != pushed {
			t.Fatalf("%s: unread %v, %q, %v (was %v), pushed %q", when, now.Unread, now.Preview, now.Updated, was.Updated, r.pushed())
		}
	}
	ask("Is the domain in use?")
	same("asked")
	says("It is, by the relay.")
	waitFor(t, "the answer", func() bool { return r.lastIn(s).Text == "It is, by the relay." })
	same("answered")
	if it := lastOf(h, "turn"); it.About != "u-"+askItem+strings.TrimPrefix(r.lastIn(h).ID, "u-"+askItem) {
		t.Fatalf("%+v", it)
	}

	// Its answer asks the user something, too.
	r.lineIn(s, turnDone)
	ask("Who pays?")
	says("The user does.\n\nWhich card?\n\n- → The first\n- → The second")
	waitFor(t, "it's for the user", func() bool { return look().Unread && r.pushed() != pushed })
	if now := look(); !strings.Contains(now.Preview, "Which card?") || !now.Updated.After(was.Updated) {
		t.Fatalf("%+v", now)
	}
	markRead(h.meta.ID)
	pushed = r.pushed()

	// The user writes meanwhile: the answer is for them.
	r.lineIn(s, turnDone)
	ask("And when?")
	h.send(messageIn{Text: "what's up?", ClientID: "two"})
	time.Sleep(5 * time.Millisecond) // read and answered in the same one, it would count as read
	says("Tomorrow.")
	waitFor(t, "it's for the user", func() bool { return look().Unread && r.pushed() != pushed })
	if now := look(); now.Preview != "Tomorrow." {
		t.Fatalf("%+v", now)
	}
}

// Asked by a task, the chat has only the silent word: the user sees nothing, and the task isn't left waiting.
func TestAskSilent(t *testing.T) {
	r := newLinkRig(t)
	h := r.home
	r.addTo(r.site, "S")
	s := r.room(r.site, "S")
	r.must(s, localRequest{To: "ask", Key: "two", Text: "Anything against it?"})
	waitFor(t, "the chat is asked", func() bool { return r.lastIn(h).Text == "Anything against it?" })
	pushed := r.pushed()
	answers(h, r.autoRig, silentWord)
	waitFor(t, "the answer", func() bool { return r.lastIn(s).Text == nothingToAdd })
	h.mu.Lock()
	defer h.mu.Unlock()
	if strings.Contains(string(h.snapshot()), silentWord) || h.summary().Unread || r.pushed() != pushed {
		t.Fatal(string(h.snapshot()), r.pushed())
	}
}

func TestExchanges(t *testing.T) {
	ask := &Item{ID: "u-" + askItem + "1", Kind: "user", From: askedFrom + "hgm-aaaaaa of one", State: "sent"}
	it := func(id, kind, text, state string) *Item { return &Item{ID: id, Kind: kind, Text: text, State: state} }
	turn := func(about, err string) *Item { return &Item{ID: "end", Kind: "turn", About: about, Error: err} }
	about := ask.ID
	for name, x := range map[string]struct {
		items []*Item
		in    string
	}{
		"old":               {[]*Item{it("t0", "text", "x", "done"), ask, it("h", "thinking", "", ""), it("c", "tool", "", ""), it("t", "text", "x", "done"), turn("", ""), it("t2", "text", "x", "")}, "c end h t"},
		"under way":         {[]*Item{ask, it("t", "text", "x", "streaming")}, "t"},
		"the user's, later": {[]*Item{ask, it("t", "text", "x", ""), it("me", "user", "x", "sent"), it("t2", "text", "x", ""), turn("", "")}, "t"},
		"still queued":      {[]*Item{ask, it("me", "user", "x", "queued"), it("t", "text", "x", "")}, "t"},
		"taken after it":    {[]*Item{ask, it("me", "user", "x", "sent"), it("t", "text", "x", ""), turn(about, ""), it("t2", "text", "x", "")}, "end t"},
		"failed":            {[]*Item{ask, it("t", "text", "x", ""), turn(about, "limit")}, "t"},
		"a card":            {[]*Item{ask, it("a", "ask", "", "pending"), it("k", "task", "", ""), it("n", "notice", "x", ""), it("t", "text", "x", ""), turn(about, "")}, "end t"},
		"restarted":         {[]*Item{ask, {ID: "go", Kind: "user", From: fromRestart, State: "sent"}, it("t", "text", "x", ""), turn(about, "")}, "end go t"},
		"asks the user":     {[]*Item{ask, it("t", "text", "x\n\n- → Yes\n- → No", ""), turn(about, "")}, ""},
		"moved work":        {[]*Item{{ID: ask.ID, Kind: "user", From: "Moved from one", State: "sent"}, it("t", "text", "x", ""), turn("", "")}, "-"},
	} {
		var got []string
		for id := range exchanges(x.items) {
			if id != about {
				got = append(got, id)
			}
		}
		slices.Sort(got)
		if want := strings.TrimPrefix(x.in, "-"); strings.Join(got, " ") != want || (exchanges(x.items)[about] == "") != (x.in == "-") {
			t.Errorf("%s: %v, want %q", name, got, want)
		}
	}
}

// The user answers in a task what the chat had asked before a task's question came in between.
func TestSettledBehindAsk(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.add("A", "B")
	r.want("A|A,B|true")
	r.blocked("A", "Half is there.\n\nBlue or red?")
	r.userAsks("what's up?", "me")
	r.says(r.keyOf("A") + " waits for you: which colour?\n\n- → The blue one\n- → The red one")
	r.c.mu.Lock()
	r.c.put(&Item{ID: "u-" + askItem + "x", Kind: "user", Text: "free?", From: askedFrom + "hgm-aaaaaa of one", State: "sent", TS: time.Now()})
	r.c.put(&Item{ID: "ans", Kind: "text", Text: "Yes, it is.", State: "done"})
	r.c.put(&Item{ID: "end", Kind: "turn"})
	r.c.mu.Unlock()
	answerTask(r.c.meta.ID, "A", messageIn{Text: "The blue one"})
	if got := r.settled("which colour?"); got != strings.ToLower(r.keyOf("A")) {
		t.Fatalf("%q", got)
	}
}
