package main

import (
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Several tasks of a project at once (the user, Dec 24; docs/tasks-plan.md). Those that change the
// project's files take turns: two Claudes in one folder break each other's builds and commit each
// other's work. One that changes nothing (Todo.ReadOnly: research, looking for a cause) goes aside: at
// once, beside the one whose turn it is. Each task being done has a state of its own (Job, auto.go).
//
// That it changes nothing is not left to words: its Claude, and all that it runs, is under macOS's own
// sandbox with the project's folder closed for writing. Where that doesn't work, the task takes its turn
// with the others.

const (
	// Not more than this at once in a project: they all draw on one subscription's limit.
	maxAside = 2
	maxTurns = 1 // of those that change files; more once each has a copy of the project
)

func most(aside bool) int {
	if aside {
		return maxAside
	}
	return maxTurns
}

// aside: it's done beside the queue.
func (t Todo) aside() bool { return t.ReadOnly && canGuard() }

// doing is how many tasks are being done, aside or in the queue. Caller holds c.mu.
func (c *Chat) doing(aside bool) int {
	n := 0
	for _, j := range c.auto().Jobs {
		if j.Aside == aside {
			n++
		}
	}
	return n
}

// nextIn is the one to do next, aside or in the queue, -1 for none or no room: those the user asked for,
// held queue or not, then the others in their order. Caller holds c.mu.
func (c *Chat) nextIn(aside bool) int {
	if c.doing(aside) >= most(aside) {
		return -1
	}
	free := func(i int) bool {
		t := c.todos[i]
		return t.Skipped == "" && t.Waits == "" && !t.Running && t.aside() == aside && !c.held(i)
	}
	for i, t := range c.todos {
		if t.asked() && free(i) {
			return i
		}
	}
	if c.auto().Paused || c.meta.Engine == "opencode" {
		return -1
	}
	for i, t := range c.todos {
		// One that continues the task before it waits for that, also where that one waits for Start.
		if t.Auto && (!t.Follows || t.Ready || i == 0 && t.After == "") && free(i) {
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
		if o.Running && (same || t.After == o.ID) || same && j < i && o.Skipped == "" && !t.asked() {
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

// bindNext: the task at i starts, so what continues it is told by name from here on: with several being
// done, the list's order no longer says whose it is. Caller holds c.mu.
func (c *Chat) bindNext(i int) {
	if next := c.chain(i); len(next) > 0 {
		c.todos[next[0]].After = c.todos[i].ID
	}
}

// reads is how a task that changes nothing is marked for Claude.
func reads(t Todo) string {
	if t.ReadOnly {
		return " (changes nothing in the files)"
	}
	return ""
}

// ---- the guard ----

const sandboxExec = "/usr/bin/sandbox-exec"

// canGuard: this Mac runs a program under a profile of ours. Tried once.
var canGuard = sync.OnceValue(func() bool {
	out, err := exec.Command(sandboxExec, "-p", guardProfile([]string{"/nowhere"}), "/usr/bin/true").CombinedOutput()
	if err != nil {
		log.Printf("no sandbox (%v: %s): tasks that change nothing take turns with the others", err, strings.TrimSpace(string(out)))
	}
	return err == nil
})

func guardProfile(dirs []string) string {
	var b strings.Builder
	b.WriteString("(version 1)(allow default)(deny file-write*")
	esc := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	for _, d := range dirs {
		fmt.Fprintf(&b, ` (subpath "%s")`, esc.Replace(d))
	}
	b.WriteString(")")
	return b.String()
}

// guarded is the command run so that nothing in the project's folder can be written, nor in its
// repositories where those are kept elsewhere (a worktree's).
func guarded(dir, bin string, args []string) (string, []string, error) {
	real, err := filepath.EvalSymlinks(dir) // the sandbox goes by real paths
	if err != nil {
		return "", nil, err
	}
	dirs := []string{real}
	for _, r := range findRepos(real) {
		out, err := exec.Command("git", "-C", filepath.Join(real, r.Path), "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
		if err != nil {
			continue
		}
		if p, err := filepath.EvalSymlinks(strings.TrimSpace(string(out))); err == nil && !strings.HasPrefix(p+"/", real+"/") {
			dirs = append(dirs, p)
		}
	}
	return sandboxExec, append([]string{"-p", guardProfile(dirs), bin}, args...), nil
}

// openRoomAs ends the room's Claude if it was started the other way (able to write to the project, or
// not), and waits for it to go: the next one takes up its session. No lock held.
func openRoomAs(id string, readOnly bool) {
	r := getChat(id)
	if r == nil {
		return
	}
	r.mu.Lock()
	p := r.proc
	if p == nil || p.readOnly == readOnly {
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
	case <-time.After(6 * time.Second):
	}
}

// ---- what its session is told ----

// rulesFor is the rules that go with a task.
func rulesFor(t Todo) string {
	if t.ReadOnly {
		return readRules
	}
	return autoRules
}

const readRules = `This session does one of the user's tasks, one that changes nothing in the project: to look into something, find a cause, compare, work out a plan. It's done by itself, beside other tasks, while the user is busy with something else or asleep; then they come and read. Nobody answers questions or permission requests here while you work.
- Change nothing in the project's folder: no edits, no commits, no branches. It's closed for writing to this session and all it runs ("Operation not permitted"); don't look for a way around that, by another program or service either. Notes, scripts to try something and copies go to a temporary folder outside the project (mktemp -d); to build or run what writes beside itself, copy the project there. Programs that make a sandbox of their own (swift build, xcodebuild, a browser) may fail here for that reason alone.
- Another session may be changing the files in this folder right now: what you read may be half done, and a build may break for a moment. What's committed (git show HEAD:<path>, git log) is steady.
- If it turns out that something has to be changed, don't do it: add a task, with all you found that's needed for it. It's done in its turn, by a session that knows only this text; if it needs most of what you know now, add it with --after and this task's ID, and it goes on in this session once you've reported. The same for a clear bug you come across. Look first whether it's on the list already (hegemon task list): others may have found it too. What the user might not want: only mention it in the report.
hegemon task add <<'EOF'
<the task, with what's needed to know>
EOF
- Decide ordinary things yourself, the way the project's notes and code suggest, and name what you assumed in the report. No questions and no quick replies in your messages.
- Log the main steps as you take them, a few per task, a short line each, in the user's language: hegemon task step "<what is done or found>"
- The task is blocked if it can't be finished without the user: it needs anything paid, a password or access you don't have, or a choice where a wrong guess would waste the whole work. Then first finish everything that doesn't depend on their answer. When the user answers, you go on in this same session. The user's standing rules hold as always.
- Wait for your background commands; they wake you when they end.
- What came of it is your report: put all that was found in it, with files and lines where they matter. What later sessions should know belongs in the project's notes: if it's worth that, name it in the task you add, or in the report.
- Last, exactly one of these, in the user's language. They read it on a phone, in the task and in a notification: the first sentence says the main thing.

hegemon task done <<'EOF'
<what was found, what you assumed, the IDs of the tasks you added>
EOF

hegemon task blocked <<'EOF'
<what is found already; then, as the last paragraph, the one question they need to answer: concrete, ending with a question mark, clear without the text above, since the app and the notification show it first, apart from the rest. If short answers will do, end with a list of 2 to 4 of them, each item like "- → Yes, buy it">
EOF

Then end your turn.`
