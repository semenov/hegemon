package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Files in no repository, in a project that is several of them side by side (copies.go): the notes for all of
// them, a docker-compose, scripts. Nearly every task writes into the notes, so they have to be merged too, and
// git doesn't know them. Beside each copy we keep the files as they were brought (base): so it's seen what
// the task changed, and what changed in the project meanwhile; what changed on both sides is joined by
// `git merge-file`, as git does it.
//
// All of it is in <copies>/.kept/<project>:
//
//	<n>/base, <n>/owner    copy n: its files as brought, and whose changes are in it (the task's branch)
//	parked/<branch>        a task's changed files, and their base, put aside while another has the copy
//	was/<time>             the project's files as they were before a task's went over them: there's no git to ask
//
// Local settings (.env and the like) are brought but never put back, as in a repository (bring).

const (
	looseMost = 1000 // files in one folder of the project's; one with more is data, and isn't copied
)

var looseLocal = regexp.MustCompile(`(^|/)(\.env[^/]*|[^/]*\.local(\.[^/]*)?|\.claude/settings\.local\.json)$`)

// Made by tools, in no repository as in one.
var looseSkip = regexp.MustCompile(`^(\.git|node_modules|build|dist|target|vendor|Pods|DerivedData|venv|\.venv|__pycache__|\.build|\.cache|\.next|\.turbo|\.gradle|\.idea|\.pytest_cache|\.mypy_cache|\.ruff_cache|\.tox|\.playwright-mcp)$`)

func keptDir(main string) string { return filepath.Join(copiesRoot(), ".kept", filepath.Base(main)) }

func parkedDir(main, branch string) string { return filepath.Join(keptDir(main), "parked", branch) }

type looseCopy struct {
	main, copy, dir, base string
}

func looseAt(main string, n int) looseCopy {
	dir := filepath.Join(keptDir(main), fmt.Sprint(n))
	return looseCopy{main: main, copy: copyDir(main, n), dir: dir, base: filepath.Join(dir, "base")}
}

func (l looseCopy) owner() string {
	b, _ := os.ReadFile(filepath.Join(l.dir, "owner"))
	return strings.TrimSpace(string(b))
}

func (l looseCopy) own(branch string) {
	os.MkdirAll(l.dir, 0o755)
	if err := os.WriteFile(filepath.Join(l.dir, "owner"), []byte(branch), 0o644); err != nil {
		log.Printf("copy %s: %v", l.copy, err)
	}
}

// looseFiles is the files under root that are in no repository, and what of them is too large to copy: files,
// and whole folders ("data/").
func looseFiles(root string) (files, large []string) {
	top, _ := os.ReadDir(root)
	for _, e := range top {
		var in []string
		var big []string
		many := false
		filepath.WalkDir(filepath.Join(root, e.Name()), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			if d.IsDir() {
				if _, err := os.Lstat(filepath.Join(path, ".git")); err == nil || looseSkip.MatchString(d.Name()) || rel == ".claude/worktrees" {
					return filepath.SkipDir
				}
				return nil
			}
			st, err := d.Info()
			if err != nil || !st.Mode().IsRegular() && st.Mode()&os.ModeSymlink == 0 || bringNot.MatchString(rel) || strings.HasSuffix(rel, ".hegemon-new") {
				return nil
			}
			if st.Size() > bringMost {
				big = append(big, rel)
			} else {
				in = append(in, rel)
			}
			if many = len(in)+len(big) > looseMost; many {
				return filepath.SkipAll
			}
			return nil
		})
		if many {
			large = append(large, e.Name()+"/")
			continue
		}
		files, large = append(files, in...), append(large, big...)
	}
	return files, large
}

// shared is those of them that go back into the project.
func shared(root string) (out []string) {
	files, _ := looseFiles(root)
	return slices.DeleteFunc(files, looseLocal.MatchString)
}

// locals is the project's local settings.
func (l looseCopy) locals() []string {
	files, _ := looseFiles(l.main)
	return slices.DeleteFunc(files, func(f string) bool { return !looseLocal.MatchString(f) })
}

func there(p string) bool { _, err := os.Lstat(p); return err == nil }

// sameFile: both are gone, or have the same in them.
func sameFile(a, b string) bool {
	x, err := os.Lstat(a)
	y, err2 := os.Lstat(b)
	if err != nil || err2 != nil {
		return err != nil && err2 != nil
	}
	if x.Mode()&(os.ModeType|0o100) != y.Mode()&(os.ModeType|0o100) {
		return false
	}
	if x.Mode()&os.ModeSymlink != 0 {
		p, _ := os.Readlink(a)
		q, _ := os.Readlink(b)
		return p == q
	}
	if x.Size() != y.Size() {
		return false
	}
	p, err := os.ReadFile(a)
	q, err2 := os.ReadFile(b)
	return err == nil && err2 == nil && bytes.Equal(p, q)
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

func union(a, b []string) []string {
	out := append(slices.Clone(a), b...)
	slices.Sort(out)
	return slices.Compact(out)
}

// changes is what differs in the copy from what was brought.
func (l looseCopy) changes() (out []string) {
	for _, f := range union(shared(l.copy), shared(l.base)) {
		if !sameFile(filepath.Join(l.copy, f), filepath.Join(l.base, f)) {
			out = append(out, f)
		}
	}
	return out
}

// open gives the copy to the task: another's changed files are put aside, its own come back.
func (l looseCopy) open(w workplace) error {
	if !isDir(l.dir) && isDir(l.copy) {
		if in, _ := os.ReadDir(l.copy); len(in) > 0 && !slices.ContainsFunc(w.Repos, func(r repoPlace) bool { return sameRepo(r.Main, r.Dir) }) {
			return fmt.Errorf("%s isn't a copy of this project: look what's there and move it away", l.copy)
		}
	}
	for _, d := range []string{l.copy, l.base} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	if l.owner() != w.Branch {
		if err := l.park(); err != nil {
			return err
		}
		l.own(w.Branch)
	}
	return l.unpark(w)
}

// park puts the owner's changed files aside, with what they were changed from, and repositories it made
// here. Cut off halfway, it goes on from there the next time.
func (l looseCopy) park() error {
	own := l.owner()
	if own == "" { // the last one's work is all in the project
		own = "nobody"
	}
	to := parkedDir(l.main, own)
	for _, f := range l.changes() {
		for _, x := range [][2]string{{"base", l.base}, {"files", l.copy}} {
			if src := filepath.Join(x[1], f); there(src) {
				if err := put(src, filepath.Join(to, x[0], f)); err != nil {
					return err
				}
			}
		}
		if err := put(filepath.Join(l.base, f), filepath.Join(l.copy, f)); err != nil {
			return err
		}
	}
	for _, p := range l.made(nil) {
		if sameRepo(filepath.Join(l.main, p), filepath.Join(l.copy, p)) {
			continue
		}
		at := filepath.Join(to, "repos", p)
		if there(at) {
			at += time.Now().Format("-20060102-150405")
		}
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(l.copy, p), at); err != nil {
			return err
		}
	}
	l.own("")
	return nil
}

// unpark brings back what was put aside of the task's.
func (l looseCopy) unpark(w workplace) error {
	from := parkedDir(l.main, w.Branch)
	if !isDir(from) {
		return nil
	}
	files, base := filepath.Join(from, "files"), filepath.Join(from, "base")
	for _, f := range union(shared(files), shared(base)) {
		if err := put(filepath.Join(base, f), filepath.Join(l.base, f)); err != nil {
			return err
		}
		if err := put(filepath.Join(files, f), filepath.Join(l.copy, f)); err != nil {
			return err
		}
	}
	for _, r := range findRepos(filepath.Join(from, "repos")) {
		if at := filepath.Join(l.copy, r.Path); !there(at) {
			os.MkdirAll(filepath.Dir(at), 0o755)
			if err := os.Rename(filepath.Join(from, "repos", r.Path), at); err != nil {
				return err
			}
		}
	}
	return os.RemoveAll(from)
}

// take brings the project's files as they are now; those changed here stay, for join.
func (l looseCopy) take() error {
	for _, f := range union(shared(l.main), shared(l.base)) {
		m, b, c := filepath.Join(l.main, f), filepath.Join(l.base, f), filepath.Join(l.copy, f)
		if sameFile(m, b) && sameFile(b, c) {
			continue
		}
		if sameFile(b, c) {
			if err := put(m, c); err != nil {
				return err
			}
		}
		if sameFile(m, c) {
			if err := put(m, b); err != nil {
				return err
			}
		}
	}
	return nil
}

// made is the repositories in the copy that aren't the project's.
func (l looseCopy) made(repos []repoPlace) (out []string) {
	for _, r := range findRepos(l.copy) {
		if !slices.ContainsFunc(repos, func(p repoPlace) bool { return p.Path == r.Path }) {
			out = append(out, r.Path)
		}
	}
	return out
}

// strays says what in the copy we can't put into the project by ourselves; "" for nothing.
func (l looseCopy) strays(w workplace) string {
	var out []string
	for _, p := range l.made(w.Repos) {
		out = append(out, fmt.Sprintf("%s is a repository the project doesn't have. If it's part of the work, commit in it and move it there, leaving a copy here: mv '%s' '%s' && git -C '%s' worktree add --detach '%s'. If not, remove it",
			p, filepath.Join(l.copy, p), filepath.Join(l.main, p), filepath.Join(l.main, p), filepath.Join(l.copy, p)))
	}
	_, large := looseFiles(l.copy)
	for _, f := range large {
		a, err := os.Stat(filepath.Join(l.copy, f))
		b, err2 := os.Stat(filepath.Join(l.main, f))
		if err == nil && (err2 != nil || !a.IsDir() && a.Size() != b.Size()) {
			out = append(out, fmt.Sprintf("%s is in no repository and too large to be put into the project's folder by itself: copy it to %s, or remove it here", f, l.main))
		}
	}
	return strings.Join(out, "\n")
}

const looseMark = "<<<<<<< here"

// join brings what changed in the project meanwhile into the files changed here. It says what Claude has to
// look at first; "" when all is ready to go.
func (l looseCopy) join() string {
	var marked, both []string
	for _, f := range l.changes() {
		m, b, c := filepath.Join(l.main, f), filepath.Join(l.base, f), filepath.Join(l.copy, f)
		if !sameFile(m, b) && !sameFile(m, c) {
			clean := l.merge(m, b, c)
			if err := put(m, b); err != nil {
				return f + ": " + err.Error()
			}
			if !clean && !hasMark(c) {
				both = append(both, f)
				continue
			}
		}
		if hasMark(c) {
			marked = append(marked, f)
		}
	}
	var out []string
	if len(marked) > 0 {
		out = append(out, "changed both here and in the project's folder, in the same lines, now marked as in a git conflict: "+strings.Join(marked, ", ")+". Keep what both changes were for, then land again")
	}
	if len(both) > 0 {
		out = append(out, "changed both here and in the project's folder, and can't be joined by themselves: "+strings.Join(both, ", ")+". Look at the one in "+l.main+", make the one here as it should be (or remove it), then land again: it goes over that one")
	}
	return strings.Join(out, "\n")
}

func hasMark(path string) bool {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() {
		return false
	}
	data, _ := os.ReadFile(path)
	return strings.Contains("\n"+string(data), "\n"+looseMark+"\n")
}

// merge writes into c what both it and m changed since b, marked where they meet; false when they did, or
// when these aren't three texts.
func (l looseCopy) merge(m, b, c string) bool {
	for _, p := range []string{m, b, c} {
		if st, err := os.Lstat(p); err != nil || !st.Mode().IsRegular() {
			return false
		}
	}
	cmd := exec.Command("git", "merge-file", "-p", "-L", "here", "-L", "before", "-L", "the project's folder", c, b, m)
	out, err := cmd.Output()
	if err != nil && (cmd.ProcessState == nil || cmd.ProcessState.ExitCode() < 1 || cmd.ProcessState.ExitCode() > 127) {
		return false // not texts
	}
	st, _ := os.Stat(c)
	if e := os.WriteFile(c, out, st.Mode().Perm()); e != nil {
		log.Printf("copy %s: %v", c, e)
		return false
	}
	return err == nil
}

// land puts the files changed here into the project's folder, after join.
func (l looseCopy) land() (files []string, err error) {
	was := filepath.Join(keptDir(l.main), "was", time.Now().Format("20060102-150405"))
	for _, f := range l.changes() {
		m, b, c := filepath.Join(l.main, f), filepath.Join(l.base, f), filepath.Join(l.copy, f)
		if !sameFile(m, c) {
			if there(m) {
				if err := put(m, filepath.Join(was, f)); err != nil {
					return files, err
				}
			}
			if err := put(c, m); err != nil {
				return files, err
			}
			files = append(files, f)
		}
		if err := put(m, b); err != nil {
			return files, err
		}
	}
	return files, nil
}
