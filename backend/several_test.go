package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAtOnceBefore(t *testing.T) {
	for in, want := range map[string]int{`{"two":true,"jobs":[]}`: 2, `{"two":false}`: 1, `{}`: 1, `{"at_once":3,"two":true}`: 3, `{"at_once":9}`: 3, `{"at_once":1,"two":true}`: 1} {
		var a Auto
		if err := json.Unmarshal([]byte(in), &a); err != nil || a.AtOnce != want {
			t.Errorf("%s: %d, %v", in, a.AtOnce, err)
		}
	}
}

func (r *autoRig) atOnce() (int, bool) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.c.auto().AtOnce, r.c.auto().Two
}

func TestThreeAtOnce(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	for _, n := range []int{0, 4} {
		if r.call("POST", "auto", map[string]any{"at_once": n}) == 200 {
			t.Fatal(n, "was taken")
		}
	}
	if r.call("POST", "auto", map[string]any{"at_once": 3}) != 200 {
		t.Fatal("not set")
	}
	r.add("A", "B", "C", "D")
	r.doing("A", "B", "C")
	r.got("Up to 3 are done at once")
	dirs := []string{r.room("A").projectDir(), r.room("B").projectDir(), r.room("C").projectDir()}
	slices.Sort(dirs)
	if len(slices.Compact(slices.Clone(dirs))) != 3 {
		t.Fatal(dirs)
	}
	// They get the turn in the order they asked.
	r.mustSay("B", "merge", "", "your turn")
	r.mustSay("C", "merge", "", "in line")
	r.mustSay("A", "merge", "", "in line")
	r.idle("C")
	r.idle("A")
	// An older app's switch: on leaves the number as it is.
	r.call("POST", "auto", map[string]any{"two": true})
	if n, two := r.atOnce(); n != 3 || !two {
		t.Fatal(n, two)
	}
	r.call("POST", "auto", map[string]any{"at_once": 2})
	r.reportIn("B", "done", "nothing to change")
	waitFor(t, "C's turn", func() bool { return r.stage("C") == mergeNow })
	if r.stage("A") != mergeWaits {
		t.Fatal("A overtook C")
	}
	r.c.mu.Lock()
	if n := r.c.doing(false); n != 2 {
		t.Fatal("D didn't wait:", n)
	}
	r.c.mu.Unlock()
	r.reportIn("C", "done", "nothing to change")
	r.doing("A", "D") // A has its turn
}

func parallel(chat, number, how, text string) (string, error) {
	return handleLocal(localRequest{Cmd: "parallel", Chat: chat, Key: number, To: how, Text: text})
}

func TestParallelCommand(t *testing.T) {
	r := newAutoRig(t)
	main, id := r.c.projectDir(), r.c.meta.ID
	if out, err := parallel(id, "", "", ""); err != nil || !strings.Contains(out, "one at a time") || !strings.Contains(out, "isn't in git") {
		t.Fatal(out, err)
	}
	if _, err := parallel(id, "2", "rules", "- a"); err == nil || r.c.meta.TaskRules != "" {
		t.Fatal("set without git", err)
	}
	makeRepo(t, main)
	if out, err := parallel(id, "2", "rules", "- the db: hegemon use one-db -- <command>"); err != nil || !strings.Contains(out, "Up to 2") || !strings.Contains(out, "one-db") {
		t.Fatal(out, err)
	}
	r.c.mu.Lock()
	note, _ := r.c.tasksNote()
	r.c.mu.Unlock()
	if !strings.Contains(note, "one-db") || !strings.Contains(note, "up to 2 tasks") {
		t.Fatal(note)
	}
	r.add("A")
	r.doing("A")
	r.got("one-db")
	room := r.room("A").meta.ID
	if out, err := parallel(room, "", "", ""); err != nil || !strings.Contains(out, "one-db") {
		t.Fatal("a task can't see them", err)
	}
	if _, err := parallel(room, "3", "", ""); err == nil {
		t.Fatal("a task changed the number")
	}
	if _, err := parallel(id, "1", "", ""); err != nil || r.c.meta.TaskRules == "" {
		t.Fatal("the rules went with the number", err)
	}
	if out, err := parallel(id, "", "no-rules", ""); err != nil || r.c.meta.TaskRules != "" || !strings.Contains(out, "go on as they began") {
		t.Fatal(out, err)
	}
	if _, err := parallel(id, "", "rules", strings.Repeat("x", maxRules+1)); err == nil {
		t.Fatal("rules of any length")
	}
}

// shop is a project of two repositories with files beside them.
func shop(t *testing.T, main string) {
	makeRepo(t, filepath.Join(main, "api"))
	makeRepo(t, filepath.Join(main, "apps", "web"))
	write(t, filepath.Join(main, "NOTES.md"), "one\ntwo\nthree\nfour\nfive\n")
	write(t, filepath.Join(main, "bin", "run.sh"), "#!/bin/sh\n")
	os.Chmod(filepath.Join(main, "bin", "run.sh"), 0o755)
	write(t, filepath.Join(main, ".env"), "PORT=3000\n")
	write(t, filepath.Join(main, "node_modules", "x", "i.js"), "x")
	write(t, filepath.Join(main, "dump.sql"), strings.Repeat("x", bringMost+1))
}

func shopRig(t *testing.T) string {
	focusSetup(t)
	main := filepath.Join(conf().ProjectsDir, "one")
	shop(t, main)
	return main
}

func TestSeveralOpen(t *testing.T) {
	main := shopRig(t)
	if why := cantCopyDir(main); why != "" {
		t.Fatal(why)
	}
	w := workIn(t, main, 1, "hgm-aaaaaa")
	for _, p := range []string{"api", "apps/web"} {
		if d := filepath.Join(w.Dir, p); gitBranch(d) != "hgm-aaaaaa" || read(filepath.Join(d, ".env")) == "" {
			t.Fatal(p, gitBranch(d))
		}
	}
	st, err := os.Stat(filepath.Join(w.Dir, "bin", "run.sh"))
	if err != nil || st.Mode()&0o100 == 0 || read(filepath.Join(w.Dir, ".env")) == "" || there(filepath.Join(w.Dir, "node_modules")) || !slices.Equal(w.Left, []string{"dump.sql"}) || w.Resumed {
		t.Fatalf("%v %+v", err, w)
	}
	if realPath(outOfCopy(filepath.Join(w.Dir, "bin"))) != realPath(filepath.Join(main, "bin")) || realPath(outOfCopy(filepath.Join(w.Dir, "api"))) != realPath(filepath.Join(main, "api")) {
		t.Fatal("secrets would be looked for in", outOfCopy(filepath.Join(w.Dir, "bin")))
	}

	// Another task takes the copy: nothing of the first one's is there, and it's all back later, in another.
	commit(t, filepath.Join(w.Dir, "api"), "b.txt", "half\n", "half of it")
	write(t, filepath.Join(w.Dir, "apps/web/a.txt"), "changed\n")
	write(t, filepath.Join(w.Dir, "NOTES.md"), "mine\n")
	write(t, filepath.Join(w.Dir, "new.md"), "new\n")
	os.Remove(filepath.Join(w.Dir, "bin/run.sh"))
	makeRepo(t, filepath.Join(w.Dir, "cli"))
	write(t, filepath.Join(main, "later.md"), "later\n")
	o := workIn(t, main, 1, "hgm-bbbbbb")
	if o.Resumed || read(filepath.Join(o.Dir, "NOTES.md")) != read(filepath.Join(main, "NOTES.md")) || there(filepath.Join(o.Dir, "new.md")) || !there(filepath.Join(o.Dir, "bin/run.sh")) ||
		there(filepath.Join(o.Dir, "cli")) || there(filepath.Join(o.Dir, "api/b.txt")) || read(filepath.Join(o.Dir, "later.md")) != "later\n" || notLanded(o) != nil {
		t.Fatal("the other task sees unfinished work", notLanded(o))
	}
	w = workIn(t, main, 2, "hgm-aaaaaa")
	if !w.Resumed || read(filepath.Join(w.Dir, "NOTES.md")) != "mine\n" || read(filepath.Join(w.Dir, "new.md")) != "new\n" || there(filepath.Join(w.Dir, "bin/run.sh")) ||
		read(filepath.Join(w.Dir, "cli/a.txt")) != "one\n" || read(filepath.Join(w.Dir, "api/b.txt")) != "half\n" || read(filepath.Join(w.Dir, "apps/web/a.txt")) != "changed\n" {
		t.Fatal("its work isn't back")
	}
	if isDir(parkedDir(main, "hgm-aaaaaa")) {
		t.Fatal("it's still put aside too")
	}
	// Opened again as it is, nothing changes.
	if w = workIn(t, main, 2, "hgm-aaaaaa"); read(filepath.Join(w.Dir, "NOTES.md")) != "mine\n" || there(filepath.Join(w.Dir, "bin/run.sh")) {
		t.Fatal("lost by opening again")
	}
}

func TestSeveralLand(t *testing.T) {
	main := shopRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	api, web := filepath.Join(w.Dir, "api"), filepath.Join(w.Dir, "apps/web")
	commit(t, api, "b.txt", "b\n", "b")
	commit(t, web, "c.txt", "c\n", "c")
	write(t, filepath.Join(w.Dir, "NOTES.md"), "one\ntwo\nthree\nfour\nfive, mine\n")
	write(t, filepath.Join(w.Dir, ".env"), "PORT=3001\n")
	write(t, filepath.Join(w.Dir, "new.md"), "new\n")
	os.Remove(filepath.Join(w.Dir, "bin/run.sh"))
	apiMain, webMain := filepath.Join(main, "api"), filepath.Join(main, "apps/web")
	stays := func(what, says string) {
		t.Helper()
		a, b, n := gitHead(apiMain), gitHead(webMain), read(filepath.Join(main, "NOTES.md"))
		if _, _, err := land(w); err == nil || !strings.Contains(err.Error(), says) {
			t.Fatalf("%s: %v", what, err)
		}
		if gitHead(apiMain) != a || gitHead(webMain) != b || read(filepath.Join(main, "NOTES.md")) != n {
			t.Fatal(what, ": something moved")
		}
	}
	if err := notLanded(w); err == nil || !strings.Contains(err.Error(), "api: ") || !strings.Contains(err.Error(), "apps/web: ") || !strings.Contains(err.Error(), "new.md") || strings.Contains(err.Error(), ".env") {
		t.Fatal(err)
	}
	// Whatever is wrong with one, neither moves.
	write(t, filepath.Join(web, "loose.txt"), "x")
	stays("not committed in one", "loose.txt")
	os.Remove(filepath.Join(web, "loose.txt"))
	commit(t, web, "a.txt", "mine\n", "a")
	write(t, filepath.Join(webMain, "a.txt"), "the user's\n")
	stays("the user's change in the way in one", "a.txt")
	gitRun(t, webMain, "checkout", "-q", "a.txt")
	makeRepo(t, filepath.Join(w.Dir, "cli"))
	stays("a repository made here", "worktree add")
	os.RemoveAll(filepath.Join(w.Dir, "cli"))
	write(t, filepath.Join(w.Dir, "large.bin"), strings.Repeat("y", bringMost+1))
	stays("too large", "large.bin")
	os.Remove(filepath.Join(w.Dir, "large.bin"))
	// The same line of the notes changed in both.
	write(t, filepath.Join(main, "NOTES.md"), "ONE\ntwo\nthree\nfour\nfive, theirs\n")
	stays("the notes changed in both", "NOTES.md")
	if s := read(filepath.Join(w.Dir, "NOTES.md")); !strings.Contains(s, "five, mine") || !strings.Contains(s, "five, theirs") || !strings.HasPrefix(s, "ONE\n") {
		t.Fatal(s)
	}
	stays("still marked", "NOTES.md")
	write(t, filepath.Join(w.Dir, "NOTES.md"), "ONE\ntwo\nthree\nfour\nfive, both\n")
	// A change elsewhere in them meanwhile comes in by itself.
	write(t, filepath.Join(main, "NOTES.md"), "ONE!\ntwo\nthree\nfour\nfive, theirs\n")
	done, files, err := land(w)
	if err != nil || len(done) != 2 || !slices.Equal(files, []string{"NOTES.md", "bin/run.sh", "new.md"}) {
		t.Fatal(done, files, err)
	}
	if read(filepath.Join(main, "NOTES.md")) != "ONE!\ntwo\nthree\nfour\nfive, both\n" || read(filepath.Join(main, "new.md")) != "new\n" || there(filepath.Join(main, "bin/run.sh")) ||
		read(filepath.Join(main, ".env")) != "PORT=3000\n" || read(filepath.Join(apiMain, "b.txt")) != "b\n" || read(filepath.Join(webMain, "a.txt")) != "mine\n" {
		t.Fatal("not all is in", read(filepath.Join(main, "NOTES.md")))
	}
	if was, _ := filepath.Glob(filepath.Join(keptDir(main), "was", "*", "bin", "run.sh")); len(was) != 1 {
		t.Fatal("the removed file isn't kept")
	}
	if err := notLanded(w); err != nil {
		t.Fatal(err)
	}
	tidyCopy(w)
	if hasBranch(w.Repos, "hgm-aaaaaa") || looseAt(main, 1).owner() != "" {
		t.Fatal("not tidied")
	}
}

// A repository inside another, which ignores it.
func TestSeveralInside(t *testing.T) {
	main := gitRig(t)
	makeRepo(t, filepath.Join(main, "site"))
	if why := cantCopyDir(main); !strings.Contains(why, "gitignore") {
		t.Fatal(why)
	}
	commit(t, main, ".gitignore", ".env\nbuild/\n*.log\nsite/\n", "ignore")
	if why := cantCopyDir(main); why != "" {
		t.Fatal(why)
	}
	w := workIn(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Dir, "b.txt", "b\n", "b")
	commit(t, filepath.Join(w.Dir, "site"), "s.txt", "s\n", "s")
	if done, _, err := land(w); err != nil || len(done) != 2 || read(filepath.Join(main, "site/s.txt")) != "s\n" || read(filepath.Join(main, "b.txt")) != "b\n" {
		t.Fatal(done, err)
	}
	if cantCopyDir(t.TempDir()) == "" {
		t.Fatal("without git")
	}
}

// All of it with the queue: the commits by repository, a report only when everything is in, a renamed project.
func TestSeveralTasks(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	shop(t, main)
	if r.call("POST", "auto", map[string]any{"at_once": 2}) != 200 {
		t.Fatal("not set")
	}
	r.add("A", "B", "C")
	r.doing("A", "B")
	r.got("It holds several git repositories")
	a, b := r.room("A").projectDir(), r.room("B").projectDir()
	commit(t, filepath.Join(a, "api"), "x.txt", "a\n", "A in api\n\nTask: "+r.todo("A").Key)
	commit(t, filepath.Join(a, "apps/web"), "x.txt", "a\n", "A in web\n\nTask: "+r.todo("A").Key)
	write(t, filepath.Join(a, "NOTES.md"), "zero\n"+read(filepath.Join(a, "NOTES.md")))
	commit(t, filepath.Join(b, "api"), "y.txt", "b\n", "B in api")
	if _, err := r.say("A", "done", "ready"); err == nil {
		t.Fatal("done before it's merged")
	}
	r.mustSay("A", "merge", "", "your turn")
	r.mustSay("B", "merge", "", "in line")
	r.idle("B")
	r.mustSay("A", "land", "", "1 commit in api; 1 commit in apps/web")
	r.reportIn("A", "done", "ready")
	w := r.doneTodo("A").work()
	if len(w.Parts) != 2 || w.Parts[0].Repo != "api" || w.Parts[1].Repo != "apps/web" || w.Parts[1].Commits[0].Subject != "A in web" {
		t.Fatalf("%+v", w)
	}
	r.doing("B", "C")
	r.got("main in api has 1 commits you don't have")
	gitRun(t, filepath.Join(b, "api"), "rebase", "-q", "main")
	if _, err := r.say("B", "land", ""); err != nil { // web has nothing of its own: it may stay behind
		t.Fatal(err)
	}
	r.reportIn("B", "done", "ready")
	write(t, filepath.Join(r.room("C").projectDir(), "NOTES.md"), "C's\n")
	r.mustSay("C", "merge", "", "your turn")
	if _, err := r.say("C", "done", "ready"); err == nil || !strings.Contains(err.Error(), "NOTES.md") {
		t.Fatal("done with the notes not in", err)
	}
	gitRun(t, filepath.Join(r.room("C").projectDir(), "api"), "switch", "-q", "--detach")
	// Stopped, and they go one at a time again: it's told where its work is.
	gitRun(t, filepath.Join(r.room("C").projectDir(), "api"), "switch", "-q", r.todo("C").Key)
	r.call("POST", "auto", map[string]any{"at_once": 1})
	r.lineIn(r.room("C"), turnDone)
	r.c.roomTurnEnded("C", "", true)
	r.call("POST", "starttodo", map[string]any{"id": "C"})
	r.doing("C")
	r.got("what you changed in no repository is in " + parkedDir(main, r.todo("C").Key))
	r.reportIn("C", "done", "ok")
	r.doneTodo("C")
	if r.call("POST", "rename", map[string]any{"name": "uno"}) != 200 {
		t.Fatal("not renamed")
	}
	to := filepath.Join(filepath.Dir(main), "uno")
	if len(copiesOf(to)) != 2 || !isDir(filepath.Join(keptDir(to), "1", "base")) || isDir(keptDir(main)) {
		t.Fatal("the copies didn't follow", copiesOf(to))
	}
	r.call("POST", "auto", map[string]any{"at_once": 2})
	r.add("D")
	r.doing("D")
}
