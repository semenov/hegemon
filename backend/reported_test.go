package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// more: the user adds something to the task being done, on its page or in its conversation.
func (r *autoRig) more(id, text string, inRoom bool) {
	r.t.Helper()
	status := 0
	if inRoom {
		status, _ = callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + r.room(id).meta.ID + "/messages", Body: mustJSON(map[string]any{"text": text, "clientId": newUUID()})})
	} else {
		status = r.call("POST", "answertodo", map[string]any{"id": id, "text": text})
	}
	if status != 200 {
		r.t.Fatal(status)
	}
}

func (r *autoRig) reads(id string) { readsAll(r.room(id)) }

// readsAll: the agent has got all that was written to it. A report given before that isn't taken (unread).
func readsAll(c *Chat) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.markSent(len(c.queued))
}

func (r *autoRig) jobOf(id string) Job {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.job(id)
}

// still: some looks later the task is being done as before.
func (r *autoRig) still(id string) {
	r.t.Helper()
	for range 5 {
		r.c.autoStep()
		time.Sleep(20 * time.Millisecond)
	}
	if t := r.todo(id); !t.Running || t.Done > 0 {
		r.t.Fatal(id + " is over")
	}
}

// Said after the report, with the line to merge taken: what's done for it isn't left on the branch.
func TestMoreAfterDone(t *testing.T) {
	for _, inRoom := range []bool{false, true} {
		r, main := twoRig(t)
		r.add("A", "B")
		r.doing("A", "B")
		a, b := r.room("A").projectDir(), r.room("B").projectDir()
		commit(t, a, "a1", "a", "from A\n\nTask: "+r.todo("A").Key)
		r.mustSay("A", "merge", "", "your turn")
		r.mustSay("A", "land", "", "Merged")
		r.reads("A")
		r.mustSay("A", "done", "first report", "Noted")
		r.more("A", "And make it blue", inRoom)
		if j := r.jobOf("A"); j.Report != "" || j.Said != "" || j.Before != "first report" {
			t.Fatalf("%+v", j)
		}
		r.got("isn't in force any more")
		commit(t, b, "b1", "b", "from B\n\nTask: "+r.todo("B").Key)
		r.mustSay("B", "merge", "", "your turn")
		commit(t, a, "a2", "a", "blue\n\nTask: "+r.todo("A").Key)
		r.reads("A")
		r.mustSay("A", "merge", "", "in line")
		r.idle("A")
		r.still("A")
		gitRun(t, b, "rebase", "-q", "main")
		r.mustSay("B", "land", "", "Merged")
		waitFor(t, "A's turn", func() bool { return r.stage("A") == mergeNow })
		gitRun(t, a, "rebase", "-q", "main")
		r.mustSay("A", "land", "", "Merged")
		r.reads("A")
		r.reportIn("A", "done", "all of it")
		if d := r.doneTodo("A"); d.Result != "all of it" || read(filepath.Join(main, "a2")) != "a" {
			t.Fatal(d.Result)
		}
	}
}

// Said after the report, and the turn ends with a command in the background: the session isn't closed under it.
func TestMoreInBackground(t *testing.T) {
	r, _ := twoRig(t)
	r.add("A")
	r.doing("A")
	r.reads("A")
	r.mustSay("A", "done", "first", "Noted")
	r.more("A", "Check it once more", false)
	r.lineIn(r.room("A"), startsNow())
	r.idle("A")
	r.still("A")
	c := r.room("A")
	c.mu.Lock()
	open := c.proc != nil
	c.mu.Unlock()
	if !open {
		t.Fatal("its session was closed")
	}
}

// It answers and has nothing to change: it reports again, or, if it never does, ends with the report it had.
func TestMoreChangesNothing(t *testing.T) {
	r, _ := twoRig(t)
	r.add("A")
	r.doing("A")
	r.reads("A")
	r.mustSay("A", "done", "first", "Noted")
	r.more("A", "Why so?", false)
	r.idle("A")
	r.got("before you reported on the task")
	for range autoNudges + 1 {
		if r.todo("A").Done == 0 {
			r.idle("A")
		}
	}
	if d := r.doneTodo("A"); d.Result != "first" || d.Failed {
		t.Fatalf("%+v", d)
	}
}

// Written before the report and not read by then: the report isn't about it.
func TestReportBeforeReading(t *testing.T) {
	r, _ := twoRig(t)
	r.add("A")
	r.doing("A")
	r.reads("A")
	r.more("A", "And make it blue", false)
	r.mustSay("A", "done", "first", "more was written")
	if j := r.jobOf("A"); j.Report != "" || j.Before != "first" {
		t.Fatalf("%+v", j)
	}
	r.reads("A")
	r.reportIn("A", "done", "second")
	if d := r.doneTodo("A"); d.Result != "second" {
		t.Fatal(d.Result)
	}
}

// Changed after the report with nobody asking: it's told to merge that; if it never does, the report says where the rest is.
func TestDoneNotLanded(t *testing.T) {
	r, main := twoRig(t)
	r.add("A")
	r.doing("A")
	r.reads("A")
	k, dir := r.todo("A").Key, r.room("A").projectDir()
	r.mustSay("A", "done", "Готово", "Noted")
	commit(t, dir, "late", "late", "a late one\n\nTask: "+k)
	write(t, filepath.Join(dir, "loose"), "loose")
	r.idle("A")
	r.still("A")
	r.idle("A")
	r.got("not everything of it is in main")
	for range autoNudges + 1 {
		if r.todo("A").Done == 0 {
			r.idle("A")
		}
	}
	d := r.doneTodo("A")
	if !strings.HasPrefix(d.Result, "Готово\n\nНе слито в main: часть работы осталась в ветке "+k) || !strings.Contains(d.Result, "a late one") {
		t.Fatal(d.Result)
	}
	if gitRun(t, main, "show", k+":loose") != "loose" || !strings.Contains(subjects(d), k+":a late one") {
		t.Fatal(subjects(d))
	}
	r.more("A", "Merge it", false)
	r.doing("A")
	if dir := r.room("A").projectDir(); read(filepath.Join(dir, "late")) != "late" || read(filepath.Join(dir, "loose")) != "loose" {
		t.Fatal("it doesn't go on with what was left")
	}
}

// The last of several in one session: the same, and what it couldn't merge is on its own branch.
func TestMoreTogether(t *testing.T) {
	r, main := twoRig(t)
	r.held("A", "B")
	k := r.keys("A", "B")
	r.call("POST", "starttodo", map[string]any{"id": "A"})
	r.want("A|A,B|false")
	r.letGoOne()
	r.mustCmd("A", "take", k[1], "")
	r.reads("A")
	room := r.room("A")
	r.mustCmd("A", "done", k[0], "ready")
	r.mustCmd("B", "done", k[1], "first")
	r.more("B", "And make it blue", true)
	if j := r.jobOf("B"); j.Report != "" || j.Before != "first" {
		t.Fatalf("%+v", j)
	}
	commit(t, room.projectDir(), "b", "b", "blue\n\nTask: "+k[1])
	for range autoNudges + 2 {
		if r.todo("B").Done == 0 {
			r.idle("B")
		}
	}
	if d := r.doneTodo("B"); !strings.Contains(d.Result, "stayed on the branch "+k[1]+".") || gitRun(t, main, "show", k[1]+":b") != "b" || hasBranch(main, k[0]+"-together") {
		t.Fatal(d.Result)
	}
}

// What was said after another report than "done".
func TestMoreAfterOthers(t *testing.T) {
	r, _ := twoRig(t)
	r.add("A")
	r.doing("A")
	r.reads("A")
	r.mustSay("A", "blocked", "Which?", "Noted")
	r.more("A", "The blue one", false)
	if j := r.jobOf("A"); j.Report != "" || j.Before != "" {
		t.Fatalf("%+v", j)
	}
	r.got("lunokod task blocked). Go on by this message")
	r.idle("A")
	r.still("A")
	r.reads("A")
	r.reportIn("A", "done", "blue")
	r.doneTodo("A")
}

func TestMoreAfterPutAside(t *testing.T) {
	r, _ := besideRig(t)
	commit(t, r.room("B").projectDir(), "b", "b", "work of B")
	r.mustSay("B", "merge", "", "Not yet")
	r.more("B", "Make it blue too", false)
	if j := r.jobOf("B"); j.Report != "" || j.Merge != "" {
		t.Fatalf("%+v", j)
	}
	r.idle("B")
	r.still("B")
	r.reads("B")
	r.mustSay("B", "merge", "", "Not yet")
	r.idle("B")
	waitFor(t, "put aside", func() bool { return r.todo("B").toMerge() })
}

// The last of a shared session is cancelled: its work is on the branch named in what's said of it, and comes back from there.
func TestCancelLastTogether(t *testing.T) {
	r, main := twoRig(t)
	r.held("A", "B")
	k := r.keys("A", "B")
	r.call("POST", "starttodo", map[string]any{"id": "A"})
	r.want("A|A,B|false")
	r.letGoOne()
	r.mustCmd("A", "take", k[1], "")
	r.mustCmd("A", "done", k[0], "ready")
	dir := r.room("B").projectDir()
	commit(t, dir, "b", "b", "half of B\n\nTask: "+k[1])
	write(t, filepath.Join(dir, "loose"), "loose")
	r.cancel("B", "not needed")
	r.cleared()
	if hasBranch(main, k[0]+"-together") || gitRun(t, main, "show", k[1]+":loose") != "loose" || gitRun(t, main, "show", k[1]+":b") != "b" {
		t.Fatal(gitRun(t, main, "branch", "-a"))
	}
	if s := subjects(r.todo("B")); !strings.Contains(s, k[1]+":half of B") {
		t.Fatal(s)
	}
	r.restore("B")
	r.doing("B")
	if dir := r.room("B").projectDir(); read(filepath.Join(dir, "loose")) != "loose" || read(filepath.Join(dir, "b")) != "b" {
		t.Fatal("not taken up from there")
	}
}
