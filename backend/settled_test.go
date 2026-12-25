package main

import (
	"strings"
	"testing"
	"time"
)

func (r *newsRig) hold() { // the news are only noted, but for those that can't wait
	r.c.mu.Lock()
	r.c.newsNext = time.Now().Add(time.Hour)
	r.c.mu.Unlock()
}

func (r *newsRig) settled(text string) string {
	r.t.Helper()
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for it := range r.c.backward() {
		if it.Kind == "text" && strings.Contains(it.Text, text) {
			return it.Settled
		}
	}
	r.t.Fatalf("no %q", text)
	return ""
}

func (r *newsRig) blocked(id, text string) {
	r.t.Helper()
	r.report("blocked", text)
	waitFor(r.t, "it needs the user", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return r.c.todos[r.c.todoAt(id)].Skipped != ""
	})
}

func (r *newsRig) keyOf(id string) string {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.c.todos[r.c.todoAt(id)].Key
}

func (r *newsRig) userAsks(text, id string) {
	r.c.send(messageIn{Text: text, ClientID: id})
	r.c.mu.Lock()
	r.c.markSent(len(r.c.queued))
	r.c.setStatus("thinking", "") // it has started
	r.c.mu.Unlock()
}

// The chat asks about a task, and the user answers in the task.
func TestSettledAfter(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.add("A", "B")
	r.want("A|A,B|true")
	r.blocked("A", "Half is there.\n\nBlue or red?")
	r.userAsks("what's up?", "me")
	r.says("I've put " + r.keyOf("B") + " after it. " + r.keyOf("A") + " waits for you: which colour?\n\n- → The blue one\n- → The red one")
	if s := r.settled("which colour"); s != "" {
		t.Fatal(s)
	}
	from := r.seq()
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "blue"})
	if s := r.settled("which colour"); s != r.keyOf("A") || !strings.Contains(r.seen(from), "text:I've put") {
		t.Fatal(s, r.seen(from))
	}
	r.c.mu.Lock()
	marked := *r.c.lastAnswerItem()
	marked.Settled = ""
	if keepItem(r.c.lastAnswerItem()).same(&marked) {
		t.Fatal("the mark wouldn't be saved")
	}
	_, _, note := wordsOf(r.c.meta.News)
	asks := r.c.asksUser()
	r.c.mu.Unlock()
	if !strings.Contains(note, settledWord) || asks {
		t.Fatal(asks, note)
	}
}

// They answer while the question is being written: told in the middle, and if it's asked all the same, it's marked.
func TestSettledMeanwhile(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.add("A")
	r.want("A|A|true")
	r.blocked("A", "Blue or red?")
	r.userAsks("what's up?", "me")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "blue"})
	it := r.told()
	if !it.Veiled || it.From != "You answered in a task" {
		t.Fatalf("%+v", it)
	}
	r.got("Go on with what you're doing")
	r.got("Their words: blue")
	r.c.mu.Lock()
	left := len(r.c.meta.News)
	r.c.mu.Unlock()
	if left == 0 {
		t.Fatal("the others should wait for the turn's end")
	}

	// The turn ends before the agent takes the news: the user hears of the answer, and the turn after it is silent.
	before := r.pushed()
	line := func(s string) { // lineIn would take the news first
		r.c.mu.Lock()
		p := r.c.proc
		r.c.mu.Unlock()
		r.c.handleLine(p, []byte(s))
	}
	line(`{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":` + string(mustJSON(r.keyOf("A")+" waits for you: which colour?\n\n- → The blue one\n- → The red one")) + `}]}}`)
	line(turnDone)
	if s := r.settled("which colour"); s != r.keyOf("A") {
		t.Fatalf("%q", s)
	}
	if p := strings.TrimPrefix(r.pushed(), before); !strings.Contains(p, "which colour") {
		t.Fatalf("%q", p)
	}
	r.c.mu.Lock()
	x := lastItem(r.c)
	r.c.mu.Unlock()
	if x.ID != it.ID {
		t.Fatalf("the news should come after the turn: %+v", x)
	}
	r.c.mu.Lock()
	r.c.markSent(1)
	r.c.mu.Unlock()
	before = r.pushed()
	from := r.seq()
	r.says("SILENT")
	if r.pushed() != before || strings.Contains(r.seen(from), "text") || r.settled("which colour") == "" {
		t.Fatal(r.pushed(), r.seen(from))
	}
}

// Taken in the middle: the answer is the user's as always, and nothing of the news is seen.
func TestMidNews(t *testing.T) {
	for _, answer := range []string{"All is well.", "All is well.\n\nSILENT"} {
		t.Run("", func(t *testing.T) {
			r := newNewsRig(t)
			r.hold()
			r.add("A")
			r.want("A|A|true")
			r.blocked("A", "Blue or red?")
			r.userAsks("what's up?", "me")
			r.call("POST", "answertodo", map[string]any{"id": "A", "text": "blue"})
			r.told()
			r.c.mu.Lock()
			r.c.markSent(1)
			r.c.mu.Unlock()
			before := r.pushed()
			r.says(answer)
			if x := lastOf(r.c, "text"); x.Text != "All is well." || x.Settled != "" {
				t.Fatalf("%+v", x)
			}
			if p := strings.TrimPrefix(r.pushed(), before); !strings.Contains(p, "All is well.") {
				t.Fatalf("%q", p)
			}
			r.c.mu.Lock()
			if len(r.c.meta.Telling) > 0 || len(shownItems(r.c.items)) != len(r.c.items) || lastItem(r.c).State == "quiet" {
				t.Fatal("something of the news is left")
			}
			r.c.mu.Unlock()
		})
	}
}

// The answer was finished when they came, and they were taken in its turn.
func TestMidNewsLate(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.add("A")
	r.want("A|A|true")
	r.blocked("A", "Blue or red?")
	r.userAsks("what's up?", "me")
	r.lineIn(r.c, `{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"All is well."}]}}`)
	r.c.mu.Lock()
	r.c.setStatus("thinking", "")
	r.c.mu.Unlock()
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "blue"})
	r.told()
	r.c.mu.Lock()
	r.c.markSent(1)
	r.c.mu.Unlock()
	r.lineIn(r.c, turnDone)
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if lastItem(r.c).State == "quiet" || !strings.Contains(r.c.lastAnswer(), "All is well.") {
		t.Fatalf("%+v", lastItem(r.c))
	}
}

func lastItem(c *Chat) Item { return *c.items[len(c.items)-1] }

// Not sure: the buttons stay.
func TestSettledNot(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.add("A", "B")
	r.want("A|A,B|true")
	r.blocked("A", "Blue or red?")
	a, b := r.keyOf("A"), r.keyOf("B")
	yes := "\n\n- → Yes\n- → No"
	ask := func(text string) string {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		q := answeredTask{id: "A", key: a, title: "Choose the colour", at: 2, replies: []string{"Yes", "No"}}
		if r.c.asksAbout(text, q, 1) {
			return a
		}
		return ""
	}
	for text, want := range map[string]string{
		a + " waits: blue?" + yes:                          a,
		b + " is next. " + a + " waits: blue?" + yes:       a,
		a + " waits. Shall I start " + b + "?" + yes:       "",
		a + " waits: blue?":                                "", // no buttons
		"Shall I start the release?" + yes:                 "", // a yes and a no fit anything
		"\"Choose the colour\" waits for you: blue?" + yes: a,
	} {
		if s := ask(text); s != want {
			t.Errorf("%q: %q", text, s)
		}
	}
	if !sameReplies([]string{"Take the blue one", "Take the red one"}, []string{"take the red one.", "Take the blue one"}) {
		t.Error("the same answers")
	}
	// Two tasks wait: which one is it?
	r.c.mu.Lock()
	r.c.todos[r.c.todoAt("B")].Skipped = "And this?"
	r.c.mu.Unlock()
	if s := ask(b + " waits, and " + a + " too: blue?" + yes); s != "" {
		t.Error(s)
	}
	r.c.mu.Lock()
	r.c.todos[r.c.todoAt("B")].Skipped = ""
	r.c.mu.Unlock()

	// The user has written since, so it's no longer open; and an answer through the chat closes nothing here.
	r.userAsks("what's up?", "me")
	r.says(a + " waits: which colour?" + yes)
	r.c.mu.Lock()
	r.c.tellAnswer(r.c.todos[r.c.todoAt("A")], messageIn{inChat: true}, "blue", nil)
	r.c.mu.Unlock()
	if s := r.settled("which colour"); s != "" {
		t.Fatal(s)
	}
	r.userAsks("wait", "me2")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "blue"})
	if s := r.settled("which colour"); s != "" {
		t.Fatal(s)
	}
}
