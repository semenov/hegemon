package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// A project around clean repositories (docs/workshop.md; the user, Dec 27: a company's repository, or a public one, where nothing
// of one's own may go, and still notes, tools and rules for the agents are wanted, and several agents at once). The project itself is a private
// git as any other; the repositories lie in repos/, which it ignores, each with its own git. The file lunokod.json in the
// project's folder says that it's such a project, and where the repositories come from, to have them again on another computer.
//
// A task's copy has a worktree of each of them in the same place, on the task's branch. The project's own files are merged as
// everywhere; what's done in a repository stays there on that branch, not merged and not sent anywhere, until the user says so.
// Nothing here knows of GitHub or any other server: any address git takes will do, or none.

const (
	aroundFile  = "lunokod.json"
	reposFolder = "repos"
)

const aroundAbout = "A Lunokod project around clean repositories. They lie in repos/, each with its own git, and nothing of this folder goes into them; notes, tools and rules stay here, in this folder's private git. To have the repositories again on another computer: lunokod repos clone, in the project's chat."

type repoEntry struct {
	URL string `json:"url,omitempty"` // "": it has no address, it's only on this computer
}

// aroundList is what's in the file; rest: what others wrote there, kept as it is.
type aroundList struct {
	Repos map[string]repoEntry
	rest  map[string]json.RawMessage
}

func readAround(dir string) (l aroundList, ok bool) {
	data, err := os.ReadFile(filepath.Join(dir, aroundFile))
	if err != nil || json.Unmarshal(data, &l.rest) != nil || l.rest["repos"] == nil || json.Unmarshal(l.rest["repos"], &l.Repos) != nil {
		return aroundList{}, false
	}
	if l.Repos == nil {
		l.Repos = map[string]repoEntry{}
	}
	return l, true
}

// isAround: it's a project around repositories.
func isAround(dir string) bool { _, ok := readAround(dir); return ok }

func (l aroundList) write(dir string) error {
	if l.rest == nil {
		l.rest = map[string]json.RawMessage{}
	}
	if l.rest["about"] == nil {
		l.rest["about"] = mustJSON(aroundAbout)
	}
	l.rest["repos"] = mustJSON(l.Repos)
	data, err := json.MarshalIndent(l.rest, "", "  ")
	if err != nil {
		return err
	}
	return writeWhole(filepath.Join(dir, aroundFile), append(data, '\n'), 0o644)
}

// isRepo: a repository's own folder, a worktree's too.
func isRepo(dir string) bool { return there(filepath.Join(dir, ".git")) }

func realDir(p string) bool { st, err := os.Lstat(p); return err == nil && st.IsDir() }

// reposIn is the repositories in the project's repos/, or in that of a copy.
func reposIn(dir string) (names []string) {
	in, _ := os.ReadDir(filepath.Join(dir, reposFolder))
	for _, e := range in {
		if p := filepath.Join(dir, reposFolder, e.Name()); !strings.HasPrefix(e.Name(), ".") && realDir(p) && isRepo(p) {
			names = append(names, e.Name())
		}
	}
	return names
}

// innerRepos is the names of the repositories the project lies around, none for any other project.
func innerRepos(dir string) []string {
	if !isAround(dir) {
		return nil
	}
	return reposIn(dir)
}

func repoAt(dir, name string) string { return filepath.Join(dir, reposFolder, name) }

var taskBranch = regexp.MustCompile(`^` + keyPattern + `(-together)?$`)

// innerBase is the branch the tasks begin from in the repository: the one it's on in the project's folder, whatever it's called. Not
// that of a task, which the user may be looking at there: then the one its server calls the main one.
func innerBase(repo string) string {
	if b := gitBranch(repo); b != "" && !taskBranch.MatchString(b) && hasBranch(repo, b) { // not before its first commit
		return b
	}
	main, _ := git(repo, "symbolic-ref", "--short", "-q", "refs/remotes/origin/HEAD")
	for _, b := range []string{rebased(repo), strings.TrimPrefix(main, "origin/"), "main", "master"} {
		if b != "" && !taskBranch.MatchString(b) && hasBranch(repo, b) {
			return b
		}
	}
	return ""
}

func baseKey(branch string) string { return "branch." + branch + ".lunokodBase" }

// innerPlace is the repository in the task's copy.
func (w workplace) innerPlace(name string) workplace {
	i := workplace{Main: repoAt(w.Main, name), Copy: w.Copy, Branch: w.Branch, Repo: reposFolder + "/" + name}
	if w.Dir != "" {
		i.Dir = repoAt(w.Dir, name)
	}
	// What it began from, whatever the user switches to meanwhile. Git drops it with the branch.
	if i.Base, _ = git(i.Main, "config", baseKey(w.Branch)); i.Base == "" || !hasBranch(i.Main, i.Base) {
		i.Base = innerBase(i.Main)
	}
	return i
}

func (i workplace) name() string { return strings.TrimPrefix(i.Repo, reposFolder+"/") }

func (i workplace) mark() RepoMark {
	return RepoMark{Path: i.Repo, Copy: i.Copy, Branch: i.Base, Head: gitHead(i.Main)}
}

// all is the project's repositories as places of this copy, there already or not; without those no task can begin from.
func (w workplace) all() (out []workplace) {
	for _, name := range innerRepos(w.Main) {
		if i := w.innerPlace(name); i.Base != "" {
			out = append(out, i)
		}
	}
	return out
}

// inner is those of them that the copy has.
func (w workplace) inner() []workplace {
	if w.Dir == "" {
		return nil
	}
	return slices.DeleteFunc(w.all(), func(i workplace) bool { return !sameRepo(i.Main, i.Dir) })
}

// openInner gets the repositories in the copy ready, as openCopy does the copy. after: the tasks this one continues, the latest first;
// what isn't merged of theirs it begins from.
func (w *workplace) openInner(after []string) error {
	w.Inner = nil
	if !isAround(w.Main) {
		return nil
	}
	if err := bringHome(w.Main, w.Dir, ""); err != nil {
		return err
	}
	for _, i := range w.all() {
		if err := i.openRepo(after); err != nil {
			return fmt.Errorf("%s: %w", i.Repo, err)
		}
		w.Resumed = w.Resumed || i.Resumed
		w.Inner = append(w.Inner, i)
	}
	return nil
}

func (i *workplace) openRepo(after []string) error {
	merged := func(b string) bool { return gitOK(i.Main, "merge-base", "--is-ancestor", b, i.Base) }
	from := i.Base
	if !hasBranch(i.Main, i.Branch) || merged(i.Branch) { // where git doesn't answer, open says so
		for _, b := range after {
			if b != i.Branch && hasBranch(i.Main, b) && !merged(b) {
				from, i.From = b, b
				break
			}
		}
	}
	os.Remove(i.Dir) // an empty folder in its place
	if err := i.open(from); err != nil {
		return err
	}
	if s, _ := git(i.Main, "config", baseKey(i.Branch)); s == "" {
		git(i.Main, "config", baseKey(i.Branch), i.Base)
	}
	if i.From != "" {
		i.Resumed = false
	}
	i.Brought, i.Kept, i.Lacks = bring(i.Main, i.Dir)
	i.Open = uncommitted(i.Main)
	for _, b := range taskBranches(i.Main, i.Base) {
		if b != i.Branch && b != i.From {
			i.Left = append(i.Left, b)
		}
	}
	return nil
}

// taskBranches is the branches of tasks with work that isn't in base.
func taskBranches(repo, base string) (out []string) {
	for b := range gitBranches(repo, "--no-merged=refs/heads/"+base) {
		if taskBranch.MatchString(b) {
			out = append(out, b)
		}
	}
	slices.Sort(out)
	return out
}

// innerLoose says what keeps the copy from being given to another task: work in a repository that isn't committed to the task's branch.
func (w workplace) innerLoose() error {
	for _, i := range w.inner() {
		if op := underWay(i.Dir); op != "" {
			return fmt.Errorf("a %s is under way in %s: finish it or undo it (git %s --abort) first", op, i.Dir, op)
		}
		if dirty, err := i.dirty(); err != nil {
			return err
		} else if dirty != "" {
			return fmt.Errorf("in %s there's work that isn't committed: commit it there on %s, or remove what isn't needed:\n%s", i.Dir, i.Branch, clip(dirty, 800))
		}
		in := func(b string) bool { return gitOK(i.Dir, "merge-base", "--is-ancestor", "HEAD", "refs/heads/"+b) }
		if !i.onBranch() && !in(i.Base) && !(hasBranch(i.Main, i.Branch) && in(i.Branch)) {
			return fmt.Errorf("%s isn't on %s, and its commits are only where it is now: bring them to %s, and switch to it", i.Dir, i.Branch, i.Branch)
		}
	}
	return nil
}

// kept is the commits that stay on the task's branch in the repository.
func (i workplace) kept() []Commit {
	cs, _ := i.keptOf()
	return cs
}

func (i workplace) keptOf() ([]Commit, error) {
	return commitsOf(i.Main, "refs/heads/"+i.Base+"..refs/heads/"+i.Branch, notTheirs(i.Main, i.Base)...)
}

// stays goes with what merging the project's own files says: GPT-6 Luna took "everything of yours is in main" for the repositories too, and
// reported so.
func (w workplace) stays() string {
	var say []string
	for _, i := range w.inner() {
		if n := len(i.kept()); n > 0 {
			say = append(say, fmt.Sprintf("%s in %s", plural(n, "commit"), i.Repo))
		}
	}
	if len(say) == 0 {
		return ""
	}
	return fmt.Sprintf(" That's about the project's own files only. NOT merged, and not to be: %s. That work stays on the branch %s there; say so in the report.", strings.Join(say, ", "), w.Branch)
}

// unnamed: the report doesn't say where the work in the repositories is; nobody would find it.
func (w workplace) unnamed(report string) error {
	var say []string
	for _, i := range w.inner() {
		if n := len(i.kept()); n > 0 && !(strings.Contains(report, i.name()) && strings.Contains(report, i.Branch)) {
			say = append(say, fmt.Sprintf("%s, the branch %s (%s)", i.name(), i.Branch, plural(n, "commit")))
		}
	}
	if len(say) == 0 {
		return nil
	}
	return fmt.Errorf("the work in the repositories stays on the task's branch there, and the report has to say so, with the names as they are: %s. Report again with that in it", strings.Join(say, "; "))
}

// tidyInner: the task is done. What it did in the repositories stays on its branches, the copy lets go of them.
func (w workplace) tidyInner() {
	for _, i := range w.inner() {
		if dirty, err := i.dirty(); err != nil || dirty != "" || underWay(i.Dir) != "" {
			continue // the next one parks it
		}
		if gitBranch(i.Dir) == i.Branch {
			if _, err := git(i.Dir, "switch", "-q", "--detach"); err != nil {
				log.Printf("copy %s: %v", i.Dir, err)
			}
		}
	}
	dropEmpty(w.Main, w.Branch)
	if err := bringHome(w.Main, w.Dir, ""); err != nil {
		log.Printf("copy %s: %v", w.Dir, err)
	}
}

// dropEmpty removes the branch from the repositories where nothing is on it.
func dropEmpty(main, branch string) {
	for _, i := range placeAt(main, 0, branch, "").all() {
		if has, _ := isBranch(i.Main, branch); !has {
			continue
		}
		kept, err := i.keptOf()
		cut, err2 := gitIs(i.Main, "rev-parse", "-q", "--verify", cutRef(branch))
		if err == nil && err2 == nil && len(kept) == 0 && !cut {
			git(i.Main, "branch", "-q", "-D", branch) // refused where it's checked out
		}
	}
}

// leaveInner frees the branch in every copy, with what isn't committed there.
func leaveInner(main, branch string) error {
	names := innerRepos(main)
	if branch == "" || len(names) == 0 {
		return nil
	}
	for _, n := range copiesOf(main) {
		for _, name := range names {
			dir := repoAt(copyDir(main, n), name)
			if !sameRepo(repoAt(main, name), dir) || gitBranch(dir) != branch && rebased(dir) != branch {
				continue
			}
			if err := park(dir); err != nil {
				return err
			}
			if _, err := git(dir, "switch", "-q", "--detach"); err != nil {
				return err
			}
		}
	}
	return nil
}

// parkInner commits what's unfinished in the copy's repositories to the branches they're on.
func parkInner(main, dir string) error {
	for _, name := range reposIn(dir) {
		if at := repoAt(dir, name); sameRepo(repoAt(main, name), at) {
			if err := park(at); err != nil {
				return err
			}
		}
	}
	return nil
}

// bringHome moves what isn't a worktree of the project's repositories out of the copy's repos/: a repository the task cloned there itself goes
// to the project's, where there's none of that name. With was, the copy is about to go: the rest is kept there.
func bringHome(main, dir, was string) error {
	in, _ := os.ReadDir(filepath.Join(dir, reposFolder))
	for _, e := range in {
		at, home := repoAt(dir, e.Name()), repoAt(main, e.Name())
		if sameRepo(home, at) {
			continue
		}
		own := false // not what's left of a worktree
		if st, err := os.Lstat(filepath.Join(at, ".git")); err == nil && st.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			own = gitHead(at) != ""
		}
		to := ""
		switch {
		case own && !there(home) && isAround(main):
			to = home
		case was != "":
			to = filepath.Join(was, reposFolder, e.Name())
		case there(home) && isRepo(home): // in the way of the project's own
			to = filepath.Join(wasDir(main), reposFolder, e.Name())
			if os.Remove(at) == nil { // empty
				continue
			}
		default:
			continue
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.Rename(at, to); err != nil {
			return err
		}
		log.Printf("copy %s: %s/%s moved to %s", dir, reposFolder, e.Name(), to)
	}
	return nil
}

// dropInner takes the repositories out of a copy that goes, the unfinished in them committed first.
func dropInner(main, dir, was string) error {
	if err := parkInner(main, dir); err != nil {
		return err
	}
	for _, name := range reposIn(dir) {
		repo, at := repoAt(main, name), repoAt(dir, name)
		if !sameRepo(repo, at) {
			continue
		}
		if err := keepChanged(repo, at, filepath.Join(was, reposFolder, name)); err != nil {
			return err
		}
		if err := keepRest(repo, at, filepath.Join(was, reposFolder, name)); err != nil {
			return err
		}
		if _, err := git(repo, "worktree", "remove", "--force", at); err != nil {
			return err
		}
	}
	return bringHome(main, dir, was)
}

// moveInner: the project and its copy are in new places.
func moveInner(main, dir string) {
	for _, name := range reposIn(dir) {
		if repo := repoAt(main, name); isRepo(repo) {
			if _, err := git(repo, "worktree", "repair", repoAt(dir, name)); err != nil {
				log.Printf("copy %s: %v", dir, err)
			}
		}
	}
}

func innerBuilds(dir string) (out []build) {
	for _, name := range reposIn(dir) {
		out = append(out, buildsIn(repoAt(dir, name))...)
	}
	return out
}

// landInner: `lunokod task land <repository>`, once the user has said that the work is to be merged there: on this computer only.
// No lock held.
func (c *Chat) landInner(id, name string) (string, error) {
	c.landMu.Lock()
	defer c.landMu.Unlock()
	c.mu.Lock()
	w, ok := c.workplaceOf(id)
	c.mu.Unlock()
	if !ok {
		return "", errors.New("this task works in the project's folder itself: merge there with git")
	}
	name = strings.TrimPrefix(name, reposFolder+"/")
	at := slices.IndexFunc(w.inner(), func(i workplace) bool { return i.name() == name })
	if at < 0 {
		return "", fmt.Errorf("there's no repository %s here: %s", name, strings.Join(innerRepos(w.Main), ", "))
	}
	i := w.inner()[at]
	l, err := land(i)
	if err != nil {
		return "", fmt.Errorf("in %s: %w", i.Repo, err)
	}
	if l.Head == "" {
		return "Everything of yours in " + i.Repo + " is in " + i.Base + " already." + l.said(), nil
	}
	log.Printf("chat %s: task %s: %d commits into %s of %s", c.meta.ID[:8], w.Branch, len(l.Commits), i.Base, i.Repo)
	c.mu.Lock()
	if c.todoAt(id) >= 0 {
		c.landedTogether(id, i.Repo, name+"/"+i.Base, l.Commits, nil)
		c.todosChanged()
	}
	c.mu.Unlock()
	out := fmt.Sprintf("Merged into %s of %s, on this computer only: %s. Nothing was sent to its server.", i.Base, i.Repo, plural(len(l.Commits), "commit"))
	return out + l.said(), nil
}

// ---- what's said of them ----

// innerNote is for a task's session in a copy.
func (w workplace) innerNote() string {
	in := w.Inner
	if in == nil {
		in = w.inner()
	}
	if len(in) == 0 {
		if isAround(w.Main) {
			return strings.TrimSpace(aroundEmpty)
		}
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "This project lies around clean repositories, in %s/. The project's own git is private: notes, tools and rules of the user's are there, and it's merged as said below. In your copy each repository is a worktree too, on the branch %s:", reposFolder, w.Branch)
	for _, i := range in {
		fmt.Fprintf(&b, "\n- %s, begun from %s", i.Repo, i.Base)
		if i.From != "" {
			fmt.Fprintf(&b, ", with the work of %s, which you continue and which isn't merged there", i.From)
		}
		if own := ownNotes(w.Dir, strings.TrimPrefix(i.Repo, reposFolder+"/")); len(own) > 0 {
			b.WriteString("; its instructions: " + strings.Join(own, ", "))
		}
		if i.Resumed {
			b.WriteString("; your earlier work is on it")
		}
		if i.Cut != "" {
			fmt.Fprintf(&b, "; you were cut off in the middle of a rebase or merge there, which is undone: git show %s", i.Cut)
		}
		for _, x := range []struct {
			what  string
			files []string
		}{{"brought from the project's folder, since git doesn't have them", i.Brought}, {"different here from there, left as they are", i.Kept}, {"there, but not here", i.Lacks}, {"not committed there, the user's own", i.Open}} {
			if len(x.files) > 0 {
				b.WriteString("; " + x.what + ": " + clip(strings.Join(x.files, ", "), 300))
			}
		}
		if len(i.Left) > 0 {
			b.WriteString("; work of other tasks, not merged there and not in yours: " + clip(strings.Join(i.Left, ", "), 300))
		}
	}
	b.WriteString("\n" + aroundRules)
	return b.String()
}

const aroundEmpty = "This project is made to lie around clean repositories, in " + reposFolder + "/, but none is there yet. lunokod repos says what's missing."

// aroundOwn is told to all agents: they read by themselves only what lies in the folder they work in or above it. Claude Code also takes a
// CLAUDE.md from deeper once it opens a file there, but no AGENTS.md; Codex and Antigravity take neither (docs/workshop.md).
const aroundOwn = `A repository's own instructions for agents aren't given to you by themselves, they lie deeper than the folder you work in. Before you change anything in one, read them: its CLAUDE.md and AGENTS.md, whichever it has, in its root and in the folders on the way to the files you change, and its CONTRIBUTING. Keep to them in that repository; but where they would have you push or open a pull request, what's said here goes first.`

// ownNotes are the instructions for agents in the root of a repository, by their paths from the project's folder.
func ownNotes(dir, name string) (out []string) {
	for _, f := range []string{"CLAUDE.md", ".claude/CLAUDE.md", "AGENTS.md"} {
		if i, err := os.Stat(filepath.Join(repoAt(dir, name), f)); err == nil && !i.IsDir() {
			out = append(out, reposFolder+"/"+name+"/"+f)
		}
	}
	return out
}

// withNotes are the repositories, each with where its instructions are.
func withNotes(dir string, names []string) string {
	var out []string
	for _, n := range names {
		if own := ownNotes(dir, n); len(own) > 0 {
			n += " (its instructions: " + strings.Join(own, ", ") + ")"
		}
		out = append(out, n)
	}
	return strings.Join(out, ", ")
}

const aroundRules = `What holds for the repositories in ` + reposFolder + `/, also where the rules below say otherwise:
- Nothing of the project's own goes into them: no notes, no tools, no private names, no word of Lunokod. Such things go into the project's folder.
- ` + aroundOwn + `
- Commit there by itself, on that branch, in the style of its log, without the "Task:" line that commits elsewhere get.
- Your work there stays on that branch. It isn't merged and isn't sent anywhere: no push, no pull or merge request: the user sends it from the task's page, if they want to. git fetch is fine. lunokod task merge and lunokod task land are for the project's own files; if you changed none, you need neither.
- If a repository has an address, leave what a request for review of your branch would say, in the language and manner of that repository: lunokod repos request <repository> --title "<title>", the text on standard input (what changed and why, how it was checked). It sends nothing. If branches there are named in some way of their own, add --branch <name>.
- Name in the report each repository you changed and its branch, as they're written here.
- Only if the user has said in so many words that it's to be merged there: git rebase its main branch in it, check, then lunokod task land <repository>. That's on this computer only.
- Another repository is needed: lunokod repos add <address>, also from here.`

// aroundInFolder is for a task that works in the project's folder itself.
const aroundInFolder = `This project lies around clean repositories, in ` + reposFolder + `/, each with its own git: %s. The project's own git is private. In a repository you change make a branch %s, commit only there, and at the end put the repository back on the branch it was on. ` + aroundRules

const aroundReads = `This project lies around clean repositories, in ` + reposFolder + `/, each with its own git: %s. Branches called t-… (older ones hgm-…) there are the work of tasks that isn't merged. ` + aroundOwn

// aroundChat is for the project's chat.
const aroundChat = `
This project lies around clean repositories, in ` + reposFolder + `/, each with its own git: %s. The project's own git is private.
- Nothing of the project's own goes into them: notes, tools, rules, plans and private names stay in the project's folder. Notes useful to all who work on that code belong in the repository.
- ` + aroundOwn + `
- What a task does in one stays there on a branch named after the task (t-…), not merged and not sent. lunokod repos lists these branches. A new task begins without them: one that builds on another's work is added with --after and its ID. More to be done in the same branch, after a review say: lunokod task answer <its ID>.
- Merge such a branch or delete it only when the user says so: here, with git, in ` + reposFolder + `/<name>.
- To send it to the repository's server for review (a pull or merge request) the user presses the button on the task's page; or, when they ask you: lunokod repos send <task> says what would go, and sends nothing; with --agreed, once they have said yes to that, it goes. Never push it yourself. The task is in review then; more to be done in it goes there with lunokod task answer, and the new commits are sent the same way.
- No right to write to a repository, and the user wants to send there all the same: a copy of theirs on the server, a fork. Making one is public, so ask first; then add it as a remote and set it as remote.pushDefault in that repository.`

// aroundNote is what the chat is told, "" in other projects. Caller holds c.mu.
func (c *Chat) aroundNote() string {
	dir := c.mainDir()
	if !isAround(dir) {
		return ""
	}
	if names := innerRepos(dir); len(names) > 0 {
		return fmt.Sprintf(aroundChat, withNotes(dir, names))
	}
	return "\n" + aroundEmpty
}

// aroundRepos is said with a task that has no copy.
func aroundRepos(t Todo, dir string, names []string) string {
	switch {
	case len(names) == 0:
		return ""
	case t.ReadOnly:
		return "\n\n" + fmt.Sprintf(aroundReads, withNotes(dir, names))
	}
	return "\n\n" + fmt.Sprintf(aroundInFolder, withNotes(dir, names), t.branch())
}

// ---- addresses ----

var (
	scpLink  = regexp.MustCompile(`^([\w.][\w.-]*@)?[\w.][\w.-]*:/?[^\s/:][^\s]*$`) // git@host:team/shop.git
	bareLink = regexp.MustCompile(`^[\w-]+(\.[\w-]+)+(:\d+)?/\S+$`)                 // host.com/team/shop
	// A page of the repository rather than the repository, as copied from a browser.
	pageLink = regexp.MustCompile(`^(/[^/]+/[^/]+)/(tree|blob|src|commits?|issues|pulls?|branches|releases|wiki)(/.*)?$`)
)

// repoLink makes what a person gives as a repository's address into what git takes: any server, or a folder on this computer.
func repoLink(s string) (string, error) {
	s = strings.Trim(strings.TrimSpace(s), "<>,;\"'")
	bad := fmt.Errorf("%q isn't a repository's address", clip(cleanLink(s), 200))
	if s == "" || strings.HasPrefix(s, "-") || strings.ContainsAny(s, "\x00\n\r\t") {
		return "", bad
	}
	if p := expandHome(s); filepath.IsAbs(p) {
		if !isRepo(p) && !gitOK(p, "rev-parse", "--git-dir") {
			return "", fmt.Errorf("%s isn't a git repository", tildePath(p))
		}
		return filepath.Clean(p), nil
	}
	if !strings.Contains(s, "://") {
		if bareLink.MatchString(s) {
			s = "https://" + s
		} else if scpLink.MatchString(s) {
			return s, nil
		} else {
			return "", bad
		}
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || strings.HasPrefix(u.Host, "-") || strings.Trim(u.Path, "/") == "" || !slices.Contains([]string{"https", "http", "ssh", "git"}, u.Scheme) {
		return "", bad
	}
	if u.Scheme == "https" || u.Scheme == "http" {
		u.RawQuery, u.Fragment = "", ""
		u.Path, _, _ = strings.Cut(u.Path, "/-/")
		if m := pageLink.FindStringSubmatch(u.Path); m != nil {
			u.Path = m[1]
		}
		u.Path, u.RawPath = strings.TrimRight(u.Path, "/"), ""
	}
	return u.String(), nil
}

var linkSecret = regexp.MustCompile(`(https?://)[^/\s@]+@`)

// cleanLink is the address without a name and a password in it: for the file, the log and the texts.
func cleanLink(s string) string { return linkSecret.ReplaceAllString(s, "$1") }

// repoName is the folder a repository gets by its address.
func repoName(link string) string {
	s := strings.TrimSuffix(strings.TrimRight(link, "/"), ".git")
	s = strings.TrimRight(s, "/")
	s = s[strings.LastIndexAny(s, "/:")+1:]
	s = strings.Trim(regexp.MustCompile(`[^A-Za-z0-9._-]+`).ReplaceAllString(s, "-"), "-._")
	return clip(s, 64)
}

// originOf is the repository's address, "" if it has none.
func originOf(repo string) string {
	s, _ := git(repo, "config", "--get", "remote.origin.url")
	return s
}

// goesOnFrom is the tasks whose conversation this one goes on in, the latest first. Caller holds c.mu.
func (c *Chat) goesOnFrom(t Todo) (keys []string) {
	if t.Room == "" {
		return nil
	}
	for _, d := range c.doneTodos { // the latest first
		if d.Room == t.Room && d.ID != t.ID && !d.Cancelled {
			keys = append(keys, d.Key)
		}
	}
	return keys
}

// ---- for the app ----

// projectRepos answers GET /api/projects/:name/repos: what the project lies around, and whether it might be worth making it such a
// one (hint): "shared", the folder is a repository that others work in; "several", it holds several and has no git.
func projectRepos(name string) (int, any) {
	dir, err := projectDir(name)
	if err != nil {
		return 404, errBody(err.Error())
	}
	type repo struct {
		Name     string   `json:"name"`
		URL      string   `json:"url,omitempty"`
		Branch   string   `json:"branch,omitempty"`   // tasks begin from it
		Branches []string `json:"branches,omitempty"` // of tasks, with work that isn't in it
		Missing  bool     `json:"missing,omitempty"`  // named in the file, not here
	}
	var out struct {
		Around bool   `json:"around,omitempty"`
		Repos  []repo `json:"repos"`
		Hint   string `json:"hint,omitempty"`
	}
	out.Repos = []repo{}
	if look(dir, 2*time.Second).State != lookThere {
		return 200, out
	}
	list, ok := readAround(dir)
	if out.Around = ok; !ok {
		out.Hint = aroundHint(dir)
		return 200, out
	}
	merged := mergedThere(name)
	for _, n := range reposIn(dir) {
		at := repoAt(dir, n)
		r := repo{Name: n, URL: cleanLink(originOf(at)), Branch: innerBase(at)}
		if r.Branch != "" {
			r.Branches = slices.DeleteFunc(taskBranches(at, r.Branch), func(b string) bool { return merged[n+" "+b] })
		}
		out.Repos = append(out.Repos, r)
	}
	for n, e := range list.Repos {
		if !there(repoAt(dir, n)) {
			out.Repos = append(out.Repos, repo{Name: n, URL: e.URL, Missing: true})
		}
	}
	slices.SortFunc(out.Repos, func(a, b repo) int { return strings.Compare(a.Name, b.Name) })
	return 200, out
}

// aroundHint goes by what git here knows, no server is asked: a repository that has an address and in whose latest commits most are others'.
func aroundHint(dir string) string {
	if !isRepo(dir) {
		n := 0
		for _, p := range subfolders(dir) {
			if !strings.HasPrefix(filepath.Base(p), ".") && isRepo(p) {
				n++
			}
		}
		if n > 1 {
			return "several"
		}
		return ""
	}
	if originOf(dir) == "" {
		return ""
	}
	name, _ := git(dir, "config", "user.name")
	email, _ := git(dir, "config", "user.email")
	if name == "" && email == "" {
		return ""
	}
	s, _ := git(dir, "log", "-n", "200", "--format=%an%x09%ae")
	all, mine := 0, 0
	for _, l := range lines(s) {
		all++
		if n, e, _ := strings.Cut(l, "\t"); strings.EqualFold(e, email) || strings.EqualFold(n, name) {
			mine++
		}
	}
	if all > 0 && mine*2 < all {
		return "shared"
	}
	return ""
}
