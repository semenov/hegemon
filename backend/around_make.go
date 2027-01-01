package main

// `hegemon repos`: making a project around repositories (around.go), and bringing them in. The server does the work, not the
// command: an agent's sandbox may close the network or .git, and a clone outlives the agent's turn.

import (
	"bytes"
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
	"sync"
	"syscall"
	"time"
)

const reposUsage = `usage: hegemon repos                                the repositories this project lies around, and how it works
       hegemon repos add <address or folder>...     bring repositories in, into repos/ (--name <name>: under that name, for one)
       hegemon repos clone                          bring in those that hegemon.json names and that aren't here
       hegemon repos around                         what would be done to make this project one around repositories; changes nothing
       hegemon repos around --agreed                do it, once the user has said yes
       hegemon repos send <task> [--agreed]         what of a finished task would be sent to its repositories' servers for review; --agreed sends it, once the user has said yes
       ` + requestUsage + `
                                                    in a task's session: what the request for its branch is to say; sends nothing`

// aroundPrompt is for the chats: it leads to `hegemon repos`, which says the rest.
const aroundPrompt = `A project around clean repositories. Lunokod can keep a private project (notes, tools, rules for the agents, with a git of its own) around one or several repositories in which nothing of the user's own may lie: a company's, a public one's, somebody else's; on any server, or on none. Offer it, in a sentence, when it's plainly the case: the user wants private notes, plans or tools kept, or you're about to write them, in a repository that others see; or the project's folder holds several repositories and no git of its own. Once is enough: if they don't want it, leave it. How it works and what to run: hegemon repos. A project that's there already is made into one only after the user's yes.`

const aroundRev = inboxRev + 1

func (c *Chat) tellAround() bool {
	return c.ofProject() && !c.isPlanning() && c.meta.PromptRev < aroundRev
}

const aroundSteps = `How it lies: the project's folder has a private git (CLAUDE.md, notes, tools), and in repos/ are the repositories, each with its own git, which the private one ignores. hegemon.json in the project's folder says so, and names their addresses. Tasks work in copies that have the repositories in the same places; what a task does in one stays on the task's branch there, not merged and not sent, until the user says so.

To make one:
- a new project: hegemon handoff --new, with the addresses in the text; or the user does it in the app: New, "Around repositories";
- this project: hegemon repos around says what would be moved where, and what's in the way. Tell the user that in a few sentences, ask, and on their yes: hegemon repos around --agreed;
- one more repository: hegemon repos add <address or folder>. With a private git here already, that alone makes the project one around repositories.`

// ---- the command ----

func cmdRepos(args []string) error {
	r := localRequest{Cmd: "repos", Chat: os.Getenv("HEGEMON_CHAT")}
	if len(args) > 0 {
		r.To, args = args[0], args[1:]
	}
	var links []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case r.To == "around" && a == "--agreed":
			r.Agreed = "yes"
		case r.To == "send" && a == "--agreed":
			r.Agreed = "yes"
		case (r.To == "send" || r.To == "request") && !strings.HasPrefix(a, "-") && r.Key == "":
			r.Key = a
		case r.To == "request" && a == "--title" && i+1 < len(args):
			i++
			r.Title = args[i]
		case r.To == "request" && a == "--branch" && i+1 < len(args):
			i++
			r.Part = args[i]
		case r.To == "add" && a == "--name" && i+1 < len(args):
			i++
			r.Key = args[i]
		case r.To == "add" && !strings.HasPrefix(a, "-"):
			if p := expandHome(a); !strings.Contains(a, ":") && (strings.HasPrefix(a, ".") || isDir(p)) {
				a, _ = filepath.Abs(p)
			}
			links = append(links, a)
		default:
			return errors.New(reposUsage)
		}
	}
	sends := r.To == "send" || r.To == "request"
	if !slices.Contains([]string{"", "add", "clone", "around", "send", "request"}, r.To) || (r.To == "add") != (len(links) > 0) || !sends && r.Key != "" && len(links) != 1 || sends && r.Key == "" || r.To == "request" && r.Title == "" {
		fmt.Println(reposUsage)
		return nil
	}
	if r.Chat == "" {
		return errors.New("this works only in a Lunokod chat (in one that was open before an update, after Claude restarts)")
	}
	r.Text = strings.Join(links, "\n")
	if r.To == "request" {
		var err error
		if r.Text, err = taskFromStdin(); err != nil {
			return err
		}
	}
	said := ""
	for {
		a, err := askLocal(r)
		if err != nil {
			return err
		}
		if a.Error != "" {
			return errors.New(a.Error)
		}
		now, waits := strings.CutPrefix(a.Out, waitWord+"\n")
		if !waits {
			fmt.Println(a.Out)
			return nil
		}
		if now != said {
			fmt.Println(now)
			said = now
		}
		time.Sleep(time.Second)
	}
}

// reposCommand is the server's side. room: said in a task's session. No lock held.
func (c *Chat) reposCommand(r localRequest, room *Chat) (string, error) {
	if c.isPlanning() || !c.ofProject() {
		return "", errors.New("this is for a project: its own chat does it")
	}
	c.mu.Lock()
	main := c.mainDir()
	c.mu.Unlock()
	if err := folderReady(main); err != nil {
		return "", err
	}
	switch r.To {
	case "":
		if room == nil {
			noteRepos(main)
		}
		return c.reposText(main), nil
	case "around":
		if room != nil {
			return "", errors.New("the project's chat does that, with the user: say in your report that it may be worth it")
		}
		return c.makeAround(main, r.Agreed != "")
	case "send":
		return c.sendCommand(r, room)
	case "request":
		return c.draftRequest(r, room)
	}
	var want []wantedRepo
	list, made := readAround(main)
	if r.To == "clone" {
		if !made {
			return "", errors.New("there's no " + aroundFile + " here that names repositories: hegemon repos says how to begin")
		}
		for name, e := range list.Repos {
			if !there(repoAt(main, name)) || cloneOf(main, name) != nil {
				if e.URL == "" {
					return "", fmt.Errorf("%s has no address in %s: put the repository into %s/%s by hand", name, aroundFile, reposFolder, name)
				}
				link, err := repoLink(e.URL)
				if err != nil || repoNameBad(name) {
					return "", fmt.Errorf("%s in %s: a name that can be a folder's, and an address, are needed", name, aroundFile)
				}
				want = append(want, wantedRepo{name, link})
			}
		}
		slices.SortFunc(want, func(a, b wantedRepo) int { return strings.Compare(a.name, b.name) })
		if len(want) == 0 {
			return "All the repositories are here.\n\n" + c.reposText(main), nil
		}
	} else {
		if !isRepo(main) {
			return "", errors.New("the project's folder has no git of its own: hegemon repos around first")
		}
		for _, s := range strings.Split(r.Text, "\n") {
			link, err := repoLink(s)
			if err != nil {
				return "", err
			}
			name := repoName(link)
			if r.Key != "" {
				name = r.Key
			}
			if repoNameBad(name) {
				return "", fmt.Errorf("%q can't be a folder's name: give one with --name", name)
			}
			want = append(want, wantedRepo{name, link})
		}
	}
	out, wait, err := bringRepos(main, want)
	if err != nil || wait {
		return out, err
	}
	noteRepos(main)
	out += savedAround(main)
	if room != nil {
		if err := c.openAdded(room, want); err != nil {
			return "", err
		}
	}
	listChanged()
	return out + "\n\n" + c.reposText(main), nil
}

func repoNameBad(name string) bool { return !nameRe.MatchString(name) }

type wantedRepo struct{ name, link string }

// openAdded gets them into the copy of the task that asked for them.
func (c *Chat) openAdded(room *Chat, want []wantedRepo) error {
	room.mu.Lock()
	id := room.meta.Task
	room.mu.Unlock()
	c.autoMu.Lock()
	defer c.autoMu.Unlock()
	c.mu.Lock()
	w, copied := c.workplaceOf(id)
	c.mu.Unlock()
	if !copied {
		return nil
	}
	for _, x := range want {
		i := w.innerPlace(x.name)
		if i.Base == "" || sameRepo(i.Main, i.Dir) {
			continue
		}
		if err := i.openRepo(nil); err != nil {
			return err
		}
		c.mu.Lock()
		if at := c.todoAt(id); at >= 0 {
			if t := &c.todos[at]; len(t.Runs) > 0 {
				run := t.lastRun()
				if !slices.ContainsFunc(run.Repos, func(m RepoMark) bool { return m.Path == i.Repo }) {
					run.Repos = append(run.Repos, i.mark())
					c.todosChanged()
				}
			}
		}
		c.mu.Unlock()
	}
	return nil
}

// reposText is how it stands.
func (c *Chat) reposText(main string) string {
	list, ok := readAround(main)
	if !ok {
		return "This project isn't one around repositories.\n\n" + aroundSteps
	}
	var b strings.Builder
	b.WriteString("This project lies around these repositories, in " + tildePath(filepath.Join(main, reposFolder)) + ":\n")
	names := reposIn(main)
	c.mu.Lock()
	called := map[string]string{}
	for _, l := range [][]Todo{c.todos, c.doneTodos} {
		for _, t := range l {
			called[t.Key] = clip(oneLine(t.name()), 100)
		}
	}
	c.mu.Unlock()
	for _, name := range names {
		repo := repoAt(main, name)
		base := innerBase(repo)
		fmt.Fprintf(&b, "- %s: %s", name, orWord(cleanLink(originOf(repo)), "no address, only on this "+computer))
		switch {
		case gitHead(repo) == "":
			b.WriteString("; no commits yet, so tasks don't get it")
		case base == "":
			b.WriteString("; it's on no branch, so tasks don't get it: switch it to its main one")
		default:
			b.WriteString("; tasks begin from " + base)
		}
		if n := len(uncommitted(repo)); n > 0 {
			fmt.Fprintf(&b, "; %s not committed", plural(n, "file"))
		}
		b.WriteString("\n")
		if base == "" {
			continue
		}
		for _, br := range taskBranches(repo, base) {
			fmt.Fprintf(&b, "  - %s, %s not in %s", br, plural(len(commitsIn(repo, "refs/heads/"+base+"..refs/heads/"+br)), "commit"), base)
			if t := called[strings.TrimSuffix(br, "-together")]; t != "" {
				fmt.Fprintf(&b, ": %q", t)
			}
			b.WriteString("\n")
		}
	}
	if len(names) == 0 {
		b.WriteString("(none yet)\n")
	}
	var lacks []string
	for name := range list.Repos {
		if !slices.Contains(names, name) {
			lacks = append(lacks, name)
		}
	}
	if slices.Sort(lacks); len(lacks) > 0 {
		b.WriteString("Named in " + aroundFile + ", but not here: " + strings.Join(lacks, ", ") + ". hegemon repos clone brings them; it may take minutes, so run it in the background. One that isn't wanted any more: take it out of the file.\n")
	}
	if why, _ := oneByOne(main); why != "" {
		b.WriteString(why + "\n")
	}
	return b.String() + "\n" + reposUsage
}

func orWord(s, or string) string {
	if s == "" {
		return or
	}
	return s
}

// ---- the file, .gitignore and the first commit ----

// noteRepos writes down the repositories that are in repos/ and not in the file, however they came there.
func noteRepos(main string) {
	l, ok := readAround(main)
	names := reposIn(main)
	if !ok && len(names) == 0 {
		return
	}
	if l.Repos == nil {
		l.Repos = map[string]repoEntry{}
	}
	changed := !ok
	for _, name := range names {
		e, known := l.Repos[name]
		if at := cleanLink(originOf(repoAt(main, name))); !known || e.URL == "" && at != "" {
			l.Repos[name], changed = repoEntry{at}, changed || !known || e.URL != at
		}
	}
	if changed {
		if err := l.write(main); err != nil {
			log.Printf("%s: %v", main, err)
		}
		savedAround(main)
	}
}

const reposIgnored = "/" + reposFolder + "/"

// savedAround has the private git ignore repos/ and commits the file. It says what couldn't be done, "" if all is well.
func savedAround(main string) string {
	if !isRepo(main) {
		return ""
	}
	// Whatever branch or commit is looked at, `git add -A` mustn't take a repository in: also where .gitignore doesn't say so yet.
	if common, err := git(main, "rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil {
		addLine(filepath.Join(common, "info", "exclude"), reposIgnored)
	}
	files := []string{aroundFile}
	was, _ := git(main, "status", "--porcelain", "--", ".gitignore")
	if addLine(filepath.Join(main, ".gitignore"), reposIgnored) && was == "" {
		files = append(files, ".gitignore")
	}
	if s, _ := git(main, append([]string{"status", "--porcelain", "--"}, files...)...); s == "" {
		return ""
	}
	_, err := git(main, append([]string{"add", "--"}, files...)...)
	if err == nil {
		_, err = git(main, slices.Concat(ownName(main), []string{"-c", "commit.gpgsign=false", "commit", "-q", "--no-verify", "-m", "The repositories this project lies around", "--"}, files)...)
	}
	if err != nil {
		log.Printf("%s: %v", main, err)
		return "\n" + strings.Join(files, " and ") + " couldn't be committed: do it yourself (" + err.Error() + ")."
	}
	return ""
}

// addLine puts the line into the file, true if it wasn't there.
func addLine(path, line string) bool {
	data, _ := os.ReadFile(path)
	if slices.Contains(strings.Split(string(data), "\n"), line) {
		return false
	}
	if len(data) > 0 && !bytes.HasSuffix(data, []byte("\n")) {
		data = append(data, '\n')
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, append(data, line+"\n"...), 0o644); err != nil {
		log.Printf("%s: %v", path, err)
		return false
	}
	return true
}

// ---- cloning ----

type cloning struct {
	link     string
	progress string
	moved    time.Time // when it said something last
	done     bool
	err      error
}

var clones = struct {
	sync.Mutex
	of map[string]*cloning // by where it goes
}{of: map[string]*cloning{}}

func cloneOf(main, name string) *cloning {
	clones.Lock()
	defer clones.Unlock()
	return clones.of[repoAt(main, name)]
}

// bringRepos clones those that aren't there, all at once; wait: ask again in a second.
func bringRepos(main string, want []wantedRepo) (out string, wait bool, err error) {
	clones.Lock()
	defer clones.Unlock()
	for i, x := range want { // before anything is begun
		if slices.ContainsFunc(want[:i], func(o wantedRepo) bool { return strings.EqualFold(o.name, x.name) }) {
			return "", false, fmt.Errorf("two of them would be called %s: add them one by one, with --name", x.name)
		}
		at := repoAt(main, x.name)
		if clones.of[at] == nil && there(at) && !(isRepo(at) && sameAddress(at, x.link)) {
			return "", false, fmt.Errorf("there's something else in %s/%s already: give a name with --name", reposFolder, x.name)
		}
	}
	var lines, bad []string
	for _, x := range want {
		at := repoAt(main, x.name)
		job := clones.of[at]
		if job == nil && !there(at) {
			job = &cloning{link: x.link, moved: time.Now()}
			clones.of[at] = job
			go job.run(at)
		}
		switch {
		case job == nil || job.done && job.err == nil:
			lines = append(lines, "✓ "+x.name)
		case job.done:
			bad = append(bad, x.name+": "+job.err.Error())
		default:
			wait = true
			lines = append(lines, "… "+x.name+": "+orWord(job.progress, "asking for it"))
		}
	}
	if wait {
		return waitWord + "\n" + strings.Join(lines, "\n"), true, nil
	}
	for _, x := range want {
		delete(clones.of, repoAt(main, x.name))
	}
	if len(bad) > 0 {
		noted := ""
		if len(lines) > 0 {
			noted = "\nThese are here: " + strings.Join(lines, ", ")
			go noteRepos(main)
		}
		return "", false, errors.New(strings.Join(bad, "\n") + noted)
	}
	return strings.Join(lines, "\n"), false, nil
}

func sameAddress(repo, link string) bool {
	have := originOf(repo)
	return have == link || cleanLink(have) == cleanLink(link) || originOf(link) != "" && filepath.IsAbs(link) && originOf(link) == have
}

// cloneQuiet: git that says nothing for so long is stuck.
var cloneQuiet = 5 * time.Minute

// quietGit is an environment in which git asks nobody: with no sign-in that works it fails, and says so.
func quietGit() []string {
	env := slices.DeleteFunc(os.Environ(), func(v string) bool {
		k, _, _ := strings.Cut(v, "=")
		return slices.Contains([]string{"GIT_ASKPASS", "SSH_ASKPASS", "GIT_TERMINAL_PROMPT", "GCM_INTERACTIVE", "SSH_ASKPASS_REQUIRE", "GIT_SSH_COMMAND", "LC_ALL"}, k)
	})
	ssh := os.Getenv("GIT_SSH_COMMAND")
	if ssh == "" {
		if s, err := gitRuns(gitLooks, "", nil, nil, "config", "--global", "core.sshCommand"); err == nil {
			ssh = strings.TrimSpace(string(s.out))
		}
	}
	return append(env, "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never", "SSH_ASKPASS_REQUIRE=never", "LC_ALL=C",
		"GIT_SSH_COMMAND="+orWord(ssh, "ssh")+" -o BatchMode=yes -o ConnectTimeout=20 -o ServerAliveInterval=15")
}

func (j *cloning) run(at string) {
	err := j.clone(at)
	clones.Lock()
	defer clones.Unlock()
	j.done, j.err = true, err
	if err != nil {
		log.Printf("clone of %s: %v", cleanLink(j.link), err)
	} else {
		log.Printf("clone of %s: in %s", cleanLink(j.link), at)
	}
}

func (j *cloning) clone(at string) error {
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return err
	}
	// Beside its place until it's whole: a half of one would be taken for the repository.
	tmp := filepath.Join(filepath.Dir(at), ".clone-"+filepath.Base(at)+"-"+strconv.FormatInt(time.Now().UnixNano(), 36))
	defer os.RemoveAll(tmp)
	cmd := exec.Command("git", "-c", "core.askPass=", "-c", "http.lowSpeedLimit=1000", "-c", "http.lowSpeedTime=60", "clone", "--progress", "--", j.link, tmp)
	cmd.Env = quietGit()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // no terminal either, where ssh would ask
	var said saidByGit
	said.job = j
	cmd.Stderr = &said
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan struct{})
	go func() {
		for {
			select {
			case <-ended:
				return
			case <-time.After(min(cloneQuiet/4, 10*time.Second)):
			}
			clones.Lock()
			stuck := time.Since(j.moved) > cloneQuiet
			clones.Unlock()
			if stuck {
				syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
				return
			}
		}
	}()
	err := cmd.Wait()
	close(ended)
	if err != nil {
		clones.Lock()
		stuck := time.Since(j.moved) > cloneQuiet
		clones.Unlock()
		if stuck {
			return fmt.Errorf("the server said nothing for %v, so it was stopped", cloneQuiet)
		}
		return cloneTrouble(j.link, said.text())
	}
	if filepath.IsAbs(j.link) { // from a folder here: its address is the one that folder has
		if from := originOf(j.link); from != "" {
			git(tmp, "remote", "set-url", "origin", from)
		}
	}
	return os.Rename(tmp, at)
}

// saidByGit keeps the last of what git says, and tells how far it is.
type saidByGit struct {
	job *cloning
	buf []byte
}

func (s *saidByGit) Write(p []byte) (int, error) {
	s.buf = append(s.buf, p...)
	if len(s.buf) > 16<<10 {
		s.buf = slices.Clone(s.buf[len(s.buf)-8<<10:])
	}
	clones.Lock()
	defer clones.Unlock()
	s.job.moved = time.Now()
	lines := strings.FieldsFunc(string(s.buf), func(r rune) bool { return r == '\r' || r == '\n' })
	for _, l := range slices.Backward(lines) {
		if m := cloneStage.FindStringSubmatch(l); m != nil {
			s.job.progress = m[1] + " " + m[2] + "%"
			break
		}
	}
	return len(p), nil
}

var cloneStage = regexp.MustCompile(`(Receiving objects|Resolving deltas|Updating files|Filtering content):\s+(\d+)%`)

func (s *saidByGit) text() string {
	var out []string
	for _, l := range strings.FieldsFunc(string(s.buf), func(r rune) bool { return r == '\r' || r == '\n' }) {
		if l = strings.TrimSpace(strings.TrimPrefix(l, "remote: ")); l != "" && !cloneStage.MatchString(l) && !strings.HasPrefix(l, "Cloning into") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// cloneTrouble says what's wrong in plain words, and then in git's own.
func cloneTrouble(link, said string) error {
	low, why := strings.ToLower(said), "git couldn't bring it"
	has := func(words ...string) bool {
		return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(low, w) })
	}
	switch {
	case has("host key verification failed", "remote host identification has changed"):
		why = "ssh doesn't know this server's key yet, or it has changed. The user has to look at it once, in a terminal on this " + computer + ": git ls-remote " + cleanLink(link)
	case has("permission denied (", "could not read username", "could not read password", "terminal prompts disabled", "authentication failed", "access denied", "invalid credentials", "http basic", "returned error: 401", "returned error: 403"):
		why = "this " + computer + " has no sign-in to that server that works, and nobody was asked for a password. Git has to be signed in once, in a terminal on this " + computer + ", in the way that server wants it (an ssh key, or a token that git remembers); git ls-remote " + cleanLink(link) + " tries it"
	case has("could not resolve host", "connection refused", "connection timed out", "operation timed out", "network is unreachable", "couldn't connect", "failed to connect", "no route to host"):
		why = "the server can't be reached from here: the address may be wrong, or it needs the company's network (a VPN)"
	case has("not found", "could not be found", "does not exist", "does not appear to be a git repository", "no such project"):
		why = "there's no such repository, or it isn't shown to the one git is signed in as here"
	}
	return fmt.Errorf("%s.\ngit said: %s", why, clip(cleanLink(said), 600))
}

// ---- a project that's there already ----

const movingFolder = ".hegemon-around"

// makeAround makes the project one around repositories: where its folder is itself a repository, all that's in it moves one level
// down, into repos/<name>; where it holds several side by side and has no git, those move into repos/. Nothing is
// copied or deleted. Without agreed it only says what it would do. No lock held.
func (c *Chat) makeAround(main string, agreed bool) (string, error) {
	c.autoMu.Lock() // no task starts meanwhile
	defer c.autoMu.Unlock()
	c.landMu.Lock()
	defer c.landMu.Unlock()
	if isAround(main) && !there(filepath.Join(main, movingFolder)) {
		return "It is one already.\n\n" + c.reposText(main), nil
	}
	one, half := isRepo(main), there(filepath.Join(main, movingFolder)) // half: cut off in the middle
	var names []string
	if one || half {
		name := repoName(originOf(main))
		if in, _ := os.ReadDir(filepath.Join(main, movingFolder)); len(in) == 1 {
			name = in[0].Name()
		}
		if repoNameBad(name) {
			name = repoName(filepath.Base(main))
		}
		if repoNameBad(name) {
			name = "main"
		}
		names = []string{name}
	} else {
		for _, p := range subfolders(main) {
			if isRepo(p) && !strings.HasPrefix(filepath.Base(p), ".") {
				names = append(names, filepath.Base(p))
			}
		}
		if len(names) == 0 && len(reposIn(main)) == 0 {
			return "", errors.New("there's no repository in this project's folder, nor right inside it. hegemon repos add <address> brings one in" + map[bool]string{true: "", false: "; the folder needs git of its own first (git init and a first commit; mind what must not be committed)"}[isRepo(main)])
		}
		if slices.Contains(names, reposFolder) {
			return "", errors.New("one of the repositories is called " + reposFolder + ", which is where they would go: rename it first")
		}
	}
	if !gitThere() {
		return "", errors.New("there's no git on this " + computer)
	}
	if why := c.aroundBusy(main, one && !half); why != "" {
		return "", errors.New(why)
	}
	if !agreed {
		return aroundPlan(main, one || half, names), nil
	}
	loose := ""
	if one && !half {
		small, _, _ := ignored(main)
		fresh, _ := git(main, "ls-files", "-o", "--exclude-standard")
		loose = strings.Join(append(lines(fresh), small...), ", ")
		for _, n := range copiesOf(main) {
			if err := dropCopy(main, copyDir(main, n)); err != nil {
				return "", fmt.Errorf("a task's copy of the project couldn't be put away, so nothing was moved: %w", err)
			}
		}
	}
	who := [2]string{} // the private git gets the name the repository has, if there's no other
	src := main
	if !one && !half && len(names) > 0 {
		src = filepath.Join(main, names[0])
	}
	if !half || one {
		who[0], _ = git(src, "config", "user.name")
		who[1], _ = git(src, "config", "user.email")
	}
	var err error
	if one || half {
		err = moveDown(main, names[0])
	} else {
		err = moveAside(main, names)
	}
	if err != nil {
		return "", err
	}
	if out := beginAround(main, who); out != "" {
		loose = strings.TrimSpace(loose)
		return "The repositories are in " + reposFolder + "/ now. " + out, nil
	}
	log.Printf("project %s is around %s now", main, strings.Join(reposIn(main), ", "))
	c.lookOneByOneSoon()
	listChanged()
	return aroundDone(main, one || half, loose) + "\n\n" + c.reposText(main), nil
}

// lookOneByOneSoon: whether its tasks go in copies may have changed.
func (c *Chat) lookOneByOneSoon() { go c.lookOneByOne() }

// aroundBusy says what doesn't let the folder be changed now. Caller holds c.autoMu.
func (c *Chat) aroundBusy(main string, copies bool) string {
	c.mu.Lock()
	var busy []string
	for _, j := range c.auto().Jobs {
		if i := c.todoAt(j.Task); i >= 0 {
			busy = append(busy, c.todos[i].Key)
		}
	}
	for _, t := range c.todos {
		if t.toMerge() && !slices.Contains(busy, t.Key) {
			busy = append(busy, t.Key+" (finished, to be merged)")
		}
	}
	runs := c.runsLong()
	c.mu.Unlock()
	switch {
	case len(busy) > 0:
		return "tasks are being done here now, and their folders would move under them: " + strings.Join(busy, ", ") + ". Do this once they're over"
	case runs:
		return "a long command of a task still runs here: do this once it's over"
	case !copies:
		return ""
	}
	if op := underWay(main); op != "" {
		return "a " + op + " is under way in the project's folder: finish it or undo it first"
	}
	programsNow := sync.OnceValues(programs)
	for _, n := range copiesOf(main) {
		if why := copyNeeded(copyDir(main, n), programsNow); why != "" {
			return "a task's copy of the project, " + copyDir(main, n) + ", can't be put away: " + why
		}
	}
	return ""
}

// moveDown makes the folder's whole content the repository repos/<name>. Its .git goes last, so that a folder cut off halfway
// is still seen as what it was, and called again this goes on from there.
func moveDown(main, name string) error {
	into := filepath.Join(main, movingFolder, name)
	if err := os.MkdirAll(into, 0o755); err != nil {
		return err
	}
	in, err := os.ReadDir(main)
	if err != nil {
		return err
	}
	// Another go may have been cut off after all had moved.
	slices.SortStableFunc(in, func(a, b os.DirEntry) int {
		return map[bool]int{true: 1}[a.Name() == ".git"] - map[bool]int{true: 1}[b.Name() == ".git"]
	})
	trees := worktreesOf(main)
	if !isRepo(main) {
		trees = worktreesOf(into)
	}
	var moved []string
	for _, e := range in {
		if e.Name() == movingFolder {
			continue
		}
		if err := os.Rename(filepath.Join(main, e.Name()), filepath.Join(into, e.Name())); err != nil {
			for _, back := range moved {
				if e := os.Rename(filepath.Join(into, back), filepath.Join(main, back)); e != nil {
					log.Printf("%s: %v", main, e)
				}
			}
			os.Remove(into)
			os.Remove(filepath.Join(main, movingFolder))
			return fmt.Errorf("nothing was moved: %w", err)
		}
		moved = append(moved, e.Name())
	}
	if err := os.Mkdir(filepath.Join(main, reposFolder), 0o755); err != nil && !os.IsExist(err) {
		return err
	}
	at := repoAt(main, name)
	if err := os.Rename(into, at); err != nil {
		return err
	}
	os.Remove(filepath.Join(main, movingFolder))
	repairTrees(at, trees)
	return nil
}

// moveAside moves the repositories right in the folder into repos/.
func moveAside(main string, names []string) error {
	for _, name := range names { // before any is moved
		if there(repoAt(main, name)) {
			return fmt.Errorf("there's a %s in %s/ already: nothing was moved", name, reposFolder)
		}
	}
	if err := os.Mkdir(filepath.Join(main, reposFolder), 0o755); err != nil && !os.IsExist(err) {
		return err
	}
	for _, name := range names {
		from := filepath.Join(main, name)
		trees := worktreesOf(from)
		if err := os.Rename(from, repoAt(main, name)); err != nil {
			return fmt.Errorf("%s stays where it was, those before it are in %s/; call this again to go on: %w", name, reposFolder, err)
		}
		repairTrees(repoAt(main, name), trees)
	}
	return nil
}

// worktreesOf is the user's own worktrees of the repository elsewhere: they name its folder.
func worktreesOf(repo string) (out []string) {
	s, _ := git(repo, "worktree", "list", "--porcelain")
	for i, l := range lines(s) {
		if p, ok := strings.CutPrefix(l, "worktree "); ok && i > 0 && there(p) {
			out = append(out, p)
		}
	}
	return out
}

func repairTrees(repo string, trees []string) {
	if _, err := git(repo, append([]string{"worktree", "repair"}, trees...)...); err != nil {
		log.Printf("%s: %v", repo, err)
	}
}

// beginAround gives the folder its private git, with the file in it; it says what couldn't be done.
func beginAround(main string, who [2]string) string {
	noteRepos(main)
	if isRepo(main) {
		return savedAround(main)
	}
	how := []string{"init", "-q"}
	if s, _ := git(main, "config", "init.defaultBranch"); s == "" {
		how = append(how, "-b", "main")
	}
	if _, err := git(main, how...); err != nil {
		return "The folder's own git couldn't be made: " + err.Error()
	}
	for i, k := range []string{"user.name", "user.email"} {
		if s, _ := git(main, "config", k); s == "" && who[i] != "" {
			git(main, "config", k, who[i])
		}
	}
	return strings.TrimSpace(savedAround(main))
}

func aroundPlan(main string, one bool, names []string) string {
	var b strings.Builder
	b.WriteString("Nothing has been changed yet. What would be done in " + tildePath(main) + ":\n")
	if one {
		fmt.Fprintf(&b, "- all that's in the folder now, with its git, what isn't committed, what git ignores and all its branches, moves one level down as it is: %s/%s;\n", reposFolder, names[0])
	} else if len(names) > 0 {
		fmt.Fprintf(&b, "- the repositories in it move as they are, with all that isn't committed or sent: %s, into %s/; the other files stay where they are;\n", strings.Join(names, ", "), reposFolder)
	}
	fmt.Fprintf(&b, "- the folder itself gets a new private git, with %s and a .gitignore that leaves %s/ out. It isn't sent anywhere.\n", aroundFile, reposFolder)
	b.WriteString("The project keeps its name, its chat and its tasks; tasks begun go on in their branches in the repository. Nothing is deleted, and it can be put back by moving the folders.\n\n")
	b.WriteString("Before you ask the user, look for what would break by the new paths, reading only: a program or a dev server that runs from there, a service that names the path, an editor's workspace, scripts with the full path in them. Then tell them in a few sentences what they get and what would have to be put right, and ask. On their yes: hegemon repos around --agreed.")
	return b.String()
}

func aroundDone(main string, one bool, loose string) string {
	s := "Done: the repositories are in " + reposFolder + "/, and the project's folder has a private git of its own.\n\nWhat's left to you:\n"
	if one {
		s += "- What was in this folder is one level down now: your notes and the paths in this conversation too. The repository's own CLAUDE.md or AGENTS.md is there, and no agent is given it by itself any more: write a short CLAUDE.md here (all agents get this one) that says to read it before changing anything there, and what's particular to the project.\n"
		if loose != "" {
			s += "- Not in the repository's git, so perhaps the user's own: " + clip(loose, 1200) + ". Those that are notes, plans, tools or rules of theirs belong in the project's folder now: say which, and move them once the user agrees; what the code needs (.env and the like) stays.\n"
		}
	} else {
		s += "- The other files here aren't committed yet: look what of them belongs into the private git, and mind secrets and what's large or built (.gitignore); then commit.\n"
	}
	return s + "- Put right what named the old paths, as you told the user."
}

// ---- a new one ----

// newAround is a new project around these repositories: its folder, with the file that names them. The agent brings them in (aroundFirst).
func newAround(links []string) (name string, err error) {
	l := aroundList{Repos: map[string]repoEntry{}}
	first := ""
	for _, s := range links {
		link, err := repoLink(s)
		if err != nil {
			return "", err
		}
		n := repoName(link)
		if repoNameBad(n) {
			return "", fmt.Errorf("%q isn't a repository's address", clip(cleanLink(s), 200))
		}
		if first == "" {
			first = n
		}
		for i, base := 2, n; ; i++ { // two teams may both have a "backend"
			if _, taken := l.Repos[n]; !taken {
				break
			}
			n = fmt.Sprintf("%s-%d", base, i)
		}
		l.Repos[n] = repoEntry{cleanLink(link)}
	}
	if first == "" {
		return "", errors.New("Give the address of a repository")
	}
	base := cleanName(first)
	if base == "" {
		base = "repos"
	}
	if name = freeName(base); name == "" {
		name = madeUpName()
	}
	if err := newProjectFolder(name); err != nil {
		return "", err
	}
	dir := filepath.Join(conf().ProjectsDir, name)
	if err := l.write(dir); err != nil {
		return "", err
	}
	savedAround(dir)
	return name, nil
}

// aroundFirst goes with the first message of such a project, instead of newProjectNote.
const aroundFirst = `<hegemon-note>
This is a new project around clean repositories: its folder, %s, was made for this message. Begin with

hegemon repos clone

which brings the repositories into repos/. It may take minutes, so run it in the background, and tell the user that it's under way. If one can't be had, tell them plainly why and what to do about it; nobody is asked for a password by itself. Once they're here, look what each is (its notes, how it's built and tested, whether they belong together), without building or installing anything yet; write a short CLAUDE.md in the project's folder (every agent gets this one by itself, but not those in the repositories) with what the agents have to know: what lies where, that a repository's own CLAUDE.md or AGENTS.md is read before anything is changed in it, the user's own rules once they give some; and commit it. Then tell the user in a few sentences what's in the repositories, that notes and tools of their own go into the project's folder and never into the repositories, and that what tasks do stays on branches there until they say otherwise. Don't mention this note.

%s
</hegemon-note>`
