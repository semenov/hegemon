package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type planningRig struct {
	*linkRig
	hq *Chat
}

func newPlanningRig(t *testing.T) *planningRig {
	settle := newsSettle
	newsSettle = 60 * time.Millisecond
	r := &planningRig{linkRig: newLinkRig(t)}
	userAt.Store(0)
	r.hq = addChat("dddddddd-2222-4333-8444-555555555555", "")
	t.Cleanup(func() {
		serving.Lock()
		newsSettle = settle
		serving.Unlock()
	})
	r.user("hello")
	return r
}

// user: a word of theirs that the agent is answering.
func (r *planningRig) user(text string) {
	r.hq.mu.Lock()
	r.hq.put(&Item{ID: r.hq.newID("u"), Kind: "user", Text: text, State: "sent"})
	r.hq.mu.Unlock()
}

func (r *planningRig) over() {
	r.hq.mu.Lock()
	r.hq.put(&Item{ID: r.hq.newID("x"), Kind: "text", Text: "Fine.", State: "done"})
	r.hq.put(&Item{ID: r.hq.newID("turn"), Kind: "turn"})
	r.hq.mu.Unlock()
}

func (r *planningRig) do(req localRequest) (string, error) {
	req.Cmd, req.Chat = "task", r.hq.meta.ID
	out, err := handleLocal(req)
	r.t.Log(req.To, req.Key, out, err)
	return out, err
}

func (r *planningRig) ok(req localRequest) string {
	r.t.Helper()
	out, err := r.do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	return out
}

// told is the message with news, and its note.
func (r *planningRig) told(want string) Item {
	r.t.Helper()
	var it Item
	waitFor(r.t, "told of "+want, func() bool {
		r.hq.tellNews()
		r.hq.mu.Lock()
		defer r.hq.mu.Unlock()
		p := r.hq.item(r.hq.meta.TellingID)
		if p == nil || r.hq.saying {
			return false
		}
		it = *p
		return true
	})
	r.got(want)
	return it
}

func TestPlanningGives(t *testing.T) {
	r := newPlanningRig(t)
	for _, req := range []localRequest{
		{To: "add", Title: "x", Text: "x"}, {To: "add", Project: "nowhere", Title: "x", Text: "x"}, {To: "add", Project: "two", Text: "x"},
		{To: "show", Key: "hgm-zzzzzz"}, {To: "done", Text: "x"}, {To: "list", Key: "nowhere"},
	} {
		if _, err := r.do(req); err == nil {
			t.Errorf("%+v went through", req)
		}
	}
	// The same matter in two projects.
	for _, p := range []string{"two", "three"} {
		r.ok(localRequest{To: "add", Project: p, Title: "New licence", Text: "put MIT there", Agreed: "publish it"})
	}
	if _, err := r.do(localRequest{To: "add", Project: "two", Title: "new licence", Text: "again"}); err == nil || !strings.Contains(err.Error(), "already") {
		t.Fatal("twice:", err)
	}
	a, b := r.task(r.home, "New licence"), r.task(r.heg, "New licence")
	if a.Key == "" || b.Key == "" || a.Events[0].Text != byPlanning || a.Agreed != "publish it" {
		t.Fatalf("%+v %+v", a, b)
	}
	if n := lastOf(r.hq, "notice"); n.Text != "Task for three: New licence" || n.Chat != r.heg.meta.ID {
		t.Fatalf("%+v", n)
	}
	one := r.room(r.home, "New licence")
	r.got("The user gave this task in " + planningName)
	r.got("publish it")
	other := r.room(r.heg, "New licence")
	out := r.ok(localRequest{To: "list"})
	for _, s := range []string{"All projects: 0 need the user, 2 being done", "\ntwo\n- being done now", "\nthree\n", a.Key, b.Key} {
		if !strings.Contains(out, s) {
			t.Errorf("no %q in %s", s, out)
		}
	}
	if out = r.ok(localRequest{To: "list", Key: "two"}); strings.Contains(out, b.Key) || !strings.Contains(out, a.Key) {
		t.Error(out)
	}
	if out = r.ok(localRequest{To: "show", Key: b.Key}); !strings.Contains(out, "Project: three") || !strings.Contains(out, "put MIT there") {
		t.Error(out)
	}
	r.over()

	r.ends(one, localRequest{To: "blocked", Text: "Which year?"})
	it := r.told("Which year?")
	if !it.Veiled || it.From != "Waits for you in two" || !strings.Contains(it.Text, "New licence") {
		t.Fatalf("%+v", it)
	}
	answers(r.hq, r.autoRig, silentWord)
	if n := lastOf(r.hq, "user"); n.Text != "hello" {
		t.Fatalf("the silence left a trace: %+v", n)
	}

	// The user's answer, given here, is theirs, and the project's own chat hears of it.
	r.home.mu.Lock()
	r.home.put(&Item{ID: "u-h", Kind: "user", Text: "hi", State: "sent"}) // somebody to tell
	r.home.mu.Unlock()
	r.user("2026")
	r.ok(localRequest{To: "answer", Key: a.Key, Text: "2026"})
	x := r.task(r.home, "New licence")
	if e := x.Events[len(x.Events)-1]; !strings.Contains(fmt.Sprint(x.Events), evAnswered) || e.Kind == evPassed {
		t.Fatalf("%+v", x.Events)
	}
	r.home.mu.Lock()
	news := fmt.Sprint(r.home.meta.News, r.home.meta.Telling)
	r.home.mu.Unlock()
	if !strings.Contains(news, "They wrote it in "+planningName) {
		t.Fatal(news)
	}
	r.over()
	// Without git the task waits for that chat's own turn, and hearing of the news is one, if it comes first.
	waitFor(t, "the task goes on", func() bool {
		r.home.mu.Lock()
		told := r.home.item(r.home.meta.TellingID) != nil && !r.home.saying
		r.home.mu.Unlock()
		if told {
			answers(r.home, r.autoRig, silentWord)
		}
		return r.task(r.home, "New licence").Running
	})

	// Both done: one message, if they come together.
	r.ends(r.room(r.home, "New licence"), localRequest{To: "done", Text: "licence two"})
	r.told("licence two")
	r.ends(other, localRequest{To: "done", Text: "licence three"})
	waitFor(t, "kept", func() bool {
		r.hq.mu.Lock()
		defer r.hq.mu.Unlock()
		return len(r.hq.meta.News) == 1 // it waits: the first is being told
	})
	answers(r.hq, r.autoRig, silentWord)
	if it = r.told("licence three"); it.From != "Done in three" {
		t.Fatalf("%+v", it)
	}
	// By itself it goes on with what was agreed, but not without end, and moves nothing.
	if _, err := handleLocal(localRequest{Cmd: "handoff", Chat: r.hq.meta.ID, To: "three", Text: "x"}); err == nil {
		t.Fatal("news moved work")
	}
	for i := range maxByItself {
		r.ok(localRequest{To: "add", Project: "one", Title: fmt.Sprint("next ", i), Text: "x"})
	}
	if _, err := r.do(localRequest{To: "add", Project: "one", Title: "too many", Text: "x"}); err == nil {
		t.Fatal("without end")
	}
	answers(r.hq, r.autoRig, "All licences are there.")
	if n := len(linksWhere(func(l *Link) bool { return l.Closed == 0 })); n != maxByItself {
		t.Fatalf("%d links open", n)
	}

	// A finished one goes on, and is heard of again.
	r.user("three needs the year 2027")
	r.ok(localRequest{To: "answer", Key: b.Key, Text: "2027"})
	r.over()
	r.ends(r.room(r.heg, "New licence"), localRequest{To: "done", Text: "2027 now"})
	r.told("2027 now")
}

// What it hasn't given out, it doesn't hear of; a project's chat sees no other project's tasks.
func TestPlanningLeavesAlone(t *testing.T) {
	r := newPlanningRig(t)
	r.over()
	r.addTo(r.home, "own")
	r.ends(r.room(r.home, "own"), localRequest{To: "done", Text: "ready"})
	time.Sleep(100 * time.Millisecond)
	stepLinks()
	r.hq.mu.Lock()
	if len(r.hq.meta.News)+len(r.hq.meta.Telling) > 0 {
		t.Error("told of what isn't its own")
	}
	r.hq.mu.Unlock()
	if out := r.ok(localRequest{To: "list", Days: 7}); !strings.Contains(out, "1 done in the last 7 days") || !strings.Contains(out, "- done "+time.Now().Format("Mon")) {
		t.Error(out)
	}
	for _, req := range []localRequest{{To: "list", Key: "three"}, {To: "add", Project: "three", Title: "x", Text: "x"}, {To: "show", Key: r.task(r.home, "own").Key}} {
		req.Cmd, req.Chat = "task", r.site.meta.ID
		if out, err := handleLocal(req); err == nil {
			t.Errorf("%+v: %s", req, out)
		}
	}

	// A task of one project waits a day for another's.
	l := Link{ID: linkName(), From: LinkSide{Project: "one", Name: "one", Task: "x", Key: "hgm-aaaaaa", Title: "Site"}, To: LinkSide{Project: "two", Name: "two"}}
	tellApart(l, LinkTask{Key: "hgm-bbbbbb", Title: "Domain"})
	if it := r.told("has waited a day for hgm-bbbbbb"); it.From != "Nothing yet from one" {
		t.Errorf("%+v", it)
	}
}

func TestPlanningTold(t *testing.T) {
	emptyState(t)
	for _, engine := range []string{"", engineCodex} {
		c := newChat(ChatMeta{Engine: engine, Started: true, PromptRev: 24})
		note := strings.Join(c.taskNotes(), "\n")
		if !c.tellPlanning() || strings.Count(note, "You are the manager of all the projects") != 1 || !strings.Contains(note, "it was Planning") {
			t.Error(engine, "going already, isn't told")
		}
		if engine == "" && (!c.needsNote() || strings.Count(c.promptNote(), "You are the manager of all") != 1) {
			t.Error("the note isn't sent")
		}
		if c.meta.PromptRev = 2; engine == "" && strings.Count(c.promptNote(), "You are the manager of all") != 1 {
			t.Error("an old one is told twice, or not at all")
		}
		if c.meta.PromptRev = promptRev; c.tellPlanning() || c.needsNote() {
			t.Error("told again")
		}
	}
	if newChat(ChatMeta{Project: "one", Started: true, PromptRev: 24}).tellPlanning() {
		t.Error("a project's chat is told")
	}
	if !strings.Contains(planningPrompt, fmt.Sprintf("at most %d tasks", maxByItself)) {
		t.Error("another limit is said")
	}
	for _, how := range []string{"done", "asks", "blocked", "failed", "paused", "held", "cancelled", "gone", "late"} {
		for _, k := range []string{"", "hgm-aaaaaa"} {
			n := TaskNews{What: newsGiven, How: how, Key: k, Project: "shop", Title: "x"}
			if s := n.label(); russian(s) == s || n.words() == "" {
				t.Errorf("%s: %q", how, s)
			}
		}
	}
	if russian("News from the projects") == "News from the projects" {
		t.Error("no Russian")
	}
	for _, s := range []string{"lunokod task list shop --days 7", "lunokod task add --project shop --title \"New name\" <<'EOF'\nx\nEOF"} {
		if !ownCommand(s) {
			t.Error(s)
		}
	}
}
