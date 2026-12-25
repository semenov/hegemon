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

// Several tasks that change files at once (the user, Dec 24; docs/tasks-plan.md, step 2 of "Several tasks at
// once"). With Auto.AtOnce over 1, each works in a copy of the project of its own: git worktrees, on a branch
// named after the task. A project has as many such copies for good, used in turn, so what a build leaves in them
// is there for the next task. Finished, a task asks for its turn to merge (one at a time), brings its branch
// up to date with main in its own copy, checks it there, and only then main moves, forward to what was
// checked (land): so main works at every moment, whatever is stopped or cut off on the way. It keeps the turn
// until it reports: what it installs or deploys is main, and nobody replaces it meanwhile.
//
// A project may be several repositories in one folder: then the copy has a worktree of each, all on the
// task's branch, and each is merged by itself, in the same turn. Files in none of them: loose.go.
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
	Base   string // the branch it's merged into, as told; the repositories may each have another
	Branch string
	Repos  []repoPlace // the project's repositories: the folder itself, some inside it, or both
	// For the note to Claude.
	Brought []string // files not in git, copied from the project's folder
	Kept    []string // of them, those changed here: not replaced by the project's newer ones
	Left    []string // in no repository and too large to copy
	Resumed bool     // the branch has work from before
	Beside  string   // the task that works in the project's folder itself meanwhile (inFolder)
	Moved   bool     // the task itself worked there until now
	Cut     []string // refs with a merge or rebase cut off in the middle, as it stood
}

// repoPlace is one repository of a workplace.
type repoPlace struct {
	Path string // in the project's folder; "." for the folder itself
	Main string
	Dir  string
	Base string
}

// RepoBase is what's kept of it in a Job, for a project of several.
type RepoBase struct {
	Path string `json:"path"`
	Base string `json:"base"`
}

// named says which repository it is, where there are several: " in api".
func (r repoPlace) named() string {
	if r.Path == "." {
		return ""
	}
	return " in " + r.Path
}

// placeAt is the workplace in that copy, its repositories merged into these branches.
func placeAt(main string, n int, branch string, bases []RepoBase) workplace {
	w := workplace{Main: main, Dir: copyDir(main, n), Copy: n, Branch: branch}
	var names []string
	for _, b := range bases {
		w.Repos = append(w.Repos, repoPlace{Path: b.Path, Main: filepath.Join(main, b.Path), Dir: filepath.Join(w.Dir, b.Path), Base: b.Base})
		if !slices.Contains(names, b.Base) {
			names = append(names, b.Base)
		}
	}
	w.Base = strings.Join(names, "/")
	return w
}

// basesOf is the project's repositories and the branches they're on.
func basesOf(main string) (out []RepoBase) {
	for _, p := range projectRepos(main) {
		out = append(out, RepoBase{Path: p, Base: gitBranch(filepath.Join(main, p))})
	}
	return out
}

// folderBases is the branches that the task in the project's folder itself found it on: it may have switched them
// since, or be in the middle of a rebase. Caller holds c.mu.
func (c *Chat) folderBases() (out []RepoBase) {
	if f := c.inFolder(); f != nil && len(f.Runs) > 0 {
		out = f.Runs[len(f.Runs)-1].bases()
	}
	return out
}

func (r TaskRun) bases() (out []RepoBase) {
	for _, p := range r.Repos {
		if p.Branch != "" {
			out = append(out, RepoBase{Path: p.Path, Base: p.Branch})
		}
	}
	return out
}

// onto is these with the branches of those where they name another.
func onto(bases, known []RepoBase) []RepoBase {
	for i, b := range bases {
		if k := slices.IndexFunc(known, func(k RepoBase) bool { return k.Path == b.Path }); k >= 0 {
			bases[i].Base = known[k].Base
		}
	}
	return bases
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

// several: more than the project's folder itself.
func (w workplace) several() bool { return len(w.Repos) > 1 || w.loose() }

// loose: the project's folder is in no repository, so there may be files that are in none (loose.go).
func (w workplace) loose() bool { return len(w.Repos) > 0 && w.Repos[0].Path != "." }

func (w workplace) bases() (out []RepoBase) {
	for _, r := range w.Repos {
		out = append(out, RepoBase{Path: r.Path, Base: r.Base})
	}
	return out
}

// marks is the workplace in a task's run.
func (w workplace) marks() (out []RepoMark) {
	for _, r := range w.Repos {
		out = append(out, RepoMark{Path: r.Path, Copy: w.Copy, Branch: r.Base, Head: gitHead(r.Main)})
	}
	return out
}

func (w workplace) ahead() (n int) {
	for _, r := range w.Repos {
		n += aheadOf(r.Dir, r.Base)
	}
	return n
}

// onBranch: every repository of the copy is on the task's branch.
func (w workplace) onBranch() bool {
	return !slices.ContainsFunc(w.Repos, func(r repoPlace) bool { return gitBranch(r.Dir) != w.Branch })
}

// underWay is the merge, rebase or the like a repository of the copy is in the middle of, and which one.
func (w workplace) underWay() (op, dir string) {
	for _, r := range w.Repos {
		if op := underWay(r.Dir); op != "" {
			return op, r.Dir
		}
	}
	return "", ""
}

// dirty is what isn't committed in the copy, as git status has it.
func (w workplace) dirty() (string, error) {
	var out []string
	for _, r := range w.Repos {
		s, err := git(r.Dir, "status", "--porcelain")
		if err != nil {
			return "", err
		}
		if s != "" && r.Path != "." {
			s = r.Path + ":\n" + s
		}
		if s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, "\n"), nil
}

// hasBranch: some repository of the project has a branch of that name.
func hasBranch(repos []repoPlace, branch string) bool {
	return slices.ContainsFunc(repos, func(r repoPlace) bool {
		return gitOK(r.Main, "rev-parse", "-q", "--verify", "refs/heads/"+branch)
	})
}

// renameBranch renames the task's branch in all of them, or in none.
func (w workplace) renameBranch(to string) error {
	for i, r := range w.Repos {
		if _, err := git(r.Dir, "branch", "-m", w.Branch, to); err != nil {
			for _, back := range w.Repos[:i] {
				git(back.Dir, "branch", "-m", to, w.Branch)
			}
			return err
		}
	}
	if w.loose() {
		looseAt(w.Main, w.Copy).own(to)
	}
	return nil
}

func copiesRoot() string {
	switch {
	case conf().CopiesDir != "":
		return conf().CopiesDir
	case stateDir != ownState(): // a scratch server, tests
		return filepath.Join(stateDir, "copies")
	}
	// Not in the projects' folder, where they'd be taken for projects; no space in the path, which
	// some builds can't take.
	return filepath.Join(homeDir, ".hegemon", "copies")
}

func copyDir(main string, n int) string {
	return filepath.Join(copiesRoot(), copiesName(main)+"-"+strconv.Itoa(n))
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

// cantCopy says why the project's tasks can't work in copies, "" if they can. No git without need: slow.
func (c *Chat) cantCopy() string {
	if c.meta.Project == "" || c.isRoom() {
		return "Several tasks at once work only in projects"
	}
	return cantCopyDir(c.mainDir())
}

func cantCopyDir(dir string) string {
	repos := projectRepos(dir)
	if len(repos) == 0 {
		return "The project isn't in git. Tasks done at once each work in a copy of the project, and git brings their changes together. Without it they go one at a time."
	}
	for i, p := range repos {
		full, what := filepath.Join(dir, p), "The project"
		if p != "." {
			what = "The repository " + p
		}
		if gitHead(full) == "" {
			return what + " has no commits yet: copies are made from the last one"
		}
		if gitBranch(full) == "" {
			return what + " is on no branch: there's nothing to merge into"
		}
		if _, err := os.Stat(filepath.Join(full, ".gitmodules")); err == nil {
			return what + " has submodules: they don't work in copies yet"
		}
		// One inside another: that one has to leave it alone, or it would be committed there.
		for _, q := range slices.Backward(repos[:i]) {
			if rel, in := inside(p, q); in {
				if !gitOK(filepath.Join(dir, q), "check-ignore", "-q", rel) {
					return what + " is inside another repository that doesn't ignore it: add it to that one's .gitignore"
				}
				break
			}
		}
	}
	return ""
}

// inside: the path p is in the folder q, and where there.
func inside(p, q string) (string, bool) {
	if q == "." {
		return p, true
	}
	return strings.CutPrefix(p, q+"/")
}

// projectRepos is the paths of the git repositories of a project: its folder itself and those in it, up to
// two levels down, outer ones first. Unlike findRepos also those inside others.
func projectRepos(dir string) []string {
	var out []string
	var seen []string // two worktrees of one repository are that one
	add := func(p string) {
		full := filepath.Join(dir, p)
		if _, err := os.Lstat(filepath.Join(full, ".git")); err != nil {
			return
		}
		common, err := git(full, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil || slices.Contains(seen, realPath(common)) {
			return
		}
		seen, out = append(seen, realPath(common)), append(out, p)
	}
	add(".")
	top, _ := os.ReadDir(dir)
	for _, e := range top {
		if !e.IsDir() || skipFolder(e.Name()) {
			continue
		}
		add(e.Name())
		sub, _ := os.ReadDir(filepath.Join(dir, e.Name()))
		for _, s := range sub {
			if s.IsDir() && !skipFolder(s.Name()) {
				add(filepath.Join(e.Name(), s.Name()))
			}
		}
	}
	return out
}

// skipFolder: nobody's own work is in there.
func skipFolder(name string) bool {
	return strings.HasPrefix(name, ".") || slices.Contains([]string{"node_modules", "build", "vendor", "Pods", "DerivedData"}, name)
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
		if copyOn(main, n, branch) {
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

// copyOn: the copy is on the task's branch.
func copyOn(main string, n int, branch string) bool {
	return slices.ContainsFunc(projectRepos(main), func(p string) bool { return gitBranch(filepath.Join(copyDir(main, n), p)) == branch })
}

// openCopy makes the copy ready for the task: made if it isn't there, freed of what another task left in it,
// on the task's branch, to be merged into these ("": those the project's folder is on).
func openCopy(main string, n int, branch string, bases ...RepoBase) (workplace, error) {
	if len(bases) == 0 {
		bases = basesOf(main)
	}
	w := placeAt(main, n, branch, bases)
	if len(w.Repos) == 0 {
		return w, errors.New("the project isn't in git any more: set the tasks to go one at a time")
	}
	for _, r := range w.Repos {
		if r.Base == "" || r.Base == branch {
			return w, fmt.Errorf("the project's folder%s is on %q: put it back on the branch the tasks are merged into", r.named(), r.Base)
		}
	}
	if err := os.MkdirAll(copiesRoot(), 0o755); err != nil {
		return w, err
	}
	if w.loose() {
		if err := looseAt(main, n).open(w); err != nil {
			return w, err
		}
	}
	for _, r := range w.Repos {
		if err := w.openRepo(r); err != nil {
			if r.Path != "." {
				err = fmt.Errorf("%s: %w", r.Path, err)
			}
			return w, err
		}
	}
	if w.loose() { // now that those made or moved by hand are out of the way
		l := looseAt(main, n)
		if err := l.take(); err != nil {
			return w, err
		}
		brought, kept := bringFiles(l.locals(), main, w.Dir, filepath.Join(l.dir, "brought.json"))
		w.Brought, w.Kept = append(w.Brought, brought...), append(w.Kept, kept...)
		_, w.Left = looseFiles(main)
		w.Resumed = w.Resumed || len(l.changes()) > 0
	}
	return w, nil
}

// openRepo is openCopy for one repository.
func (w *workplace) openRepo(r repoPlace) error {
	if _, err := os.Stat(r.Dir); os.IsNotExist(err) {
		git(r.Main, "worktree", "prune")
		if err := os.MkdirAll(filepath.Dir(r.Dir), 0o755); err != nil {
			return err
		}
		if _, err := git(r.Main, "worktree", "add", "-q", "--detach", r.Dir, r.Base); err != nil {
			return err
		}
		log.Printf("copy %s made", r.Dir)
	}
	if !sameRepo(r.Main, r.Dir) {
		git(r.Main, "worktree", "repair", r.Dir)
		if !sameRepo(r.Main, r.Dir) {
			return fmt.Errorf("%s isn't a copy of this project: look what's there and move it away", r.Dir)
		}
	}
	has := gitOK(r.Main, "rev-parse", "-q", "--verify", "refs/heads/"+w.Branch)
	if gitBranch(r.Dir) != w.Branch || !has {
		if err := park(r.Dir); err != nil {
			return err
		}
		var err error
		if has && !gitOK(r.Main, "merge-base", "--is-ancestor", w.Branch, r.Base) {
			_, err = git(r.Dir, "switch", "-q", w.Branch)
		} else { // a new one, or nothing in it that main doesn't have
			_, err = git(r.Dir, "switch", "-q", "--no-track", "-C", w.Branch, r.Base)
		}
		if err != nil {
			return err
		}
	}
	if s, _ := git(r.Dir, "log", "-1", "--format=%s"); s == wipSubject {
		if _, err := git(r.Dir, "reset", "-q", "--mixed", "HEAD~1"); err != nil {
			return err
		}
	}
	if ref := cutRef(w.Branch); gitOK(r.Main, "rev-parse", "-q", "--verify", ref) {
		w.Cut = append(w.Cut, ref+r.named())
	}
	dirty, _ := git(r.Dir, "status", "--porcelain")
	w.Resumed = w.Resumed || dirty != "" || aheadOf(r.Dir, r.Base) > 0
	brought, kept := bring(r.Main, r.Dir)
	for _, f := range brought {
		w.Brought = append(w.Brought, filepath.Join(r.Path, f))
	}
	for _, f := range kept {
		w.Kept = append(w.Kept, filepath.Join(r.Path, f))
	}
	return nil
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

// leaveCopies: the task goes on in the project's folder (they go one at a time again): its branch is let go
// by the copy, with what isn't committed there. nil when it has no branch with anything in it.
func leaveCopies(main, branch string) (*workplace, error) {
	if branch == "" {
		return nil, nil
	}
	w := &workplace{Main: main, Branch: branch}
	for _, p := range projectRepos(main) {
		r := repoPlace{Path: p, Main: filepath.Join(main, p)}
		if !gitOK(r.Main, "rev-parse", "-q", "--verify", "refs/heads/"+branch) {
			continue
		}
		for n := 1; n <= maxTurns; n++ {
			dir := filepath.Join(copyDir(main, n), p)
			if !sameRepo(r.Main, dir) || gitBranch(dir) != branch && underWay(dir) == "" { // in a rebase it's on no branch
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
		w.Repos = append(w.Repos, r)
		w.Resumed = w.Resumed || len(commitsIn(r.Main, "HEAD..refs/heads/"+branch)) > 0
	}
	for n := 1; n <= maxTurns; n++ {
		if l := looseAt(main, n); l.owner() == branch {
			if err := l.park(); err != nil {
				return nil, err
			}
		}
	}
	if d := parkedDir(main, branch); isDir(d) {
		w.Left, w.Resumed = []string{d}, true
	}
	if len(w.Repos) == 0 && !w.Resumed {
		return nil, nil
	}
	return w, nil
}

// tidyCopy: the task is done, all of it in main: its branch goes, the copy stays.
func tidyCopy(w workplace) {
	if notLanded(w) != nil {
		return
	}
	for _, r := range w.Repos {
		if gitBranch(r.Dir) == w.Branch {
			if _, err := git(r.Dir, "switch", "-q", "--detach"); err != nil {
				log.Printf("copy %s: %v", r.Dir, err)
				return
			}
		}
		git(r.Main, "branch", "-q", "-D", w.Branch)
		git(r.Main, "update-ref", "-d", cutRef(w.Branch))
	}
	if w.loose() {
		looseAt(w.Main, w.Copy).own("")
	}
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
	return bringFiles(files, main, dir, filepath.Join(gd, "hegemon-brought.json"))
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
	tmp := dst + ".hegemon-new"
	if err := os.WriteFile(tmp, data, st.Mode().Perm()); err != nil {
		return err
	}
	os.Chtimes(tmp, st.ModTime(), st.ModTime())
	return os.Rename(tmp, dst)
}

// ---- the project's folder moves or goes ----

// copiesOf is which copies the project has: another's folder of that name may be there.
func copiesOf(main string) (ns []int) {
	repos := projectRepos(main)
	for n := 1; n <= maxTurns; n++ {
		if slices.ContainsFunc(repos, func(p string) bool { return sameRepo(filepath.Join(main, p), filepath.Join(copyDir(main, n), p)) }) {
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
		if _, err := os.Lstat(now); err == nil {
			log.Printf("copy %s: %s is there already", old, now)
			now = old
		} else if err := os.Rename(old, now); err != nil {
			log.Printf("copy %s: %v", old, err)
			now = old
		}
		for _, p := range projectRepos(to) { // both ends have moved
			if _, err := git(filepath.Join(to, p), "worktree", "repair", filepath.Join(now, p)); err != nil {
				log.Printf("copy %s: %v", now, err)
			}
		}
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

// trashCopies: the project goes to the Trash, its copies too, what's unfinished in them committed in the
// project's repositories first.
func trashCopies(main string) error {
	repos := projectRepos(main)
	trash := func(dir string) error {
		if err := moveToTrash(dir); err != nil {
			return fmt.Errorf("couldn't move %s to the Trash: %w", dir, err)
		}
		return nil
	}
	for _, n := range copiesOf(main) {
		dir := copyDir(main, n)
		for _, p := range repos {
			if at := filepath.Join(dir, p); sameRepo(filepath.Join(main, p), at) {
				if err := park(at); err != nil {
					return err
				}
			}
		}
		if err := trash(dir); err != nil {
			return err
		}
	}
	if isDir(keptDir(main)) {
		return trash(keptDir(main))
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
	if w.several() {
		s = fmt.Sprintf("You work in a copy of the project: %s. The project's own folder is %s. It holds several git repositories, and here each is on the branch %s: %s.", w.Dir, w.Main, w.Branch, w.repoList())
	}
	if w.Moved {
		s += " Until now you worked on this task in the project's folder itself. What you left there uncommitted, or on another branch, isn't here: look (git -C " + w.Main + " status, git branch), bring over what's yours, and only then put those files back there as they were, leaving everything that isn't yours."
	}
	if w.Beside != "" {
		s += " Another task, " + w.Beside + ", works in the project's own folder at the same time: it began there before tasks had copies. What it hasn't committed isn't in your copy, and may be half done there: if yours touches the same, look there, reading only, and don't do its work. Nothing is merged until it ends; do all of yours meanwhile, and hegemon task merge says what to do then."
	}
	if w.Resumed {
		s += " Your earlier work on this task is on the branch; what wasn't committed is there too, uncommitted."
	}
	for _, ref := range w.Cut {
		ref, in, _ := strings.Cut(ref, " ")
		if in != "" {
			in = " (" + in + ")"
		}
		s += fmt.Sprintf(" You were cut off in the middle of a rebase or merge%s, which is undone: start it over. How it stood, with what you had resolved: git show %s.", in, ref)
	}
	if len(w.Brought) > 0 {
		s += " Copied here from the project's folder, since git doesn't have them: " + clip(strings.Join(w.Brought, ", "), 600) + "."
	}
	if len(w.Kept) > 0 {
		s += " Different here from the project's folder, left as they are: " + clip(strings.Join(w.Kept, ", "), 400) + "."
	}
	if len(w.Left) > 0 {
		s += " In no repository and too large to copy, only in the project's folder: " + clip(strings.Join(w.Left, ", "), 400) + "."
	}
	return s
}

// whereBranch says in which of the project's repositories the branch is, and where files in none were put.
func (w workplace) whereBranch() string {
	s := ""
	if len(w.Repos) > 0 && (len(w.Repos) > 1 || w.Repos[0].Path != ".") {
		var in []string
		for _, r := range w.Repos {
			in = append(in, r.Path)
		}
		s = " (in the repositories " + strings.Join(in, ", ") + ")"
	}
	if len(w.Left) > 0 {
		s += "; what you changed in no repository is in " + w.Left[0] + " (files: yours, base: what they were made from)"
	}
	return s
}

// repoList: "api (merged into main), web (merged into master)".
func (w workplace) repoList() string {
	var out []string
	for _, r := range w.Repos {
		name := r.Path
		if name == "." {
			name = "the folder itself"
		}
		out = append(out, name+" (merged into "+r.Base+")")
	}
	return strings.Join(out, ", ")
}

func copyRules(w workplace, most int) string {
	more := ""
	if w.several() {
		more = "\n- Of the repositories change those the task needs, and commit in each by itself. Merge and land are for all of them together: land checks them all, then moves each; the task is done only when everything it changed is in."
		if w.loose() {
			more += " Files in none of them (notes beside the repositories, common scripts) are copied here too: change them here, there's nothing to commit, and land puts your changes into the project's folder, together with what changed there meanwhile."
		}
	}
	return strings.NewReplacer("{copy}", w.Dir, "{main}", w.Main, "{base}", w.Base, "{branch}", w.Branch,
		"{n}", strconv.Itoa(w.Copy), "{most}", strconv.Itoa(max(most, 2)), "{several}", more).Replace(copyRulesText)
}

const copyRulesText = `This session does one of the user's tasks. Up to {most} are done at once, each in a session and a copy of the project (a git worktree) of its own, while the user is busy with something else or asleep; then they come and check. The aim is that as much as possible gets done. Nobody answers questions or permission requests here while you work.
- Edit, build, run and commit only here, in {copy}, on the branch {branch}. Where the project's notes name its folder, {main}, take this one. Change nothing in {main} and don't switch its branch: the user and the project's chat work there, and what's uncommitted in it is theirs. What a build makes may be missing here at first: make it. A change to a file git doesn't have (.env and the like) stays in this copy: if the project needs it, make it in {main} too, and say so in the report.
- Other tasks may be going on in the other copies. What there's only one of on this ` + computer + ` (a simulator, the phone, an installed app, a port, a test server) is as the project's notes say; if they say nothing, take one of your own where that's possible (another port, another simulator; this copy's number, {n}, is in $HEGEMON_COPY), else hold it while you use it: hegemon use <its name> -- <command> waits until it's free (minutes, perhaps: run it so that it isn't cut off meanwhile). Install, deploy, push and publish only after merging.{several}
- Decide ordinary things yourself, the way the project's notes and code suggest, and name what you assumed in the report. No questions and no quick replies in your messages.
- Log the main steps as you take them, a few per task, a short line each, in the user's language: hegemon task step "<what is done or found>"
- A clear bug or a clearly needed piece of work you come across that isn't part of this task: don't ask whether to fix it and don't do it here, add it to the list (it's done in its turn, by a session that knows only this text; after add, --read-only if it only looks into something and changes no files, --alone if it would get in the way of most other work), unless it's there already (hegemon task list). What the user might not want: only mention it in the report.
hegemon task add ` + titleArg + ` <<'EOF'
<the task, with what's needed to know>
EOF
- Check the result as you would with the user there. Wait for your background commands; they wake you when they end. Save to the project's notes what a later session needs and isn't there yet: the next task knows nothing of this one. Commit your work here as you go.
- When it's finished and checked, merge it: hegemon task merge. It says whether it's your turn, and what to do then; if another task is merging, end your turn, and a message comes when it's yours. Your work is in {base} only after hegemon task land. Then, from here, what the project does with a finished change (push, install, deploy), and the report. Never move {base} in another way (no merge, commit or push to it by hand); pushing it to the server after landing is fine.
- The task is blocked if it can't be finished without the user: it needs a purchase or anything paid, a password or access you don't have, something irreversible or public that the task doesn't ask for by itself, or a choice where a wrong guess would waste the whole work. Then first finish everything that doesn't depend on their answer. The user's standing rules hold as always.
{links}
- A blocked task doesn't hold up the others: this copy is given to the next one, so stop what you left running here. Merge first what is finished and works by itself, if there is such; commit the unfinished on {branch}, where it stays. The user may ask you something before they decide, and you answer that here; once they have decided, you go on in this same session, perhaps in another copy.
- Last, exactly one of these, in the user's language. They read it in the app, often on a phone, and in a notification: the first sentence says the main thing.

hegemon task done <<'EOF'
<what changed, what you assumed, what to check>
EOF

hegemon task blocked <<'EOF'
` + blockedWords + `
EOF

Only if no other task could go on here either ({base} is broken and you can't repair it), instead of these: hegemon task stop, with why on standard input in the same way. It stops the whole list.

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
	on = on && c.opening != id
	c.mu.Unlock()
	if on && (j.Merge == mergeWaits || j.Until > time.Now().UnixMilli() || c.expects(id)) {
		c.roomTurnEnded(id, "", true)
	}
}
