package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Every task that changes files works in a copy of the project: a git worktree, on a branch named after the task
// (the user, Dec 25: "all the tasks are done in a worktree"; from Dec 24 till then only where several went at once).
// How many go at once is Auto.AtOnce. That takes git in the project's own folder; without it the project's tasks go one at a time, in
// the folder itself, whatever lies deeper in it (oneByOne). Chosen so, not left for later: no other layouts, no setting.
//
// The copies stay and are used in turn, so what a build leaves in them is there for the next task, for some hours (builds.go); one
// that nobody has needed for long is removed (dropOldCopies). Finished, a task asks for its turn to merge (one at a time), brings its branch
// up to date with main in its own copy, checks it there, and only then main moves, forward to what was
// checked (land): so main works at every moment, whatever is stopped or cut off on the way. With that the turn goes to the
// next. What it installs or deploys is main as it is then (deliverText); land --hold keeps the turn for it until the report.
//
// A copy belongs to whoever's branch it's on. A task that waits for the user or was stopped leaves its copy as
// it is; the next one that needs the copy first commits what's unfinished there to that task's branch (park).
// Nothing is ever deleted that isn't in main.

// Compared with commits that are there already, so it keeps the old name.
const wipSubject = "Unfinished work, put aside by Lunokod"

// isWip: one by that subject, or by the one from before the new name.
func isWip(subject string) bool {
	return subject == wipSubject || subject == "Unfinished work, put aside by Hegemon"
}

// workplace is where a task works: the project's folder, or a copy of it.
type workplace struct {
	Main   string // the project's folder
	Dir    string // the copy; "" when it's the project's folder itself
	Copy   int
	Base   string // the branch it's merged into
	Branch string
	// For the note to Claude.
	Brought []string // files not in git, copied from the project's folder
	Kept    []string // of them, those changed here: not replaced by the project's newer ones
	Lacks   []string // what the project's folder has and the copy doesn't: ignored folders and large files
	Open    []string // changed or new in the project's folder and not committed there
	Resumed bool     // the branch has work from before
	Beside  string   // the task that works in the project's folder itself meanwhile (inFolder)
	Moved   bool     // the task itself worked there until now
	Cut     string   // the ref with a merge or rebase cut off in the middle, as it stood
	// The clean repositories in it (around.go): each is a workplace of its own, in the same place. Repo is that place, "repos/backend".
	Inner []workplace
	Repo  string
	From  string   // the branch of the task it continues, which this one began from
	Left  []string // branches of other tasks with work that isn't in Base
	Join  string   // instead of joinFolder in Dir, where that is no copy (undo.go)
}

func placeAt(main string, n int, branch, base string) workplace {
	return workplace{Main: main, Dir: copyDir(main, n), Copy: n, Branch: branch, Base: base}
}

// oneByOne says why the project's tasks go one at a time, in its folder itself; "" when they work in copies. An error: git hasn't said.
func oneByOne(dir string) (string, error) {
	if !there(filepath.Join(dir, ".git")) {
		return "There's no git in the project's own folder, so tasks that change files go one at a time.", nil
	}
	head, err := headOfRepo(dir)
	if err != nil {
		return "", err
	}
	if head == "" {
		return "The project has no commits yet. Until the first one, tasks that change files go one at a time.", nil
	}
	base, err := baseOf(dir)
	switch {
	case err != nil:
		return "", err
	case base == "":
		return "The project's folder is on no git branch. Until it's back on one, tasks that change files go one at a time.", nil
	case there(filepath.Join(dir, ".gitmodules")):
		return "The project has git submodules, so tasks that change files go one at a time.", nil
	}
	return "", nil
}

// lookOneByOne finds that out anew for the project (Auto.Serial). No lock held: it runs git, and a folder may be closed.
func (c *Chat) lookOneByOne() string {
	c.mu.Lock()
	dir, was, no := "", c.auto().Serial, !c.ofProject() || c.isPlanning() || c.deleted
	if !no {
		dir = c.mainDir()
	}
	c.mu.Unlock()
	if no || look(dir, time.Second).State != lookThere {
		return was
	}
	why, err := oneByOne(dir)
	if err != nil {
		log.Printf("chat %s: whether its tasks work in copies isn't known, as before then: %v", c.meta.ID[:8], err)
		return was
	}
	if why != was {
		c.mu.Lock()
		c.setAuto(func(a *Auto) { a.Serial = why })
		c.mu.Unlock()
	}
	return why
}

// copies: the project's tasks work in copies of it. Caller holds c.mu.
func (c *Chat) copies() bool { return c.auto().Serial == "" }

// inCopy: so does this one. Not where no copy could be made for it. Caller holds c.mu.
func (c *Chat) inCopy(t Todo) bool { return c.copies() && t.NoCopy == "" }

// atOnce is how many tasks that change files go at once here. Caller holds c.mu.
func (c *Chat) atOnce() int {
	if !c.copies() {
		return 1
	}
	return c.auto().atOnce()
}

// mergeBase is the branch that tasks are merged into: the one the project's folder is on. In the middle of a rebase, or with
// an old commit looked at, the folder is on none for a while: then the one that's rebased, else main or master.
func mergeBase(main string) string {
	b, _ := baseOf(main)
	return b
}

// baseOf is mergeBase, with an error where git hasn't said.
func baseOf(main string) (string, error) {
	if b, err := branchOf(main); b != "" || err != nil {
		return b, err
	}
	for _, b := range []string{rebased(main), "main", "master"} {
		if b == "" {
			continue
		}
		if has, err := isBranch(main, b); has || err != nil {
			return b, err
		}
	}
	return "", nil
}

// rebased is the branch that a rebase under way in the folder is of, "" for none.
func rebased(dir string) string {
	_, gd, _, err := gitFolders(dir)
	if err != nil {
		return ""
	}
	for _, d := range []string{"rebase-merge", "rebase-apply"} {
		if b, err := os.ReadFile(filepath.Join(gd, d, "head-name")); err == nil {
			return strings.TrimPrefix(strings.TrimSpace(string(b)), "refs/heads/")
		}
	}
	return ""
}

// folderBase is the branch that the task in the project's folder itself found it on: it may have switched it
// since, or be in the middle of a rebase. "": there's none such, and it's the one the folder is on (baseOf). Caller holds c.mu.
func (c *Chat) folderBase() string {
	if f := c.inFolder(); f != nil && len(f.Runs) > 0 {
		return f.Runs[len(f.Runs)-1].base()
	}
	return ""
}

// base is the branch the project's folder was on when the run began, or that it's merged into.
func (r TaskRun) base() string {
	if len(r.Repos) > 0 && r.Repos[0].Path == "." {
		return r.Repos[0].Branch
	}
	return ""
}

// leftFolder: its last go was in the project's folder itself, and wasn't its end.
func (t Todo) leftFolder() bool {
	for _, r := range slices.Backward(t.Runs) {
		if r.Ended > 0 {
			return r.How != "done" && len(r.Repos) > 0 && r.Repos[0].Copy == 0
		}
	}
	return false
}

// marks is the workplace in a task's run.
func (w workplace) marks() []RepoMark {
	out := []RepoMark{{Path: ".", Copy: w.Copy, Branch: w.Base, Head: gitHead(w.Main)}}
	for _, i := range w.all() {
		out = append(out, i.mark())
	}
	return out
}

func (w workplace) ahead() int { return aheadOf(w.Dir, w.Base) }

func (w workplace) onBranch() bool { return gitBranch(w.Dir) == w.Branch }

// dirty is what isn't committed in the copy, as git status has it.
func (w workplace) dirty() (string, error) { return git(w.Dir, "status", "--porcelain") }

func hasBranch(main, branch string) bool {
	has, _ := isBranch(main, branch)
	return has
}

func isBranch(main, branch string) (bool, error) {
	return gitIs(main, "rev-parse", "-q", "--verify", "refs/heads/"+branch)
}

func (w workplace) renameBranch(to string) error {
	_, err := git(w.Dir, "branch", "-m", w.Branch, to)
	return err
}

func there(p string) bool { _, err := os.Lstat(p); return err == nil }

func copiesRoot() string {
	switch {
	case conf().CopiesDir != "":
		return conf().CopiesDir
	case !isOwn(stateDir): // a scratch server, tests
		return filepath.Join(stateDir, "copies")
	}
	// Not in the projects' folder, where they'd be taken for projects; no space in the path, which
	// some builds can't take.
	return ourHome("copies")
}

func copyDir(main string, n int) string {
	return filepath.Join(copiesRoot(), copiesName(main)+"-"+strconv.Itoa(n))
}

// keptDir is for what's kept of the project outside of git: files as they were before something went over them.
// Of a repository inside a project (around.go) it's in the project's: by its own name it would be shared with others called the same.
func keptDir(main string) string {
	if in := filepath.Dir(main); filepath.Base(in) == reposFolder && isAround(filepath.Dir(in)) {
		return filepath.Join(keptDir(filepath.Dir(in)), reposFolder, filepath.Base(main))
	}
	return filepath.Join(copiesRoot(), ".kept", copiesName(main))
}

func wasDir(main string) string {
	return filepath.Join(keptDir(main), "was", time.Now().Format("20060102-150405.000"))
}

// ---- which copy ----

// pickCopy is the copy for a task, of those not in use: where its branch is, or the one it had last, or one
// that's there already, else a new one. One that didn't open lately is passed by (setAside), unless the branch is there. There's no limit here: how many tasks go at once is the queue's business.
func pickCopy(main, branch string, last int, used []int) int {
	free := slices.DeleteFunc(copiesOf(main), func(n int) bool { return slices.Contains(used, n) })
	for _, n := range free {
		if gitBranch(copyDir(main, n)) == branch {
			return n
		}
	}
	free = slices.DeleteFunc(free, func(n int) bool { return isAside(copyDir(main, n)) })
	if slices.Contains(free, last) {
		return last
	}
	if len(free) > 0 {
		return free[0]
	}
	if last > 0 && !slices.Contains(used, last) && !there(copyDir(main, last)) {
		return last
	}
	for n := 1; ; n++ {
		if !slices.Contains(used, n) && !there(copyDir(main, n)) {
			return n
		}
	}
}

// asideFor is how long a copy that didn't open isn't given to a task: what was wrong may be over by then.
const asideFor = time.Hour

var asideCopies sync.Map // the copy's folder: when it didn't open (time.Time)

func setAside(dir string, why error) {
	asideCopies.Store(dir, time.Now())
	log.Printf("copy %s set aside, another is taken: %v", dir, why)
}

func isAside(dir string) bool {
	at, ok := asideCopies.Load(dir)
	return ok && time.Since(at.(time.Time)) < asideFor
}

// errBase: the project's folder is on a branch nothing can be merged into; another copy wouldn't help.
var errBase = errors.New("put it back on the branch the tasks are merged into")

// holdsBranch: the copy, or a repository in it, is on the branch, or in the middle of its rebase: what isn't committed there is that task's.
func holdsBranch(main string, n int, branch string) bool {
	dirs := []string{copyDir(main, n)}
	for _, i := range placeAt(main, n, branch, "").inner() {
		dirs = append(dirs, i.Dir)
	}
	return slices.ContainsFunc(dirs, func(d string) bool {
		on, err := branchOf(d)
		return there(d) && (err != nil || on == branch || rebased(d) == branch) // not known: as if it were
	})
}

// lockLeft is how old a git's lock is when it's taken for one left behind by a git that was killed.
const lockLeft = 5 * time.Minute

// unlock removes the locks that a git killed halfway left in the copy: with them nothing can be added, committed or switched there.
// Only old ones, and only where no program works.
func unlock(dir string) {
	_, gd, _, err := gitFolders(dir)
	if err != nil {
		return
	}
	old := func(p string) bool {
		st, err := os.Lstat(p)
		return err == nil && st.Mode().IsRegular() && time.Since(st.ModTime()) > lockLeft
	}
	locks := slices.DeleteFunc([]string{filepath.Join(gd, "index.lock"), filepath.Join(gd, "HEAD.lock")}, func(p string) bool { return !old(p) })
	if len(locks) == 0 {
		return
	}
	if why := copyNeeded(dir, programs); why != "" {
		log.Printf("copy %s: a lock of git's stays: %s", dir, why)
		return
	}
	for _, p := range locks {
		if !old(p) { // looking at the programs takes seconds
			continue
		}
		if err := os.Remove(p); err != nil {
			log.Printf("copy %s: %v", dir, err)
			continue
		}
		log.Printf("copy %s: a lock left by git removed: %s", dir, filepath.Base(p))
	}
}

// openCopy makes the copy ready for the task: made if it isn't there, freed of what another task left in it,
// on the task's branch, to be merged into base ("": the branch the project's folder is on).
func openCopy(main string, n int, branch, base string) (workplace, error) {
	if base == "" {
		base = mergeBase(main)
	}
	w := placeAt(main, n, branch, base)
	if base == "" || base == branch {
		return w, fmt.Errorf("the project's folder is on %q: %w", base, errBase)
	}
	if err := os.MkdirAll(copiesRoot(), 0o755); err != nil {
		return w, err
	}
	if err := w.open(base); err != nil {
		return w, err
	}
	asideCopies.Delete(w.Dir)
	touchCopy(w.Dir)
	w.Brought, w.Kept, w.Lacks = bring(main, w.Dir)
	w.Open = uncommitted(main)
	return w, nil
}

// open makes it a worktree of Main on the task's branch; a new branch begins from there.
func (w *workplace) open(from string) error {
	main, branch, base := w.Main, w.Branch, w.Base
	if !there(w.Dir) {
		git(main, "worktree", "prune")
		if _, err := git(main, "worktree", "add", "-q", "--detach", w.Dir, base); err != nil {
			if there(w.Dir) { // half of one would be taken for a copy
				if _, err := git(main, "worktree", "remove", "--force", "--force", w.Dir); err != nil || there(w.Dir) {
					removeAll(w.Dir) // it wasn't there before, so all in it is of this
					git(main, "worktree", "prune")
				}
			}
			return err
		}
		log.Printf("copy %s made", w.Dir)
	}
	if !sameRepo(main, w.Dir) {
		git(main, "worktree", "repair", w.Dir)
		if !sameRepo(main, w.Dir) {
			return fmt.Errorf("%s isn't a copy of this project: look what's there and move it away", w.Dir)
		}
	}
	unlock(w.Dir)
	has, err := isBranch(main, branch)
	if err != nil { // taken for "no", its work would go: the branch would begin anew
		return err
	}
	if gitBranch(w.Dir) != branch || !has {
		if err := park(w.Dir); err != nil {
			return err
		}
		merged := false
		if has {
			if merged, err = gitIs(main, "merge-base", "--is-ancestor", branch, base); err != nil {
				return err
			}
		}
		if has && !merged {
			_, err = git(w.Dir, "switch", "-q", branch)
		} else { // a new one, or nothing in it that main doesn't have
			_, err = git(w.Dir, "switch", "-q", "--no-track", "-C", branch, from)
		}
		if err != nil {
			return err
		}
		os.RemoveAll(filepath.Join(w.Dir, joinFolder)) // the other task's
	}
	if s, err := git(w.Dir, "log", "-1", "--format=%s"); errors.Is(err, errGitLate) {
		return err
	} else if isWip(s) {
		if _, err := git(w.Dir, "reset", "-q", "--mixed", "HEAD~1"); err != nil {
			return err
		}
	}
	if ref := cutRef(branch); gitOK(main, "rev-parse", "-q", "--verify", ref) {
		w.Cut = ref
	}
	dirty, _ := w.dirty()
	w.Resumed = dirty != "" || w.ahead() > 0
	return nil
}

// uncommitted is the files changed or new in the folder, as git status has them.
func uncommitted(dir string) (out []string) {
	s, inside, _ := gitStatus(time.Minute, dir, "--porcelain", "--no-renames", "-z")
	for _, l := range strings.Split(s, "\x00") {
		if len(l) > 3 {
			out = append(out, l[3:])
		}
	}
	for _, m := range inside {
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out
}

// sameRepo: b is the top of a folder of the same repository as a. Read from the files: this is asked of each copy, often.
func sameRepo(a, b string) bool {
	_, _, one, err := gitFolders(a)
	top, own, two, err2 := gitFolders(b)
	return err == nil && err2 == nil && one == two && top == realPath(b) && there(filepath.Join(own, "HEAD")) && there(filepath.Join(one, "HEAD"))
}

func aheadOf(dir, base string) int {
	s, _ := git(dir, "rev-list", "--count", base+"..HEAD")
	n, _ := strconv.Atoi(s)
	return n
}

func cutRef(branch string) string { return "refs/lunokod/cut/" + branch }

// underWay is the merge, rebase or the like the copy is in the middle of, "" for none.
func underWay(dir string) string {
	_, gd, _, err := gitFolders(dir)
	if err != nil {
		return ""
	}
	for _, x := range [][2]string{{"rebase-merge", "rebase"}, {"rebase-apply", "rebase"}, {"MERGE_HEAD", "merge"}, {"CHERRY_PICK_HEAD", "cherry-pick"}, {"REVERT_HEAD", "revert"}} {
		if _, err := os.Stat(filepath.Join(gd, x[0])); err == nil {
			return x[1]
		}
	}
	return ""
}

// park frees a copy with nothing lost: a merge or rebase in the middle is kept as it stands under a ref and
// undone, what isn't committed goes to the branch as one last commit, which openCopy takes back.
func park(dir string) error {
	unlock(dir)
	id := []string{"-c", "user.name=Lunokod", "-c", "user.email=lunokod@localhost", "-c", "commit.gpgsign=false"}
	if op := underWay(dir); op != "" {
		branch := cmp.Or(gitBranch(dir), rebased(dir)) // in a rebase HEAD is off the branch
		if branch == "" {
			branch = "unknown-" + time.Now().Format("20060102-150405")
		}
		if _, err := git(dir, "add", "-A"); err != nil {
			return err
		}
		tree, err := git(dir, "write-tree")
		if err != nil {
			return err
		}
		kept, err := git(dir, append(id, "commit-tree", tree, "-p", "HEAD", "-m", "A "+op+" cut off in the middle, as it stood: not to be merged")...)
		if err != nil {
			return err
		}
		if _, err := git(dir, "update-ref", cutRef(branch), kept); err != nil {
			return err
		}
		if _, err := git(dir, op, "--abort"); err != nil {
			return err
		}
	}
	dirty, err := git(dir, "status", "--porcelain")
	if err != nil {
		return err
	}
	if gitBranch(dir) == "" {
		in, _ := git(dir, "for-each-ref", "--contains", "HEAD", "--count=1", "refs/heads")
		if dirty != "" || in == "" {
			if _, err := git(dir, "switch", "-q", "-c", "parked-"+time.Now().Format("20060102-150405")); err != nil {
				return err
			}
		}
	}
	if dirty != "" {
		if _, err := git(dir, "add", "-A"); err != nil {
			return err
		}
		if _, err := git(dir, append(id, "commit", "-q", "--no-verify", "-m", wipSubject)...); err != nil {
			return err
		}
		log.Printf("copy %s: unfinished work committed to %s", dir, gitBranch(dir))
	}
	return nil
}

// leaveCopies: the task goes on in the project's folder: its branch is let go
// by the copy, with what isn't committed there. nil when it has no branch with anything in it.
func leaveCopies(main, branch string) (*workplace, error) {
	if err := leaveInner(main, branch); err != nil {
		return nil, err
	}
	if branch == "" {
		return nil, nil
	}
	if has, err := isBranch(main, branch); !has {
		return nil, err
	}
	for _, n := range copiesOf(main) {
		dir := copyDir(main, n)
		if gitBranch(dir) != branch && rebased(dir) != branch {
			continue
		}
		if err := park(dir); err != nil {
			return nil, err
		}
		if _, err := git(dir, "switch", "-q", "--detach"); err != nil {
			return nil, err
		}
	}
	return &workplace{Main: main, Branch: branch, Resumed: len(commitsIn(main, "HEAD..refs/heads/"+branch)) > 0}, nil
}

// tidyCopy: the task is done, all of it in main: its branch goes, the copy stays.
func tidyCopy(w workplace) {
	if notLanded(w) != nil {
		return
	}
	touchCopy(w.Dir)
	w.tidyInner()
	if gitBranch(w.Dir) == w.Branch {
		if _, err := git(w.Dir, "switch", "-q", "--detach"); err != nil {
			log.Printf("copy %s: %v", w.Dir, err)
			return
		}
	}
	os.RemoveAll(filepath.Join(w.Dir, joinFolder))
	git(w.Main, "branch", "-q", "-D", w.Branch)
	git(w.Main, "update-ref", "-d", cutRef(w.Branch))
}

// ---- copies nobody needs any more ----

// One with a build in it takes a gigabyte and more. It's made again in seconds, and built in minutes.
const copyIdle = 7 * 24 * time.Hour

// spareIdle is how long one is kept that there are more of than tasks at once: made while others waited for a long command (long.go).
const spareIdle = 24 * time.Hour

// copyUsed is the file by whose date it's seen when the copy was last given to a task or freed by one.
func copyUsed(dir string) string {
	_, gd, _, err := gitFolders(dir)
	if err != nil {
		return ""
	}
	return filepath.Join(gd, "lunokod-used")
}

func touchCopy(dir string) {
	if p := copyUsed(dir); p != "" {
		os.WriteFile(p, nil, 0o600)
		os.Chtimes(p, time.Now(), time.Now())
	}
}

// copiesInUse is the project's copies that a task or a session of its is in; false if there's nothing to look at. Caller holds
// c.autoMu, so no task gets one meanwhile, and not c.mu.
func (c *Chat) copiesInUse() (main string, used []int, ok bool) {
	c.mu.Lock()
	if !c.ofProject() || c.isPlanning() || c.deleted {
		c.mu.Unlock()
		return "", nil, false
	}
	main, used = c.mainDir(), c.usedCopies("")
	c.mu.Unlock()
	if len(copyNumbers(main)) == 0 || look(main, time.Second).State != lookThere {
		return "", nil, false
	}
	for _, r := range openRooms() { // a session may still be there, with something in the background
		r.mu.Lock()
		if r.meta.Of == c.meta.ID && (r.busy() || len(r.state.Background) > 0) {
			used = append(used, r.meta.Copy)
		}
		r.mu.Unlock()
	}
	return main, used, true
}

// dropOldCopies removes the project's copies that no task has worked in for a week. What isn't committed there goes to the
// branch of the task it's of, as always, and local settings changed there are kept aside. One that a program works in stays, though
// no task or session knows of it: a virtual machine started from there, say. No lock held.
func (c *Chat) dropOldCopies(now time.Time) {
	if !serving.TryRLock() {
		return
	}
	defer serving.RUnlock()
	c.autoMu.Lock() // no task gets one meanwhile
	defer c.autoMu.Unlock()
	main, used, ok := c.copiesInUse()
	if !ok {
		return
	}
	c.mu.Lock()
	most := c.atOnce()
	c.mu.Unlock()
	all := copiesOf(main)
	programsNow := sync.OnceValues(programs) // looked at only if a copy is due
	for at, n := range all {
		idle := copyIdle
		if at >= most {
			if idle = spareIdle; diskFree(homeDir) < diskLeft {
				idle = time.Hour
			}
		}
		dir := copyDir(main, n)
		p := copyUsed(dir)
		if p == "" || slices.Contains(used, n) {
			continue
		}
		if st, err := os.Stat(p); err != nil { // from before this was noted
			touchCopy(dir)
			continue
		} else if now.Sub(st.ModTime()) < idle {
			continue
		}
		if why := copyNeeded(dir, programsNow); why != "" { // looked at again in an hour
			if was, _ := copiesSaid.Swap(dir, why); was != why {
				log.Printf("copy %s stays: %s", dir, why)
			}
			continue
		}
		copiesSaid.Delete(dir)
		if err := dropCopy(main, dir); err != nil {
			log.Printf("copy %s: %v", dir, err)
			touchCopy(dir) // again in a week
			continue
		}
		log.Printf("copy %s removed: not needed for %v", dir, idle)
	}
	dropOldKept(main, now)
}

var copiesSaid sync.Map // what the log says of a copy that stays

// copyNeeded says which program works in the copy, "" if none does.
func copyNeeded(dir string, programs func() ([]procFiles, error)) string {
	real, err := filepath.EvalSymlinks(dir) // as the system names it; a command line has it as it was typed
	if err != nil {
		return err.Error()
	}
	procs, err := programs()
	if err != nil {
		return "the running programs can't be seen: " + err.Error()
	}
	if at := slices.IndexFunc(procs, func(p procFiles) bool { return p.worksInCopy(real) || p.worksInCopy(dir) }); at >= 0 {
		return "program " + strconv.Itoa(procs[at].Pid) + " " + procs[at].Name + " works in it"
	}
	return ""
}

func dropCopy(main, dir string) error {
	if err := park(dir); err != nil {
		return err
	}
	was := wasDir(main)
	if err := dropInner(main, dir, was); err != nil {
		return err
	}
	if err := keepChanged(main, dir, was); err != nil {
		return err
	}
	if err := keepRest(main, dir, was); err != nil {
		return err
	}
	_, err := git(main, "worktree", "remove", "--force", dir)
	return err
}

// keepChanged puts the local settings that were changed in the copy aside, before it goes.
func keepChanged(main, dir, was string) error {
	small, _, err := ignored(dir)
	if err != nil { // unseen, they'd go with the copy
		return err
	}
	for _, f := range small {
		if a, b := filepath.Join(dir, f), filepath.Join(main, f); !sameText(a, b) {
			if err := put(a, filepath.Join(was, f)); err != nil {
				return err
			}
		}
	}
	return nil
}

// dropOldKept: files as they were before something went over them are kept for a month.
func dropOldKept(main string, now time.Time) {
	inside, _ := filepath.Glob(filepath.Join(keptDir(main), reposFolder, "*", "was"))
	for _, top := range append(inside, filepath.Join(keptDir(main), "was")) {
		days, _ := os.ReadDir(top)
		for _, d := range days {
			if t, err := time.ParseInLocation("20060102-150405.000", d.Name(), time.Local); err == nil && now.Sub(t) > 30*24*time.Hour {
				removeAll(filepath.Join(top, d.Name()))
			}
		}
	}
}

func sameText(a, b string) bool {
	x, err := os.ReadFile(a)
	y, err2 := os.ReadFile(b)
	return err == nil && err2 == nil && bytes.Equal(x, y)
}

// put makes dst what src is, gone if that's gone.
func put(src, dst string) error {
	st, err := os.Lstat(src)
	if os.IsNotExist(err) {
		if err = os.Remove(dst); os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err != nil {
		return err
	}
	return copyFile(src, dst, st)
}

// copiesLoop looks for them once an hour, and for what builds left in the others, and their simulators, more often (builds.go,
// copy_devices.go).
func copiesLoop() {
	for n := 1; ; n++ {
		time.Sleep(buildsLook)
		for _, c := range allChats() {
			c.dropBuilds(time.Now())
			c.dropDevices(time.Now())
		}
		if n%int(time.Hour/buildsLook) != 0 {
			continue
		}
		if !clockSure(time.Now()) {
			continue
		}
		for _, c := range allChats() {
			c.dropOldCopies(time.Now())
		}
		dropOldRuns(time.Now())
		tidyMade(time.Now()) // before the folders: a program of theirs may work there
		dropScratch(time.Now())
	}
}

// ---- files git doesn't have ----

const bringMost = 1 << 20

var bringNot = regexp.MustCompile(`(^|/)(\.DS_Store|[^/]*\.(log|pyc|pid|tmp|swp))$`)

// Made by tools, and made anew without a word.
var notLacking = regexp.MustCompile(`(^|/)(__pycache__|\.pytest_cache|\.mypy_cache|\.ruff_cache|\.cache|\.idea|\.DS_Store|\.claude/worktrees|[^/]*\.(log|pyc|pid|tmp|swp))/?$`)

func nulls(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == 0 })
}

// ignored is what the folder has and git is told to leave alone: small single files (.env, local settings; .claude's too),
// and the rest: folders ("node_modules/"), which are mostly what builds and package managers make, and files over 1 MB.
func ignored(dir string) (small, rest []string, err error) {
	list, err := git(dir, "ls-files", "-o", "-i", "--exclude-standard", "--directory", "-z")
	if err != nil {
		return nil, nil, err
	}
	for _, f := range nulls(list) {
		if strings.HasSuffix(f, "/") {
			if filepath.Base(f) == ".claude" {
				more, err := git(dir, "ls-files", "-o", "-i", "--exclude-standard", "-z", "--", f)
				if err != nil {
					return nil, nil, err
				}
				for _, x := range nulls(more) {
					if !strings.HasPrefix(x, f+"worktrees/") {
						small = append(small, x)
					}
				}
			} else if !notLacking.MatchString(f) {
				rest = append(rest, f)
			}
			continue
		}
		st, err := os.Lstat(filepath.Join(dir, f))
		switch {
		case err != nil || bringNot.MatchString(f):
		case st.Size() <= bringMost:
			small = append(small, f)
		default:
			rest = append(rest, f)
		}
	}
	return small, rest, nil
}

// bring copies what the project needs and git doesn't have from its folder: the small files of ignored,
// and what .worktreeinclude names, Claude Code's own list for this. One changed in the copy since is kept.
// lacks: what it leaves out.
func bring(main, dir string) (brought, kept, lacks []string) {
	files, rest, _ := ignored(main)
	if isAround(main) { // they're there: worktrees of their own
		rest = slices.DeleteFunc(rest, func(f string) bool { return f == reposFolder+"/" })
	}
	if there(filepath.Join(main, ".worktreeinclude")) {
		more, _ := git(main, "ls-files", "-o", "-i", "--exclude-from=.worktreeinclude", "-z")
		if more != "" {
			// Only what's ignored: anything else would be a new file to commit there.
			out, _ := gitBytes(main, []byte(more), "check-ignore", "-z", "--stdin")
			files = append(files, nulls(string(out))...)
		}
	}
	_, gd, _, err := gitFolders(dir)
	if err != nil {
		return nil, nil, nil
	}
	brought, kept = bringFiles(files, main, dir, filepath.Join(gd, "lunokod-brought.json"))
	for _, f := range rest {
		if !there(filepath.Join(dir, f)) {
			lacks = append(lacks, f)
		}
	}
	return brought, kept, lacks
}

// bringFiles copies them where they aren't changed since; notes: when each was changed, as brought.
func bringFiles(files []string, main, dir, notes string) (brought, kept []string) {
	was := map[string]int64{}
	if data, err := os.ReadFile(notes); err == nil {
		json.Unmarshal(data, &was)
	}
	slices.Sort(files)
	for _, f := range slices.Compact(files) {
		src, dst := filepath.Join(main, f), filepath.Join(dir, f)
		st, err := os.Lstat(src)
		if err != nil || !st.Mode().IsRegular() && st.Mode()&os.ModeSymlink == 0 {
			continue
		}
		if have, err := os.Lstat(dst); err == nil {
			if have.ModTime().Equal(st.ModTime()) && have.Size() == st.Size() {
				brought = append(brought, f)
				continue
			}
			if was[f] != have.ModTime().UnixNano() {
				kept = append(kept, f)
				continue
			}
		}
		if err := copyFile(src, dst, st); err != nil {
			log.Printf("copy %s: %s: %v", dir, f, err)
			continue
		}
		if have, err := os.Lstat(dst); err == nil {
			was[f] = have.ModTime().UnixNano()
		}
		brought = append(brought, f)
	}
	data, _ := json.Marshal(was)
	os.WriteFile(notes, data, 0o600)
	return brought, kept
}

func copyFile(src, dst string, st os.FileInfo) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 {
		to, err := os.Readlink(src)
		if err != nil {
			return err
		}
		os.Remove(dst)
		return os.Symlink(to, dst)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	tmp := dst + ".lunokod-new"
	if err := os.WriteFile(tmp, data, st.Mode().Perm()); err != nil {
		return err
	}
	os.Chtimes(tmp, st.ModTime(), st.ModTime())
	return os.Rename(tmp, dst)
}

// ---- the project's folder moves or goes ----

// copyNumbers is the numbers of the folders called as the project's copies are.
func copyNumbers(main string) (ns []int) {
	in, _ := os.ReadDir(copiesRoot())
	for _, e := range in {
		if rest, ok := strings.CutPrefix(e.Name(), copiesName(main)+"-"); ok {
			if n, err := strconv.Atoi(rest); err == nil && n > 0 && strconv.Itoa(n) == rest {
				ns = append(ns, n)
			}
		}
	}
	slices.Sort(ns)
	return ns
}

// copiesOf is those that are the project's copies: another's folder of that name may be there.
func copiesOf(main string) []int {
	return slices.DeleteFunc(copyNumbers(main), func(n int) bool { return !sameRepo(main, copyDir(main, n)) })
}

// moveCopies follows a renamed project; ns is from before. Nothing is being done there.
func moveCopies(from, to string, ns []int) {
	for _, n := range ns {
		old, now := copyDir(from, n), copyDir(to, n)
		claudeOld := claudeProjectDir(old)
		if _, err := os.Lstat(now); err == nil {
			log.Printf("copy %s: %s is there already", old, now)
			now = old
		} else if err := os.Rename(old, now); err != nil {
			log.Printf("copy %s: %v", old, err)
			now = old
		}
		if _, err := git(to, "worktree", "repair", now); err != nil { // both ends have moved
			log.Printf("copy %s: %v", now, err)
		}
		moveInner(to, now)
		if now != old {
			moveClaudeFiles(claudeOld, claudeProjectDir(now))
		}
	}
	if _, err := os.Lstat(keptDir(to)); err != nil && isDir(keptDir(from)) {
		if err := os.Rename(keptDir(from), keptDir(to)); err != nil {
			log.Printf("copies of %s: %v", to, err)
		}
	}
}

// trashCopies: the project goes to the Trash, its copies too, what's unfinished in them committed first.
func trashCopies(main string) (moved []movedAway, err error) {
	trash := func(dir string) error {
		to, err := moveToTrash(dir)
		if err != nil {
			return fmt.Errorf("couldn't move %s to the Trash: %w", dir, err)
		}
		moved = append(moved, movedAway{dir, to})
		return nil
	}
	for _, n := range copiesOf(main) {
		dir := copyDir(main, n)
		if err := park(dir); err != nil {
			return moved, err
		}
		if err := parkInner(main, dir); err != nil {
			return moved, err
		}
		if err := trash(dir); err != nil {
			return moved, err
		}
	}
	if isDir(keptDir(main)) {
		err = trash(keptDir(main))
	}
	return moved, err
}

// moveSession takes a session's transcript along to another folder: Claude Code looks for it by the folder
// it's started in.
func moveSession(session, from, to string) {
	a, b := claudeProjectDir(from), claudeProjectDir(to)
	if session == "" || a == b {
		return
	}
	for _, name := range []string{session + ".jsonl", session} {
		src, dst := filepath.Join(a, name), filepath.Join(b, name)
		if _, err := os.Stat(src); err != nil {
			continue
		}
		if err := os.MkdirAll(b, 0o755); err != nil {
			log.Printf("session %s: %v", session, err)
			return
		}
		if _, err := os.Stat(dst); err == nil {
			log.Printf("session %s is in %s already", session, b)
			continue
		}
		if err := os.Rename(src, dst); err != nil {
			log.Printf("session %s: %v", session, err)
		}
	}
}

// ---- what its session is told ----

// note is where the session works now, before the rules.
func (w workplace) note() string {
	s := fmt.Sprintf("You work in a copy of the project: %s, on the branch %s, begun from %s. The project's own folder is %s.", w.Dir, w.Branch, w.Base, w.Main)
	if w.Moved {
		s += " Until now you worked on this task in the project's folder itself. What you left there uncommitted, or on another branch, isn't here: look (git -C " + w.Main + " status, git branch), bring over what's yours, and only then put those files back there as they were, leaving everything that isn't yours."
	}
	if w.Beside != "" {
		s += " Another task, " + w.Beside + ", works in the project's own folder at the same time. What it hasn't committed isn't in your copy, and may be half done there: if yours touches the same, look there, reading only, and don't do its work. Nothing is merged until it ends; do all of yours meanwhile, and lunokod task merge says what to do then."
	}
	if w.Resumed {
		s += " Your earlier work on this task is on the branch; what wasn't committed is there too, uncommitted."
	}
	if w.Cut != "" {
		s += fmt.Sprintf(" You were cut off in the middle of a rebase or merge, which is undone: start it over. How it stood, with what you had resolved: git show %s.", w.Cut)
	}
	if len(w.Brought) > 0 {
		s += " Copied here from the project's folder, since git doesn't have them: " + clip(strings.Join(w.Brought, ", "), 600) + "."
	}
	if len(w.Kept) > 0 {
		s += " Different here from the project's folder, left as they are: " + clip(strings.Join(w.Kept, ", "), 400) + "."
	}
	if len(w.Lacks) > 0 {
		s += " In the project's folder, but not here, since git doesn't have them: " + clip(strings.Join(w.Lacks, ", "), 400) + ". What a build or a package manager makes, make here (" + cloneHint + "). Data that can't be made again, read there by its full path."
	}
	if len(w.Open) > 0 && w.Beside == "" {
		s += " Not committed in the project's folder, so not here either: " + clip(strings.Join(w.Open, ", "), 400) + ". It's the user's or the chat's own work, perhaps half done. Don't take it into your copy or your commits and don't change it there, also where your task touches the same files: do yours as if it weren't there. When you land, it's joined with your work by itself and stays there uncommitted. Reading it is fine (git -C " + w.Main + " diff HEAD), notes and instructions among it are worth reading. The one exception: the task's text asks to finish or commit that very work; then bring it over, and say so in the report."
	}
	return s + after(w.innerNote())
}

func copyRules(w workplace, most int) string {
	how := "They're done one after another by themselves, each in a session and a copy of the project (a git worktree) of its own"
	if most > 1 {
		how = fmt.Sprintf("Up to %d are done at once, each in a session and a copy of the project (a git worktree) of its own", most)
	}
	return strings.NewReplacer("{copy}", w.Dir, "{main}", w.Main, "{base}", w.Base, "{branch}", w.Branch,
		"{n}", strconv.Itoa(w.Copy), "{how}", how).Replace(copyRulesText)
}

const copyRulesText = `This session does one of the user's tasks. {how}, while the user is busy with something else or asleep; then they come and read what came of it. The aim is that as much as possible gets done. Nobody answers questions here while you work.
{permits}
- Edit, build, run and commit only here, in {copy}, on the branch {branch}. Where the project's notes name its folder, {main}, take this one. Change nothing in {main} and don't switch its branch: the user and the project's chat work there, and what's uncommitted in it is theirs. What a build makes, or a package manager installs, may be missing here at first: make it. A change to a file git doesn't have (.env and the like) stays in this copy: if the project needs it, make it in {main} too, and say so in the report.
- Other tasks may be going on in the other copies. What they would want too (a simulator, a port, a database, a test server) is as the project's notes say; if they say nothing, take one of your own, so that nobody waits: another port, another data folder, another simulator (this copy's number, {n}, is in $LUNOKOD_COPY). Only what there's really one of on this ` + computer + ` (the phone, an installed app, a test stand) is held, and no longer than the command that needs it, builds and preparations before that: lunokod use <its name> -- <command> waits in line until it's free (minutes, perhaps: run it so that it isn't cut off meanwhile; lunokod task line shows who's there). Install, deploy, push and publish only after merging.
- Decide ordinary things yourself, the way the project's notes and code suggest, and name what you assumed in the report. No questions and no quick replies in your messages.
- Log the main steps as you take them, a few per task, a short line each, in the user's language: lunokod task step "<what is done or found>"
- A clear bug or a clearly needed piece of work you come across that isn't part of this task: don't ask whether to fix it and don't do it here, add it to the list (it's done in its turn, by a session that knows only this text; after add, --read-only if it only looks into something and changes no files, --alone if it would get in the way of most other work), unless it's there already (lunokod task list). What the user might not want: only mention it in the report.
lunokod task add ` + titleArg + ` <<'EOF'
<the task, with what's needed to know; the user's own words as a quote, each line with "> " before it>
EOF
- ` + checkTask + `
- Wait for your background commands; they wake you when they end.
{long}
- Save to the project's notes what a later session needs and isn't there yet: the next task knows nothing of this one. Commit your work here as you go.
- When it's finished, bring your branch up to date first (git rebase {base}) and do the long part on that: the whole build and all the checks, once. Nobody else can merge while you have the turn, so it's for the merge only: rebase again if {base} has moved, see that it builds, land. Then merge: lunokod task merge. It says whether it's your turn, and what to do then; if another task is merging, end your turn, and a message comes when it's yours. Your work is in {base} only after lunokod task land. That gives the turn to the next one; what the project does with a finished change (push, install, deploy) comes after it, from {base} as it is then, and last the report, which says that something is installed or deployed only if it is. Never move {base} in another way (no merge, commit or push to it by hand); pushing it to the server after landing is fine.
- The task is blocked if it can't be finished without the user: it needs a purchase or anything paid, a password or access you don't have, something irreversible or public that the task doesn't ask for by itself, or a choice where a wrong guess would waste the whole work. Then first finish everything that doesn't depend on their answer. The user's standing rules hold as always.
{links}
- A blocked task doesn't hold up the others: this copy is given to the next one, so stop what you left running here. Merge first what is finished and works by itself, if there is such; commit the unfinished on {branch}, where it stays. The user may ask you something before they decide, and you answer that here; once they have decided, you go on in this same session, perhaps in another copy.
- ` + cleanTask + `
- Last, exactly one of these, in the user's language. They read it in the app, often on a phone, and in a notification: the first sentence says the main thing. ` + listPrompt + `

lunokod task done <<'EOF'
<what changed, what you assumed, what you couldn't check, if anything>
EOF

lunokod task blocked <<'EOF'
` + blockedWords + `
EOF

Only if no other task could go on here either ({base} is broken and you can't repair it), instead of these: lunokod task stop, with why on standard input in the same way. It stops the whole list.

Then end your turn.`

// mergeStage is for the list the chats' Claudes get. Caller holds c.mu.
func (c *Chat) mergeStage(id string) string {
	switch j, _ := c.auto().lead(id); j.Merge {
	case mergeWaits:
		return " (finished, waits for its turn to merge)"
	case mergeNow:
		return " (merging)"
	}
	return ""
}

// stopWaiting: Stop pressed on a task whose Claude does nothing at the moment: it waits for its turn to
// merge, or till a limit is over. No lock held.
func (c *Chat) stopWaiting(id string) {
	c.mu.Lock()
	j, on := c.auto().job(id)
	on = on && !c.opening[id]
	c.mu.Unlock()
	if on && (j.Merge == mergeWaits || j.Until > time.Now().UnixMilli() || c.expects(id)) {
		c.roomTurnEnded(id, "", true)
	}
}
