package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

// open is the questions the app holds, the shown one first.
func (r *newsRig) open() string {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	var out []string
	for _, q := range r.c.metaForApp().Questions {
		out = append(out, q.Text+" "+strings.Join(q.Replies, "/"))
	}
	return strings.Join(out, "; ")
}

func (r *newsRig) wantOpen(want string) {
	r.t.Helper()
	if got := r.open(); got != want {
		r.t.Fatalf("open: %q, not %q", got, want)
	}
}

func (r *newsRig) questionID(text string) string {
	r.t.Helper()
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, q := range r.c.meta.Questions {
		if strings.Contains(q.Text, text) {
			return q.ID
		}
	}
	r.t.Fatalf("%q isn't open", text)
	return ""
}

// event is news given to the agent, which answers them with this.
func (r *newsRig) event(id, says string) {
	r.t.Helper()
	r.c.mu.Lock()
	r.c.meta.Telling, r.c.meta.TellingID = []TaskNews{{What: newsDone, ID: "x", Title: "A"}}, "u-"+newsPrefix+id
	r.c.mu.Unlock()
	if st, resp := r.c.send(messageIn{Text: "**A**", ClientID: newsPrefix + id, From: "A task is done", note: "<hegemon-note>\n" + askAgain + "\n</hegemon-note>", byAgent: true, quiet: true}); st != 200 {
		r.t.Fatal(st, resp)
	}
	r.taken()
	r.says(says)
}

func (r *newsRig) taken() {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	r.c.markSent(len(r.c.queued))
	r.c.setStatus("thinking", "")
}

// noteFor is what the agent would be told with a message, and the quote over it; the message isn't sent.
func (r *newsRig) noteFor(in messageIn) (string, string) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	r.c.answersQuestion(&in)
	return in.note, in.re
}

const colour = "It's painted.\n\nWhich colour?\n\n- → Blue\n- → Red"

// The task itself: news come one after another, the agent says something else after each, and the question stays.
func TestQuestionStays(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.userAsks("paint it", "me")
	r.wantOpen("")
	r.says(colour)
	r.wantOpen("Which colour? Blue/Red")
	id := r.questionID("colour")

	r.event("1", "The task about the roof is done.")
	r.wantOpen("Which colour? Blue/Red")
	r.event("2", silentWord)
	r.event("3", "The cellar is done as well.")
	if r.wantOpen("Which colour? Blue/Red"); r.questionID("colour") != id {
		t.Fatal("the question was replaced")
	}
	r.event("4", "Done.\n\nWhich  colour?\n\n- → Blue\n- → Red") // it asked again all the same
	r.wantOpen("Which  colour? Blue/Red")
	r.event("5", "Done.\n\nWhich colour?\n\n- → Azure\n- → Red") // with other buttons: nothing changes under the finger
	r.wantOpen("Which  colour? Blue/Red")
	r.event("6", "And the fence?\n\n- → Paint it\n- → Leave it") // another question waits behind
	r.wantOpen("Which  colour? Blue/Red; And the fence? Paint it/Leave it")

	// What the agent is told of news now.
	note, _ := r.noteFor(messageIn{Text: "**B**", From: "Tasks", byAgent: true, quiet: true, note: "x " + askAgain})
	if strings.Contains(note, askAgain) || !strings.Contains(note, "q1: «Which colour?»") || !strings.Contains(note, "q2: «And the fence?»") || !strings.Contains(note, "don't ask them again") {
		t.Fatal(note)
	}

	// A button of the second, then of the first: only that one goes, and the agent learns which it was.
	fence := r.questionID("fence")
	r.event("7", "The gate is done.")
	if st, _ := r.c.send(messageIn{Text: "Leave it", ClientID: "tap", Answers: fence}); st != 200 {
		t.Fatal(st)
	}
	r.wantOpen("Which  colour? Blue/Red")
	r.c.mu.Lock()
	it := *r.c.find("u-tap")
	again, _ := r.c.sentAgain(&it)
	r.c.mu.Unlock()
	if it.Re != "And the fence?" || !strings.Contains(again.note, "«And the fence?»") {
		t.Fatalf("%q %q", it.Re, again.note)
	}
	if note, _ := r.noteFor(again); !strings.Contains(note, "And the fence") { // sent again by the next server: it answers nothing else
		t.Fatal(note)
	}
	r.wantOpen("Which  colour? Blue/Red")
	r.taken()
	r.says("Left as it is.")
	if note, re := r.noteFor(messageIn{Text: "Red", Answers: r.questionID("colour")}); re != "Which  colour?" || !strings.Contains(note, "«Which colour?»") {
		t.Fatal(note, re)
	}
	r.wantOpen("")
}

// The question is the last thing said: a tap needs no words about it, typed ones take it off too.
func TestQuestionAnswered(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	ask := func(n string) {
		r.userAsks("paint it", "me"+n)
		r.says(colour)
		r.wantOpen("Which colour? Blue/Red")
	}
	ask("1")
	if note, re := r.noteFor(messageIn{Text: "Blue", Answers: r.questionID("colour")}); note != "" || re != "" {
		t.Fatal(note, re)
	}
	r.wantOpen("")
	ask("2")
	if note, _ := r.noteFor(messageIn{Text: "Blue"}); note != "" { // an older app
		t.Fatal(note)
	}
	r.wantOpen("")
	ask("3")
	if note, re := r.noteFor(messageIn{Text: "Something else"}); re != "" || !strings.Contains(note, "«Which colour?»") || !strings.Contains(note, "ask it again") {
		t.Fatal(note, re)
	}
	r.wantOpen("")
	ask("4")
	if note, _ := r.noteFor(messageIn{Text: "How is the roof?"}); !strings.Contains(note, "«Which colour?»") || !strings.Contains(note, "hegemon task go q4") { // asking back answers nothing
		t.Fatal(note)
	}
	r.wantOpen("Which colour? Blue/Red")
	r.noteFor(messageIn{Text: "/compact"})
	r.noteFor(messageIn{Text: "x", From: "From HQ"})
	r.wantOpen("Which colour? Blue/Red")

	// Asked in the turn with the user: that one is first.
	r.event("1", "And the fence?\n\n- → Paint it\n- → Leave it")
	if st, _ := r.c.send(messageIn{Text: "a word", ClientID: "w", From: "From HQ"}); st != 200 {
		t.Fatal(st)
	}
	r.taken()
	r.says("Where to?\n\n- → Left\n- → Right")
	r.wantOpen("Where to? Left/Right; Which colour? Blue/Red; And the fence? Paint it/Leave it")
	// Typed over the second one: that is the one it's about.
	if note, _ := r.noteFor(messageIn{Text: "hm", Shown: r.questionID("colour")}); !strings.Contains(note, "«Which colour?»") || !strings.Contains(note, "stays there with its buttons") {
		t.Fatal(note)
	}
	r.wantOpen("Where to? Left/Right; Which colour? Blue/Red; And the fence? Paint it/Leave it") // other words stand between
	r.noteFor(messageIn{Text: "Blue", Answers: r.questionID("colour")})
	r.wantOpen("Where to? Left/Right; And the fence? Paint it/Leave it")
	r.c.mu.Lock()
	r.c.put(&Item{ID: "f", Kind: "fresh"})
	r.c.mu.Unlock()
	r.wantOpen("")
}

// Put away by the user, taken back by the agent, answered in the task it was about.
func TestQuestionGoes(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.userAsks("paint it", "me")
	r.says(colour)
	r.event("1", "And the fence?\n\n- → Paint it\n- → Leave it")
	id := r.questionID("colour")
	body, _ := json.Marshal(map[string]string{"id": id})
	if st, _ := dropQuestion(r.c.meta.ID, body); st != 200 {
		t.Fatal(st)
	}
	r.wantOpen("And the fence? Paint it/Leave it")
	note, _ := r.noteFor(messageIn{Text: "**B**", From: "Tasks", byAgent: true, quiet: true, note: "x " + askAgain})
	if !strings.Contains(note, "put away without an answer: «Which colour?»") {
		t.Fatal(note)
	}
	if note, _ = r.noteFor(messageIn{Text: "**B**", From: "Tasks", byAgent: true, note: "x"}); strings.Contains(note, "put away") {
		t.Fatal("told twice")
	}
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "unask", Key: "q9"}); err == nil || !strings.Contains(err.Error(), "q2") {
		t.Fatal(err)
	}
	if out, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "unask", Key: "q2"}); err == nil || !strings.Contains(err.Error(), "why") {
		t.Fatal(out, err)
	}
	r.wantOpen("And the fence? Paint it/Leave it")
	// Over some news it's asked first whether they settle that very question.
	r.c.mu.Lock()
	r.c.put(&Item{ID: "u-tn-roof", Kind: "user", From: "Tasks", Text: "The roof is done.", State: "sent", TS: time.Now()})
	r.c.mu.Unlock()
	if out, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "unask", Key: "q2", Text: "the roof is done"}); err == nil || !strings.Contains(err.Error(), "And the fence?") {
		t.Fatal(out, err)
	}
	r.wantOpen("And the fence? Paint it/Leave it")
	if out, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "unask", Key: "q2", Text: "the fence is gone"}); err != nil {
		t.Fatal(out, err)
	}
	r.c.mu.Lock()
	said := lastItem(r.c).Text
	r.c.mu.Unlock()
	if !strings.HasSuffix(said, "the fence is gone") {
		t.Fatal(said)
	}
	r.wantOpen("")
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "unask"}); err == nil {
		t.Fatal("there's none")
	}

	r.add("A")
	r.want("A|A|true")
	r.blocked("A", "Half is there.\n\nBlue or red?")
	r.userAsks("what's up?", "me2")
	r.says(r.keyOf("A") + " waits for you: which one?\n\n- → The blue one\n- → The red one")
	r.event("2", "The roof is done.")
	r.wantOpen(r.keyOf("A") + " waits for you: which one? The blue one/The red one")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "blue"})
	r.wantOpen("")
	if s := r.settled("which one"); s != r.keyOf("A") {
		t.Fatal(s)
	}
}

// A message that couldn't be sent has answered nothing.
func TestQuestionNotSent(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.userAsks("paint it", "me")
	r.says(colour)
	r.c.mu.Lock()
	r.c.meta.Engine = "opencode"
	r.c.mu.Unlock()
	t.Setenv("PATH", t.TempDir())
	if st, _ := r.c.send(messageIn{Text: "Blue", ClientID: "tap", Answers: r.questionID("colour")}); st == 200 {
		t.Skip("it was taken here")
	}
	r.wantOpen("Which colour? Blue/Red")
}

// Chats from before: the one that waits comes back, though news came after it; one the user has answered doesn't.
func TestQuestionsFromBefore(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.userAsks("paint it", "me")
	r.says(colour)
	r.event("1", "The roof is done.")
	before := func() {
		r.c.mu.Lock()
		r.c.meta.Questions, r.c.meta.Holds = nil, false
		r.c.mu.Unlock()
		backfillQuestions()
	}
	before()
	r.wantOpen("Which colour? Blue/Red")
	r.c.mu.Lock()
	r.c.meta.Questions = nil
	r.c.mu.Unlock()
	backfillQuestions() // once only
	r.wantOpen("")
	r.c.mu.Lock()
	r.c.find("u-me").TS = time.Now().Add(-5 * 24 * time.Hour)
	for it := range r.c.backward() {
		it.TS = it.TS.Add(-4 * 24 * time.Hour)
	}
	r.c.mu.Unlock()
	before()
	r.wantOpen("")
	r.userAsks("Blue", "me2")
	r.says("Fine.")
	before()
	r.wantOpen("")
}

func TestQuestionNotInRows(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.userAsks("paint it", "me")
	r.says(colour)
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if s := r.c.summary(); s.Questions != nil || s.Holds || !r.c.metaForApp().Holds {
		t.Fatal("the list has no use for them")
	}
	a := &Item{ID: "a", Re: "x"}
	if keepItem(a).same(&Item{ID: "a"}) || !slices.Contains(topicRoutes, "question") {
		t.Fatal("not saved")
	}
}
