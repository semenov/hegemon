package main

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// The project's chat puts right what hangs or is stuck in its tasks (hgm-5v2emw; the user, Dec 26, of a chat that had found a hung
// command, knew what to do, and asked for leave since "a task started the process, not me": "explain to the projects' chats that they're
// managers and answer for the work of the agents, so they can stop their tasks, start them and so on"). managePrompt says so, and these are its means:
// `hegemon task stop`, `runs`, `halt` and `start all`.
//
// They go through the server, so they work the same from the sandboxes of Codex and Antigravity, where a command can end no process
// but its own; and they reach nothing but what this project's tasks have started.

// manageRev brought managePrompt.
const manageRev = 28

// managePrompt is a part of managerPrompt; chats that knew that before get it by itself.
const managePrompt = `- What hangs, is stuck or has fallen over in this project's tasks is yours to put right, at once and without asking. The user has asked you for that once and for all: whatever these tasks have started (their sessions, their long commands, the processes in those) counts as yours, also where you're told to stop only what you started yourself. So never "a task started it, not I: shall I stop it?". Do it, then tell the user in a sentence or two what it was and what you did.
  - First make sure that it hangs and isn't only slow: when its output last changed, whether its processes use the processor, what it waits for. And see that what it has made so far isn't lost: end the one process that hangs rather than all of the command, if the rest can go on without it. If much would be lost and you can't prevent it, ask.
  - hegemon task runs: the tasks' long commands, with their output and processes; hegemon task runs <task's ID>: of one. hegemon task halt <task's ID> <r1> ends such a command, hegemon task halt <task's ID> <process number> one process in it, and the rest goes on. hegemon task stop <task's ID> stops a task where it is, with its commands: nothing is lost, and it waits for hegemon task start, which has it go on in its session. Both take why on standard input, a sentence in the user's language: the task's session gets it, and the user sees it in the task's history.
  - A task that goes wrong or round in circles: a word to it with hegemon task answer, also while it works. One that failed: look why (hegemon task show). If the cause is gone, or it was chance, start it again; if something has to be put right first, do that or add a task for it. If it fails the same way again, don't try a third time: tell the user what's in the way and what you suggest. If the whole list has stopped by itself: hegemon task start all, once the cause is gone.
  - Not yours: what the user stopped, put on hold or keeps for later themselves; programs that no task of this project started; other projects' tasks; what others use on a server. Stopping isn't cancelling: for that the rule above holds.`

// manageWords is it alone, for a chat going on.
func manageWords(h having) string {
	if h.Others {
		return managePrompt
	}
	return swapped(managePrompt, managerAlone)
}

// manageNews goes before it to a chat that has been the manager already.
const manageNews = "As the manager of this project you now have the means to stop and start its tasks yourself. This holds from now on, in place of only saying what holds a task up:\n\n"

// manageHere is that for HQ, which has it in planningPrompt.
const manageHere = "What hangs or is stuck in something you gave out from here, and the project's own chat hasn't put right, you put right yourself, without asking, and then say what you did; in other tasks when the user says so. " + manageMeans

const manageMeans = "hegemon task runs <task's ID>: its long commands, with their output and processes. hegemon task halt <task's ID> <r1, or the number of one process in it> ends that; hegemon task stop <task's ID> stops the task where it is, and hegemon task start has it go on: both with why on standard input, a sentence in the user's language. First make sure that it hangs and isn't only slow, and that what it has made isn't lost. What the user stopped or put on hold themselves you don't start."

// tellManage: those that hear of managerPrompt or planningPrompt now get it there.
func (c *Chat) tellManage() bool {
	from := managerRev
	if c.isPlanning() {
		from = planningRev
	}
	return c.ofProject() && c.meta.PromptRev >= from && c.meta.PromptRev < manageRev
}

// ---- stopping a task ----

// stoppedBy is who stopped a task that waits to be started again since: "" the user, else as in the event's Who. Caller holds c.mu.
func (t Todo) stoppedBy() (who, why string, ok bool) {
	if t.Running || t.Auto || t.Done > 0 {
		return "", "", false
	}
	for _, e := range slices.Backward(t.Events) {
		switch e.Kind {
		case evStopped:
			return e.Who, e.Text, true
		case evStarted, evRestored:
			return "", "", false
		}
	}
	return "", "", false
}

// stoppedNote tells the session that goes on why it was stopped, if that wasn't the user's doing.
func (t Todo) stoppedNote() string {
	last := false // its start now is noted already
	for _, e := range slices.Backward(t.Events) {
		switch {
		case e.Kind == evStarted && last:
			return ""
		case e.Kind == evStarted:
			last = true
		case e.Kind == evStopped && e.Who != "":
			return " The agent of the project's chat, its manager, had stopped it: “" + e.Text + "” Mind that, so that it doesn't come to the same again."
		case e.Kind == evStopped:
			return ""
		}
	}
	return ""
}

// usersHold is why a turn with no word of the user's doesn't set the task going: they stopped it. Caller holds c.mu.
func (c *Chat) usersHold(t *Todo, how string) error {
	if a := c.auto(); how == "start" && a.Paused && a.Why == "" {
		return errors.New("the user has put the project's tasks on hold themselves: only they let them go")
	}
	if who, _, ok := t.stoppedBy(); ok && who == "" {
		return fmt.Errorf("the user stopped %s themselves: only they start it again", t.Key)
	}
	return nil
}

var (
	stopWait  = 15 * time.Second // for the agent to break off; then it's ended
	hangsKill = 5 * time.Second  // for a process, then it's killed
)

// stopTask stops a task from the project's chat or HQ (by), as Stop in its conversation does. No lock held.
func (c *Chat) stopTask(key, why, by string) (string, error) {
	c.mu.Lock()
	t := c.findTask(key)
	switch {
	case t == nil:
		c.mu.Unlock()
		return "", fmt.Errorf("no task %q in this project (`hegemon task list`)", key)
	case t.Cancelled || t.Done > 0:
		c.mu.Unlock()
		return "", fmt.Errorf("%s isn't being done: it's over", t.Key)
	}
	id, key := t.ID, t.Key
	j, on := c.auto().lead(id)
	if !on {
		defer c.mu.Unlock()
		return c.holdTask(t, why, by)
	}
	if c.opening == j.Task {
		c.mu.Unlock()
		return "", fmt.Errorf("%s is just being started: try again in a moment", key)
	}
	if j.Report != "" && j.Report != putAsideToMerge {
		c.mu.Unlock()
		return "", fmt.Errorf("%s has just reported: look again in a moment (hegemon task show %s)", key, key)
	}
	ids := c.together(j.Task)
	others := c.keysOf(ids, id)
	room := t.Room
	c.setJob(j.Task, func(j *Job) { j.StopBy, j.StopWhy = by, why })
	c.mu.Unlock()
	log.Printf("chat %s: task %s: stopped from %s", c.meta.ID[:8], key, by)

	going := func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		_, on := c.auto().job(id)
		return on
	}
	r := getChat(room)
	busy := false
	if r != nil {
		r.mu.Lock()
		busy = r.busy()
		r.mu.Unlock()
	}
	if busy {
		interrupt(room)
		for end := time.Now().Add(stopWait); going() && time.Now().Before(end); {
			time.Sleep(50 * time.Millisecond)
		}
	}
	if r != nil { // it doesn't hear, or something of it goes on in the background
		gone := func() {}
		stuck := going()
		r.mu.Lock()
		if stuck && r.busy() || len(r.state.Background) > 0 {
			gone = r.cutOff()
		}
		r.mu.Unlock()
		gone()
	}
	if going() {
		c.roomTurnEnded(j.Task, "", true)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.findTask(key)
	if now == nil {
		return "", fmt.Errorf("%s is gone", key)
	}
	if who, _, ok := now.stoppedBy(); !ok || who == "" {
		return key + " had come to its end by itself just then: hegemon task show " + key, nil
	}
	s := key + " is stopped where it was, and its session keeps all it knows. It goes on with hegemon task start " + key + ", and then hears why you stopped it."
	if len(others) > 0 {
		s += " The same session did these too, so they're stopped as well: " + strings.Join(others, ", ") + "."
	}
	return s, nil
}

// holdTask: it isn't being done, so it doesn't start by itself any more. Caller holds c.mu.
func (c *Chat) holdTask(t *Todo, why, by string) (string, error) {
	switch {
	case t.Parked:
		return "", fmt.Errorf("%s isn't at work: it waits for %s. A command of its own is ended with hegemon task halt (hegemon task runs %s)", t.Key, t.waitsFor(), t.Key)
	case t.Skipped != "":
		return "", fmt.Errorf("%s isn't being done: it has stopped by itself (hegemon task show %s)", t.Key, t.Key)
	case t.answered():
		return "", fmt.Errorf("%s isn't being done yet: it goes on with an answer in a moment. Stop it then", t.Key)
	case !t.Auto && !t.Go:
		return "", fmt.Errorf("%s isn't being done, and doesn't start by itself", t.Key)
	}
	t.Auto, t.Go = false, false
	t.stopped(by, why)
	c.todosChanged()
	return t.Key + " hadn't begun. It doesn't start by itself now, till hegemon task start " + t.Key + ".", nil
}

func (t *Todo) stopped(by, why string) {
	t.event(evStopped, cmp.Or(why, "Stopped"))
	t.Events[len(t.Events)-1].Who = by
}

// letAllGo lets the list go on that has stopped by itself, or that the user has put on hold, if it's their word now. Caller holds c.mu.
func (c *Chat) letAllGo() (string, error) {
	a := c.auto()
	switch {
	case !a.Paused:
		return "The tasks aren't on hold.", nil
	case a.Why == "" && c.turnBy(nil) != "":
		return "", errors.New("the user has put the project's tasks on hold themselves: only they let them go")
	}
	c.unhold()
	go c.autoStep()
	return "The project's tasks go on, those that had failed too.", nil
}

// unhold: the list isn't on hold any more. Caller holds c.mu.
func (c *Chat) unhold() {
	if c.auto().Paused { // another go at what failed; what Claude asked needs the user's word
		for i := range c.todos {
			if c.todos[i].Failed {
				c.unblock(i)
			}
		}
		c.todosChanged()
	}
	c.setAuto(func(a *Auto) { a.Paused, a.Why, a.Fails = false, "", 0 })
}

// ---- the long commands ----

// chatRuns is `hegemon task runs` in the project's chat: of one task, or of all. No lock held.
func (c *Chat) chatRuns(key string) (string, error) {
	id := ""
	if key != "" {
		c.mu.Lock()
		t := c.findTask(key)
		if t != nil {
			id = t.ID
		}
		c.mu.Unlock()
		if t == nil {
			return "", fmt.Errorf("no task %q in this project (`hegemon task list`)", key)
		}
	}
	runs := linksWhere(func(l *Link) bool {
		return l.Kind == linkRun && l.Run.How == "" && l.From.Chat == c.meta.ID && (id == "" || l.From.Task == id)
	})
	table := processes()
	all := usersIn(table)
	var b strings.Builder
	for _, l := range runs {
		fmt.Fprintf(&b, "%s, %s:\n%s", l.From.Key, clip(oneLine(l.From.Title), 100), describeInside(l, table, all))
	}
	c.mu.Lock()
	var at []Todo
	for _, t := range c.todos {
		if t.Room != "" && (id == "" && t.Running || t.ID == id) {
			at = append(at, t)
		}
	}
	c.mu.Unlock()
	if len(all) == 0 {
		at = nil
	}
	for _, t := range at {
		for _, u := range sessionUses(t.Room, table) {
			fmt.Fprintf(&b, "%s, %s:\n%s", t.Key, clip(oneLine(t.name()), 100), describeUse(u, all)+describeTree(treeOf(u.process, table)))
		}
	}
	if b.Len() == 0 {
		return "No long command (hegemon task run) runs, nor one under hegemon use. What a session has under way itself ends with hegemon task stop.", nil
	}
	return strings.TrimSpace(b.String()), nil
}

// describeInside is describeRun with who waits for what it holds, and its processes.
func describeInside(l Link, table []process, all []useOf) string {
	s, list := describeRun(l), processesOf(l, table)
	for _, u := range all {
		if w := lineWords(u.line(all)); w != "" && slices.ContainsFunc(list, func(p process) bool { return p.pid == u.pid }) {
			s += "  " + w + ".\n"
		}
	}
	return s + describeTree(list)
}

func describeTree(list []process) string {
	var b strings.Builder
	b.WriteString("  its processes (number, running for, processor time used, share of the processor now):\n")
	for i, p := range list {
		if i == 40 {
			fmt.Fprintf(&b, "    and %d more\n", len(list)-i)
			break
		}
		fmt.Fprintf(&b, "    %s%d  %s  %s  %s%%  %s\n", strings.Repeat("  ", p.depth), p.pid, p.age, p.used, p.share, clip(oneLine(p.cmd), 160))
	}
	return b.String()
}

// haltRun is `hegemon task halt <task> <r1 or a process number>` in the project's chat. No lock held.
func (c *Chat) haltRun(req localRequest, by string) (string, error) {
	c.mu.Lock()
	t := c.findTask(req.Key)
	id, key, room := "", "", ""
	if t != nil {
		id, key, room = t.ID, t.Key, t.Room
	}
	c.mu.Unlock()
	switch {
	case t == nil:
		return "", fmt.Errorf("no task %q in this project (`hegemon task list`)", req.Key)
	case req.Part == "" || req.Text == "":
		return "", errors.New("which one, and why? hegemon task halt " + key + " <r1, or the number of a process in it (hegemon task runs " + key + ")>, with why on standard input")
	}
	runs, why := longRuns(id), clip(oneLine(req.Text), 1000)
	for _, l := range runs {
		if !strings.EqualFold(longName(l), req.Part) {
			continue
		}
		editLink(l.ID, func(l *Link) { l.Run.Why = why })
		return stopAndSee(l, by) + " The session of " + key + " hears that and why, and goes on by itself.", nil
	}
	pid, err := strconv.Atoi(req.Part)
	if err != nil {
		return "", fmt.Errorf("no command %q of %s runs (hegemon task runs %s)", req.Part, key, key)
	}
	for _, l := range runs {
		name, err := endProcess(l, pid)
		if name == "" && err == nil {
			continue
		}
		if err != nil {
			return "", err
		}
		log.Printf("run %s of task %s: its process %d ended from %s", longName(l), key, pid, by)
		editLink(l.ID, func(l *Link) {
			if l.Run.How == "" {
				l.Run.Freed = append(slices.Clone(l.Run.Freed), fmt.Sprintf("%s: %s", clip(name, 200), why))
			}
		})
		c.noteFreed(id, why, by)
		time.Sleep(1500 * time.Millisecond) // the rest finds out
		lookLong(l)
		s := fmt.Sprintf("Process %d is ended (%s). ", pid, clip(oneLine(name), 160))
		if now, ok := linkByID(l.ID); ok && now.Run.How == "" {
			return s + longName(l) + " goes on without it: look in a moment whether it gets anywhere (hegemon task runs " + key + ").", nil
		} else if ok {
			return s + longName(l) + " has come to its end with that (" + now.Run.How + "), and the session of " + key + " goes on by itself.", nil
		}
		return strings.TrimSpace(s), nil
	}
	name, err := endOne(func() (list []process) { // one under hegemon use in the session itself (queue.go)
		table := processes()
		for _, u := range sessionUses(room, table) {
			list = append(list, treeOf(u.process, table)...)
		}
		return list
	}, pid)
	if err != nil {
		return "", err
	}
	if name != "" {
		log.Printf("task %s: process %d of its session ended from %s", key, pid, by)
		c.noteFreed(id, why, by)
		return fmt.Sprintf("Process %d is ended (%s). It was started in the session of %s itself, which sees that it ended but not why: if it has to know, tell it with hegemon task answer %s.", pid, clip(oneLine(name), 160), key, key), nil
	}
	return "", fmt.Errorf("no process %d in the long commands of %s, nor under hegemon use in its session (hegemon task runs %s). Only those can be ended so; what else its session has under way ends with hegemon task stop %s", pid, key, key, key)
}

// noteFreed puts it into the task's history. No lock held.
func (c *Chat) noteFreed(id, why, by string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := c.todoAt(id); i >= 0 {
		c.todos[i].event(evFreed, why)
		c.todos[i].Events[len(c.todos[i].Events)-1].Who = by
		c.todosChanged()
	}
}

type process struct {
	pid, parent, depth     int
	age, used, share, stat string
	cmd                    string
}

// processes is all that run on the computer.
func processes() []process {
	cmd := exec.Command("/bin/ps", "-axww", "-o", "pid=,ppid=,etime=,time=,pcpu=,stat=,command=")
	cmd.Env = []string{"LC_ALL=C"}
	out, err := cmd.Output()
	if err != nil {
		log.Printf("ps: %v", err)
	}
	var list []process
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 7 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		parent, err2 := strconv.Atoi(f[1])
		if err1 == nil && err2 == nil {
			list = append(list, process{pid: pid, parent: parent, age: f[2], used: f[3], share: f[4], stat: f[5], cmd: strings.Join(f[6:], " ")})
		}
	}
	return list
}

// processesOf is those of a long command, each after the one that started it. They're found from its runner down, not by the number in
// state.json: the task's sandbox can write there, and would have us end what it may not.
func processesOf(l Link, table []process) []process {
	for _, p := range table {
		if strings.HasSuffix(p.cmd, " runner "+strings.Join(strings.Fields(l.Run.Folder), " ")) && p.pid > 1 {
			return under(p.pid, 0, table)
		}
	}
	return nil
}

// under is what a process has started, each after the one that started it.
func under(pid, depth int, table []process) (out []process) {
	of := map[int][]process{}
	for _, p := range table {
		of[p.parent] = append(of[p.parent], p)
	}
	var walk func(pid, depth int)
	walk = func(pid, depth int) {
		for _, p := range of[pid] {
			if p.pid == pid || strings.HasPrefix(p.stat, "Z") {
				continue
			}
			p.depth = depth
			out = append(out, p)
			walk(p.pid, depth+1)
		}
	}
	walk(pid, depth)
	return out
}

func treeOf(p process, table []process) []process {
	return append([]process{p}, under(p.pid, 1, table)...)
}

// endProcess ends one process of the command; "" if it has no such one.
func endProcess(l Link, pid int) (name string, err error) {
	return endOne(func() []process { return processesOf(l, processes()) }, pid)
}

// endOne ends one of these, which are looked up anew each time.
func endOne(list func() []process, pid int) (name string, err error) {
	there := func() string {
		for _, p := range list() {
			if p.pid == pid {
				return p.cmd
			}
		}
		return ""
	}
	if name = there(); name == "" {
		return "", nil
	}
	for _, how := range []struct {
		sig  syscall.Signal
		wait time.Duration
	}{{syscall.SIGTERM, hangsKill}, {syscall.SIGKILL, 3 * time.Second}} {
		if there() != name { // the number may be another's by now
			return name, nil
		}
		if err := syscall.Kill(pid, how.sig); err != nil && !errors.Is(err, syscall.ESRCH) {
			return name, fmt.Errorf("process %d can't be ended: %v", pid, err)
		}
		for end := time.Now().Add(how.wait); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
			if there() != name {
				return name, nil
			}
		}
	}
	return name, fmt.Errorf("process %d doesn't end, even killed", pid)
}

// unseenQuiet: a command has gone quiet, and its task's session, woken to look, got no place for this long: the project's chat hears.
var unseenQuiet = 3 * time.Minute

func (l Link) unseen() time.Duration {
	if l.Run.Queue {
		return unseenQuiet / 3
	}
	return unseenQuiet
}

// tellQuiet: no lock held.
func tellQuiet(l Link) {
	n := len(l.Replies)
	if n == 0 || l.Run.Told || !l.unsent() || l.Replies[n-1].How != "quiet" || time.Since(time.UnixMilli(l.Replies[n-1].At)) < l.unseen() {
		return
	}
	editLink(l.ID, func(l *Link) { l.Run.Told = true })
	c := l.From.chat()
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := c.todoAt(l.From.Task); i >= 0 {
		c.tell(newsQuiet, c.todos[i], longName(l)+", "+l.Run.Title+". "+l.Replies[n-1].Text)
	}
}
