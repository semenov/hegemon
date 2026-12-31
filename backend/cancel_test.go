package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func (r *autoRig) cancel(id, reason string) {
	r.t.Helper()
	if r.call("POST", "canceltodo", map[string]any{"id": id, "reason": reason}) != 200 {
		r.t.Fatal("not cancelled: " + id)
	}
	x := r.todo(id)
	if !x.Cancelled || x.Done == 0 || x.Running || x.Skipped != "" || x.Result != reason {
		r.t.Fatalf("%+v", x)
	}
}

func (r *autoRig) restore(id string) {
	r.t.Helper()
	if r.call("POST", "restoretodo", map[string]any{"id": id}) != 200 {
		r.t.Fatal("not returned to work: " + id)
	}
}

// cleared waits until a cancelled one's session and copy are free: as long as the server itself gives a long command to end
// (runsEnded), and git after it. waitFor's two seconds were too few on a busy Mac.
func (r *autoRig) cleared() {
	r.t.Helper()
	for end := time.Now().Add(runnerKill + 10*time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		r.c.mu.Lock()
		n := r.c.clearing
		r.c.mu.Unlock()
		if n == 0 {
			return
		}
	}
	r.t.Fatal("never: cleared")
}

func (r *autoRig) story(id string) string {
	var out []string
	for _, e := range r.todo(id).Events {
		out = append(out, e.Kind)
	}
	return strings.Join(out, " ")
}

// One that waits for its turn, and one that continues it.
func TestCancelWaiting(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B", "C", "D")
	r.call("PATCH", "todos", map[string]any{"id": "B", "follows": true})
	r.call("PATCH", "todos", map[string]any{"id": "C", "follows": true})
	r.cancel("A", "not needed")
	if r.call("POST", "canceltodo", map[string]any{"id": "A"}) != 200 { // the same request again
		t.Fatal("once more")
	}
	if n := r.todo("A"); strings.Count(r.story("A"), evCancelled) != 1 || n.Was == nil || !n.Was.Auto || n.Was.Text != "" {
		t.Fatalf("%+v", n)
	}
	b := r.todo("B")
	if b.Lost == nil || b.Lost.Key != r.todo("A").Key || !b.Lost.Auto || b.Auto || b.Follows || !r.todo("C").Follows {
		t.Fatalf("%+v", b)
	}
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("D|B,C,D|true") // not B, which made sense only after A
	for _, path := range []string{"starttodo", "answertodo"} {
		if s := r.call("POST", path, map[string]any{"id": "A", "text": "go on"}); s != 409 {
			t.Fatal(path, s)
		}
	}
	// Back, with what was to continue it after it again.
	r.restore("A")
	if a, b := r.todo("A"), r.todo("B"); a.Cancelled || !a.Auto || a.Done > 0 || a.Result != "" || a.Was != nil || b.Lost != nil || !b.Follows || !b.Auto {
		t.Fatalf("%+v\n%+v", a, b)
	}
	if r.call("POST", "restoretodo", map[string]any{"id": "A"}) != 200 {
		t.Fatal("once more")
	}
	r.want("D|D,A,B,C|true")
	r.report("done", "d")
	r.want("A|A,B,C|true")
	r.got("It had been cancelled")
	r.got("not needed")
	r.report("done", "a")
	r.want("B|B,C|true")
	if r.call("POST", "canceltodo", map[string]any{"id": "A"}) != 409 {
		t.Fatal("a done one was cancelled")
	}
	// B alone after all: Start forgets what it was to continue.
	r.report("done", "b")
	r.want("C|C|true")
	r.report("done", "c")
	r.held("E", "F")
	r.call("PATCH", "todos", map[string]any{"id": "F", "follows": true})
	r.cancel("E", "")
	r.call("POST", "starttodo", map[string]any{"id": "F"})
	r.want("F|F|false")
	if r.todo("F").Lost != nil {
		t.Fatal("still lost")
	}
	r.restore("E")
	if f := r.todo("F"); f.Follows || !f.Running {
		t.Fatalf("%+v", f)
	}
}

// In the project's folder itself: what it changed there stays, and it's said.
func TestCancelInFolder(t *testing.T) {
	r := newAutoRig(t)
	r.add("A", "B")
	r.want("A|A,B|true")
	room := r.room("A")
	r.cancel("A", "another way")
	r.want("B|B|true")
	r.cleared()
	room.mu.Lock()
	if room.proc != nil || room.busy() {
		t.Error("its session goes on")
	}
	room.mu.Unlock()
	a := r.todo("A")
	if a.Left != leftInFolder || a.lastHow() != "cancelled" || a.Runs[0].Ended == 0 || !strings.Contains(a.cancelNote(true, nil, nil), "in the project's folder itself") {
		t.Fatalf("%+v", a)
	}
	r.restore("A")
	r.report("done", "b")
	r.want("A|A|true")
	if r.room("A") != room {
		t.Fatal("another session")
	}
	r.got("is wanted after all")
	if x := r.todo("A"); x.Left != "" {
		t.Fatalf("%+v", x)
	}
}

// In a copy: the copy goes to the next, the work stays on the branch and comes back with it.
func TestCancelInCopy(t *testing.T) {
	r, main := twoRig(t)
	r.add("A", "B", "C")
	r.doing("A", "B")
	k, dir := r.keys("A", "B", "C"), r.room("A").projectDir()
	commit(t, dir, "a", "a", "half of A\n\nTask: "+k[0])
	write(t, filepath.Join(dir, "loose"), "not committed")
	r.cancel("A", "")
	r.doing("B", "C")
	if d := r.room("C").projectDir(); d != dir || read(filepath.Join(d, "loose")) != "" || gitBranch(d) != k[2] {
		t.Fatal(d, gitBranch(d))
	}
	if s := gitRun(t, main, "show", k[0]+":loose"); !strings.Contains(s, "not committed") {
		t.Fatal(s)
	}
	r.cleared()
	if s := subjects(r.todo("A")); !strings.Contains(s, "half of A") || !strings.Contains(s, k[0]+":") {
		t.Fatal(s)
	}
	if read(filepath.Join(main, "a")) != "" {
		t.Fatal("it's in the project")
	}
	r.reportIn("B", "done", "nothing to do")
	r.restore("A")
	r.doing("A", "C")
	if d := r.room("A").projectDir(); gitBranch(d) != k[0] || read(filepath.Join(d, "a")) != "a" || read(filepath.Join(d, "loose")) != "not committed" {
		t.Fatal(d)
	}
	// With nothing done, no branch stays.
	r.cancel("C", "")
	r.cleared()
	if hasBranch(main, k[2]) {
		t.Fatal("an empty branch")
	}
}

// Its long command (long.go) ends before the copy is another's, whether the task waits for it or not.
func TestCancelWithCommand(t *testing.T) {
	r, main := longRig(t, "A", "B", "C")
	key, dir := r.keys("A")[0], r.room("A").projectDir()
	// It writes once more when it's told to end: into its own copy still.
	l := r.run("A", "cd '"+dir+"'; trap 'sleep 1; echo late > late.txt; exit 1' TERM; echo on > on.txt; while :; do sleep 0.1; done", false)
	r.mustSay("A", "wait", "", "This copy stays yours")
	r.idle("A")
	r.doing("B")
	waitFor(t, "it runs", func() bool { return read(filepath.Join(dir, "on.txt")) != "" })
	if !r.parked("A") {
		t.Fatal("A doesn't wait")
	}
	r.cancel("A", "not needed")
	r.cleared()
	r.ended("A", "stopped")
	if longAlive(l.Run.Folder) || r.c.expects("A") || r.todo("A").Holds != 0 {
		t.Fatalf("%+v", r.todo("A"))
	}
	for _, f := range []string{"on.txt", "late.txt"} {
		if gitRun(t, main, "show", key+":"+f) == "" {
			t.Fatal(f + " isn't on its branch")
		}
	}
	r.c.mu.Lock()
	held := r.c.heldCopies("")
	r.c.mu.Unlock()
	if len(held) > 0 {
		t.Fatal(held)
	}

	// At work, not waiting yet.
	r.run("B", "sleep 60", false)
	r.cancel("B", "")
	r.cleared()
	r.ended("B", "stopped")
	r.doing("C")
	r.restore("A")
	r.reportIn("C", "done", "ok")
	r.doing("A")
	r.got("A long command that it had left running was stopped then")
	if read(filepath.Join(r.room("A").projectDir(), "late.txt")) != "late\n" {
		t.Fatal("not from where it stopped")
	}
}

// What it has merged stays, its turn to merge goes to the next.
func TestCancelMerging(t *testing.T) {
	r, main := twoRig(t)
	r.add("A", "B")
	r.doing("A", "B")
	k := r.keys("A", "B")
	commit(t, r.room("A").projectDir(), "a", "a", "first of A\n\nTask: "+k[0])
	r.mustSay("A", "merge", "", "your turn")
	r.mustSay("A", "land", "", "Merged")
	commit(t, r.room("A").projectDir(), "a2", "a", "second of A\n\nTask: "+k[0])
	r.mustSay("A", "merge", "", "your turn")
	r.mustSay("B", "merge", "", "in line")
	r.idle("B")
	r.cancel("A", "enough")
	r.got("your turn to merge")
	r.cleared()
	if s := subjects(r.todo("A")); s != ":first of A|"+k[0]+":second of A" && s != ":first of A,"+k[0]+":second of A" {
		t.Fatal(s)
	}
	if read(filepath.Join(main, "a")) != "a" || !strings.Contains(r.todo("A").cancelNote(true, nil, nil), "What it had merged stays (1 commit)") {
		t.Fatal("what was merged is gone, or isn't told of")
	}
}

// One that waits for the user: the question is there again when it's back.
func TestCancelBlocked(t *testing.T) {
	r := newAutoRig(t)
	r.add("A", "B")
	r.call("PATCH", "todos", map[string]any{"id": "B", "follows": true})
	r.want("A|A,B|true")
	r.report("blocked", "Which one?")
	r.want("|A!,B~|true")
	r.cancel("A", "neither")
	b := r.todo("B")
	if b.Waits != "" || b.Lost == nil {
		t.Fatalf("%+v", b)
	}
	if a := r.todo("A").forApp(); a.Was != nil || len(a.Thread) > 0 || a.Skipped != "" {
		t.Fatalf("%+v", a)
	}
	r.restore("A")
	r.want("|A!,B~|true")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "the blue one"})
	r.want("A|A,B|true")
	r.got("the blue one")
	r.got("It had been cancelled")
}

// Two of several done in one session.
func TestCancelTogether(t *testing.T) {
	r, main := twoRig(t)
	r.held("A", "B", "C")
	k := r.keys("A", "B", "C")
	r.call("POST", "starttodo", map[string]any{"id": "A"})
	r.want("A|A,B,C|false")
	r.letGoOne()
	r.mustCmd("A", "take", k[1]+" "+k[2], "")
	room := r.room("A")
	dir := room.projectDir()
	commit(t, dir, "a", "a", "for A\n\nTask: "+k[0])
	commit(t, dir, "b", "b", "for B\n\nTask: "+k[1])
	r.cancel("B", "not that")
	r.got("was cancelled: not that. Stop what you do for it alone")
	if s := r.running(); s != "A,C" || r.room("C") != room {
		t.Fatal(s)
	}
	r.mustCmd("A", "merge", "", "")
	r.cantCmd("A", "land", "", "", "commits of what was cancelled")
	gitRun(t, dir, "reset", "-q", "--hard", "HEAD~1")
	r.mustCmd("A", "land", "", "")
	if read(filepath.Join(main, "b")) != "" || read(filepath.Join(main, "a")) != "a" {
		t.Fatal("B is in the project, or A isn't")
	}
	r.cleared()
	if s := gitRun(t, main, "show", k[1]+":b"); !strings.Contains(s, "b") {
		t.Fatal(s)
	}
	// The one it began for: the other goes on in its session.
	r.cancel("A", "")
	r.cleared()
	if s := r.running(); s != "C" {
		t.Fatal(s)
	}
	r.reportIn("C", "done", "ready")
	r.doneTodo("C")
}

func TestCancelLinks(t *testing.T) {
	r := newLinkRig(t)
	cancel := func(c *Chat, key, why string) {
		t.Helper()
		c.mu.Lock()
		defer c.mu.Unlock()
		if out, err := c.cancelTask(c.findTask(key).ID, why, ""); err != nil {
			t.Fatal(err)
		} else {
			t.Log(out)
		}
	}
	// The one asked is cancelled: the one that waits hears why.
	r.addTo(r.site, "S")
	s := r.room(r.site, "S")
	r.must(s, localRequest{To: "need", Key: "two", Title: "Split", Text: "x"})
	r.room(r.home, "Split")
	r.ends(s, localRequest{To: "wait"})
	split := r.task(r.home, "Split").Key
	cancel(r.home, split, "the domain is gone")
	s = r.room(r.site, "S")
	if it := r.lastIn(s); !strings.Contains(it.Text, "the domain is gone") || it.From != "Cancelled in two" {
		t.Fatalf("%+v", it)
	}
	r.got("It was cancelled there, and won't be done")
	if err := r.says(s, localRequest{To: "wait", Key: split}); err == nil || !strings.Contains(err.Error(), "was cancelled") {
		t.Fatal(err)
	}
	// The one that asks is cancelled: what nobody has begun goes with it, the rest goes on.
	r.must(s, localRequest{To: "need", Key: "three", Title: "Begun", Text: "x"})
	begun := r.room(r.heg, "Begun")
	r.home.mu.Lock()
	r.home.setAuto(func(a *Auto) { a.Paused = true })
	r.home.mu.Unlock()
	r.must(s, localRequest{To: "need", Key: "two", Title: "Not begun", Text: "x"})
	cancel(r.site, r.task(r.site, "S").Key, "")
	waitFor(t, "the other is cancelled too", func() bool { return r.task(r.home, "Not begun").Cancelled })
	if x := r.task(r.home, "Not begun"); x.cancelledWho() != r.task(r.site, "S").Key {
		t.Fatalf("%+v", x.Events)
	}
	if x := r.task(r.heg, "Begun"); !x.Running {
		t.Fatalf("%+v", x)
	}
	r.ends(begun, localRequest{To: "done", Text: "ready"})
	waitFor(t, "done", func() bool { return r.task(r.heg, "Begun").Done > 0 })
	if len(awaited(r.task(r.site, "S").ID)) > 0 {
		t.Fatal("a link is open")
	}
	r.site.mu.Lock()
	err := r.site.restoreTask(r.task2(r.site, "S"), "")
	r.site.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	r.room(r.site, "S")
	r.got("What it had asked other projects for was let go then")
}

// task2 is a task's id, with the chat's lock held.
func (r *linkRig) task2(c *Chat, id string) string {
	for _, t := range slices.Concat(c.todos, c.doneTodos) {
		if t.ID == id || t.Title == id {
			return t.ID
		}
	}
	return ""
}

// Neither done nor failed: the days, the statistics, the feed and the history.
func TestCancelCounts(t *testing.T) {
	r := newAutoRig(t)
	r.add("A", "B")
	r.want("A|A,B|true")
	r.report("done", "ready")
	r.want("B|B|true")
	r.cancel("B", "enough")
	r.cleared()
	_, d := taskDays("UTC", "")
	if days := d.(map[string]any)["days"].([]taskDay); len(days) != 1 || days[0].N != 1 {
		t.Fatalf("%+v", days)
	}
	_, h := taskHistory("", "", "", "", false)
	if rows := h.(map[string]any)["tasks"].([]historyRow); len(rows) != 2 || !rows[0].Cancelled || rows[0].Was != nil || rows[0].Result != "enough" {
		t.Fatalf("%+v", rows)
	}
	_, f := feed("")
	if rows := f.(map[string]any)["rows"].([]feedRow); rows[0].Kind != evCancelled || rows[0].Text != "enough" || rows[0].Who != "" {
		t.Fatalf("%+v", rows)
	}
	// An older server, after a rollback, has it among the done ones.
	if x := storedOf(t, "B"); x.Status != stDone || !x.Cancelled {
		t.Fatalf("%+v", x)
	}
	r.restore("B")
	r.want("B|B|true")
	r.report("done", "ready too")
	r.doneTodo("B")
	if x := r.todo("B"); x.Cancelled || r.story("B") != "added started cancelled restored started done" {
		t.Fatal(r.story("B"))
	}
	_, f = feed("")
	var kinds []string
	for _, row := range f.(map[string]any)["rows"].([]feedRow) {
		if row.Task == "B" {
			kinds = append(kinds, row.Kind)
		}
	}
	if s := strings.Join(kinds, " "); s != "done restored cancelled started added" && s != "done restored cancelled added" {
		t.Fatal(s)
	}
	r.add("C")
	r.want("C|C|true")
	r.cancel("C", "")
	r.cleared()
	if r.call("DELETE", "todos?todo=C", nil) != 200 || r.todo("C").ID != "" {
		t.Fatal("still there")
	}
}

func storedOf(t *testing.T, id string) *storedTask {
	t.Helper()
	taskStore.Lock()
	defer taskStore.Unlock()
	return taskStore.byID[id]
}

// The time it lay cancelled isn't time it was waiting for its turn.
func TestCancelTimes(t *testing.T) {
	m := func(n int64) int64 { return n * 60000 }
	x := &Todo{Created: m(0), Auto: true, Done: m(1010), Runs: []TaskRun{{Started: m(1), Ended: m(5), How: "cancelled"}, {Started: m(1002), Ended: m(1010), How: "done"}},
		Events: []TaskEvent{{At: m(5), Kind: evCancelled}, {At: m(1000), Kind: evRestored}}}
	if a, ok := x.times(m(2000)); !ok || a.Queue != m(3) || a.Work != m(12) {
		t.Fatalf("%+v", a)
	}
}

func TestCancelCommands(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B")
	r.call("PATCH", "todos", map[string]any{"id": "B", "follows": true})
	k := r.keys("A", "B")
	do := func(how, key, text string) (string, error) {
		return handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: how, Key: key, Text: text})
	}
	if _, err := do("cancel", k[0], ""); err == nil {
		t.Fatal("cancelled with no reason")
	}
	out, err := do("cancel", k[0], "They took another way")
	if err != nil || !strings.Contains(out, k[0]+" is cancelled") || !strings.Contains(out, k[1]) || !strings.Contains(out, "hegemon task restore "+k[0]) {
		t.Fatal(out, err)
	}
	if x := r.todo("A"); x.cancelledWho() != byChat || x.Result != "They took another way" {
		t.Fatalf("%+v", x)
	}
	for _, how := range []string{"start", "answer", "edit", "cancel"} {
		if _, err := do(how, k[0], "x"); err == nil || !strings.Contains(err.Error(), "cancelled") {
			t.Fatal(how, err)
		}
	}
	if _, err := handleLocal(localRequest{Cmd: "task", Chat: r.c.meta.ID, To: "add", Key: k[0], Title: "x", Text: "x"}); err == nil || !strings.Contains(err.Error(), "without --after") {
		t.Fatal(err)
	}
	if out, _ = do("show", k[0], ""); !strings.Contains(out, "it won't be done") || !strings.Contains(out, "Why it was cancelled:\n\nThey took") {
		t.Fatal(out)
	}
	if out, _ = do("list", "", ""); !strings.Contains(out, "- cancelled: "+k[0]) {
		t.Fatal(out)
	}
	if out, err = do("restore", k[0], ""); err != nil || !strings.Contains(out, "back on the list") {
		t.Fatal(out, err)
	}
	if _, err = do("restore", k[0], ""); err == nil {
		t.Fatal("twice")
	}
}

// A task's own session can't cancel others, nor itself.
func TestCancelNotByTask(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	if _, err := r.command("cancel", "x"); err == nil {
		t.Fatal("it did")
	}
}

func TestCancelFromPlanning(t *testing.T) {
	r := newPlanningRig(t)
	r.ok(localRequest{To: "add", Project: "two", Title: "New licence", Text: "MIT"})
	r.room(r.home, "New licence")
	k := r.task(r.home, "New licence").Key
	if out := r.ok(localRequest{To: "cancel", Key: k, Text: "Not now"}); !strings.Contains(out, "two: "+k+" is cancelled") || !strings.Contains(out, "session has been ended") {
		t.Fatal(out)
	}
	x := r.task(r.home, "New licence")
	if x.cancelledWho() != byPlanning {
		t.Fatalf("%+v", x.Events)
	}
	time.Sleep(200 * time.Millisecond)
	r.hq.mu.Lock()
	n := len(r.hq.meta.News) + len(r.hq.meta.Telling)
	r.hq.mu.Unlock()
	if n > 0 {
		t.Fatal("HQ hears what it did itself")
	}
	if out := r.ok(localRequest{To: "list"}); !strings.Contains(out, "0 done in the last 24 hours, 1 cancelled.") {
		t.Fatal(out)
	}
	r.ok(localRequest{To: "restore", Key: k})
	room := r.room(r.home, "New licence")
	r.over()
	r.ends(room, localRequest{To: "done", Text: "MIT it is"})
	r.told("MIT it is")
}

// Cancelled in the app, one given out from HQ is heard of there, with why.
func TestCancelHeardInPlanning(t *testing.T) {
	r := newPlanningRig(t)
	r.ok(localRequest{To: "add", Project: "two", Title: "New licence", Text: "MIT"})
	r.room(r.home, "New licence")
	r.over()
	cancelTodo(r.home.meta.ID, mustJSON(map[string]string{"id": r.task(r.home, "New licence").ID, "reason": "too early"}))
	if it := r.told("won't be done. Why"); it.From != "Cancelled in two" || !strings.Contains(it.Text, "New licence") {
		t.Fatalf("%+v", it)
	}
}
