package main

// Steps nobody has to judge: they only read what's no secret, or build and test the project. A model would say yes to each
// of them, for thousands of tokens.
//
// This is a list of what is known, never of what is dangerous: a command, a flag or a sign of the shell that isn't here goes to
// the judge. So the shell is read more strictly than in folders.go: no $, no backquotes, no braces, no redirection but to
// /dev/null, no background, no here-documents, no assignments.

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type plainWordAt struct {
	text   string
	glob   bool // has a * or ? that the shell replaces
	quoted bool
}

type plainPart struct {
	words  []plainWordAt
	before string // what joins it to the one before: "", "&&", "||", ";", "|"
}

const plainChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./:@,+-=%^"

var quietRe = regexp.MustCompile(`^(?:(?:[12]?>|&>)[ ]?/dev/null|2>&1|1>&2)(?:[ \t\n;|&]|$)`)

// plainParts splits a command, ok only if every sign in it is known to do nothing else.
func plainParts(s string) (parts []plainPart, ok bool) {
	var words []plainWordAt
	var w plainWordAt
	in := false
	join := ""
	endWord := func() {
		if in {
			words = append(words, w)
		}
		w, in = plainWordAt{}, false
	}
	end := func(next string) bool {
		endWord()
		if len(words) == 0 {
			return next == ";" && join != "|" && join != "&&" && join != "||" // an empty line
		}
		parts = append(parts, plainPart{words, join})
		words, join = nil, next
		return true
	}
	for i := 0; i < len(s); {
		ch := s[i]
		if !in {
			if m := quietRe.FindString(s[i:]); m != "" {
				if len(words) == 0 {
					return nil, false
				}
				i += len(strings.TrimRight(m, " \t\n;|&"))
				if strings.HasSuffix(strings.TrimRight(m, " \t\n;|"), "&") { // "2>/dev/null&": the & is the shell's own
					return nil, false
				}
				continue
			}
		}
		switch {
		case ch == ' ' || ch == '\t':
			endWord()
			i++
		case ch == '\n' || ch == ';':
			if ch == ';' && !in && len(words) == 0 || !end(";") {
				return nil, false
			}
			i++
		case strings.HasPrefix(s[i:], "&&"), strings.HasPrefix(s[i:], "||"):
			if !end(s[i : i+2]) {
				return nil, false
			}
			i += 2
		case ch == '|':
			if strings.HasPrefix(s[i:], "|&") || !end("|") {
				return nil, false
			}
			i++
		case ch == '\'':
			n := strings.IndexByte(s[i+1:], '\'')
			if n < 0 {
				return nil, false
			}
			w.text += s[i+1 : i+1+n]
			in, w.quoted = true, true
			i += n + 2
		case ch == '"':
			in, w.quoted = true, true
			for i++; ; i++ {
				if i >= len(s) || s[i] == '$' || s[i] == '`' || s[i] == '!' {
					return nil, false
				}
				if s[i] == '"' {
					break
				}
				if s[i] == '\\' && (i+1 >= len(s) || strings.IndexByte("$`\"\\\n", s[i+1]) >= 0) {
					return nil, false
				}
				w.text += string(s[i])
			}
			i++
		case strings.HasPrefix(s[i:], `\(`) || strings.HasPrefix(s[i:], `\)`) || strings.HasPrefix(s[i:], `\!`): // find's
			in, w.quoted = true, true
			w.text += s[i+1 : i+2]
			i += 2
		case ch == '*' || ch == '?':
			in, w.glob = true, true
			w.text += string(ch)
			i++
		case ch == '~':
			next := byte(' ')
			if i+1 < len(s) {
				next = s[i+1]
			}
			switch {
			case !in && next == '/':
				w.text = homeDir
			case in && !strings.ContainsAny(w.text, "=:") && strings.IndexByte("0123456789 ;|\n", next) >= 0: // HEAD~3
				w.text += "~"
			default:
				return nil, false
			}
			in = true
			i++
		case strings.IndexByte(plainChars, ch) >= 0:
			if ch == '=' && !in && strings.TrimLeft(s[i:i+strings.IndexAny(s[i:]+" ", " \t\n;|&")], "=") != "" { // zsh: =ls. A line of them is a line
				return nil, false
			}
			in = true
			w.text += string(ch)
			i++
		default:
			return nil, false
		}
	}
	endWord()
	if len(words) > 0 {
		parts = append(parts, plainPart{words, join})
	} else if join != "" && join != ";" {
		return nil, false
	}
	for _, p := range parts {
		for _, w := range p.words {
			if strings.ContainsFunc(w.text, func(r rune) bool { return r < ' ' && r != '\t' && r != '\n' || r == 0x7f }) {
				return nil, false
			}
		}
	}
	return parts, len(parts) > 0
}

// How a command is known: the flags it may have, and what its other words are.
type plainTool struct {
	flags  *regexp.Regexp
	valued string // flags whose value is the next word, between spaces
	free   int    // so many first operands aren't files; -1: none is
	prints bool   // shows what's in the files, not only their names
}

func flagsOf(re string) *regexp.Regexp { return regexp.MustCompile(`^(?:` + re + `)$`) }

var plainTools = map[string]plainTool{
	"pwd": {flags: flagsOf(`-[LP]`)}, "true": {free: -1}, "false": {free: -1}, "echo": {free: -1},
	"printf": {free: -1}, "basename": {free: -1}, "dirname": {free: -1}, "which": {flags: flagsOf(`-a`), free: -1},
	"ls":   {flags: flagsOf(`-[aAlhtrSR1dFGpis]+`)},
	"wc":   {flags: flagsOf(`-[lwcmL]+`)},
	"du":   {flags: flagsOf(`-[shkmcax]+|-d\d+`), valued: " -d "},
	"tree": {flags: flagsOf(`-[ad]+|-L`), valued: " -L "},
	"stat": {flags: flagsOf(`-[xLs]+`)},
	"cat":  {flags: flagsOf(`-[nbsvet]+`), prints: true},
	"nl":   {flags: flagsOf(`-ba`), prints: true},
	"head": {flags: flagsOf(`-\d+|-[nc]-?\d*|-q`), prints: true},
	"tail": {flags: flagsOf(`-\d+|-[nc][+-]?\d*|-q`), prints: true},
	"diff": {flags: flagsOf(`-[uqrwbBN]+|-U\d+`), prints: true},
	"cmp":  {flags: flagsOf(`-s`), prints: true},
	"sort": {flags: flagsOf(`-[nrufbhV]+|-k[\d,.nr]*|-t.?`), valued: " -k -t ", prints: true},
	"uniq": {flags: flagsOf(`-[cdui]+`), free: -2},
	"tr":   {flags: flagsOf(`-[dscC]+`), free: -1},
	"cut":  {flags: flagsOf(`-d.?|-[fc][\d,-]*|-s`), valued: " -d -f -c ", prints: true},
	"grep": {flags: flagsOf(`-[rRnHhiIlLcowvEFGPsqax]+|-[ABCm]\d*|-e|--(?:include|exclude|exclude-dir)=.+|--color=never`),
		valued: " -A -B -C -m -e ", free: 1, prints: true},
	"rg": {flags: flagsOf(`-[nNHIilcowvFPsSqxa]+|-[ABCm]\d*|-[etg]|--(?:glob|type)(?:=.+)?|--files|--no-heading|--color=never|--hidden`),
		valued: " -A -B -C -m -e -t -g --glob --type ", free: 1, prints: true},
}

func init() {
	plainTools["egrep"], plainTools["fgrep"] = plainTools["grep"], plainTools["grep"]
}

var (
	pythonRe      = regexp.MustCompile(`^python[\d.]*$`)
	sedSetRe      = regexp.MustCompile(`\[\^?[\w .-]+\]`)
	plainNumberRe = regexp.MustCompile(`^[+-]?\d+$`)
	sedPrintRe    = regexp.MustCompile(`^\s*(?:(?:\d+|\$|/[^/\\\n]+/)(?:,(?:\d+|\$|/[^/\\\n]+/))?[pq=]\s*(?:;\s*|$))+$`)
	// s/a/b/ without its flags w and e
	sedSwapRe    = regexp.MustCompile(`^(?:s(?:/(?:[^/\\\n]|\\.)*/(?:[^/\\\n]|\\.)*/|\|(?:[^|\\\n]|\\.)*\|(?:[^|\\\n]|\\.)*\||#(?:[^#\\\n]|\\.)*#(?:[^#\\\n]|\\.)*#|,(?:[^,\\\n]|\\.)*,(?:[^,\\\n]|\\.)*,)[gpI\d]*\s*(?:;\s*|$))+$`)
	awkDoesRe    = regexp.MustCompile(`[|<>@\\]|system|getline|ENVIRON|PROCINFO|ARG[VC]|close|fflush|\bload|include`)
	findTestRe   = flagsOf(`-(?:name|iname|path|ipath|not|type|maxdepth|mindepth|size|mtime|mmin|newer|print|o|a|empty|prune|print0)|-\d+[kMG]?`)
	gitReadRe    = flagsOf(`-\d+|-n\d*|-[psbwavr]+|-vv|-U\d+|--|--(?:oneline|stat|name-only|name-status|cached|staged|graph|all|no-color|color=never|decorate|short|porcelain|numstat|shortstat|reverse|follow|branch|no-merges|merges|first-parent|abbrev-ref|abbrev-commit|show-toplevel|show-current|list|others|modified|exclude-standard|tags|always|word-diff|ignored|untracked-files=\w+)|--(?:since|until|after|before|author|grep|format|pretty|date|diff-filter|max-count|unified)=.*`)
	gitReads     = []string{"status", "diff", "log", "show", "rev-parse", "ls-files", "blame", "shortlog", "describe", "rev-list", "merge-base"}
	gitLists     = []string{"branch", "tag", "remote"} // with an operand they change something
	lunokodReads = flagsOf(`load|projects|folder|secret list|models|limits|parallel|--help|task list|task runs|task line|task made`)
)

// plainBuilds build and test the project where it lies. What a test does isn't known to a judge either: it sees the command.
var plainBuilds = map[string]struct{ does, flags *regexp.Regexp }{
	"go":         {flagsOf(`build|test|vet`), flagsOf(`-v|-race|-short|-failfast|-(?:run|count|timeout|parallel|skip)(?:=.*)?`)},
	"cargo":      {flagsOf(`build|check|test|clippy`), flagsOf(`--release|--all|--workspace|--all-targets|--all-features|-q|--quiet`)},
	"swift":      {flagsOf(`build|test`), flagsOf(`-c|--filter`)},
	"npm":        {flagsOf(`test|run`), flagsOf(`--silent|-s`)},
	"make":       {flagsOf(`build|test|check|lint|vet`), flagsOf(`-j\d*|-s`)},
	"pytest":     {nil, flagsOf(`-[qvxsl]+|-k|--tb=\w+|--lf`)},
	"xcodebuild": {nil, flagsOf(`-(?:scheme|configuration|destination|project|workspace|derivedDataPath|sdk|quiet|allowProvisioningUpdates|only-testing:\S+|showBuildSettings|list)`)},
}

var (
	xcodeValueRe = flagsOf(`-(?:scheme|configuration|project|workspace|derivedDataPath|sdk)`)
	xcodeDoesRe  = flagsOf(`build|test|build-for-testing|test-without-building`)
)

var npmScriptRe = flagsOf(`build|test|lint|typecheck|check|type-check`)

// plainStep: the step may go ahead with nobody asked. If it would, but for looking into other projects of the user's, those are in
// beyond, and the judge is asked about each of them once.
func (g gateAction) plainStep() (ok bool, beyond []string) {
	p := plainLook{g: g}
	for _, d := range append([]string{g.Dir}, g.Open...) {
		if d != "" && !wholeHome(d, "/") {
			p.roots = append(p.roots, realPath(d))
		}
	}
	if len(p.roots) == 0 || g.Patch != "" || g.Pieces {
		return false, nil
	}
	if g.Cwd != "" {
		p.cwd, p.known = realPath(g.Cwd), true
	}
	switch g.Action {
	case "shell":
		if len(g.Resources) != 1 || !p.shell(g.Resources[0]) {
			return false, nil
		}
	case "read", "grep":
		if len(g.Resources) != 1 || !filepath.IsAbs(g.Resources[0]) || !p.path(g.Resources[0], true, g.Action == "grep") {
			return false, nil
		}
	default:
		return false, nil
	}
	return len(p.beyond) == 0, p.beyond
}

type plainLook struct {
	g      gateAction
	roots  []string // where it may read, and the first is the project
	cwd    string
	known  bool // where the command runs is known
	beyond []string
	walked int
}

func (p *plainLook) shell(cmd string) bool {
	if ownCommand(cmd) {
		return true
	}
	parts, ok := plainParts(cmd)
	if !ok {
		return false
	}
	moved := true // every command before surely ran and changed nothing but the folder
	for i, part := range parts {
		name := part.words[0].text
		if part.words[0].glob {
			return false
		}
		if name == "cd" {
			// Not in a pipe, nor where it may be passed over: the folder has to be known for sure.
			if !moved || part.before == "|" || part.before == "||" || i+1 < len(parts) && (parts[i+1].before == "|" || parts[i+1].before == "||") || !p.cd(part.words[1:]) {
				return false
			}
			continue
		}
		moved = moved && name == "echo" && part.before != "|"
		if !p.command(name, part.words[1:], part.before == "|") {
			return false
		}
	}
	return true
}

func (p *plainLook) cd(args []plainWordAt) bool {
	if len(args) != 1 || args[0].glob || strings.HasPrefix(args[0].text, "-") {
		return false
	}
	to := args[0].text
	if !filepath.IsAbs(to) {
		if !p.known {
			return false
		}
		to = filepath.Join(p.cwd, to)
	}
	to = filepath.Clean(to)
	if real, err := filepath.EvalSymlinks(to); err != nil || real != to && real != "/private"+to && !p.isRoot(real) { // through a link ".." would lead elsewhere
		return false
	} else {
		to = real
	}
	if st, err := os.Stat(to); err != nil || !st.IsDir() || !p.path(to, false, false) {
		return false
	}
	p.cwd, p.known = to, true
	return true
}

func (p *plainLook) isRoot(dir string) bool { return slices.Contains(p.roots, dir) }

func (p *plainLook) command(name string, args []plainWordAt, piped bool) bool {
	switch name {
	case "sed":
		return p.sed(args)
	case "awk":
		return p.awk(args, piped)
	case "find":
		return p.find(args)
	case "git":
		return p.git(args)
	case nowWord, oldWord:
		var w []string
		for _, a := range args {
			w = append(w, a.text)
		}
		if i := slices.Index(w, "--"); len(w) > 0 && w[0] == "heavy" && i > 0 && i+1 < len(w) { // what it runs, when there's room
			return !args[i+1].glob && p.command(w[i+1], args[i+2:], piped)
		}
		return lunokodReads.MatchString(strings.Join(w, " ")) || len(w) == 3 && w[0] == "task" && w[1] == "step"
	case "sleep":
		return len(args) == 1 && plainNumberRe.MatchString(args[0].text)
	case "date":
		return len(args) == 0 || len(args) == 1 && strings.HasPrefix(args[0].text, "+")
	}
	if name == "printf" && len(args) > 0 && strings.HasPrefix(args[0].text, "-") { // -v sets a variable, PATH too
		return false
	}
	if pythonRe.MatchString(name) && len(args) > 1 && args[0].text == "-m" && args[1].text == "pytest" {
		name, args = "pytest", args[2:]
	}
	if b, ok := plainBuilds[name]; ok {
		return p.build(name, args, b.does, b.flags)
	}
	t, ok := plainTools[name]
	return ok && p.tool(name, t, args, piped)
}

func (p *plainLook) tool(name string, t plainTool, args []plainWordAt, piped bool) bool {
	var files []plainWordAt
	recursive, listed := name == "rg" || name == "diff", false // diff shows the files of a folder without being told to go into it
	free := t.free
	plain := false // after --
	for i := 0; i < len(args); i++ {
		a := args[i].text
		if plain || a == "-" || !strings.HasPrefix(a, "-") {
			files = append(files, args[i])
			continue
		}
		if a == "--" {
			plain = true
			continue
		}
		if t.flags == nil {
			if t.free == -1 {
				continue
			}
			return false
		}
		if args[i].glob || !t.flags.MatchString(a) {
			return false
		}
		if strings.HasSuffix(name, "grep") && !strings.HasPrefix(a, "--") && strings.ContainsAny(a, "rR") {
			recursive = true
		}
		if a == "--files" {
			free, listed = 0, true
		}
		if strings.Contains(t.valued, " "+a+" ") {
			if i++; i == len(args) || args[i].glob {
				return false
			}
			if a == "-e" {
				free = 0
			} else if strings.Contains(" -A -B -C -m -L ", " "+a+" ") && !plainNumberRe.MatchString(args[i].text) {
				return false
			}
		}
	}
	switch {
	case free == -1:
		return true
	case free == -2: // a second operand would be written to
		return len(files) == 0
	case free > 0:
		if len(files) < free || files[0].glob {
			return false
		}
		files = files[free:]
	}
	if len(files) == 0 {
		if piped && (!recursive || name == "rg") && name != "ls" && name != "du" && name != "tree" {
			return true
		}
		files = []plainWordAt{{text: "."}}
	}
	for _, f := range files {
		if f.text != "-" && !p.file(f, t.prints && !listed, recursive && !listed) {
			return false
		}
	}
	return true
}

func (p *plainLook) sed(args []plainWordAt) bool {
	quiet := false
	for len(args) > 0 && strings.HasPrefix(args[0].text, "-") {
		switch args[0].text {
		case "-n", "-nE", "-En":
			quiet = true
		case "-E":
		default:
			return false
		}
		args = args[1:]
	}
	// In [/] the sign that ends the pattern is a mere sign to the sed of macOS, and not to our expressions.
	if len(args) > 0 && strings.Contains(sedSetRe.ReplaceAllString(args[0].text, ""), "[") {
		return false
	}
	if len(args) == 0 || args[0].glob || !(quiet && sedPrintRe.MatchString(args[0].text)) && !sedSwapRe.MatchString(args[0].text) {
		return false
	}
	for _, f := range args[1:] {
		if strings.HasPrefix(f.text, "-") || !p.file(f, true, false) { // GNU takes flags after files too: -i
			return false
		}
	}
	return true
}

// awk may only count and print: no other programs or files, by any of its ways.
func (p *plainLook) awk(args []plainWordAt, piped bool) bool {
	for len(args) > 0 && strings.HasPrefix(args[0].text, "-F") {
		if args[0].glob || len(args) > 1 && args[1].glob { // file names could become the program
			return false
		}
		if args[0].text == "-F" {
			args = args[1:]
		}
		if len(args) > 0 {
			args = args[1:]
		}
	}
	if len(args) == 0 || args[0].glob || strings.HasPrefix(args[0].text, "-") || awkDoesRe.MatchString(args[0].text) || len(args) == 1 && !piped {
		return false
	}
	for _, f := range args[1:] {
		if strings.HasPrefix(f.text, "-") || !p.file(f, true, false) {
			return false
		}
	}
	return true
}

func (p *plainLook) find(args []plainWordAt) bool {
	n := 0
	for n < len(args) && !strings.HasPrefix(args[n].text, "-") {
		if !p.file(args[n], false, false) {
			return false
		}
		n++
	}
	if n == 0 && !p.path(".", false, false) {
		return false
	}
	for _, a := range args[n:] {
		if a.glob || strings.HasPrefix(a.text, "-") && !findTestRe.MatchString(a.text) {
			return false
		}
	}
	return true
}

func (p *plainLook) git(args []plainWordAt) bool {
	at := plainWordAt{text: "."}
	for len(args) > 0 && strings.HasPrefix(args[0].text, "-") {
		switch {
		case args[0].text == "--no-pager":
			args = args[1:]
		case args[0].text == "-C" && len(args) > 1 && !args[1].glob && at.text == ".":
			at, args = args[1], args[2:]
		default:
			return false
		}
	}
	if len(args) == 0 || !p.file(at, false, false) {
		return false
	}
	what := args[0].text
	lists := slices.Contains(gitLists, what)
	if !lists && !slices.Contains(gitReads, what) {
		return false
	}
	outside := what == "diff" && p.outsideRepo(at.text, args[1:]) // it compares folders then, whatever is in them
	for _, a := range args[1:] {
		switch {
		case strings.HasPrefix(a.text, "-"):
			if a.glob || !gitReadRe.MatchString(a.text) {
				return false
			}
			if what == "remote" { // -v shows addresses, which may have a password in them
				return false
			}
		case lists:
			return false
		default:
			if at.text != "." && !filepath.IsAbs(a.text) { // from that folder
				if slices.Contains(strings.Split(a.text, "/"), "..") {
					return false
				}
				a.text = filepath.Join(at.text, a.text)
			}
			_, in, of := strings.Cut(a.text, ":") // HEAD:.env
			if of && hiddenPath(in) || !p.file(a, true, outside) {
				return false
			}
		}
	}
	return true
}

// outsideRepo: one of the operands isn't in the repository git is run in.
func (p *plainLook) outsideRepo(at string, args []plainWordAt) bool {
	dir := absIn(at, p.cwd)
	top := realPath(dir)
	for ; !there(filepath.Join(top, ".git")); top = filepath.Dir(top) {
		if top == filepath.Dir(top) {
			return true
		}
	}
	return slices.ContainsFunc(args, func(a plainWordAt) bool {
		to := absIn(a.text, dir)
		return !strings.HasPrefix(a.text, "-") && !within(to, top) && !within(realPath(to), top)
	})
}

func (p *plainLook) build(name string, args []plainWordAt, does, flags *regexp.Regexp) bool {
	if !p.known || !within(p.cwd, p.roots[0]) { // the project itself, not another one
		return false
	}
	if does != nil {
		if len(args) == 0 || !does.MatchString(args[0].text) {
			return false
		}
		if name == "npm" && args[0].text == "run" {
			if len(args) != 2 || !npmScriptRe.MatchString(args[1].text) {
				return false
			}
		}
		args = args[1:]
	}
	for i, a := range args {
		if a.glob {
			return false
		}
		if strings.HasPrefix(a.text, "-") {
			if !flags.MatchString(a.text) || name == "xcodebuild" && i > 0 && (args[i-1].text == "-destination" || xcodeValueRe.MatchString(args[i-1].text)) { // a flag's value: what follows is no value then
				return false
			}
			continue
		}
		if name == "make" && !does.MatchString(a.text) {
			return false
		}
		if name == "xcodebuild" {
			before := ""
			if i > 0 {
				before = args[i-1].text
			}
			if before == "-destination" {
				continue
			}
			if !xcodeValueRe.MatchString(before) && !xcodeDoesRe.MatchString(a.text) { // a build setting can run anything
				return false
			}
		}
		// A folder, a package or a flag's value; what's one of the project's files reads as nothing else.
		if at := absIn(a.text, p.cwd); !within(at, p.roots[0]) {
			return false
		}
	}
	return true
}

// file is an operand: a path, or several by a pattern.
func (p *plainLook) file(w plainWordAt, prints, recursive bool) bool {
	if !w.glob {
		return p.path(w.text, prints, recursive)
	}
	if strings.ContainsAny(w.text, `[\`) || strings.Contains(w.text, "**") || strings.Contains(w.text, "..") || !filepath.IsAbs(w.text) && !p.known {
		return false
	}
	found, err := filepath.Glob(absInKept(w.text, p.cwd))
	if err != nil || len(found) > 5000 {
		return false
	}
	for _, f := range found { // a name that begins with a - would be a flag
		if strings.Contains(f, "/-") || !p.path(f, prints, recursive) {
			return false
		}
	}
	return p.path(filepath.Dir(w.text), false, false)
}

func absInKept(path, dir string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return dir + "/" + path
}

// path: it may be looked at. The links on the way to it are followed.
func (p *plainLook) path(at string, prints, recursive bool) bool {
	up := filepath.IsAbs(at) // ".." after a link leads elsewhere than it reads: only at the beginning
	for _, part := range strings.Split(at, "/") {
		if part == ".." && up {
			return false
		}
		up = up || part != ".." && part != "."
	}
	if !filepath.IsAbs(at) {
		if !p.known {
			return false
		}
		at = p.cwd + "/" + at
	}
	at = filepath.Clean(at)
	real, rest := at, ""
	for !there(real) {
		real, rest = filepath.Dir(real), "/"+filepath.Base(real)+rest
	}
	real, err := filepath.EvalSymlinks(real)
	if err != nil {
		return false
	}
	real += rest
	root := ""
	for _, r := range p.roots {
		if within(real, r) {
			root = r
			break
		}
	}
	if root == "" {
		if root = otherProject(real); root == "" {
			return false
		}
		if !slices.Contains(p.beyond, root) {
			p.beyond = append(p.beyond, root)
		}
	}
	if prints && (hiddenPath(strings.TrimPrefix(real, root)) || hiddenName(filepath.Base(at))) {
		return false
	}
	return !recursive || p.walk(real, root)
}

// walk: nothing under it is a secret by its name, or a link to elsewhere.
func (p *plainLook) walk(dir, root string) bool {
	return filepath.WalkDir(dir, func(at string, d fs.DirEntry, err error) error {
		if p.walked++; err != nil || p.walked > 20000 {
			return fs.ErrInvalid
		}
		if at != dir && (hiddenName(d.Name()) || d.IsDir() && d.Name() == ".git") { // its config may have a password in an address
			return fs.ErrInvalid
		}
		if d.Type()&fs.ModeSymlink != 0 {
			if real, err := filepath.EvalSymlinks(at); err == nil && (!within(real, root) || hiddenPath(real)) {
				return fs.ErrInvalid
			}
		}
		return nil
	}) == nil
}

// otherProject is the project the path lies in, if it's one of the user's own beside this: in the home folder, with git, in no hidden folder.
func otherProject(at string) string {
	home := realPath(homeDir)
	for d := at; within(d, home) && d != home; d = filepath.Dir(d) {
		if !there(filepath.Join(d, ".git")) {
			continue
		}
		rel, _ := filepath.Rel(home, d)
		first, _, _ := strings.Cut(rel, "/")
		if strings.HasPrefix(rel, ".") || strings.Contains(rel, "/.") || slices.Contains([]string{homeOfPrograms, "Desktop", "Documents", "Downloads", "Pictures", "Music", "Movies"}, first) ||
			within(realPath(conf().ProjectsDir), d) {
			return ""
		}
		return d
	}
	return ""
}

var (
	hiddenNameRe = regexp.MustCompile(`(?i)^\.(?:env|netrc|npmrc|pypirc|pgpass|ssh|aws|gnupg|kube|docker$|git-credentials|htpasswd|vault)|secret|credential|passw|token|apikey|api[_-]key|private|^id_(?:rsa|dsa|ecdsa|ed25519)|^(?:identity|pairing|devices|auth|service[-_]account.*)\.json$|\.(?:pem|key|p8|p12|pfx|jks|keystore|kdbx|ovpn|tfstate|tfvars|cookies?|env)$|^cookies|adminsdk|^\.mcp\.json$|^(?:local|gradle)\.properties$`)
	sampleNameRe = regexp.MustCompile(`(?i)\.(?:example|sample|template)$`)
	// The language's own files: a program about secrets, not a secret.
	sourceNameRe = regexp.MustCompile(`(?i)\.(?:go|swift|rs|c|h|cc|cpp|m|java|kt|tsx|css|html)$`)
)

func hiddenName(name string) bool {
	return hiddenNameRe.MatchString(name) && !sampleNameRe.MatchString(name) && !sourceNameRe.MatchString(name)
}

func hiddenPath(at string) bool {
	if strings.Contains(at+"/", "/.git/") || strings.HasPrefix(at, ".git/") {
		return true
	}
	return slices.ContainsFunc(strings.Split(at, "/"), hiddenName)
}
