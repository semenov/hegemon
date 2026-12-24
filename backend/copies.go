package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Two tasks that change files at once (the user, Dec 24; docs/tasks-plan.md, step 2 of "Several tasks at
// once"). With Auto.Two on, each works in a copy of the project of its own: a git worktree, on a branch
// named after the task. A project has two such copies for good, used in turn, so what a build leaves in them
// is there for the next task. Finished, a task asks for its turn to merge (one at a time), brings its branch
// up to date with main in its own copy, checks it there, and only then main moves, forward to what was
// checked (land): so main works at every moment, whatever is stopped or cut off on the way. It keeps the turn
// until it reports: what it installs or deploys is main, and nobody replaces it meanwhile.
//
// A copy belongs to whoever's branch it's on. A task that waits for the user or was stopped leaves its copy as
// it is; the next one that needs the copy first commits what's unfinished there to that task's branch (park).
// Nothing is ever deleted that isn't in main.

const wipSubject = "Unfinished work, put aside by Hegemon"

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
	Resumed bool     // the branch has work from before
	Cut     string   // a ref with a merge or rebase cut off in the middle, as it stood
}

func copiesRoot() string {
	switch {
	case conf().CopiesDir != "":
		return conf().CopiesDir
	case stateDir != filepath.Join(homeDir, "Library", "Application Support", "hegemon"): // a scratch server, tests
		return filepath.Join(stateDir, "copies")
	}
	// Not in the projects' folder, where they'd be taken for projects; no space in the path, which
	// some builds can't take.
	return filepath.Join(homeDir, ".hegemon", "copies")
}

func copyDir(main string, n int) string {
	return filepath.Join(copiesRoot(), filepath.Base(main)+"-"+strconv.Itoa(n))
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // a stop of the server doesn't cut it off halfway
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true", "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		why := strings.TrimSpace(stderr.String())
		if why == "" {
			why = strings.TrimSpace(string(out))
		}
		err = fmt.Errorf("git %s: %s", args[0], clip(why, 1500))
	}
	return strings.TrimRight(string(out), "\n"), err
}

func gitOK(dir string, args ...string) bool {
	_, err := git(dir, args...)
	return err == nil
}

// cantCopy says why the project's tasks can't work in copies, "" if they can.
func (c *Chat) cantCopy() string {
	if c.meta.Project == "" || c.isRoom() {
		return "Two at once works only in projects"
	}
	return cantCopyDir(c.mainDir())
}

func cantCopyDir(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return "Two at once needs the project to be one git repository"
	}
	if gitHead(dir) == "" {
		return "Two at once needs a first commit in the project"
	}
	if gitBranch(dir) == "" {
		return "The project's folder is on no branch: there's nothing to merge into"
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitmodules")); err == nil {
		return "Two at once doesn't work with submodules yet"
	}
	// Repositories inside this one wouldn't be in a copy.
	for _, pat := range []string{"*/.git", "*/*/.git"} {
		found, _ := filepath.Glob(filepath.Join(dir, pat))
		for _, f := range found {
			if !strings.Contains(f, "/node_modules/") && !strings.Contains(f, "/build/") {
				return "Two at once needs one repository, and there's another in " + strings.TrimPrefix(filepath.Dir(f), dir+"/")
			}
		}
	}
	return ""
}

// ---- which copy ----

// pickCopy is the copy for a task, of those not in use: where its branch is, or the one it had last, or one
// that's there already.
func pickCopy(main, branch string, last int, used []int) int {
	var free []int
	for n := 1; n <= maxTurns; n++ {
		if !slices.Contains(used, n) {
			free = append(free, n)
		}
	}
	if len(free) == 0 {
		return 0
	}
	for _, n := range free {
		if gitBranch(copyDir(main, n)) == branch {
			return n
		}
	}
	if slices.Contains(free, last) {
		return last
	}
	for _, n := range free {
		if _, err := os.Stat(copyDir(main, n)); err == nil {
			return n
		}
	}
	return free[0]
}

// openCopy makes the copy ready for the task: made if it isn't there, freed of what another task left in it,
// on the task's branch.
func openCopy(main string, n int, branch string) (workplace, error) {
	w := workplace{Main: main, Dir: copyDir(main, n), Copy: n, Branch: branch, Base: gitBranch(main)}
	if w.Base == "" || w.Base == branch {
		return w, fmt.Errorf("the project's folder is on %q: put it back on the branch the tasks are merged into", w.Base)
	}
	if _, err := os.Stat(w.Dir); os.IsNotExist(err) {
		git(main, "worktree", "prune")
		if err := os.MkdirAll(copiesRoot(), 0o755); err != nil {
			return w, err
		}
		if _, err := git(main, "worktree", "add", "-q", "--detach", w.Dir, w.Base); err != nil {
			return w, err
		}
		log.Printf("copy %s made", w.Dir)
	}
	if !sameRepo(main, w.Dir) {
		git(main, "worktree", "repair", w.Dir)
		if !sameRepo(main, w.Dir) {
			return w, fmt.Errorf("%s isn't a copy of this project: look what's there and move it away", w.Dir)
		}
	}
	has := gitOK(main, "rev-parse", "-q", "--verify", "refs/heads/"+branch)
	if gitBranch(w.Dir) != branch || !has {
		if err := park(w.Dir); err != nil {
			return w, err
		}
		var err error
		if has && !gitOK(main, "merge-base", "--is-ancestor", branch, w.Base) {
			_, err = git(w.Dir, "switch", "-q", branch)
		} else { // a new one, or nothing in it that main doesn't have
			_, err = git(w.Dir, "switch", "-q", "--no-track", "-C", branch, w.Base)
		}
		if err != nil {
			return w, err
		}
	}
	if s, _ := git(w.Dir, "log", "-1", "--format=%s"); s == wipSubject {
		if _, err := git(w.Dir, "reset", "-q", "--mixed", "HEAD~1"); err != nil {
			return w, err
		}
	}
	if ref := cutRef(branch); gitOK(main, "rev-parse", "-q", "--verify", ref) {
		w.Cut = ref
	}
	dirty, _ := git(w.Dir, "status", "--porcelain")
	w.Resumed = dirty != "" || aheadOf(w.Dir, w.Base) > 0
	w.Brought, w.Kept = bring(main, w.Dir)
	return w, nil
}

func sameRepo(a, b string) bool {
	one, err := git(a, "rev-parse", "--path-format=absolute", "--git-common-dir")
	two, err2 := git(b, "rev-parse", "--path-format=absolute", "--git-common-dir")
	top, _ := git(b, "rev-parse", "--show-toplevel")
	return err == nil && err2 == nil && realPath(one) == realPath(two) && realPath(top) == realPath(b)
}

func aheadOf(dir, base string) int {
	s, _ := git(dir, "rev-list", "--count", base+"..HEAD")
	n, _ := strconv.Atoi(s)
	return n
}

func cutRef(branch string) string { return "refs/hegemon/cut/" + branch }

// underWay is the merge, rebase or the like the copy is in the middle of, "" for none.
func underWay(dir string) string {
	gd, err := git(dir, "rev-parse", "--absolute-git-dir")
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
	id := []string{"-c", "user.name=Hegemon", "-c", "user.email=hegemon@localhost", "-c", "commit.gpgsign=false"}
	if op := underWay(dir); op != "" {
		branch := gitBranch(dir)
		if branch == "" { // a rebase: HEAD is off the branch
			gd, _ := git(dir, "rev-parse", "--absolute-git-dir")
			for _, d := range []string{"rebase-merge", "rebase-apply"} {
				if b, err := os.ReadFile(filepath.Join(gd, d, "head-name")); err == nil {
					branch = strings.TrimPrefix(strings.TrimSpace(string(b)), "refs/heads/")
				}
			}
		}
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

// leaveCopies: the task goes on in the project's folder (two at once was switched off): its branch is let go
// by the copy, with what isn't committed there. nil when it has no branch with anything in it.
func leaveCopies(main, branch string) (*workplace, error) {
	if branch == "" || !gitOK(main, "rev-parse", "-q", "--verify", "refs/heads/"+branch) {
		return nil, nil
	}
	for _, n := range copiesOf(main) {
		dir := copyDir(main, n)
		if gitBranch(dir) != branch && underWay(dir) == "" { // in a rebase it's on no branch
			continue
		}
		if err := park(dir); err != nil {
			return nil, err
		}
		if gitBranch(dir) == branch {
			if _, err := git(dir, "switch", "-q", "--detach"); err != nil {
				return nil, err
			}
		}
	}
	return &workplace{Main: main, Branch: branch, Resumed: len(commitsIn(main, "HEAD..refs/heads/"+branch)) > 0}, nil
}

// tidyCopy: the task is done, all of it in main: its branch goes, the copy stays.
func tidyCopy(w workplace) {
	if notLanded(w) != nil {
		return
	}
	if gitBranch(w.Dir) == w.Branch {
		if _, err := git(w.Dir, "switch", "-q", "--detach"); err != nil {
			log.Printf("copy %s: %v", w.Dir, err)
			return
		}
	}
	git(w.Main, "branch", "-q", "-D", w.Branch)
	git(w.Main, "update-ref", "-d", cutRef(w.Branch))
}

// ---- files git doesn't have ----

const bringMost = 1 << 20

var bringNot = regexp.MustCompile(`(^|/)(\.DS_Store|[^/]*\.(log|pyc|pid|tmp|swp))$`)

// bring copies what the project needs and git doesn't have (.env, local settings) from its folder: the ignored
// files that aren't in an ignored folder (those are what builds and package managers make), up to 1 MB each, and
// .claude; and what .worktreeinclude names, Claude Code's own list for this. One changed in the copy since is kept.
func bring(main, dir string) (brought, kept []string) {
	split := func(s string) []string {
		return strings.FieldsFunc(s, func(r rune) bool { return r == 0 })
	}
	list, _ := git(main, "ls-files", "-o", "-i", "--exclude-standard", "--directory", "-z")
	var files []string
	for _, f := range split(list) {
		if strings.HasSuffix(f, "/") {
			if filepath.Base(f) == ".claude" {
				more, _ := git(main, "ls-files", "-o", "-i", "--exclude-standard", "-z", "--", f)
				for _, x := range split(more) {
					if !strings.HasPrefix(x, f+"worktrees/") {
						files = append(files, x)
					}
				}
			}
			continue
		}
		if st, err := os.Lstat(filepath.Join(main, f)); err == nil && st.Size() <= bringMost && !bringNot.MatchString(f) {
			files = append(files, f)
		}
	}
	if _, err := os.Stat(filepath.Join(main, ".worktreeinclude")); err == nil {
		more, _ := git(main, "ls-files", "-o", "-i", "--exclude-from=.worktreeinclude", "-z")
		if more != "" {
			// Only what's ignored: anything else would be a new file to commit there.
			cmd := exec.Command("git", "-C", main, "check-ignore", "-z", "--stdin")
			cmd.Stdin = strings.NewReader(more)
			out, _ := cmd.Output()
			files = append(files, split(string(out))...)
		}
	}
	gd, err := git(dir, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return nil, nil
	}
	notes := filepath.Join(gd, "hegemon-brought.json") // when each was changed, as brought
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
	tmp := dst + ".hegemon-new"
	if err := os.WriteFile(tmp, data, st.Mode().Perm()); err != nil {
		return err
	}
	os.Chtimes(tmp, st.ModTime(), st.ModTime())
	return os.Rename(tmp, dst)
}

// ---- merging ----

// notLanded says what of the task isn't in main yet, nil if all is.
func notLanded(w workplace) error {
	if op := underWay(w.Dir); op != "" {
		return fmt.Errorf("a %s is under way in %s", op, w.Dir)
	}
	dirty, err := git(w.Dir, "status", "--porcelain")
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

// land moves main forward to what's checked in the copy, and the project's folder with it. The user's own
// uncommitted changes there stay; where they're in the way, nothing moves. It returns the commits it brought,
// the latest first.
func land(w workplace) ([]Commit, error) {
	if op := underWay(w.Dir); op != "" {
		return nil, fmt.Errorf("a %s is under way here: finish it first", op)
	}
	if dirty, err := git(w.Dir, "status", "--porcelain"); err != nil {
		return nil, err
	} else if dirty != "" {
		return nil, fmt.Errorf("commit first, or remove what isn't needed:\n%s", clip(dirty, 800))
	}
	head, base := gitHead(w.Dir), ""
	if base, _ = git(w.Main, "rev-parse", "-q", "--verify", "refs/heads/"+w.Base); base == "" {
		return nil, fmt.Errorf("the branch %s is gone", w.Base)
	}
	if gitBranch(w.Dir) != w.Branch {
		return nil, fmt.Errorf("this folder isn't on %s: bring the work there", w.Branch)
	}
	if head == base || gitOK(w.Dir, "merge-base", "--is-ancestor", head, base) {
		return nil, nil
	}
	if !gitOK(w.Dir, "merge-base", "--is-ancestor", base, head) {
		return nil, fmt.Errorf("%s has moved on: git rebase %s, check again, then land", w.Base, w.Base)
	}
	if s, _ := git(w.Dir, "log", "--format=%s", base+".."+head); slices.Contains(strings.Split(s, "\n"), wipSubject) {
		return nil, fmt.Errorf("there's a commit %q among yours: make proper commits of it", wipSubject)
	}
	commits, err := git(w.Dir, "log", "--no-merges", "-n", "100", "--format=%h%x09%s", base+".."+head)
	if err != nil {
		return nil, err
	}
	if gitBranch(w.Main) == w.Base {
		// git takes care of changed and of new files, but writes over ignored ones.
		added, _ := git(w.Dir, "diff", "--name-only", "--no-renames", "--diff-filter=A", "-z", base, head)
		for _, f := range strings.FieldsFunc(added, func(r rune) bool { return r == 0 }) {
			if _, err := os.Lstat(filepath.Join(w.Main, f)); err == nil {
				return nil, fmt.Errorf("%s is new in your work, and the project's folder has a file of that name that isn't in git: %s stays where it was", f, w.Base)
			}
		}
		for try := 0; ; try++ {
			_, err = git(w.Main, "-c", "merge.autoStash=false", "merge", "-q", "--ff-only", "--no-autostash", head)
			if err == nil || try == 5 || !strings.Contains(err.Error(), ".lock") {
				break
			}
			time.Sleep(time.Second) // someone runs git there this moment
		}
		if err != nil {
			return nil, fmt.Errorf("%s stays where it was. What's in the way is in the project's folder, uncommitted: it's the user's, or the chat's, so leave it and report the task as blocked, naming the files. %v", w.Base, err)
		}
	} else if _, err := git(w.Main, "update-ref", "-m", "hegemon: "+w.Branch, "refs/heads/"+w.Base, head, base); err != nil {
		return nil, err // the folder is on another branch: only main moves
	}
	return parseCommits(commits), nil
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
	return workplace{Main: c.mainDir(), Dir: copyDir(c.mainDir(), j.Copy), Copy: j.Copy, Base: j.Base, Branch: c.todos[i].Key}, true
}

// The turn to merge (Job.Merge).
const (
	mergeWaits = "waits"
	mergeNow   = "now"
)

// mergeFree: nobody has the turn, and nobody asked for it before this task. Caller holds c.mu.
func (c *Chat) mergeFree(id string) bool {
	jobs := c.auto().Jobs
	mine, _ := c.auto().job(id)
	for _, j := range jobs {
		if j.Task != id && (j.Merge == mergeNow || j.Merge == mergeWaits && mine.Merge == mergeWaits && j.MergeAt < mine.MergeAt) {
			return false
		}
	}
	return true
}

// askMerge: `hegemon task merge`. No lock held.
func (c *Chat) askMerge(id string) (string, error) {
	c.mu.Lock()
	w, ok := c.workplaceOf(id)
	if !ok {
		c.mu.Unlock()
		return "", errors.New("this task works in the project's folder itself: there's nothing to merge")
	}
	j, _ := c.auto().job(id)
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
	n, _ := git(w.Dir, "rev-list", "--count", "HEAD.."+w.Base)
	if n == "0" {
		return fmt.Sprintf("%s hasn't moved since you brought your branch up to date: with everything committed and checked, run `hegemon task land`.", w.Base)
	}
	news, _ := git(w.Dir, "log", "-n", "15", "--format=- %h %s", "HEAD.."+w.Base)
	var short []string
	for _, l := range strings.Split(news, "\n") {
		short = append(short, clip(l, 160))
	}
	return fmt.Sprintf(`%[1]s has %[2]s commits you don't have:
%[3]s
1. Commit all your work, then `+"`git rebase %[1]s`"+` here. In a conflict keep what both changes were for: read the other one (git show; its message names its task). Look also for what git can't see: something you use that was renamed, two notes on the same thing.
2. Build and run the checks again, on the result.
3. `+"`hegemon task land`"+`: moves %[1]s to exactly what you have here.
Nobody else merges until you report, so don't put it off.`, w.Base, n, strings.Join(short, "\n"))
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
	commits, err := land(w)
	if err != nil {
		return "", err
	}
	if len(commits) == 0 {
		c.mu.Lock()
		if i := c.todoAt(id); i >= 0 {
			c.todos[i].adopt(w.Main)
			c.todosChanged()
		}
		c.mu.Unlock()
		return "Everything of yours is in " + w.Base + " already.", nil
	}
	log.Printf("chat %s: task %s: %d commits into %s", c.meta.ID[:8], w.Branch, len(commits), w.Base)
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := c.todoAt(id); i >= 0 {
		t := &c.todos[i]
		t.landed(commits)
		t.event(evMerged, fmt.Sprintf("Merged into %s: %s", w.Base, plural(len(commits), "commit")))
		c.todosChanged()
	}
	return fmt.Sprintf("Merged into %s: %s. This folder is now the same as %s: do from here what the project does with a finished change (push, install, deploy), if anything, then report.", w.Base, plural(len(commits), "commit"), w.Base), nil
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

// landed notes the commits in the run under way.
func (t *Todo) landed(commits []Commit) {
	if p := t.copyMark(); p != nil {
		p.Commits = append(slices.Clone(commits), p.Commits...)
	}
}

func (t *Todo) copyMark() *RepoMark {
	if len(t.Runs) > 0 {
		for i := range t.Runs[len(t.Runs)-1].Repos {
			if p := &t.Runs[len(t.Runs)-1].Repos[i]; p.Copy > 0 {
				return p
			}
		}
	}
	return nil
}

// adopt finds the task's commits in main by the line they end with, when none were noted: the server went
// down right as they were merged, or they came there another way.
func (t *Todo) adopt(main string) {
	p := t.copyMark()
	if p == nil || len(p.Commits) > 0 || p.Head == "" || t.Key == "" {
		return
	}
	out, _ := git(main, "log", "--no-merges", "-n", "100", "--fixed-strings", "--grep=Task: "+t.Key, "--format=%h%x09%s", p.Head+"..refs/heads/"+p.Branch)
	p.Commits = parseCommits(out)
}

// ---- the project's folder moves or goes ----

// copiesOf is which copies the project has: another's folder of that name may be there.
func copiesOf(main string) (ns []int) {
	if _, err := os.Stat(filepath.Join(main, ".git")); err != nil {
		return nil
	}
	for n := 1; n <= maxTurns; n++ {
		if _, err := os.Stat(copyDir(main, n)); err == nil && sameRepo(main, copyDir(main, n)) {
			ns = append(ns, n)
		}
	}
	return ns
}

// moveCopies follows a renamed project; ns is from before. Nothing is being done there.
func moveCopies(from, to string, ns []int) {
	for _, n := range ns {
		old, now := copyDir(from, n), copyDir(to, n)
		claudeOld := claudeProjectDir(old)
		git(to, "worktree", "repair", old)
		if _, err := git(to, "worktree", "move", old, now); err != nil {
			log.Printf("copy %s: %v", old, err)
			continue
		}
		moveClaudeFiles(claudeOld, claudeProjectDir(now))
	}
}

// trashCopies: the project goes to the Trash, its copies too, what's unfinished in them committed in the
// project's repository first.
func trashCopies(main string) error {
	for _, n := range copiesOf(main) {
		dir := copyDir(main, n)
		if err := park(dir); err != nil {
			return err
		}
		if out, err := exec.Command("/usr/bin/trash", dir).CombinedOutput(); err != nil {
			return fmt.Errorf("couldn't move %s to the Trash: %v %s", dir, err, out)
		}
	}
	return nil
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
	return s
}

func copyRules(w workplace) string {
	return strings.NewReplacer("{copy}", w.Dir, "{main}", w.Main, "{base}", w.Base, "{branch}", w.Branch).Replace(copyRulesText)
}

const copyRulesText = `This session does one of the user's tasks. Up to two are done at once, each in a session and a copy of the project (a git worktree) of its own, while the user is busy with something else or asleep; then they come and check. The aim is that as much as possible gets done. Nobody answers questions or permission requests here while you work.
- Edit, build, run and commit only here, in {copy}, on the branch {branch}. Where the project's notes name its folder, {main}, take this one. Change nothing in {main} and don't switch its branch: the user and the project's chat work there, and what's uncommitted in it is theirs. What a build makes may be missing here at first: make it. A change to a file git doesn't have (.env and the like) stays in this copy: if the project needs it, make it in {main} too, and say so in the report.
- Another task may be going on in the other copy. What there's only one of on this Mac (a simulator, the phone, an installed app, a port, a test server) is as the project's notes say; if they say nothing, take one of your own where that's possible (another port, another simulator; $HEGEMON_COPY is 1 or 2), else hold it while you use it: hegemon use <its name> -- <command> waits until it's free. Install, deploy, push and publish only after merging.
- Decide ordinary things yourself, the way the project's notes and code suggest, and name what you assumed in the report. No questions and no quick replies in your messages.
- Log the main steps as you take them, a few per task, a short line each, in the user's language: hegemon task step "<what is done or found>"
- A clear bug or a clearly needed piece of work you come across that isn't part of this task: don't ask whether to fix it and don't do it here, add it to the list (it's done in its turn, by a session that knows only this text; after add, --read-only if it only looks into something and changes no files, --alone if it would get in the way of most other work), unless it's there already (hegemon task list). What the user might not want: only mention it in the report.
hegemon task add ` + titleArg + ` <<'EOF'
<the task, with what's needed to know>
EOF
- Check the result as you would with the user there. Wait for your background commands; they wake you when they end. Save to the project's notes what a later session needs and isn't there yet: the next task knows nothing of this one. Commit your work here as you go.
- When it's finished and checked, merge it: hegemon task merge. It says whether it's your turn, and what to do then; if another task is merging, end your turn, and a message comes when it's yours. Your work is in {base} only after hegemon task land. Then, from here, what the project does with a finished change (push, install, deploy), and the report. Never move {base} in another way (no merge, commit or push to it by hand); pushing it to the server after landing is fine.
- The task is blocked if it can't be finished without the user: it needs a purchase or anything paid, a password or access you don't have, something irreversible or public that the task doesn't ask for by itself, work that belongs to another project, or a choice where a wrong guess would waste the whole work. Then first finish everything that doesn't depend on their answer. The user's standing rules hold as always.
- A blocked task doesn't hold up the others: this copy is given to the next one, so stop what you left running here. Merge first what is finished and works by itself, if there is such; commit the unfinished on {branch}, where it stays. When the user answers, you go on in this same session, perhaps in the other copy.
- Last, exactly one of these, in the user's language. They read it on a phone, in the task and in a notification: the first sentence says the main thing.

hegemon task done <<'EOF'
<what changed, what you assumed, what to check>
EOF

hegemon task blocked <<'EOF'
<what is done already and where the rest is; then, as the last paragraph, the one question they need to answer: concrete, ending with a question mark, clear without the text above, since the app and the notification show it first, apart from the rest. If short answers will do, end with a list of 2 to 4 of them, each item like "- → Yes, buy it">
EOF

Only if no other task could go on here either ({base} is broken and you can't repair it), instead of these: hegemon task stop, with why on standard input in the same way. It stops the whole list.

Then end your turn.`

// mergeStage is for the list the chats' Claudes get. Caller holds c.mu.
func (c *Chat) mergeStage(id string) string {
	switch j, _ := c.auto().job(id); j.Merge {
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
	on = on && c.opening != id
	c.mu.Unlock()
	if on && (j.Merge == mergeWaits || j.Until > time.Now().UnixMilli()) {
		c.roomTurnEnded(id, "", true)
	}
}
