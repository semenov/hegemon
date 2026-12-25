package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// How the work of tasks done in copies of the project (copies.go) gets into main: one task at a time has the
// turn to merge, brings its branches up to date itself, and lands.

// notLanded says what of the task isn't in main yet, nil if all is: in every repository, and of the files
// that are in none.
func notLanded(w workplace) error {
	var why []string
	for _, r := range w.Repos {
		if err := w.repoNotLanded(r); err != nil {
			s := err.Error()
			if r.Path != "." {
				s = r.Path + ": " + s
			}
			why = append(why, s)
		}
	}
	if w.loose() {
		l := looseAt(w.Main, w.Copy)
		if s := l.strays(w); s != "" {
			why = append(why, s)
		}
		var names []string
		for _, f := range l.changes() {
			names = append(names, f)
		}
		if len(names) > 0 {
			why = append(why, "changed here, in no repository, and not in the project's folder yet: "+clip(strings.Join(names, ", "), 600))
		}
	}
	if len(why) > 0 {
		return errors.New(strings.Join(why, "\n"))
	}
	return nil
}

func (w workplace) repoNotLanded(r repoPlace) error {
	if op := underWay(r.Dir); op != "" {
		return fmt.Errorf("a %s is under way in %s", op, r.Dir)
	}
	dirty, err := git(r.Dir, "status", "--porcelain")
	if err != nil {
		return err
	}
	if dirty != "" {
		return fmt.Errorf("not committed:\n%s", clip(dirty, 800))
	}
	for _, ref := range []string{"HEAD", "refs/heads/" + w.Branch} {
		if !gitOK(r.Dir, "rev-parse", "-q", "--verify", ref) {
			continue
		}
		if !gitOK(r.Dir, "merge-base", "--is-ancestor", ref, r.Base) {
			return fmt.Errorf("the commits on %s aren't in %s", strings.TrimPrefix(ref, "refs/heads/"), r.Base)
		}
	}
	return nil
}

// repoLanding is what's to move in a repository, or has moved: from Base's commit to Head.
type repoLanding struct {
	repoPlace
	From, Head string
	Commits    []Commit // the latest first
}

// land moves main forward to what's checked in the copy, in each repository the task changed, and the
// project's folder with it. The user's own uncommitted changes there stay. Whatever is in the way in one of
// them is found before any moves; should one fail all the same, the others that have moved are returned with
// the error, and landing again does the rest. files: those in no repository that were put into the project's folder.
func land(w workplace) (done []repoLanding, files []string, err error) {
	var todo []repoLanding
	var why []string
	for _, r := range w.Repos {
		l, err := w.canLand(r)
		if err != nil {
			s := err.Error()
			if r.Path != "." {
				s = r.Path + ": " + s
			}
			why = append(why, s)
		} else if l.Head != "" {
			todo = append(todo, l)
		}
	}
	var loose looseCopy
	if w.loose() {
		loose = looseAt(w.Main, w.Copy)
		if s := loose.strays(w); s != "" {
			why = append(why, s)
		}
		if len(why) == 0 { // it joins what changed on both sides: once the rest is ready
			if s := loose.join(); s != "" {
				why = append(why, s)
			}
		}
	}
	if len(why) > 0 {
		if w.several() {
			why = append(why, "Nothing has moved yet, in any of the repositories.")
		}
		return nil, nil, errors.New(strings.Join(why, "\n"))
	}
	for _, l := range todo {
		if err := w.move(l); err != nil {
			if w.several() {
				err = fmt.Errorf("%s: %v", l.Path, err)
			}
			for _, d := range done {
				err = fmt.Errorf("%w\n%s is merged already.", err, d.Path)
			}
			return done, nil, err
		}
		done = append(done, l)
	}
	if w.loose() {
		if files, err = loose.land(); err != nil {
			return done, files, fmt.Errorf("the repositories are merged, but not all of the files in none of them: %w", err)
		}
	}
	return done, files, nil
}

// canLand: what would move in the repository, with no Head when nothing would; the error is why it can't.
func (w workplace) canLand(r repoPlace) (l repoLanding, err error) {
	l.repoPlace = r
	if op := underWay(r.Dir); op != "" {
		return l, fmt.Errorf("a %s is under way here: finish it first", op)
	}
	if dirty, err := git(r.Dir, "status", "--porcelain"); err != nil {
		return l, err
	} else if dirty != "" {
		return l, fmt.Errorf("commit first, or remove what isn't needed:\n%s", clip(dirty, 800))
	}
	head, base := gitHead(r.Dir), ""
	if base, _ = git(r.Main, "rev-parse", "-q", "--verify", "refs/heads/"+r.Base); base == "" {
		return l, fmt.Errorf("the branch %s is gone", r.Base)
	}
	if gitBranch(r.Dir) != w.Branch {
		return l, fmt.Errorf("this folder isn't on %s: bring the work there", w.Branch)
	}
	if head == base || gitOK(r.Dir, "merge-base", "--is-ancestor", head, base) {
		return l, nil
	}
	if !gitOK(r.Dir, "merge-base", "--is-ancestor", base, head) {
		return l, fmt.Errorf("%s has moved on: git rebase %s, check again, then land", r.Base, r.Base)
	}
	if s, _ := git(r.Dir, "log", "--format=%s", base+".."+head); slices.Contains(strings.Split(s, "\n"), wipSubject) {
		return l, fmt.Errorf("there's a commit %q among yours: make proper commits of it", wipSubject)
	}
	commits, err := git(r.Dir, "log", "--no-merges", "-n", "100", "--format=%h%x09%s", base+".."+head)
	if err != nil {
		return l, err
	}
	if gitBranch(r.Main) == r.Base {
		nul := func(s string) []string { return strings.FieldsFunc(s, func(c rune) bool { return c == 0 }) }
		// git takes care of changed and of new files, but writes over ignored ones.
		added, _ := git(r.Dir, "diff", "--name-only", "--no-renames", "--diff-filter=A", "-z", base, head)
		for _, f := range nul(added) {
			if _, err := os.Lstat(filepath.Join(r.Main, f)); err == nil {
				return l, fmt.Errorf("%s is new in your work, and the project's folder has a file of that name that isn't in git: %s stays where it was", f, r.Base)
			}
		}
		if w.several() { // else git finds it itself as it merges, with nothing else moved by then
			mine, _ := git(r.Dir, "diff", "--name-only", "--no-renames", "-z", base, head)
			theirs, _ := git(r.Main, "diff", "--name-only", "--no-renames", "-z", "HEAD")
			for _, f := range nul(theirs) {
				if slices.Contains(nul(mine), f) {
					return l, inTheWay(r.Base, errors.New(f))
				}
			}
		}
	}
	l.From, l.Head, l.Commits = base, head, parseCommits(commits)
	return l, nil
}

func inTheWay(base string, err error) error {
	return fmt.Errorf("%s stays where it was. What's in the way is in the project's folder, uncommitted: it's the user's, or the chat's, so leave it and report the task as blocked, naming the files. %v", base, err)
}

func (w workplace) move(l repoLanding) error {
	if gitBranch(l.Main) != l.Base { // the folder is on another branch: only main moves
		_, err := git(l.Main, "update-ref", "-m", "hegemon: "+w.Branch, "refs/heads/"+l.Base, l.Head, l.From)
		return err
	}
	var err error
	for try := 0; ; try++ {
		_, err = git(l.Main, "-c", "merge.autoStash=false", "merge", "-q", "--ff-only", "--no-autostash", l.Head)
		if err == nil || try == 5 || !strings.Contains(err.Error(), ".lock") {
			break
		}
		time.Sleep(time.Second) // someone runs git there this moment
	}
	if err != nil {
		return inTheWay(l.Base, err)
	}
	return nil
}

func parseCommits(out string) []Commit {
	var cs []Commit
	for _, l := range strings.Split(out, "\n") {
		if h, s, ok := strings.Cut(l, "\t"); ok {
			cs = append(cs, Commit{Hash: h, Subject: s})
		}
	}
	return cs
}

// workplaceOf is where the task being done works, false if that's the project's folder. Caller holds c.mu.
func (c *Chat) workplaceOf(id string) (workplace, bool) {
	j, on := c.auto().job(id)
	i := c.todoAt(id)
	if !on || i < 0 || j.Copy == 0 {
		return workplace{}, false
	}
	return j.place(c.mainDir(), c.todos[i].branch()), true
}

// place is the copy the task works in.
func (j Job) place(main, branch string) workplace {
	bases := j.Repos
	if len(bases) == 0 {
		bases = []RepoBase{{Path: ".", Base: j.Base}}
	}
	return placeAt(main, j.Copy, branch, bases)
}

// placed notes in which branches of which repositories its work goes.
func (j *Job) placed(bases []RepoBase) {
	j.Base, j.Repos = "", nil
	if len(bases) > 0 {
		j.Base = bases[0].Base
	}
	if len(bases) > 1 || len(bases) == 1 && bases[0].Path != "." {
		j.Repos = bases
	}
}

// The turn to merge (Job.Merge).
const (
	mergeWaits = "waits"
	mergeNow   = "now"
)

// mergeFree: nobody has the turn, and nobody asked for it before this task. Caller holds c.mu.
func (c *Chat) mergeFree(id string) bool {
	if c.inFolder() != nil {
		return false
	}
	jobs := c.auto().Jobs
	mine, _ := c.auto().job(id)
	for _, j := range jobs {
		if j.Task != id && (j.Merge == mergeNow || j.Merge == mergeWaits && mine.Merge == mergeWaits && j.MergeAt < mine.MergeAt) {
			return false
		}
	}
	return true
}

// How a task leaves its session once it's finished and can't be merged yet, since another works in the project's
// folder itself, for hours perhaps: Job.Report until its turn ends, and then its run's end.
const putAsideToMerge = "merge"

// toMerge: it's finished and put aside until it can be merged. With something new to do in it, it goes on as any other.
func (t Todo) toMerge() bool { return t.MergeAt > 0 && !t.Running && !t.answered() && !t.Changed }

// mergeOpen: one that was put aside can be merged now. Worked out from what's being done, so however the one it waited
// for ends (done, stopped, failed, blocked, waiting itself), it goes on. Caller holds c.mu.
func (c *Chat) mergeOpen() bool {
	return c.inFolder() == nil && !slices.ContainsFunc(c.auto().Jobs, func(j Job) bool { return j.Merge != "" })
}

// mergeAfter is the task that one put aside waits for, nil for none. Caller holds c.mu.
func (c *Chat) mergeAfter() *Todo {
	if f := c.inFolder(); f != nil {
		return f
	}
	for _, j := range c.auto().Jobs {
		if i := c.todoAt(j.Task); j.Merge != "" && i >= 0 {
			return &c.todos[i]
		}
	}
	return nil
}

// leaveToMerge: `hegemon task merge` while a task works in the project's folder itself. done is false when there's
// none any more. No lock held.
func (c *Chat) leaveToMerge(id string, w workplace, bg int) (out string, done bool, err error) {
	if notLanded(w) == nil {
		return "Everything of yours is in " + w.Base + " already: report.", true, nil
	}
	if err := w.committed(); err != nil {
		return "", true, err
	}
	if bg > 0 {
		return "", true, fmt.Errorf("%d background task(s) of this session still run, and it closes until your turn to merge: wait for them, or stop what isn't needed, then hegemon task merge again", bg)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	f := c.inFolder()
	if f == nil {
		return "", false, nil
	}
	c.setJob(id, func(j *Job) { j.Merge, j.MergeAt, j.Report = mergeWaits, time.Now().UnixNano(), putAsideToMerge })
	c.todosChanged()
	return fmt.Sprintf("Not yet: the task %s %q works in the project's folder itself, and nothing is merged until it ends, perhaps in hours. If anything of yours isn't finished or checked, do that first. Then end your turn, without a report and without hegemon task wait: this session closes and gives its place to others, your work stays on %s, and you go on here by yourself once it's your turn.", f.Key, clip(oneLine(f.name()), 100), w.Branch), true, nil
}

// leftToMerge: it's to be put aside already, and says besides that it waits for the task in the project's folder (key), as
// Codex did: as a wait for another's work, it would hang on what comes of that one. No lock held.
func (c *Chat) leftToMerge(id, key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	j, _ := c.auto().lead(id)
	f := c.inFolder()
	return j.Report == putAsideToMerge && f != nil && strings.EqualFold(f.Key, key)
}

// committed: the copy can be given to another task as it is.
func (w workplace) committed() error {
	if op, dir := w.underWay(); op != "" {
		return fmt.Errorf("a %s is under way in %s: finish it or undo it (git %s --abort) first", op, dir, op)
	}
	if !w.onBranch() {
		return fmt.Errorf("%s isn't on %s: bring the work there first", w.Dir, w.Branch)
	}
	if dirty, _ := w.dirty(); dirty != "" {
		return fmt.Errorf("commit your work on %s first (this copy is given to the next task), or remove what isn't needed:\n%s", w.Branch, clip(dirty, 800))
	}
	return nil
}

// putAside: the session's turn is over, and what it does waits to be merged: without a place, a copy or a live
// session. Caller holds c.mu.
func (c *Chat) putAside(j Job) {
	after, key := "", ""
	if f := c.inFolder(); f != nil {
		after, key = f.Key+" "+f.name(), f.Key
	}
	room := ""
	for _, id := range c.together(j.Task) {
		c.setAuto(func(a *Auto) { a.dropJob(id) })
		i := c.todoAt(id)
		if i < 0 {
			continue
		}
		t := &c.todos[i]
		c.countCost(t)
		t.Running, t.MergeAt, room = false, j.MergeAt, t.Room
		t.event(evReady, after)
		t.runEnd(c.projectDir(), putAsideToMerge, c.sessionOf(t))
		c.tell(newsWaits, *t, "its turn to be merged, since it's finished and "+after+" works in the project's folder itself")
		log.Printf("chat %s: task %s: finished, to be merged after %s", c.meta.ID[:8], t.Key, key)
	}
	c.setAuto(func(a *Auto) { a.Fails = 0 })
	c.todosChanged()
	if room != "" && !c.goesOnIn(room) {
		closeRoom(room)
	}
}

// askMerge: `hegemon task merge`; bg: what its session has running in the background. No lock held.
func (c *Chat) askMerge(id string, bg int) (string, error) {
	c.mu.Lock()
	w, ok := c.workplaceOf(id)
	if !ok {
		c.mu.Unlock()
		return "", errors.New("this task works in the project's folder itself: there's nothing to merge")
	}
	j, _ := c.auto().job(id)
	if j.Merge != mergeNow && c.inFolder() != nil {
		c.mu.Unlock()
		if out, done, err := c.leaveToMerge(id, w, bg); done {
			return out, err
		}
		c.mu.Lock()
	}
	if j.Merge != mergeNow {
		if j.Merge == "" {
			j.Merge, j.MergeAt = mergeWaits, time.Now().UnixNano()
			c.setJob(id, func(x *Job) { x.Merge, x.MergeAt = j.Merge, j.MergeAt })
		}
		if !c.mergeFree(id) {
			c.todosChanged()
			c.mu.Unlock()
			return "Another task is merging now; you're in line. End your turn, without a report: a message comes when it's your turn.", nil
		}
		c.setJob(id, func(x *Job) { x.Merge = mergeNow })
		c.todosChanged()
	}
	c.mu.Unlock()
	return "It's your turn to merge. " + mergeText(w), nil
}

// mergeText is what to do with the turn.
func mergeText(w workplace) string {
	var news []string
	for _, r := range w.Repos {
		n, _ := git(r.Dir, "rev-list", "--count", "HEAD.."+r.Base)
		if n == "0" {
			continue
		}
		log, _ := git(r.Dir, "log", "-n", "15", "--format=- %h %s", "HEAD.."+r.Base)
		s := fmt.Sprintf("%s%s has %s commits you don't have:", r.Base, r.named(), n)
		for _, l := range strings.Split(log, "\n") {
			s += "\n" + clip(l, 160)
		}
		news = append(news, s)
	}
	if len(news) == 0 {
		return fmt.Sprintf("%s hasn't moved since you brought your branch up to date: with everything committed and checked, run `hegemon task land`.", w.Base)
	}
	where := "here"
	if w.several() {
		where = "in each of these repositories here, also where you changed nothing"
	}
	return fmt.Sprintf(`%[1]s
1. Commit all your work, then `+"`git rebase %[2]s`"+` %[3]s. In a conflict keep what both changes were for: read the other one (git show; its message names its task). Look also for what git can't see: something you use that was renamed, two notes on the same thing.
2. Build and run the checks again, on the result.
3. `+"`hegemon task land`"+`: moves %[2]s to exactly what you have here.
Nobody else merges until you report, so don't put it off.`, strings.Join(news, "\n"), w.Base, where)
}

// landTask: `hegemon task land`. No lock held.
func (c *Chat) landTask(id string) (string, error) {
	c.mu.Lock()
	w, ok := c.workplaceOf(id)
	j, _ := c.auto().job(id)
	c.mu.Unlock()
	switch {
	case !ok:
		return "", errors.New("this task works in the project's folder itself: there's nothing to merge")
	case j.Merge != mergeNow:
		return "", errors.New("ask for your turn first: hegemon task merge")
	}
	done, files, err := land(w)
	var moved []string
	for _, l := range done {
		tasks := commitTasks(l.Main, l.From+".."+l.Head)
		log.Printf("chat %s: task %s: %d commits into %s%s", c.meta.ID[:8], w.Branch, len(l.Commits), l.Base, l.named())
		c.mu.Lock()
		if c.todoAt(id) >= 0 {
			c.landedTogether(id, l, tasks)
			c.todosChanged()
		}
		c.mu.Unlock()
		moved = append(moved, plural(len(l.Commits), "commit")+l.named())
	}
	if len(files) > 0 {
		c.mu.Lock()
		if i := c.todoAt(id); i >= 0 {
			c.todos[i].event(evMerged, "Put into the project's folder: "+clip(strings.Join(files, ", "), maxEntry-100))
			c.todosChanged()
		}
		c.mu.Unlock()
		moved = append(moved, "into the project's folder, in no repository: "+strings.Join(files, ", "))
	}
	if err != nil {
		return "", err
	}
	if len(moved) == 0 {
		c.mu.Lock()
		if i := c.todoAt(id); i >= 0 {
			c.todos[i].adopt(w.Main)
			c.todosChanged()
		}
		c.mu.Unlock()
		return "Everything of yours is in " + w.Base + " already.", nil
	}
	return fmt.Sprintf("Merged into %s: %s. This folder is now the same as %s: do from here what the project does with a finished change (push, install, deploy), if anything, then report.", w.Base, strings.Join(moved, "; "), w.Base), nil
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

// landed notes the commits in the run under way.
func (t *Todo) landed(path string, commits []Commit) {
	if len(t.Runs) == 0 {
		return
	}
	repos := t.Runs[len(t.Runs)-1].Repos
	for i := range repos {
		if p := &repos[i]; p.Copy > 0 && p.Path == path {
			p.Commits = append(slices.Clone(commits), p.Commits...)
		}
	}
}

// adopt finds the task's commits in main by the line they end with, when none were noted: the server went
// down right as they were merged, or they came there another way.
func (t *Todo) adopt(main string) {
	if len(t.Runs) == 0 || t.Key == "" {
		return
	}
	repos := t.Runs[len(t.Runs)-1].Repos
	for i := range repos {
		p := &repos[i]
		if p.Copy == 0 || len(p.Commits) > 0 || p.Head == "" {
			continue
		}
		out, _ := git(filepath.Join(main, p.Path), "log", "--no-merges", "-n", "100", "--fixed-strings", "--grep=Task: "+t.Key, "--format=%h%x09%s", p.Head+"..refs/heads/"+p.Branch)
		p.Commits = parseCommits(out)
	}
}
