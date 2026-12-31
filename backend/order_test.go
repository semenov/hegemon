package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// moves is `hegemon task move` in the project's chat.
func (r *autoRig) moves(id, place string, want ...string) string {
	r.t.Helper()
	out, err := r.moved(id, place)
	if err != nil {
		r.t.Fatal(err)
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			r.t.Fatalf("no %q in %s", w, out)
		}
	}
	return out
}

func (r *autoRig) moved(id, place string) (string, error) {
	if how, ref, ok := strings.Cut(place, " "); ok {
		place = how + " " + r.todo(ref).Key
	}
	return handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "move", Key: r.todo(id).Key, Place: place, Text: "It's broken"})
}

func (r *autoRig) refuses(id, place, why string) {
	r.t.Helper()
	if out, err := r.moved(id, place); err == nil || !strings.Contains(err.Error(), why) {
		r.t.Fatalf("%s %s: %q, %v", id, place, out, err)
	}
}

func (r *autoRig) drag(ids ...string) {
	r.call("POST", "ordertodos", map[string]any{"ids": ids})
}

// What the agent moves stays there, is done in that order, and the user sees who did it and why, till they move it themselves.
func TestMoveTask(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B", "C", "D", "E")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C,D,E|true")
	r.moves("E", "first", "is moved", "1. "+r.todo("E").Key, "2. "+r.todo("B").Key)
	r.want("A|A,E,B,C,D|true")
	r.moves("B", "last")
	r.want("A|A,E,C,D,B|true")
	r.moves("D", "before C")
	r.want("A|A,E,D,C,B|true")
	r.moves("E", "after C")
	r.want("A|A,D,C,E,B|true")
	r.moves("B", "after A") // which is being done
	r.want("A|A,B,D,C,E|true")

	e := r.todo("E").forApp()
	last := e.Events[len(e.Events)-1]
	if p := e.Place; p == nil || p.By != byChat || p.Why != "It's broken" || p.To != "after "+r.todo("C").Key || last.Kind != evMoved || last.Who != byChat || last.Place != p.To || last.Text != p.Why {
		t.Fatalf("%+v %+v", e.Place, last)
	}
	r.drag("A", "E", "B", "D", "C")
	r.want("A|A,E,B,D,C|true")
	if e := r.todo("E"); e.forApp().Place != nil || r.todo("D").forApp().Place == nil {
		t.Fatal("whose doing it is", e.Place)
	}
	r.c.mu.Lock()
	list := r.c.tasksText(50)
	r.c.mu.Unlock()
	if strings.Count(list, "(put here by the user)") != 1 || !strings.Contains(list, "(moved by you: before "+r.todo("C").Key+")") {
		t.Fatal(list)
	}

	if _, err := r.from("start", "B", "", ""); err == nil || !strings.Contains(err.Error(), "--first") {
		t.Fatal("put ahead with nobody the wiser", err)
	}
	r.refuses("A", "first", "being done already")
	r.refuses("B", "before B", "the same")
	r.refuses("B", "sideways", "where to")
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "move", Key: r.todo("B").Key, Place: "first"}); err == nil {
		t.Fatal("with no word on why")
	}
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.at().meta.ID, To: "move", Key: r.todo("B").Key, Place: "first", Text: "x"}); err == nil {
		t.Fatal("a task's own session does it")
	}
	for i, id := range []string{"A", "E", "B", "D", "C"} {
		r.want(id + "|" + strings.Join([]string{"A", "E", "B", "D", "C"}[i:], ",") + "|true")
		if r.todo(id).Place != nil {
			t.Fatal("begun, and still marked")
		}
		r.report("done", "did "+id)
	}
}

// First is first: before what the user started, what goes on, and what's asked for afterwards. A better place by itself counts again.
func TestMoveFirst(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B", "C", "D", "E")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C,D,E|true")
	r.report("blocked", "Which?")
	r.want("B|A!,B,C,D,E|true")
	r.refuses("A", "first", "waits for the user")
	r.refuses("C", "before A", "waits for the user")
	r.call("POST", "starttodo", map[string]any{"id": "D"})
	r.want("B|B,D,A!,C,E|true")
	r.moves("E", "first")
	r.want("B|B,E,D,A!,C|true")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "This"})
	r.want("B|B,E,A,D,C|true") // begun ones first, as ever, but for what was put first
	r.moves("D", "last")       // what the user started can be put off too
	r.want("B|B,E,A,C,D|true")
	r.call("POST", "starttodo", map[string]any{"id": "C"}) // put nowhere, so as ever: after the others asked for
	r.want("B|B,E,A,C,D|true")

	// Right now: the one being done stops, and goes on after it.
	r.manages("stop", "B", "", "The other is urgent")
	r.manages("start", "B", "", "")
	r.want("E|E,A,B,C,D|true")
	for i, id := range []string{"E", "A", "B", "C", "D"} {
		r.want(id + "|" + strings.Join([]string{"E", "A", "B", "C", "D"}[i:], ",") + "|true")
		r.report("done", "did "+id)
	}
}

// What continues a task goes along with it, never before it, and still continues it with others in between, also after a drag.
func TestMoveFollowing(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B", "B2", "B3", "C", "D")
	for _, id := range []string{"B2", "B3"} {
		r.call("PATCH", "todos", map[string]any{"id": id, "follows": true})
	}
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,B2,B3,C,D|true")
	r.refuses("B2", "first", "can't come before it")
	r.refuses("B", "after B3", "continues")
	r.moves("B", "last")
	r.want("A|A,C,D,B,B2,B3|true")
	r.moves("B", "first")
	r.want("A|A,B,B2,B3,C,D|true")
	r.moves("C", "after B")
	r.want("A|A,B,C,B2,B3,D|true")
	r.drag("A", "D", "B", "C", "B2", "B3")
	r.want("A|A,D,B,C,B2,B3|true")
	rooms := map[string]string{}
	left := []string{"A", "D", "B", "C", "B2", "B3"}
	for i, id := range left {
		r.want(id + "|" + strings.Join(left[i:], ",") + "|true")
		rooms[id] = r.session()
		r.report("done", "did "+id)
	}
	if rooms["B2"] != rooms["B"] || rooms["B3"] != rooms["B"] || rooms["C"] == rooms["B"] || rooms["D"] == rooms["B"] {
		t.Fatal(rooms)
	}
}

// One that goes alone holds back what comes after it, wherever it was put; those that change nothing go beside.
func TestMoveAlone(t *testing.T) {
	needSandbox(t)
	r := newAutoRig(t)
	r.held("A", "B", "C")
	r.look("R", "S", "U", "V", "T")
	r.call("PATCH", "todos", map[string]any{"id": "C", "alone": true})
	r.moves("C", "first", "goes alone")
	r.moves("T", "first", "changes no files")
	r.call("POST", "auto", map[string]any{"on": true})
	r.doing("C", "R", "S", "U", "T")
}

func TestAddInPlace(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B")
	add := func(q localRequest) (string, error) {
		q.Cmd, q.Chat, q.To, q.Text = "task", r.c.meta.ID, "add", "do it"
		return handleLocal(q)
	}
	names := func() string {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		var l []string
		for _, x := range r.c.todos {
			l = append(l, x.name())
		}
		return strings.Join(l, ",")
	}
	out, err := add(localRequest{Title: "X", Place: "first", Why: "Broken"})
	if err != nil || !strings.Contains(out, "The order now:") || names() != "X,do A,do B" {
		t.Fatal(out, err, names())
	}
	if _, err := add(localRequest{Title: "Y", Place: "before " + r.todo("B").Key, Why: "Needed for B"}); err != nil || names() != "X,do A,Y,do B" {
		t.Fatal(err, names())
	}
	for _, q := range []localRequest{{Place: "first"}, {Place: "before hgm-222222", Why: "x"}, {Place: "first", Why: "x", Key: r.todo("A").Key}, {Why: "x", Key: r.todo("A").Key}} {
		if q.Title = "Z"; true {
			if out, err := add(q); err == nil {
				t.Fatal(out)
			}
		}
	}
	if names() != "X,do A,Y,do B" {
		t.Fatal(names())
	}
}

func TestMoveFromPlanning(t *testing.T) {
	r := newPlanningRig(t)
	r.ok(localRequest{To: "add", Project: "two", Title: "One", Text: "1"})
	r.room(r.home, "One")
	r.ok(localRequest{To: "add", Project: "two", Title: "Second", Text: "2"})
	r.ok(localRequest{To: "add", Project: "two", Title: "Third", Text: "3", Place: "first", Why: "Urgent"})
	r.ok(localRequest{To: "move", Key: r.task(r.home, "Second").Key, Place: "first", Text: "More urgent"})
	r.home.mu.Lock()
	defer r.home.mu.Unlock()
	if a, b := r.home.todos[1], r.home.todos[2]; a.name() != "Second" || a.Place.By != byPlanning || b.name() != "Third" || b.Place.By != byPlanning {
		t.Fatalf("%+v %+v", a, b)
	}
}

func TestDragged(t *testing.T) {
	for _, c := range [][3]string{
		{"abcd", "abcd", ""}, {"abcd", "dabc", "d"}, {"abcd", "bcda", "a"}, {"abcd", "acbd", "bc"}, {"abcd", "adbc", "d"},
		{"abcd", "dcba", ""}, {"abcd", "abc", ""}, {"", "", ""}, {"a", "a", ""},
	} {
		split := func(s string) []string { return strings.Split(s, "") }
		if got := dragged(split(c[0]), split(c[1])); strings.Join(got, "") != c[2] {
			t.Error(c, got)
		}
	}
}

func TestMoveFlags(t *testing.T) {
	for args, want := range map[string]string{"--first": "first", "--last": "last", "--before hgm-222222": "before hgm-222222", "--after hgm-222222": "", "--before --why": ""} {
		var r localRequest
		if r.placeFlag(strings.Fields(args)); r.Place != want {
			t.Error(args, r.Place)
		}
	}
	var r localRequest
	if !r.placeFlags([]string{"hgm-222222", "--after=hgm-333333", "--why", "It's broken"}) || r.Key != "hgm-222222" || r.Place != "after hgm-333333" || r.Text != "It's broken" {
		t.Errorf("%+v", r)
	}
}

func TestOrderTold(t *testing.T) {
	newNewsRig(t)
	const mark = "is yours to keep"
	for _, engine := range []string{"", engineCodex, engineOpenCode, engineAntigravity} {
		c := newChat(ChatMeta{Project: "one", Engine: engine, Started: true})
		for rev, before := range map[int]bool{orderRev - 1: true, managerRev - 1: false, 2: false} {
			c.meta.PromptRev = rev
			if note := c.promptNote(); !c.needsNote() || strings.Count(note, mark) != 1 || strings.Contains(note, "you can now change the order") != before {
				t.Error(fmt.Sprintf("%q, rev %d:", engine, rev), note)
			}
		}
		if c.meta.PromptRev = promptRev; c.needsNote() || strings.Count(c.ownPrompt(), mark) != 1 {
			t.Error(engine, "told again, or not at the start")
		}
	}
	hq := newChat(ChatMeta{Started: true})
	for _, rev := range []int{orderRev - 1, planningRev - 1} {
		hq.meta.PromptRev = rev
		if n := hq.promptNote(); strings.Count(n, "the project's own chat keeps it") != 1 || strings.Contains(n, mark) {
			t.Error(rev, n)
		}
	}
}

// With one that needs the user before those not begun, whatever is put first passes it by: the list is sorted once more after the move
// (Dec 31: the server crashed there, by a pointer to the place in the list, where that one stood by then).
func TestMovePastBlocked(t *testing.T) {
	for _, how := range []string{"move", "add"} {
		for place, want := range map[string]string{
			"first":    "B|B,X,A!,C,D,D2|true",
			"last":     "B|B,A!,C,D,D2,X|true",
			"before C": "B|B,X,A!,C,D,D2|true",
			"before D": "B|B,A!,C,X,D,D2|true",
			"after B":  "B|B,X,A!,C,D,D2|true", // which is being done
			"after C":  "B|B,A!,C,X,D,D2|true",
			"after D2": "B|B,A!,C,D,D2,X|true",
		} {
			t.Run(how+" "+place, func(t *testing.T) {
				r := newAutoRig(t)
				r.held("A", "B", "C", "D", "D2")
				r.call("PATCH", "todos", map[string]any{"id": "D2", "follows": true})
				r.call("POST", "auto", map[string]any{"on": true})
				r.want("A|A,B,C,D,D2|true")
				r.report("blocked", "Which?")
				r.want("B|A!,B,C,D,D2|true")
				at := place
				if way, ref, ok := strings.Cut(place, " "); ok {
					at = way + " " + r.todo(ref).Key
				}
				id := "X"
				if how == "move" {
					r.held("X") // which holds the queue
					r.call("POST", "auto", map[string]any{"on": true})
					r.moves("X", place, "is moved")
				} else {
					out, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "add", Title: "New", Text: "do it", Place: at, Why: "It's broken"})
					if err != nil || !strings.Contains(out, "The order now:") {
						t.Fatal(out, err)
					}
					r.c.mu.Lock()
					id = r.c.todos[slices.IndexFunc(r.c.todos, func(x Todo) bool { return x.Title == "New" })].ID
					r.c.mu.Unlock()
				}
				if s := strings.Replace(r.state(), id, "X", 1); s != want {
					t.Fatalf("%q, want %q", s, want)
				}
				if x := r.todo(id); x.Place == nil || x.Place.Why != "It's broken" || r.todo("A").Place != nil {
					t.Fatal(x.Place, r.todo("A").Place)
				}
			})
		}
	}
}

// Alone in line, any place is the first.
func TestMoveOnlyOne(t *testing.T) {
	for _, place := range []string{"first", "last", "after B"} {
		r := newAutoRig(t)
		r.held("A", "B", "C")
		r.call("POST", "auto", map[string]any{"on": true})
		r.want("A|A,B,C|true")
		r.report("blocked", "Which?")
		r.want("B|A!,B,C|true")
		r.moves("C", place)
		r.want("B|B,C,A!|true")
	}
}

// A mistake of ours while the order is worked out: the list is as it was, whoever asked hears of it, and the chat's lock isn't left held.
func TestOrderingPanics(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B", "C")
	was := r.state()
	r.c.mu.Lock()
	out, err := r.c.ordering(func() (string, error) {
		r.c.todos[0], r.c.todos[2] = r.c.todos[2], r.c.todos[0]
		r.c.todos[1].Follows = true
		r.c.todos = r.c.todos[:2]
		var none *Place
		return none.To, nil
	})
	r.c.mu.Unlock()
	if out != "" || err == nil || r.state() != was || r.todo("B").Follows {
		t.Fatal(out, err, r.state())
	}
	r.moves("C", "first", "1. "+r.todo("C").Key)
}
