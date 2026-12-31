package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// cmd is a command of the session the task is done in, about the task named by key.
func (r *autoRig) cmd(at, how, key, text string) (string, error) {
	return handleLocal(localRequest{Cmd: "task", Chat: r.room(at).meta.ID, To: how, Key: key, Text: text})
}

func (r *autoRig) mustCmd(at, how, key, text string) string {
	r.t.Helper()
	out, err := r.cmd(at, how, key, text)
	if err != nil {
		r.t.Fatalf("%s %s: %v", how, key, err)
	}
	return out
}

func (r *autoRig) cantCmd(at, how, key, text, wants string) {
	r.t.Helper()
	if out, err := r.cmd(at, how, key, text); err == nil || !strings.Contains(err.Error(), wants) {
		r.t.Fatalf("%s %s: %q %v, want %q", how, key, out, err, wants)
	}
}

func (r *autoRig) running() string {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	var out []string
	for _, t := range r.c.todos {
		if t.Running {
			out = append(out, t.ID)
		}
	}
	return strings.Join(out, ",")
}

func subjects(t Todo) string {
	var out []string
	if w := t.work(); w != nil {
		for _, p := range w.Parts {
			for _, c := range p.Commits {
				out = append(out, p.Branch+":"+c.Subject)
			}
		}
	}
	return strings.Join(out, ",")
}

func (r *autoRig) keys(ids ...string) (out []string) {
	for _, id := range ids {
		out = append(out, r.todo(id).Key)
	}
	return out
}

func TestTogether(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	write(t, filepath.Join(main, ".gitmodules"), "") // so they work in the folder itself
	makeRepo(t, main)
	r.held("A", "B", "C", "D", "E")
	r.call("PATCH", "todos", map[string]any{"id": "E", "readonly": true, "auto": false})
	k := r.keys("A", "B", "C", "D", "E")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C,D,E|true")
	r.got(": do B")
	r.got("hegemon task take")

	r.cantCmd("A", "take", k[4], "", "starts it by hand")
	r.cantCmd("A", "take", "hgm-zzzzzz", "", "no waiting task")
	r.cantCmd("A", "take", k[1]+" "+k[4], "", "None was taken")
	if s := r.running(); s != "A" {
		t.Fatal(s)
	}
	out := r.mustCmd("A", "take", k[1]+" "+k[2], "")
	if !strings.Contains(out, "do B") || !strings.Contains(out, "do C") || !strings.Contains(out, "This session does 3 tasks") {
		t.Fatal(out)
	}
	if s := r.running(); s != "A,B,C" {
		t.Fatal(s)
	}
	if a, b := r.todo("A"), r.todo("B"); a.Room == "" || a.Room != b.Room || !slices.Equal(b.withKeys(), []string{k[0], k[2]}) {
		t.Fatalf("%+v", b)
	}
	for _, row := range allTasks() {
		if row.ID == "B" && !slices.Equal(row.With, []string{k[0], k[2]}) {
			t.Fatal(row.With)
		}
	}
	r.c.autoStep() // the jobs of the others start nothing, and nothing goes beside them
	if s := r.running(); s != "A,B,C" {
		t.Fatal(s)
	}

	// Steps, the user's words, reports: each with its own.
	r.mustCmd("A", "step", "", "built")
	r.mustCmd("A", "step", k[1], "only B")
	if a, b := r.todo("A").steps(), r.todo("B").steps(); len(a) != 1 || len(b) != 2 || b[1].Text != "only B" {
		t.Fatal(a, b)
	}
	r.call("POST", "answertodo", map[string]any{"id": "C", "text": "in blue"})
	r.got("This is about " + k[2])
	r.reads("A") // else a report on C wouldn't be about it (unread)
	r.cantCmd("A", "done", "", "ready", "say which one")
	r.cantCmd("A", "leave", k[0], "", "started for")
	commit(t, main, "a", "a", "for A\n\nTask: "+k[0])
	commit(t, main, "b", "b", "for B\n\nTask: "+k[1]+"\nCo-Authored-By: x")
	r.cantCmd("A", "take", k[3], "", "under way already")
	r.cantCmd("A", "leave", k[1], "", "commits for")

	// The one the session was started for is done first: it's over at once, the others go on.
	if out = r.mustCmd("A", "done", k[0], "A is ready"); !strings.Contains(out, k[1]+", "+k[2]) {
		t.Fatal(out)
	}
	if a := r.doneTodo("A"); a.Result != "A is ready" || subjects(a) != ":for A" || !slices.Equal(a.withKeys(), []string{k[1], k[2]}) {
		t.Fatalf("%s %+v", subjects(a), a)
	}
	if s := r.running(); s != "B,C" || !r.busy() {
		t.Fatal(s)
	}
	room := r.at()
	// A question holds up nothing.
	r.mustCmd("B", "blocked", k[2], "Half of it.\n\nBlue or red?")
	if c := r.todo("C"); c.Skipped == "" || c.Failed || c.Running || c.Group != "" || !room.busy() {
		t.Fatalf("%+v", c)
	}
	r.call("POST", "answertodo", map[string]any{"id": "C", "text": "red"})
	r.c.autoStep() // it waits for the session
	if s := r.running(); s != "B" {
		t.Fatal(s)
	}
	// The turn ends with B not reported: it's asked for.
	r.lineIn(room, turnDone)
	r.quiet()
	r.got("The task, " + k[1])
	r.report("done", "B is ready")
	if b := r.doneTodo("B"); subjects(b) != ":for B" || b.Group != "" {
		t.Fatal(subjects(b))
	}
	r.want("C|C,D,E|true")
	if r.at() != room {
		t.Fatal("the answer went to another session")
	}
	r.got("red")
}

// What ends the session is for all of them, and they go on together.
func TestTogetherEnds(t *testing.T) {
	r := newAutoRig(t)
	makeRepo(t, r.c.projectDir())
	r.held("A", "B", "C")
	k := r.keys("A", "B", "C")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C|true")
	r.mustCmd("A", "take", k[1], "")
	if out := r.mustCmd("A", "leave", k[1], ""); !strings.Contains(out, "back on the list") || r.running() != "A" || r.todo("B").Room != "" {
		t.Fatal(out, r.todo("B"))
	}
	r.mustCmd("A", "take", k[1], "")

	fail := func() {
		r.c.mu.Lock()
		r.c.setAuto(func(a *Auto) { a.Paused = true })
		j, _ := r.c.auto().job("A")
		r.c.taskOver(j, "failed", "broken")
		r.c.mu.Unlock()
	}
	fail()
	if a, b := r.todo("A"), r.todo("B"); !a.Failed || !b.Failed || r.running() != "" || r.c.auto().Fails != 1 {
		t.Fatal(a.Skipped, b.Skipped, r.c.auto().Fails)
	}
	r.lineIn(r.room("A"), turnDone)
	r.call("POST", "starttodo", map[string]any{"id": "B"}) // Continue on either takes up both
	r.want("B|B,A,C|false")
	if s := r.running(); s != "B,A" || r.todo("A").Failed {
		t.Fatal(s)
	}
	r.got("Not reported on yet either")

	// Stop is for the session; then each is started by itself.
	r.c.roomTurnEnded("B", "", true)
	if s := r.running(); s != "" || r.todo("A").Auto || r.todo("B").Auto {
		t.Fatal(s)
	}
	r.lineIn(r.room("A"), turnDone)
	r.call("POST", "starttodo", map[string]any{"id": "A"})
	r.want("A|A,B,C|false")
	if s := r.running(); s != "A" {
		t.Fatal(s)
	}
}

// letGoOne lets the held queue go with one at a time. With two, the next task may start in the free place at any moment (the
// queue's step after "start", say, is still going on), before the first could take it along.
func (r *autoRig) letGoOne() {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	r.c.setAuto(func(a *Auto) { a.Paused, a.AtOnce = false, 1 })
}

// In a copy they share a branch, and merge once.
func TestTogetherInCopy(t *testing.T) {
	r, main := twoRig(t)
	r.held("A", "B", "C")
	k := r.keys("A", "B", "C")
	r.call("POST", "starttodo", map[string]any{"id": "A"})
	r.want("A|A,B,C|false")
	r.cantCmd("A", "take", k[1], "", "holds the queue")
	r.letGoOne()
	r.mustCmd("A", "take", k[1]+" "+k[2], "")
	dir, both := r.room("A").projectDir(), k[0]+"-together"
	if gitBranch(dir) != both {
		t.Fatal(gitBranch(dir))
	}
	commit(t, dir, "a", "a", "for A\n\nTask: "+k[0])
	commit(t, dir, "b", "b", "for B\n\nTask: "+k[1])
	r.cantCmd("A", "done", k[0], "ready", "aren't in main yet")
	// C asks, its unfinished work on a branch of its own.
	gitRun(t, dir, "switch", "-q", "-c", k[2])
	commit(t, dir, "c", "half", "half of C\n\nTask: "+k[2])
	r.cantCmd("A", "blocked", k[2], "Which?", "back on "+both)
	gitRun(t, dir, "switch", "-q", both)
	r.mustCmd("A", "blocked", k[2], "Which?")
	if s := subjects(r.todo("C")); s != k[2]+":half of C" {
		t.Fatal(s)
	}
	r.mustCmd("A", "merge", "", "")
	r.mustCmd("A", "land", "", "")
	r.mustCmd("A", "done", k[0], "ready")
	r.report("done", "ready too")
	if a, b := subjects(r.doneTodo("A")), subjects(r.doneTodo("B")); a != ":for A" || b != ":for B" {
		t.Fatal(a, b)
	}
	if gitOK(main, "rev-parse", "-q", "--verify", "refs/heads/"+both) {
		t.Fatal("the shared branch is still there")
	}
	r.call("POST", "answertodo", map[string]any{"id": "C", "text": "that one"})
	r.want("C|C|true")
	if d := r.room("C").projectDir(); gitBranch(d) != k[2] || read(filepath.Join(d, "c")) != "half" {
		t.Fatal(gitBranch(d))
	}

	r.cantCmd("C", "done", "", "ready", "aren't in main")
}

// The last one asks with commits on the shared branch: they're its own from there on.
func TestTogetherLastAsks(t *testing.T) {
	r, main := twoRig(t)
	r.add("A", "B")
	r.doing("A", "B")
	r.reportIn("B", "done", "nothing to do")
	r.add("C")
	r.doing("A", "C")
	r.reportIn("C", "done", "nothing to do")
	r.doneTodo("C") // the server looks into git first, and till then C is the first of those being done
	r.c.mu.Lock()
	r.c.setAuto(func(a *Auto) { a.AtOnce = 1 }) // so that the next one waits
	r.c.mu.Unlock()
	r.add("D")
	k := r.keys("A", "D")
	r.mustCmd("A", "take", k[1], "")
	dir := r.room("A").projectDir()
	r.mustCmd("A", "done", k[0], "there was nothing to do")
	commit(t, dir, "d", "half", "half of D\n\nTask: "+k[1])
	r.reportIn("D", "blocked", "Which?")
	for i := 0; i < 150 && r.running() != ""; i++ {
		r.c.autoStep()
	}
	if s := subjects(r.todo("D")); s != k[1]+":half of D" || gitOK(main, "rev-parse", "-q", "--verify", "refs/heads/"+k[0]+"-together") {
		t.Fatal(s)
	}
}

func TestIsKey(t *testing.T) {
	for s, want := range map[string]bool{"hgm-abc234": true, "HGM-ABC234": true, "hgm-abc234 x": false, "built": false, "": false} {
		if isKey(s) != want {
			t.Error(s)
		}
	}
}
