package main

// A project's files for the app, to look at (docs/files.md): its folders one by one, a file in parts, names found by words. Nothing is
// written. Only what's inside the project's own folder is opened: a path is followed here, link by link, and one that leads out is
// refused before anything out there is touched (macOS would ask about Documents); what's opened then goes through os.Root, which
// doesn't leave the folder even if a link is changed meanwhile.

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	filesMost    = 2000      // shown of one folder
	openMost     = 300       // folders asked for at once
	partSize     = 256 << 10 // of a text at once; packed with the rest it's far under the relay's 4 MB a frame
	foundNames   = 100
	namesMost    = 200_000 // looked through for a name
	pictureBytes = 60 << 20
)

type fileEntry struct {
	Name    string `json:"name"`
	Dir     bool   `json:"dir,omitempty"`
	Size    int64  `json:"size,omitempty"`
	Ignored bool   `json:"ignored,omitempty"` // git leaves it out
	Quiet   bool   `json:"quiet,omitempty"`   // by its name somebody else's code or a build, whatever git says
	Secret  bool   `json:"secret,omitempty"`  // keys: what's in it only when asked for apart
	Link    bool   `json:"link,omitempty"`
	Out     bool   `json:"out,omitempty"` // a link that leads out of the project, or nowhere: not opened
}

type filesOf struct {
	Path    string      `json:"path"` // "" is the project's own folder
	Gone    bool        `json:"gone,omitempty"`
	Entries []fileEntry `json:"entries"`
	More    int         `json:"more,omitempty"` // not shown
}

var errOutside = errors.New("This leads out of the project's folder")

type projectRoot struct {
	dir  string
	root *os.Root
}

// openRoot is the project's folder, or the answer why it can't be looked into.
func openRoot(name string) (*projectRoot, int, any) {
	dir, err := projectDir(name)
	if err != nil {
		return nil, 404, errBody(err.Error())
	}
	return rootAt(dir)
}

func rootAt(dir string) (*projectRoot, int, any) {
	switch look(dir, 5*time.Second).State {
	case lookGone:
		return nil, 404, errBody("There's no folder " + tildePath(dir))
	case lookClosed:
		return nil, 409, errBody(closedWord(dir))
	case lookAsking:
		return nil, 409, errBody(askingWord(dir))
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, 409, errBody(closedWord(dir))
	}
	return &projectRoot{dir, root}, 0, nil
}

// follow is the path with the links in it resolved, in the project ("." is its folder).
func (p *projectRoot) follow(path string) (string, error) {
	if path == "" {
		return ".", nil
	}
	if !filepath.IsLocal(path) || strings.ContainsRune(path, 0) {
		return "", errOutside
	}
	at, todo, links := ".", strings.Split(filepath.Clean(path), "/"), 0
	for len(todo) > 0 {
		next := todo[0]
		todo = todo[1:]
		switch next {
		case "", ".":
			continue
		case "..":
			if at == "." {
				return "", errOutside
			}
			at = filepath.Dir(at)
			continue
		}
		here := filepath.Join(at, next)
		fi, err := p.root.Lstat(here)
		if err != nil {
			return "", err
		}
		if fi.Mode()&os.ModeSymlink == 0 {
			at = here
			continue
		}
		if links++; links > 40 {
			return "", errOutside
		}
		to, err := p.root.Readlink(here)
		if err != nil {
			return "", err
		}
		if filepath.IsAbs(to) {
			in, ok := p.within(filepath.Clean(to))
			if !ok {
				return "", errOutside
			}
			at, to = ".", in
		}
		todo = append(strings.Split(to, "/"), todo...)
	}
	return at, nil
}

// within is an absolute path as one in the project: by its folder's path as it's known, and as it really is.
func (p *projectRoot) within(path string) (string, bool) {
	for _, dir := range []string{p.dir, realPath(p.dir)} {
		if path == dir {
			return ".", true
		}
		if in, ok := strings.CutPrefix(path, dir+"/"); ok {
			return in, true
		}
	}
	return "", false
}

// ---- folders ----

// Folders and files that are somebody else's code, a build or a program's own, where git doesn't say it (or there's none).
var quietNames = map[string]bool{".git": true, "node_modules": true, "__pycache__": true, ".venv": true, "venv": true, ".build": true, "DerivedData": true, "Pods": true,
	".gradle": true, ".next": true, ".nuxt": true, ".cache": true, ".mypy_cache": true, ".pytest_cache": true, ".ruff_cache": true, ".tox": true, ".terraform": true, ".idea": true}

func inQuiet(path string) bool {
	return slices.ContainsFunc(strings.Split(path, "/"), func(s string) bool { return quietNames[s] })
}

var secretEnds = []string{".pem", ".key", ".p8", ".p12", ".pfx", ".jks", ".keystore", ".ppk", ".kdbx", ".tfstate", ".tfvars", ".env"}
var secretNames = map[string]bool{".netrc": true, "_netrc": true, ".npmrc": true, ".pypirc": true, ".pgpass": true, ".my.cnf": true, ".htpasswd": true, ".git-credentials": true, ".dockerconfigjson": true,
	"id_rsa": true, "id_dsa": true, "id_ecdsa": true, "id_ed25519": true, "credentials": true, "secrets": true, ".envrc": true, ".dev.vars": true}
var secretFolders = map[string]bool{".ssh": true, ".aws": true, ".gnupg": true}

// holdsKeys: by its name the file is one for keys and passwords. Samples of such aren't.
func holdsKeys(path string) bool {
	parts := strings.Split(strings.ToLower(path), "/")
	name := parts[len(parts)-1]
	if slices.ContainsFunc(parts[:len(parts)-1], func(s string) bool { return secretFolders[s] }) {
		return !strings.HasSuffix(name, ".pub")
	}
	if n := len(parts); n > 1 && parts[n-2] == ".git" && name == "config" { // an address may have a token in it
		return true
	}
	for _, s := range []string{"example", "sample", "template", "dist"} {
		if strings.HasSuffix(name, "."+s) || strings.Contains(name, "."+s+".") {
			return false
		}
	}
	base, ext := name, filepath.Ext(name)
	if base != ext {
		base = strings.TrimSuffix(name, ext)
	}
	data := map[string]bool{".json": true, ".yaml": true, ".yml": true, ".toml": true, ".ini": true, ".txt": true, ".properties": true}[ext]
	return secretNames[name] || strings.HasPrefix(name, ".env.") || slices.ContainsFunc(secretEnds, func(e string) bool { return strings.HasSuffix(name, e) }) ||
		strings.HasSuffix(name, ".tfstate.backup") ||
		data && (secretNames[base] || base == "secret" || strings.HasPrefix(base, "service-account") || strings.HasPrefix(base, "service_account") || strings.HasPrefix(base, "client_secret"))
}

// listFiles answers GET /api/projects/:name/files?path=&path=...&rev=: the folders asked for, all that are open in the app at once.
// With the rev it has, and nothing changed: only {"same": true}.
func listFiles(name string, paths []string, rev string) (int, any) {
	p, status, why := openRoot(name)
	if p == nil {
		return status, why
	}
	defer p.root.Close()
	if len(paths) == 0 {
		paths = []string{""}
	}
	paths = paths[:min(len(paths), openMost)]
	out := struct {
		Rev     string    `json:"rev"`
		Same    bool      `json:"same,omitempty"`
		Folders []filesOf `json:"folders,omitempty"`
	}{}
	sum := fnv.New64a()
	at := make([]string, len(paths))
	for i, path := range paths {
		var f filesOf
		f, at[i] = p.list(path)
		fmt.Fprintf(sum, "%q %v %d\n", f.Path, f.Gone, f.More)
		for _, e := range f.Entries {
			fmt.Fprintf(sum, "%q %v %v %d\n", e.Name, e.Dir, e.Out, e.Size)
		}
		out.Folders = append(out.Folders, f)
	}
	if out.Rev = strconv.FormatUint(sum.Sum64(), 36); out.Rev == rev {
		out.Same, out.Folders = true, nil
		return 200, out
	}
	for i := range out.Folders {
		p.mark(at[i], out.Folders[i].Entries)
	}
	return 200, out
}

// list is one folder, and where it really is.
func (p *projectRoot) list(path string) (filesOf, string) {
	out := filesOf{Path: path, Entries: []fileEntry{}}
	at, err := p.follow(path)
	if err != nil {
		out.Gone = true
		return out, ""
	}
	f, err := p.root.OpenFile(at, os.O_RDONLY|syscall.O_NONBLOCK, 0) // a pipe in the folder's place wouldn't open
	if err != nil {
		out.Gone = true
		return out, ""
	}
	defer f.Close()
	all, err := f.ReadDir(-1)
	if err != nil && len(all) == 0 {
		out.Gone = true
		return out, ""
	}
	for _, d := range all {
		if d.Name() == ".DS_Store" || d.Name() == ".git" {
			continue
		}
		e := fileEntry{Name: d.Name(), Dir: d.IsDir(), Link: d.Type()&os.ModeSymlink != 0}
		if e.Link {
			to, err := p.follow(filepath.Join(at, e.Name))
			if fi, serr := p.root.Lstat(cmp.Or(to, ".")); err != nil || serr != nil {
				e.Out = true
			} else if e.Dir = fi.IsDir(); !e.Dir {
				e.Size, e.Secret = fi.Size(), holdsKeys(to)
			}
		}
		e.Secret = !e.Dir && (e.Secret || holdsKeys(filepath.Join(at, e.Name)))
		out.Entries = append(out.Entries, e)
	}
	slices.SortFunc(out.Entries, func(a, b fileEntry) int {
		if a.Dir != b.Dir {
			if a.Dir {
				return -1
			}
			return 1
		}
		return cmp.Or(strings.Compare(foldName(a.Name), foldName(b.Name)), strings.Compare(a.Name, b.Name))
	})
	if n := len(out.Entries) - filesMost; n > 0 {
		out.Entries, out.More = out.Entries[:filesMost], n
	}
	for i := range out.Entries {
		if e := &out.Entries[i]; !e.Dir && !e.Link {
			if fi, err := p.root.Lstat(filepath.Join(at, e.Name)); err == nil {
				e.Size = fi.Size()
			}
		}
	}
	return out, at
}

// mark says what git leaves out of the folder at, and what's to be quiet by its name. A repository of its own in there isn't left
// out, though the one around it does so: a project around repositories has them that way (around.go).
func (p *projectRoot) mark(at string, entries []fileEntry) {
	all := inQuiet(at)
	var ignored map[string]bool
	if len(entries) > 0 && p.repoOf(at) {
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name
		}
		ignored = ignoredBy(filepath.Join(p.dir, at), names)
	}
	around := at == "." && isAround(p.dir)
	for i := range entries {
		e := &entries[i]
		e.Quiet = all || quietNames[e.Name]
		if !ignored[e.Name] || around && e.Name == reposFolder {
			continue
		}
		if e.Dir {
			if _, err := p.root.Lstat(filepath.Join(at, e.Name, ".git")); err == nil {
				continue
			}
		}
		e.Ignored = true
	}
}

// repoOf: the folder is in a git repository that begins in the project.
func (p *projectRoot) repoOf(at string) bool {
	for {
		if _, err := p.root.Lstat(filepath.Join(at, ".git")); err == nil {
			return true
		}
		if at == "." {
			return false
		}
		at = filepath.Dir(at)
	}
}

// asksGit is git's output there; it only reads, and isn't waited for long.
func asksGit(dir, stdin string, args ...string) (string, bool) {
	return asksGitFor(8*time.Second, dir, stdin, args...)
}

func asksGitFor(long time.Duration, dir, stdin string, args ...string) (string, bool) {
	if !gitThere() {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), long)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir, "-c", "core.fsmonitor=false"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C")
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	var code *exec.ExitError
	return string(out), err == nil || errors.As(err, &code) && code.ExitCode() == 1 // check-ignore: none of them
}

func ignoredBy(dir string, names []string) map[string]bool {
	// With ./ before it a name that begins with a colon is only a name to git.
	out, _ := asksGit(dir, "./"+strings.Join(names, "\x00./")+"\x00", "check-ignore", "-z", "--stdin")
	set := map[string]bool{}
	for _, n := range strings.Split(out, "\x00") {
		set[strings.TrimPrefix(n, "./")] = true
	}
	return set
}

// ---- a name found by words ----

// foldName is a name for comparing: in small letters, and й and ё as one letter where the Mac's disk has them in two.
func foldName(s string) string {
	return strings.NewReplacer("и\u0306", "й", "е\u0308", "ё").Replace(strings.ToLower(s))
}

type foundFile struct {
	Path   string `json:"path"`
	Secret bool   `json:"secret,omitempty"`
}

// findFiles answers GET /api/projects/:name/find?q=: files with all the words in their path, the best first. What's quiet isn't looked through.
func findFiles(name, q string) (int, any) {
	p, status, why := openRoot(name)
	if p == nil {
		return status, why
	}
	defer p.root.Close()
	out := struct {
		Files []foundFile `json:"files"`
		More  bool        `json:"more,omitempty"`
	}{Files: []foundFile{}}
	words := strings.Fields(foldName(q))
	if len(words) == 0 {
		return 200, out
	}
	type hit struct {
		path string
		rank int
	}
	var hits []hit
	last := words[len(words)-1]
	for _, path := range p.names() {
		whole := foldName(path)
		if slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(whole, w) }) {
			continue
		}
		base := whole[strings.LastIndex(whole, "/")+1:]
		rank := 3
		switch {
		case base == last || strings.TrimSuffix(base, filepath.Ext(base)) == last:
			rank = 0
		case strings.HasPrefix(base, last):
			rank = 1
		case strings.Contains(base, last):
			rank = 2
		}
		hits = append(hits, hit{path, rank})
	}
	slices.SortFunc(hits, func(a, b hit) int {
		return cmp.Or(a.rank-b.rank, len(a.path)-len(b.path), strings.Compare(a.path, b.path))
	})
	for _, h := range hits {
		if fi, err := p.root.Lstat(h.path); err != nil || fi.IsDir() { // git still names one that was deleted
			continue
		}
		if len(out.Files) == foundNames {
			out.More = true
			break
		}
		out.Files = append(out.Files, foundFile{h.path, holdsKeys(h.path)})
	}
	return 200, out
}

// names are the paths of the project's files: git's list where there's git, else the folders gone through.
func (p *projectRoot) names() (out []string) {
	seen := map[string]bool{}
	add := func(path string) {
		if !seen[path] && len(out) < namesMost {
			seen[path] = true
			out = append(out, path)
		}
	}
	end := time.Now().Add(6 * time.Second)
	var repo, walk func(at string, deep int)
	repo = func(at string, deep int) {
		list, ok := asksGit(filepath.Join(p.dir, at), "", "ls-files", "-z", "-c", "-o", "--exclude-standard")
		if !ok {
			walk(at, deep)
			return
		}
		for _, n := range strings.Split(list, "\x00") {
			if n == "" || inQuiet(n) || filepath.Base(n) == ".DS_Store" {
				continue
			}
			path := filepath.Join(at, n)
			inner := strings.HasSuffix(n, "/") // a repository in the repository, or a submodule
			if !inner && deep < 4 {
				if fi, err := p.root.Lstat(path); err == nil && fi.IsDir() {
					inner = true
				}
			}
			if !inner {
				add(path)
			} else if deep < 4 && time.Now().Before(end) {
				repo(path, deep+1)
			}
		}
	}
	walk = func(at string, deep int) {
		fs.WalkDir(p.root.FS(), at, func(path string, d fs.DirEntry, err error) error {
			if time.Now().After(end) || len(out) >= namesMost {
				return fs.SkipAll
			}
			if err != nil {
				return nil
			}
			if !d.IsDir() {
				if d.Name() != ".DS_Store" {
					add(path)
				}
				return nil
			}
			if path != at && quietNames[d.Name()] {
				return fs.SkipDir
			}
			if _, err := p.root.Lstat(filepath.Join(path, ".git")); err == nil && path != at && deep < 4 {
				repo(path, deep+1)
				return fs.SkipDir
			}
			return nil
		})
	}
	if p.repoOf(".") {
		repo(".", 0)
	} else {
		walk(".", 0)
	}
	if isAround(p.dir) {
		for _, n := range reposIn(p.dir) {
			repo(filepath.Join(reposFolder, n), 1)
		}
	}
	return out
}

// ---- a file ----

type filePart struct {
	Name string `json:"name"`
	Kind string `json:"kind,omitempty"` // "text", "picture", "pdf", "binary", "secret"
	Type string `json:"type,omitempty"`
	Size int64  `json:"size"`
	Rev  string `json:"rev"`
	Same bool   `json:"same,omitempty"` // as at the rev asked with
	// Another file now than the one whose next part was asked for: from the beginning, then.
	Changed bool       `json:"changed,omitempty"`
	Text    string     `json:"text,omitempty"`
	Next    int64      `json:"next,omitempty"` // where the next part begins; none: that's all
	Data    string     `json:"data,omitempty"` // a picture
	Marks   []lineMark `json:"marks,omitempty"`
}

// openFile is a regular file in the project, and where it really is.
func (p *projectRoot) openFile(path string) (*os.File, os.FileInfo, string, error) {
	at, err := p.follow(path)
	if err != nil {
		return nil, nil, "", err
	}
	f, err := p.root.OpenFile(at, os.O_RDONLY|syscall.O_NONBLOCK, 0) // or a pipe would hold us until somebody writes to it
	if err != nil {
		return nil, nil, "", err
	}
	fi, err := f.Stat()
	if err == nil && !fi.Mode().IsRegular() {
		err = errNotFile
	}
	if err != nil {
		f.Close()
		return nil, nil, "", err
	}
	return f, fi, at, nil
}

var errNotFile = errors.New("not a file")

func fileTrouble(path string, err error) (int, any) {
	name := filepath.Base(path)
	switch {
	case errors.Is(err, errOutside):
		return 403, errBody(errOutside.Error())
	case errors.Is(err, fs.ErrNotExist):
		return 404, errBody(name + " isn't there any more")
	case errors.Is(err, fs.ErrPermission):
		return 403, errBody("Hegemon has no right to read " + name)
	case errors.Is(err, errNotFile):
		return 400, errBody(name + " isn't a file that can be shown")
	}
	return 500, errBody("Couldn't read " + name)
}

// content is what's shown of a path: the file, or with was the last commit's, for one that's gone.
type content struct {
	io.ReaderAt
	size    int64
	rev, at string
	close   func() error
}

func (p *projectRoot) content(path string, was bool) (c content, err error) {
	if was {
		c.at, c.close = filepath.Clean(path), func() error { return nil }
		c.ReaderAt, c.size, c.rev, err = p.committed(path)
		return c, err
	}
	f, fi, at, err := p.openFile(path)
	if err != nil {
		return c, err
	}
	return content{f, fi.Size(), fmt.Sprintf("%x-%x", fi.ModTime().UnixNano(), fi.Size()), at, f.Close}, nil
}

func (c content) all() ([]byte, error) { return io.ReadAll(io.NewSectionReader(c, 0, c.size)) }

type fileAsk struct {
	path  string
	since string // the rev the app has: nothing new, nothing sent
	from  int64  // a next part, of this rev
	rev   string
	open  bool // one with keys, asked for apart
	was   bool // as in the last commit
}

func askOf(q url.Values) fileAsk {
	from, _ := strconv.ParseInt(q.Get("from"), 10, 64)
	return fileAsk{path: q.Get("path"), since: q.Get("since"), from: from, rev: q.Get("rev"), open: q.Get("open") != "", was: q.Get("was") != ""}
}

// showFile answers GET /api/projects/:name/file?path=&since=, with &from=&rev= for a next part, &open=1 for one with keys, &was=1 for one that's gone.
func showFile(name string, ask fileAsk) (int, any) {
	p, status, why := openRoot(name)
	if p == nil {
		return status, why
	}
	defer p.root.Close()
	c, err := p.content(ask.path, ask.was)
	if err != nil {
		return fileTrouble(ask.path, err)
	}
	defer c.close()
	out := filePart{Name: filepath.Base(ask.path), Size: c.size, Rev: c.rev}
	if ask.since == out.Rev {
		out.Same = true
		return 200, out
	}
	if (holdsKeys(ask.path) || holdsKeys(c.at)) && !ask.open {
		out.Kind = "secret"
		return 200, out
	}
	if ask.from > 0 {
		if ask.rev != out.Rev {
			out.Changed = true
			return 200, out
		}
		out.Kind = "text"
		if out.Text, out.Next, err = textPart(c, ask.from, c.size); err != nil {
			return fileTrouble(ask.path, err)
		}
		return 200, out
	}
	head := make([]byte, 8000)
	n, err := c.ReadAt(head, 0)
	if err != nil && err != io.EOF {
		return fileTrouble(ask.path, err)
	}
	head = head[:n]
	out.Type = http.DetectContentType(head)
	switch {
	case strings.HasPrefix(string(head), "%PDF-"):
		out.Kind = "pdf"
	case isPicture(out.Type, c.at):
		if data, err := projectPicture(c); err == nil {
			out.Kind, out.Type, out.Data = "picture", http.DetectContentType(data), base64.StdEncoding.EncodeToString(data)
		} else {
			out.Kind = "binary"
		}
	case bytes.HasPrefix(head, []byte{0xff, 0xfe}) || bytes.HasPrefix(head, []byte{0xfe, 0xff}):
		out.Kind = "binary"
		if c.size <= partSize*4 {
			if data, err := c.all(); err == nil && len(data) > 1 {
				out.Kind, out.Text = "text", oneEnds(wideText(data))
			}
		}
	case !isText(head):
		out.Kind = "binary"
	default:
		out.Kind = "text"
		if out.Text, out.Next, err = textPart(c, 0, c.size); err != nil {
			return fileTrouble(ask.path, err)
		}
		out.Text = strings.TrimPrefix(out.Text, "\ufeff")
		if !ask.was && c.size <= 4<<20 {
			out.Marks = p.marks(c.at)
		}
	}
	return 200, out
}

// textPart is the text from there on, to a line's end.
func textPart(f io.ReaderAt, from, size int64) (string, int64, error) {
	b := make([]byte, partSize)
	n, err := f.ReadAt(b, from)
	if err != nil && err != io.EOF {
		return "", 0, err
	}
	b = b[:n]
	next := int64(0)
	if from+int64(n) < size && n > 0 {
		cut := bytes.LastIndexByte(b, '\n') + 1
		if cut == 0 { // one line, longer than a part: between two letters
			for cut = n; cut > n-utf8.UTFMax && cut > 1 && !utf8.RuneStart(b[cut-1]); {
				cut--
			}
			if cut > 1 { // that letter may be whole or not: it goes with the next part
				cut--
			}
			if cut > 1 && b[cut-1] == '\r' {
				cut--
			}
		}
		b, next = b[:cut], from+int64(cut)
	}
	return oneEnds(strings.ToValidUTF8(string(b), "\ufffd")), next, nil
}

func oneEnds(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

func wideText(b []byte) string {
	var order binary.ByteOrder = binary.LittleEndian
	if b[0] == 0xfe {
		order = binary.BigEndian
	}
	var u []uint16
	for i := 2; i+1 < len(b); i += 2 {
		u = append(u, order.Uint16(b[i:]))
	}
	return string(utf16.Decode(u))
}

// isText goes by the file's beginning: no zero bytes, and hardly any that aren't UTF-8 (an old text in another encoding is shown with
// marks in their place; mostly such, it's no text).
func isText(head []byte) bool {
	if bytes.IndexByte(head, 0) >= 0 {
		return false
	}
	bad := 0
	for b := head; len(b) > 0; {
		r, n := utf8.DecodeRune(b)
		if r == utf8.RuneError && n == 1 && len(b) >= utf8.UTFMax { // the last letter may be cut
			bad++
		}
		b = b[n:]
	}
	return bad*10 <= len(head)
}

var pictureEnds = map[string]bool{".heic": true, ".heif": true, ".tif": true, ".tiff": true, ".avif": true, ".bmp": true, ".icns": true, ".psd": true}

func isPicture(kind, path string) bool {
	return strings.HasPrefix(kind, "image/") && kind != "image/svg+xml" || pictureEnds[strings.ToLower(filepath.Ext(path))]
}

// projectPicture is a picture as the phone can show it. preparePicture takes a path, and gets a copy: the one in the project may be
// another by then.
func projectPicture(c content) ([]byte, error) {
	if c.size > pictureBytes {
		return nil, errors.New("too big")
	}
	data, err := c.all()
	if err != nil {
		return nil, err
	}
	switch http.DetectContentType(data) {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		if len(data) <= maxPicture {
			return data, nil
		}
	}
	tmp, err := os.CreateTemp("", "hegemon-file-*"+filepath.Ext(c.at))
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err = errors.Join(err, tmp.Close()); err != nil {
		return nil, err
	}
	return preparePicture(tmp.Name())
}

// passProjectFile answers GET /api/projects/:name/raw?path=: the file itself through the relay's store, to open in another program or to share.
func passProjectFile(name string, ask fileAsk) (int, any) {
	p, status, why := openRoot(name)
	if p == nil {
		return status, why
	}
	defer p.root.Close()
	c, err := p.content(ask.path, ask.was)
	if err != nil {
		return fileTrouble(ask.path, err)
	}
	defer c.close()
	if (holdsKeys(ask.path) || holdsKeys(c.at)) && !ask.open {
		return 403, errBody(filepath.Base(ask.path) + " may have keys in it")
	}
	if c.size > maxFile {
		return 413, errBody(tooBigFile(filepath.Base(ask.path), c.size))
	}
	data, err := c.all()
	if err != nil {
		return fileTrouble(ask.path, err)
	}
	return passData(filepath.Base(ask.path), data)
}
