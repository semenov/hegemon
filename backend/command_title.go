package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Names for commands Claude gave no description (the user asked, Dec 24: rows of "Run a command").
// The description is an optional field Claude writes itself, and leaves out a lot, more so for long
// commands; stepsPrompt asks for it, and this names the rest, old ones too, from what they run:
// "Read tasks.go", "Edit chat.go with a script, run tests". No model: the command is split roughly as
// a shell would, each part named by what it does, and the one or two that matter most make the title.
// "" when nothing is recognized: the app then shows the command itself.
//
// It's a guess from the look of the command, so a permission question doesn't use it.

const stepsPrompt = `Commands in the app. The user follows your work as a list of steps, and a Bash call shows there under its "description" alone; without one they see only a cut-off piece of shell. So fill in "description" in every Bash call without exception, however short, long or routine the command (reading files, a script in a heredoc, several commands in one): 3 to 10 words on what it does and what for, in the language you write to the user in, plain to someone who doesn't read shell, no file paths or flags. For example: "Look for where the list is sorted", "Fix the date format and run the tests". Write "description" before "command". Tell subagents the same.`

// titled is a command's name in the app's two languages; both "" when nothing is recognized.
type titled struct{ en, ru string }

// titleOf is the name for a Bash item without a description, else "".
func titleOf(it *Item) titled {
	if it.Kind != "tool" || it.Tool != "Bash" || len(it.Input) == 0 {
		return titled{}
	}
	var in struct {
		Command     string `json:"command"`
		Description string `json:"description"`
	}
	if json.Unmarshal(it.Input, &in) != nil || strings.TrimSpace(in.Description) != "" {
		return titled{}
	}
	return commandTitle(in.Command)
}

// step is what a command does. Steps with the same verb join their objects: "Read a.go, b.go"; those
// that only have the same kind go by its plainer name: "Search in a.go, b.go".
type step struct {
	rank    int
	verb    string
	objects []string
	in      string // "in backend", "on the server": after the objects
	kind    string
	ru      string // the verb in Russian, when it's made of another command's name; else ruTitle's
}

// Ranks: what changes something comes before what looks at something, and that before the small
// things around it, which name a command only when there's nothing else.
const (
	rankDoing   = 50
	rankLooking = 20
)

const maxTitle = 60 // two lines on the phone

func commandTitle(script string) titled { return titleIn(script, 0) }

func titleIn(script string, depth int) titled {
	if len(script) > 200<<10 || depth > 3 {
		return titled{}
	}
	n := namer{vars: map[string]string{}, funcs: map[string]bool{}, depth: depth}
	var steps []*step
	for _, c := range shellCommands(script) {
		if c.inner { // in $(...): only what a commit's message is read from
			if c.heredoc != "" {
				n.message = c.heredoc
			}
			continue
		}
		s := n.name(c)
		if s == nil {
			continue
		}
		same := slices.IndexFunc(steps, func(o *step) bool {
			return o.verb == s.verb && o.in == s.in || s.kind != "" && o.kind == s.kind
		})
		if same < 0 {
			steps = append(steps, s)
			continue
		}
		if o := steps[same]; o.verb != s.verb || o.in != s.in {
			o.verb, o.in = s.kind, ""
			if len(o.objects) == 0 || len(s.objects) == 0 { // one of them is the whole: tests, a build
				o.objects = nil
				continue
			}
		}
		for _, o := range s.objects {
			if !slices.Contains(steps[same].objects, o) {
				steps[same].objects = append(steps[same].objects, o)
			}
		}
	}
	if len(steps) == 0 {
		return titled{}
	}
	level := func(s *step) int {
		switch {
		case s.rank >= rankDoing:
			return 2
		case s.rank >= rankLooking:
			return 1
		}
		return 0
	}
	// The two that matter most, in the order they run.
	best := slices.Clone(steps)
	slices.SortStableFunc(best, func(a, b *step) int { return b.rank - a.rank })
	first := best[0]
	title := titled{first.text(), first.russian()}
	if len(best) > 1 && level(best[1]) == level(first) && level(first) > 0 {
		a, b := first, best[1]
		if slices.Index(steps, a) > slices.Index(steps, b) {
			a, b = b, a
		}
		if both := a.text() + ", " + lowerFirst(b.text()); utf8.RuneCountInString(both) <= maxTitle {
			title.en = both
		}
		if both := a.russian() + ", " + lowerFirst(b.russian()); utf8.RuneCountInString(both) <= maxTitle {
			title.ru = both
		}
	}
	return titled{clip(title.en, maxTitle), clip(title.ru, maxTitle)}
}

func (s *step) text() string {
	t := s.verb
	if len(s.objects) == 0 {
		t = strings.TrimSuffix(t, " in")
	}
	switch n := len(s.objects); {
	case n == 1 || n == 2:
		t += " " + strings.Join(s.objects, ", ")
	case n > 2:
		t += fmt.Sprintf(" %s and %d more", s.objects[0], n-1)
	}
	return t + s.in
}

// russian is text in Russian, made of the same pieces.
func (s *step) russian() string {
	t := s.ru
	if t == "" {
		t = ruTitle(s.verb)
	}
	if len(s.objects) == 0 {
		t = strings.TrimSuffix(t, " в")
	}
	switch n := len(s.objects); {
	case n == 1 && s.objects[0] == "files": // orFiles
		t += " файлов"
	case n == 1 || n == 2:
		t += " " + strings.Join(s.objects, ", ")
	case n > 2:
		t += fmt.Sprintf(" %s и ещё %d", s.objects[0], n-1)
	}
	return t + ruTitle(s.in)
}

func lowerFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[n:]
}

type namer struct {
	vars  map[string]string
	funcs map[string]bool
	dir   string // the last cd, its name
	depth int
	// the last here-document in a $(...), a commit's message
	message string
}

var (
	varRe      = regexp.MustCompile(`\$\{?([A-Za-z_][A-Za-z0-9_]*)\}?`)
	plainRe    = regexp.MustCompile(`^[\pL\pN_ .:()/@-]{2,28}$`)
	fileRe     = regexp.MustCompile(`['"]([^'"\s*{}<>|]*[\w-]\.[A-Za-z][A-Za-z0-9]{0,8})['"]`)
	writesRe   = regexp.MustCompile(`\.write\(|write_text\(|write_bytes\(|writeFile|json\.dump\(|\.save\(`)
	perlEditRe = regexp.MustCompile(`^-[0-9a-z]*i`)
	numberRe   = regexp.MustCompile(`^[0-9]+[smh]?$`)
	keywords   = []string{"do", "then", "else", "{", "}", "!", "if", "while", "until", "elif", "time"}
	endWords   = []string{"done", "fi", "esac"}
	filters    = []string{"head", "tail", "grep", "egrep", "rg", "sort", "uniq", "cut", "tr", "sed", "awk", "wc", "jq", "cat", "tee", "less", "column", "nl", "rev", "fold", "paste", "xxd"}
	codeFiles  = []string{".go", ".swift", ".py", ".js", ".ts", ".tsx", ".jsx", ".css", ".html", ".md", ".json", ".yml", ".yaml", ".toml", ".sh", ".rs", ".sql", ".txt", ".plist", ".svg", ".c", ".h", ".kt", ".java", ".rb", ".conf", ".cfg", ".ini", ".j2", ".csv", ".xml", ".vue", ".tmpl", ".mod", ".env", ".service"}
)

func (n *namer) expand(w string) string {
	return varRe.ReplaceAllStringFunc(w, func(m string) string {
		if v, ok := n.vars[varRe.FindStringSubmatch(m)[1]]; ok {
			return v
		}
		return m
	})
}

// file is a path's name to show, "" if it can't be told (a variable, a command's output).
func (n *namer) file(p string) string {
	p = strings.TrimRight(n.expand(p), "/")
	b := path.Base(p)
	if p == "" || p == homeDir || b == "." || b == ".." || b == "/" || b == "~" || strings.ContainsAny(b, "$`*?{\n") || len(b) > 40 {
		return ""
	}
	return b
}

func (n *namer) files(args []string) []string {
	var out []string
	for _, a := range args {
		if f := n.file(a); f != "" && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

// where is " in backend", from the paths or the folder it's run in.
func (n *namer) where(paths []string) string {
	f := n.files(paths)
	switch {
	case len(f) == 1:
		return " in " + f[0]
	case len(f) == 2:
		return " in " + f[0] + ", " + f[1]
	case len(f) > 2:
		return fmt.Sprintf(" in %s and %d more", f[0], len(f)-1)
	case n.dir != "":
		return " in " + n.dir
	}
	return ""
}

// operands are the arguments that aren't options; valued are the options that take the next word.
func operands(args []string, valued ...string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--":
			return append(out, args[i+1:]...)
		case slices.Contains(valued, a):
			i++
		case len(a) > 1 && a[0] == '-':
		default:
			out = append(out, a)
		}
	}
	return out
}

// flag is the value of an option: "-m x", "--message=x".
func flag(args []string, names ...string) string {
	for i, a := range args {
		for _, f := range names {
			if a == f && i+1 < len(args) {
				return args[i+1]
			}
			if v, ok := strings.CutPrefix(a, f+"="); ok {
				return v
			}
		}
	}
	return ""
}

func one(rank int, title string) *step { return &step{rank: rank, verb: title} }

func with(rank int, verb string, objects []string, otherwise string) *step {
	if len(objects) == 0 {
		return one(rank, otherwise)
	}
	return &step{rank: rank, verb: verb, objects: objects}
}

// unwrap takes off what only surrounds the command: do, sudo, timeout 60, A=1.
func (n *namer) unwrap(w []string) []string {
	for len(w) > 0 {
		switch c := path.Base(w[0]); {
		case slices.Contains(keywords, w[0]):
			w = w[1:]
		case assignRe.MatchString(w[0]):
			k, v, _ := strings.Cut(w[0], "=")
			if !strings.Contains(v, "$(") && !strings.Contains(v, "`") {
				n.vars[k] = n.expand(v)
			}
			w = w[1:]
		case c == "export" || c == "local":
			w = w[1:]
		case slices.Contains([]string{"sudo", "nohup", "env", "command", "exec", "caffeinate", "stdbuf", "nice", "builtin", "timeout", "gtimeout", "xargs"}, c):
			w = w[1:]
			for len(w) > 0 {
				if slices.Contains([]string{"-u", "-n", "-I", "-P", "-k"}, w[0]) && len(w) > 1 {
					w = w[2:]
				} else if strings.HasPrefix(w[0], "-") || (c == "timeout" || c == "gtimeout") && numberRe.MatchString(w[0]) {
					w = w[1:]
				} else {
					break
				}
			}
		default:
			return w
		}
	}
	return w
}

func (n *namer) name(c shellCommand) *step {
	if len(c.words) > 1 && c.words[1] == "()" { // a function: its body comes as commands of its own
		n.funcs[c.words[0]] = true
		return nil
	}
	w := n.unwrap(c.words)
	if len(w) == 0 || n.funcs[w[0]] || slices.Contains(endWords, w[0]) {
		return nil
	}
	cmd, args := path.Base(n.expand(w[0])), w[1:]
	if c.piped && slices.Contains(filters, cmd) && !(cmd == "tee" && len(operands(args)) > 0) {
		return nil
	}
	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}
	out := ""
	if c.target != "" && !strings.HasPrefix(c.target, "/dev/") {
		out = c.target
	}
	switch cmd {
	case "cd", "pushd":
		if d := n.file(sub); d != "" {
			n.dir = d
		}
		return nil
	case "for", "case", "select", "function", "set", "echo", "printf", "true", "false", ":", "date", "pwd", "popd", "test", "[", "[[", "exit", "return", "wait", "read", "trap", "source", ".", "which", "type", "unset", "break", "continue", "shift", "umask", "ulimit", "eval":
		if out != "" && (cmd == "echo" || cmd == "printf") {
			return n.writes(out)
		}
		return nil
	case "sleep":
		if numberRe.MatchString(sub) {
			if s, err := strconv.Atoi(sub); err == nil {
				return one(4, "Wait "+strconv.Itoa(s)+" s")
			}
		}
		return one(4, "Wait")
	case "cat", "tee":
		if cmd == "tee" && len(operands(args)) > 0 {
			return n.writes(operands(args)[0])
		}
		if out != "" {
			return n.writes(out)
		}
		if len(operands(args)) == 0 { // a here-document for the next one
			return nil
		}
		return n.reads(operands(args))
	case "head", "tail", "less", "more", "cut", "bat", "nl", "plutil", "xxd", "strings":
		return n.reads(operands(args, "-n", "-c", "-d", "-f"))
	case "wc", "stat", "file", "du", "md5", "shasum", "sha256sum", "diff", "cmp":
		if cmd == "diff" || cmd == "cmp" {
			return with(24, "Compare", n.files(operands(args)), "Compare files")
		}
		return with(21, "Check", n.files(operands(args, "-f", "-c", "-t", "-a")), "Check files")
	case "jq":
		if o := operands(args, "--arg"); len(o) > 1 {
			return n.reads(o[1:])
		}
		return nil
	case "sed", "perl", "gsed":
		inPlace := slices.ContainsFunc(args, func(a string) bool {
			return strings.HasPrefix(a, "-i") || cmd == "perl" && perlEditRe.MatchString(a)
		})
		o := operands(args, "-e", "-f")
		if len(o) > 0 && o[0] == "" { // sed -i ''
			o = o[1:]
		}
		if flag(args, "-e") == "" && len(o) > 0 {
			o = o[1:]
		}
		if inPlace {
			return &step{rank: 78, verb: "Edit", objects: orFiles(n.files(o)), kind: kindEdit}
		}
		if cmd == "perl" {
			return nil
		}
		return n.reads(o)
	case "awk":
		if o := operands(args, "-F", "-v"); len(o) > 1 {
			return n.reads(o[1:])
		}
		return nil
	case "grep", "rg", "egrep", "fgrep", "ag", "zgrep":
		return n.searches(args)
	case "find", "fd", "mdfind", "locate":
		var in []string
		for _, a := range args {
			if strings.HasPrefix(a, "-") || a == "(" {
				break
			}
			in = append(in, a)
		}
		if slices.Contains(args, "-delete") {
			return &step{rank: 52, verb: "Delete files", in: n.where(in)}
		}
		if p := flag(args, "-name", "-iname"); p != "" && len(p) < 28 {
			return &step{rank: 25, verb: "Find", objects: []string{p}, in: n.where(in)}
		}
		return &step{rank: 25, verb: "Find files", in: n.where(in)}
	case "ls", "tree", "eza":
		return &step{rank: 22, verb: "List files", in: n.where(operands(args))}
	case "git":
		return n.git(args, c.heredoc)
	case "gh":
		if len(args) > 1 && sub != "api" {
			return one(56, "GitHub: "+strings.Join(args[:2], " "))
		}
		return one(56, "Ask GitHub")
	case nowWord, oldWord:
		return n.lunokod(args)
	case "mkdir":
		return with(12, "Make folder", n.files(operands(args)), "Make a folder")
	case "chmod", "chown", "touch", "ln", "open":
		return with(12, map[string]string{"chmod": "Set permissions of", "chown": "Set the owner of", "touch": "Touch", "ln": "Link", "open": "Open"}[cmd], n.files(tail1(operands(args))), "Change files")
	case "rm", "trash":
		return with(51, "Delete", n.files(operands(args)), "Delete files")
	case "cp", "ditto", "rsync", "scp":
		return with(51, "Copy", n.files(head1(operands(args, "-e", "-i"))), "Copy files")
	case "mv":
		return with(51, "Move", n.files(head1(operands(args))), "Move files")
	case "tar", "unzip", "zip", "gunzip", "gzip":
		return one(51, map[bool]string{true: "Unpack an archive", false: "Pack an archive"}[cmd == "unzip" || cmd == "gunzip" || strings.Contains(sub, "x")])
	case "pkill", "kill", "killall":
		if o := n.files(operands(args)); cmd != "kill" && len(o) > 0 {
			return &step{rank: 50, verb: "Stop", objects: o[:1]}
		}
		return one(50, "Stop a process")
	case "ps", "pgrep", "lsof", "top":
		return one(21, "Check running processes")
	case "launchctl":
		return one(50, "Manage a background service")
	case "systemctl", "journalctl":
		if cmd == "journalctl" {
			return one(26, "Read the logs")
		}
		if slices.Contains([]string{"start", "stop", "restart", "reload", "enable", "disable"}, sub) {
			return with(72, upperFirst(sub), n.files(operands(args[1:])), "Manage a service")
		}
		return with(23, "Check service", n.files(operands(args[1:], "-p")), "Check services")
	case "log":
		return one(26, "Read the Mac's log")
	case "curl", "wget", "http":
		return n.requests(args, out)
	case "ssh":
		return n.remote(args, c.heredoc)
	case "python", "python3", "node", "ruby", "bun", "deno", "osascript", "swift", "tsx":
		return n.script(cmd, args, c.heredoc)
	case "uv", "uvx", "npx", "pnpx":
		return n.runner(cmd, args, c)
	case "sh", "bash", "zsh":
		if code := flag(args, "-c", "-lc"); code != "" || c.heredoc != "" {
			if code == "" {
				code = c.heredoc
			}
			if t := titleIn(code, n.depth+1); t.en != "" {
				return &step{rank: 66, verb: t.en, ru: t.ru}
			}
			return nil
		}
		return with(66, "Run", n.files(head(operands(args), 1)), "Run a script")
	case "go":
		switch sub {
		case "test":
			return tests(flag(args, "-run"))
		case "build", "install":
			return &step{rank: 76, verb: kindBuild, kind: kindBuild}
		case "vet":
			return one(60, "Check the code")
		case "run":
			return with(66, "Run", n.files(head(operands(args[1:]), 1)), "Run the program")
		case "mod", "get":
			return one(60, "Update Go modules")
		}
		return one(21, "Ask Go")
	case "gofmt", "goimports", "prettier", "black", "swiftformat":
		return one(40, "Format the code")
	case "ruff", "eslint", "mypy", "tsc", "staticcheck", "swiftlint", "shellcheck":
		return one(60, "Check the code")
	case "pytest", "jest", "vitest", "playwright":
		return tests("")
	case "cargo", "npm", "pnpm", "yarn", "make", "gradle", "gradlew":
		return n.task(cmd, args)
	case "xcodegen":
		return one(40, "Generate the Xcode project")
	case "xcodebuild":
		return n.xcode(args)
	case "xcrun":
		return n.xcrun(args)
	case "brew", "pip", "pip3", "apt", "apt-get":
		o := operands(args)
		if len(o) > 0 && (o[0] == "install" || o[0] == "upgrade") {
			return with(74, "Install", n.files(o[1:]), "Install packages")
		}
		return one(21, "Check packages")
	case "docker":
		if slices.Contains([]string{"ps", "images", "inspect", "volume", "stats"}, sub) {
			return one(23, "Check containers")
		}
		if sub == "logs" {
			return one(26, "Read a container's logs")
		}
		if sub == "build" {
			return one(76, "Build a container")
		}
		return one(60, "Docker "+clip(sub, 12))
	case "homebase":
		if sub == "deploy" {
			return one(92, "Deploy")
		}
		return one(24, "Homebase "+clip(sub, 12))
	case "sqlite3", "psql", "duckdb":
		return with(27, "Query", n.files(head(operands(args, "-cmd", "-c", "-U", "-h", "-d"), 1)), "Query the database")
	case "claude", "opencode":
		if slices.Contains(args, "--version") || slices.Contains(args, "--help") {
			return one(21, "Check "+cmd)
		}
		return one(66, "Run "+cmd)
	case "ffmpeg", "magick", "convert", "sips", "montage":
		return one(62, "Process pictures or video")
	case "ffprobe", "identify":
		return one(22, "Check a picture or video")
	case "codesign", "security":
		return one(27, "Check signing")
	case "defaults":
		return one(24, "Check the Mac's settings")
	case "dig", "whois", "host", "nslookup", "ping", "nc", "traceroute":
		return one(27, "Check the network")
	}
	if ext := path.Ext(cmd); slices.Contains([]string{".sh", ".py", ".js", ".rb", ".swift"}, ext) {
		return one(66, "Run "+cmd)
	}
	return nil
}

func head(a []string, n int) []string { return a[:min(n, len(a))] }
func head1(a []string) []string       { return a[:max(0, len(a)-1)] } // all but the last: what's copied
func tail1(a []string) []string       { return a[max(0, len(a)-1):] }

func upperFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

func tests(only string) *step {
	only = strings.Trim(strings.Split(only, "|")[0], "^$()")
	if only != "" && plainRe.MatchString(only) {
		return &step{rank: 80, verb: "Run test", objects: []string{only}, kind: kindTests}
	}
	return &step{rank: 80, verb: kindTests, kind: kindTests}
}

func (n *namer) reads(args []string) *step {
	return with(28, "Read", n.files(args), "Read files")
}

// writes: a file in a temporary folder is a helper for what comes next.
func (n *namer) writes(file string) *step {
	rank := 72
	if p := n.expand(file); strings.HasPrefix(p, "/tmp") || strings.HasPrefix(p, "/private/tmp") || strings.HasPrefix(p, "$") || strings.HasSuffix(p, ".log") {
		rank = 14
	}
	return with(rank, "Write", n.files([]string{file}), "Write a file")
}

const kindSearch, kindTests, kindEdit, kindBuild = "Search in", "Run tests", "Edit", "Build"

func (n *namer) searches(args []string) *step {
	o := operands(args, "-A", "-B", "-C", "-m", "-e", "-g", "-t", "-f")
	pattern := flag(args, "-e")
	if pattern == "" && len(o) > 0 {
		pattern, o = o[0], o[1:]
	}
	in := n.files(o)
	if len(in) == 0 && n.dir != "" {
		in = []string{n.dir}
	}
	pattern = strings.TrimSpace(strings.ReplaceAll(pattern, `\`, ""))
	verb := "Search"
	if plainRe.MatchString(pattern) {
		verb += " for “" + pattern + "”"
	}
	if len(in) > 0 {
		verb += " in"
	}
	return &step{rank: 28, verb: verb, objects: in, kind: kindSearch}
}

func (n *namer) git(args []string, heredoc string) *step {
	args = args[:len(args):len(args)]
	for len(args) > 1 && strings.HasPrefix(args[0], "-") { // git -C dir, -c key=value
		if args[0] == "-C" || args[0] == "-c" {
			args = args[1:]
		}
		args = args[1:]
	}
	if len(args) == 0 {
		return nil
	}
	switch sub := args[0]; sub {
	case "commit":
		msg := flag(args, "-m", "-qm", "-am", "-qam", "--message")
		if strings.HasPrefix(msg, "$(") { // "$(cat <<'EOF'"
			msg = n.message
		} else if msg == "" {
			msg = heredoc
		}
		if msg, _, _ = strings.Cut(strings.TrimSpace(msg), "\n"); msg == "" || strings.Contains(msg, "$") {
			return one(90, "Git commit")
		}
		return one(90, "Commit “"+clip(msg, 48)+"”")
	case "push":
		return one(88, "Push to git")
	case "status":
		return one(21, "Check git status")
	case "log", "blame", "reflog", "shortlog":
		return one(22, "Look at git history")
	case "diff", "show":
		return one(23, "Look at changes")
	case "add", "rev-parse", "config", "branch", "remote", "ls-files", "fetch", "tag":
		return one(10, "Git "+sub)
	case "grep":
		return n.searches(args[1:])
	default:
		return one(60, "Git "+clip(sub, 16))
	}
}

func (n *namer) lunokod(args []string) *step {
	if len(args) > 1 && args[0] == "task" {
		switch args[1] {
		case "step":
			return one(6, "Log a step")
		case "stop", "halt", "runs":
			if len(args) > 2 && isKey(args[2]) { // from the project's chat (manage.go)
				if args[1] == "runs" {
					return one(21, "Look at a task's commands")
				}
				return one(91, map[string]string{"stop": "Stop a task", "halt": "Stop a task's command"}[args[1]])
			}
			return map[string]*step{"stop": one(91, "Report on the task"), "halt": one(91, "Stop a task's command"), "runs": one(21, "Look at a task's commands")}[args[1]]
		case "line":
			return one(21, "Look who waits for what")
		case "move":
			if len(args) > 2 && isTicket(args[2]) {
				return one(70, "Change the order in line")
			}
			return one(70, "Change the order of the tasks")
		case "done", "blocked":
			return one(91, "Report on the task")
		case "add":
			return one(70, "Add a task")
		case "ask":
			return one(91, "Ask another chat")
		case "need":
			return one(91, "Ask another project for a task")
		case "wait":
			return one(91, "Wait for another task")
		case "answer":
			return one(91, "Answer a task")
		case "unask":
			return one(91, "Take a question back")
		case "context":
			return one(60, "Give the question its context")
		case "notify":
			return one(91, "Tell the user something important")
		case "model":
			return one(70, "Choose who does the task")
		case "later":
			if len(args) == 2 {
				return one(21, "Look at what was put off")
			}
			return one(60, "Put something off")
		case "sorted":
			return one(60, "Note what came of a report")
		case "agreed":
			return one(60, "Note what was agreed")
		case "list", "help", "--help", "-h":
			return one(21, "Look at the tasks")
		}
		return one(60, upperFirst(clip(args[1], 12))+" the task")
	}
	if len(args) > 0 {
		switch args[0] {
		case "handoff":
			return one(91, "Move the task to another chat")
		case "topic":
			return one(91, "Make a project of the topic")
		case "fresh":
			return one(91, "Start a new session")
		case "projects":
			return one(21, "List the projects")
		case "models":
			return one(21, "Look at the models")
		case "limits":
			return one(21, "Look at what's left of the limits")
		case "load":
			return one(21, "Look how busy the computer is")
		}
	}
	if i := slices.Index(args, "--"); i > 0 && i+1 < len(args) && slices.Contains([]string{"outside", "make", "heavy", "site"}, args[0]) { // what it runs
		return n.name(shellCommand{words: args[i+1:]})
	}
	if len(args) > 1 && args[0] == "secret" {
		return one(60, "Use a secret")
	}
	return nil
}

func (n *namer) requests(args []string, out string) *step {
	host := ""
	for _, a := range args {
		a = n.expand(a)
		if !strings.Contains(a, "://") && !strings.HasPrefix(a, "localhost") && !strings.HasPrefix(a, "127.0.0.1") {
			continue
		}
		if !strings.Contains(a, "://") {
			a = "http://" + a
		}
		if u, err := url.Parse(strings.Fields(a + " x")[0]); err == nil && u.Host != "" && !strings.Contains(u.Host, "$") {
			host = u.Host
			break
		}
	}
	verb, rank := "Call", 55
	if f := flag(args, "-o", "--output"); f != "" && !strings.HasPrefix(f, "/dev/") || slices.Contains(args, "-O") || out != "" {
		verb = "Download from"
	}
	if host == "" {
		return one(rank, "Make a web request")
	}
	return &step{rank: rank, verb: verb, objects: []string{host}}
}

func (n *namer) remote(args []string, heredoc string) *step {
	o := operands(args, "-o", "-i", "-p", "-l", "-L", "-R", "-D", "-J", "-F")
	if len(o) == 0 {
		return nil
	}
	host := n.expand(o[0])
	if _, h, ok := strings.Cut(host, "@"); ok {
		host = h
	}
	on := " on " + host
	if strings.ContainsAny(host, "$`") {
		on = " on a server"
	}
	code := strings.Join(o[1:], " ")
	if heredoc != "" {
		code = heredoc
	}
	t := titleIn(code, n.depth+1)
	if t.en == "" {
		t = titled{"Run a command", ruTitle("Run a command")}
	}
	return &step{rank: 70, verb: t.en + on, ru: t.ru + ruTitle(on)}
}

// script is code given to an interpreter: a file, or in the command itself.
func (n *namer) script(cmd string, args []string, heredoc string) *step {
	name := map[string]string{"python": "Python", "python3": "Python", "node": "JavaScript", "bun": "JavaScript", "deno": "JavaScript", "tsx": "TypeScript", "ruby": "Ruby", "osascript": "AppleScript", "swift": "Swift"}[cmd]
	code := flag(args, "-c", "-e")
	if code == "" {
		if o := operands(args, "-m", "-W", "-X"); len(o) > 0 && o[0] != "-" {
			if cmd == "swift" && slices.Contains([]string{"build", "test", "run", "package"}, o[0]) {
				return n.task(cmd, args)
			}
			return with(66, "Run", n.files(o[:1]), "Run a "+name+" script")
		}
		if m := flag(args, "-m"); m != "" {
			if m == "pytest" || m == "unittest" {
				return tests("")
			}
			return one(66, "Run "+m)
		}
		code = heredoc
	}
	if code == "" {
		if slices.Contains(args, "--version") || slices.Contains(args, "-V") {
			return one(21, "Check "+cmd)
		}
		return nil // its code comes through a pipe
	}
	if strings.Contains(code, "PIL") && strings.Contains(code, ".save(") {
		return one(62, "Process pictures or video")
	}
	if writesRe.MatchString(code) {
		var names []string
		for _, m := range fileRe.FindAllStringSubmatch(code, -1) {
			if slices.Contains(codeFiles, strings.ToLower(path.Ext(m[1]))) && !strings.Contains(m[1], "://") {
				if f := n.file(m[1]); f != "" && !slices.Contains(names, f) {
					names = append(names, f)
				}
			}
		}
		return &step{rank: 78, verb: "Edit", objects: orFiles(names), in: " with a script", kind: kindEdit}
	}
	return one(65, "Run a "+name+" script")
}

func orFiles(names []string) []string {
	if len(names) == 0 {
		return []string{"files"}
	}
	return names
}

// runner is uv run, npx: what it runs.
func (n *namer) runner(cmd string, args []string, c shellCommand) *step {
	if cmd == "uv" {
		if len(args) == 0 || args[0] != "run" {
			return one(60, "Manage Python packages")
		}
		args = args[1:]
	}
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		if slices.Contains([]string{"--with", "--from", "--python", "-p", "--project", "--directory", "--package"}, args[0]) && len(args) > 1 {
			args = args[1:]
		}
		args = args[1:]
	}
	if len(args) == 0 {
		return nil
	}
	if s := n.name(shellCommand{words: args, heredoc: c.heredoc, target: c.target}); s != nil {
		return s
	}
	return with(66, "Run", n.files(args[:1]), "Run a script")
}

// task is a project's own command: make install, npm run build.
func (n *namer) task(cmd string, args []string) *step {
	o := operands(args, "-C", "-f", "-j", "--prefix", "--manifest-path")
	o = slices.DeleteFunc(o, func(a string) bool { return assignRe.MatchString(a) })
	if len(o) > 1 && o[0] == "run" && cmd != "cargo" {
		o = o[1:]
	}
	if len(o) == 0 {
		return map[bool]*step{true: &step{rank: 76, verb: kindBuild, kind: kindBuild}, false: one(74, "Install packages")}[cmd == "make" || cmd == "gradle"]
	}
	switch {
	case strings.HasPrefix(o[0], "test"):
		return tests("")
	case o[0] == "build":
		return &step{rank: 76, verb: kindBuild, kind: kindBuild}
	case cmd != "make" && slices.Contains([]string{"install", "ci", "i", "add"}, o[0]):
		return one(74, "Install packages")
	case slices.Contains([]string{"lint", "check", "clippy", "vet"}, o[0]) && cmd != "make":
		return one(60, "Check the code")
	}
	return one(75, "Run "+cmd+" "+clip(o[0], 20))
}

func (n *namer) xcode(args []string) *step {
	var only []string
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, "-only-testing:"); ok {
			only = append(only, path.Base(v))
		}
	}
	if slices.Contains(args, "test") || slices.Contains(args, "test-without-building") || len(only) > 0 {
		return with(80, "Run UI test", n.files(only), "Run the app's tests")
	}
	if slices.Contains(args, "-list") || slices.Contains(args, "-version") || slices.Contains(args, "-showdestinations") || slices.Contains(args, "-showBuildSettings") {
		return one(21, "Check the Xcode project")
	}
	to := n.expand(flag(args, "-destination"))
	switch {
	case strings.Contains(to, "Simulator"):
		return &step{rank: 76, verb: "Build the app", in: " for the simulator", kind: "Build the app"}
	case strings.Contains(to, "macOS"):
		return &step{rank: 76, verb: "Build the app", in: " for the Mac", kind: "Build the app"}
	case strings.HasPrefix(to, "id="):
		return &step{rank: 76, verb: "Build the app", in: " for the device", kind: "Build the app"}
	}
	return one(76, "Build the app")
}

func (n *namer) xcrun(args []string) *step {
	o := operands(args, "--device", "--sdk")
	if len(o) == 0 {
		return nil
	}
	all := " " + strings.Join(o, " ") + " "
	has := func(s string) bool { return strings.Contains(all, " "+s+" ") }
	switch o[0] {
	case "devicectl":
		switch {
		case has("install"):
			return one(74, "Install the app on the device")
		case has("launch"):
			return one(64, "Open the app on the device")
		case has("copy"):
			return one(55, "Copy files from the device")
		}
		return one(24, "Check the devices")
	case "simctl":
		switch {
		case has("screenshot"):
			return one(62, "Take a screenshot")
		case has("recordVideo"):
			return one(62, "Record the simulator")
		case has("launch"):
			return one(61, "Open the app in the simulator")
		case has("install"):
			return one(61, "Install the app in the simulator")
		case has("list"):
			return one(21, "List the simulators")
		case has("push"):
			return one(61, "Send a test notification")
		}
		return one(50, "Set up the simulator")
	}
	return n.name(shellCommand{words: o})
}
