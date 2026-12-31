package main

// Taking a finished task's changes out of the project again, and putting them back (docs/projects-list.md, Undoing what a task changed).
// Another thing than cancelling a task (cancel.go), which is about one that isn't finished.
//
// It's one new commit on the branch the tasks are merged into, never a rewritten history: for each file the task changed, what each of its
// pieces of work did (task_changes.go) is taken back from the file as it is now, three ways, as git revert would. The commit is made in git's
// store alone, with no working folder, so that looking whether it goes costs nothing; then the branch and the project's folder move to it as
// with a task's landing (merging.go, move), and what isn't committed there stays.
//
// It has its place among the merges: not while a task has the turn to merge, or works in the project's folder itself. Asked for then, it's
// noted (Todo.Undoing) and done as soon as that's over (stepUndos).
//
// What doesn't come apart cleanly isn't touched at all: the user is told why, and can have the task's agent do it, in the task's own
// conversation. Its commits say so in their last line (undoesRe), which is how the server knows it was done.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
)

// UndoMark is one time the task's changes were taken out, or put back (Back).
type UndoMark struct {
	At      int64    `json:"at"`
	Back    bool     `json:"back,omitempty"`
	By      string   `json:"by,omitempty"` // byAgent, or "" for the server
	Commits []Commit `json:"commits"`      // that did it, the latest first
	Runs    int      `json:"runs"`         // how many goes at the task there were by then
}

// Undoing is one asked for and not done yet: it waits for its turn, the agent is at it, or it didn't go (Why).
type Undoing struct {
	At    int64  `json:"at"`
	Back  bool   `json:"back,omitempty"`
	Agent bool   `json:"agent,omitempty"`
	Why   string `json:"why,omitempty"` // undoPlan.Why
}

const byAgent = "agent" // TaskEvent.Who, UndoMark.By

// Why it can't be done here (undoPlan.Why).
const (
	undoNothing = "nothing" // none of it is in the project
	undoChanged = "changed" // others have changed the same lines since
	undoOpen    = "open"    // what isn't committed in the project's folder is in the same lines
	undoShared  = "shared"  // a commit of it is another task's too
	undoMixed   = "mixed"   // done in the project's folder itself, with commits among them that may be others'
	undoGone    = "gone"    // git no longer has some of its commits
	undoMany    = "many"    // so many that not all are known
	undoBusy    = "busy"    // somebody is in the middle of a merge there
)

// The last line of a commit that does it, whoever makes it.
var undoesRe = regexp.MustCompile(`(?mi)^\s*(Undoes|Returns):\s*(hgm-[a-z0-9]{6})\b`)

func undoTrailer(back bool, key string) string {
	if back {
		return "Returns: " + key
	}
	return "Undoes: " + key
}

// ---- what's to be reversed ----

// ownWork is what the task's goes, from the first-th on, brought into the project itself, the latest first.
func (t Todo) ownWork(first int) workOf {
	t.Runs = t.Runs[min(first, len(t.Runs)):]
	for _, w := range t.commitsOf() {
		if w.Repo == "." && w.Branch == "" {
			return w
		}
	}
	return workOf{Repo: "."}
}

// undone: its changes are out of the project; not if it was gone on with since, and brought something in again.
func (t Todo) undone() bool {
	n := len(t.Undos)
	return n > 0 && !t.Undos[n-1].Back && len(t.ownWork(t.Undos[n-1].Runs).Commits) == 0
}

// undoneAt is since when, 0 if they're there.
func (t Todo) undoneAt() int64 {
	if !t.undone() {
		return 0
	}
	return t.Undos[len(t.Undos)-1].At
}

// toReverse is what has to be taken back for its changes to go out of the project, or, once they're out, to be there again.
func (t Todo) toReverse() workOf {
	n := len(t.Undos)
	if n == 0 {
		return t.ownWork(0)
	}
	last := t.Undos[n-1]
	if t.undone() {
		return workOf{Repo: ".", Commits: last.Commits}
	}
	w := t.ownWork(last.Runs)
	if last.Back {
		w.Commits = append(slices.Clone(w.Commits), last.Commits...)
	}
	return w
}

// undoPlan is what it comes to, looked at anew each time.
type undoPlan struct {
	Back   bool
	Of     workOf
	Base   string // the branch
	From   string // where it is
	Tree   string // and what the project is to be
	Files  int
	Add    int
	Del    int
	Kept   []string // of the files: those where others' later work stays
	Why    string
	Clash  []string // files, or for undoShared the tasks
	Pushed bool     // what's to be taken back was sent to another repository already
}

// planUndo looks how it would go; with an error git couldn't say. shared: the keys of other tasks by the commits they have too.
func planUndo(t Todo, main string, shared map[string][]string) (undoPlan, error) {
	p := undoPlan{Back: t.undone(), Of: t.toReverse()}
	no := func(why string, clash ...string) (undoPlan, error) {
		p.Why, p.Clash = why, clash
		return p, nil
	}
	if len(p.Of.Commits) == 0 || !there(filepath.Join(main, ".git")) {
		return no(undoNothing)
	}
	part, err := changesIn(main, p.Of)
	if err != nil {
		return p, err
	}
	if part.Gone == len(p.Of.Commits) {
		return no(undoNothing)
	}
	if part.Gone > 0 {
		return no(undoGone)
	}
	bases := []string{mergeBase(main)}
	for _, r := range slices.Backward(t.Runs) {
		if b := r.base(); b != "" && !slices.Contains(bases, b) && hasBranch(main, b) {
			bases = append(bases, b)
		}
	}
	some := false
	for _, b := range bases {
		if b == "" {
			continue
		}
		switch n := missingIn(main, b, p.Of.Commits); {
		case n == 0:
			p.Base = b
		case n < len(p.Of.Commits):
			some = true
		}
		if p.Base != "" {
			break
		}
	}
	switch {
	case p.Base == "" && some:
		return no(undoGone)
	case p.Base == "":
		return no(undoNothing) // rewritten since, or on some other branch
	case p.Of.Cut:
		return no(undoMany)
	}
	if !p.Back {
		var with []string
		for _, c := range p.Of.Commits {
			for _, k := range shared[c.Hash] {
				if !slices.Contains(with, k) {
					with = append(with, k)
				}
			}
		}
		if len(with) > 0 {
			return no(undoShared, with...)
		}
		if t.mixed(main, p.Of.Commits) {
			return no(undoMixed)
		}
	}
	if p.From, err = git(main, "rev-parse", "-q", "--verify", "refs/heads/"+p.Base); err != nil {
		return p, err
	}
	r, err := reverse(main, p.From, part.Files)
	if err != nil {
		return p, err
	}
	if len(r.clash) > 0 {
		return no(undoChanged, r.clash...)
	}
	if len(r.changed) == 0 {
		return no(undoNothing)
	}
	p.Tree, p.Files, p.Kept = r.tree, len(r.changed), r.kept
	out, _ := asksGit(main, "", "diff-tree", "-r", "--numstat", "--no-renames", "--no-ext-diff", "--no-textconv", p.From, p.Tree)
	for l := range strings.Lines(out) {
		var add, del int
		fmt.Sscanf(l, "%d\t%d", &add, &del) // "-" for what isn't text
		p.Add, p.Del = p.Add+add, p.Del+del
	}
	remote, _ := asksGit(main, "", "for-each-ref", "--count=1", "--format=%(refname)", "--contains", p.Of.Commits[0].Hash, "refs/remotes")
	p.Pushed = strings.TrimSpace(remote) != ""
	return p.overOpen(t, main)
}

// overOpen: whether what isn't committed in the project's folder can stay on top of it. Nothing is changed there.
func (p undoPlan) overOpen(t Todo, main string) (undoPlan, error) {
	if op := underWay(main); op != "" && (gitBranch(main) == p.Base || rebased(main) == p.Base) {
		p.Why = undoBusy
		return p, nil
	}
	if gitBranch(main) != p.Base {
		return p, nil
	}
	aside, err := os.MkdirTemp("", "hegemon-undo")
	if err != nil {
		return p, err
	}
	defer os.RemoveAll(aside)
	l := landing{From: p.From, Head: p.Tree}
	if _, err := p.place(t, main, aside).joinOver(&l); err != nil {
		p.Why = undoOpen
		var meets *meetsOpen
		if errors.As(err, &meets) {
			p.Clash = meets.files
		} else {
			log.Printf("undo of %s: %v", t.Key, err)
		}
	}
	return p, nil
}

// place is for merging.go: there's no copy, git works in the project's folder, and what meets there is put aside.
func (p undoPlan) place(t Todo, main, aside string) workplace {
	return workplace{Main: main, Dir: main, Base: p.Base, Branch: undoTrailer(p.Back, t.Key), Join: aside}
}

// missingIn is how many of the commits the branch doesn't have.
func missingIn(dir, branch string, cs []Commit) int {
	n := 0
	for _, c := range cs {
		if !gitOK(dir, "merge-base", "--is-ancestor", c.Hash, "refs/heads/"+branch) {
			n++
		}
	}
	return n
}

// mixed: a go in the project's folder itself noted every commit made there meanwhile, the user's own too. Only those that name the task are
// surely its.
func (t Todo) mixed(main string, cs []Commit) bool {
	for _, r := range t.Runs {
		for _, p := range r.Repos {
			if p.Path != "." || p.Copy > 0 {
				continue
			}
			for _, c := range p.Commits {
				if !slices.Contains(cs, c) {
					continue
				}
				body, err := git(main, "show", "-s", "--format=%B", c.Hash)
				if err != nil || !slices.ContainsFunc(taskTrailer.FindAllStringSubmatch(body, -1), func(m []string) bool { return strings.EqualFold(m[1], t.Key) }) {
					return true
				}
			}
		}
	}
	return false
}

type reversed struct {
	tree    string
	changed []string // files
	kept    []string // of them, those with others' later work in them
	clash   []string // where it doesn't come apart; then there's no tree
}

// reverse takes the pieces of work out of the project as it is at the commit. Only git's store is written to.
func reverse(dir, at string, files []touched) (r reversed, err error) {
	out, ok := asksGitFor(30*time.Second, dir, "", "ls-tree", "-r", "-z", "--full-tree", at)
	if !ok {
		return r, errNoGit
	}
	have := map[string]blobAt{}
	for _, x := range nulls(out) {
		if about, name, _ := strings.Cut(x, "\t"); name != "" {
			if f := strings.Fields(about); len(f) == 3 {
				have[name] = blobAt{f[0], f[2]}
			}
		}
	}
	var index bytes.Buffer
	for _, f := range files {
		is, there := have[f.Path]
		if !there {
			is = blobAt{}
		}
		was, joined := is, false
		clean := true
		for _, p := range slices.Backward(f.pieces) {
			var j bool
			if is, j, clean, err = takeBack(dir, is, p.new, p.old); err != nil {
				return r, err
			} else if !clean {
				break
			}
			joined = joined || j
		}
		switch {
		case !clean:
			r.clash = append(r.clash, f.Path)
		case !is.is(was):
			r.changed = append(r.changed, f.Path)
			if joined {
				r.kept = append(r.kept, f.Path)
			}
			if is.none() {
				fmt.Fprintf(&index, "0 %s\t%s\x00", strings.Repeat("0", len(was.id)), f.Path)
			} else {
				fmt.Fprintf(&index, "%s %s\t%s\x00", is.mode, is.id, f.Path)
			}
		}
	}
	if len(r.clash) > 0 || len(r.changed) == 0 {
		return r, nil
	}
	tmp, err := os.MkdirTemp("", "hegemon-undo")
	if err != nil {
		return r, err
	}
	defer os.RemoveAll(tmp)
	with := func(in []byte, args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(tmp, "index"), "LC_ALL=C")
		cmd.Stdin = bytes.NewReader(in)
		out, err := cmd.Output()
		if err != nil {
			err = fmt.Errorf("git %s: %w", args[0], err)
		}
		return strings.TrimSpace(string(out)), err
	}
	if _, err = with(nil, "read-tree", at); err != nil {
		return r, err
	}
	if _, err = with(index.Bytes(), "update-index", "-z", "--index-info"); err != nil {
		return r, err
	}
	tree, err := with(nil, "write-tree")
	if err != nil {
		return r, err
	}
	// A file put back where there's a folder now, or the other way round, takes others' files with it.
	names, err := git(dir, "diff-tree", "-r", "--name-only", "--no-renames", "-z", at, tree)
	if err != nil {
		return r, err
	}
	for _, n := range nulls(names) {
		if !slices.Contains(r.changed, n) {
			r.clash = append(r.clash, n)
		}
	}
	if len(r.clash) == 0 {
		r.tree = tree
	}
	return r, nil
}

// is: the same, or neither is there.
func (b blobAt) is(o blobAt) bool { return b.none() && o.none() || b.mode == o.mode && b.id == o.id }

// takeBack is the file as it is with one piece of work, which made to of from, taken out of it. joined: others have changed it since.
func takeBack(dir string, is, to, from blobAt) (out blobAt, joined, clean bool, err error) {
	switch {
	case is.is(to):
		return from, false, true, nil
	case is.is(from):
		return is, false, true, nil
	case is.none() || to.none() || from.none():
		return is, false, false, nil
	}
	plain := func(b blobAt) bool { return strings.HasPrefix(b.mode, "100") }
	if !plain(is) || !plain(to) || !plain(from) {
		return is, false, false, nil
	}
	out = is
	if is.mode == to.mode {
		out.mode = from.mode
	}
	switch {
	case to.id == from.id, is.id == from.id:
		return out, true, true, nil
	case is.id == to.id:
		out.id = from.id
		return out, true, true, nil
	}
	var texts [3][]byte
	for i, b := range []blobAt{is, to, from} {
		if blobSize(dir, b) > blobMost {
			return is, false, false, nil
		}
		if texts[i], err = gitBytes(dir, nil, "cat-file", "blob", b.id); err != nil {
			return is, false, false, err
		}
	}
	then, clean := joinTexts(texts[0], texts[1], texts[2])
	if !clean {
		return is, false, false, nil
	}
	id, err := gitBytes(dir, then, "hash-object", "-w", "--stdin")
	out.id = strings.TrimSpace(string(id))
	return out, true, true, err
}

// ---- doing it ----

// commit is the plan as a commit on top of where the branch is.
func (p undoPlan) commit(t Todo, main string) (string, error) {
	subject, does := `Undo "`+clip(oneLine(t.name()), 100)+`"`, "Takes out of the project what the task changed"
	if p.Back {
		subject, does = `Bring back "`+clip(oneLine(t.name()), 100)+`"`, "Puts back what the task changed and was taken out"
	}
	var of []string
	for _, c := range slices.Backward(p.Of.Commits) {
		of = append(of, c.Hash)
	}
	args := []string{"commit-tree", p.Tree, "-p", p.From, "-m", subject, "-m", does + ", at the user's word: reverses " + strings.Join(of, ", ") + ".", "-m", undoTrailer(p.Back, t.Key)}
	head, err := git(main, args...)
	if err != nil { // git doesn't know who the user is
		head, err = git(main, append([]string{"-c", "user.name=Hegemon", "-c", "user.email=hegemon@localhost"}, args...)...)
	}
	return head, err
}

// undoCommit is one in the branch that did it already, though the task doesn't know: the server ended right then.
func (t Todo) undoCommit(main, base string, back bool) *Commit {
	out, _ := git(main, "log", "-n", "1", "--fixed-strings", "--grep="+undoTrailer(back, t.Key), "--format=%h%x09%s", "refs/heads/"+base)
	for _, c := range parseCommits(out) {
		if !slices.ContainsFunc(t.Undos, func(m UndoMark) bool { return slices.Contains(m.Commits, c) }) {
			return &c
		}
	}
	return nil
}

// undoFree: no task is merging, or works in the project's folder itself. Caller holds c.mu.
func (c *Chat) undoFree() bool {
	return c.inFolder() == nil && !slices.ContainsFunc(c.auto().Jobs, func(j Job) bool { return j.Merge == mergeNow })
}

func (t *Todo) undoWaits() bool {
	return t.Done > 0 && t.Undoing != nil && !t.Undoing.Agent && t.Undoing.Why == ""
}

// undoAhead: one waits for the turn, and goes before the next task that wants to merge: it takes a moment. Caller holds c.mu.
func (c *Chat) undoAhead() bool {
	return slices.ContainsFunc(c.doneTodos, func(t Todo) bool { return t.undoWaits() })
}

// stepUndos does those that waited, once they can be done. No lock held but autoMu.
func (c *Chat) stepUndos() {
	c.mu.Lock()
	var ids []string
	if !c.deleted && c.undoFree() {
		for _, t := range slices.Backward(c.doneTodos) {
			if t.undoWaits() {
				ids = append(ids, t.ID)
			}
		}
	}
	c.mu.Unlock()
	for _, id := range ids {
		if why := c.undoNow(id); why != "" {
			c.mu.Lock()
			if t := c.anyTask(id); t != nil && t.undoWaits() {
				u := *t.Undoing
				u.Why = why
				t.Undoing = &u
				c.notifyTask("undo", *t, notUndoneWord(u.Back), russian(notUndoneWord(u.Back)))
				c.todosChanged()
			}
			c.mu.Unlock()
		}
	}
}

func notUndoneWord(back bool) string {
	if back {
		return "The changes couldn't be put back cleanly. Nothing was touched"
	}
	return "The changes couldn't be taken out cleanly. Nothing was touched"
}

// undoNow does what's noted in the task, if it's its turn: "" and it's done, or still waits; else why it can't be. No lock held.
func (c *Chat) undoNow(id string) (why string) {
	c.landMu.Lock()
	defer c.landMu.Unlock()
	c.mu.Lock()
	t, main, shared, ok := c.undoLook(id)
	free := c.undoFree()
	c.mu.Unlock()
	if !ok || !t.undoWaits() || !free {
		return ""
	}
	if t.undone() != t.Undoing.Back { // it's so already
		c.undoOver(id, nil)
		return ""
	}
	p, err := planUndo(t, main, shared)
	if err != nil {
		log.Printf("chat %s: undo of %s: %v", c.meta.ID[:8], t.Key, err)
		return undoBusy
	}
	if p.Why == undoNothing && p.Base != "" {
		if was := t.undoCommit(main, p.Base, p.Back); was != nil {
			c.undoOver(id, []Commit{*was})
			return ""
		}
	}
	if p.Why != "" {
		return p.Why
	}
	head, err := p.commit(t, main)
	if err == nil {
		err = p.land(t, main, head)
	}
	if err != nil {
		log.Printf("chat %s: undo of %s: %v", c.meta.ID[:8], t.Key, err)
		var meets *meetsOpen
		if errors.As(err, &meets) {
			return undoOpen
		}
		return undoBusy
	}
	done, _ := git(main, "log", "-1", "--format=%h%x09%s", head)
	log.Printf("chat %s: task %s: its changes are %s", c.meta.ID[:8], t.Key, map[bool]string{false: "taken out", true: "put back"}[p.Back])
	c.undoOver(id, parseCommits(done))
	return ""
}

func (p undoPlan) land(t Todo, main, head string) error {
	folderMu.Lock()
	defer folderMu.Unlock()
	left, err := pickUp(main)
	if len(left) > 0 {
		log.Print(leftText(left))
	}
	if err != nil {
		return err
	}
	aside, err := os.MkdirTemp("", "hegemon-undo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(aside)
	return p.place(t, main, aside).move(&landing{From: p.From, Head: head})
}

// undoOver notes it in the task and tells the chat. No commits: there was nothing to do. No lock held.
func (c *Chat) undoOver(id string, commits []Commit) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.anyTask(id)
	if t == nil || t.Undoing == nil {
		return
	}
	back := t.Undoing.Back
	t.Undoing = nil
	if len(commits) > 0 {
		c.noteUndo(t, back, "", commits)
	}
	c.todosChanged()
}

// noteUndo: caller holds c.mu.
func (c *Chat) noteUndo(t *Todo, back bool, by string, commits []Commit) {
	t.Undos = append(slices.Clone(t.Undos), UndoMark{time.Now().UnixMilli(), back, by, commits, len(t.Runs)})
	kind, news := evUndone, newsUndone
	if back {
		kind, news = evReturned, newsReturned
	}
	var hashes []string
	for _, x := range commits {
		hashes = append(hashes, x.Hash)
	}
	t.event(kind, strings.Join(hashes, ", "))
	t.Events[len(t.Events)-1].Who = by
	text := strings.Join(hashes, ", ")
	if !back {
		if next := c.builtOn(*t); len(next) > 0 {
			text += ". These go on from it, and may need what's gone now: " + keysAndNames(next)
		}
		var asked []string
		for _, l := range t.For {
			if x, ok := linkByID(l); ok && x.Kind == linkNeed && !slices.Contains(asked, x.From.Name) {
				asked = append(asked, x.From.Name)
			}
		}
		if len(asked) > 0 {
			text += ". It had been asked for by the project " + strings.Join(asked, ", ") + ", which hasn't been told: hegemon task ask there, if they count on it"
		}
	}
	c.tell(news, *t, text)
}

func keysAndNames(ts []Named) string {
	var out []string
	for _, t := range ts {
		out = append(out, fmt.Sprintf("%s %q", t.Key, clip(oneLine(t.Name), 80)))
	}
	return strings.Join(out, ", ")
}

// undoneByAgent looks, as a go at the task ends, whether its commits took the changes out or put them back. Caller holds c.mu.
func (c *Chat) undoneByAgent(t *Todo) {
	asked := t.Undoing
	t.Undoing = nil
	if len(t.Runs) == 0 || asked == nil && len(t.Runs) == 1 { // nothing of it was there before
		return
	}
	main := c.mainDir()
	var last UndoMark
	for _, p := range t.Runs[len(t.Runs)-1].Repos {
		if p.Path != "." {
			continue
		}
		for _, x := range p.Commits { // the latest first
			body, _ := git(main, "show", "-s", "--format=%B", x.Hash)
			for _, m := range undoesRe.FindAllStringSubmatch(body, -1) {
				if back := strings.EqualFold(m[1], "Returns"); strings.EqualFold(m[2], t.Key) && (len(last.Commits) == 0 || last.Back == back) {
					last.Back, last.Commits = back, append(last.Commits, x)
					break
				}
			}
		}
	}
	if len(last.Commits) > 0 {
		c.noteUndo(t, last.Back, byAgent, last.Commits)
	}
}

// builtOn is the tasks that go on from this one, one after another, and are still to be done or have changed something. Caller holds c.mu.
func (c *Chat) builtOn(t Todo) (out []Named) {
	in := map[string]bool{t.ID: true}
	for more := true; more; {
		more = false
		for _, list := range [][]Todo{c.todos, c.doneTodos} {
			for _, o := range list {
				if in[o.ID] || o.Cancelled {
					continue
				}
				from := ""
				if c.todoAt(o.ID) >= 0 {
					if p := c.continues(o.ID); p != nil {
						from = p.ID
					}
				}
				if from == "" && o.Continues != nil {
					from = o.Continues.ID
				}
				if !in[from] {
					continue
				}
				in[o.ID], more = true, true
				if o.Done == 0 || !o.undone() && len(o.ownWork(0).Commits) > 0 {
					out = append(out, Named{o.Key, clip(o.name(), 200)})
				}
			}
		}
	}
	return out
}

// undoLook is what a look at it needs from the chat: the task and which others have the same commits. Caller holds c.mu.
func (c *Chat) undoLook(id string) (t Todo, main string, shared map[string][]string, ok bool) {
	x := c.anyTask(id)
	if x == nil || c.deleted {
		return t, "", nil, false
	}
	shared = map[string][]string{}
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for _, o := range list {
			if o.ID == id {
				continue
			}
			for _, r := range o.Runs {
				for _, p := range r.Repos {
					for _, k := range p.Commits {
						if p.Path == "." && !slices.Contains(shared[k.Hash], o.Key) {
							shared[k.Hash] = append(shared[k.Hash], o.Key)
						}
					}
				}
			}
		}
	}
	return x.own(), c.mainDir(), shared, true
}

// ---- the calls ----

// undoView answers GET /api/chats/:id/undo?todo=: what would happen, before the user decides.
func undoView(chat string, q url.Values) (int, any) {
	c := getChat(chat)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	t, main, shared, ok := c.undoLook(q.Get("todo"))
	if !ok {
		c.mu.Unlock()
		return 404, errBody("No such task")
	}
	out := struct {
		Back   bool     `json:"back,omitempty"`   // they're out: it's about putting them back
		Why    string   `json:"why,omitempty"`    // it can't be done here
		Files  int      `json:"files,omitempty"`  // that change, and the lines put in and taken out
		Add    int      `json:"add,omitempty"`    //
		Del    int      `json:"del,omitempty"`    //
		Kept   []string `json:"kept,omitempty"`   // files where others' later work stays
		Clash  []string `json:"clash,omitempty"`  // files in the way, or the tasks it shares commits with
		Pushed bool     `json:"pushed,omitempty"` // it was sent to another repository already
		After  *Named   `json:"after,omitempty"`  // it's done once this one is over
		Next   []Named  `json:"next,omitempty"`   // tasks that go on from it
		Left   []string `json:"left,omitempty"`   // repositories where its work stays on a branch
	}{}
	if !c.undoFree() {
		if m := c.mergeAfter(); m != nil {
			out.After = &Named{m.Key, m.name()}
		}
	}
	if !t.undone() {
		out.Next = c.builtOn(t)
	}
	c.mu.Unlock()
	if t.Done == 0 || t.Cancelled {
		return 409, errBody(notFinished)
	}
	p, status, why := rootAt(main)
	if p == nil {
		return status, why
	}
	p.root.Close()
	plan, err := planUndo(t, main, shared)
	if err != nil {
		log.Printf("undo of %s: %v", t.Key, err)
		return 500, errBody(errNoGit.Error())
	}
	out.Back, out.Why, out.Files, out.Add, out.Del, out.Pushed = plan.Back, plan.Why, plan.Files, plan.Add, plan.Del, plan.Pushed
	out.Kept, out.Clash = plan.Kept[:min(len(plan.Kept), 50)], plan.Clash[:min(len(plan.Clash), 50)]
	for _, w := range t.commitsOf() {
		if w.Repo != "." && !slices.Contains(out.Left, w.Repo) {
			out.Left = append(out.Left, w.Repo)
		}
	}
	return 200, out
}

const (
	notFinished = "The task isn't finished"
	undoStale   = "It can't be done as it was shown: the project has changed meanwhile. Nothing was touched"
)

// undoTodo: POST /api/chats/:id/undotodo {id, back}: the task's changes go out of the project, or with back into it again. {id, back, agent, text,
// client_id}: its agent does it, text is what the user says to it. {id, drop}: not after all, while it waits.
func undoTodo(id string, body json.RawMessage) (int, any) {
	var in struct {
		ID       string `json:"id"`
		Back     bool   `json:"back"`
		Agent    bool   `json:"agent"`
		Drop     bool   `json:"drop"`
		Text     string `json:"text"`
		ClientID string `json:"client_id"`
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	if !serving.TryRLock() {
		return 503, errBody("The server is restarting. Try again in a moment")
	}
	defer serving.RUnlock()
	state := func(s string) (int, any) { return 200, map[string]string{"state": s} }

	c.mu.Lock()
	t := c.anyTask(in.ID)
	switch {
	case t == nil:
		c.mu.Unlock()
		return 404, errBody("No such task")
	case in.Agent && in.ClientID != "" && t.AnswerID == in.ClientID: // the same request again
		c.mu.Unlock()
		return state("agent")
	case t.Done == 0 || t.Cancelled:
		c.mu.Unlock()
		return 409, errBody(notFinished)
	case in.Drop:
		t.Undoing = nil
		c.todosChanged()
		c.mu.Unlock()
		go c.autoStep() // one may have waited behind it to merge
		return state("dropped")
	case t.undone() != in.Back:
		t.Undoing = nil
		c.todosChanged()
		c.mu.Unlock()
		return state("done")
	}
	t.Undoing = &Undoing{At: time.Now().UnixMilli(), Back: in.Back, Agent: in.Agent}
	free := c.undoFree()
	if free && !in.Agent { // done in a moment: kept in case the server ends right then, but no word of waiting flashes in the app
		c.saveTasks()
	} else {
		c.todosChanged()
	}
	c.mu.Unlock()

	forget := func() {
		c.mu.Lock()
		if t := c.anyTask(in.ID); t != nil && t.Done > 0 {
			t.Undoing = nil
			c.todosChanged()
		}
		c.mu.Unlock()
	}
	if in.Agent {
		text := cmp.Or(strings.TrimSpace(in.Text), map[bool]string{false: "Take out of the project what this task changed.", true: "Put back into the project what this task changed."}[in.Back])
		status, resp := answerTask(id, in.ID, messageIn{Text: text, ClientID: in.ClientID})
		if status != 200 {
			forget()
			return status, resp
		}
		return state("agent")
	}
	if !free {
		return state("waits")
	}
	if why := c.undoNow(in.ID); why != "" {
		forget()
		return 409, errBody(undoStale)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if t := c.anyTask(in.ID); t != nil && t.Undoing != nil { // a task got the turn to merge this very moment
		c.todosChanged()
		return state("waits")
	}
	return state("done")
}

// ---- what the agents are told ----

// undoNote is for the task's own session as it goes on: how it stands with its changes, or that it's to undo them itself.
func (t Todo) undoNote() string {
	var hashes []string
	for _, x := range t.toReverse().Commits {
		hashes = append(hashes, x.Hash)
	}
	of := strings.Join(hashes, ", ")
	if u := t.Undoing; u != nil && u.Agent {
		what, how := "taken out of the project again, and only that", "Reverse them (git revert, the latest first, or by hand where that doesn't go), so that what others have done since stays and works."
		if u.Back {
			what, how = "back in the project: it had been taken out, and is wanted after all", "They are the ones that took it out: reverse them (git revert, or by hand where that doesn't go), so that what others have done since stays and works."
		}
		return fmt.Sprintf(" What the user wants now: what this task changed is to be %s. The app couldn't do it cleanly by itself. The commits it's about, the latest first: %s. %s Look first what later work relies on it; if something would break that can't be put right within this, report the task as blocked and say what. End the message of each commit that does it with the line %q, beside the line with the task's ID: by that line the app knows that it's done. Never rewrite the history. In the report say what is back as it was, and what isn't: what had been installed, deployed or sent out.",
			what, of, how, undoTrailer(u.Back, t.Key))
	}
	if t.undone() {
		return fmt.Sprintf(" After you had finished it, the user had its changes taken out of the project again (commit %s): they aren't there now. If they're wanted again, reverse that commit (git revert %s), ending the message of the new one with the line %q.", of, of, undoTrailer(true, t.Key))
	}
	return ""
}

// undoneBefore is for a session that goes on from tasks whose changes are out of the project. Caller holds c.mu.
func (c *Chat) undoneBefore(t Todo) string {
	var out []Named
	for _, o := range c.doneTodos {
		if o.ID != t.ID && o.Room != "" && o.Room == t.Room && o.undone() {
			out = append(out, Named{o.Key, o.name()})
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "Done in this session before, and taken out of the project again by the user since: " + keysAndNames(out) + ". Don't count on those changes, and don't put them back unless the task asks for it."
}
