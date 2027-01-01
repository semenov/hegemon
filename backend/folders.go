package main

// macOS asks the user before a program opens Documents, Photos and the like, and what Claude runs
// counts as lunokod: a `find ~` put three questions on the Mac's screen and stood there until they were
// answered (the user, Dec 24: "it drives me mad"). Every agent is told to keep out (foldersPrompt);
// a search of the whole home folder is also stopped before it runs, by a hook Claude Code calls
// (`lunokod guard`; Codex and Antigravity call it too, agHome), and for OpenCode's chats by ocPermission. Only that: a folder named outright
// goes ahead, since the user may have asked for a file in Downloads. When in doubt, it goes ahead.

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

func searchRefusal(what string) string {
	return "Not run: `" + clip(what, 200) + inProjects(searchRefused)
}

// testCommand is a built lunokod for a live test (TestParity).
var testCommand string

// selfCommand is our own program, for the hooks; empty in tests, whose binary would run the tests again.
func selfCommand() string {
	if exe, err := os.Executable(); err == nil && !strings.HasSuffix(exe, ".test") {
		return exe
	}
	return testCommand
}

// claudeSettings is what our Claudes get on top of the user's settings: the language and the hook.
// task: in one's conversation the hook also looks after the steps the user has to allow (permits_agents.go), another brings the
// rules back after a compact, and what it carries along is kept small (room_context.go).
func claudeSettings(language string, task bool) string {
	s := map[string]any{}
	if language != "" {
		s["language"] = language
	}
	if hook := guardHooks("Bash|Grep|Glob"); hook != nil {
		s["hooks"] = hook
	}
	if exe := selfCommand(); task && exe != "" {
		on := func(matcher string) []any {
			return []any{map[string]any{"matcher": matcher, "hooks": []any{map[string]any{"type": "command", "timeout": 10,
				"command": "'" + strings.ReplaceAll(exe, "'", `'\''`) + "' guard --ask"}}}}
		}
		s["hooks"] = map[string]any{"PreToolUse": on("Bash|Grep|Glob|Edit|Write|NotebookEdit|WebFetch|mcp__.*"), "PermissionDenied": on("*"),
			"SessionStart": remindHooks(func(args string) map[string]any {
				return map[string]any{"type": "command", "timeout": 10, "command": "'" + strings.ReplaceAll(exe, "'", `'\''`) + "' " + args}
			})}
	}
	if task {
		roomSettings(s)
	}
	if len(s) == 0 {
		return ""
	}
	data, _ := json.Marshal(s)
	return string(data)
}

// guardHooks has `lunokod guard` called before those tools; Antigravity's hooks have the same shape. nil in tests, and where
// no folders are guarded.
func guardHooks(matcher string) map[string]any {
	exe := selfCommand()
	if exe == "" || !foldersGuarded {
		return nil
	}
	return map[string]any{"PreToolUse": []any{map[string]any{
		"matcher": matcher,
		"hooks": []any{map[string]any{"type": "command", "timeout": 10,
			"command": "'" + strings.ReplaceAll(exe, "'", `'\''`) + "' guard"}},
	}}}
}

// guardHook answers the PreToolUse hook of Claude Code and Codex, and Antigravity's: a refusal with the reason, or
// nothing. Nothing leaves the decision where it was: Antigravity's own review still looks at the command.
func guardHook(in io.Reader, out io.Writer) {
	var d struct {
		Tool  string `json:"tool_name"`
		Cwd   string `json:"cwd"`
		Input struct {
			Command string `json:"command"`
			Path    string `json:"path"`
			Pattern string `json:"pattern"`
		} `json:"tool_input"`
		Call struct { // Antigravity's
			Name string `json:"name"`
			Args struct {
				Command string `json:"CommandLine"`
			} `json:"args"`
		} `json:"toolCall"`
	}
	if !foldersGuarded || json.NewDecoder(in).Decode(&d) != nil {
		return
	}
	if d.Call.Name == "run_command" {
		if what := homeSearch(d.Call.Args.Command, d.Cwd); what != "" {
			json.NewEncoder(out).Encode(map[string]any{"decision": "deny", "reason": searchRefusal(what)})
		}
		return
	}
	what := ""
	switch d.Tool {
	case "Bash":
		what = homeSearch(d.Input.Command, d.Cwd)
	case "Grep", "Glob":
		path := d.Input.Path
		if d.Tool == "Glob" && (strings.HasPrefix(d.Input.Pattern, "/") || strings.HasPrefix(d.Input.Pattern, "~")) {
			path, _, _ = strings.Cut(d.Input.Pattern, "*") // the folder before the first star
			path = path[:strings.LastIndex(path, "/")+1]
		}
		if path == "~" || strings.HasPrefix(path, "~/") {
			path = homeDir + path[1:]
		}
		if wholeHome(path, d.Cwd) {
			what = d.Tool + " " + d.Input.Pattern + " in " + absIn(path, d.Cwd)
		}
	}
	if what == "" {
		return
	}
	json.NewEncoder(out).Encode(map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": searchRefusal(what)}})
}

func absIn(path, dir string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return filepath.Clean(path)
}

// wholeHome: the path is the home folder, one above it, or all that's in it ("~/*").
func wholeHome(path, dir string) bool {
	p := absIn(strings.TrimSuffix(path, "/*"), dir)
	return p == homeDir || p == "/" || strings.HasPrefix(homeDir, p+"/")
}

// homeSearch finds a command that walks the whole home folder, "" if there's none.
func homeSearch(command, dir string) string {
	if !foldersGuarded {
		return ""
	}
	for _, c := range shellCommands(command) {
		w := c.words
		for len(w) > 0 && (skipWord[w[0]] || assignRe.MatchString(w[0])) {
			wrapped := w[0] == "timeout" || w[0] == "nice" || w[0] == "sudo" || w[0] == "env"
			for w = w[1:]; wrapped && len(w) > 0 && (strings.HasPrefix(w[0], "-") || durationRe.MatchString(w[0])); {
				w = w[1:]
			}
		}
		if len(w) == 0 {
			continue
		}
		name, args := filepath.Base(w[0]), w[1:]
		switch name {
		case "cd", "pushd":
			if len(args) == 0 {
				dir = homeDir
			} else if args[0] != "-" {
				dir = absIn(args[0], dir)
			}
			continue
		case nowWord, oldWord: // what it starts: lunokod use … -- <command>
			if i := slices.Index(args, "--"); i >= 0 && i+1 < len(args) {
				inner := shellLine(args[i+1:])
				if i+2 == len(args) {
					inner = args[i+1]
				}
				if what := homeSearch(inner, dir); what != "" {
					return what
				}
			}
			continue
		case "sh", "bash", "zsh":
			for i, a := range args {
				if strings.HasPrefix(a, "-") && strings.HasSuffix(a, "c") && i+1 < len(args) {
					if what := homeSearch(args[i+1], dir); what != "" {
						return what
					}
					break
				}
			}
			continue
		}
		paths, walks := searched(name, args)
		if !walks {
			continue
		}
		if len(paths) == 0 && !c.piped { // here
			paths = []string{"."}
		}
		for _, p := range paths {
			if wholeHome(p, dir) {
				return strings.Join(w, " ")
			}
		}
	}
	return ""
}

var (
	skipWord = map[string]bool{"sudo": true, "env": true, "time": true, "timeout": true, "nice": true, "nohup": true, "command": true,
		"builtin": true, "exec": true, "do": true, "then": true, "else": true, "elif": true, "if": true, "while": true, "until": true, "!": true, "{": true}
	assignRe    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	durationRe  = regexp.MustCompile(`^[0-9.]+[smhd]?$`)
	shallowRe   = regexp.MustCompile(`(^| )(-maxdepth |--max-depth[ =]|--maxdepth[ =]|-d ?|-L ?)[01]( |$)`)
	recursiveRe = regexp.MustCompile(`^(-[A-Za-z]*[rR][A-Za-z]*|--(dereference-)?recursive)$`)
)

// searched is the folders a command walks through, and whether it walks at all. One level deep
// only lists names, which macOS doesn't ask about.
func searched(name string, args []string) (paths []string, walks bool) {
	pattern := false // the first operand is what to look for
	switch name {
	case "find", "bfs", "gfind":
		for i, a := range args {
			if strings.HasPrefix(a, "-") && len(a) == 2 && i == len(paths) && strings.Contains("HLPExXsdS", a[1:]) {
				args = append(append([]string{}, args[:i]...), args[i+1:]...)
				return searched(name, args)
			}
			if strings.HasPrefix(a, "-") || a == "(" || a == "!" {
				break
			}
			paths = append(paths, a)
		}
		return paths, !shallowRe.MatchString(strings.Join(args, " "))
	case "rg", "fd", "ag":
		pattern = true
	case "grep", "egrep", "fgrep", "ggrep", "ls":
		for _, a := range args {
			if a == "--" {
				break
			}
			// ls -r only turns the order around
			walks = walks || recursiveRe.MatchString(a) && (name != "ls" || strings.Contains(a, "R") || a == "--recursive")
		}
		if !walks {
			return nil, false
		}
		pattern = name != "ls"
	case "du", "tree":
	default:
		return nil, false
	}
	if name != "du" && shallowRe.MatchString(strings.Join(args, " ")) {
		return nil, false
	}
	for _, a := range args {
		switch {
		case a == "-e" || a == "-f" || a == "--files" || strings.HasPrefix(a, "--regexp") || strings.HasPrefix(a, "--file="):
			pattern = false
		case strings.HasPrefix(a, "-"):
		case pattern:
			pattern = false
		default:
			paths = append(paths, a)
		}
	}
	return paths, true
}

type shellCommand struct {
	words []string
	piped bool // reads another's output
	// for the command's name in the app (command_title.go)
	inner   bool   // in a $(...) or `...` of another
	heredoc string // the here-document it reads
	target  string // the file its output goes to
	doc     int    // which here-document, from 1
}

// shellCommands splits a shell script into its simple commands, enough for homeSearch and commandTitle: quotes, $(...) and
// `...` (theirs come first), ~ and $HOME, here-documents and comments left out. What's quoted for
// another machine (ssh host 'find /') stays one word of ssh's.
func shellCommands(s string) (out []shellCommand) {
	var words []string
	var word strings.Builder
	var docs []string // here-documents that begin after this line
	var bodies []string
	target, doc := "", 0
	inWord, piped := false, false
	endWord := func() {
		if inWord {
			words = append(words, word.String())
		}
		word.Reset()
		inWord = false
	}
	endCommand := func(pipe bool) {
		endWord()
		if len(words) > 0 || target != "" {
			out = append(out, shellCommand{words: words, piped: piped, target: target, doc: doc})
		}
		words, piped, target, doc = nil, pipe, "", 0
	}
	inner := func(s string) {
		for _, c := range shellCommands(s) {
			c.inner, c.doc = true, 0
			out = append(out, c)
		}
	}
	defer func() {
		for i, c := range out {
			if c.doc > 0 && c.doc <= len(bodies) {
				out[i].heredoc = bodies[c.doc-1]
			}
		}
	}()
	// expand handles $ and ` at i, in and out of double quotes; returns where it ends.
	expand := func(i int) int {
		inWord = true
		rest := s[i:]
		for _, v := range []string{"${HOME}", "$HOME"} {
			if strings.HasPrefix(rest, v) {
				word.WriteString(homeDir)
				return i + len(v)
			}
		}
		if rest[0] == '`' {
			if end := strings.IndexByte(rest[1:], '`'); end >= 0 {
				inner(rest[1 : 1+end])
				word.WriteString("$()")
				return i + end + 2
			}
		} else if strings.HasPrefix(rest, "$(") {
			end := closing(rest)
			inner(rest[2:end])
			word.WriteString("$()")
			return min(i+end+1, len(s))
		}
		word.WriteByte(rest[0])
		return i + 1
	}
	for i := 0; i < len(s); {
		switch ch := s[i]; {
		case ch == '\\' && i+1 < len(s):
			if s[i+1] != '\n' {
				inWord = true
				word.WriteByte(s[i+1])
			}
			i += 2
		case ch == '\'':
			inWord = true
			end := strings.IndexByte(s[i+1:], '\'')
			if end < 0 {
				return out
			}
			word.WriteString(s[i+1 : i+1+end])
			i += end + 2
		case ch == '"':
			inWord = true
			for i++; i < len(s) && s[i] != '"'; {
				switch {
				case s[i] == '\\' && i+1 < len(s):
					word.WriteByte(s[i+1])
					i += 2
				case s[i] == '$' || s[i] == '`':
					i = expand(i)
				default:
					word.WriteByte(s[i])
					i++
				}
			}
			i++
		case ch == '$' || ch == '`':
			i = expand(i)
		case ch == '~' && !inWord && (i+1 == len(s) || strings.IndexByte("/ \t\n;&|)", s[i+1]) >= 0):
			inWord = true
			word.WriteString(homeDir)
			i++
		case ch == '#' && !inWord:
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case strings.HasPrefix(s[i:], "<<<"):
			endWord()
			i += 3
		case strings.HasPrefix(s[i:], "<<"):
			endWord()
			for i += 2; i < len(s) && strings.IndexByte("- \t", s[i]) >= 0; i++ {
			}
			start := i
			for i < len(s) && strings.IndexByte(" \t\n;&|<>)", s[i]) < 0 {
				i++
			}
			docs = append(docs, strings.Trim(s[start:i], `'"\`))
			doc = len(bodies) + len(docs)
		case ch == '>' || ch == '<': // where the output goes is no operand
			into := ch == '>'
			if inWord && durationRe.MatchString(word.String()) { // 2>
				into = into && word.String() == "1"
				word.Reset()
				inWord = false
			}
			endWord()
			into = into && !strings.HasPrefix(s[i:], ">&")
			for i++; i < len(s) && strings.IndexByte(">&| \t", s[i]) >= 0; i++ {
			}
			if i < len(s) && s[i] == '(' { // <(...)
				continue
			}
			start := i
			for i < len(s) && strings.IndexByte(" \t\n;&|<>)", s[i]) < 0 {
				i++
			}
			if into {
				target = strings.Trim(s[start:i], `'"`)
			}
		case ch == '\n':
			endCommand(false)
			i++
			for _, end := range docs {
				start, stop := i, len(s)
				for i < len(s) {
					line, _, _ := strings.Cut(s[i:], "\n")
					stop = i
					i = min(i+len(line)+1, len(s))
					if strings.TrimLeft(line, "\t") == end {
						break
					}
					stop = i
				}
				bodies = append(bodies, s[start:max(start, stop)])
			}
			docs = nil
		case ch == '|':
			pipe := !strings.HasPrefix(s[i:], "||")
			endCommand(pipe)
			i++
			if !pipe || i < len(s) && s[i] == '&' {
				i++
			}
		case inWord && strings.HasPrefix(s[i:], "()"): // name() {
			endWord()
			words = append(words, "()")
			endCommand(false)
			i += 2
		case ch == ';' || ch == '&' || ch == '(' || ch == ')':
			endCommand(false)
			i++
		case ch == ' ' || ch == '\t' || ch == '\r':
			endWord()
			i++
		default:
			inWord = true
			word.WriteByte(ch)
			i++
		}
	}
	endCommand(false)
	return out
}

// closing is where the $( that s begins with ends.
func closing(s string) int {
	depth := 0
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '\'':
			if end := strings.IndexByte(s[i+1:], '\''); end >= 0 {
				i += end + 1
			}
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(s)
}
