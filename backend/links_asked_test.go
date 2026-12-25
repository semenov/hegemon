package main

import (
	"strings"
	"testing"
	"time"
)

// asked: S of one has H done in two and waits; X and Y take one's places. H's session.
func (r *linkRig) asked(alone bool) (h *Chat) {
	r.t.Helper()
	r.addTo(r.site, "S")
	s := r.room(r.site, "S")
	r.site.mu.Lock()
	r.site.todos[r.site.todoAt("S")].Alone = alone
	r.site.mu.Unlock()
	r.must(s, localRequest{To: "need", Key: "two", Title: "H", Text: "x"})
	h = r.room(r.home, "H")
	r.addTo(r.site, "X")
	r.addTo(r.site, "Y")
	r.ends(s, localRequest{To: "wait"})
	waitFor(r.t, "S waits, X has its place", func() bool { return r.task(r.site, "S").Parked && r.task(r.site, "X").Running })
	return h
}

// question: S is at H's question, out of turn.
func (r *linkRig) question(words string) *Chat {
	r.t.Helper()
	s := getChat(r.task(r.site, "S").Room)
	waitFor(r.t, "S has the question", func() bool {
		it := r.lastIn(s)
		s.mu.Lock()
		defer s.mu.Unlock()
		return strings.HasPrefix(it.ID, "u-"+quickItem) && strings.Contains(it.Text, words) && s.busy()
	})
	return s
}

func (r *linkRig) key(c *Chat, id string) string { return r.task(c, id).Key }

// The case of Dec 25: the one that's asked goes alone, others have the places. It answers all the same, and waits on.
func TestAskedAnswersOutOfTurn(t *testing.T) {
	r := newLinkRig(t)
	h := r.asked(true)
	r.ends(h, localRequest{To: "blocked", Text: "May I publish it?"})
	s := r.question("May I publish it?")
	if canGuard() && !s.meta.ReadOnly {
		t.Error("it can write to the project meanwhile")
	}
	r.got("you are only asked")
	if x := r.task(r.site, "S"); x.Running || !x.Parked || !r.task(r.site, "X").Running {
		t.Fatalf("%+v", x)
	}
	waitFor(t, "both pages say so", func() bool {
		stepLinks()
		a, b := r.task(r.site, "S").forApp().Awaits, r.task(r.home, "H").forApp().Next
		return len(a) == 1 && a[0].Asks == "May I publish it?" && len(b) == 1 && b[0].Now == "answering"
	})
	for _, how := range []string{"done", "step", "merge", "need", "wait"} {
		if err := r.says(s, localRequest{To: how, Key: "two", Title: "x", Text: "x"}); err == nil {
			t.Error(how, "was taken")
		}
	}
	r.ends(s, localRequest{To: "answer", Key: r.key(r.home, "H"), Text: "yes, publish"})
	if it := r.lastIn(r.room(r.home, "H")); !strings.Contains(it.Text, "yes, publish") {
		t.Fatalf("%+v", it)
	}
	waitFor(t, "it's over", func() bool { return r.task(r.site, "S").Answering == nil })
	stepLinks()
	if x := r.task(r.site, "S"); !x.Parked || x.Running || x.Go || x.Tries != 1 || x.Runs[len(x.Runs)-1].How != "waiting" {
		t.Fatalf("%+v", x)
	}
	// The result brings it back: before Y, which hasn't begun and which the user has started by hand.
	r.site.mu.Lock()
	r.site.todos[r.site.todoAt("Y")].Go = true
	r.site.mu.Unlock()
	r.ends(r.room(r.home, "H"), localRequest{To: "done", Text: "published"})
	waitFor(t, "S is next", func() bool { return r.task(r.site, "S").Go })
	r.ends(r.room(r.site, "X"), localRequest{To: "done", Text: "x"})
	if it := r.lastIn(r.room(r.site, "S")); !strings.Contains(it.Text, "published") || strings.Contains(it.Text, "May I") {
		t.Fatalf("%+v", it)
	}
	if r.task(r.site, "Y").Running {
		t.Fatal("Y went first")
	}
}

// It has to work for the answer: in its turn, with the question again.
func TestAskedHasToWork(t *testing.T) {
	r := newLinkRig(t)
	r.ends(r.asked(false), localRequest{To: "blocked", Text: "Which port?"})
	r.ends(r.question("Which port?"), localRequest{To: "go"})
	waitFor(t, "it's in the queue", func() bool { x := r.task(r.site, "S"); return x.Go && !x.Parked && x.Answering == nil })
	time.Sleep(30 * time.Millisecond)
	if s := r.task(r.site, "S"); s.Running || s.Answering != nil {
		t.Fatalf("%+v", s)
	}
	r.site.mu.Lock()
	stands := r.site.stands(r.site.todos[r.site.todoAt("S")])
	copies := r.site.auto().copies()
	r.site.mu.Unlock()
	if stands != "place" {
		t.Errorf("stands %q (copies: %v)", stands, copies)
	}
	r.ends(r.room(r.site, "X"), localRequest{To: "done", Text: "x"})
	s := r.room(r.site, "S")
	if it := r.lastIn(s); !strings.Contains(it.Text, "Which port?") {
		t.Fatalf("%+v", it)
	}
	r.must(s, localRequest{To: "answer", Key: r.key(r.home, "H"), Text: "80"})
}

// It says nothing: the question isn't lost, or the two would wait for each other for good.
func TestAskedSaysNothing(t *testing.T) {
	r := newLinkRig(t)
	r.ends(r.asked(false), localRequest{To: "blocked", Text: "Which port?"})
	r.lineIn(r.question("Which port?"), turnDone)
	waitFor(t, "it's in the queue", func() bool { x := r.task(r.site, "S"); return x.Go && x.Answering == nil })
	r.ends(r.room(r.site, "X"), localRequest{To: "done", Text: "x"})
	if it := r.lastIn(r.room(r.site, "S")); !strings.Contains(it.Text, "Which port?") {
		t.Fatalf("%+v", it)
	}
}

// Only the user can tell: they're asked at once. And one that waits for them can answer too.
func TestAskedAsksTheUser(t *testing.T) {
	r := newLinkRig(t)
	r.ends(r.asked(false), localRequest{To: "blocked", Text: "May I pay?"})
	s := r.question("May I pay?")
	r.ends(s, localRequest{To: "blocked", Text: "It costs 5 dollars.\n\nMay they pay?\n\n- → Yes"})
	waitFor(t, "the user is asked", func() bool { return strings.Contains(r.task(r.site, "S").Skipped, "May they pay?") })
	if r.pushed() != "one needs you" {
		t.Fatal(r.pushed())
	}
	stepLinks()
	if x := r.task(r.site, "S"); x.Answering != nil {
		t.Fatal("asked again")
	}
	answerTask(r.site.meta.ID, "S", messageIn{Text: "Yes"})
	r.ends(r.room(r.site, "X"), localRequest{To: "done", Text: "x"})
	s = r.room(r.site, "S")
	r.must(s, localRequest{To: "answer", Key: r.key(r.home, "H"), Text: "yes, pay"})
	h := r.room(r.home, "H")
	r.ends(s, localRequest{To: "blocked", Text: "Blue or red?"})
	waitFor(t, "S asks", func() bool { return r.task(r.site, "S").Skipped == "Blue or red?" })
	r.ends(h, localRequest{To: "blocked", Text: "By card?"})
	s = r.question("By card?")
	if err := r.says(s, localRequest{To: "go"}); err == nil {
		t.Fatal("it went on without the user")
	}
	r.ends(s, localRequest{To: "answer", Key: r.key(r.home, "H"), Text: "by card"})
	r.room(r.home, "H")
	waitFor(t, "it's over", func() bool { return r.task(r.site, "S").Answering == nil })
	if x := r.task(r.site, "S"); x.Skipped != "Blue or red?" {
		t.Fatalf("%+v", x)
	}
}

// The server stops in the middle: it's asked again, and an answer given by then holds.
func TestAskedRestart(t *testing.T) {
	r := newLinkRig(t)
	r.ends(r.asked(false), localRequest{To: "blocked", Text: "Which port?"})
	s := r.question("Which port?")
	first := r.lastIn(s).ID
	r.lineOff(s)
	resumeAnswering()
	stepLinks()
	waitFor(t, "asked again", func() bool { id := r.lastIn(s).ID; return id != first && strings.HasPrefix(id, "u-"+quickItem) })
	s = r.question("Which port?")
	r.must(s, localRequest{To: "answer", Key: r.key(r.home, "H"), Text: "80"})
	r.lineOff(s)
	resumeAnswering()
	stepLinks()
	r.room(r.home, "H")
	if x := r.task(r.site, "S"); !x.Parked || x.Answering != nil {
		t.Fatalf("%+v", x)
	}
}

// lineOff: the session is gone with the server, and nothing was said of its turn.
func (r *linkRig) lineOff(room *Chat) {
	room.mu.Lock()
	p := room.proc
	room.proc = nil
	room.state.Status = "idle"
	room.mu.Unlock()
	if p != nil {
		p.stop()
	}
}

// Two matters that cross, one place in each project: each waits for the other project, and asks. All of it ends.
func TestAskedCross(t *testing.T) {
	r := newLinkRig(t)
	r.addTo(r.site, "S")
	r.addTo(r.home, "K")
	s, k := r.room(r.site, "S"), r.room(r.home, "K")
	r.must(s, localRequest{To: "need", Key: "two", Title: "S2", Text: "x"})
	r.must(k, localRequest{To: "need", Key: "one", Title: "K2", Text: "x"})
	r.addTo(r.site, "X")
	r.addTo(r.home, "Z")
	r.ends(s, localRequest{To: "wait"})
	r.ends(k, localRequest{To: "wait"})
	// What another project waits for goes before those that haven't begun.
	s2, k2 := r.room(r.home, "S2"), r.room(r.site, "K2")
	r.ends(s2, localRequest{To: "blocked", Text: "Port?"})
	r.ends(k2, localRequest{To: "blocked", Text: "Name?"})
	r.room(r.site, "X") // the places are taken again
	r.room(r.home, "Z")
	for _, x := range []struct {
		c   *Chat
		id  string
		to  *Chat
		sub string
	}{{r.site, "S", r.home, "S2"}, {r.home, "K", r.site, "K2"}} {
		waitFor(t, x.id+" is asked", func() bool {
			a := r.task(x.c, x.id).Answering
			return a != nil && a.Item != "" && r.lastIn(getChat(r.task(x.c, x.id).Room)).ID == a.Item
		})
		r.ends(getChat(r.task(x.c, x.id).Room), localRequest{To: "answer", Key: r.key(x.to, x.sub), Text: "this"})
	}
	r.ends(r.room(r.site, "X"), localRequest{To: "done", Text: "x"})
	r.ends(r.room(r.home, "Z"), localRequest{To: "done", Text: "x"})
	r.ends(r.room(r.home, "S2"), localRequest{To: "done", Text: "x"})
	r.ends(r.room(r.site, "K2"), localRequest{To: "done", Text: "x"})
	r.ends(r.room(r.site, "S"), localRequest{To: "done", Text: "x"})
	r.ends(r.room(r.home, "K"), localRequest{To: "done", Text: "x"})
	waitFor(t, "all done", func() bool { return r.task(r.site, "S").Done > 0 && r.task(r.home, "K").Done > 0 })
}

// News woke whichever task stood where the waiting one had been: the list was put in order under its hand.
func TestWakesTheRightOne(t *testing.T) {
	r := newLinkRig(t)
	for _, q := range []string{"Q", "P"} {
		r.addTo(r.site, q)
		r.ends(r.room(r.site, q), localRequest{To: "blocked", Text: "Which?"})
		waitFor(t, q+" asks", func() bool { return r.task(r.site, q).Skipped != "" })
	}
	h := r.asked(false)
	r.ends(h, localRequest{To: "done", Text: "it's there"})
	waitFor(t, "S is next", func() bool { return r.task(r.site, "S").Go })
	if q := r.task(r.site, "Q"); q.Skipped != "Which?" || q.Go || r.task(r.site, "Y").Go {
		t.Fatalf("another one was woken: %+v", q)
	}
}
