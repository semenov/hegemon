package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Cancelling a task (hgm-4cb2f4; the user, Dec 25: "a task had been made, then things changed, and it had to be closed,
// cancelled, so that it isn't done"). It never starts by itself, and stays in the list and the history with when, by whom
// and why. Deleting is another thing: nothing is left then.
//
// A cancelled task is kept among the finished ones (doneTodos, the status "done") with a mark, so that a server from before
// this, after a rollback, doesn't take it for work to do. It counts neither as done nor as failed. How it stood is
// kept beside it (Todo.Was), and it can go back to work from there.
//
// The state changes at once, under the chat's lock, and the agent at work on it is ended that moment (cutOff). The rest
// takes seconds and goes apart (clearAfter): the agent is really gone, its copy is given up with its work left on the task's
// branch. No other task starts till then (Chat.clearing). A server that ends in between loses nothing: the agents end with
// it, and a copy left as it was is parked when it's given to another (openCopy).
//
// What it had asked other projects for goes the way of all links: stepTasks sees that the one who asked is cancelled, and
// does the same to what nobody has begun; a task that waits for a cancelled one is woken and told why.

// Lost is the task this one was to continue, which was cancelled; Auto is the switch as it was before that.
type Lost struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Auto bool   `json:"auto,omitempty"`
}

// Who cancelled it, in the event's Who: "" is the user in the app, byChat the project's chat, byPlanning HQ; else the
// key of the task it was asked for by, cancelled along with that.

const leftInFolder = "folder" // Todo.Left

const cancelledFirst = "It was cancelled: return it to work first"

// isCancelled is what an agent hears that wants something else of it.
func (t *Todo) isCancelled() error {
	return fmt.Errorf("%s was cancelled. If it's to be done after all: hegemon task restore %s", t.Key, t.Key)
}

// asWas is what's kept of a task about to be cancelled: how it stood. The rest it still has.
func (c *Chat) asWas(i int) *Todo {
	w := c.todos[i].own()
	if w.Follows && !w.Ready && w.After == "" && i > 0 { // by its place on the list, which it's about to lose
		w.After = c.todos[i-1].ID
	}
	w.Text, w.Events, w.Runs, w.Was, w.Talking, w.Answering, w.Thumb, w.Files = "", nil, nil, nil, nil, nil, "", nil
	return &w
}

// cancelTask: caller holds c.mu. note is what it has come to, for an agent.
func (c *Chat) cancelTask(id, reason, by string) (note string, err error) {
	i := c.todoAt(id)
	if i < 0 {
		switch t := c.anyTask(id); {
		case t == nil:
			return "", errors.New("No such task")
		case t.Cancelled:
			return "", errors.New("It's cancelled already")
		}
		return "", errors.New("It's done already: there's nothing to cancel")
	}
	j, on := c.auto().job(id)
	if on && j.Report == "done" {
		return "", errors.New("It has just reported: look again in a moment")
	}
	was, t, main := c.asWas(i), c.todos[i], c.mainDir()
	r, ids := getChat(t.Room), c.together(id)
	shared := len(ids) > 1
	c.countCost(&t)

	// Those that continue it, before it's gone from the list.
	var lost *Todo
	next := c.chain(i)
	for k := range c.todos {
		if c.todos[k].Waits == id {
			c.todos[k].Waits = ""
		}
		if c.todos[k].After == id {
			c.todos[k].After = ""
		}
	}
	if len(next) > 0 {
		n := &c.todos[next[0]]
		n.Follows = false
		if !n.asked() {
			n.Lost, n.Auto = &Lost{t.Key, t.name(), n.Auto}, false
		}
		cp := *n
		lost = &cp
	}

	gone := func() {}
	switch {
	case on && shared: // the others go on in that session
		if r != nil {
			c.passLead(r, id)
		}
		c.keepLater(t, main)
		if l, ok := c.auto().lead(id); ok { // not with its commits: the turn to merge is asked for anew
			c.setJob(l.Task, func(l *Job) { l.Merge, l.MergeAt = "", 0 })
			if r != nil && l.Sent && l.Until == 0 && l.Err == "" && c.opening != l.Task {
				w, copied := c.workplaceOf(l.Task)
				left := c.keysOf(ids, id)
				go func(t Todo) {
					c.gitOver() // its commits have their own branch by then
					c.tellCancelled(r, t, left, reason, w, copied)
				}(t)
			}
		}
	case t.Group != "": // of several whose session has ended: they go on without it
		c.keepLater(t, main)
	}
	if r != nil && (on && !shared || (t.Talking != nil || t.Answering != nil) && !c.atWork(t.Room)) {
		r.mu.Lock()
		gone = r.cutOff()
		r.put(&Item{ID: r.newID("n"), Kind: "notice", Text: "The task was cancelled"})
		r.scheduleSave()
		r.mu.Unlock()
	}
	c.setAuto(func(a *Auto) { a.dropJob(id) })
	runs := longRuns(id)
	stopRuns(id, "gone")

	if len(t.Runs) > 0 {
		if t.Model, t.Effort = c.doer(t); engineOf(t.Model) == "" { // who was at it, as finishTask
			t.Model, t.Ran = "", roomModel(t.Room)
		}
		if t.inFolderLast() {
			t.Left = leftInFolder
		}
	}
	t.Group = ""
	t.event(evCancelled, reason)
	t.Events[len(t.Events)-1].Who = by
	t.runEnd("cancelled", c.sessionOf(&t)) // looked at once it's off the list
	t.Was, t.Cancelled, t.Result, t.Done = was, true, reason, time.Now().UnixMilli()
	t.Running, t.Go, t.Skipped, t.Failed, t.Replies, t.Asked = false, false, "", false, nil, ""
	t.Parked, t.Relay, t.MergeAt, t.Holds, t.NoCopy, t.Waits, t.After, t.Changed, t.Lost = false, "", 0, 0, "", "", "", false, nil
	t.Talking, t.Answering, t.Undoing = nil, nil, nil
	t.Answer, t.AnswerWith, t.AnswerBy, t.Talked = "", nil, "", false // what came with it stays in its file

	i = c.todoAt(id)
	c.todos = append(append([]Todo{}, c.todos[:i]...), c.todos[i+1:]...)
	c.doneTodos = append([]Todo{t}, c.doneTodos...)
	c.lookLater(&t)
	c.askedFirst("")
	if by == byPlanning { // it knows: it did it
		for _, l := range linksWhere(func(l *Link) bool { return l.Closed == 0 && l.Kind == linkGiven && l.does(id) }) {
			editLink(l.ID, func(l *Link) {
				for k := range l.Tasks {
					if l.Tasks[k].ID == id {
						l.Tasks[k].Told, l.Tasks[k].Over = "cancelled", true
					}
				}
			})
		}
	}
	note = t.cancelNote(on && !shared, runs, lost)
	if by != byChat {
		c.tell(newsCancelled, t, t.cancelledBy()+note)
	}
	log.Printf("chat %s: task %s: cancelled (%s)", c.meta.ID[:8], t.Key, cmp.Or(by, "the user"))
	c.clearing++
	c.todosChanged()
	go c.clearAfter(id, gone, runs, !shared)
	return note, nil
}

// inFolderLast: its last go was in the project's folder itself, and could write there.
func (t Todo) inFolderLast() bool {
	if len(t.Runs) == 0 || t.ReadOnly {
		return false
	}
	return !slices.ContainsFunc(t.Runs[len(t.Runs)-1].Repos, func(p RepoMark) bool { return p.Copy > 0 })
}

// keepLater: caller holds c.mu.
func (c *Chat) keepLater(t Todo, main string) {
	t, base := t.own(), c.folderBase()
	c.later(func() { c.keepOwn(t, main, base) })
}

// keepOwn puts what several tasks have committed to their shared branch on a branch of this one's name too, if some of it is
// this one's: the others take it out of theirs. base: what they began from, if the task doesn't know. No lock held.
func (c *Chat) keepOwn(t Todo, main, base string) {
	branch := t.branch()
	if len(t.Runs) == 0 || t.Key == "" || !hasBranch(main, branch) || hasBranch(main, t.Key) {
		return
	}
	if base = cmp.Or(t.Runs[len(t.Runs)-1].base(), base); base == "" {
		base = mergeBase(main)
	}
	for _, keys := range commitTasks(main, base+"..refs/heads/"+branch) {
		if slices.Contains(keys, t.Key) {
			if _, err := git(main, "branch", t.Key, branch); err != nil {
				log.Printf("chat %s: task %s: %v", c.meta.ID[:8], t.Key, err)
			}
			return
		}
	}
}

// tellCancelled tells a session that does several tasks that one of them is no more. No lock held.
func (c *Chat) tellCancelled(r *Chat, t Todo, left []string, reason string, w workplace, copied bool) {
	s := fmt.Sprintf("The task %s (%q) was cancelled", t.Key, t.name())
	if reason != "" {
		s += ": " + reason
	}
	s += ". Stop what you do for it alone, and don't report on it."
	if copied {
		s += fmt.Sprintf(" Nothing of it may be merged. What's committed for it is kept on the branch %[1]s: if there is such a branch, take those commits out of %[2]s (git rebase --onto, or git revert where that's simpler). What isn't committed yet: commit it to %[1]s, then go back to %[2]s. If the others need a part of it, keep that part, in a commit with their ID.", t.Key, w.Branch)
	} else {
		s += " Leave what's done of it in the folder as it is, as long as the project works; undo what is half done and breaks something."
	}
	s += " Go on with the rest: " + strings.Join(left, ", ") + "."
	status, resp := r.send(messageIn{Text: t.Key + " is cancelled.", From: fromTasks, note: "<hegemon-note>\nThis message is from the app. " + s + "\n</hegemon-note>"})
	if status != 200 {
		log.Printf("chat %s: the session of %s wasn't told: %v", c.meta.ID[:8], t.Key, resp)
	}
}

// clearAfter: the task is off the list; its session ends, and its copy is free for others. whole: nobody else was at work in
// that session. No lock held.
func (c *Chat) clearAfter(id string, gone func(), runs []Link, whole bool) {
	stopping := !serving.TryRLock()
	if !stopping {
		defer serving.RUnlock()
	}
	gone()
	runsEnded(runs)
	c.autoMu.Lock() // whoever was about to write to it has done so
	c.gitOver()
	c.mu.Lock()
	t, main := Todo{}, c.mainDir()
	if x := c.anyTask(id); x != nil {
		t = x.own()
	}
	gone = func() {}
	if r := getChat(t.Room); whole && t.Cancelled && r != nil && !c.atWork(t.Room) && !c.talkingIn(t.Room) {
		r.mu.Lock()
		gone = r.cutOff()
		r.mu.Unlock()
	}
	c.mu.Unlock()
	gone()
	if whole && !stopping && t.Cancelled && len(t.Runs) > 0 && len(longRuns(id)) == 0 {
		c.freeShared(t, main)
		c.freeCopy(t, main)
	}
	c.mu.Lock()
	x, dir := c.anyTask(id), c.projectDir()
	if x != nil {
		t = x.own()
	}
	c.mu.Unlock()
	if x != nil && t.Cancelled {
		t.lookAgain(dir)
	}
	c.mu.Lock()
	if x = c.anyTask(id); x != nil && x.Cancelled && len(x.Runs) > 0 && len(x.Runs) == len(t.Runs) {
		x.lastRun().Repos = t.Runs[len(t.Runs)-1].Repos
	}
	c.clearing--
	c.todosChanged()
	c.mu.Unlock()
	c.autoMu.Unlock()
	if !stopping {
		stepLinks()
		c.autoStep()
	}
}

// runsEnded waits until long commands that were told to stop are really over: they work in the task's copy. One whose runner
// doesn't end it holds the copy by itself (heldCopies).
func runsEnded(runs []Link) {
	for end := time.Now().Add(runnerKill + 5*time.Second); len(runs) > 0 && time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		runs = slices.DeleteFunc(runs, func(l Link) bool {
			lookLong(l)
			now, ok := linkByID(l.ID)
			return !ok || now.Run.How != ""
		})
	}
}

// freeShared: what it did on a branch shared with others goes to one of its own, unless a session is at work there: then what's
// committed is on its own already (keepOwn). No lock held but c.autoMu, so none begins meanwhile.
func (c *Chat) freeShared(t Todo, main string) {
	if t.Was == nil || t.Was.Group == "" || t.Key == "" {
		return
	}
	group := t.Was.Group
	c.mu.Lock()
	atWork := slices.ContainsFunc(c.todos, func(o Todo) bool { return o.Group == group && o.Running })
	left := c.groupLeft(group, t.ID)
	c.mu.Unlock()
	if atWork {
		return
	}
	c.landMu.Lock()
	defer c.landMu.Unlock()
	shared := t.Was.branch()
	if left && !hasBranch(main, t.Key) { // nothing committed is this one's (keepOwn), but what isn't committed may be
		if _, err := leaveCopies(main, shared); err != nil {
			log.Printf("chat %s: task %s: its copy isn't free: %v", c.meta.ID[:8], t.Key, err)
			return
		}
		if s, _ := git(main, "log", "-1", "--format=%s", "refs/heads/"+shared, "--"); s != wipSubject {
			return
		}
	}
	ownBranch(main, shared, t.Key, left)
}

// freeCopy: what isn't committed goes to the task's branch, and the copy leaves it; a branch with nothing on it goes. No lock held.
func (c *Chat) freeCopy(t Todo, main string) {
	c.landMu.Lock() // not in the middle of a merge
	defer c.landMu.Unlock()
	if t.Key == "" || !hasBranch(main, t.Key) {
		return
	}
	if _, err := leaveCopies(main, t.Key); err != nil {
		log.Printf("chat %s: task %s: its copy isn't free: %v", c.meta.ID[:8], t.Key, err)
		return
	}
	base := t.Runs[len(t.Runs)-1].base()
	if base != "" && gitOK(main, "merge-base", "--is-ancestor", "refs/heads/"+t.Key, "refs/heads/"+base) && !gitOK(main, "rev-parse", "-q", "--verify", cutRef(t.Key)) {
		git(main, "branch", "-q", "-D", t.Key)
	}
	dropEmpty(main, t.Key)
}

// cancelledIn is the commits about to be merged that are for cancelled tasks alone. No lock held.
func (c *Chat) cancelledIn(w workplace) string {
	revs := w.Base + "..refs/heads/" + w.Branch
	of, cs := commitTasks(w.Main, revs), commitsIn(w.Main, revs)
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for _, x := range cs {
		keys := of[x.Hash]
		if len(keys) > 0 && !slices.ContainsFunc(keys, func(k string) bool { t := c.findTask(k); return t == nil || !t.Cancelled }) {
			out = append(out, x.Hash+" ("+strings.Join(keys, ", ")+")")
		}
	}
	return strings.Join(out, ", ")
}

// lookAgain: what its last run came to, now that nobody works on it.
func (t *Todo) lookAgain(dir string) {
	if len(t.Runs) == 0 || t.Runs[len(t.Runs)-1].How != "cancelled" && (t.Was == nil || t.Was.Group == "") {
		return
	}
	r := t.lastRun()
	r.adopt(t.Key, dir)
	for i := range r.Repos {
		p := &r.Repos[i]
		full := filepath.Join(dir, p.Path)
		if p.Copy == 0 {
			if now := commitsSince(full, p.Head); p.Head != "" && len(now) > len(p.Commits) && len(r.With) == 0 {
				p.Commits = now
			}
			continue
		}
		p.Unfinished = nil
		revs := "refs/heads/" + p.Branch + "..refs/heads/" + t.Key
		if cs := ofTask(commitsIn(full, revs), commitTasks(full, revs), t.Key, r.With); len(cs) > 0 {
			p.Unfinished = []BranchWork{{Name: t.Key, Commits: cs}}
		}
		if s := t.sharedLeft(full); s != "" { // its own had something else on it
			revs := "refs/heads/" + p.Branch + "..refs/heads/" + s
			if cs := ofTask(commitsIn(full, revs), commitTasks(full, revs), t.Key, r.With); len(cs) > 0 {
				p.Unfinished = append(p.Unfinished, BranchWork{Name: s, Commits: cs})
			}
		}
	}
}

// cancelledBy begins what the project's chat hears of it.
func (t Todo) cancelledBy() string {
	who := "by the user, in the app."
	switch by := t.cancelledWho(); {
	case by == byPlanning:
		who = "from " + planningName + ", as the user asked there."
	case by == byChat:
		who = "from this chat."
	case by != "":
		who = "along with " + by + ", which had asked for it."
	}
	if t.Result != "" {
		who += " Why: " + t.Result
	}
	return who
}

func (t Todo) cancelledWho() string {
	for _, e := range slices.Backward(t.Events) {
		if e.Kind == evCancelled {
			return e.Who
		}
	}
	return ""
}

// cancelNote is what it has come to, for an agent: "" or sentences with a space before them.
func (t Todo) cancelNote(stopped bool, runs []Link, lost *Todo) string {
	var out string
	if stopped {
		out += " It was being done, and its session has been ended with all it was running."
	}
	for _, l := range runs {
		out += fmt.Sprintf(" Its long command (%s) is being stopped.", l.Run.Title)
	}
	if len(t.Runs) > 0 {
		merged := 0
		for _, r := range t.Runs {
			for _, p := range r.Repos {
				if p.Copy > 0 {
					merged += len(p.Commits)
				}
			}
		}
		if merged > 0 {
			out += fmt.Sprintf(" What it had merged stays (%s).", plural(merged, "commit"))
		}
		if t.Left == leftInFolder {
			out += " It worked in the project's folder itself: what it changed there stays. Look at it if the project has to be as before."
		} else if !t.ReadOnly {
			out += " What it had done and not merged stays on the branch " + t.Key + ", if there was anything."
		}
	}
	if lost != nil {
		out += fmt.Sprintf(" %s %q was to continue it, and ", lost.Key, clip(oneLine(lost.name()), 100))
		if lost.asked() {
			out += "goes on by itself, in a session of its own: hegemon task cancel " + lost.Key + " if it makes no sense alone."
		} else {
			out += fmt.Sprintf("doesn't start by itself any more: hegemon task start %[1]s if it makes sense alone, hegemon task cancel %[1]s if not.", lost.Key)
		}
	}
	if slices.ContainsFunc(awaited(t.ID), func(l Link) bool { return l.Kind == linkNeed }) {
		out += " Of what it had asked other projects for, what nobody has begun is cancelled along with it; the rest goes on there."
	}
	return out
}

// restoreTask: a cancelled task is to be done after all, from where it stopped. Caller holds c.mu.
func (c *Chat) restoreTask(id, by string) error {
	at := slices.IndexFunc(c.doneTodos, func(t Todo) bool { return t.ID == id })
	if at < 0 || !c.doneTodos[at].Cancelled {
		if c.anyTask(id) == nil {
			return errors.New("No such task")
		}
		return errors.New("It isn't cancelled")
	}
	t := c.doneTodos[at].own()
	if was := t.Was; was != nil {
		t.Model, t.Effort, t.Auto, t.Reopened, t.Changed = was.Model, was.Effort, was.Auto || was.Sent, was.Reopened, was.Changed
		t.Follows, t.Ready, t.After = was.Follows, was.Ready, was.After
		t.Answer, t.AnswerWith, t.AnswerBy, t.Talked, t.Asked = was.Answer, was.AnswerWith, was.AnswerBy, was.Talked, was.Asked
		if !was.Failed && was.Relay == "" { // it still needs that answer
			t.Skipped, t.Replies = was.Skipped, was.Replies
		}
	}
	t.Was, t.Cancelled, t.Done, t.Result, t.Left, t.Ran, t.Place = nil, false, 0, "", "", "", nil
	if t.Follows && !t.Ready {
		p := c.anyTask(t.After)
		switch {
		case p == nil || p.Cancelled:
			t.Follows, t.After = false, ""
		case p.Done > 0:
			t.Ready, t.Room, t.Session, t.After, t.Continues = true, p.Room, p.Session, "", continued(p)
		case p.Skipped != "" || p.Parked:
			t.Waits = p.ID
		}
	}
	t.event(evRestored, "")
	t.Events[len(t.Events)-1].Who = by
	if t.Auto {
		t.queuedNow()
	}
	t.For = slices.DeleteFunc(slices.Clone(t.For), func(l string) bool { return !relink(l, id) })
	c.doneTodos = append(append([]Todo{}, c.doneTodos[:at]...), c.doneTodos[at+1:]...)
	place := len(c.todos)
	for i := range c.todos {
		if n := &c.todos[i]; n.Lost != nil && n.Lost.Key == t.Key && !n.Running && !n.begun() {
			if !n.asked() && !n.Auto {
				n.Follows, n.After, n.Auto = true, id, n.Lost.Auto
				if t.Skipped != "" {
					n.Waits = id
				}
				place = i
			}
			n.Lost = nil
			break
		}
	}
	c.todos = slices.Insert(c.todos, place, t)
	c.askedFirst("")
	if by != byChat {
		c.tell(newsRestored, t, map[string]string{byPlanning: "from " + planningName + ", as the user asked there"}[by])
	}
	log.Printf("chat %s: task %s: returned to work", c.meta.ID[:8], t.Key)
	c.todosChanged()
	go func() {
		stepLinks()
		c.autoStep()
	}()
	return nil
}

// relink: whoever gave the task out hears of it again; false if the link is of no use any more: the task that asked for it has
// been told that nothing comes, and went another way.
func relink(link, task string) bool {
	keep := false
	editLink(link, func(l *Link) {
		i := slices.IndexFunc(l.Tasks, func(t LinkTask) bool { return t.ID == task })
		if i < 0 {
			return
		}
		x := &l.Tasks[i]
		untold := slices.ContainsFunc(l.Replies, func(r Reply) bool { return r.How == "cancelled" && r.Key == x.Key && !r.Sent })
		if l.Kind == linkNeed && (x.Told == "cancelled" && !untold || x.Told != "cancelled" && l.Closed > 0) {
			return
		}
		keep = true
		if x.Told == "cancelled" {
			x.Told, x.Over, l.Closed = "", false, 0
			l.Replies = slices.DeleteFunc(slices.Clone(l.Replies), func(r Reply) bool { return r.How == "cancelled" && !r.Sent })
		}
	})
	return keep
}

// cancelNeeded: the task that asked for this one is cancelled. If nobody has begun it and nobody else waits for it, it's
// cancelled too. No lock held.
func (s LinkSide) cancelNeeded(l Link, task string) {
	if l.Kind != linkNeed || len(linksWhere(func(o *Link) bool { return o.ID != l.ID && o.Closed == 0 && o.does(task) })) > 0 {
		return
	}
	c := s.chat()
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := c.todoAt(task); i >= 0 && !c.todos[i].Running && c.todos[i].Tries == 0 && !c.todos[i].asked() {
		c.cancelTask(task, "", l.From.Key)
	}
}

// restored is why it had been cancelled, if it was since the go before this one. For the note of a go that has begun.
func (t Todo) restored() (why string, yes bool) {
	starts, back := 0, false
	for _, e := range slices.Backward(t.Events) {
		switch e.Kind {
		case evStarted:
			if starts++; starts > 1 {
				return "", false
			}
		case evRestored:
			back = true
		case evCancelled:
			if back {
				return e.Text, true
			}
		}
	}
	return "", false
}

// restoredNote is for the session of one that was cancelled and is wanted after all.
func (t Todo) restoredNote() string {
	why, yes := t.restored()
	if !yes {
		return ""
	}
	s := " It had been cancelled"
	if why != "" {
		s += fmt.Sprintf(" (%q)", clip(oneLine(why), 600))
	}
	s += ", and is wanted after all: look first what has changed meanwhile."
	if slices.ContainsFunc(t.Events, func(e TaskEvent) bool { return e.Kind == evNeeds || e.Kind == evInquired }) {
		s += " What it had asked other projects for was let go then: look what came of it (hegemon task show <ID>), and ask anew for what's still needed."
	}
	if slices.ContainsFunc(t.Events, func(e TaskEvent) bool { return e.Kind == evRuns }) {
		s += " A long command that it had left running was stopped then: start it again if it's needed."
	}
	return s
}

// ---- how it's asked for ----

// cancelTodo: POST /api/chats/:id/canceltodo {id, reason}, from the app.
func cancelTodo(id string, body json.RawMessage) (int, any) {
	return changeTodo(id, body, func(c *Chat, t *Todo, reason string) error {
		if t.Cancelled { // the same request again
			return nil
		}
		_, err := c.cancelTask(t.ID, reason, "")
		return err
	})
}

// restoreTodo: POST /api/chats/:id/restoretodo {id}, from the app.
func restoreTodo(id string, body json.RawMessage) (int, any) {
	return changeTodo(id, body, func(c *Chat, t *Todo, _ string) error {
		if t.Done == 0 {
			return nil
		}
		return c.restoreTask(t.ID, "")
	})
}

func changeTodo(id string, body json.RawMessage, f func(c *Chat, t *Todo, reason string) error) (int, any) {
	var in struct {
		ID     string `json:"id"`
		Reason string `json:"reason"`
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.anyTask(in.ID)
	if t == nil {
		return 404, errBody("No such task")
	}
	if err := f(c, t, clip(strings.TrimSpace(in.Reason), maxEntry)); err != nil {
		return 409, errBody(err.Error())
	}
	return 200, map[string]bool{"ok": true}
}

// cancelCommand: `hegemon task cancel` and `restore` in the project's chat, or in the one over all the projects. Caller holds c.mu.
func (c *Chat) cancelCommand(t *Todo, req localRequest) (string, error) {
	id, key, by := t.ID, t.Key, byChat
	if req.above != nil {
		by = byPlanning
	}
	if req.To == "restore" {
		if !t.Cancelled {
			return "", fmt.Errorf("%s isn't cancelled", key)
		}
		if err := c.restoreTask(id, by); err != nil {
			return "", err
		}
		c.showCard(id)
		how := " is back on the list, and goes on in its turn. Leave the work to it."
		if t := c.anyTask(id); t.Skipped != "" {
			how = " is back on the list, and needs the user's answer, as before it was cancelled: " + clip(oneLine(theQuestion(t.Skipped)), 600)
		} else if !t.Auto {
			how = " is back on the list, and waits to be started: hegemon task start " + key + ", if the user wants that."
		}
		return key + how, nil
	}
	switch {
	case t.Cancelled:
		return "", fmt.Errorf("%s is cancelled already", key)
	case t.Done > 0:
		return "", fmt.Errorf("%s is done already, there's nothing to cancel. If the user wants what it changed out of the project, they can do that on its page (••• > Undo changes), or it's a new task", key)
	}
	note, err := c.cancelTask(id, clip(req.Text, maxEntry), by)
	if err != nil {
		return "", err
	}
	c.showCard(id)
	return key + " is cancelled: it won't be done, and stays in the list and the history with the reason." + note + " If it's wanted after all: hegemon task restore " + key + ".", nil
}

// ---- what the chats are told ----

const cancelRev = 26

// cancelPrompt goes with editPrompt, to every project's chat.
const cancelPrompt = `When a task isn't needed any more, because the user says so ("forget it", "cancel that one") or it follows directly from what they said in this conversation (they chose another way, the thing it was about is gone), cancel it, whether it has begun or not:

hegemon task cancel <its ID> <<'EOF'
<why, a sentence in the user's language: they read it on the task's page>
EOF

It stops, never starts by itself, and stays in the history with the reason; what it did and didn't merge is kept. The answer says what is left, and which task was to continue it: decide on that one too. If it's only your guess that it isn't needed, ask first. Wanted after all: hegemon task restore <its ID>. A wish that has only changed is no reason to cancel: change the text, or pass the words on.`

// cancelHere is that for HQ, which has the rest in planningPrompt.
const cancelHere = `Tasks can be cancelled now, in any project. When one isn't needed any more, because the user says so or it follows directly from what they said in this conversation: hegemon task cancel <its ID>, with why on standard input, a sentence in their language. It stops, never starts by itself, and stays in the history with the reason. If it's only your guess, ask first. Wanted after all: hegemon task restore <its ID>.`

// tellCancel: those that hear of editPrompt now get it there.
func (c *Chat) tellCancel() bool {
	from := editRev
	if c.isPlanning() {
		from = planningRev
	}
	return c.ofProject() && c.meta.PromptRev >= from && c.meta.PromptRev < cancelRev
}
