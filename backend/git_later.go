package main

import (
	"errors"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// What git has to do as a task ends (its commits looked up, its branch and copy let go) is done after, one thing after another, with no
// lock of the chat: the app answers meanwhile, and reports and merges don't wait (hgm-jt667n). The run is marked till then (TaskRun.Look), so
// that a server that ends in between does it at its next start. A task begins only when nothing of that is left (gitOver).

// later puts git work of the project off till the lock is free. f takes c.mu by itself, and never c.autoMu. Caller holds c.mu.
func (c *Chat) later(f func()) {
	c.gitWork = append(c.gitWork, f)
	if len(c.gitWork) == 1 {
		go func() {
			if serving.TryRLock() { // else the server is stopping: after the start
				defer serving.RUnlock()
				c.gitOver()
			}
		}()
	}
}

// gitOver does what's put off, and returns when all of it is done. No lock held but c.autoMu.
func (c *Chat) gitOver() {
	c.settleMu.Lock()
	defer c.settleMu.Unlock()
	for {
		c.mu.Lock()
		if len(c.gitWork) == 0 {
			c.mu.Unlock()
			return
		}
		f := c.gitWork[0]
		c.mu.Unlock()
		f()
		c.mu.Lock()
		c.gitWork = c.gitWork[1:]
		c.mu.Unlock()
	}
}

// endRun closes the task's open run; what it has committed is looked up right after. Caller holds c.mu.
func (c *Chat) endRun(t *Todo, how, session string) {
	if t.runEnd(how, session) {
		c.lookLater(t)
	}
}

// lookLater: caller holds c.mu.
func (c *Chat) lookLater(t *Todo) {
	if n := len(t.Runs); n > 0 && t.Runs[n-1].Look {
		id, started := t.ID, t.Runs[n-1].Started
		c.later(func() { c.lookAtRun(id, started) })
	}
}

// lookAtRun notes what a run that's over has committed. No lock held.
func (c *Chat) lookAtRun(id string, started int64) {
	at := func(t *Todo) int {
		return slices.IndexFunc(t.Runs, func(r TaskRun) bool { return r.Started == started && r.Look })
	}
	c.mu.Lock()
	x := c.anyTask(id)
	if x == nil || at(x) < 0 {
		c.mu.Unlock()
		return
	}
	t, dir := x.own(), c.projectDir()
	c.mu.Unlock()
	n := at(&t)
	if !t.lookAtRun(n, dir) { // git doesn't answer: again at the next start
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if x = c.anyTask(id); x == nil || at(x) < 0 { // deleted meanwhile
		return
	}
	x.Runs = slices.Clone(x.Runs)
	r := &x.Runs[at(x)]
	r.Repos, r.Look = t.Runs[n].Repos, false
	c.todosChanged()
}

// lookDone is for a task that's finished, after lookAtRun: whether its last commits took its changes out of the project or put them back, and
// whether there's more to send. No lock held.
func (c *Chat) lookDone(id string) {
	c.mu.Lock()
	x := c.anyTask(id)
	if x == nil || x.Done == 0 || x.Cancelled || len(x.Runs) == 0 {
		c.mu.Unlock()
		return
	}
	t, main := x.own(), c.mainDir()
	c.mu.Unlock()
	undid, unsent := t.undoneByAgent(main), map[string]bool{}
	for _, r := range t.Requests {
		unsent[r.Repo] = t.unsent(r, main)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if x = c.anyTask(id); x == nil || x.Done != t.Done || len(x.Runs) != len(t.Runs) { // gone on with meanwhile
		return
	}
	if len(undid.Commits) > 0 {
		c.noteUndo(x, undid.Back, byAgent, undid.Commits)
	}
	for _, q := range slices.Clone(x.Requests) {
		if now, known := unsent[q.Repo]; known && now != q.Unsent {
			q.Unsent = now
			x.setRequest(q)
		}
	}
	c.todosChanged()
}

// lookAfterStart takes up what the server that ended had left of that.
func (c *Chat) lookAfterStart() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.ofProject() || c.deleted {
		return
	}
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for _, t := range list {
			// Cancelled while others go on in its session, which is told to take its commits out: they need their own branch first.
			if n := len(t.Runs); t.Cancelled && n > 0 && t.Runs[n-1].Look && t.Was != nil && slices.Contains(c.groups(), t.Was.Group) {
				o := t
				o.Group = t.Was.Group
				c.keepLater(o, c.mainDir())
			}
			for _, r := range t.Runs {
				if !r.Look {
					continue
				}
				if r.How != "done" && r.Repos[0].Copy > 0 && len(r.With) > 0 && t.Group == "" { // the shared branch was to become its own (keepBranch)
					w, others := placeAt(c.mainDir(), r.Repos[0].Copy, "", r.Repos[0].Branch), c.groups()
					c.later(func() { // before the look
						b := gitBranch(w.Dir)
						if g, ok := strings.CutSuffix(b, "-together"); ok && !slices.Contains(others, g) && (g == t.Key || slices.Contains(r.With, g)) {
							w.Branch = b
							keepBranch(w, t.Key)
						}
					})
				}
				id, started := t.ID, r.Started
				c.later(func() { c.lookAtRun(id, started) })
				if r.How == "done" {
					c.later(func() { c.lookDone(id) })
				}
				if r.How == "done" && r.Repos[0].Copy > 0 && !slices.Contains(c.usedCopies(""), r.Repos[0].Copy) {
					w := placeAt(c.mainDir(), r.Repos[0].Copy, t.Key, r.Repos[0].Branch)
					c.later(func() { tidyCopy(w) })
				}
			}
		}
	}
}

// groups is the branches several tasks still share. Caller holds c.mu.
func (c *Chat) groups() (out []string) {
	for _, t := range c.todos {
		if t.Group != "" {
			out = append(out, t.Group)
		}
	}
	return out
}

// taskPlace is where a task is to begin, found out before it does.
type taskPlace struct {
	task, branch string
	inCopy       bool
	copy         int
	base         string
	repos        []RepoMark
}

// placeFor finds a place for the task: git is asked, so no lock is held but c.autoMu, which keeps the copies from others.
func (c *Chat) placeFor(id string) (p taskPlace, err error) {
	c.mu.Lock()
	i := c.todoAt(id)
	if _, on := c.auto().job(id); on || i < 0 || c.todos[i].aside() {
		c.mu.Unlock()
		return p, nil
	}
	if c.todos[i].Key == "" {
		c.saveTasks() // its branch is named so
	}
	t, main, dir := c.todos[i], c.mainDir(), c.projectDir()
	p = taskPlace{task: id, branch: t.branch(), inCopy: c.inCopy(t)}
	was, used, base := 0, c.usedCopies(id), c.folderBase()
	if t.MergeAt > 0 && !t.answered() && !t.Changed && len(t.Runs) > 0 { // it goes where it was to go, whatever branch the folder is on now
		base = t.Runs[len(t.Runs)-1].base()
	}
	r := getChat(t.Room)
	c.mu.Unlock()
	if r != nil {
		r.mu.Lock()
		was = r.meta.Copy
		r.mu.Unlock()
	}
	if !p.inCopy {
		p.repos = findRepos(dir)
		return p, nil
	}
	if base == "" {
		if base, err = baseOf(main); err != nil {
			return p, err
		}
	}
	p.copy, p.base = pickCopy(main, p.branch, was, used), base
	p.repos = placeAt(main, p.copy, p.branch, base).marks()
	return p, nil
}

// fits: the task is still as it was when its place was looked for. Caller holds c.mu.
func (p taskPlace) fits(c *Chat, t Todo) bool {
	return t.aside() || p.task == t.ID && p.branch == t.branch() && p.inCopy == c.inCopy(t) && (p.copy == 0 || !slices.Contains(c.usedCopies(t.ID), p.copy))
}

// lookAtRun fills in what the n-th run came to: the commits made meanwhile, and the branches with work that isn't in. false: git doesn't answer.
func (t *Todo) lookAtRun(n int, dir string) bool {
	r := &t.Runs[n]
	for _, p := range r.Repos {
		if _, err := headOfRepo(filepath.Join(dir, p.Path)); errors.Is(err, errGitLate) {
			return false
		}
	}
	r.adopt(t.Key, dir)
	var last []RepoMark
	if n > 0 {
		last = t.Runs[n-1].Repos
	}
	for i := range r.Repos {
		p := &r.Repos[i]
		full := filepath.Join(dir, p.Path)
		if p.Copy > 0 { // its commits were noted as they were merged; the rest is on its branch
			if r.How != "done" || p.Path != "." { // in a repository inside, the work stays on the branch
				p.Unfinished = nil
				revs := p.baseNow(full) + "..refs/heads/" + t.branch()
				var not []string
				if p.Path != "." {
					not = notTheirs(full, p.Branch)
				}
				if cs := ofTask(commitsIn(full, revs, not...), commitTasks(full, revs), t.Key, r.With); len(cs) > 0 {
					p.Unfinished = []BranchWork{{Name: t.branch(), Commits: cs}}
				}
			}
			continue
		}
		if gitHead(full) != "" {
			p.Commits = commitsSince(full, p.Head)
			if len(r.With) > 0 && p.Head != "" {
				p.Commits = ofTask(p.Commits, commitTasks(full, p.Head+"..HEAD"), t.Key, r.With)
			}
			var before []BranchWork
			if j := slices.IndexFunc(last, func(l RepoMark) bool { return l.Path == p.Path }); j >= 0 {
				before = last[j].Unfinished
			}
			p.Unfinished = slices.DeleteFunc(p.unfinished(full, before), func(b BranchWork) bool { return slices.Contains(r.With, b.Name) })
		}
		p.Branches = nil
	}
	return true
}

// baseNow is what the task's work is compared with: the branch it began from or, where that was renamed or deleted since, the one new tasks
// would begin from; with none, the commit it began at.
func (p RepoMark) baseNow(repo string) string {
	if has, err := isBranch(repo, p.Branch); !has && err == nil {
		if b := innerBase(repo); b != "" {
			return "refs/heads/" + b
		} else if p.Head != "" {
			return p.Head
		}
	}
	return "refs/heads/" + p.Branch
}

// restMark is a run's place at its beginning, for a task taken into it.
func restMark(repos []RepoMark) (out []RepoMark) {
	for _, p := range repos {
		p.Commits, p.Unfinished = nil, nil
		out = append(out, p)
	}
	return out
}

// loadKnown: how the computer stands was looked at a moment ago. If not, that's done now, beside, and the queue takes its step after: it can
// take seconds, and reports and merges would wait for it. No lock held.
func loadKnown(now time.Time) bool {
	o := &overload
	o.Lock()
	age, seen := now.Sub(o.at), now.Sub(o.seen)
	known, due := seen >= 0 && seen < loadGood, (age < 0 || age >= loadAfter) && !o.looking
	if due {
		o.looking = true
	}
	o.Unlock()
	if !due {
		return known
	}
	look := func() {
		lookAtLoad(now)
		o.Lock()
		o.looking = false
		o.Unlock()
	}
	if !loadBeside() {
		look()
		return true
	}
	go func() {
		look()
		if known {
			return
		}
		for _, c := range allChats() {
			if !c.lockSoon() {
				continue
			}
			on := c.taskWork()
			c.mu.Unlock()
			if on {
				c.stepSoon()
			}
		}
	}()
	return known
}

// noPlaceFor: git hasn't said where the task could work. None begins here for some minutes, and after some tries the task says why.
func (c *Chat) noPlaceFor(id string, why error) {
	log.Printf("chat %s: no place found for a task: %v", c.meta.ID[:8], why)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.placeTries++
	c.placeAgain = time.Now().Add(autoRetry)
	if i := c.todoAt(id); i >= 0 && c.placeTries >= autoTries {
		c.placeTries, c.placeAgain = 0, time.Time{}
		c.todos[i].Go = false
		c.taskOver(Job{Task: id}, "failed", "Git doesn't answer in the project's folder, so the task couldn't begin: "+why.Error())
	}
}
