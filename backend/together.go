package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Several small tasks in one session (the user, Dec 24): small things about one place each read the same
// code, built and installed anew. Whoever starts a task sees what waits and may take a few like it along
// (`lunokod task take`). Each stays a task of its own, with its steps, commits, report and state.
//
// Such tasks share a conversation (Todo.Room). One is its lead: the room's meta.Task, whose Job has the state
// of the session (errors, waits, nudges, the turn to merge); the others' jobs name it (Job.Lead). A task
// reported on while others go on is over at once, and the lead passes on; the last one ends as any task
// does, when the turn is over. What ends the session itself (Stop, errors, silence) is for all of them.
//
// In a copy of the project they share a branch too (Todo.Group), so that the branch named after a task is
// free for what's unfinished of it alone.

// maxTogether is how many tasks one session does, the one it was started for among them.
const maxTogether = 4

// maxOffered is how many waiting tasks a session is shown at its start.
const maxOffered = 12

// lead is the state of the session the task is being done in.
func (a Auto) lead(task string) (Job, bool) {
	j, ok := a.job(task)
	if ok && j.Lead != "" {
		return a.job(j.Lead)
	}
	return j, ok
}

// together is the tasks being done in one session, the lead first. Caller holds c.mu.
func (c *Chat) together(task string) []string {
	l, ok := c.auto().lead(task)
	if !ok {
		return nil
	}
	out := []string{l.Task}
	for _, j := range c.auto().Jobs {
		if j.Lead == l.Task {
			out = append(out, j.Task)
		}
	}
	return out
}

// branch is the one the task is worked on in a copy of the project.
func (t Todo) branch() string {
	if t.Group != "" {
		return t.Group + "-together"
	}
	return t.Key
}

// withKeys is the tasks it was done together with, for the app.
func (t Todo) withKeys() (out []string) {
	for _, r := range t.Runs {
		for _, k := range r.With {
			if !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	return out
}

// cantTake says why the waiting task at i can't be done along with t, "" if it can. Caller holds c.mu.
func (c *Chat) cantTake(t Todo, i int) string {
	o := c.todos[i]
	switch {
	case o.Running:
		return "it's being done already"
	case o.Skipped != "" || o.answered() || o.Room != "":
		return "it was begun in a session of its own"
	case !o.Auto && !o.Go:
		return "the user starts it by hand"
	case o.Follows || o.Waits != "":
		return "it continues another task"
	case o.ReadOnly:
		return "it changes nothing in the files and goes beside the others by itself"
	case o.Alone:
		return "it's to go alone"
	case o.Secrets > 0:
		return "it has a secret attached, for its own session"
	case strings.HasPrefix(strings.TrimSpace(o.Text), "/"):
		return "it's a command, for a session of its own"
	case !c.sameDoer(o, t):
		return "another model is to do it"
	}
	return ""
}

// offer is what waits and could be taken along, for the session that starts on t; "" for nothing. Caller
// holds c.mu.
func (c *Chat) offer(t Todo) string {
	if c.auto().Paused || t.ReadOnly || t.Alone || t.Group != "" || t.answered() || isAround(c.mainDir()) {
		return ""
	}
	var b strings.Builder
	n := 0
	for i, o := range c.todos {
		if o.ID == t.ID || c.cantTake(t, i) != "" {
			continue
		}
		if n++; n <= maxOffered {
			fmt.Fprintf(&b, "- %s %q: %s\n", o.Key, clip(oneLine(o.name()), 100), clip(oneLine(o.Text), 300))
		}
	}
	if n == 0 {
		return ""
	}
	if n > maxOffered {
		fmt.Fprintf(&b, "- and %d more (lunokod task list)\n", n-maxOffered)
	}
	return fmt.Sprintf(`These tasks wait on the list, each for a session of its own:
%sTake along those that are both small (minutes of work each) and about the same place in the project as this one, so that the same code is read and the same thing checked: lunokod task take <ID> [<ID> ...], up to %d. What they share (reading the code, building, checking, installing) is then done once, and each stays a task of its own, with its own commits, steps and report. Being small isn't enough: one about another part of the project stays on the list, however quick it is. Decide it at the start, before you change or build anything; lunokod task show <ID> gives the whole text. Leave what's large or unclear, and take nothing when this task is itself large. Often there's nothing to take: then just do yours.`, b.String(), maxTogether-1)
}

// takeTasks: `lunokod task take <ID> ...` in a task's session. No lock held.
func (c *Chat) takeTasks(r *Chat, keys []string) (string, error) {
	c.autoMu.Lock() // the queue may be about to start one of them
	defer c.autoMu.Unlock()
	c.gitOver()
	r.mu.Lock()
	id := r.meta.Task
	r.mu.Unlock()
	branch, fresh, err := c.shareBranch(id, len(keys))
	if err != nil {
		return "", err
	}
	took := false
	defer func() { // no lock held by then
		if !took {
			branch.back()
		}
	}()
	c.mu.Lock()
	defer c.mu.Unlock()
	lead, on := c.auto().job(id)
	i := c.todoAt(id)
	if !on || i < 0 || lead.Report != "" {
		return "", errors.New("this task isn't being done now: take nothing along")
	}
	t := c.todos[i]
	ids := c.together(id)
	switch {
	case lead.Aside || t.ReadOnly:
		return "", errors.New("this session can't change the project's files, so it takes no other tasks")
	case t.Alone:
		return "", errors.New("this task is to go alone")
	case isAround(c.mainDir()): // whose work the branches in them are would be lost
		return "", errors.New("with repositories inside the project each task has branches of its own there, so the others go in their turn")
	case c.auto().Paused:
		return "", errors.New("the user holds the queue: do only the task you have")
	case len(ids)+len(keys) > maxTogether:
		return "", fmt.Errorf("at most %d tasks in a session, and it has %d: take the ones most like yours, the rest go in their turn", maxTogether, len(ids))
	case !fresh || lead.Copy > 0 && t.Group == "" && branch.to == "":
		return "", errors.New("the work here is under way already (there are commits, or a task is reported on): the others go in their turn")
	}
	var take []string
	for _, k := range keys {
		x := slices.IndexFunc(c.todos, func(o Todo) bool { return strings.EqualFold(o.Key, k) })
		if x < 0 {
			return "", fmt.Errorf("no waiting task %q (lunokod task list). None was taken", k)
		}
		if why := c.cantTake(t, x); why != "" {
			return "", fmt.Errorf("%s can't be taken: %s. None was taken", c.todos[x].Key, why)
		}
		if !slices.Contains(take, c.todos[x].ID) {
			take = append(take, c.todos[x].ID)
		}
	}
	var texts []string
	for _, id := range take { // what's attached first: if it can't be had, nothing has changed yet
		s, err := c.todos[c.todoAt(id)].given(c.meta.ID)
		if err != nil {
			return "", fmt.Errorf("couldn't read what's attached to %s: %v. None was taken", c.todos[c.todoAt(id)].Key, err)
		}
		texts = append(texts, s)
	}
	took = true
	if t.Group == "" {
		c.todos[i].Group = t.Key
	}
	names := []string{}
	for _, id := range take {
		c.join(id, lead)
		x := c.todos[c.todoAt(id)]
		names = append(names, x.Key)
	}
	c.noteTogether(lead.Task)
	c.todos[c.todoAt(lead.Task)].event(evJoined, "Took along: "+strings.Join(names, ", "))
	c.askedFirst("") // those being done come first
	r.mu.Lock()
	for _, id := range take {
		o := c.todos[c.todoAt(id)]
		r.put(&Item{ID: r.newID("n"), Kind: "notice", Text: fmt.Sprintf("Also does here: %s, %s", o.Key, o.name())})
	}
	r.mu.Unlock()
	c.todosChanged()
	log.Printf("chat %s: task %s takes along %s", c.meta.ID[:8], t.Key, strings.Join(names, ", "))
	w, copied := c.workplaceOf(lead.Task)
	out := "Taken: " + strings.Join(names, ", ") + ". Their texts:\n\n" + strings.Join(texts, "\n\n")
	return out + "\n\n" + c.togetherRules(lead.Task, w, copied), nil
}

// sharedBranch is a task's branch renamed for several. to "": it wasn't.
type sharedBranch struct {
	w        workplace
	from, to string
}

func (b sharedBranch) back() {
	if b.to == "" {
		return
	}
	b.w.Branch = b.to
	if err := b.w.renameBranch(b.from); err != nil {
		log.Printf("copy %s: %v", b.w.Dir, err)
	}
}

// shareBranch looks whether the task has just begun: nothing is committed yet, and no task of the session is over. If so, and more are to
// come (n), its branch gets the name of one for several. Before the lock is taken for all the rest, which may still say no.
func (c *Chat) shareBranch(id string, n int) (b sharedBranch, fresh bool, err error) {
	c.mu.Lock()
	j, on := c.auto().job(id)
	i := c.todoAt(id)
	if !on || i < 0 || len(c.todos[i].Runs) == 0 || j.Aside {
		c.mu.Unlock()
		return b, false, nil
	}
	t, ids, dir := c.todos[i], c.together(id), c.projectDir()
	w, copied := c.workplaceOf(id)
	around := isAround(c.mainDir())
	c.mu.Unlock()
	run := t.Runs[len(t.Runs)-1]
	if len(run.With) > len(ids)-1 {
		return b, false, nil
	}
	if !copied {
		return b, !slices.ContainsFunc(run.Repos, func(p RepoMark) bool { return gitHead(filepath.Join(dir, p.Path)) != p.Head }), nil
	}
	if j.Merge != "" || underWay(w.Dir) != "" || !w.onBranch() || w.ahead() != 0 {
		return b, false, nil
	}
	if t.Group == "" && n > 0 && !around && !t.Alone && !t.ReadOnly {
		g := t
		g.Group = t.Key
		if err := w.renameBranch(g.branch()); err != nil {
			return b, false, fmt.Errorf("couldn't get the branch ready: %v. None was taken", err)
		}
		b = sharedBranch{w, w.Branch, g.branch()}
	}
	return b, true, nil
}

// join makes the task one of those done in the lead's session. Caller holds c.mu.
func (c *Chat) join(id string, lead Job) {
	l, i := c.todos[c.todoAt(lead.Task)], c.todoAt(id)
	c.unblock(i)
	c.bindNext(i)
	t := &c.todos[i]
	t.Running, t.Go, t.Sent, t.Changed, t.MergeAt, t.Place = true, false, true, false, 0, nil
	t.Room, t.Session, t.Group = l.Room, l.Session, l.Group
	c.endRun(t, "stopped", "")
	var repos []RepoMark
	if len(l.Runs) > 0 { // the same place, with nothing done there yet
		repos = restMark(l.Runs[len(l.Runs)-1].Repos)
	}
	t.runStart(repos)
	t.event(evStarted, engineOf(c.modelFor(*t)))
	t.event(evJoined, "Taken into the chat of "+l.Key)
	c.tell(newsJoined, *t, l.Key)
	c.setAuto(func(a *Auto) {
		a.Jobs = append(a.Jobs, Job{Task: id, Lead: lead.Task, Copy: lead.Copy, Base: lead.Base, Sent: true})
	})
}

// rejoin takes up again, with the task about to start, those it was being done together with when their
// session ended without a word on them. Not one the user has stopped, or has something to say on: that goes
// on by itself, in its turn. Caller holds c.mu.
func (c *Chat) rejoin(lead Job) {
	t := c.todos[c.todoAt(lead.Task)]
	if t.Group == "" {
		return
	}
	var ids []string
	for _, o := range c.todos {
		if o.ID != t.ID && o.Group == t.Group && o.Room == t.Room && !o.Running && (o.Skipped == "" || o.Failed) && (o.Auto || o.Failed) &&
			o.Waits == "" && !o.answered() && !o.Changed && !o.ReadOnly && !o.Alone && c.sameDoer(o, t) {
			ids = append(ids, o.ID)
		}
	}
	for _, id := range ids {
		c.join(id, lead)
	}
	if len(ids) > 0 {
		c.noteTogether(lead.Task)
		c.askedFirst("")
	}
}

// noteTogether writes into each one's run which others the session does. Caller holds c.mu.
func (c *Chat) noteTogether(lead string) {
	ids := c.together(lead)
	for _, id := range ids {
		t := &c.todos[c.todoAt(id)]
		if len(t.Runs) == 0 {
			continue
		}
		run := t.lastRun()
		run.With = nil
		for _, o := range ids {
			if o != id {
				run.With = append(run.With, c.todos[c.todoAt(o)].Key)
			}
		}
	}
}

// leaveTask: `lunokod task leave <ID>`: one taken along turned out to be large, or something else. Caller
// holds c.mu; begun: there are commits for it.
func (c *Chat) leaveTask(id string, begun bool) (string, error) {
	j, on := c.auto().job(id)
	i := c.todoAt(id)
	if !on || i < 0 || j.Lead == "" {
		return "", errors.New("only a task you took along can be left: this one the session was started for")
	}
	t := &c.todos[i]
	if begun {
		return "", fmt.Errorf("there are commits for %s already: finish it, or report it as blocked", t.Key)
	}
	key := t.Key
	c.setAuto(func(a *Auto) { a.dropJob(id) })
	t.Running, t.Sent, t.Room, t.Session, t.Group = false, false, "", nil, ""
	t.Runs = slices.Clip(t.Runs[:len(t.Runs)-1]) // the next run isn't written over this one: a copy may have it
	t.event(evJoined, "Left for a chat of its own")
	c.tell(newsLeft, *t, "")
	c.noteTogether(j.Lead)
	c.askedFirst("")
	c.todosChanged()
	return key + " is back on the list, for a session of its own. Undo what you changed for it, if anything.", nil
}

// passLead: the session's lead is reported on, and the others go on. Caller holds c.mu.
func (c *Chat) passLead(r *Chat, from string) {
	ids := c.together(from)
	if len(ids) < 2 || ids[0] != from {
		return
	}
	c.passLeadTo(r, ids[1])
}

// passLeadTo makes the task its session's lead, with the state the last one had. Caller holds c.mu.
func (c *Chat) passLeadTo(r *Chat, next string) {
	l, ok := c.auto().lead(next)
	if !ok || l.Task == next {
		return
	}
	from := l.Task
	c.setAuto(func(a *Auto) {
		was, now := &a.Jobs[a.at(from)], &a.Jobs[a.at(next)]
		state := *was
		state.Task, state.Merge, state.MergeAt = next, "", 0
		*was = Job{Task: from, Lead: next, Copy: was.Copy, Base: was.Base, Sent: true}
		*now = state
		for i := range a.Jobs {
			if a.Jobs[i].Lead == from {
				a.Jobs[i].Lead = next
			}
		}
	})
	r.mu.Lock()
	r.meta.Task, r.meta.Title = next, c.todos[c.todoAt(next)].name()
	r.scheduleSave()
	r.mu.Unlock()
}

// reportOne: a task is reported on while others of its session go on: it's over at once. Caller holds c.mu.
func (c *Chat) reportOne(r *Chat, id, how, text string) string {
	c.passLead(r, id)
	j, _ := c.auto().job(id)
	// Whoever merged for the others too lets the next in; what's left asks for its turn again.
	c.setJob(j.Lead, func(l *Job) { l.Merge, l.MergeAt = "", 0 })
	left := c.keysOf(c.together(j.Lead), id)
	j.Report = how
	c.taskOver(j, map[string]string{"done": "done"}[how], text)
	return "Noted. Still to be done and reported on in this session: " + strings.Join(left, ", ") + ". Go on."
}

func (c *Chat) keysOf(ids []string, but string) (out []string) {
	for _, id := range ids {
		if i := c.todoAt(id); i >= 0 && id != but {
			out = append(out, c.todos[i].Key)
		}
	}
	return out
}

// which is the task a command in the session is about: named, or the only one. Caller holds c.mu.
func (c *Chat) which(lead, key string) (string, error) {
	ids := c.together(lead)
	if key == "" {
		if len(ids) > 1 {
			return "", fmt.Errorf("this session does several tasks: say which one, lunokod task <done|blocked> <ID>. Not reported yet: %s", strings.Join(c.keysOf(ids, ""), ", "))
		}
		return lead, nil
	}
	for _, id := range ids {
		if i := c.todoAt(id); i >= 0 && strings.EqualFold(c.todos[i].Key, key) {
			return id, nil
		}
	}
	if len(ids) == 0 {
		return lead, nil // it isn't being done now: said by the command
	}
	return "", fmt.Errorf("%s isn't being done in this session now. It does: %s", key, strings.Join(c.keysOf(ids, ""), ", "))
}

// endTogether: the session ended without a report (it failed): so for those along with the lead. Caller
// holds c.mu.
func (c *Chat) endTogether(lead, why string) {
	ids := c.together(lead)
	if len(ids) < 2 { // or it hadn't begun
		return
	}
	for _, id := range ids[1:] {
		c.setAuto(func(a *Auto) { a.dropJob(id) })
		if i := c.todoAt(id); i >= 0 {
			c.blockTask(i, why, true)
			if signedOutAgent(why) == "" {
				c.tell(newsFailed, c.todos[i], why)
			}
			c.showOutcome(id)
		}
	}
}

// keepBranch: the last task of a shared branch waits for the user: what's on it is this one's now, else the
// branch goes. Caller holds c.mu.
func keepBranch(w workplace, key string) {
	if w.ahead() > 0 && !hasBranch(w.Main, key) {
		if err := w.renameBranch(key); err != nil {
			log.Printf("copy %s: %v", w.Dir, err)
		}
		return
	}
	tidyCopy(w)
}

// ---- what it's given ----

// given is a task's text for a session under way, with where its attachments are.
func (t Todo) given(chat string) (string, error) {
	x, err := readTodoExtra(t.ID)
	if err != nil {
		return "", err
	}
	s := fmt.Sprintf("%s %q:\n%s", t.Key, t.name(), t.Text)
	paths := slices.Clone(x.Paths)
	for n, im := range x.Images { // a command's answer can't show them
		data, err := base64.StdEncoding.DecodeString(im.Data)
		if err != nil {
			return "", err
		}
		ext := strings.TrimPrefix(im.MediaType, "image/")
		if ext == "" || ext == im.MediaType || strings.ContainsAny(ext, "/.+") {
			ext = "jpg"
		}
		p := filepath.Join(filesDir(chat), safeName("u-"+t.ID), fmt.Sprintf("picture-%d.%s", n+1, ext))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return "", err
		}
		if err := os.WriteFile(p, data, 0o600); err != nil {
			return "", err
		}
		paths = append(paths, p)
	}
	if len(paths) > 0 {
		s += "\nAttached, look at them: " + strings.Join(paths, ", ")
	}
	return s, nil
}

// togetherRules is how a session does several tasks. Caller holds c.mu.
func (c *Chat) togetherRules(lead string, w workplace, copied bool) string {
	ids := c.together(lead)
	branch := "the branch you started on"
	merge := ""
	if copied {
		branch = w.Branch
		merge = fmt.Sprintf("\n- You work on the branch %s now, for all of them. Merge once, with all that's finished, then report on each.", w.Branch)
	}
	return fmt.Sprintf(`This session does %d tasks: %s. The rules of the session hold for each of them, and besides:
- Read, build, check and install once for all where you can. But each has its own commits, with its own "Task: <ID>" line; one commit with several such lines only where the changes can't be told apart.
- Steps: lunokod task step <ID> "<...>"; without an ID the step is noted in all of them, for what's done for all.
- A report for each, only on that one: lunokod task done <ID> <<'EOF', or lunokod task blocked <ID> <<'EOF'. Give it as soon as that task is finished and checked, not all at the very end if some are ready before.
- One that needs the user holds up nothing: report it as blocked right away and go on with the others. Its unfinished work goes on a branch named after its own ID; then back to %s.
- One you took along that turns out to be large, or something else: lunokod task leave <ID>, before you commit anything for it.%s
- Your turn ends when all of them are reported on.`, len(ids), strings.Join(c.keysOf(ids, ""), ", "), branch, merge)
}

// togetherNote tells a session that's written to again of the other tasks it does; "" if there are none.
// Caller holds c.mu.
func (c *Chat) togetherNote(lead string, most int) string {
	ids := c.together(lead)
	if len(ids) < 2 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Not reported on yet either, and to be done in this session too:\n")
	for _, id := range ids[1:] {
		t := c.todos[c.todoAt(id)]
		s, err := t.given(c.meta.ID)
		if err != nil {
			s = fmt.Sprintf("%s %q:\n%s", t.Key, t.name(), t.Text)
		}
		b.WriteString("\n" + clip(s, most) + "\n")
	}
	w, copied := c.workplaceOf(lead)
	return b.String() + "\n" + c.togetherRules(lead, w, copied)
}

// openingOf: the session the task is done in is being got ready. Caller holds c.mu.
func (c *Chat) openingOf(id string) bool {
	l, ok := c.auto().lead(id)
	return c.opening[id] || ok && c.opening[l.Task]
}

// gettingReady is openingOf till only its agent is waited for: what's written to it then comes after the task's text (whenUp). Caller holds c.mu.
func (c *Chat) gettingReady(id string) bool {
	if !c.openingOf(id) {
		return false
	}
	i := c.todoAt(id)
	if i < 0 {
		return true
	}
	r := getChat(c.todos[i].Room)
	if r == nil {
		return true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.after) == 0
}

// inSessionOf is for the list the chats get. Caller holds c.mu.
func (c *Chat) inSessionOf(id string) string {
	if ids := c.together(id); len(ids) > 1 {
		return " (in one session with " + strings.Join(c.keysOf(ids, id), ", ") + ")"
	}
	return ""
}

// aboutTask names the task in what the user says to a session that does several. Caller holds c.mu.
func (c *Chat) aboutTask(id, note string) string {
	i := c.todoAt(id)
	if i < 0 || len(c.together(id)) < 2 {
		return note
	}
	return strings.Replace(note, "<lunokod-note>\n", fmt.Sprintf("<lunokod-note>\nThis is about %s (%q), one of the tasks of this session. ", c.todos[i].Key, c.todos[i].name()), 1)
}

// ---- whose commits ----

var taskTrailer = regexp.MustCompile(`(?mi)^\s*Task:\s*(hgm-[a-z0-9]{6})\b`)

// commitTasks is the tasks each of these commits names, by its short hash.
func commitTasks(dir, revs string) map[string][]string {
	out, _ := git(dir, "log", "-n", "200", "--format=%h%x00%B%x01", revs, "--")
	m := map[string][]string{}
	for _, c := range strings.Split(out, "\x01") {
		if hash, body, ok := strings.Cut(strings.TrimSpace(c), "\x00"); ok {
			for _, k := range taskTrailer.FindAllStringSubmatch(body, -1) {
				m[hash] = append(m[hash], strings.ToLower(k[1]))
			}
		}
	}
	return m
}

// ofTask leaves out the commits made for the others of the session. One that names no task of it stays with all.
func ofTask(cs []Commit, tasks map[string][]string, key string, with []string) []Commit {
	if len(with) == 0 {
		return cs
	}
	var out []Commit
	for _, c := range cs {
		names := tasks[c.Hash]
		if slices.Contains(names, key) || !slices.ContainsFunc(names, func(k string) bool { return slices.Contains(with, k) }) {
			out = append(out, c)
		}
	}
	return out
}

// ownCommits is what's committed for the task alone since its run began, wherever it works; main: the project's folder.
func ownCommits(t Todo, w workplace, copied bool, main string) (out []string) {
	if len(t.Runs) == 0 {
		return nil
	}
	for _, p := range t.Runs[len(t.Runs)-1].Repos {
		dir, from := filepath.Join(main, p.Path), p.Head
		if copied {
			dir, from = w.Dir, w.Base
		}
		if from == "" || copied && p.Path != "." {
			continue
		}
		for h, keys := range commitTasks(dir, from+"..HEAD") {
			if slices.Contains(keys, t.Key) {
				out = append(out, h)
			}
		}
	}
	return out
}

// landedTogether notes merged commits with the tasks they name; those that name none are the lead's. Caller
// holds c.mu.
func (c *Chat) landedTogether(lead, path, base string, commits []Commit, tasks map[string][]string) {
	of := map[string][]Commit{}
	for _, x := range commits {
		found := false
		for _, k := range tasks[x.Hash] {
			if i := slices.IndexFunc(c.todos, func(t Todo) bool { return t.Key == k }); i >= 0 && !slices.Contains(of[c.todos[i].ID], x) {
				of[c.todos[i].ID], found = append(of[c.todos[i].ID], x), true
			}
		}
		if !found {
			of[lead] = append(of[lead], x)
		}
	}
	for id, cs := range of {
		if i := c.todoAt(id); i >= 0 {
			c.todos[i].landed(path, cs)
			c.todos[i].event(evMerged, fmt.Sprintf("Merged into %s: %s", base, plural(len(cs), "commit")))
		}
	}
}
