package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// How the work of tasks done in copies of the project (copies.go) gets into main: one task at a time has the
// turn to merge, brings its branches up to date itself, and lands.

// notLanded says what of the task isn't in main yet, nil if all is.
func notLanded(w workplace) error {
	if op := underWay(w.Dir); op != "" {
		return fmt.Errorf("a %s is under way in %s", op, w.Dir)
	}
	dirty, err := w.dirty()
	if err != nil {
		return err
	}
	if dirty != "" {
		return fmt.Errorf("not committed:\n%s", clip(dirty, 800))
	}
	for _, ref := range []string{"HEAD", "refs/heads/" + w.Branch} {
		if !gitOK(w.Dir, "rev-parse", "-q", "--verify", ref) {
			continue
		}
		if !gitOK(w.Dir, "merge-base", "--is-ancestor", ref, w.Base) {
			return fmt.Errorf("the commits on %s aren't in %s", strings.TrimPrefix(ref, "refs/heads/"), w.Base)
		}
	}
	return nil
}

// landing is what has moved: Base from one commit to another. No Head: nothing was to.
type landing struct {
	From, Head string
	Commits    []Commit // the latest first
	Over       []string // files with changes not committed in the project's folder, which stay on top of the task's
	Was        string   // where those are as they were
}

// land moves main forward to what's checked in the copy, and the project's folder with it. What isn't committed there stays,
// uncommitted: where the task has changed the same files, on top of its work (joinOver).
func land(w workplace) (l landing, err error) {
	if op := underWay(w.Dir); op != "" {
		return l, fmt.Errorf("a %s is under way here: finish it first", op)
	}
	if dirty, err := w.dirty(); err != nil {
		return l, err
	} else if dirty != "" {
		return l, fmt.Errorf("commit first, or remove what isn't needed:\n%s", clip(dirty, 800))
	}
	head, base := gitHead(w.Dir), ""
	if base, _ = git(w.Main, "rev-parse", "-q", "--verify", "refs/heads/"+w.Base); base == "" {
		return l, fmt.Errorf("the branch %s is gone", w.Base)
	}
	if !w.onBranch() {
		return l, fmt.Errorf("this folder isn't on %s: bring the work there", w.Branch)
	}
	if head == base || gitOK(w.Dir, "merge-base", "--is-ancestor", head, base) {
		return l, nil
	}
	if !gitOK(w.Dir, "merge-base", "--is-ancestor", base, head) {
		return l, fmt.Errorf("%s has moved on: git rebase %s, check again, then land", w.Base, w.Base)
	}
	if s, _ := git(w.Dir, "log", "--format=%s", base+".."+head); slices.Contains(strings.Split(s, "\n"), wipSubject) {
		return l, fmt.Errorf("there's a commit %q among yours: make proper commits of it", wipSubject)
	}
	commits, err := git(w.Dir, "log", "--no-merges", "-n", "100", "--format=%h%x09%s", base+".."+head)
	if err != nil {
		return l, err
	}
	l = landing{From: base, Head: head, Commits: parseCommits(commits)}
	if err := w.move(&l); err != nil {
		return landing{}, err
	}
	return l, nil
}

func inTheWay(base string, err error) error {
	return fmt.Errorf("%s stays where it was. What's in the way is in the project's folder, uncommitted: it's the user's, or the chat's, so leave it and report the task as blocked, naming the files. %v", base, err)
}

func (w workplace) move(l *landing) error {
	if op := underWay(w.Main); op != "" && (gitBranch(w.Main) == w.Base || rebased(w.Main) == w.Base) {
		return fmt.Errorf("a %s is under way in the project's folder, by the user or the chat: %s can't move until it's over. Leave it to them, wait some minutes and land again; if it's still there after half an hour, report the task as blocked", op, w.Base)
	}
	if gitBranch(w.Main) != w.Base { // the folder is on another branch: only main moves
		_, err := git(w.Main, "update-ref", "-m", "hegemon: "+w.Branch, "refs/heads/"+w.Base, l.Head, l.From)
		return err
	}
	over, err := w.joinOver(l)
	if err != nil {
		return err
	}
	if len(over) > 0 {
		l.Was = wasDir(w.Main)
		for _, o := range over {
			if err := o.aside(w.Main, l.Was); err != nil {
				for _, o := range over {
					o.back(w.Main, l.Was)
				}
				return fmt.Errorf("%s stays where it was, and so does all in the project's folder: %w", w.Base, err)
			}
			if !o.same {
				l.Over = append(l.Over, o.file)
			}
		}
	}
	for try := 0; ; try++ {
		_, err = git(w.Main, "-c", "merge.autoStash=false", "merge", "-q", "--ff-only", "--no-autostash", l.Head)
		if err == nil || try == 5 || !strings.Contains(err.Error(), ".lock") {
			break
		}
		time.Sleep(time.Second) // someone runs git there this moment
	}
	if err != nil {
		for _, o := range over {
			o.back(w.Main, l.Was)
		}
		return inTheWay(w.Base, err)
	}
	for _, o := range over {
		if err := o.onTop(w.Main); err != nil {
			log.Printf("copy %s: %v", w.Dir, err)
			l.Over = append(l.Over, fmt.Sprintf("(%s couldn't be written, %v: put it back from %s)", o.file, err, l.Was))
		}
	}
	os.RemoveAll(filepath.Join(w.Dir, joinFolder))
	return nil
}

// ---- what isn't committed in the project's folder, where the task has changed the same ----

// joinFolder is in the copy: there its session settles what can't be joined by itself. It has a .gitignore that hides it whole.
const joinFolder = ".hegemon-join"

const joinMark = "<<<<<<< in the project's folder"

// overlap is a file changed both by the task and, not committed, in the project's folder.
type overlap struct {
	file   string
	mine   []byte      // as it is in the project's folder
	at     os.FileInfo // nil: it's gone there
	then   []byte      // what's to be there in the end, not committed
	thenAt bool        // it's to be there at all
	same   bool        // nothing of it is left to keep: as the task has it
}

// joinOver finds those and joins them, three ways as git does. What meets in the same lines is put before the task's session, once:
// it knows both sides, the user needn't be asked, and nothing waits for them. Nothing is changed in the project's folder yet.
func (w workplace) joinOver(l *landing) (over []overlap, err error) {
	mine, err := git(w.Dir, "diff", "--name-only", "--no-renames", "-z", l.From, l.Head)
	if err != nil {
		return nil, err
	}
	changed, _ := git(w.Main, "diff", "--name-only", "--no-renames", "-z", "HEAD")
	staged, _ := git(w.Main, "diff", "--cached", "--name-only", "--no-renames", "-z")
	theirs := append(nulls(changed), nulls(staged)...)
	dir := filepath.Join(w.Dir, joinFolder)
	var ask []string
	for _, f := range nulls(mine) {
		path := filepath.Join(w.Main, f)
		old, had, err := blob(w.Dir, l.From, f)
		if err != nil {
			return nil, err
		}
		st, _ := os.Lstat(path)
		if !slices.Contains(theirs, f) && (had || st == nil) { // else new in the task's, and there too, unknown to git or ignored
			continue
		}
		if st != nil && st.IsDir() {
			return nil, inTheWay(w.Base, fmt.Errorf("%s is a folder there", f))
		}
		now, has, err := blob(w.Dir, l.Head, f)
		if err != nil {
			return nil, err
		}
		o := overlap{file: f, at: st}
		plain := st != nil && st.Mode().IsRegular()
		if plain {
			if o.mine, err = os.ReadFile(path); err != nil {
				return nil, inTheWay(w.Base, err)
			}
		}
		clean := false
		switch {
		case st == nil && !has, plain && has && bytes.Equal(o.mine, now), plain && had && bytes.Equal(o.mine, old):
			o.same, clean = true, true
		case plain && has && had:
			o.then, clean = joinTexts(o.mine, old, now)
			o.thenAt = o.then != nil
		case plain && has: // new in both
			o.then, clean = joinTexts(o.mine, nil, now)
			o.thenAt = o.then != nil
		}
		if !clean {
			done, err := o.settled(dir, now)
			if err != nil {
				return nil, err
			}
			if !done {
				ask = append(ask, f)
			}
		}
		over = append(over, o)
	}
	if len(ask) > 0 {
		return nil, fmt.Errorf("nothing has moved yet. In the project's folder there are changes of the user's, or the chat's, that aren't committed, in the same places as yours: %[1]s (git -C %[2]s diff HEAD). They're to stay there, not committed, on top of your work. Each of these files is in %[3]s as it's going to be there, marked as in a git conflict where the two meet (one that can't be marked is as it is there now, one that's gone there is as yours; remove it if it should be gone). Make them right in %[3]s, so that what both changes were for holds, with no marks left; don't touch the project's folder, and don't commit that as yours. Then land again, and name these files in the report",
			strings.Join(ask, ", "), w.Main, dir)
	}
	return over, nil
}

// settled: the task's session has made the file right in dir, for just what's in both places now. If not, it's put there for it.
func (o *overlap) settled(dir string, now []byte) (bool, error) {
	at, sum := filepath.Join(dir, "files", o.file), fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%v %x %x", o.at == nil, sha256.Sum256(o.mine), sha256.Sum256(now))))
	note := filepath.Join(dir, "of", o.file)
	if b, err := os.ReadFile(note); err == nil && string(b) == sum {
		b, err := os.ReadFile(at)
		if os.IsNotExist(err) {
			o.then, o.thenAt = nil, false
			return true, nil
		}
		if err != nil {
			return false, err
		}
		o.then, o.thenAt = b, true
		return !strings.Contains("\n"+string(b), "\n"+joinMark+"\n"), nil
	}
	first := cmp.Or(string(o.then), string(o.mine))
	if o.at == nil {
		first = string(now)
	}
	for _, x := range [][2]string{{at, first}, {note, sum}, {filepath.Join(dir, ".gitignore"), "*\n"}} {
		if err := os.MkdirAll(filepath.Dir(x[0]), 0o755); err != nil {
			return false, err
		}
		if err := os.WriteFile(x[0], []byte(x[1]), 0o644); err != nil {
			return false, err
		}
	}
	return false, nil
}

// aside keeps the file as it is and puts it back as git has it, so that git can move on.
func (o overlap) aside(main, was string) error {
	path := filepath.Join(main, o.file)
	if o.at != nil {
		if b, err := os.ReadFile(path); o.at.Mode().IsRegular() && (err != nil || !bytes.Equal(b, o.mine)) {
			return fmt.Errorf("%s is being changed right now: land again in a minute", o.file)
		}
		if err := put(path, filepath.Join(was, o.file)); err != nil {
			return err
		}
	}
	if _, err := git(main, "reset", "-q", "HEAD", "--", o.file); err != nil {
		return err
	}
	if gitOK(main, "cat-file", "-e", "HEAD:"+o.file) {
		_, err := git(main, "checkout", "-q", "HEAD", "--", o.file)
		return err
	}
	if o.at != nil {
		return os.Remove(path)
	}
	return nil
}

// back undoes aside.
func (o overlap) back(main, was string) {
	path, kept := filepath.Join(main, o.file), filepath.Join(was, o.file)
	if o.at != nil && !there(kept) { // it wasn't touched yet
		return
	}
	if err := put(kept, path); err != nil {
		log.Printf("copy %s: %s: %v", was, o.file, err)
	}
}

// onTop puts what's to stay uncommitted over what the task has brought.
func (o overlap) onTop(main string) error {
	path := filepath.Join(main, o.file)
	if o.same {
		return nil
	}
	if !o.thenAt {
		if err := os.Remove(path); !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if o.at != nil && o.at.Mode()&os.ModeSymlink != 0 {
		os.Remove(path)
	}
	mode := os.FileMode(0o644)
	if o.at != nil && o.at.Mode().IsRegular() {
		mode = o.at.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, o.then, mode)
}

// blob is a file as it is in the commit, false if it isn't there.
func blob(dir, commit, file string) ([]byte, bool, error) {
	if !gitOK(dir, "cat-file", "-e", commit+":"+file) {
		return nil, false, nil
	}
	out, err := exec.Command("git", "-C", dir, "cat-file", "--filters", commit+":"+file).Output()
	return out, true, err
}

// joinTexts is mine with what changed from old to now, marked where they meet, and whether they don't; nil if these aren't texts.
func joinTexts(mine, old, now []byte) ([]byte, bool) {
	dir, err := os.MkdirTemp("", "hegemon-join")
	if err != nil {
		return nil, false
	}
	defer os.RemoveAll(dir)
	args := []string{"merge-file", "-p", "-L", "in the project's folder", "-L", "before", "-L", "this task's"}
	for i, b := range [][]byte{mine, old, now} {
		p := filepath.Join(dir, strconv.Itoa(i))
		if err := os.WriteFile(p, b, 0o600); err != nil {
			return nil, false
		}
		args = append(args, p)
	}
	cmd := exec.Command("git", args...)
	out, err := cmd.Output()
	if err != nil && (cmd.ProcessState == nil || cmd.ProcessState.ExitCode() < 1 || cmd.ProcessState.ExitCode() > 127) {
		return nil, false
	}
	return out, err == nil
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
func (j Job) place(main, branch string) workplace { return placeAt(main, j.Copy, branch, j.Base) }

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
		return "Everything of yours is in " + w.Base + " already: report." + w.stays(), true, nil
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
	if op := underWay(w.Dir); op != "" {
		return fmt.Errorf("a %s is under way in %s: finish it or undo it (git %s --abort) first", op, w.Dir, op)
	}
	if !w.onBranch() {
		return fmt.Errorf("%s isn't on %s: bring the work there first", w.Dir, w.Branch)
	}
	if dirty, _ := w.dirty(); dirty != "" {
		return fmt.Errorf("commit your work on %s first (this copy is given to the next task), or remove what isn't needed:\n%s", w.Branch, clip(dirty, 800))
	}
	return w.innerLoose()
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
	return "It's your turn to merge. " + mergeText(w) + w.stays(), nil
}

// mergeText is what to do with the turn.
func mergeText(w workplace) string {
	n, _ := git(w.Dir, "rev-list", "--count", "HEAD.."+w.Base)
	if n == "0" {
		return fmt.Sprintf("%s hasn't moved since you brought your branch up to date: with everything committed and checked, run `hegemon task land`.", w.Base)
	}
	log, _ := git(w.Dir, "log", "-n", "15", "--format=- %h %s", "HEAD.."+w.Base)
	news := fmt.Sprintf("%s has %s commits you don't have:", w.Base, n)
	for _, l := range strings.Split(log, "\n") {
		news += "\n" + clip(l, 160)
	}
	return fmt.Sprintf(`%[1]s
1. Commit all your work, then `+"`git rebase %[2]s`"+` here. In a conflict keep what both changes were for: read the other one (git show; its message names its task). Look also for what git can't see: something you use that was renamed, two notes on the same thing.
2. Build and run the checks again, on the result.
3. `+"`hegemon task land`"+`: moves %[2]s to exactly what you have here.
Nobody else merges until you report, so don't put it off.`, news, w.Base)
}

// landTask: `hegemon task land`. No lock held.
func (c *Chat) landTask(id string) (string, error) {
	c.landMu.Lock()
	defer c.landMu.Unlock()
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
	if n := c.cancelledIn(w); n != "" {
		return "", fmt.Errorf("the branch has commits of what was cancelled, which may not be merged: %s. Take them out (git rebase --onto, or git rebase with those lines dropped), check, and merge then", n)
	}
	l, err := land(w)
	if err != nil {
		return "", err
	}
	if l.Head == "" {
		c.mu.Lock()
		if i := c.todoAt(id); i >= 0 {
			c.todos[i].adopt(w.Main)
			c.todosChanged()
		}
		c.mu.Unlock()
		return "Everything of yours is in " + w.Base + " already." + w.stays(), nil
	}
	tasks := commitTasks(w.Main, l.From+".."+l.Head)
	log.Printf("chat %s: task %s: %d commits into %s", c.meta.ID[:8], w.Branch, len(l.Commits), w.Base)
	c.mu.Lock()
	if c.todoAt(id) >= 0 {
		c.landedTogether(id, ".", w.Base, l.Commits, tasks)
		c.todosChanged()
	}
	c.mu.Unlock()
	out := fmt.Sprintf("Merged into %s: %s. This folder is now the same as %s: do from here what the project does with a finished change (push, install, deploy), if anything, then report.", w.Base, plural(len(l.Commits), "commit"), w.Base)
	if len(l.Over) > 0 {
		out += fmt.Sprintf(" In the project's folder there were uncommitted changes in files you changed too: %s. They're there still, uncommitted, on top of your work; as they were before: %s.", strings.Join(l.Over, ", "), l.Was)
	}
	return out + w.stays(), nil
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
