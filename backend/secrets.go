package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Secrets (the user asked, Dec 22): a token or a password goes from the composer's plus to the Mac
// beside the message, not in it, so it isn't in the chat, in Claude's transcript or at Anthropic.
// Claude gets an ID, names the secret from what the user wrote ("the token is from Telegram"), and
// uses it through `lunokod secret run`, which gives it to a command as an environment variable and
// hides it in the output. This stops leaks by accident; Claude runs as the user, so it could read
// the files if it set out to.
//
// Each secret is a file of its own, secrets/<id>.json (0600), and belongs to the chat's folder, or to all projects (sharedFolder).

const maxSecret = 64 << 10

// secretsPrompt is appended to Claude's system prompt.
const secretsPrompt = `Secrets (tokens, keys, passwords) the user gives for this project or for all of their projects are kept by Lunokod, not in the chat: ` + "`lunokod secret list`" + ` shows the names of both, and ` + "`lunokod secret run NAME -- sh -c 'command using \"$NAME\"'`" + ` runs a command with one in its environment and hides the value in the output. Never print a secret, read it from a file it was written to, or put it in code or a commit. When you need one that isn't in the list, ask for it with a card: ` + "`lunokod secret ask NAME <<'EOF'`" + `, and on standard input, in the user's language, what it's for and where they get it. They get a field to paste it into, in the chat and in their inbox; it's saved under that name, and you go on by yourself. In a task's session that is your report, too, in place of "blocked": end your turn after it. Never ask them to paste a secret into a message. When the user wants a secret or a key file from this computer: ` + "`lunokod secret give NAME`" + ` or ` + "`lunokod secret give --file PATH`" + ` puts a card in the chat, where they see, copy or share it; you never write the value out. Need a new password: ` + "`lunokod secret new NAME`" + ` makes one and saves it unseen. A value that lies in a file or comes from a command goes into the list the same way, unseen: ` + "`<command> | lunokod secret put NAME`" + `.`

type secret struct {
	ID      string    `json:"id"`
	Name    string    `json:"name,omitempty"`
	Value   string    `json:"value"`
	Folder  string    `json:"folder"`
	Created time.Time `json:"created"`
}

// sharedFolder is the folder of a secret for all projects: every folder is in it, so servers from before Jan 1 find it too. With the same
// name a project's own wins, its folder is the inner one (findSecret).
const sharedFolder = "/"

func (s *secret) shared() bool { return s.Folder == sharedFolder }

// secretHome is the folder a secret given in that one belongs to: in the chat over all projects it's for all of them.
func secretHome(folder string) string {
	if folder = realPath(folder); inFolder(realPath(conf().ProjectsDir), folder) {
		return sharedFolder
	}
	return folder
}

func (s *secret) label() string {
	if s.Name != "" {
		return s.Name
	}
	return s.ID
}

var secretNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)

func secretsDir() string { return filepath.Join(stateDir, "secrets") }

func secretPath(id string) string { return filepath.Join(secretsDir(), safeName(id)+".json") }

// realPath is a folder's path with symlinks resolved: the shell's and ours may differ.
func realPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return filepath.Clean(p)
}

func (s *secret) save() error {
	if err := os.MkdirAll(secretsDir(), 0o700); err != nil {
		return err
	}
	return writeAside(secretPath(s.ID), mustJSON(s))
}

func newSecretID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return fmt.Sprintf("secret-%x", b)
}

func secretValue(v string) (string, error) {
	if v = strings.TrimSpace(v); v == "" || len(v) > maxSecret || strings.ContainsRune(v, 0) {
		return "", errors.New("a secret is some text, up to 64 KB")
	}
	return v, nil
}

// addSecrets keeps a message's secrets for a folder, those at the places in shared for all projects, and returns their IDs.
func addSecrets(folder string, values []string, shared ...int) ([]string, error) {
	var ids []string
	for i, v := range values {
		v, err := secretValue(v)
		if err == nil {
			s := &secret{ID: newSecretID(), Value: v, Folder: secretHome(folder), Created: time.Now()}
			if slices.Contains(shared, i) {
				s.Folder = sharedFolder
			}
			if err = s.save(); err == nil {
				ids = append(ids, s.ID)
			}
		}
		if err != nil {
			dropSecrets(ids)
			return nil, err
		}
	}
	return ids, nil
}

func dropSecrets(ids []string) {
	for _, id := range ids {
		os.Remove(secretPath(id))
	}
}

func allSecrets() []*secret {
	entries, _ := os.ReadDir(secretsDir())
	var out []*secret
	root := realPath(conf().ProjectsDir)
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(secretsDir(), e.Name()))
		s := &secret{}
		if err == nil && json.Unmarshal(b, s) == nil && s.ID != "" {
			if inFolder(root, s.Folder) {
				s.Folder = sharedFolder // given in the chat over all projects before Jan 1
			}
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created.Before(out[j].Created) })
	return out
}

func inFolder(dir, folder string) bool {
	return dir == folder || strings.HasPrefix(dir, strings.TrimSuffix(folder, "/")+"/")
}

// secretsFor are the secrets of the folder dir is in, and of those above it.
func secretsFor(dir string) []*secret {
	dir = realPath(dir)
	var out []*secret
	for _, s := range allSecrets() {
		if inFolder(dir, s.Folder) {
			out = append(out, s)
		}
	}
	return out
}

// outOfCopy is the same place in the project's own folder, for one in a copy of it (a git worktree,
// copies.go): a project's secrets are kept by its folder.
func outOfCopy(dir string) string {
	top, err := git(dir, "rev-parse", "--show-toplevel")
	common, err2 := git(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil || err2 != nil || filepath.Base(common) != ".git" || !inFolder(realPath(dir), realPath(top)) {
		return dir
	}
	return filepath.Join(filepath.Dir(common), strings.TrimPrefix(realPath(dir), realPath(top)))
}

// findSecret looks one up by name in dir's project (the innermost folder wins), or by ID anywhere.
func findSecret(dir, name string) (*secret, error) {
	var best *secret
	for _, s := range allSecrets() {
		if s.ID == name {
			return s, nil
		}
		if s.Name == name && inFolder(realPath(dir), s.Folder) && (best == nil || len(s.Folder) >= len(best.Folder)) {
			best = s
		}
	}
	if best == nil {
		return nil, fmt.Errorf("no secret %s for %s (`lunokod secret list` shows them; run this in the project's folder, or use the secret's ID)", name, tildePath(dir))
	}
	return best, nil
}

// moveSecrets keeps a renamed folder's secrets with it (moveFolder).
func moveSecrets(from, to string) {
	for _, s := range allSecrets() {
		if inFolder(s.Folder, from) {
			s.Folder = to + strings.TrimPrefix(s.Folder, from)
			s.save()
		}
	}
}

// secretsNote tells Claude about the secrets that came with a message.
func secretsNote(ids []string) string {
	bin := "lunokod"
	if self := selfCommand(); self != "" {
		if p, err := exec.LookPath(bin); err != nil || realPath(p) != realPath(self) {
			bin = "'" + self + "'" // a test server's own
		}
	}
	shared, named := 0, 0
	for _, id := range ids {
		if s := secretByID(id); s != nil {
			if s.shared() {
				shared++
			}
			if s.Name != "" {
				named++
			}
		}
	}
	stays := "It stays for this project"
	if shared == len(ids) {
		stays = "I gave it for all my projects, not just this one"
	} else if shared > 0 {
		stays = "Some of them are for all my projects, as the list says, the others stay for this one"
	}
	if len(ids) == 1 && named == 1 { // from a card (secret_cards.go)
		name := secretByID(ids[0]).Name
		return strings.ReplaceAll("I have given you "+name+", which you asked for: it's saved on this "+computer+" under that name. The value isn't in this chat, on purpose: use it without seeing it, LUNOKOD secret run "+name+" -- sh -c '… \"$"+name+"\"', or LUNOKOD secret write "+name+" .env for a program that reads that (git must ignore the file). "+stays+". Never print the value, read it back from a file, or put it in code or a commit. Go on with what you needed it for.", "LUNOKOD", bin)
	}
	what := "a secret (a token, a key or a password), saved on this " + computer + " as " + ids[0]
	if len(ids) > 1 {
		what = fmt.Sprintf("%d secrets (tokens, keys or passwords), saved on this "+computer+", in the order I added them, as %s", len(ids), strings.Join(ids, ", "))
	}
	return strings.ReplaceAll(`I attached `+what+`. The value isn't in this chat, on purpose: use it without seeing it.
- First name it after what I say it is: LUNOKOD secret name `+ids[0]+` TELEGRAM_BOT_TOKEN (if I don't say, ask me what it's for).
- Use it: LUNOKOD secret run TELEGRAM_BOT_TOKEN -- sh -c 'curl -s "https://api.telegram.org/bot$TELEGRAM_BOT_TOKEN/getMe"' (single quotes: only the inner shell has the variable). The value is hidden in the output.
- For a program that reads .env: LUNOKOD secret write TELEGRAM_BOT_TOKEN .env (git must ignore the file).
- `+stays+`: LUNOKOD secret list, LUNOKOD secret rm NAME.
Never print the value, read it back from a file, or put it in code or a commit.`, "LUNOKOD", bin)
}

const secretHelp = `usage, in the project's folder:
  lunokod secret list                       the project's secrets and those for all projects, names only
  lunokod secret name <id> <NAME>           name one (--replace: in place of the one with that name)
  lunokod secret run <NAME>... -- <command> run a command with them in its environment, hidden in its
                                            output; VAR=NAME gives it as VAR
  lunokod secret write <NAME> <file>        put NAME=value in an env file that git ignores
                                            (--raw: the value is the whole file)
  lunokod secret ask <NAME>                 a card for the user to paste it, in the chat and the inbox; what it's for and
                                            where to get it on standard input (--shared: proposed for all projects;
                                            --replace: the one there is no longer works)
  lunokod secret give <NAME>                a card for the user to see, copy or share it
  lunokod secret give --file <path>         the same with a file, up to 1 MB
  lunokod secret new <NAME> [--length=24]   make a password and save it, unseen
  lunokod secret put <NAME>                 save a value from standard input (--replace, and --shared: for all projects)
  lunokod secret rm <NAME>                  (one for all projects: --shared, here and to rename it)`

func cmdSecret(args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return errors.New(secretHelp)
	}
	dir = outOfCopy(dir)
	cmd, args := args[0], args[1:]
	if cmd == "run" {
		return secretRun(dir, args)
	}
	var plain []string
	flags, length := map[string]bool{}, 24
	for _, a := range args {
		if n, ok := strings.CutPrefix(a, "--length="); ok && cmd == "new" {
			if length, err = passwordLength(n); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(a, "--") {
			flags[a] = true
		} else {
			plain = append(plain, a)
		}
	}
	switch {
	case cmd == "list" && len(plain) == 0:
		list := secretsFor(dir)
		if len(list) == 0 {
			fmt.Println("No secrets for this project.")
		}
		for _, s := range list {
			name := s.Name
			if name == "" {
				name = "(no name yet)"
			}
			whose := ""
			if s.shared() {
				whose = "  for all projects"
			}
			fmt.Printf("%-28s %s  added %s%s\n", name, s.ID, s.Created.Format("2006-01-02"), whose)
		}
		return nil
	case cmd == "give" && len(plain) == 1:
		return secretGive(dir, plain[0], flags["--file"])
	case cmd == "ask" && len(plain) == 1:
		return secretAsk(dir, plain[0], flags["--shared"], flags["--replace"])
	case cmd == "new" && len(plain) == 1:
		return secretPut(dir, plain[0], length, flags["--shared"], flags["--replace"])
	case cmd == "put" && len(plain) == 1:
		return secretPut(dir, plain[0], 0, flags["--shared"], flags["--replace"])
	case cmd == "name" && len(plain) == 2:
		s, err := findSecret(dir, plain[0])
		if err != nil {
			return err
		}
		if s.shared() && s.Name != "" && s.Name != plain[1] && !flags["--shared"] {
			return fmt.Errorf("%s is for all projects, and others may use it by this name: add --shared if the user asked to rename it", s.label())
		}
		return nameSecret(s, plain[1], flags["--replace"])
	case cmd == "rm" && len(plain) == 1:
		s, err := findSecret(dir, plain[0])
		if err != nil {
			return err
		}
		if s.shared() && !flags["--shared"] {
			return fmt.Errorf("%s is for all projects, and others may use it: add --shared if the user asked to remove it from all of them", s.label())
		}
		if err := os.Remove(secretPath(s.ID)); err != nil {
			return err
		}
		fmt.Println("Removed " + s.label())
		return nil
	case cmd == "write" && len(plain) == 2:
		v, s, err := secretVar(dir, plain[0], flags["--raw"])
		if err != nil {
			return err
		}
		if err := writeSecret(plain[1], v, s.Value, flags["--raw"]); err != nil {
			return err
		}
		fmt.Printf("Wrote %s to %s\n", s.label(), plain[1])
		return nil
	}
	return errors.New(secretHelp)
}

// namesake is another secret of that folder with this name.
func namesake(id, name, folder string) *secret {
	for _, o := range allSecrets() {
		if o.ID != id && o.Name == name && o.Folder == folder {
			return o
		}
	}
	return nil
}

func nameSecret(s *secret, name string, replace bool) error {
	if !secretNameRe.MatchString(name) {
		return errors.New("a secret's name is like an environment variable's: TELEGRAM_BOT_TOKEN")
	}
	if o := namesake(s.ID, name, s.Folder); o != nil {
		if !replace {
			whose := "this project has"
			if s.shared() {
				whose = "for all projects there's"
			}
			return fmt.Errorf("%s a %s already, added %s: pick another name, or add --replace if the new one takes its place", whose, name, o.Created.Format("2006-01-02"))
		}
		defer os.Remove(secretPath(o.ID)) // once the new one has the name
	}
	s.Name = name
	if err := s.save(); err != nil {
		return err
	}
	fmt.Printf("%s is now %s\n", s.ID, name)
	return nil
}

// secretVar reads NAME or VAR=NAME: the variable and the secret.
func secretVar(dir, arg string, raw bool) (string, *secret, error) {
	v, name, ok := strings.Cut(arg, "=")
	if !ok {
		name = arg
	}
	s, err := findSecret(dir, name)
	if err != nil {
		return "", nil, err
	}
	if !ok {
		v = s.Name
	}
	if !raw && !secretNameRe.MatchString(v) {
		return "", nil, fmt.Errorf("%s has no name yet: `lunokod secret name %s <NAME>` first", s.ID, s.ID)
	}
	return v, s, nil
}

func secretRun(dir string, args []string) error {
	at := -1
	for i, a := range args {
		if a == "--" {
			at = i
			break
		}
	}
	if at < 1 || at == len(args)-1 {
		return errors.New(secretHelp)
	}
	env := os.Environ()
	var values []string
	for _, a := range args[:at] {
		v, s, err := secretVar(dir, a, false)
		if err != nil {
			return err
		}
		env = append(env, v+"="+s.Value)
		values = append(values, s.Value)
	}
	cmd := exec.Command(args[at+1], args[at+2:]...)
	cmd.Env, cmd.Stdin = append(env, secretsOpen+"=1"), os.Stdin
	out, errOut := newRedactor(os.Stdout, values), newRedactor(os.Stderr, values)
	cmd.Stdout, cmd.Stderr = out, errOut
	if err := cmd.Start(); err != nil {
		return err
	}
	sigs := make(chan os.Signal, 4)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		for s := range sigs {
			cmd.Process.Signal(s)
		}
	}()
	err := cmd.Wait()
	out.flush()
	errOut.flush()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if code := exit.ExitCode(); code >= 0 {
			os.Exit(code)
		}
		os.Exit(1)
	}
	return err
}

// redactor passes output on with the secrets replaced by •••, also when one comes in pieces, and
// in the forms programs commonly print them in (escaped for a URL or JSON, base64, line by line).
type redactor struct {
	w    io.Writer
	mu   sync.Mutex
	keys [][]byte // longest first
	buf  []byte
}

func newRedactor(w io.Writer, values []string) *redactor {
	seen := map[string]bool{}
	r := &redactor{w: w}
	add := func(s string) {
		if len(s) >= 4 && !seen[s] { // shorter ones would blot out ordinary text
			seen[s] = true
			r.keys = append(r.keys, []byte(s))
		}
	}
	for _, v := range values {
		j, _ := json.Marshal(v)
		for _, f := range []string{v, url.QueryEscape(v), url.PathEscape(v), strings.Trim(string(j), `"`),
			base64.StdEncoding.EncodeToString([]byte(v)), base64.RawStdEncoding.EncodeToString([]byte(v)),
			base64.URLEncoding.EncodeToString([]byte(v)), base64.RawURLEncoding.EncodeToString([]byte(v))} {
			add(f)
		}
		if lines := strings.Split(v, "\n"); len(lines) > 1 {
			for _, l := range lines {
				if l = strings.TrimSpace(l); len(l) >= 16 {
					add(l)
				}
			}
		}
	}
	sort.Slice(r.keys, func(i, j int) bool { return len(r.keys[i]) > len(r.keys[j]) })
	return r
}

func (r *redactor) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = append(r.buf, p...)
	return len(p), r.pass(false)
}

func (r *redactor) flush() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pass(true)
}

// pass writes what's sure; an end that may be the start of a secret waits for more, unless last.
func (r *redactor) pass(last bool) error {
	var out []byte
	i := 0
scan:
	for i < len(r.buf) {
		rest := r.buf[i:]
		for _, k := range r.keys {
			if bytes.HasPrefix(rest, k) {
				out = append(out, "•••"...)
				i += len(k)
				continue scan
			}
			if !last && len(rest) < len(k) && bytes.HasPrefix(k, rest) {
				break scan
			}
		}
		out = append(out, rest[0])
		i++
	}
	r.buf = append([]byte(nil), r.buf[i:]...)
	if len(out) == 0 {
		return nil
	}
	_, err := r.w.Write(out)
	return err
}

var plainEnvRe = regexp.MustCompile(`^[A-Za-z0-9_.:/+=@,~-]+$`)

func envQuote(v string) string {
	switch {
	case plainEnvRe.MatchString(v):
		return v
	case !strings.ContainsAny(v, "'\n\r"):
		return "'" + v + "'"
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`", "\n", `\n`, "\r", `\r`).Replace(v) + `"`
}

// writeSecret puts name=value into an env file (in place of the line it has), or makes the value
// the whole file. Not where git would pick it up.
func writeSecret(file, name, value string, raw bool) error {
	abs, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	if in, err := git(filepath.Dir(abs), "rev-parse", "--is-inside-work-tree"); errors.Is(err, errGitLate) {
		return err
	} else if err == nil && in == "true" {
		if !gitOK(filepath.Dir(abs), "check-ignore", "-q", "--", abs) {
			return fmt.Errorf("git doesn't ignore %s, so the secret could be committed: add it to .gitignore first (and `git rm --cached` it if it's tracked)", file)
		}
	}
	old, err := os.ReadFile(abs)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if raw {
		if err == nil {
			return fmt.Errorf("%s is there already: remove it first", file)
		}
		return os.WriteFile(abs, []byte(value+"\n"), 0o600)
	}
	line := name + "=" + envQuote(value)
	var lines []string
	if len(old) > 0 {
		lines = strings.Split(strings.TrimSuffix(string(old), "\n"), "\n")
	}
	done := false
	for i, l := range lines {
		k, _, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(l), "export "), "=")
		if ok && strings.TrimSpace(k) == name {
			lines[i], done = line, true
		}
	}
	if !done {
		lines = append(lines, line)
	}
	return os.WriteFile(abs, []byte(strings.Join(lines, "\n")+"\n"), 0o600) // an existing file keeps its mode
}
