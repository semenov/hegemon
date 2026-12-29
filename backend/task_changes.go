package main

// What a task changed, for its page (docs/files.md, What a task changed): the files, and in each the lines put in and taken out. Made from the
// task's own commits, not from the folder as it is: others' work before, between and after them isn't in it, however far main has gone.
//
// Each commit says of a file which content it found and which it left. Where one of the task's found what the one before had left, the two
// are one change; where another's work lies between, the file has two pieces, shown one after the other. Git only reads here (asksGit).

import (
	"cmp"
	"encoding/base64"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	taskFilesMost = 1000     // named of one part
	blobMost      = 16 << 20 // a file bigger than this isn't compared
	commitsKept   = 100      // of one go, as commitsIn has them
	pathsAsked    = 500      // given to git by name; more, and it's asked for all
)

// workOf is the commits of a task in one repository, the latest first; with Branch, those left on that branch.
type workOf struct {
	Repo, Branch string // Repo "." is the project's folder itself
	Commits      []Commit
	Cut          bool // there were more than are kept
}

// commitsOf is what the task's page shows by repository, all of it.
func (t Todo) commitsOf() (out []workOf) {
	for _, r := range slices.Backward(t.Runs) {
		for _, p := range r.Repos {
			if len(p.Commits) == 0 {
				continue
			}
			i := slices.IndexFunc(out, func(w workOf) bool { return w.Repo == p.Path })
			if i < 0 {
				i, out = len(out), append(out, workOf{Repo: p.Path})
			}
			out[i].Cut = out[i].Cut || len(p.Commits) == commitsKept
			for _, c := range p.Commits {
				if !slices.Contains(out[i].Commits, c) {
					out[i].Commits = append(out[i].Commits, c)
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b workOf) int { return strings.Compare(a.Repo, b.Repo) })
	// As the last finished run left them: the next one may have merged a branch.
	for _, r := range slices.Backward(t.Runs) {
		if r.Ended == 0 {
			continue
		}
		for _, p := range r.Repos {
			for _, b := range p.Unfinished {
				if len(b.Commits) > 0 {
					out = append(out, workOf{p.Path, b.Name, b.Commits, len(b.Commits) == commitsKept})
				}
			}
		}
		break
	}
	return out
}

// ownPiece is a file from one commit of the task's to another, with nobody else's work in it.
type ownPiece struct {
	from, to string // commits (or the empty tree): the file as in the one, and as in the other
	old, new blobAt
}

type blobAt struct{ mode, id string }

func (b blobAt) none() bool { return strings.Trim(b.id, "0") == "" }

type touched struct {
	Path   string `json:"path"`  // in the repository
	State  string `json:"state"` // "changed", "added", "deleted"
	Secret bool   `json:"secret,omitempty"`
	Add    int    `json:"add,omitempty"` // lines
	Del    int    `json:"del,omitempty"`
	pieces []ownPiece
}

type taskPart struct {
	Repo   string     `json:"repo,omitempty"` // "" for the project's folder itself
	Branch string     `json:"branch,omitempty"`
	Files  []touched `json:"files"`
	More   int        `json:"more,omitempty"` // not named
	Gone   int        `json:"gone,omitempty"` // commits git no longer has
	Cut    bool       `json:"cut,omitempty"`  // of very many commits only the last ones are known
}

// Commits don't change, so neither does what they come to.
var taskParts = struct {
	sync.Mutex
	of map[string]*taskPart
}{of: map[string]*taskPart{}}

var errNoGit = errors.New("Git doesn't answer")

// changesIn is what these commits, the latest first, came to in the repository.
func changesIn(dir string, w workOf) (*taskPart, error) {
	var key strings.Builder
	key.WriteString(dir)
	for _, c := range w.Commits {
		key.WriteString("\x00" + c.Hash)
	}
	taskParts.Lock()
	p := taskParts.of[key.String()]
	taskParts.Unlock()
	if p != nil {
		return p, nil
	}
	p, err := lookChanges(dir, w)
	if err != nil {
		return nil, err
	}
	taskParts.Lock()
	defer taskParts.Unlock()
	if len(taskParts.of) >= 16 {
		clear(taskParts.of)
	}
	taskParts.of[key.String()] = p
	return p, nil
}

func lookChanges(dir string, w workOf) (*taskPart, error) {
	p := &taskPart{Files: []touched{}}
	var ask strings.Builder
	for _, c := range slices.Backward(w.Commits) {
		ask.WriteString(c.Hash + "^{commit}\n")
	}
	out, ok := asksGit(dir, ask.String(), "cat-file", "--batch-check=%(objectname) %(objecttype)")
	if !ok {
		return nil, errNoGit
	}
	var ids []string
	for l := range strings.Lines(out) {
		if id, kind, _ := strings.Cut(strings.TrimSpace(l), " "); kind == "commit" {
			ids = append(ids, id)
		}
	}
	p.Gone = len(w.Commits) - len(ids)
	if len(ids) == 0 {
		return p, nil
	}
	empty, ok := asksGit(dir, "", "hash-object", "-t", "tree", "--stdin")
	if empty = strings.TrimSpace(empty); !ok || empty == "" {
		return nil, errNoGit
	}
	out, ok = asksGitFor(30*time.Second, dir, strings.Join(ids, "\n")+"\n", "diff-tree", "--stdin", "-r", "--root", "-z", "--always", "--no-abbrev", "--no-renames", "--pretty=tformat:%x01%H %P")
	if !ok {
		return nil, errNoGit
	}
	p.Files = joinPieces(out, empty)
	countLines(dir, p.Files)
	return p, nil
}

// joinPieces reads git's list of what each commit changed, the first commit first.
func joinPieces(out, empty string) []touched {
	// A stretch is commits right after one another: the file is the same all over it where they don't touch it.
	type stretch struct{ from, to string }
	type step struct {
		ownPiece
		first, last int // stretches
	}
	var stretches []stretch
	files := map[string][]step{}
	parts := strings.Split(out, "\x00")
	for i := 0; i < len(parts); i++ {
		s := strings.TrimPrefix(parts[i], "\n")
		if head, ok := strings.CutPrefix(s, "\x01"); ok {
			ids := strings.Fields(head)
			if len(ids) == 0 {
				continue
			}
			from := empty
			if len(ids) > 1 {
				from = ids[1]
			}
			if n := len(stretches); n > 0 && len(ids) == 2 && stretches[n-1].to == from {
				stretches[n-1].to = ids[0]
			} else {
				stretches = append(stretches, stretch{from, ids[0]})
			}
			continue
		}
		f := strings.Fields(strings.TrimPrefix(s, ":"))
		if !strings.HasPrefix(s, ":") || len(f) < 5 || i+1 >= len(parts) || len(stretches) == 0 {
			continue
		}
		i++
		path, at := parts[i], len(stretches)-1
		now := step{ownPiece{old: blobAt{f[0], f[2]}, new: blobAt{f[1], f[3]}}, at, at}
		if all := files[path]; len(all) > 0 && all[len(all)-1].new == now.old {
			all[len(all)-1].new, all[len(all)-1].last = now.new, at
		} else {
			files[path] = append(all, now)
		}
	}
	list := []touched{}
	for path, steps := range files {
		f := touched{Path: path, State: "changed", Secret: holdsKeys(path)}
		for _, s := range steps {
			if s.old != s.new { // else it's back as it was
				s.from, s.to = stretches[s.first].from, stretches[s.last].to
				f.pieces = append(f.pieces, s.ownPiece)
			}
		}
		if len(f.pieces) == 0 {
			continue
		}
		was, is := f.pieces[0].old.none(), f.pieces[len(f.pieces)-1].new.none()
		switch {
		case was && is:
			continue // made and taken away again
		case was:
			f.State = "added"
		case is:
			f.State = "deleted"
		}
		list = append(list, f)
	}
	slices.SortFunc(list, func(a, b touched) int {
		return cmp.Or(strings.Compare(foldName(a.Path), foldName(b.Path)), strings.Compare(a.Path, b.Path))
	})
	return list
}

// countLines asks git once for all the files whose pieces go from the same commit to the same one: mostly that's all of them.
func countLines(dir string, files []touched) {
	type ends struct{ from, to string }
	of := map[ends]map[string]*touched{}
	for i := range files {
		for _, p := range files[i].pieces {
			e := ends{p.from, p.to}
			if of[e] == nil {
				of[e] = map[string]*touched{}
			}
			of[e][files[i].Path] = &files[i]
		}
	}
	till := time.Now().Add(15 * time.Second)
	for e, in := range of {
		if time.Now().After(till) { // the files count, the numbers only help
			return
		}
		args := []string{"--literal-pathspecs", "diff-tree", "-r", "--numstat", "-z", "--no-renames", "--no-ext-diff", "--no-textconv", e.from, e.to, "--"}
		if len(in) <= pathsAsked {
			for path := range in {
				args = append(args, path)
			}
		}
		out, _ := asksGit(dir, "", args...)
		for _, l := range strings.Split(out, "\x00") {
			if n := strings.SplitN(l, "\t", 3); len(n) == 3 && in[n[2]] != nil {
				add, _ := strconv.Atoi(n[0]) // "-" for what isn't text
				del, _ := strconv.Atoi(n[1])
				in[n[2]].Add += add
				in[n[2]].Del += del
			}
		}
	}
}

// ---- the calls ----

// taskIn is the task, open or done, and its project's folder.
func taskIn(chat, id string) (t Todo, dir string, ok bool) {
	c := getChat(chat)
	if c == nil {
		return t, "", false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := c.todoAt(id); i >= 0 {
		t, ok = c.todos[i], true
	} else if i := slices.IndexFunc(c.doneTodos, func(t Todo) bool { return t.ID == id }); i >= 0 {
		t, ok = c.doneTodos[i], true
	}
	if ok { // read after the lock is gone
		t.Runs = slices.Clone(t.Runs)
		for i := range t.Runs {
			t.Runs[i].Repos = slices.Clone(t.Runs[i].Repos)
		}
		dir = c.mainDir()
	}
	return t, dir, ok
}

// repoIn is a repository's folder in the project, "" if there's none there now. Without the look git would find one further up.
func (p *projectRoot) repoIn(path string) string {
	at, err := p.follow(path)
	if err != nil || at != filepath.Clean(path) {
		return ""
	}
	if _, err := p.root.Lstat(filepath.Join(at, ".git")); err != nil {
		return ""
	}
	return filepath.Join(p.dir, at)
}

// taskChanges answers GET /api/chats/:id/taskchanges?todo=: the files, by repository and branch. No parts: nothing in git.
func taskChanges(chat, id string) (int, any) {
	t, dir, ok := taskIn(chat, id)
	if !ok {
		return 404, errBody("No such task")
	}
	out := struct {
		Parts []taskPart `json:"parts"`
	}{[]taskPart{}}
	work := t.commitsOf()
	if len(work) == 0 {
		return 200, out
	}
	p, status, why := rootAt(dir)
	if p == nil {
		return status, why
	}
	defer p.root.Close()
	for _, w := range work {
		part := taskPart{Files: []touched{}, Gone: len(w.Commits)}
		if repo := p.repoIn(w.Repo); repo != "" {
			found, err := changesIn(repo, w)
			if err != nil {
				return 500, errBody(err.Error())
			}
			part = *found
		}
		if n := len(part.Files) - taskFilesMost; n > 0 {
			part.Files, part.More = part.Files[:taskFilesMost], n
		}
		part.Branch, part.Cut = w.Branch, w.Cut
		if w.Repo != "." {
			part.Repo = w.Repo
		}
		out.Parts = append(out.Parts, part)
	}
	return 200, out
}

// fileChange is a file's lines as git's diff has them, without its heads: "@@ …", " ", "+", "-", "\"; between two pieces a line "=".
type fileChange struct {
	Kind    string `json:"kind"` // "text", "picture", "binary", "big", "secret"
	Rev     string `json:"rev,omitempty"`
	Changed bool   `json:"changed,omitempty"` // another now than the one whose next part was asked for
	Was     int64  `json:"was,omitempty"`     // bytes before
	Size    int64  `json:"size,omitempty"`    // and after
	Runs    *bool  `json:"runs,omitempty"`    // the right to run was given or taken
	Text    string `json:"text,omitempty"`
	Next    int64  `json:"next,omitempty"`
	Data    string `json:"data,omitempty"` // the picture asked for with side=
}

// taskFileChange answers GET /api/chats/:id/taskfile?todo=&repo=&branch=&path=, with &from=&rev= for a next part, &open=1 for one with keys,
// &side=old or new for a picture.
func taskFileChange(chat string, q url.Values) (int, any) {
	t, dir, ok := taskIn(chat, q.Get("todo"))
	if !ok {
		return 404, errBody("No such task")
	}
	p, status, why := rootAt(dir)
	if p == nil {
		return status, why
	}
	defer p.root.Close()
	path := q.Get("path")
	work := t.commitsOf()
	i := slices.IndexFunc(work, func(w workOf) bool { return w.Repo == cmp.Or(q.Get("repo"), ".") && w.Branch == q.Get("branch") })
	if i < 0 {
		return fileTrouble(path, fs.ErrNotExist)
	}
	repo := p.repoIn(work[i].Repo)
	if repo == "" {
		return fileTrouble(path, fs.ErrNotExist)
	}
	part, err := changesIn(repo, work[i])
	if err != nil {
		return 500, errBody(err.Error())
	}
	j := slices.IndexFunc(part.Files, func(f touched) bool { return f.Path == path })
	if j < 0 {
		return fileTrouble(path, fs.ErrNotExist)
	}
	f := part.Files[j]
	if f.Secret && q.Get("open") == "" {
		return 200, fileChange{Kind: "secret"}
	}
	old, now := f.pieces[0].old, f.pieces[len(f.pieces)-1].new
	if side := q.Get("side"); side != "" {
		b := now
		if side == "old" {
			b = old
		}
		data, ok := blobOf(repo, b)
		if !ok {
			return fileTrouble(path, errNotFile)
		}
		pic, err := projectPicture(content{ReaderAt: strings.NewReader(data), size: int64(len(data)), at: path})
		if err != nil {
			return fileTrouble(path, errNotFile)
		}
		return 200, fileChange{Kind: "picture", Data: base64.StdEncoding.EncodeToString(pic)}
	}
	return f.change(repo, old, now, q)
}

func (f touched) change(repo string, old, now blobAt, q url.Values) (int, any) {
	sum := fnv.New64a()
	for _, p := range f.pieces {
		fmt.Fprintf(sum, "%s %s\n", p.old, p.new)
	}
	out := fileChange{Kind: "text", Rev: strconv.FormatUint(sum.Sum64(), 36), Was: blobSize(repo, old), Size: blobSize(repo, now)}
	from, _ := strconv.ParseInt(q.Get("from"), 10, 64)
	if from > 0 && q.Get("rev") != out.Rev {
		return 200, fileChange{Kind: "text", Rev: out.Rev, Changed: true}
	}
	if x := now.mode == "100755"; !old.none() && !now.none() && x != (old.mode == "100755") {
		out.Runs = &x
	}
	for _, p := range f.pieces {
		if max(blobSize(repo, p.old), blobSize(repo, p.new)) > blobMost {
			out.Kind = "big"
			return 200, out
		}
	}
	if from == 0 {
		for _, b := range []blobAt{old, now} {
			data, _ := blobOf(repo, b)
			head := []byte(data[:min(len(data), 8000)])
			switch {
			case len(head) == 0:
			case isPicture(http.DetectContentType(head), f.Path):
				out.Kind = "picture"
				return 200, out
			case !isText(head):
				out.Kind = "binary"
				return 200, out
			}
		}
	}
	var text strings.Builder
	for i, p := range f.pieces {
		if i > 0 {
			text.WriteString("=\n")
		}
		diff, ok := asksGitFor(20*time.Second, repo, "", "--literal-pathspecs", "diff-tree", "-r", "-p", "-U3", "--text", "--no-color", "--no-renames", "--no-ext-diff", "--no-textconv", p.from, p.to, "--", f.Path)
		if !ok {
			return 500, errBody(errNoGit.Error())
		}
		if at := strings.Index(diff, "\n@@ "); at >= 0 {
			text.WriteString(diff[at+1:])
		}
	}
	if from > int64(text.Len()) {
		from = int64(text.Len())
	}
	var err error
	if out.Text, out.Next, err = textPart(strings.NewReader(text.String()), from, int64(text.Len())); err != nil {
		return fileTrouble(f.Path, err)
	}
	return 200, out
}

func blobSize(repo string, b blobAt) int64 {
	if b.none() || b.mode == "160000" { // another repository's commit
		return 0
	}
	s, _ := asksGit(repo, "", "cat-file", "-s", b.id)
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}

func blobOf(repo string, b blobAt) (string, bool) {
	if n := blobSize(repo, b); n == 0 || n > blobMost {
		return "", false
	}
	return asksGit(repo, "", "cat-file", "blob", b.id)
}
