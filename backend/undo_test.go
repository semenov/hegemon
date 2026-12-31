package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// view is what the app is shown before the user decides.
func (r *changesRig) view() map[string]any {
	r.t.Helper()
	status, m := r.ask("undo")
	if status != 200 {
		r.t.Fatal(status, m)
	}
	return m
}

func (r *changesRig) undo(body map[string]any, wants string) {
	r.t.Helper()
	body["id"] = "A"
	status, resp := callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + r.c.meta.ID + "/undotodo", Body: mustJSON(body)})
	m := asMap(r.t, resp)
	if s, _ := m["state"].(string); s != wants && !(wants == "409" && status == 409) {
		r.t.Fatalf("%v, wanted %s: %d %v", body, wants, status, m)
	}
}

func (r *changesRig) has(path, text string) {
	r.t.Helper()
	if s := read(filepath.Join(r.dir, path)); s != text {
		r.t.Fatalf("%s is %q, not %q", path, s, text)
	}
}

func (r *changesRig) own(cs ...Commit) TaskRun {
	return TaskRun{Started: 1, Ended: 2, How: "done", Repos: []RepoMark{{Path: ".", Copy: 1, Branch: "main", Commits: cs}}}
}

func undoRig(t *testing.T) *changesRig {
	main := gitRig(t)
	r := &changesRig{t: t, dir: main, repo: ".", c: addChat("cccccccc-2222-4333-8444-555555555555", "one")}
	gitRun(t, main, "rm", "-q", "a.txt")
	r.commit()
	return r
}

const tenLines = "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"

// Out and back again and out: each a commit on top, nothing rewritten, what isn't committed stays.
func TestUndo(t *testing.T) {
	r := undoRig(t)
	r.put("a.txt", tenLines)
	r.put("old.txt", "old\n")
	r.put("bin", "\x00\x01")
	r.commit()
	r.put("a.txt", strings.Replace(tenLines, "2\n", "two\n", 1))
	os.Remove(filepath.Join(r.dir, "old.txt"))
	r.put("sub/new.txt", "new\n")
	c1 := r.commit()
	r.put("a.txt", strings.Replace(tenLines, "2\n", "TWO\n", 1))
	r.put("bin", "\x00\x02")
	os.Chmod(filepath.Join(r.dir, "bin"), 0o755)
	c2 := r.commit()
	r.task(r.own(c2, c1))
	// Others have gone on, in one of the files too, and something isn't committed.
	r.put("a.txt", strings.Replace(strings.Replace(tenLines, "2\n", "TWO\n", 1), "9\n", "nine\n", 1))
	r.put("theirs.txt", "theirs\n")
	r.commit()
	r.put("a.txt", read(filepath.Join(r.dir, "a.txt"))+"mine\n")
	r.put("open.txt", "not committed\n")
	before := r.git("rev-parse", "HEAD")

	v := r.view()
	if v["files"] != 4.0 || v["why"] != nil || v["back"] != nil || len(v["kept"].([]any)) != 1 || v["pushed"] != nil {
		t.Fatal(v)
	}
	if r.git("rev-parse", "HEAD") != before {
		t.Fatal("the look changed something")
	}
	r.undo(map[string]any{}, "done")
	r.undo(map[string]any{}, "done") // the same request again
	r.has("a.txt", strings.Replace(tenLines, "9\n", "nine\n", 1)+"mine\n")
	r.has("old.txt", "old\n")
	r.has("bin", "\x00\x01")
	r.has("theirs.txt", "theirs\n")
	r.has("open.txt", "not committed\n")
	if there(filepath.Join(r.dir, "sub/new.txt")) {
		t.Fatal("what it added is still there")
	}
	if st, _ := os.Stat(filepath.Join(r.dir, "bin")); st.Mode()&0o100 != 0 {
		t.Fatal("still may be run")
	}
	if s := r.git("status", "--porcelain"); s != "M a.txt\n?? open.txt" && s != " M a.txt\n?? open.txt" {
		t.Fatalf("%q", s)
	}
	if r.git("rev-parse", "HEAD~1") != before || !strings.Contains(r.git("log", "-1", "--format=%B"), "Undoes: hgm-aaaaaa") {
		t.Fatal(r.git("log", "-3"))
	}
	d := r.c.doneTodos[0]
	if d.forApp().Undone == 0 || d.forApp().Undos != nil || d.short().Undone == 0 || d.Events[len(d.Events)-1].Kind != evUndone || d.Undoing != nil {
		t.Fatalf("%+v", d)
	}
	if s := r.c.tasksSince(9, 0, 9, 99); !strings.Contains(s, "taken out of the project") {
		t.Fatal(s)
	}

	if v = r.view(); v["back"] != true || v["files"] != 4.0 {
		t.Fatal(v)
	}
	r.undo(map[string]any{"back": true}, "done")
	r.has("a.txt", strings.Replace(strings.Replace(tenLines, "2\n", "TWO\n", 1), "9\n", "nine\n", 1)+"mine\n")
	r.has("bin", "\x00\x02")
	r.has("sub/new.txt", "new\n")
	if d = r.c.doneTodos[0]; d.undone() || d.Events[len(d.Events)-1].Kind != evReturned {
		t.Fatal(d.Events)
	}
	r.undo(map[string]any{}, "done")
	r.has("bin", "\x00\x01")
	if n := r.git("rev-list", "--count", before+"..HEAD"); n != "3" {
		t.Fatal(n)
	}

	// Gone on with after that: what it brought then is what can be taken out.
	r.put("again.txt", "again\n")
	r.git("add", "again.txt")
	r.git("commit", "-q", "-m", "again")
	c3 := Commit{Hash: r.git("rev-parse", "--short", "HEAD"), Subject: "again"}
	r.c.doneTodos[0].Runs = append(r.c.doneTodos[0].Runs, r.own(c3))
	if v = r.view(); v["back"] != nil || v["files"] != 1.0 {
		t.Fatal(v)
	}
}

// Where it doesn't come apart nothing is touched, and it's said why.
func TestUndoCant(t *testing.T) {
	r := undoRig(t)
	r.put("a.txt", tenLines)
	r.commit()
	r.put("a.txt", strings.Replace(tenLines, "2\n", "two\n", 1))
	r.put("dir", "a file\n")
	c := r.commit()
	why := func(want string, clash ...any) {
		t.Helper()
		v := r.view()
		got, _ := v["clash"].([]any)
		if v["why"] != want || !slices.Equal(got, clash) {
			t.Fatal(v)
		}
		head, status := r.git("rev-parse", "HEAD"), r.git("status", "--porcelain")
		if want != undoNothing {
			r.undo(map[string]any{}, "409")
		}
		if r.git("rev-parse", "HEAD") != head || r.git("status", "--porcelain") != status || r.c.doneTodos[0].Undoing != nil || r.c.doneTodos[0].undone() {
			t.Fatal("something changed")
		}
	}
	r.task(r.own())
	why(undoNothing)
	r.task(TaskRun{Started: 1, Ended: 2, Repos: []RepoMark{{Path: "repos/site", Copy: 1, Branch: "main", Unfinished: []BranchWork{{Name: "hgm-aaaaaa", Commits: []Commit{c}}}}}})
	why(undoNothing)
	r.task(r.own(Commit{Hash: "deadbeef"}))
	why(undoNothing)
	r.task(r.own(c, Commit{Hash: "deadbeef"}))
	why(undoGone)

	// Not committed, in the same line; then committed.
	r.task(r.own(c))
	r.put("a.txt", strings.Replace(tenLines, "2\n", "zwei\n", 1))
	why(undoOpen, "a.txt")
	r.commit()
	why(undoChanged, "a.txt")
	r.git("reset", "-q", "--hard", c.Hash)

	// A commit of two tasks.
	r.c.doneTodos = append(r.c.doneTodos, Todo{ID: "B", Key: "hgm-bbbbbb", Text: "b", Done: 1, Runs: []TaskRun{r.own(c)}})
	why(undoShared, "hgm-bbbbbb")

	// In the folder itself, with a commit that names no task.
	in := r.own(c)
	in.Repos[0].Copy = 0
	r.task(in)
	why(undoMixed)

	// In the middle of the user's own merge.
	r.task(r.own(c))
	r.git("switch", "-q", "-c", "side", "HEAD~1")
	r.put("a.txt", strings.Replace(tenLines, "2\n", "zwei\n", 1))
	r.commit()
	r.git("switch", "-q", "main")
	git(r.dir, "merge", "side")
	why(undoBusy)
	r.git("merge", "--abort")

	// On another branch meanwhile: only the project's own moves, the folder stays.
	r.git("switch", "-q", "side")
	was := read(filepath.Join(r.dir, "a.txt"))
	r.undo(map[string]any{}, "done")
	r.has("a.txt", was)
	if r.git("show", "main:a.txt")+"\n" != tenLines || r.git("status", "--porcelain") != "" {
		t.Fatal(r.git("show", "main:a.txt"))
	}

	// Taken out by hand: there's nothing left of it.
	r.git("switch", "-q", "main")
	r.git("revert", "--no-edit", "HEAD")
	c2 := Commit{Hash: r.git("rev-parse", "--short", "HEAD")}
	r.git("revert", "--no-edit", "HEAD")
	r.task(r.own(c2))
	why(undoNothing)
	// A file where there's a folder now.
	r.put("x", "file\n")
	c3 := r.commit()
	os.Remove(filepath.Join(r.dir, "x"))
	c4 := r.commit()
	_ = c3
	r.put("x/y", "theirs\n")
	r.commit()
	r.task(r.own(c4))
	why(undoChanged, "x/y")
}

// It was done, but the server ended before the task knew.
func TestUndoCutOff(t *testing.T) {
	r := undoRig(t)
	r.put("a.txt", "a\n")
	r.commit()
	r.put("a.txt", "b\n")
	r.task(r.own(r.commit()))
	r.undo(map[string]any{}, "done")
	head := r.git("rev-parse", "HEAD")
	r.c.doneTodos[0].Undos = nil
	r.c.doneTodos[0].Undoing = &Undoing{At: 1}
	r.c.stepUndos()
	if d := r.c.doneTodos[0]; !d.undone() || d.Undoing != nil || r.git("rev-parse", "HEAD") != head {
		t.Fatalf("%+v", d)
	}
}

// While a task merges it waits, and goes before the next one; the agent does what the app can't.
func TestUndoInTurn(t *testing.T) {
	r, main := twoRig(t)
	r.add("A", "B", "C")
	r.doing("A", "B")
	a, b := r.room("A").projectDir(), r.room("B").projectDir()
	key := r.todo("A").Key
	commit(t, a, "a2.txt", "a\n", "from A\n\nTask: "+key)
	r.mustSay("A", "merge", "", "your turn")
	r.mustSay("A", "land", "", "Merged into main")
	r.reportIn("A", "done", "ready")
	r.doneTodo("A")

	commit(t, b, "b2.txt", "b\n", "from B\n\nTask: "+r.todo("B").Key)
	r.mustSay("B", "merge", "", "your turn")
	gitRun(t, b, "rebase", "-q", "main")
	undo := func(body map[string]any) string {
		t.Helper()
		status, resp := callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + r.c.meta.ID + "/undotodo", Body: mustJSON(body)})
		s, _ := asMap(t, resp)["state"].(string)
		if status != 200 {
			t.Fatal(status, resp)
		}
		return s
	}
	if s := undo(map[string]any{"id": "A"}); s != "waits" || !there(filepath.Join(main, "a2.txt")) {
		t.Fatal(s)
	}
	if s := undo(map[string]any{"id": "A", "drop": true}); s != "dropped" || r.doneTodo("A").Undoing != nil {
		t.Fatal(s)
	}
	undo(map[string]any{"id": "A"})
	r.mustSay("B", "land", "", "Merged into main")
	r.c.autoStep()
	if !there(filepath.Join(main, "a2.txt")) {
		t.Fatal("undone while B still has its turn")
	}
	r.reportIn("B", "done", "ready")
	r.doneTodo("B")
	r.c.autoStep()
	if there(filepath.Join(main, "a2.txt")) || !there(filepath.Join(main, "b2.txt")) || !r.doneTodo("A").undone() {
		t.Fatal("not undone after B's turn")
	}

	// Its agent puts them back.
	if s := undo(map[string]any{"id": "A", "back": true, "agent": true, "text": "Put it back", "client_id": "c1"}); s != "agent" {
		t.Fatal(s)
	}
	if s := undo(map[string]any{"id": "A", "back": true, "agent": true, "text": "Put it back", "client_id": "c1"}); s != "agent" {
		t.Fatal(s)
	}
	r.doing("A", "C")
	r.got("Returns: " + key)
	a = r.room("A").projectDir()
	commit(t, a, "a2.txt", "a\n", "back\n\nTask: "+key+"\nReturns: "+key)
	r.mustSay("A", "merge", "", "your turn")
	r.mustSay("A", "land", "", "Merged into main")
	r.reportIn("A", "done", "it's back")
	d := r.doneTodo("A")
	if d.undone() || len(d.Undos) != 2 || d.Undos[1].By != byAgent || !d.Undos[1].Back || d.Undoing != nil {
		t.Fatalf("%+v", d.Undos)
	}
}

// Those that go on from it are named, one after another.
func TestUndoBuiltOn(t *testing.T) {
	r := undoRig(t)
	r.put("a.txt", "a\n")
	r.commit()
	r.put("a.txt", "b\n")
	r.task(r.own(r.commit()))
	r.put("b.txt", "b\n")
	b := r.commit()
	r.c.doneTodos = append(r.c.doneTodos,
		Todo{ID: "B", Key: "hgm-bbbbbb", Title: "Next", Done: 1, Continues: &Continued{ID: "A"}, Runs: []TaskRun{r.own(b)}},
		Todo{ID: "C", Key: "hgm-cccccc", Title: "Only looked", Done: 1, Continues: &Continued{ID: "A"}})
	r.c.todos = []Todo{{ID: "D", Key: "hgm-dddddd", Title: "To do", Follows: true, Ready: true, Continues: &Continued{ID: "B"}}}
	if s := string(mustJSON(r.view()["next"])); !strings.Contains(s, "hgm-bbbbbb") || !strings.Contains(s, "hgm-dddddd") || strings.Contains(s, "hgm-cccccc") {
		t.Fatal(s)
	}
}
