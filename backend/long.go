package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Commands that go on for hours (hgm-bfdg6r; the user, Dec 25: "the session does nothing, it just waits for a job in the background… it
// takes a lane in our queue, and if there's one lane, everybody stands in line"). A task hands one over, `hegemon task run`, says what it
// will do when it's over, and waits as for another project (`hegemon task wait`, links.go): its place goes to the next one, and it goes
// on in the same session once there's news.
//
// The command isn't run by the server, which would give it more rights than the session has. It's started from within
// the session, by the very `hegemon task run` that its sandbox and its agent's check of commands let through, and cut loose from it
// (long_runner.go): so it has the session's sandbox, environment and folder, and outlives the session, its agent and the server.
// The server goes by what the runner leaves in a folder of the run's own: a lock held while it lives, the output, how it ended.
//
// What the task waits for is a link of the kind "run", so its news is taken, kept over a restart and told as all others'.

const linkRun = "run"

// LongRun is the command of such a link.
type LongRun struct {
	No      int      `json:"no"` // r1, r2: within the task
	Title   string   `json:"title"`
	Then    string   `json:"then"` // what the task does when it's over
	Cmd     string   `json:"cmd"`
	Dir     string   `json:"dir"`    // where it runs
	Folder  string   `json:"folder"` // the run's own
	NoFiles bool     `json:"no_files,omitempty"`
	Copy    int      `json:"copy,omitempty"` // the copy of the project that it works in
	How     string   `json:"how,omitempty"`  // done, failed, stopped or lost; "" while it runs
	Ended   int64    `json:"ended,omitempty"`
	Checks  int      `json:"checks,omitempty"`  // times the task was woken to look at it
	Stopped string   `json:"stopped,omitempty"` // by whom: user, task, gone (with its task), chat or hq (manage.go)
	Why     string   `json:"why,omitempty"`     // chat, hq: what they said
	Freed   []string `json:"freed,omitempty"`   // processes in it that hung and were ended by those, and why
	Queue   bool     `json:"queue,omitempty"`   // others waited for what it holds when it was last found quiet
	Told    bool     `json:"told,omitempty"`    // the project's chat knows that it's quiet
}

// LongTask is one for the app, as what a session has in the background.
type LongTask struct {
	BgTask
	Then string `json:"then,omitempty"`
}

const (
	longKeep  = 7 * 24 * time.Hour // its folder, with the output, after its end
	longDay   = 24 * time.Hour     // the task looks at one that still runs after this long, however much it writes
	longStart = 30 * time.Second   // for the runner to take its lock
	longMost  = 5                  // of a task at once
	longTell  = 10 * time.Second   // the last line goes to the apps no more often
	// Copies of a project that waiting tasks keep, beside those of the tasks being done; and what has to stay free on
	// the disk for one more: a copy with an app built in it takes gigabytes. Where more go at once, as many as go (Chat.maxHeld).
	leastHeld = 3
	diskLeft  = 20 << 30
)

var longWatch = 2 * time.Second

const longTask = "run:" // + the link's ID: what the app calls it by, in stoptask and bgoutput

func longName(l Link) string { return fmt.Sprintf("r%d", l.Run.No) }

// longRuns is the task's commands that still run.
func longRuns(task string) []Link {
	return slices.DeleteFunc(awaited(task), func(l Link) bool { return l.Kind != linkRun || l.Run.How != "" })
}

func needFiles(runs []Link) bool {
	return slices.ContainsFunc(runs, func(l Link) bool { return !l.Run.NoFiles })
}

// awaitsRun: put aside until a command ends.
func (t Todo) awaitsRun() bool { return t.Parked && t.Relay == "" && len(longRuns(t.ID)) > 0 }

// ---- the folder of a run ----

// Codex and our own sandboxes leave the first open, Antigravity's only temporary folders.
func longDir() string { return runsIn(stateDir) }

func runsIn(state string) string { return filepath.Join(state, "runs") }

func longDirOf(engine string) (string, error) {
	dir := longDir()
	if engine == engineAntigravity {
		dir = filepath.Join(agMailDir(), "runs")
	}
	return dir, ownFolder(dir)
}

// longFile opens a file the runner left. What's in the sandbox can write there too, so nothing but a plain file of that folder's own is
// taken: no link to something that only the server may read.
func longFile(folder, name string) (*os.File, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err == nil {
		if sys, ok := st.Sys().(*syscall.Stat_t); !st.Mode().IsRegular() || !ok || sys.Nlink != 1 {
			err = errors.New("not a plain file")
		}
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func longState(folder string) (s runnerState, err error) {
	f, err := longFile(folder, "state.json")
	if err != nil {
		return s, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<16))
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(data, &s)
}

// longAlive: the runner is there: it holds the lock for as long as it lives, whatever ends it.
func longAlive(folder string) bool {
	f, err := longFile(folder, "alive")
	if err != nil {
		return false
	}
	defer f.Close()
	return syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB) == syscall.EWOULDBLOCK
}

// longTail is the end of what it has written, and when that was.
func longTail(folder string, most int64) (string, time.Time) {
	f, err := longFile(folder, "output")
	if err != nil {
		return "", time.Time{}
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", time.Time{}
	}
	cut := st.Size() > most
	if cut {
		f.Seek(-most, io.SeekEnd)
	}
	data, _ := io.ReadAll(io.LimitReader(f, most))
	s := string(data)
	if cut {
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		}
		s = "…\n" + s
	}
	return strings.TrimRight(plainOutput(s), "\n "), st.ModTime()
}

// stopLong asks the runner to end the command; what comes of it is seen as any end.
func stopLong(l Link, by string) {
	editLink(l.ID, func(l *Link) { l.Run.Stopped = cmp.Or(l.Run.Stopped, by) })
	root, err := os.OpenRoot(l.Run.Folder)
	if err != nil {
		return
	}
	defer root.Close()
	if f, err := root.OpenFile("stop", os.O_WRONLY|os.O_CREATE|syscall.O_NOFOLLOW, 0o600); err == nil {
		f.Close()
	}
}

// ---- what comes of them ----

// longLive is how the running ones go; what changes every second isn't written to the disk.
var longLive struct {
	sync.Mutex
	last  map[string]string
	wrote map[string]time.Time
	told  map[string]time.Time
}

// watchLong looks at the running commands: their last line, and whether they still run.
func watchLong() {
	for {
		time.Sleep(longWatch)
		noteAwake(time.Now())
		for _, l := range linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.Run.How == "" }) {
			lookLong(l)
		}
	}
}

func lookLong(l Link) {
	s, err := longState(l.Run.Folder)
	switch {
	case err == nil && s.Ended > 0:
		how := "done"
		if s.Stopped {
			how = "stopped"
		} else if s.Exit != 0 || s.Error != "" {
			how = "failed"
		}
		endLong(l, how, s)
		return
	case !longAlive(l.Run.Folder) && time.Since(time.UnixMilli(l.Created)) > longStart:
		if again, err := longState(l.Run.Folder); err == nil && again.Ended > 0 { // between the two looks
			return
		}
		endLong(l, "lost", s)
		return
	}
	out, wrote := longTail(l.Run.Folder, 4<<10)
	last := lastLine(out)
	longLive.Lock()
	if longLive.last == nil {
		longLive.last, longLive.wrote, longLive.told = map[string]string{}, map[string]time.Time{}, map[string]time.Time{}
	}
	news := longLive.last[l.ID] != last && time.Since(longLive.told[l.ID]) > longTell
	longLive.last[l.ID], longLive.wrote[l.ID] = last, wrote
	if news {
		longLive.told[l.ID] = time.Now()
	}
	longLive.Unlock()
	if c := l.From.chat(); news && c != nil {
		c.mu.Lock()
		c.emitTodos()
		c.mu.Unlock()
	}
	from := time.UnixMilli(l.Created)
	if n := len(l.Replies); n > 0 { // it was looked at since
		from = time.UnixMilli(l.Replies[n-1].At)
	}
	heard := from
	if wrote.After(heard) {
		heard = wrote
	}
	if at := awakeSince(); at.After(heard) {
		heard = at
	}
	silent, line := time.Since(heard), ""
	quiet := silent > runQuiet<<min(l.Run.Checks, 4)
	if silent > queueQuiet<<min(l.Run.Checks, 4) { // others may wait for what it holds
		line = l.holdsUp()
		quiet = quiet || line != ""
	}
	if (quiet || time.Since(from) > longDay) && (!l.unsent() || l.Run.Told) {
		text := "It still runs, " + time.Since(time.UnixMilli(l.Created)).Round(time.Minute).String() + " so far"
		if quiet {
			text = "Nothing new in its output for " + silent.Round(time.Minute).String()
		}
		if line != "" {
			text += ". " + line
		}
		editLink(l.ID, func(l *Link) {
			l.Run.Checks++
			l.Run.Told, l.Run.Queue = false, line != ""
			l.add("quiet", text+longLast(out), LinkTask{})
		})
		go stepLinks()
	}
	tellQuiet(l)
}

// longLast is the last lines of the output as a part of a message.
func longLast(out string) string {
	if out = clip(lastLines(out, 15), 2000); strings.TrimSpace(out) == "" {
		return ". It has written nothing."
	}
	return ". Its last lines:\n```\n" + strings.ReplaceAll(out, "```", "'''") + "\n```"
}

func endLong(l Link, how string, s runnerState) {
	if now, ok := linkByID(l.ID); ok { // who stopped it may have been noted since
		l = now
	}
	out, wrote := longTail(l.Run.Folder, 8<<10)
	ended := cmp.Or(s.Ended, time.Now().UnixMilli())
	if how == "lost" && !wrote.IsZero() {
		ended = wrote.UnixMilli()
	}
	text := ""
	switch {
	case s.Error != "":
		text = "It didn't start: " + s.Error
	case how == "done":
		text = "It has ended well (exit code 0)"
	case how == "failed" && s.Exit < 0:
		text = "It was ended by a signal"
	case how == "failed":
		text = fmt.Sprintf("It failed, exit code %d", s.Exit)
	case how == "stopped" && l.Run.Stopped == "user":
		text = "The user stopped it"
	case how == "stopped" && (l.Run.Stopped == byChat || l.Run.Stopped == byPlanning):
		text = "The project's chat stopped it"
	case how == "stopped":
		text = "It was stopped"
	default:
		text = "It was cut off: the " + computer + " was restarted or switched off, or the command was killed from outside"
	}
	text += ", after " + time.Duration(max(0, ended-l.Created)*int64(time.Millisecond)).Round(time.Second).String()
	if s.Slept > int64(time.Minute/time.Millisecond) {
		text += "; the " + computer + " slept for " + (time.Duration(s.Slept) * time.Millisecond).Round(time.Minute).String() + " of that"
	}
	first := false
	editLink(l.ID, func(l *Link) {
		if l.Run.How != "" {
			return
		}
		if how == "stopped" && l.Run.Stopped != "user" && l.Run.Why != "" {
			text += " (why: " + l.Run.Why + ")"
		}
		for _, f := range l.Run.Freed {
			text += ". Before that the project's chat ended a process in it that hung: " + strings.TrimRight(f, ".")
		}
		first = true
		l.Run.How, l.Run.Ended = how, ended
		l.unheard() // that it was quiet is no news any more
		l.add(how, text+longLast(out), LinkTask{})
		if l.Run.Stopped == "task" || l.Run.Stopped == "gone" { // by the one who would hear of it
			l.unheard()
		}
		l.Closed = time.Now().UnixMilli()
	})
	if !first { // seen by another look, or gone
		return
	}
	longLive.Lock()
	delete(longLive.last, l.ID)
	delete(longLive.wrote, l.ID)
	delete(longLive.told, l.ID)
	longLive.Unlock()
	log.Printf("run %s of task %s: %s", longName(l), l.From.Key, how)
	l.show()
	go keepAwake()
	go stepLinks()
}

// stepRun: a command whose task is over ends with it.
func stepRun(l Link) {
	if l.Run.How == "" && l.Run.Stopped == "" && l.From.stateOf(l.From.Task).over() {
		stopLong(l, "gone")
	}
}

// stopRuns stops the task's commands: the user has stopped the task.
func stopRuns(task, by string) {
	for _, l := range longRuns(task) {
		stopLong(l, by)
	}
}

// longList is the task's running commands for the app.
func longList(task string) (out []LongTask) {
	for _, l := range longRuns(task) {
		t := LongTask{BgTask: BgTask{Task: longTask + l.ID, Type: "bash", Description: l.Run.Title, Start: l.Created}, Then: l.Run.Then}
		longLive.Lock()
		t.Last = longLive.last[l.ID]
		if w := longLive.wrote[l.ID]; !w.IsZero() {
			t.Wrote = w.UnixMilli()
		}
		longLive.Unlock()
		out = append(out, t)
	}
	return out
}

// longOf is the run the app names, of this chat's tasks.
func longOf(chat, task string) (Link, bool) {
	id, ok := strings.CutPrefix(task, longTask)
	if !ok {
		return Link{}, false
	}
	l, ok := linkByID(id)
	return l, ok && l.Kind == linkRun && l.From.Chat == chat
}

func longOutput(l Link) string {
	out, _ := longTail(l.Run.Folder, maxResult)
	return out
}

// dropOldRuns removes the folders of those ended a week ago.
func dropOldRuns(now time.Time) {
	for _, l := range linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.Run.How != "" }) {
		if now.Sub(time.UnixMilli(l.Run.Ended)) > longKeep {
			os.RemoveAll(l.Run.Folder)
		}
	}
}

// ---- the place of a task that waits for one ----

// usedCopies is the copies of the project that a task can't get, but for its own: others work there, or wait for a command that does,
// or have just waited for one and go on there. Caller holds c.mu.
func (c *Chat) usedCopies(but string) []int {
	var used []int
	for _, j := range c.auto().Jobs {
		if j.Task != but {
			used = append(used, j.Copy)
		}
	}
	return append(used, c.heldCopies(but)...)
}

// heldCopies is those of them where no task is being done. Caller holds c.mu.
func (c *Chat) heldCopies(but string) (held []int) {
	add := func(n int) {
		if n > 0 && !slices.Contains(held, n) && !slices.ContainsFunc(c.auto().Jobs, func(j Job) bool { return j.Copy == n }) {
			held = append(held, n)
		}
	}
	for _, t := range c.todos {
		if t.ID != but && t.Holds > 0 && !t.Running && t.Skipped == "" {
			add(t.Holds)
		}
	}
	for _, l := range linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.Run.How == "" && l.From.Chat == c.meta.ID }) { // also a deleted task's, till it's gone
		if l.From.Task != but {
			add(l.Run.Copy)
		}
	}
	return held
}

// diskFree is a variable for the tests.
var diskFree = func(dir string) int64 {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return 1 << 62
	}
	return int64(st.Bavail) * int64(st.Bsize)
}

// maxHeld: caller holds c.mu.
func (c *Chat) maxHeld() int { return max(leastHeld, c.atOnce()) }

// keepsPlaceFor is why a task that waits for commands using the project's files can't let the next one start: folder (they're in
// the project's folder itself, and there's no other), copies (as many are kept already as may be), disk (it's nearly full); "" if it can:
// the copy stays with it, and the next one gets another. Caller holds c.mu.
func (c *Chat) keepsPlaceFor(j Job) string {
	switch {
	case j.Aside:
		return ""
	case j.Copy == 0:
		return "folder"
	case len(c.heldCopies(j.Task)) >= c.maxHeld():
		return "copies"
	case diskFree(homeDir) < diskLeft:
		return "disk"
	}
	return ""
}

// waitOnRuns puts the task aside until its commands end, with the copy it works in, or leaves it its place where that can't be given to
// another. Caller holds c.mu; the job has nothing else under way.
func (c *Chat) waitOnRuns(j Job) (kept string) {
	i := c.todoAt(j.Task)
	if i < 0 {
		return ""
	}
	if kept = c.keepsPlaceFor(j); kept != "" {
		if j.Waits != kept || j.Merge != "" {
			c.setJob(j.Task, func(j *Job) { j.Waits, j.Merge, j.MergeAt = kept, "", 0 }) // its turn to merge isn't held for hours
			c.todosChanged()
		}
		return kept
	}
	if !j.Aside {
		c.todos[i].Holds = j.Copy
	}
	c.setJob(j.Task, func(j *Job) { j.Report, j.Said, j.Waits = "wait", "", "" })
	return ""
}

// leftFree: a task whose commands don't need the project's files has left its place as the next one needs it. No lock held.
func (c *Chat) leftFree(id string) bool {
	c.mu.Lock()
	i := c.todoAt(id)
	if i < 0 {
		c.mu.Unlock()
		return false
	}
	t, dir := c.todos[i], c.projectDir()
	w, copied := c.workplaceOf(id)
	c.mu.Unlock()
	if copied {
		dirty, err := w.dirty()
		return err == nil && dirty == "" && underWay(w.Dir) == "" && w.innerLoose() == nil && t.Group == ""
	}
	return t.aside() || t.offBranch(dir) == ""
}

// runsLong: a command of one of its tasks still runs, whether the task waits or not. Caller holds c.mu.
func (c *Chat) runsLong() bool {
	return len(linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.Run.How == "" && l.From.Chat == c.meta.ID })) > 0
}

// ---- one that waits the old way ----

// bgAway: a session that has done nothing for this long but wait for what it runs in its own background doesn't count among those at
// work, so another task starts beside it. It keeps its session (closed, that would end what it waits for) and its copy.
const bgAway = 10 * time.Minute

// away is how many do so. Caller holds c.mu.
func (c *Chat) away() (n int) {
	for _, j := range c.auto().Jobs {
		if j.Away && j.Lead == "" {
			n++
		}
	}
	return n
}

// mayLeave: another may start beside this one that waits. Caller holds c.mu.
func (c *Chat) mayLeave(j Job) bool {
	i := c.todoAt(j.Task)
	switch {
	case i < 0 || c.todos[i].Alone || j.Merge != "" || j.Waits != "":
		return false
	case j.Aside || j.Away:
		return true
	}
	return j.Copy > 0 && c.away()+len(c.heldCopies("")) < c.maxHeld() && diskFree(homeDir) >= diskLeft
}

// setAway: caller holds c.mu.
func (c *Chat) setAway(j Job, away bool) {
	if j.Away != away {
		c.setJob(j.Task, func(j *Job) { j.Away = away })
	}
}

// ---- the commands in the task's session ----

// runAsk is what `hegemon task run` asks for.
type runAsk struct {
	Cmd     string `json:"cmd"`
	Then    string `json:"then"`
	Dir     string `json:"dir"`
	NoFiles bool   `json:"no_files,omitempty"`
	Pids    string `json:"pids,omitempty"` // the space of process numbers it runs in (ownPids)
}

// runGiven is the server's answer to it.
type runGiven struct {
	Name   string `json:"name"`
	Folder string `json:"folder"`
	Say    string `json:"say"`
}

// describeRun is how a running command goes, for an agent.
func describeRun(l Link) string {
	out, wrote := longTail(l.Run.Folder, 4<<10)
	s := fmt.Sprintf("- %s: %s, running for %s\n  %s\n  its output: %s\n", longName(l), l.Run.Title, time.Since(time.UnixMilli(l.Created)).Round(time.Second), clip(oneLine(l.Run.Cmd), 300), filepath.Join(l.Run.Folder, "output"))
	if last := lastLine(out); last != "" {
		s += fmt.Sprintf("  last line, %s ago: %s\n", time.Since(wrote).Round(time.Second), last)
	}
	return s
}

// stopAndSee stops it and waits for that. No lock held.
func stopAndSee(l Link, by string) string {
	stopLong(l, by)
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		lookLong(l)
		if now, _ := linkByID(l.ID); now.Run == nil || now.Run.How != "" {
			return longName(l) + " is stopped. Its output stays in " + filepath.Join(l.Run.Folder, "output") + "."
		}
	}
	return longName(l) + " is being stopped."
}

// longCommand is `hegemon task run`, `runs` and `halt`. No lock held; r is the task's conversation.
func (c *Chat) longCommand(r *Chat, req localRequest) (string, error) {
	r.mu.Lock()
	id := r.meta.Task
	r.mu.Unlock()
	runs := longRuns(id)
	switch req.To {
	case "runs":
		if len(runs) == 0 {
			return "No command of this task runs.", nil
		}
		var b strings.Builder
		table := processes()
		all := usersIn(table)
		for _, l := range runs {
			b.WriteString(describeInside(l, table, all))
		}
		return strings.TrimSpace(b.String()), nil
	case "halt":
		for _, l := range runs {
			if !strings.EqualFold(longName(l), req.Key) {
				continue
			}
			if req.Run != nil { // it never began
				dropLink(l.ID)
				os.RemoveAll(l.Run.Folder)
				l.show()
				return "", nil
			}
			return stopAndSee(l, "task"), nil
		}
		if pid, err := strconv.Atoi(req.Key); err == nil { // one process in it: the agent's own kill may need leave, or not get out of its sandbox
			for _, l := range runs {
				name, err := endProcess(l, pid)
				if err != nil {
					return "", err
				}
				if name == "" {
					continue
				}
				log.Printf("run %s of task %s: its process %d ended from %s", longName(l), l.From.Key, pid, "task")
				time.Sleep(1500 * time.Millisecond) // the rest finds out
				lookLong(l)
				s := fmt.Sprintf("Process %d is ended (%s). ", pid, clip(oneLine(name), 160))
				if now, ok := linkByID(l.ID); ok && now.Run.How == "" {
					return s + longName(l) + " goes on without it: look in a moment whether it gets anywhere (hegemon task runs), then hegemon task wait.", nil
				}
				return s + longName(l) + " has come to its end with that: its output is in " + filepath.Join(l.Run.Folder, "output") + ".", nil
			}
		}
		return "", fmt.Errorf("no command or process %q of this task runs (hegemon task runs)", req.Key)
	}
	// run
	in := req.Run
	if in == nil || strings.TrimSpace(in.Cmd) == "" {
		return "", errors.New(runUsage)
	}
	if in.Pids != ownPids() {
		return "", errors.New("your sandbox ends all that a command has started as soon as that command is over, so nothing could go on from here. Run this same hegemon task run outside of the sandbox, asking for approval as for any command that needs it")
	}
	c.mu.Lock()
	i := c.todoAt(id)
	j, on := c.auto().lead(id)
	if i < 0 || !on || c.todos[i].Talking != nil || c.todos[i].Answering != nil {
		c.mu.Unlock()
		return "", errors.New("this task isn't being done now, so it starts nothing")
	}
	if len(c.together(id)) > 1 {
		c.mu.Unlock()
		return "", errors.New("this session does several tasks: report on the others first, or give them back with hegemon task leave <ID>")
	}
	t := c.todos[i]
	me := LinkSide{Chat: c.meta.ID, Project: c.folderKey(), Name: c.name(), Task: id, Key: t.Key, Title: t.name()}
	engine := engineOf(c.modelFor(t))
	c.mu.Unlock()
	if len(runs) >= longMost {
		return "", fmt.Errorf("%d commands of this task run already: that's the limit", len(runs))
	}
	parent, err := longDirOf(engine)
	if err != nil {
		return "", err
	}
	run := LongRun{No: 1, Title: clip(oneLine(req.Title), 100), Then: clip(strings.TrimSpace(in.Then), 2000), Cmd: clip(in.Cmd, 4000), Dir: in.Dir, NoFiles: in.NoFiles}
	for _, l := range linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.From.Task == id }) {
		run.No = max(run.No, l.Run.No+1)
	}
	if !in.NoFiles && !j.Aside {
		run.Copy = j.Copy
	}
	l := Link{ID: linkName(), Kind: linkRun, Created: time.Now().UnixMilli(), From: me, Text: run.Title, Run: &run}
	run.Folder = filepath.Join(parent, l.ID)
	if err := os.Mkdir(run.Folder, 0o700); err != nil {
		return "", err
	}
	addLink(l)
	c.mu.Lock()
	if i := c.todoAt(id); i >= 0 {
		c.todos[i].event(evRuns, run.Title)
	}
	c.todosChanged()
	c.mu.Unlock()
	log.Printf("run %s of task %s begins, files: %v", longName(l), t.Key, !in.NoFiles)
	go keepAwake()
	say := longName(l) + " runs, on its own from now on. Its output: " + filepath.Join(run.Folder, "output") + "\nDo what doesn't depend on it. When only waiting is left, hegemon task wait, and end your turn: "
	if in.NoFiles || j.Aside || j.Copy > 0 {
		say += "another task gets this place, and this session goes on by itself when the command has ended, failed or gone quiet."
	} else {
		say += "this session goes on by itself when the command has ended, failed or gone quiet. It uses the project's own folder, so no other task that changes files starts till then."
	}
	data, _ := json.Marshal(runGiven{Name: longName(l), Folder: run.Folder, Say: say + " Don't look for it with sleep or loops. To see how it goes: hegemon task runs; to stop it: hegemon task halt " + longName(l) + "."})
	return string(data), nil
}

// explainRun says to the task what a run's news means.
func (l Link) explainRun(r Reply) string {
	what := fmt.Sprintf("the command %s (%s: %s), which you had left running in %s", longName(l), l.Run.Title, clip(oneLine(l.Run.Cmd), 300), l.Run.Dir)
	then := " You had noted for then: " + l.Run.Then
	out := " Its whole output: " + filepath.Join(l.Run.Folder, "output") + "."
	switch r.How {
	case "done":
		return "- Ended: " + what + "." + out + " Look at the output yourself before you rely on it." + then
	case "failed":
		return "- Failed: " + what + "." + out + " Find out why. If it can be put right, do so and start it again; what it did before may still be of use." + then
	case "stopped":
		if l.Run.Stopped == byChat || l.Run.Stopped == byPlanning {
			return "- Stopped: " + what + "." + out + " The agent of the project's chat, its manager, did it, since it hung or was in the way: why is in the message. What it did before may be whole and of use: look. Start it again if it's still needed, so that it doesn't come to the same." + then
		}
		return "- Stopped: " + what + "." + out + " If the user did it, they don't want it to go on: don't start the same again without a word of theirs. Go on with what can be done without it, or ask them with hegemon task blocked."
	case "lost":
		return "- Cut off in the middle: " + what + "." + out + " See how far it got and start it again if it's needed, from where it stopped if it can do that." + then
	}
	return "- It still runs: " + what + "." + out + " Look whether it's getting anywhere. " + insideWords + ". If it is, hegemon task wait again: you're told when it ends. If it hangs, see that what it has made isn't lost, and end only the process that hangs: hegemon task runs shows the numbers, hegemon task halt <number> ends one, and the rest of the command goes on, with what comes after it (a result it still has to fetch or print). All of it (hegemon task halt " + longName(l) + ") only if nothing is left for it to do."
}

// longRules is the part of a task's rules on them. copied: it works in a copy of the project; else reads, or in its folder.
func longRules(copied, reads bool) string {
	s := `- A command that will take longer than about ten minutes (a long test run, training, a measurement, waiting for something on a server) isn't waited for in this session: that would hold this place in the queue for hours. Hand it over:
hegemon task run --title "<2 to 6 words in the user's language: what runs>" --then "<what you do when it's over>" -- <command>
  It goes on by itself, with this session's rights and environment, after your turn, this session and a restart of the server. The user sees its last line in the app: have it print its progress, a line per step with a count ("37/200"), unbuffered, and don't catch or cut its output (no tail, no $(…)): all of it is kept in a file for you. What comes after it, looking at the result and committing, is yours to do then, not the command's. What it starts in a container, a virtual machine or on another computer and leaves running there (a server) is to write into a file and be stopped at the end: else docker exec, multipass exec or ssh may never return. A script of yours may also log finished parts with hegemon task step. Several commands in a row are one: -- sh -c '…'. A secret goes inside: -- hegemon secret run <NAME> -- <command>. What there's only one of is held inside, too: -- hegemon use <name> -- <command>.
  Then do what doesn't depend on it. When only waiting is left: hegemon task wait, and end your turn. `
	switch {
	case reads:
		s += "The place goes to another task."
	case copied:
		s += "The place goes to another task, and this copy stays yours, as it is, while the command runs: what isn't committed can stay so. If the command needs nothing from this folder while it runs (it only waits for a server, say; a script of the project's is copied to a temporary folder first), add --no-files: then commit before you wait, and the copy goes to others too."
	default:
		s += "While the command uses this folder, no other task that changes files can start. If it needs nothing from this folder while it runs, neither to read nor to write (it only waits for a server, say; a script of the project's is copied to a temporary folder first), add --no-files: then leave the folder as for a blocked task before you wait, and the next task starts."
	}
	return s + " This session goes on by itself when the command has ended, failed or gone quiet for long. hegemon task runs shows how they go, hegemon task halt <r1> stops one, hegemon task halt <number> only one process in it."
}
