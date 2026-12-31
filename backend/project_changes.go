package main

// What git says of a project's files (docs/files.md): the branch, and what's changed, new and gone since the last commit, for each
// repository in it. Apart from the tree (project_files.go), which doesn't wait for it: a big repository takes git seconds. Git only
// reads here (git_view.go), and takes no lock an agent's git could stumble over (GIT_OPTIONAL_LOCKS=0).

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	changesMost = 3000 // named of one repository
	reposMost   = 30
)

type changedFile struct {
	Path   string `json:"path"`  // in the project
	State  string `json:"state"` // "changed", "added" (new ones git doesn't know of too), "deleted", "conflict"
	Secret bool   `json:"secret,omitempty"`
}

type repoNow struct {
	Path   string        `json:"path"` // "" is the project's own
	Branch string        `json:"branch,omitempty"`
	Commit string        `json:"commit,omitempty"` // when it's on no branch
	Files  []changedFile `json:"files"`
	More   int           `json:"more,omitempty"`
}

// What git last said of a repository, by its folder. Asked again no sooner than after ten times what it took: a big one, looked at by
// the app every few seconds, would keep the computer busy.
type askedRepo struct {
	state repoNow
	ok    bool
	at    time.Time
	took  time.Duration
	now   chan struct{} // it's being asked
}

var askedRepos = struct {
	sync.Mutex
	of map[string]*askedRepo
}{of: map[string]*askedRepo{}}

const changesFresh = 2 * time.Second

func repoChanges(dir string, wait time.Duration) (s repoNow, known bool) {
	askedRepos.Lock()
	for d, a := range askedRepos.of {
		if a.now == nil && time.Since(a.at) > 10*time.Minute {
			delete(askedRepos.of, d)
		}
	}
	a := askedRepos.of[dir]
	if a == nil {
		a = &askedRepo{}
		askedRepos.of[dir] = a
	}
	if a.now == nil && time.Since(a.at) > max(changesFresh, 10*a.took) {
		done := make(chan struct{})
		a.now = done
		go func() {
			start := time.Now()
			out, inside, ok := gitStatus(time.Minute, dir, "--porcelain=v2", "--branch", "-z", "--no-renames", "--untracked-files=all")
			for _, m := range inside {
				out += "1 .M S.M. 160000 160000 160000 0 0 " + m + "\x00"
			}
			s := parseStatus(out)
			askedRepos.Lock()
			a.state, a.ok, a.at, a.took, a.now = s, ok, time.Now(), time.Since(start), nil
			askedRepos.Unlock()
			close(done)
		}()
	}
	done := a.now
	askedRepos.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(wait):
		}
	}
	askedRepos.Lock()
	defer askedRepos.Unlock()
	return a.state, a.ok
}

// parseStatus reads git status --porcelain=v2 -z --no-renames. The paths are the repository's.
func parseStatus(out string) (s repoNow) {
	s.Files = []changedFile{}
	at := map[string]int{}
	add := func(path, state string) {
		if i, twice := at[path]; twice { // gone from the index and there as a new one: it's the same file, changed
			s.Files[i].State = "changed"
			return
		}
		at[path] = len(s.Files)
		s.Files = append(s.Files, changedFile{Path: path, State: state, Secret: holdsKeys(path)})
	}
	oid := ""
	for _, l := range strings.Split(out, "\x00") {
		kind, rest, _ := strings.Cut(l, " ")
		switch kind {
		case "#":
			if v, ok := strings.CutPrefix(rest, "branch.oid "); ok {
				oid = v
			} else if v, ok := strings.CutPrefix(rest, "branch.head "); ok && v != "(detached)" {
				s.Branch = v
			}
		case "?":
			if !strings.HasSuffix(rest, "/") { // else a repository of its own in there
				add(rest, "added")
			}
		case "u":
			if f := strings.SplitN(rest, " ", 10); len(f) == 10 {
				add(f[9], "conflict")
			}
		case "1":
			f := strings.SplitN(rest, " ", 8)
			if len(f) < 8 || len(f[0]) != 2 {
				continue
			}
			switch x, y := f[0][0], f[0][1]; {
			case x == 'A' && y == 'D': // never committed, and gone
			case x == 'D' || y == 'D':
				add(f[7], "deleted")
			case x == 'A' || y == 'A':
				add(f[7], "added")
			default:
				add(f[7], "changed")
			}
		}
	}
	if s.Branch == "" && len(oid) > 7 && oid[0] != '(' {
		s.Commit = oid[:7]
	}
	slices.SortFunc(s.Files, func(a, b changedFile) int { return strings.Compare(foldName(a.Path), foldName(b.Path)) })
	if n := len(s.Files) - changesMost; n > 0 {
		s.Files, s.More = s.Files[:changesMost], n
	}
	return s
}

// projectChanges answers GET /api/projects/:name/changes?rev=. "wait": git isn't done yet with some of them, ask again.
func projectChanges(name, rev string) (int, any) {
	p, status, why := openRoot(name)
	if p == nil {
		return status, why
	}
	defer p.root.Close()
	out := struct {
		Rev   string    `json:"rev"`
		Same  bool      `json:"same,omitempty"`
		Wait  bool      `json:"wait,omitempty"`
		Repos []repoNow `json:"repos,omitempty"`
	}{}
	repos := p.repos()
	states, known := make([]repoNow, len(repos)), make([]bool, len(repos))
	var all sync.WaitGroup
	few := make(chan struct{}, 4)
	for i, at := range repos {
		all.Go(func() {
			few <- struct{}{}
			defer func() { <-few }()
			states[i], known[i] = repoChanges(filepath.Join(p.dir, at), 5*time.Second)
		})
	}
	all.Wait()
	sum := fnv.New64a()
	for i, at := range repos {
		if !known[i] {
			askedRepos.Lock()
			a := askedRepos.of[filepath.Join(p.dir, at)]
			out.Wait = out.Wait || a != nil && a.now != nil
			askedRepos.Unlock()
			continue
		}
		s := states[i]
		if at != "." {
			s.Path = at
			s.Files = slices.Clone(s.Files)
			for j := range s.Files {
				s.Files[j].Path = filepath.Join(at, s.Files[j].Path)
			}
		}
		fmt.Fprintf(sum, "%q %q %q %d\n", s.Path, s.Branch, s.Commit, s.More)
		for _, f := range s.Files {
			fmt.Fprintf(sum, "%q %s\n", f.Path, f.State)
		}
		out.Repos = append(out.Repos, s)
	}
	if out.Rev = strconv.FormatUint(sum.Sum64(), 36); out.Rev == rev && !out.Wait {
		out.Same, out.Repos = true, nil
	}
	return 200, out
}

// repos are the project's repositories, by their folders in it: its own, those it lies around, and those right in it.
func (p *projectRoot) repos() (out []string) {
	has := func(at string) bool { _, err := p.root.Lstat(filepath.Join(at, ".git")); return err == nil }
	if has(".") {
		out = append(out, ".")
	}
	in := []string{"."}
	if isAround(p.dir) {
		in = append(in, reposFolder)
	}
	for _, at := range in {
		all, _ := fs.ReadDir(p.root.FS(), at)
		for _, d := range all {
			if path := filepath.Join(at, d.Name()); d.IsDir() && !quietNames[d.Name()] && len(out) < reposMost && has(path) {
				out = append(out, path)
			}
		}
	}
	return out
}

// ---- a file as git has it ----

// committed is the file as in the last commit, for one that's gone from the disk.
func (p *projectRoot) committed(path string) (io.ReaderAt, int64, string, error) {
	dir, spec, ok := p.inCommit(path)
	if !ok {
		return nil, 0, "", errOutside
	}
	id, ok := asksGit(dir, "", "rev-parse", "--verify", "--quiet", spec)
	if id = strings.TrimSpace(id); !ok || id == "" {
		return nil, 0, "", fs.ErrNotExist
	}
	s, _ := asksGit(dir, "", "cat-file", "-s", id)
	if size, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err != nil || size > pictureBytes {
		return nil, 0, "", errNotFile
	}
	data, ok := asksGit(dir, "", "cat-file", "blob", id)
	if !ok {
		return nil, 0, "", errNotFile
	}
	return strings.NewReader(data), int64(len(data)), id, nil
}

// inCommit: the folder of the repository the path is in, and the path's name in its last commit.
func (p *projectRoot) inCommit(path string) (dir, spec string, ok bool) {
	if path == "" || !filepath.IsLocal(path) || strings.ContainsRune(path, 0) {
		return "", "", false
	}
	path = filepath.Clean(path)
	for at := filepath.Dir(path); ; at = filepath.Dir(at) {
		if _, err := p.root.Lstat(filepath.Join(at, ".git")); err == nil {
			// The folder it's in mustn't be a link to somewhere else.
			if to, err := p.follow(at); err != nil || to != at {
				return "", "", false
			}
			rel, err := filepath.Rel(at, path)
			return filepath.Join(p.dir, at), "HEAD:" + rel, err == nil
		}
		if at == "." {
			return "", "", false
		}
	}
}

// lineMark: lines that aren't as in the last commit. "deleted": some were taken out after the line From.
type lineMark struct {
	From  int    `json:"from"`
	Lines int    `json:"lines,omitempty"`
	State string `json:"state"`
}

var hunkRe = regexp.MustCompile(`^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

func (p *projectRoot) marks(at string) (out []lineMark) {
	dir, spec, ok := p.inCommit(at)
	if !ok {
		return nil
	}
	diff, _ := asksGit(dir, "", "diff", "--no-ext-diff", "--no-textconv", "--no-color", "--no-renames", "--ignore-submodules=dirty", "-U0", "HEAD", "--", "./"+strings.TrimPrefix(spec, "HEAD:"))
	fresh := false
	for l := range strings.Lines(diff) {
		fresh = fresh || strings.HasPrefix(l, "new file")
		m := hunkRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		was, _ := strconv.Atoi(cmp.Or(m[1], "1"))
		from, _ := strconv.Atoi(m[2])
		now, _ := strconv.Atoi(cmp.Or(m[3], "1"))
		switch {
		case now == 0:
			out = append(out, lineMark{From: from, State: "deleted"})
		case was == 0:
			out = append(out, lineMark{from, now, "added"})
		default:
			out = append(out, lineMark{from, now, "changed"})
		}
	}
	if fresh || len(out) > 5000 { // all of it is new: nothing to tell apart
		return nil
	}
	return out
}
