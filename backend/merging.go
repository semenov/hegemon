package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// How the work of tasks done in copies of the project (copies.go) gets into main: one task at a time has the
// turn to merge, brings its branches up to date itself, and lands, which gives the turn to the next. What is installed or
// deployed then goes beside the merges, unless the task keeps the turn for it (land --hold).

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
		if has, err := gitIs(w.Dir, "rev-parse", "-q", "--verify", ref); err != nil { // the branch goes by what's said here
			return err
		} else if !has {
			continue
		}
		if in, err := gitIs(w.Dir, "merge-base", "--is-ancestor", ref, w.Base); err != nil {
			return err
		} else if !in {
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
	Staged     bool     // the index had some of them, and those versions are in Was too, in stagedFolder
	Left       []string // what an earlier landing, cut off, couldn't put back by itself (landing_cut.go)
}

// said is for the task's session, after what was merged.
func (l landing) said() string {
	out := ""
	if len(l.Over) > 0 {
		out = fmt.Sprintf(" In the project's folder there were uncommitted changes in files you changed too: %s. They're there still, uncommitted, on top of your work; as they were before: %s.", strings.Join(l.Over, ", "), l.Was)
		if l.Staged {
			out += fmt.Sprintf(" What was staged of them (git add) is staged still, on top of your work too; as it was: %s.", filepath.Join(l.Was, stagedFolder))
		}
	}
	if len(l.Left) > 0 {
		out += " " + leftText(l.Left)
	}
	return out
}

// land moves main forward to what's checked in the copy, and the project's folder with it. What isn't committed there stays,
// uncommitted: where the task has changed the same files, on top of its work (joinOver).
func land(w workplace) (landing, error) {
	folderMu.Lock()
	defer folderMu.Unlock()
	left, err := pickUp(w.Main)
	if err != nil {
		return landing{}, fmt.Errorf("an earlier merge was cut off halfway, and the project's folder can't be put right yet: %w. Land again in a minute; if it stays so, report the task as blocked", err)
	}
	l, err := landNow(w)
	if err != nil && len(left) > 0 {
		err = fmt.Errorf("%w\n%s", err, leftText(left))
	}
	l.Left = left
	return l, err
}

func landNow(w workplace) (l landing, err error) {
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
	if s, err := git(w.Dir, "log", "--format=%s", base+".."+head); err != nil {
		return l, err
	} else if slices.Contains(strings.Split(s, "\n"), wipSubject) {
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

// gitWaits: someone may be running git there this moment.
func gitWaits(dir string, args ...string) error {
	for try := 0; ; try++ {
		_, err := git(dir, args...)
		if err == nil || try == 5 || !strings.Contains(err.Error(), ".lock") {
			return err
		}
		time.Sleep(time.Second)
	}
}

// checkedOut is the folder that has the branch checked out, "" if none is there.
func checkedOut(main, branch string) string {
	out, _ := git(main, "worktree", "list", "--porcelain", "-z")
	at := ""
	for _, l := range strings.Split(out, "\x00") {
		if dir, ok := strings.CutPrefix(l, "worktree "); ok {
			at = dir
		} else if l == "branch refs/heads/"+branch && isDir(at) {
			return at
		}
	}
	return ""
}

func (w workplace) move(l *landing) error {
	if op := underWay(w.Main); op != "" && (gitBranch(w.Main) == w.Base || rebased(w.Main) == w.Base) {
		return fmt.Errorf("a %s is under way in the project's folder, by the user or the chat: %s can't move until it's over. Leave it to them, wait some minutes and land again; if it's still there after half an hour, report the task as blocked", op, w.Base)
	}
	if on, err := branchOf(w.Main); err != nil {
		return err
	} else if on != w.Base { // the folder is on another branch: only main moves
		if at := checkedOut(w.Main, w.Base); at != "" { // with the folder that has it: else the next commit there would take the task's work out again
			if err := gitWaits(at, "-c", "merge.autoStash=false", "merge", "-q", "--ff-only", "--no-autostash", "--no-overwrite-ignore", l.Head); err != nil {
				return fmt.Errorf("%s stays where it was. It's checked out in another folder, %s, and can't move there: leave that folder to the user and report the task as blocked, naming it. %v", w.Base, at, err)
			}
			return nil
		}
		_, err := git(w.Main, "update-ref", "-m", "hegemon: "+w.Branch, "refs/heads/"+w.Base, l.Head, l.From)
		return err
	}
	over, err := w.joinOver(l)
	if err != nil {
		return err
	}
	undo := func() {
		for i := range over {
			if err := over[i].back(w.Main, l.Was); err != nil {
				log.Printf("copy %s: %s: %v", w.Dir, over[i].File, err)
			}
		}
		os.Remove(filepath.Join(l.Was, cutFile))
	}
	if len(over) > 0 {
		l.Was = wasDir(w.Main)
		if err := noteCut(w, *l, over); err != nil {
			return err
		}
		for i := range over {
			o := &over[i]
			if err := o.aside(w.Main, l.Was); err != nil {
				undo()
				return fmt.Errorf("%s stays where it was, and so does all in the project's folder: %w", w.Base, err)
			}
			if !o.Same || o.Stay {
				l.Over = append(l.Over, o.File)
			}
			l.Staged = l.Staged || o.Stay
		}
	}
	if err := w.forward(l); err != nil {
		if len(over) > 0 {
			undo()
		}
		if errors.Is(err, errGitLate) {
			return fmt.Errorf("%s stays where it was, and the project's folder is as it was: git hung in the middle of the merge. Land again; if it hangs once more, look which hook or filter of the project it is, and report the task as blocked with that. %w", w.Base, err)
		}
		return inTheWay(w.Base, err)
	}
	for _, o := range over {
		if err := o.onTop(w.Main); err != nil {
			log.Printf("copy %s: %v", w.Dir, err)
			l.Over = append(l.Over, fmt.Sprintf("(%s couldn't be written, %v: put it back from %s)", o.File, err, l.Was))
		}
		if err := o.stage(w.Main); err != nil {
			log.Printf("copy %s: %v", w.Dir, err)
			l.Over = append(l.Over, fmt.Sprintf("(what was staged of %s couldn't be staged again, %v: it's in %s)", o.File, err, filepath.Join(l.Was, stagedFolder)))
		}
	}
	if len(over) > 0 {
		os.Remove(filepath.Join(l.Was, cutFile))
	}
	os.RemoveAll(w.joinDir())
	return nil
}

// forward moves the project's folder to the task's work, all of it or nothing: a git that's stopped in the middle, with some files
// written already, leaves the folder as it was.
func (w workplace) forward(l *landing) error {
	list, err := git(w.Main, "diff", "--name-only", "--no-renames", "-z", l.From, l.Head)
	if err != nil {
		return err
	}
	files := nulls(list)
	kept, err := os.MkdirTemp("", "hegemon-land")
	if err != nil {
		return err
	}
	defer os.RemoveAll(kept)
	was := map[string]bool{}
	for _, f := range files { // nothing uncommitted is in them: that's aside already
		st, err := os.Lstat(filepath.Join(w.Main, f))
		if err != nil || st.IsDir() {
			continue
		}
		if err := copyFile(filepath.Join(w.Main, f), filepath.Join(kept, f), st); err != nil {
			return err
		}
		was[f] = true
	}
	err = gitWaits(w.Main, "-c", "merge.autoStash=false", "merge", "-q", "--ff-only", "--no-autostash", "--no-overwrite-ignore", l.Head)
	if !errors.Is(err, errGitLate) {
		return err
	}
	head, err2 := headOfRepo(w.Main)
	if err2 != nil {
		return fmt.Errorf("%w; and whether it had moved can't be seen: %v", err, err2)
	}
	if head == l.Head { // it was through, and only a hook after it hung
		log.Printf("copy %s: merged, and something git ran after that was stopped", w.Dir)
		return nil
	}
	if e := setBack(w.Main, l.From, files); e != nil {
		err = fmt.Errorf("%w; %v", err, e)
	}
	aside, others := wasDir(w.Main), []string{}
	spare := func(f string) bool { // it hung for minutes: what's neither as it was nor the task's, somebody may have written meanwhile
		at := filepath.Join(w.Main, f)
		if st, e := os.Lstat(at); e != nil || st.IsDir() {
			return true
		}
		if now, e := os.ReadFile(at); e == nil {
			if its, e := gitBytes(w.Main, nil, "cat-file", "blob", l.Head+":"+f); e == nil && bytes.Equal(now, its) {
				return true
			}
		}
		if e := put(at, filepath.Join(aside, f)); e != nil {
			err = fmt.Errorf("%w; %s is left as it is now: %v", err, f, e)
			return false
		}
		others = append(others, f)
		return true
	}
	for _, f := range files { // first those that are new: one may stand where another had a folder
		if st, e := os.Lstat(filepath.Join(w.Main, f)); was[f] || e != nil || st.IsDir() || !spare(f) {
			continue
		}
		os.Remove(filepath.Join(w.Main, f))
		for up := filepath.Dir(f); up != "." && os.Remove(filepath.Join(w.Main, up)) == nil; up = filepath.Dir(up) { // folders made for it, empty now
		}
	}
	for _, f := range files {
		if at := filepath.Join(w.Main, f); was[f] && !sameText(at, filepath.Join(kept, f)) && spare(f) {
			if e := put(filepath.Join(kept, f), at); e != nil {
				err = fmt.Errorf("%w; %s couldn't be put back: %v", err, f, e)
			}
		}
	}
	if len(others) > 0 {
		err = fmt.Errorf("%w; these were changed there meanwhile, perhaps by the user, and how they stood is in %s: %s. Name them in the report", err, aside, strings.Join(others, ", "))
	}
	return err
}

// setBack makes the index have these files as the commit does. Not by git reset: that would look at them through the filters.
func setBack(dir, commit string, files []string) error {
	var in bytes.Buffer
	for part := range slices.Chunk(files, 200) {
		for _, f := range part {
			fmt.Fprintf(&in, "0 %s\t%s\x00", strings.Repeat("0", len(commit)), f)
		}
		out, err := gitBytes(dir, nil, append([]string{"--literal-pathspecs", "ls-tree", "-r", "--full-tree", "-z", commit, "--"}, part...)...)
		if err != nil {
			return err
		}
		in.Write(out)
	}
	_, err := gitBytes(dir, in.Bytes(), "update-index", "-z", "--index-info")
	return err
}

// ---- what isn't committed in the project's folder, where the task has changed the same ----

// joinFolder is in the copy: there its session settles what can't be joined by itself. It has a .gitignore that hides it whole.
const joinFolder = ".hegemon-join"

func (w workplace) joinDir() string { return cmp.Or(w.Join, filepath.Join(w.Dir, joinFolder)) }

// meetsOpen: files with changes not committed in the project's folder that meet the task's in the same places.
type meetsOpen struct {
	files []string
	error
}

const joinMark = "<<<<<<< in the project's folder"

// stagedFolder: in joinFolder and in Was, for what the index has, where that's something else than the folder.
const stagedFolder = ".staged"

// overlap is a file changed both by the task and, not committed, in the project's folder. Kept in cutFile while they're moved.
type overlap struct {
	File   string
	Mine   []byte      // as it is in the project's folder
	At     bool        // it's there at all
	Mode   os.FileMode // there
	Then   []byte      // what's to be there in the end, not committed
	ThenAt bool        // it's to be there at all
	Same   bool        // nothing of it is left to keep: as the task has it
	Run    bool        // the right to run it was given or taken there

	// What's staged is a version of its own: the folder may have another, or the file as it was before.
	Staged    bool   // the index has something else than the commit
	Index     string // that, "mode,hash"; "" for removed
	Stay      bool   // something of it is left to be staged after:
	ThenIndex string // this, "" for removed

	moved bool // aside has begun to change it
}

// joinOver finds those and joins them, three ways as git does. What meets in the same lines is put before the task's session, once:
// it knows both sides, the user needn't be asked, and nothing waits for them. Nothing is changed in the project's folder yet.
func (w workplace) joinOver(l *landing) (over []overlap, err error) {
	mine, err := git(w.Dir, "diff", "--name-only", "--no-renames", "-z", l.From, l.Head)
	if err != nil {
		return nil, err
	}
	var lists [3][]string
	for i, args := range [][]string{{"HEAD"}, {"--cached"}, {}} { // against the commit; the index against it; the folder against the index
		out, err := git(w.Main, append([]string{"diff", "--name-only", "--no-renames", "-z"}, args...)...)
		if err != nil {
			return nil, inTheWay(w.Base, err)
		}
		lists[i] = nulls(out)
	}
	staged, apart := lists[1], lists[2]
	theirs := append(lists[0], staged...)
	dir := w.joinDir()
	var ask, askStaged []string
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
		o := overlap{File: f, At: st != nil}
		plain := st != nil && st.Mode().IsRegular()
		if st != nil {
			o.Mode = st.Mode()
		}
		if plain {
			if o.Mine, err = os.ReadFile(path); err != nil {
				return nil, inTheWay(w.Base, err)
			}
		}
		clean := false
		switch {
		case st == nil && !has, plain && has && bytes.Equal(o.Mine, now), plain && had && bytes.Equal(o.Mine, old):
			o.Same, clean = true, true
		case plain && has && had:
			o.Then, clean = joinTexts(o.Mine, old, now)
			o.ThenAt = o.Then != nil
		case plain && has: // new in both
			o.Then, clean = joinTexts(o.Mine, nil, now)
			o.ThenAt = o.Then != nil
		}
		was, err := treeEntry(w.Dir, l.From, f)
		if err != nil {
			return nil, err
		}
		if mode, _, _ := strings.Cut(was, ","); plain && had && has && mode != "120000" {
			if o.Run = (st.Mode()&0o100 != 0) != (mode == "100755"); o.Run && o.Same {
				o.Same, o.Then, o.ThenAt = false, now, true
			}
		}
		if !clean {
			done, err := o.settled(dir, now)
			if err != nil {
				return nil, err
			}
			if !done {
				ask = append(ask, f)
			}
			clean = done
		}
		if slices.Contains(staged, f) {
			done, err := w.joinStaged(&o, l, filepath.Join(dir, stagedFolder), slices.Contains(apart, f), clean)
			if err != nil {
				return nil, err
			}
			if !done {
				askStaged = append(askStaged, f)
			}
		}
		over = append(over, o)
	}
	if len(ask)+len(askStaged) > 0 {
		where, both := "", " and "
		if len(ask) > 0 {
			where = fmt.Sprintf("%s (git -C %s diff HEAD), to be made right in %s", strings.Join(ask, ", "), w.Main, filepath.Join(dir, "files"))
		} else {
			both = ""
		}
		if len(askStaged) > 0 {
			where += both + fmt.Sprintf("what's staged there (git add) as a version of its own, other than the file in the folder: %s (git -C %s diff --cached), to be made right in %s, and it will be staged again", strings.Join(askStaged, ", "), w.Main, filepath.Join(dir, stagedFolder, "files"))
		}
		return nil, &meetsOpen{append(ask, askStaged...), fmt.Errorf("nothing has moved yet. In the project's folder there are changes of the user's, or the chat's, that aren't committed, in the same places as yours: %s. They're to stay there, not committed, on top of your work. Each of these files is in the folder named for it as it's going to be, marked as in a git conflict where the two meet (one that can't be marked is as it is there now, one that's gone there is as yours; remove it if it should be gone). Make them right there, so that what both changes were for holds, with no marks left; don't touch the project's folder, and don't commit that as yours. Then land again, and name these files in the report", where)}
	}
	return over, nil
}

// joinStaged: the same with what's staged of the file, in git's own form of it. dir is where the session settles it, apart whether
// the folder has yet another version, settled whether it's known what the folder is to have. False: the session has to settle this too.
func (w workplace) joinStaged(o *overlap, l *landing, dir string, apart, settled bool) (bool, error) {
	index, err := indexEntry(w.Main, o.File)
	if err != nil {
		return false, inTheWay(w.Base, err)
	}
	o.Staged, o.Index = true, index
	old, err := treeEntry(w.Dir, l.From, o.File)
	if err != nil {
		return false, err
	}
	now, err := treeEntry(w.Dir, l.Head, o.File)
	if err != nil {
		return false, err
	}
	if index == "" { // removed: there's nothing of it to lose, but a removal stays one
		o.Stay = now != "" && (o.At || !o.ThenAt)
		return true, nil
	}
	mode, hash, _ := strings.Cut(index, ",")
	oldMode, oldHash, _ := strings.Cut(old, ",")
	nowMode, nowHash, _ := strings.Cut(now, ",")
	if mode == oldMode && now != "" {
		mode = nowMode
	}
	stays := func(hash string) { o.ThenIndex = mode + "," + hash; o.Stay = o.ThenIndex != now }
	mine, err := gitBytes(w.Main, nil, "cat-file", "blob", hash)
	if err != nil {
		return false, inTheWay(w.Base, fmt.Errorf("what's staged of %s can't be read: %w", o.File, err))
	}
	var then []byte
	args := []string{"hash-object", "-w", "--stdin"}
	switch {
	case hash == nowHash:
		stays(hash)
		return true, nil
	case hash == oldHash: // only the right to run it
		if now != "" {
			stays(nowHash)
		}
		return true, nil
	case !apart && !o.Same: // the folder has the same: what comes of that is staged
		if !settled {
			return true, nil // asked about once
		}
		if !o.ThenAt {
			o.Stay = now != ""
			return true, nil
		}
		if mode == "120000" {
			mode = "100644"
		}
		then, args = o.Then, append(args, "--path", o.File)
	default:
		var was, is []byte
		for _, x := range []struct {
			hash string
			to   *[]byte
		}{{oldHash, &was}, {nowHash, &is}} {
			if x.hash != "" {
				if *x.to, err = gitBytes(w.Dir, nil, "cat-file", "blob", x.hash); err != nil {
					return false, err
				}
			}
		}
		clean := false
		if now != "" {
			then, clean = joinTexts(mine, was, is)
		}
		if !clean {
			s := overlap{File: o.File, Mine: mine, At: true, Then: then}
			if done, err := s.settled(dir, is); err != nil || !done {
				return false, err
			}
			if !s.ThenAt {
				o.Stay = now != ""
				return true, nil
			}
			then = s.Then
		}
	}
	out, err := gitBytes(w.Dir, then, args...)
	if err != nil {
		return false, err
	}
	stays(strings.TrimSpace(string(out)))
	return true, nil
}

// indexEntry is what the index has of the file, "mode,hash", "" if nothing.
func indexEntry(dir, file string) (string, error) {
	out, err := git(dir, "--literal-pathspecs", "ls-files", "-s", "-z", "--", file)
	if err != nil {
		return "", err
	}
	for _, x := range nulls(out) {
		if about, name, _ := strings.Cut(x, "\t"); name == file {
			f := strings.Fields(about)
			if len(f) != 3 || f[2] != "0" {
				return "", fmt.Errorf("%s has a conflict there that isn't settled yet", file)
			}
			return f[0] + "," + f[1], nil
		}
	}
	return "", nil
}

// treeEntry is the same of a commit.
func treeEntry(dir, commit, file string) (string, error) {
	out, err := git(dir, "--literal-pathspecs", "ls-tree", "--full-tree", "-z", commit, "--", file)
	if err != nil {
		return "", err
	}
	for _, x := range nulls(out) {
		if about, name, _ := strings.Cut(x, "\t"); name == file {
			if f := strings.Fields(about); len(f) == 3 {
				return f[0] + "," + f[2], nil
			}
		}
	}
	return "", nil
}

func setIndex(dir, file, entry string) error {
	if entry == "" {
		return gitWaits(dir, "update-index", "--force-remove", "--", file)
	}
	return gitWaits(dir, "update-index", "--add", "--cacheinfo", entry+","+file)
}

// settled: the task's session has made the file right in dir, for just what's in both places now. If not, it's put there for it.
func (o *overlap) settled(dir string, now []byte) (bool, error) {
	at, sum := filepath.Join(dir, "files", o.File), fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%v %x %x", !o.At, sha256.Sum256(o.Mine), sha256.Sum256(now))))
	note := filepath.Join(dir, "of", o.File)
	if b, err := os.ReadFile(note); err == nil && string(b) == sum {
		b, err := os.ReadFile(at)
		if os.IsNotExist(err) {
			o.Then, o.ThenAt = nil, false
			return true, nil
		}
		if err != nil {
			return false, err
		}
		o.Then, o.ThenAt = b, true
		return !strings.Contains("\n"+string(b), "\n"+joinMark), nil // whatever the file's line ends are
	}
	first := cmp.Or(string(o.Then), string(o.Mine))
	if !o.At {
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

// keep puts the file, and what's staged of it, where they stay as they were.
func (o overlap) keep(main, was string) error {
	if o.At {
		if err := put(filepath.Join(main, o.File), filepath.Join(was, o.File)); err != nil {
			return err
		}
	}
	if o.Index == "" {
		return nil
	}
	_, hash, _ := strings.Cut(o.Index, ",")
	b, err := gitBytes(main, nil, "cat-file", "blob", hash)
	if err != nil {
		return err
	}
	at := filepath.Join(was, stagedFolder, o.File)
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return err
	}
	return os.WriteFile(at, b, 0o644)
}

// aside puts the file back as git has it, so that git can move on. It's kept already (keep).
func (o *overlap) aside(main, was string) error {
	path := filepath.Join(main, o.File)
	now := fmt.Errorf("%s is being changed right now: land again in a minute", o.File)
	if there(path) != o.At {
		return now
	}
	if o.At && o.Mode.IsRegular() {
		if b, err := os.ReadFile(path); err != nil || !bytes.Equal(b, o.Mine) {
			return now
		}
	}
	if o.Staged {
		if e, err := indexEntry(main, o.File); err != nil || e != o.Index {
			return now
		}
	}
	o.moved = true
	if err := gitWaits(main, "--literal-pathspecs", "reset", "-q", "HEAD", "--", o.File); err != nil {
		return err
	}
	if has, err := gitIs(main, "cat-file", "-e", "HEAD:"+o.File); err != nil {
		return err
	} else if has {
		return gitWaits(main, "--literal-pathspecs", "checkout", "-q", "HEAD", "--", o.File)
	}
	if o.At {
		return os.Remove(path)
	}
	return nil
}

// back undoes aside.
func (o overlap) back(main, was string) error {
	if !o.moved {
		return nil
	}
	err := put(filepath.Join(was, o.File), filepath.Join(main, o.File))
	if o.Staged {
		err = errors.Join(err, setIndex(main, o.File, o.Index))
	}
	return err
}

// stage puts what's to stay staged over what the task has brought.
func (o overlap) stage(main string) error {
	if !o.Stay {
		return nil
	}
	return setIndex(main, o.File, o.ThenIndex)
}

// onTop puts what's to stay uncommitted over what the task has brought.
func (o overlap) onTop(main string) error {
	path := filepath.Join(main, o.File)
	if o.Same {
		return nil
	}
	if !o.ThenAt {
		if err := os.Remove(path); !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if o.At && o.Mode&os.ModeSymlink != 0 {
		os.Remove(path)
	}
	mode := os.FileMode(0o644)
	if o.At && o.Mode.IsRegular() {
		mode = o.Mode.Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, o.Then, mode); err != nil || !o.Run {
		return err
	}
	return os.Chmod(path, mode)
}

// blob is a file as it is in the commit, false if it isn't there.
func blob(dir, commit, file string) ([]byte, bool, error) {
	if has, err := gitIs(dir, "cat-file", "-e", commit+":"+file); !has {
		return nil, false, err
	}
	out, err := gitBytes(dir, nil, "cat-file", "--filters", commit+":"+file)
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
	s, err := gitRuns(gitLooks, "", nil, nil, args...)
	if err != nil && (s.code < 1 || s.code > 127) {
		return nil, false
	}
	return s.out, err == nil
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

// mergeAlone is how long what a session left running in the background keeps it from its turn: checks, mostly, whose
// outcome it wants first. After that it gets the turn with them, or a server that never ends would keep it for good.
const mergeAlone = 5 * time.Minute

// mergeReady: a task in line could merge at once. One that's at work, has something running in the background or waits for
// a limit couldn't, and those behind it go first; it keeps its place in line (hgm-rcut35: three finished tasks stood
// behind the first one's checks). Caller holds c.mu.
func (c *Chat) mergeReady(j Job) bool {
	if j.Err != "" || j.Until > time.Now().UnixMilli() {
		return false
	}
	i := c.todoAt(j.Task)
	if i < 0 {
		return false
	}
	r := getChat(c.todos[i].Room)
	if r == nil {
		return true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return !r.busy() && len(r.queued) == 0 && (len(r.state.Background) == 0 || time.Since(r.lastUse) > mergeAlone)
}

// mergeFree: nobody has the turn, and nobody who is ready for it asked before this task. Caller holds c.mu, no session's.
func (c *Chat) mergeFree(id string) bool {
	if c.inFolder() != nil || c.undoAhead() {
		return false
	}
	jobs := c.auto().Jobs
	mine, _ := c.auto().job(id)
	for _, j := range jobs {
		if j.Task != id && (j.Merge == mergeNow || j.Merge == mergeWaits && mine.Merge == mergeWaits && j.MergeAt < mine.MergeAt && c.mergeReady(j)) {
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
		t.Running, t.MergeAt, room = false, j.MergeAt, t.Room
		t.event(evReady, after)
		c.endRun(t, putAsideToMerge, c.sessionOf(t))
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
	if j.Merge == "" && c.todos[c.todoAt(id)].hasLanded() {
		c.mu.Unlock()
		if notLanded(w) == nil { // the turn would be held for nothing
			return "Everything of yours is in " + w.Base + " already, and the turn to merge is only for that. " + deliverText(w) + w.stays(), nil
		}
		c.mu.Lock()
	}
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
	if ahead, err := git(w.Main, "rev-list", "--count", w.Base+".."+w.Branch); err == nil && ahead == "0" && notLanded(w) == nil {
		return fmt.Sprintf("Everything of yours is in %s already. If you kept the turn (hegemon task land --hold), finish what you kept it for and report; `hegemon task land` gives it to the next at once.", w.Base)
	}
	n, _ := git(w.Dir, "rev-list", "--count", "HEAD.."+w.Base)
	if n == "0" {
		return fmt.Sprintf("%s hasn't moved since you brought your branch up to date: with everything committed and checked, run `hegemon task land` now. %s", w.Base, holdText)
	}
	log, _ := git(w.Dir, "log", "-n", "15", "--format=- %h %s", "HEAD.."+w.Base)
	news := fmt.Sprintf("%s has %s commits you don't have:", w.Base, n)
	for _, l := range strings.Split(log, "\n") {
		news += "\n" + clip(l, 160)
	}
	return fmt.Sprintf(`%[1]s
1. Commit all your work, then `+"`git rebase %[2]s`"+` here. In a conflict keep what both changes were for: read the other one (git show; its message names its task). Look also for what git can't see: something you use that was renamed, two notes on the same thing.
2. See that it builds, by the quickest build there is. If theirs changed the same places as yours, check those again, and only those. Don't run all the checks a second time.
3. `+"`hegemon task land`"+`: moves %[2]s to exactly what you have here.
Nobody else merges until then, so do nothing meanwhile that could have been done before or can be done after: no install, no deploy, no report. %[3]s`, news, w.Base, holdText)
}

// holdText is said while the task has the turn.
const holdText = "Landing gives the turn to the next task. Only if this project's notes want nobody to merge while it's deployed: `hegemon task land --hold`, and the turn is yours until you report."

// deliverText is what to do once it's in main and others may merge. Each deploy takes main as it is when its turn comes, so none
// puts an older state over a newer one.
func deliverText(w workplace) string {
	return fmt.Sprintf(`Do now what the project does with a finished change (push, install, deploy), if anything, always from %[1]s and never from work that isn't in it. Others may merge meanwhile, so if the project's notes have a command of their own for this, use it as they say; else hold what you install or deploy to and take the newest %[1]s first: hegemon use %[2]s-deploy -- sh -c 'git merge -q --ff-only %[1]s && <the command>'. Then report. Say that it's installed or deployed only if you saw that end well; if it didn't, or hasn't yet, say that.`,
		w.Base, strings.ReplaceAll(filepath.Base(w.Main), " ", "-"))
}

// hasLanded: something of this run is in main. Caller holds the chat's lock.
func (t *Todo) hasLanded() bool {
	return len(t.Runs) > 0 && slices.ContainsFunc(t.Runs[len(t.Runs)-1].Repos, func(p RepoMark) bool {
		return p.Copy > 0 && p.Path == "." && len(p.Commits) > 0
	})
}

// passTurn: it's in main, so the next may merge. Caller holds c.mu.
func (c *Chat) passTurn(id string) {
	c.setJob(id, func(j *Job) { j.Merge, j.MergeAt = "", 0 })
	c.todosChanged()
	c.stepSoon()
}

// landTask: `hegemon task land`; hold: it keeps the turn to merge until it reports. No lock held.
func (c *Chat) landTask(id string, hold bool) (string, error) {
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
		var run TaskRun
		key := ""
		if i := c.todoAt(id); i >= 0 && len(c.todos[i].Runs) > 0 {
			t := c.todos[i].own()
			run, key = t.Runs[len(t.Runs)-1], t.Key
		}
		c.mu.Unlock()
		run.adopt(key, w.Main)
		c.mu.Lock()
		if i := c.todoAt(id); i >= 0 && len(c.todos[i].Runs) > 0 && c.todos[i].Runs[len(c.todos[i].Runs)-1].Started == run.Started {
			c.todos[i].lastRun().Repos = run.Repos
			c.todosChanged()
		}
		if !hold {
			c.passTurn(id)
		}
		c.mu.Unlock()
		return "Everything of yours is in " + w.Base + " already." + l.said() + " " + turnText(w, hold) + w.stays(), nil
	}
	tasks := commitTasks(w.Main, l.From+".."+l.Head)
	log.Printf("chat %s: task %s: %d commits into %s", c.meta.ID[:8], w.Branch, len(l.Commits), w.Base)
	c.mu.Lock()
	if c.todoAt(id) >= 0 {
		c.landedTogether(id, ".", w.Base, l.Commits, tasks)
		c.todosChanged()
	}
	if !hold {
		c.passTurn(id)
	}
	c.mu.Unlock()
	out := fmt.Sprintf("Merged into %s: %s.", w.Base, plural(len(l.Commits), "commit"))
	return out + l.said() + " " + turnText(w, hold) + w.stays(), nil
}

// turnText is what follows the landing.
func turnText(w workplace, hold bool) string {
	if hold {
		return fmt.Sprintf("The turn is still yours, and nobody else merges until you report: this folder is the same as %s and stays so. Do from here what the project does with a finished change (push, install, deploy), and nothing else, then report, or give the turn away with `hegemon task land`. Say that it's installed or deployed only if you saw that end well.", w.Base)
	}
	return "The turn to merge has gone to the next task. " + deliverText(w)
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
	repos := t.lastRun().Repos
	for i := range repos {
		if p := &repos[i]; p.Copy > 0 && p.Path == path {
			p.Commits = append(slices.Clone(commits), p.Commits...)
		}
	}
}

// adopt finds the task's commits in main by the line they end with, when none were noted: the server went
// down right as they were merged, or they came there another way.
func (r *TaskRun) adopt(key, main string) {
	if key == "" {
		return
	}
	for i := range r.Repos {
		p := &r.Repos[i]
		if p.Copy == 0 || len(p.Commits) > 0 || p.Head == "" {
			continue
		}
		out, _ := git(filepath.Join(main, p.Path), "log", "--no-merges", "-n", "100", "--fixed-strings", "--grep=Task: "+key, "--format=%h%x09%s", p.Head+"..refs/heads/"+p.Branch)
		p.Commits = parseCommits(out)
	}
}
