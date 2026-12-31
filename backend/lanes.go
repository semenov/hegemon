package main

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Several tasks of a project at once (the user, Dec 24; docs/tasks-plan.md). Those that change the
// project's files take turns: two Claudes in one folder break each other's builds and commit each
// other's work; or, in a project with git, as many as the user has set (Auto.AtOnce), each in a copy of the project
// (copies.go). One that changes nothing (Todo.ReadOnly: research, looking for a cause) goes aside: at once, beside the one whose turn it is. Each task being done has a state of its own (Job, auto.go).
//
// That it changes nothing is not left to words: its Claude, and all that it runs, is under macOS's own
// sandbox with the project's folder closed for writing. Where that doesn't work, the task takes its turn
// with the others.

const (
	// Not more than these at once in a project: they all draw on one subscription's limit.
	maxAside = 4
	// Of those that change files, each in a copy of the project (copies.go); where there are none, one. It was 3 until Dec 31 (the user:
	// "why is 3 our maximum, if I want more and faster?"), then 6 for some hours ("raise the number of parallel tasks, so that we go at it full tilt"). The turn to merge
	// is short since hgm-22pj7c; what they wait for first is the processors and the memory (load.go).
	maxTurns = 12
)

// full: no other task can start now, aside or in the queue. Caller holds c.mu.
func (c *Chat) full(aside bool) bool {
	n := c.doing(aside)
	switch {
	case aside:
		return n >= maxAside
	case n == 0:
		return false
	}
	return n >= c.atOnce() || c.unjoined() != nil
}

// Few is why fewer tasks that change files go at once than the user set, for the app: it looked as if the
// setting did nothing (the user, Dec 24). A limit and the server's restart are told by Until and Hold.
type Few struct {
	Why  string `json:"why"`  // alone: Task goes alone; next: it's to go alone, and waits for the others to end
	Task string `json:"task"` // its ID
}

func (f *Few) same(o *Few) bool { return f == o || f != nil && o != nil && *f == *o }

// few: caller holds c.mu.
func (c *Chat) few() *Few {
	n := c.doing(false)
	if n == 0 || n >= c.atOnce() {
		return nil
	}
	next := c.first(false, nil)
	if next < 0 { // nothing waits for it
		return nil
	}
	if f := c.unjoined(); f != nil {
		return f
	}
	if c.todos[next].Alone {
		return &Few{"next", c.todos[next].ID}
	}
	return nil
}

// unjoined is a task being done that no other changing files may start beside, nil if there's none.
// Caller holds c.mu.
func (c *Chat) unjoined() *Few {
	for _, j := range c.auto().Jobs {
		if i := c.todoAt(j.Task); !j.Aside && i >= 0 && c.todos[i].Alone {
			return &Few{"alone", j.Task}
		}
	}
	return nil
}

// inFolder is the task that changes files in the project's folder itself, nil for none: no copy could be made for it (Todo.NoCopy), or
// it began before the project had git, or while tasks still went there (till Dec 25). Others may start beside it in copies, and none is
// merged until it ends: it doesn't expect the folder to change under it (putAside). Caller holds c.mu.
func (c *Chat) inFolder() *Todo {
	for _, j := range c.auto().Jobs {
		if i := c.todoAt(j.Task); !j.Aside && j.Copy == 0 && j.Lead == "" && i >= 0 {
			return &c.todos[i]
		}
	}
	return nil
}

// aside: it's done beside the queue.
func (t Todo) aside() bool { return t.ReadOnly && canGuard() }

// doing is how many sessions do tasks, aside or in the queue. Caller holds c.mu.
func (c *Chat) doing(aside bool) int {
	n := 0
	for _, j := range c.auto().Jobs {
		if j.Aside == aside && j.Lead == "" && !j.Away { // several in one session are one
			n++
		}
	}
	return n
}

// nextIn is the one to do next, aside or in the queue, -1 for none or no room: those the user asked for,
// held queue or not, then the others in their order. Caller holds c.mu.
func (c *Chat) nextIn(aside bool) int {
	if c.full(aside) {
		return -1
	}
	return c.pick(aside, nil)
}

// pick is nextIn without asking whether there's room; ok, if given, says which of those that start by
// themselves can. Caller holds c.mu.
func (c *Chat) pick(aside bool, ok func(Todo) bool) int {
	i := c.first(aside, ok)
	// One that goes alone waits for the others to end, and nothing overtakes it, or it might never start.
	if i >= 0 && c.todos[i].Alone && !aside && (c.doing(false) > 0 || c.away() > 0) {
		return -1
	}
	return i
}

// first is pick, also where that one goes alone and has to wait for the others. Caller holds c.mu.
func (c *Chat) first(aside bool, ok func(Todo) bool) int {
	free := func(i int) bool {
		t := c.todos[i]
		return t.Skipped == "" && t.Waits == "" && (!t.Parked || t.asked()) && !t.Running && t.aside() == aside && !c.held(i) && !c.talkingIn(t.Room) && (!t.toMerge() || c.mergeOpen())
	}
	paused := c.auto().Paused
	// One that continues the task before it waits for that, also where that one waits for Start.
	auto := func(i int, t Todo) bool {
		return !paused && (t.Auto || t.asked()) && (!t.Follows || t.Ready || i == 0 && t.After == "") && free(i) && (ok == nil || ok(t))
	}
	at := -1 // finished, only to be merged: before all that start by themselves, in the order they finished
	for i, t := range c.todos {
		if !paused && t.toMerge() && t.Auto && (at < 0 || t.MergeAt < c.todos[at].MergeAt) && free(i) && (ok == nil || ok(t)) {
			at = i
		}
	}
	or := func(i int) int {
		if at >= 0 {
			return at
		}
		return i
	}
	for i, t := range c.todos {
		if c.pressing(t) && !t.late() && free(i) {
			return i
		}
		if !c.pressing(t) && t.early() && auto(i, t) { // put before them on purpose (order.go)
			return or(i)
		}
	}
	if at >= 0 {
		return at
	}
	for i, t := range c.todos {
		if c.pressing(t) && free(i) || auto(i, t) {
			return i
		}
	}
	return -1
}

// held: the task goes on in a conversation where another is being done now, or is to be first.
// Caller holds c.mu.
func (c *Chat) held(i int) bool {
	t := c.todos[i]
	for j, o := range c.todos {
		if j == i {
			continue
		}
		same := t.Room != "" && o.Room == t.Room
		if o.Running && (same || t.After == o.ID) || same && j < i && o.Skipped == "" && !o.Parked && !t.asked() {
			return true
		}
	}
	return false
}

// nextTask is one that may start, -1 for none. Caller holds c.mu.
func (c *Chat) nextTask() int {
	if i := c.nextIn(true); i >= 0 {
		return i
	}
	return c.nextIn(false)
}

// taskWork: a task is being done, or one is to be. Caller holds c.mu.
func (c *Chat) taskWork() bool { return len(c.auto().Jobs) > 0 || c.nextTask() >= 0 }

// workSoon: the same, and not only after a long wait. Caller holds c.mu.
func (c *Chat) workSoon() bool {
	a := c.auto()
	soon := func(until int64) bool { return time.Until(time.UnixMilli(until)) < autoLongWait }
	return slices.ContainsFunc(a.Jobs, func(j Job) bool { return soon(j.Until) }) || soon(a.Until) && c.nextTask() >= 0
}

// goesOnIn: the next task, aside or in the queue, is to be done in this conversation. Caller holds c.mu.
func (c *Chat) goesOnIn(room string) bool {
	for _, aside := range []bool{true, false} {
		if i := c.nextIn(aside); i >= 0 && c.todos[i].Room == room {
			return true
		}
	}
	return false
}

// chain is the places of those that continue the task at i and haven't begun: the one that names it
// (After), or right after it on the list, then those right after that one. Caller holds c.mu.
func (c *Chat) chain(i int) []int {
	at := slices.IndexFunc(c.todos, func(t Todo) bool { return t.After == c.todos[i].ID })
	if at < 0 {
		if at = i + 1; at < len(c.todos) && c.todos[at].After != "" {
			return nil // another's
		}
	}
	var out []int
	for ; at < len(c.todos); at++ {
		if t := c.todos[at]; !t.Follows || t.Ready || t.Running || len(out) > 0 && t.After != "" {
			break
		}
		out = append(out, at)
	}
	return out
}

// askedFirst puts the list in the order the tasks really go (pick): those being done, those the user asked
// for or that have what they waited for, begun ones before the others; then those begun and those another task waits for, the rest. The one asked for just now (id, "" for none) goes after the others asked for, and what
// continues it comes along. What continued the task before it still does, whatever came between: it's told
// by name where its place no longer says so. One that was put somewhere on purpose stays there (order.go). Caller holds c.mu.
func (c *Chat) askedFirst(id string) {
	old := slices.Clone(c.todos)
	own := c.ranked(id)
	rank := map[string]int{}
	for _, t := range c.todos {
		rank[t.ID] = t.placed(own(t))
	}
	slices.SortStableFunc(c.todos, func(a, b Todo) int { return cmp.Compare(rank[a.ID], rank[b.ID]) })
	c.keepFollowing(old)
}

// bindNext: the task at i starts, so what continues it is told by name from here on: with several being
// done, the list's order no longer says whose it is. Caller holds c.mu.
func (c *Chat) bindNext(i int) {
	if next := c.chain(i); len(next) > 0 {
		c.todos[next[0]].After = c.todos[i].ID
	}
}

// doneBy marks a task that isn't Claude's, and Claude's where the chat isn't on Claude. Caller holds c.mu.
func (c *Chat) doneBy(t Todo) string {
	if t = c.withDoer(t); engineOf(t.Model) == "" && c.meta.Engine == "" {
		return ""
	}
	return " (done by " + t.by() + ")"
}

// reads is how a task that changes nothing is marked for Claude.
func reads(t Todo) string {
	if t.ReadOnly {
		return " (changes nothing in the files)"
	}
	return ""
}

// ---- the guard ----

// canGuard: this computer runs a program under a sandbox of ours. Tried once.
var canGuard = sync.OnceValue(func() bool {
	err := trySandbox()
	if err != nil {
		log.Printf("no sandbox (%v): tasks that change nothing take turns with the others", err)
	}
	return err == nil
})

// guarded is the command run so that nothing in the project's folder can be written, nor in its
// repositories where those are kept elsewhere (a worktree's).
func guarded(dir, bin string, args []string) (string, []string, error) {
	real, err := filepath.EvalSymlinks(dir) // the sandbox goes by real paths
	if err != nil {
		return "", nil, err
	}
	// The copies too: other tasks work there. And what lets a command out of Codex's sandbox (outside.go).
	dirs := []string{real, realPath(copiesRoot()), realPath(outsideDir())}
	for _, r := range findRepos(real) {
		_, _, common, err := gitFolders(filepath.Join(real, r.Path))
		if err != nil {
			continue
		}
		if p, err := filepath.EvalSymlinks(common); err == nil && !strings.HasPrefix(p+"/", real+"/") {
			dirs = append(dirs, p)
		}
	}
	return sandboxed(dirs, bin, args)
}

// endRoom ends the room's Claude and waits for it to go: the next one takes up its session. Not if it's
// as needed: able to write to the project or not, in that copy or folder. No lock held.
func (r *Chat) endRoom(needed func(p *claudeProc) bool) {
	r.mu.Lock()
	ag := r.ag.p
	if r.starting != nil && !needed(&claudeProc{readOnly: r.meta.ReadOnly, copy: r.meta.Copy}) {
		r.callOff(errLetGo)
	}
	if r.cx.srv != nil && !needed(&claudeProc{readOnly: r.cx.readOnly, copy: r.cx.copy}) {
		r.cxClose()
		r.emitState()
	}
	if r.oc.srv != nil && !needed(&claudeProc{readOnly: r.oc.readOnly, copy: r.oc.copy}) {
		r.ocClose()
		r.emitState()
	}
	if r.ag.p != nil && !needed(&claudeProc{readOnly: r.ag.readOnly, copy: r.ag.copy}) {
		r.agClose()
		r.emitState()
	}
	p := r.proc
	if ag != nil && r.ag.p == nil {
		r.mu.Unlock()
		select { // the next one takes up its session
		case <-ag.gone:
		case <-time.After(leashMost):
		}
		return
	}
	if p == nil || needed(p) {
		r.mu.Unlock()
		return
	}
	p.stop()
	r.proc = nil // its turn is over; its exit has nothing to finish
	r.endBackground()
	r.emitState()
	r.mu.Unlock()
	select {
	case <-p.done:
	case <-time.After(leashMost):
	}
}

// otherPlace: the task's copy didn't open (why); it gets another that's free, or a new one, and the one that didn't open is set aside as it
// is. Not when the task's own unfinished work is there: that would be left behind. Under autoMu, no other lock.
func (c *Chat) otherPlace(r *Chat, t Todo, j Job, why error) (*workplace, Job, error) {
	was := j
	if j.Copy == 0 || errors.Is(why, errBase) || errors.Is(why, errGitLate) { // a hook that hangs would in the next copy too
		return nil, was, why
	}
	c.mu.Lock()
	main, used := c.mainDir(), c.usedCopies(t.ID)
	c.mu.Unlock()
	failed, first := map[int]error{}, why
	for {
		if holdsBranch(main, j.Copy, t.branch()) {
			return nil, was, first
		}
		failed[j.Copy] = why
		used = append(used, j.Copy)
		j.Copy = pickCopy(main, t.branch(), 0, used)
		made := !there(copyDir(main, j.Copy))
		var w *workplace
		if w, why = c.openPlace(r, t, j); why == nil {
			for n, err := range failed {
				setAside(copyDir(main, n), err)
			}
			c.mu.Lock()
			for _, id := range c.together(t.ID) {
				c.setJob(id, func(o *Job) { o.Copy = j.Copy })
				if i := c.todoAt(id); i >= 0 && len(c.todos[i].Runs) > 0 {
					run := c.todos[i].lastRun()
					for n := range run.Repos {
						if run.Repos[n].Copy == was.Copy {
							run.Repos[n].Copy = j.Copy
						}
					}
				}
			}
			c.todosChanged()
			c.mu.Unlock()
			return w, j, nil
		}
		dir := copyDir(main, j.Copy)
		log.Printf("copy %s: %v", dir, why)
		if made { // nor would one more: it isn't the copies
			if there(dir) && sameRepo(main, dir) {
				if err := dropCopy(main, dir); err != nil {
					log.Printf("copy %s: %v", dir, err)
				}
			}
			return nil, was, first
		}
	}
}

// openPlace gets the task's conversation where it works: in a copy of the project made ready for it, or in
// the project's folder. The workplace is nil when there's nothing to tell of it. Under autoMu, no other lock.
func (c *Chat) openPlace(r *Chat, t Todo, j Job) (*workplace, error) {
	c.mu.Lock()
	main, base, beside := c.mainDir(), j.Base, ""
	after := c.goesOnFrom(t)
	if f := c.inFolder(); f != nil && f.ID != t.ID {
		beside = fmt.Sprintf("%s %q", f.Key, clip(oneLine(f.name()), 100))
	}
	c.mu.Unlock()
	needed := func(p *claudeProc) bool { return p.readOnly == j.Aside && p.copy == j.Copy }
	r.endRoom(needed)
	var w *workplace
	if j.Copy > 0 {
		// A conversation stopped in this copy may still have its Claude there.
		for _, o := range openRooms() {
			if o != r && o.meta.Of == c.meta.ID {
				o.endRoom(func(p *claudeProc) bool { return p.copy != j.Copy })
			}
		}
		p, err := openCopy(main, j.Copy, t.branch(), base)
		if err != nil {
			return nil, err
		}
		if err := p.openInner(after); err != nil {
			return nil, err
		}
		p.Beside, p.Moved = beside, t.leftFolder()
		w = &p
	} else if !j.Aside {
		var err error
		if w, err = leaveCopies(main, t.branch()); err != nil {
			return nil, err
		}
	}
	r.settleIn(j.Aside, j.Copy)
	return w, nil
}

// ---- what its session is told ----

// rulesFor is the rules that go with a task; w: the copy it works in; own: the project's.
func rulesFor(t Todo, w *workplace, own projectRules) string {
	rules, copied := autoRules, false
	if t.ReadOnly {
		rules = readRules
	} else if w != nil && w.Dir != "" {
		rules, copied = copyRules(*w, own.most), true
	}
	rules = strings.Replace(rules, "{permits}", permitRules, 1)
	rules = strings.Replace(rules, "{links}", linksWords(own.alone), 1)
	rules = strings.Replace(rules, "{long}", longRules(copied, t.ReadOnly), 1)
	if !copied {
		rules += aroundRepos(t, own.dir, own.repos)
	}
	rules += own.note()
	if isCX(t.Model) {
		return cxRules(rules)
	}
	return rules
}

// readBrowser: a browser can't make its own sandbox inside ours, and works without it.
const readBrowser = `To look at a page or take a screenshot of it, start Chromium or Chrome with --no-sandbox (Playwright does so by itself), the pictures into a temporary folder.`

const readRules = `This session does one of the user's tasks, one that changes nothing in the project: to look into something, find a cause, compare, work out a plan. It's done by itself, beside other tasks, while the user is busy with something else or asleep; then they come and read. Nobody answers questions here while you work.
{permits}
- Change nothing in the project's folder: no edits, no commits, no branches. It's closed for writing to this session and all it runs ("Operation not permitted"); don't look for a way around that, by another program or service either. Notes, scripts to try something and copies go to a temporary folder outside the project (in $HEGEMON_TMP, below); to build or run what writes beside itself, copy the project there. Programs that make a sandbox of their own (swift build, xcodebuild) may fail here for that reason alone, and the system's services (` + serviceTool + `) can't be started. ` + readBrowser + `
- Another session may be changing the files in this folder right now: what you read may be half done, and a build may break for a moment. What's committed (git show HEAD:<path>, git log) is steady.
- If it turns out that something has to be changed, don't do it: add a task, with all you found that's needed for it. It's done in its turn, by a session that knows only this text; if it needs most of what you know now, add it with --after and this task's ID, and it goes on in this session once you've reported. The same for a clear bug you come across. Look first whether it's on the list already (hegemon task list): others may have found it too. What the user might not want: only mention it in the report.
hegemon task add ` + titleArg + ` <<'EOF'
<the task, with what's needed to know; the user's own words as a quote, each line with "> " before it>
EOF
- Decide ordinary things yourself, the way the project's notes and code suggest, and name what you assumed in the report. No questions and no quick replies in your messages.
- Log the main steps as you take them, a few per task, a short line each, in the user's language: hegemon task step "<what is done or found>"
- The task is blocked if it can't be finished without the user: it needs anything paid, a password or access you don't have, or a choice where a wrong guess would waste the whole work. Then first finish everything that doesn't depend on their answer. The user may ask you something before they decide, and you answer that here; once they have decided, you go on in this same session. The user's standing rules hold as always.
{links}
- ` + checkTask + `
- Wait for your background commands; they wake you when they end.
{long}
- What came of it is your report: put all that was found in it, with files and lines where they matter. What later sessions should know belongs in the project's notes: if it's worth that, name it in the task you add, or in the report.
- ` + cleanTask + `
- Last, exactly one of these, in the user's language. They read it in the app, often on a phone, and in a notification: the first sentence says the main thing. ` + listPrompt + `

hegemon task done <<'EOF'
<what was found, what you assumed, the IDs of the tasks you added>
EOF

hegemon task blocked <<'EOF'
` + blockedWords + `
EOF
(The names of the parts stay in English, what's in them is in the user's language. If something is missing it isn't taken, and you're told what.)

Then end your turn.`
