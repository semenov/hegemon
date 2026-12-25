package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// besideRig: A began in the project's folder itself, then the user set two at once, and B works beside it in a copy.
func besideRig(t *testing.T, more ...string) (r *autoRig, main string) {
	r = newAutoRig(t)
	main = r.c.projectDir()
	r.add(append([]string{"A", "B"}, more...)...)
	r.doing("A")
	makeRepo(t, main)
	r.c.mu.Lock() // as it was begun before this server
	r.c.todos[0].Runs[0].Repos = findRepos(main)
	r.c.mu.Unlock()
	gitRun(t, main, "switch", "-q", "-c", "feature") // A's own business
	commit(t, main, "f.txt", "feature\n", "on another branch")
	write(t, filepath.Join(main, "a.txt"), "A is at it\n")
	r.call("POST", "auto", map[string]any{"two": true})
	r.doing("A", "B")
	return r, main
}

// finish: the task commits its work, asks to merge, and is put aside.
func (r *autoRig) finish(id string) {
	r.t.Helper()
	w := r.room(id).projectDir()
	commit(r.t, w, id+".txt", id+"\n", "work of "+id)
	r.mustSay(id, "merge", "", "Not yet: the task "+r.todo("A").Key)
	if out, err := handleLocal(localRequest{Cmd: "task", Chat: r.room(id).meta.ID, To: "wait", Key: r.todo("A").Key}); err != nil || !strings.Contains(out, "Noted already") {
		r.t.Fatal(out, err) // Codex says that too
	}
	r.idle(id)
	waitFor(r.t, id+" is put aside", func() bool { return r.todo(id).toMerge() })
	if c := r.room(id); true {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.proc != nil {
			r.t.Fatal(id + "'s session is still there")
		}
	}
}

func (r *autoRig) shown(id string) Todo {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, t := range r.c.todoList() {
		if t.ID == id {
			return t
		}
	}
	return Todo{}
}

func TestBesideFolder(t *testing.T) {
	r, main := besideRig(t, "C", "D")
	b := r.room("B").projectDir()
	if r.room("A").projectDir() != main || b == main || read(filepath.Join(b, "f.txt")) != "" || read(filepath.Join(b, "a.txt")) != "one\n" {
		t.Fatal("B isn't in a copy begun from main:", b)
	}
	r.got("works in the project's own folder at the same time")

	// Nothing to merge yet, or not committed: it isn't put aside.
	write(t, filepath.Join(b, "x.txt"), "x\n")
	if _, err := r.say("B", "merge", ""); err == nil || !strings.Contains(err.Error(), "commit your work") {
		t.Fatal(err)
	}
	r.finish("B")
	r.doing("A", "C") // it holds no place
	if _, err := r.say("B", "land", ""); err == nil {
		t.Fatal("it landed")
	}
	if s := r.shown("B"); s.Stands != "folder" || s.MergeAfter == nil || s.MergeAfter.Key != r.todo("A").Key {
		t.Fatalf("shown as %q %+v", s.Stands, s.MergeAfter)
	}
	if r.call("POST", "starttodo", map[string]any{"id": "B"}) != 409 {
		t.Fatal("it was started")
	}
	r.finish("C")
	r.doing("A", "D")
	was := gitHead(main)

	// The folder is free, though left on another branch: they're merged by themselves, one at a time, into main.
	gitRun(t, main, "checkout", "-q", "a.txt")
	r.reportIn("A", "done", "ok")
	r.doing("B", "D")
	if gitHead(main) != was {
		t.Fatal("the folder's branch moved")
	}
	r.got("It's your turn to merge.")
	if r.stage("B") != mergeNow || r.shown("C").Stands != "merging" {
		t.Fatal(r.stage("B"), r.shown("C").Stands)
	}
	commit(t, r.room("D").projectDir(), "D.txt", "D\n", "work of D")
	r.mustSay("D", "merge", "", "in line") // as with copies only
	r.idle("D")
	r.mustSay("B", "land", "", "Merged into main")
	r.reportIn("B", "done", "ok")
	waitFor(t, "D's turn", func() bool { return r.stage("D") == mergeNow })
	d := r.room("D").projectDir()
	gitRun(t, d, "rebase", "-q", "main")
	r.mustSay("D", "land", "", "Merged into main")
	r.reportIn("D", "done", "ok")
	r.doing("C")
	gitRun(t, r.room("C").projectDir(), "rebase", "-q", "main")
	r.mustSay("C", "land", "", "Merged into main")
	r.reportIn("C", "done", "ok")
	r.doing()
	if s := gitRun(t, main, "log", "--format=%s", "main"); s != "work of C\nwork of D\nwork of B\nfirst" {
		t.Fatal(s)
	}
	if a, _ := (func() (taskTime, bool) { x := r.todo("B"); return x.times(time.Now().UnixMilli()) })(); a.Merge == 0 {
		t.Fatalf("the wait isn't counted: %+v", a)
	}
}

// However the one in the folder ends, what waits to be merged goes on.
func TestBesideFolderEnds(t *testing.T) {
	for how, end := range map[string]func(r *autoRig, main string){
		"stopped": func(r *autoRig, main string) {
			r.lineIn(r.room("A"), turnDone)
			r.c.roomTurnEnded("A", "", true)
		},
		"failed": func(r *autoRig, main string) {
			r.c.mu.Lock()
			r.c.taskOver(r.job("A"), "failed", "broke")
			r.c.mu.Unlock()
		},
		"needs the user": func(r *autoRig, main string) {
			gitRun(r.t, main, "checkout", "-q", "a.txt")
			gitRun(r.t, main, "switch", "-q", "main")
			r.reportIn("A", "blocked", "Red or blue?")
		},
		"waits itself": func(r *autoRig, main string) {
			r.c.mu.Lock()
			r.c.taskOver(r.job("A"), "wait", "")
			r.c.mu.Unlock()
		},
	} {
		t.Run(how, func(t *testing.T) {
			r, main := besideRig(t)
			r.finish("B")
			r.doing("A")
			end(r, main)
			r.c.autoStep()
			r.doing("B")
			r.mustSay("B", "land", "", "Merged into main")
			r.reportIn("B", "done", "ok")
			if how == "stopped" { // it goes on in a copy, and is told of what it left
				r.call("POST", "starttodo", map[string]any{"id": "A"})
				r.doing("A")
				r.got("Until now you worked on this task in the project's folder itself.")
			}
		})
	}
}

// The folder's task ends before the other's turn does: that one goes on in the same session. And something new to do
// in one put aside is done at once.
func TestBesideFolderFree(t *testing.T) {
	r, main := besideRig(t)
	commit(t, r.room("B").projectDir(), "B.txt", "B\n", "work of B")
	r.mustSay("B", "merge", "", "Not yet")
	gitRun(t, main, "checkout", "-q", "a.txt")
	r.reportIn("A", "done", "ok")
	r.idle("B")
	waitFor(t, "B's turn", func() bool { return r.stage("B") == mergeNow })
	if n := len(r.todo("B").Runs); n != 1 {
		t.Fatal("it was put aside:", n)
	}
}

func TestBesideFolderMore(t *testing.T) {
	r, _ := besideRig(t)
	r.finish("B")
	r.call("POST", "answertodo", map[string]any{"id": "B", "text": "Make it blue too"})
	r.doing("A", "B")
	r.got("Make it blue too")
	if r.todo("B").MergeAt != 0 || r.stage("B") != "" {
		t.Fatal("it still waits to be merged")
	}
	r.mustSay("B", "merge", "", "Not yet")

	// One at a time again: it's merged from a copy all the same.
	r.idle("B")
	waitFor(t, "put aside", func() bool { return r.todo("B").toMerge() })
	r.call("POST", "auto", map[string]any{"at_once": 1})
	time.Sleep(100 * time.Millisecond)
	r.doing("A")
	r.reportIn("A", "done", "ok")
	r.doing("B")
	if r.room("B").projectDir() == r.c.projectDir() || r.stage("B") != mergeNow {
		t.Fatal("B isn't merging in a copy")
	}
}

// Two done in one session are put aside, and merged, together.
func TestBesideFolderTogether(t *testing.T) {
	r, main := besideRig(t, "C")
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.room("B").meta.ID, To: "take", Key: r.todo("C").Key}); err != nil {
		t.Fatal(err)
	}
	r.finish("B")
	if !r.todo("C").toMerge() {
		t.Fatal("C isn't put aside with it")
	}
	r.doing("A")
	gitRun(t, main, "checkout", "-q", "a.txt")
	r.reportIn("A", "done", "ok")
	r.doing("B", "C")
	if r.stage("B") != mergeNow || r.todo("C").MergeAt != 0 {
		t.Fatal(r.stage("B"), r.todo("C").MergeAt)
	}
	r.mustSay("B", "land", "", "Merged into main")
}
