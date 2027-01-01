package main

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// aroundRig is a project around two repositories: backend on "trunk" with a server's side of its own, tools without an address.
func aroundRig(t *testing.T) (main string) {
	main = gitRig(t)
	far := filepath.Join(t.TempDir(), "backend.git")
	makeRepo(t, repoAt(main, "tools"))
	from := filepath.Join(t.TempDir(), "backend")
	makeRepo(t, from)
	gitRun(t, from, "branch", "-m", "main", "trunk")
	gitRun(t, from, "clone", "-q", "--bare", from, far)
	gitRun(t, main, "clone", "-q", far, repoAt(main, "backend"))
	named(t, repoAt(main, "backend"))
	write(t, filepath.Join(repoAt(main, "backend"), ".env"), "KEY=b\n")
	noteRepos(main)
	return main
}

func named(t *testing.T, dir string) {
	gitRun(t, dir, "config", "user.name", "T")
	gitRun(t, dir, "config", "user.email", "t@localhost")
}

func openAll(t *testing.T, main string, n int, branch string, after ...string) workplace {
	t.Helper()
	w := workIn(t, main, n, branch)
	if err := w.openInner(after); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestAroundFile(t *testing.T) {
	main := aroundRig(t)
	l, ok := readAround(main)
	if !ok || len(l.Repos) != 2 || !strings.HasSuffix(l.Repos["backend"].URL, "backend.git") || l.Repos["tools"].URL != "" {
		t.Fatalf("%v %+v", ok, l.Repos)
	}
	if s := gitRun(t, main, "status", "--porcelain"); s != "" || !strings.Contains(read(filepath.Join(main, ".gitignore")), "\n/repos/\n") {
		t.Fatalf("not committed, or repos/ isn't ignored: %q", s)
	}
	if s := gitRun(t, main, "ls-files"); strings.Contains(s, "repos") || !strings.Contains(s, aroundFile) {
		t.Fatalf("in the private git: %s", s)
	}
	// What others wrote in the file stays.
	write(t, filepath.Join(main, aroundFile), `{"repos": {}, "mine": [1]}`)
	noteRepos(main)
	if l, _ := readAround(main); len(l.Repos) != 2 || l.rest["mine"] == nil {
		t.Fatal(read(filepath.Join(main, aroundFile)))
	}
	// A project of anyone's with such a file of another kind isn't one.
	write(t, filepath.Join(main, aroundFile), `{"name": "x"}`)
	if isAround(main) || innerRepos(main) != nil {
		t.Fatal("taken for one")
	}
}

func TestAroundCopy(t *testing.T) {
	main := aroundRig(t)
	w := openAll(t, main, 1, "hgm-aaaaaa")
	if len(w.Inner) != 2 || slices.Contains(w.Lacks, "repos/") {
		t.Fatalf("%d inside, lacks %q", len(w.Inner), w.Lacks)
	}
	b := w.Inner[0]
	if b.Base != "trunk" || gitBranch(b.Dir) != "hgm-aaaaaa" || read(filepath.Join(b.Dir, ".env")) != "KEY=b\n" || !sameRepo(repoAt(main, "backend"), b.Dir) {
		t.Fatalf("%+v", b)
	}
	if s := w.note(); !strings.Contains(s, "repos/backend, begun from trunk") || strings.Contains(s, "but not here, since git doesn't have them: repos/") {
		t.Fatal(s)
	}
	// Not committed: neither reported nor given away.
	write(t, filepath.Join(b.Dir, "new.txt"), "new\n")
	if err := w.innerLoose(); err == nil || !strings.Contains(err.Error(), "new.txt") {
		t.Fatal(err)
	}
	// Another task takes the copy: the unfinished goes to the branch, and comes back, in another copy too.
	o := openAll(t, main, 1, "hgm-bbbbbb")
	if o.Inner[0].Resumed || there(filepath.Join(o.Inner[0].Dir, "new.txt")) {
		t.Fatal("the other task sees unfinished work")
	}
	w = openAll(t, main, 2, "hgm-aaaaaa")
	if s := gitRun(t, w.Inner[0].Dir, "status", "--porcelain"); s != "?? new.txt" || !w.Inner[0].Resumed || w.Inner[1].Resumed {
		t.Fatalf("not as it was: %q", s)
	}
	gitRun(t, w.Inner[0].Dir, "add", "-A")
	gitRun(t, w.Inner[0].Dir, "commit", "-q", "-m", "New")
	if err := w.innerLoose(); err != nil {
		t.Fatal(err)
	}
	if err := w.unnamed("Done, all is well"); err == nil || !strings.Contains(err.Error(), "backend, the branch hgm-aaaaaa (1 commit)") || strings.Contains(err.Error(), "tools") {
		t.Fatal(err)
	}
	if err := w.unnamed("In backend, branch hgm-aaaaaa"); err != nil {
		t.Fatal(err)
	}
	// Done: the work stays on its branch, the empty one goes, main is where it was.
	head := gitHead(repoAt(main, "backend"))
	tidyCopy(w)
	if !hasBranch(repoAt(main, "backend"), "hgm-aaaaaa") || hasBranch(repoAt(main, "tools"), "hgm-aaaaaa") || gitBranch(w.Inner[0].Dir) != "" || gitHead(repoAt(main, "backend")) != head {
		t.Fatal("the branches aren't as they should be")
	}
	// Another one doesn't have it, and is told; one that continues it begins from it; the task itself goes on in it.
	if o = openAll(t, main, 1, "hgm-bbbbbb"); there(filepath.Join(o.Inner[0].Dir, "new.txt")) || !slices.Equal(o.Inner[0].Left, []string{"hgm-aaaaaa"}) {
		t.Fatalf("%+v", o.Inner[0])
	}
	if o = openAll(t, main, 2, "hgm-cccccc", "hgm-aaaaaa"); !there(filepath.Join(o.Inner[0].Dir, "new.txt")) || o.Inner[0].From != "hgm-aaaaaa" || o.Inner[0].Resumed {
		t.Fatalf("%+v", o.Inner[0])
	}
	if o = openAll(t, main, 1, "hgm-aaaaaa"); !there(filepath.Join(o.Inner[0].Dir, "new.txt")) || !o.Inner[0].Resumed {
		t.Fatalf("%+v", o.Inner[0])
	}
}

// The user looks at a task's branch in the project's folder: the others still begin from the main one.
func TestAroundBase(t *testing.T) {
	main := aroundRig(t)
	back := repoAt(main, "backend")
	gitRun(t, back, "switch", "-q", "-c", "hgm-zzzzzz")
	if b := innerBase(back); b != "trunk" {
		t.Fatal(b)
	}
	gitRun(t, back, "switch", "-q", "-c", "develop")
	w := openAll(t, main, 1, "hgm-aaaaaa")
	gitRun(t, back, "switch", "-q", "trunk") // later: the task's stays
	if b := w.innerPlace("backend").Base; b != "develop" {
		t.Fatal(b)
	}
	// One without a commit is left out, and the task begins all the same.
	os.MkdirAll(repoAt(main, "empty"), 0o755)
	gitRun(t, repoAt(main, "empty"), "init", "-q", "-b", "main")
	if w = openAll(t, main, 1, "hgm-bbbbbb"); len(w.Inner) != 2 {
		t.Fatalf("%d", len(w.Inner))
	}
}

// Nothing is lost when a copy goes, and what a task cloned into it itself comes to the project.
func TestAroundCopyGoes(t *testing.T) {
	main := aroundRig(t)
	w := openAll(t, main, 1, "hgm-aaaaaa")
	b := w.Inner[0]
	commit(t, b.Dir, "b.txt", "half\n", "Half")
	write(t, filepath.Join(b.Dir, "loose.txt"), "loose\n")
	write(t, filepath.Join(b.Dir, ".env"), "KEY=changed\n")
	makeRepo(t, repoAt(w.Dir, "found"))
	write(t, filepath.Join(repoAt(w.Dir, "data"), "x"), "x")
	if err := dropCopy(main, w.Dir); err != nil {
		t.Fatal(err)
	}
	if there(w.Dir) {
		t.Fatal("it's there")
	}
	back := repoAt(main, "backend")
	if s := gitRun(t, back, "show", "hgm-aaaaaa:loose.txt"); s != "loose" || gitRun(t, back, "log", "-1", "--format=%s", "hgm-aaaaaa~1") != "Half" {
		t.Fatal("unfinished work is lost")
	}
	if len(worktreesOf(back)) != 0 {
		t.Fatal(worktreesOf(back))
	}
	if gitHead(repoAt(main, "found")) == "" {
		t.Fatal("the task's clone is lost")
	}
	kept, _ := filepath.Glob(filepath.Join(keptDir(main), "was", "*", "repos", "*", "*"))
	env, _ := filepath.Glob(filepath.Join(keptDir(main), "was", "*", "repos", "backend", ".env"))
	if len(env) != 1 || read(env[0]) != "KEY=changed\n" || !slices.ContainsFunc(kept, func(p string) bool { return strings.HasSuffix(p, "repos/data/x") }) {
		t.Fatalf("kept %q", kept)
	}
}

// A renamed project and its copies find each other, with the repositories in them.
func TestAroundMoves(t *testing.T) {
	main := aroundRig(t)
	w := openAll(t, main, 1, "hgm-aaaaaa")
	write(t, filepath.Join(w.Inner[0].Dir, "x.txt"), "x\n")
	to := filepath.Join(filepath.Dir(main), "moved")
	if err := moveFolder(main, to); err != nil {
		t.Fatal(err)
	}
	if o := openAll(t, to, 1, "hgm-aaaaaa"); read(filepath.Join(o.Inner[0].Dir, "x.txt")) != "x\n" || o.Dir == w.Dir {
		t.Fatal("not found")
	}
}

func TestAroundLand(t *testing.T) {
	main := aroundRig(t)
	w := openAll(t, main, 1, "hgm-aaaaaa")
	b := w.Inner[0]
	commit(t, b.Dir, "b.txt", "b\n", "B")
	write(t, filepath.Join(repoAt(main, "backend"), "a.txt"), "the user's\n")
	l, err := land(b)
	if err != nil || len(l.Commits) != 1 {
		t.Fatal(err)
	}
	if back := repoAt(main, "backend"); read(filepath.Join(back, "b.txt")) != "b\n" || read(filepath.Join(back, "a.txt")) != "the user's\n" || gitBranch(back) != "trunk" {
		t.Fatal("not merged, or the user's work is gone")
	}
}

// A task from its start to its report, and once more after it.
func TestAroundTask(t *testing.T) {
	r, main := twoRig(t)
	makeRepo(t, repoAt(main, "backend"))
	noteRepos(main)
	r.add("A")
	r.doing("A")
	key := r.todo("A").Key
	dir := copyDir(main, 1)
	at := repoAt(dir, "backend")
	if gitBranch(at) != key {
		t.Fatalf("%q", gitBranch(at))
	}
	r.got("repos/backend, begun from main")
	named(t, at)
	write(t, filepath.Join(at, "b.txt"), "b\n")
	if _, err := r.say("A", "done", "Done"); err == nil || !strings.Contains(err.Error(), "b.txt") {
		t.Fatal(err)
	}
	gitRun(t, at, "add", "-A")
	gitRun(t, at, "commit", "-q", "-m", "B")
	if _, err := r.say("A", "done", "Done"); err == nil || !strings.Contains(err.Error(), "the report has to say so") {
		t.Fatal(err)
	}
	r.mustSay("A", "merge", "", "NOT merged, and not to be: 1 commit in repos/backend")
	r.mustSay("A", "land", "", "NOT merged, and not to be: 1 commit in repos/backend")
	r.mustSay("A", "done", "Done: in backend, the branch "+key, "Noted")
	r.idle("A")
	t0 := r.doneTodo("A")
	run := t0.Runs[len(t0.Runs)-1]
	i := slices.IndexFunc(run.Repos, func(p RepoMark) bool { return p.Path == "repos/backend" })
	if i < 0 || len(run.Repos[i].Unfinished) != 1 || run.Repos[i].Unfinished[0].Name != key || len(run.Repos[i].Unfinished[0].Commits) != 1 {
		t.Fatalf("%+v", run.Repos)
	}
	if there(filepath.Join(repoAt(main, "backend"), "b.txt")) {
		t.Fatal("it was merged by itself")
	}
}

// ---- making one ----

func (r *autoRig) repos(to, text, agreed string) (string, error) {
	r.t.Helper()
	for range 200 {
		out, err := handleLocal(localRequest{Cmd: "repos", Chat: r.c.meta.ID, To: to, Text: text, Agreed: agreed})
		if err != nil || !strings.HasPrefix(out, waitWord+"\n") {
			return out, err
		}
		time.Sleep(50 * time.Millisecond)
	}
	r.t.Fatal("it hangs")
	return "", nil
}

func TestMakeAroundOne(t *testing.T) {
	r, main := twoRig(t)
	gitRun(t, main, "remote", "add", "origin", "https://me:secret@git.corp.example:8443/team/shop.git")
	gitRun(t, main, "branch", "hgm-qqqqqq")
	tree := filepath.Join(t.TempDir(), "tree") // the user's own worktree
	gitRun(t, main, "worktree", "add", "-q", tree, "-b", "side")
	workIn(t, main, 1, "hgm-aaaaaa")
	write(t, filepath.Join(copyDir(main, 1), "half.txt"), "half\n")
	write(t, filepath.Join(main, "my-notes.md"), "mine\n")
	write(t, filepath.Join(main, "a.txt"), "changed\n")
	was := gitRun(t, main, "status", "--porcelain")

	out, err := r.repos("around", "", "")
	if err != nil || !strings.Contains(out, "Nothing has been changed") || !strings.Contains(out, "repos/shop") || !there(filepath.Join(main, "a.txt")) {
		t.Fatal(out, err)
	}
	if out, err = r.repos("around", "", "yes"); err != nil || !strings.Contains(out, "my-notes.md") || strings.Contains(out, "secret") {
		t.Fatal(out, err)
	}
	shop := repoAt(main, "shop")
	if gitRun(t, shop, "status", "--porcelain") != was || !there(filepath.Join(shop, "build", "big")) || !there(filepath.Join(shop, ".env")) || !hasBranch(shop, "hgm-qqqqqq") {
		t.Fatal("not all of it is there")
	}
	if gitRun(t, shop, "show", "hgm-aaaaaa:half.txt") != "half" {
		t.Fatal("a task's unfinished work is lost")
	}
	if gitRun(t, tree, "rev-parse", "--abbrev-ref", "HEAD") != "side" {
		t.Fatal("the user's worktree is cut off")
	}
	in, _ := os.ReadDir(main)
	var names []string
	for _, e := range in {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{".git", ".gitignore", aroundFile, "repos"}) || gitRun(t, main, "status", "--porcelain") != "" || whyOneByOne(main) != "" {
		t.Fatalf("%q", names)
	}
	if s := read(filepath.Join(main, aroundFile)); strings.Contains(s, "secret") || !strings.Contains(s, "git.corp.example:8443/team/shop.git") {
		t.Fatal(s)
	}
	if w := openAll(t, main, 1, "hgm-aaaaaa"); read(filepath.Join(w.Inner[0].Dir, "half.txt")) != "half\n" {
		t.Fatal("the task doesn't go on where it was")
	}
}

// Cut off halfway, it's finished by the next call.
func TestMakeAroundCut(t *testing.T) {
	r, main := twoRig(t)
	into := filepath.Join(main, movingFolder, "one")
	os.MkdirAll(into, 0o755)
	if err := os.Rename(filepath.Join(main, "a.txt"), filepath.Join(into, "a.txt")); err != nil {
		t.Fatal(err)
	}
	if out, err := r.repos("around", "", "yes"); err != nil {
		t.Fatal(out, err)
	}
	if s := gitRun(t, repoAt(main, "one"), "status", "--porcelain"); s != "" || !isAround(main) || there(filepath.Join(main, movingFolder)) {
		t.Fatalf("%q", s)
	}
}

func TestMakeAroundSeveral(t *testing.T) {
	r, main := twoRig(t)
	os.RemoveAll(filepath.Join(main, ".git"))
	makeRepo(t, filepath.Join(main, "front"))
	makeRepo(t, filepath.Join(main, "back"))
	write(t, filepath.Join(main, "back", "loose"), "x")
	if h := aroundHint(main); h != "several" {
		t.Fatal(h)
	}
	if out, err := r.repos("around", "", "yes"); err != nil {
		t.Fatal(out, err)
	}
	if !slices.Equal(innerRepos(main), []string{"back", "front"}) || !there(filepath.Join(repoAt(main, "back"), "loose")) || !there(filepath.Join(main, "a.txt")) {
		t.Fatal(innerRepos(main))
	}
	if s := gitRun(t, main, "ls-files"); s != aroundFile { // the rest, and .gitignore, which was there and not committed, is for the agent to look at
		t.Fatal(s)
	}
}

func TestMakeAroundBusy(t *testing.T) {
	r, main := twoRig(t)
	r.add("A")
	r.doing("A")
	if _, err := r.repos("around", "", "yes"); err == nil || !strings.Contains(err.Error(), r.todo("A").Key) || !isRepo(main) {
		t.Fatal(err)
	}
}

func TestReposAdd(t *testing.T) {
	r, main := twoRig(t)
	from := filepath.Join(t.TempDir(), "lib")
	makeRepo(t, from)
	if out, err := r.repos("add", from, ""); err != nil || !strings.Contains(out, "✓ lib") {
		t.Fatal(out, err)
	}
	if !isAround(main) || gitHead(repoAt(main, "lib")) != gitHead(from) || gitRun(t, main, "status", "--porcelain") != "" {
		t.Fatal("not added")
	}
	// Again: it's there. Something else of that name: refused.
	if _, err := r.repos("add", from, ""); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "lib")
	makeRepo(t, other)
	if _, err := r.repos("add", other, ""); err == nil || !strings.Contains(err.Error(), "--name") {
		t.Fatal(err)
	}
	// Gone (another computer): brought again.
	os.RemoveAll(repoAt(main, "lib"))
	if out, err := r.repos("", "", ""); err != nil || !strings.Contains(out, "not here: lib") {
		t.Fatal(out, err)
	}
	if out, err := r.repos("clone", "", ""); err != nil || gitHead(repoAt(main, "lib")) == "" {
		t.Fatal(out, err)
	}
	left, _ := filepath.Glob(filepath.Join(main, reposFolder, ".clone*"))
	if len(left) > 0 {
		t.Fatal(left)
	}
}

// A server that wants a password: it's said, nobody is asked, nothing hangs, and nothing of a clone is left.
func TestCloneAsks(t *testing.T) {
	r, main := twoRig(t)
	bin := t.TempDir()
	real, _ := lookGit()
	write(t, filepath.Join(bin, "git"), "#!/bin/sh\nfor a in \"$@\"; do if [ \"$a\" = clone ]; then\n[ \"$GIT_TERMINAL_PROMPT\" = 0 ] || sleep 60\ncase \"$GIT_SSH_COMMAND\" in *BatchMode=yes*) ;; *) sleep 60;; esac\necho \"$SAY\" >&2; exit 128; fi; done\nexec "+real+" \"$@\"\n")
	os.Chmod(filepath.Join(bin, "git"), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	for say, want := range map[string]string{
		"fatal: could not read Username for 'https://gitlab.corp.example': terminal prompts disabled": "no sign-in",
		"git@git.corp.example: Permission denied (publickey).":                                        "no sign-in",
		"Host key verification failed.":                                                               "server's key",
		"ssh: Could not resolve hostname git.corp.example: nodename nor servname provided":            "VPN",
		"remote: The project you were looking for could not be found or you don't have permission":    "no such repository",
	} {
		t.Setenv("SAY", say)
		out, err := r.repos("add", "ssh://git@git.corp.example:2222/team/shop.git", "")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %q %v", say, out, err)
		}
	}
	in, _ := os.ReadDir(filepath.Join(main, reposFolder))
	if len(in) > 0 {
		t.Fatal("something is left of it")
	}
}

func TestRepoLink(t *testing.T) {
	for in, want := range map[string]string{
		"git@gitlab.com:group/sub/shop.git":                "git@gitlab.com:group/sub/shop.git shop",
		"work:team/shop":                                   "work:team/shop shop",
		"git@host:/srv/git/shop.git":                       "git@host:/srv/git/shop.git shop",
		"ssh://git@git.corp.example:2222/team/shop.git":    "ssh://git@git.corp.example:2222/team/shop.git shop",
		"https://bitbucket.org/team/shop/":                 "https://bitbucket.org/team/shop shop",
		"gitlab.com/group/shop":                            "https://gitlab.com/group/shop shop",
		"https://gitlab.com/g/s/shop/-/tree/main?ref=x":    "https://gitlab.com/g/s/shop shop",
		"https://github.com/team/shop/pull/12":             "https://github.com/team/shop shop",
		"http://git.local:3000/team/shop.git":              "http://git.local:3000/team/shop.git shop",
		"https://dev.azure.com/org/project/_git/my%20shop": "https://dev.azure.com/org/project/_git/my%20shop my-20shop",
		"--upload-pack=touch /tmp/x":                       "",
		"ext::sh -c touch% /tmp/x":                         "",
		"file:///etc":                                      "",
		"look at this":                                     "",
		"https://github.com":                               "",
		"ssh://-oProxyCommand=x/y":                         "",
	} {
		got, err := repoLink(in)
		if err == nil {
			got += " " + repoName(got)
		}
		if got != want {
			t.Errorf("%q: %q, %v", in, got, err)
		}
	}
	if s := cleanLink("https://me:tok@git.x/y.git"); s != "https://git.x/y.git" {
		t.Error(s)
	}
}

func TestNewAround(t *testing.T) {
	focusSetup(t)
	name, err := newAround([]string{"git@gitlab.com:one/Backend.git", "https://git.corp.example/two/Backend"})
	if err != nil || name != "backend" {
		t.Fatal(name, err)
	}
	dir := filepath.Join(conf().ProjectsDir, name)
	l, ok := readAround(dir)
	if !ok || l.Repos["Backend"].URL != "git@gitlab.com:one/Backend.git" || l.Repos["Backend-2"].URL == "" {
		t.Fatalf("%+v", l.Repos)
	}
	if isRepo(dir) && gitRun(t, dir, "status", "--porcelain") != "" {
		t.Fatal("not committed")
	}
	if _, err := newAround([]string{"nonsense"}); err == nil {
		t.Fatal("made of nothing")
	}
}

func TestAroundHint(t *testing.T) {
	main := gitRig(t)
	if h := aroundHint(main); h != "" {
		t.Fatal(h)
	}
	gitRun(t, main, "remote", "add", "origin", "git@git.corp.example:team/x.git")
	if h := aroundHint(main); h != "" { // the user's own
		t.Fatal(h)
	}
	for range 3 {
		gitRun(t, main, "-c", "user.name=Other", "-c", "user.email=o@corp.example", "commit", "-q", "--allow-empty", "-m", "theirs")
	}
	if h := aroundHint(main); h != "shared" {
		t.Fatal(h)
	}
}

// Other projects are told nothing of it, and work as they did.
func TestAroundOnlyThere(t *testing.T) {
	r, main := twoRig(t)
	makeRepo(t, repoAt(main, "backend")) // a folder of that name, no file
	r.add("A")
	r.doing("A")
	if there(repoAt(copyDir(main, 1), "backend")) || placeAt(main, 1, "hgm-aaaaaa", "main").innerNote() != "" {
		t.Fatal("taken for one around repositories")
	}
	c := r.at()
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := c.aroundNote(); s != "" {
		t.Fatal(s)
	}
}

// The command says whose chat it's in: without that the server knows no chat, and nothing else would show it.
func TestReposSaysItsChat(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "hgm") // a socket's path has to be short
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	l, err := net.Listen("unix", filepath.Join(dir, "s"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	got := make(chan localRequest, 1)
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		var r localRequest
		json.NewDecoder(conn).Decode(&r)
		got <- r
		json.NewEncoder(conn).Encode(localReply{Out: "fine"})
	}()
	t.Setenv("LUNOKOD_SOCKET", filepath.Join(dir, "s"))
	t.Setenv("LUNOKOD_CHAT", "")
	if cmdRepos([]string{"clone"}) == nil {
		t.Fatal("outside a chat")
	}
	t.Setenv("LUNOKOD_CHAT", "abc")
	if err := cmdRepos([]string{"clone"}); err != nil {
		t.Fatal(err)
	}
	if r := <-got; r.Chat != "abc" || r.Cmd != "repos" || r.To != "clone" {
		t.Fatalf("%+v", r)
	}
}

// Whoever works in the project is told where a repository's own instructions are: no agent is given all of them by itself.
func TestAroundInstructions(t *testing.T) {
	r, main := twoRig(t)
	write(t, filepath.Join(main, aroundFile), `{"repos": {}}`)
	makeRepo(t, repoAt(main, "shop"))
	write(t, filepath.Join(repoAt(main, "shop"), "AGENTS.md"), "Tabs.")
	gitRun(t, repoAt(main, "shop"), "add", "-A")
	gitRun(t, repoAt(main, "shop"), "commit", "-q", "-m", "Rules")
	c := r.at()
	c.mu.Lock()
	own, chat := c.ownRules(), c.aroundNote()
	c.mu.Unlock()
	for what, s := range map[string]string{"chat": chat, "in a copy": openAll(t, main, 1, "hgm-aaaaaa").note(),
		"in the folder": rulesFor(Todo{ID: "x"}, nil, own), "reads": rulesFor(Todo{ID: "x", ReadOnly: true}, nil, own)} {
		if !strings.Contains(s, "repos/shop/AGENTS.md") || strings.Contains(s, "repos/shop/CLAUDE.md") || !strings.Contains(s, "Before you change anything in one, read them") {
			t.Errorf("%s: %s", what, s)
		}
	}
}
