package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestServiceState(t *testing.T) {
	for _, c := range []struct {
		program             string
		pid                 int
		registered, answers bool
		age                 time.Duration
		want                string
	}{
		{"", 0, false, false, 0, stateNone},
		{"/x", 0, false, false, 0, stateStopped},
		{"/x", 0, true, false, 0, stateFailing},
		{"/x", 7, true, false, 5 * time.Second, stateStarting},
		{"/x", 7, true, false, time.Hour, stateSilent},
		{"/x", 7, true, true, time.Hour, stateRunning},
		{"", 0, false, true, 0, stateRunning}, // started by hand
	} {
		if got := serviceState(c.program, c.pid, c.registered, c.answers, c.age); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
	for s, want := range map[string]time.Duration{"00:07": 7 * time.Second, "02:03:04": 2*time.Hour + 3*time.Minute + 4*time.Second, "1-00:00:01": 24*time.Hour + time.Second, "": 0} {
		if got := parseAge(s); got != want {
			t.Errorf("%q: %s", s, got)
		}
	}
	if processAge(os.Getpid()) > time.Hour {
		t.Error("our own age")
	}
}

func TestWorkNames(t *testing.T) {
	got := workNames([]work{{"the user has just written", true}, {"the chat of shop", false}, {"the task Fix it", false}, {"the chat of shop, in the background: npm run dev", false}})
	if !slices.Equal(got, []string{"shop", "Fix it"}) {
		t.Fatal(got)
	}
}

// The app asks by the socket, also while the server is stopping.
func TestControlSocket(t *testing.T) {
	focusSetup(t)
	go serveLocal(socketPath())
	var s *serverNow
	for end := time.Now().Add(5 * time.Second); s == nil && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		s, _ = askStatus(time.Second)
	}
	if s == nil || s.Since == 0 || s.Working == nil {
		t.Fatalf("%+v", s)
	}
	serving.Lock()
	defer serving.Unlock()
	if s, ok := askStatus(time.Second); s == nil || !ok {
		t.Fatal("no answer during a stop")
	}
	if _, mine := controlLocal(localRequest{Cmd: "send"}); mine {
		t.Fatal("took another's")
	}
}

func TestMoveRoot(t *testing.T) {
	home := placesHome(t)
	t.Setenv("LUNOKOD_CONFIG", filepath.Join(home, "config.json"))
	os.WriteFile(configPath(), []byte(`{"projects_dir":"~/Dev","relay":"wss://x","something":[1]}`), 0o644)
	mustAdd(t, "~/work/client/api")
	os.MkdirAll(home+"/code/shop", 0o755) // the same name as in ~/Dev
	os.MkdirAll(home+"/code/fresh", 0o755)
	gone := newChat(ChatMeta{ID: "gone-1", Project: "lost"})
	plan := newChat(ChatMeta{ID: "plan-1", Started: true})
	chatsMu.Lock()
	chats["gone-1"], chats["plan-1"] = gone, plan
	chatsMu.Unlock()
	copies := copyDir(dirOf("shop"), 1)
	old := claudeProjectDir(home + "/Dev")
	os.MkdirAll(old, 0o755)
	os.WriteFile(old+"/s.jsonl", nil, 0o644)

	bads := []string{"~", "/", "~/no/such", "x", stateDir, "~/work/client/api/README.md"}
	if foldersGuarded {
		bads = append(bads, "~/Documents", "~/Documents/x")
	}
	for _, bad := range bads {
		if _, err := moveRoot(bad, false); err == nil {
			t.Errorf("%s was taken", bad)
		} else if e := err.Error(); russian(e) == e {
			t.Errorf("no Russian for %q", e)
		}
	}
	os.MkdirAll(home+"/repo/.git", 0o755)
	if _, err := moveRoot("~/repo", false); err == nil {
		t.Error("a repository was taken")
	}
	if n, err := moveRoot("~/Dev/", false); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	if len(allPlaces()) != 1 {
		t.Fatal("something changed though it was refused", allPlaces())
	}

	if n, err := moveRoot("~/code", true); err != nil || n != 2 || conf().ProjectsDir != home+"/Dev" || len(allPlaces()) != 1 {
		t.Fatal("only asked, and something changed", n, err)
	}
	n, err := moveRoot("~/code", false)
	if err != nil || n != 2 { // shop, and the chat whose folder is gone
		t.Fatal(n, err)
	}
	if conf().ProjectsDir != home+"/code" || readConfig().ProjectsDir != home+"/code" {
		t.Fatal(conf().ProjectsDir, readConfig().ProjectsDir)
	}
	var raw map[string]any
	data, _ := os.ReadFile(configPath())
	if json.Unmarshal(data, &raw); raw["relay"] != "wss://x" || raw["something"] == nil {
		t.Fatalf("the rest of the settings: %s", data)
	}
	if dirOf("shop") != home+"/Dev/shop" || copyDir(dirOf("shop"), 1) != copies || dirOf("lost") != home+"/Dev/lost" || !isConnected("shop") {
		t.Fatal("the old project isn't where it was", dirOf("shop"), copyDir(dirOf("shop"), 1), copies)
	}
	if got := projectNames(); !slices.Equal(got, []string{"api", "code-shop", "fresh", "lost", "shop"}) {
		t.Fatal(got)
	}
	if copyDir(dirOf("code-shop"), 1) == copies {
		t.Fatal("two projects' copies in one place")
	}
	if _, err := os.Stat(claudeProjectDir(home+"/code") + "/s.jsonl"); err != nil || plan.meta.MovedFrom != home+"/Dev" {
		t.Fatal("Planning didn't come along", err, plan.meta.MovedFrom)
	}
	if note := folderMovedNote(plan.meta.MovedFrom, plan.projectDir()); !strings.Contains(note, "Nothing was moved") {
		t.Fatal(note)
	}

	if _, err := moveRoot("~/Dev", false); err != nil { // and back
		t.Fatal(err)
	}
	if isConnected("shop") || !isConnected("fresh") || dirOf("fresh") != home+"/code/fresh" || plan.meta.MovedFrom != "" {
		t.Fatal("back again", allPlaces(), plan.meta.MovedFrom)
	}
	if n, err := moveRoot("~/new", false); err != nil || n != 0 || !isDir(home+"/new") {
		t.Fatal("one that's made", n, err)
	}
}

// A folder of projects inside the one before isn't a project any more, unless there's a chat about it.
func TestMoveRootInside(t *testing.T) {
	home := placesHome(t)
	t.Setenv("LUNOKOD_CONFIG", filepath.Join(home, "config.json"))
	os.MkdirAll(home+"/Dev/clients/one", 0o755)
	if _, err := moveRoot("~/Dev/clients", false); err != nil {
		t.Fatal(err)
	}
	if got := projectNames(); !slices.Equal(got, []string{"one", "shop"}) {
		t.Fatal(got)
	}
}

func TestMoveRootBusy(t *testing.T) {
	home := placesHome(t)
	t.Setenv("LUNOKOD_CONFIG", filepath.Join(home, "config.json"))
	plan := newChat(ChatMeta{ID: "plan-1"})
	plan.state.Status = "running"
	chatsMu.Lock()
	chats["plan-1"] = plan
	chatsMu.Unlock()
	if _, err := moveRoot("~/code", false); err == nil || !strings.Contains(err.Error(), planningName) {
		t.Fatal(err)
	}
}

// log_formats.txt has every text of ours that goes into the log. WRITE_LOG_FORMATS=1 writes it anew.
func TestLogFormats(t *testing.T) {
	var format func(e ast.Expr) string
	format = func(e ast.Expr) string {
		switch e := e.(type) {
		case *ast.BasicLit:
			s, _ := strconv.Unquote(e.Value)
			return s
		case *ast.BinaryExpr:
			return format(e.X) + format(e.Y)
		}
		return "%v"
	}
	files, _ := filepath.Glob("*.go")
	seen := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		tree, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == "log" && (strings.HasPrefix(sel.Sel.Name, "Print") || strings.HasPrefix(sel.Sel.Name, "Fatal")) {
				if s := format(call.Args[0]); strings.Trim(verbRE.ReplaceAllString(s, ""), " :") != "" {
					seen[strings.ReplaceAll(s, "\n", " ")] = true
				}
			}
			return true
		})
	}
	var all []string
	for s := range seen {
		all = append(all, s)
	}
	sort.Strings(all)
	want := strings.Join(all, "\n") + "\n"
	if os.Getenv("WRITE_LOG_FORMATS") != "" {
		if err := os.WriteFile("log_formats.txt", []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	} else if want != logFormats {
		t.Fatal("the log's texts have changed: WRITE_LOG_FORMATS=1 go test -run TestLogFormats, and look at what a new one shows (sharelog.go)")
	}
}

func TestShareLog(t *testing.T) {
	const at = "2026/12/25 07:00:00 "
	for in, want := range map[string]string{
		`push to iPhone Веры: "Пароль от банка 1234"`:                            `push to …: …`,
		`describe secretproject: A shop of flowers`:                              `describe …: …`,
		`api: GET /api/projects/secretproject/folder → 200 (3ms)`:                `api: GET /api/projects/…/folder → 200 (3ms)`,
		`api: GET /api/folders?path=/Users/vera/x → 200 (1.5s)`:                  `api: GET /api/folders → 200 (1.5s)`,
		`api: POST /api/chats/12ab34cd-1111-2222-3333/read → 200 (0s)`:           `api: POST /api/chats/12ab34cd/read → 200 (0s)`,
		`chat 12ab34cd: gate allowed shell curl -H token=abc x (fine)`:           `chat 12ab34cd: gate allowed … … (…)`,
		`chat 12ab34cd: claude started (pid 42) in /Users/vera/secret`:           `chat 12ab34cd: claude started (pid 42) in …`,
		`chat 12ab34cd: claude exited (exit status 1)`:                           `chat 12ab34cd: claude exited (… exit status 1)`,
		`relay: dial tcp: lookup vera.example: no such host; reconnecting in 2s`: `relay: … no such host; reconnecting in 2s`,
		`settings: open /Users/vera/s.json: permission denied`:                   `settings: … permission denied`,
		`stopped`:                 `stopped`,
		`something of vera's own`: ``,
	} {
		if got := shownLine(in); got != want {
			t.Errorf("%s\n got %q\nwant %q", in, got, want)
		}
	}
	log := at + "stopped\nvera's words\nmore of them\n" + at + "loaded 7 chats\npanic: runtime error: index out of range [3] with length 2 vera\n\ngoroutine 1 [running]:\nmain.(*Chat).put(0xc0001, {0x12, 0x5})\n\t/Users/vera/lunokod/backend/chat.go:42 +0x1d\n"
	var b bytes.Buffer
	if err := shareLog(strings.NewReader(log), &b); err != nil {
		t.Fatal(err)
	}
	want := at + "stopped\n    (2 more lines, not shown)\n" + at + "loaded 7 chats\n" + at + "panic: … index out of range\n    (1 more lines, not shown)\ngoroutine 1 [running]:\nmain.(*Chat).put\n\tchat.go:42\n"
	if b.String() != want {
		t.Fatalf("%s\nwant\n%s", b.String(), want)
	}
	if strings.Contains(b.String(), "vera") {
		t.Fatal("a name got out")
	}
}

func TestEndOfLog(t *testing.T) {
	if got := endOfLog("Lunokod\nnow\n\none\ntwo\nthree\n", 9); got != "Lunokod\nnow\n\nthree\n" {
		t.Errorf("%q", got)
	}
	if got := endOfLog("Lunokod\n\none\n", 100); got != "Lunokod\n\none\n" {
		t.Errorf("%q", got)
	}
}
