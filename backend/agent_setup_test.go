package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func setupRig(t *testing.T) (logged *tailBuffer) {
	forgetAgents(t)
	was, every, ways := homeDir, ocAskEvery, agentWays
	homeDir, ocAskEvery = t.TempDir(), 20*time.Millisecond
	agentWays = map[string]agentWay{}
	for k, w := range ways {
		agentWays[k] = w
	}
	logged = &tailBuffer{} // also written while it is read
	log.SetOutput(logged)
	t.Cleanup(func() {
		for id := range ways {
			dropSetup(id)
		}
		log.SetOutput(os.Stderr)
		homeDir, ocAskEvery, agentWays = was, every, ways
	})
	return
}

func askSetup(t *testing.T, method, path, body string) (int, string) {
	status, out := callAPI(rpcRequest{Method: method, Path: "/api/agents/" + path, Body: json.RawMessage(body)})
	return status, string(mustJSON(out))
}

func setupOf(t *testing.T, id, state string) (s agentSetup) {
	t.Helper()
	waitFor(t, id+" is "+state, func() bool {
		setupMu.Lock()
		defer setupMu.Unlock()
		if setups[id] == nil {
			return false
		}
		s = *setups[id]
		return s.State == state
	})
	return
}

func TestSetupInstall(t *testing.T) {
	setupRig(t)
	body, code := "", 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code); w.Write([]byte(body)) }))
	defer srv.Close()
	// Found only in the home folder, as after a real installation.
	w := agentWays[agentClaude]
	bin := filepath.Join(homeDir, ".local", "bin", "claude")
	w.script, w.bin = srv.URL, func() string { return bin }
	agentWays[agentClaude] = w
	was := agentChecks
	agentChecks = []agentCheck{{agentClaude, func() string { return "" }, func() (agentInfo, error) { return agentInfo{State: agentOut}, nil }}}
	defer func() { agentChecks = was }()

	for _, c := range []struct {
		name, body string
		code       int
		error      string
		detail     string
	}{
		{"it's not there", "gone", 404, errSetupNet, "404"},
		{"a page instead", "<html>not in your country</html>", 200, errSetupNet, "isn't an installer"},
		{"it fails", "#!/bin/bash\necho Setting up\nprintf '\\033[31mno room on the disk\\033[0m\\n' >&2\nexit 3\n", 200, errSetupInstall, "no room on the disk"},
		{"the network breaks", "#!/bin/bash\necho 'curl: (6) Could not resolve host: x'\nexit 6\n", 200, errSetupNet, "resolve"},
		{"it lands elsewhere", "#!/bin/bash\necho fine\n", 200, errSetupMissing, "fine"},
	} {
		body, code = c.body, c.code
		if st, out := askSetup(t, "POST", "claude/install", ""); st != 200 {
			t.Fatal(c.name, st, out)
		}
		if s := setupOf(t, agentClaude, "failed"); s.Error != c.error || !strings.Contains(s.Detail, c.detail) || strings.Contains(s.Detail, "\x1b") {
			t.Errorf("%s: %+v", c.name, s)
		}
	}
	body = "#!/bin/bash\nif [ -t 0 ] || ( : </dev/tty ) 2>/dev/null; then echo a terminal; exit 1; fi\nsleep 0.3; mkdir -p " + filepath.Dir(bin) + "; printf '#!/bin/sh\\n' > " + bin + "; chmod +x " + bin + "\n"
	askSetup(t, "POST", "claude/install", "")
	if st, _ := askSetup(t, "POST", "claude/install", ""); st != 200 {
		t.Error("pressed twice", st)
	}
	if !settingUp() {
		t.Error("a restart wouldn't wait")
	}
	setupOf(t, agentClaude, "done")
	if stateOf(agentClaude) != agentOut || settingUp() {
		t.Error("after it", stateOf(agentClaude))
	}
	if st, _ := askSetup(t, "POST", "nobody/install", ""); st != 404 {
		t.Error("an unknown agent", st)
	}
}

const codexSays = `printf 'Follow these steps\n1. Open this link\n   \033[94mhttps://auth.openai.com/codex/device\033[0m\n\n2. Enter this one-time code \033[90m(expires in 15 minutes)\033[0m\n   \033[94mABCD-12345\033[0m\n'
`

func TestSetupSignInCodex(t *testing.T) {
	logged := setupRig(t)
	was := agentChecks
	state := agentReady
	agentChecks = []agentCheck{{agentClaude, claudeBin, checkClaude}, {engineCodex, codexBin, func() (agentInfo, error) { cxNoLogin.Store(false); return agentInfo{State: state}, nil }}}
	defer func() { agentChecks = was }()
	at := t.TempDir()
	standIn(t, "codex", codexSays+`while [ ! -f `+at+`/go ]; do sleep 0.05; done; exit $(cat `+at+`/go)`)
	for _, c := range []struct{ exit, state, want, error string }{
		{"0", agentReady, "done", ""},
		{"0", agentOut, "failed", errSetupStill},
		{"1", agentOut, "failed", errSetupSignIn},
	} {
		os.Remove(at + "/go")
		state = c.state
		if st, out := askSetup(t, "POST", "codex/signin", `{}`); st != 200 {
			t.Fatal(st, out)
		}
		s := setupOf(t, engineCodex, "open")
		if s.URL != "https://auth.openai.com/codex/device" || s.Code != "ABCD-12345" || s.Until == 0 || s.Browser {
			t.Errorf("the person's turn: %+v", s)
		}
		os.WriteFile(at+"/go", []byte(c.exit), 0o600)
		s = setupOf(t, engineCodex, c.want)
		if s.URL+s.Code != "" || s.Error != c.error || strings.Contains(s.Detail, "ABCD") {
			t.Errorf("%+v: %+v", c, s)
		}
	}
	// Given up halfway: the program ends, and nothing is left to show.
	os.Remove(at + "/go")
	askSetup(t, "POST", "codex/signin", `{}`)
	setupOf(t, engineCodex, "open")
	askSetup(t, "DELETE", "codex/setup", "")
	if _, out := askSetup(t, "GET", "setup", ""); !strings.Contains(out, `"setups":[]`) || !strings.Contains(out, `"claude":"here"`) {
		t.Error(out)
	}
	if strings.Contains(logged.String(), "ABCD") || strings.Contains(logged.String(), "auth.openai") {
		t.Error("the code is in the log")
	}
}

// Claude's code isn't carried by us: only the browser of its own computer will do.
func TestSetupSignInHere(t *testing.T) {
	setupRig(t)
	standIn(t, "claude", `if [ "$2" = status ]; then echo '{"loggedIn": true, "authMethod": "api_key"}'; exit; fi
echo 'https://claude.ai/oauth/authorize?state=secret'; sleep 0.2`)
	if st, _ := askSetup(t, "POST", "claude/signin", `{"here": false}`); st != 409 {
		t.Error("from a phone", st)
	}
	st, out := askSetup(t, "POST", "claude/signin", `{"here": true}`)
	if computerKind != "mac" {
		if st != 409 {
			t.Error("without a browser", st)
		}
		return
	}
	if st != 200 {
		t.Fatal(st, out)
	}
	if s := setupOf(t, agentClaude, "open"); !s.Browser || s.URL != "" {
		t.Errorf("%+v", s)
	}
	setupOf(t, agentClaude, "done")
	if stateOf(agentClaude) != agentReady {
		t.Error(stateOf(agentClaude))
	}
}

func TestSetupSignInOpenCode(t *testing.T) {
	setupRig(t)
	standIn(t, "opencode", "exit 1")
	var status atomic.Value
	var dropped atomic.Bool
	status.Store("pending")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "DELETE":
			dropped.Store(true)
			w.WriteHeader(204)
		case r.Method == "POST":
			w.Write([]byte(`{"data":{"attemptID":"con_1","url":"https://opencode.ai/console/device?user_code=QHWB-QNJF","instructions":"Enter code: QHWB-QNJF","mode":"auto","time":{"created":1,"expires":1798186731541}}}`))
		default:
			w.Write([]byte(`{"data":{"status":"` + status.Load().(string) + `","message":"denied","time":{"created":1,"expires":2}}}`))
		}
	}))
	defer srv.Close()
	ocMu.Lock()
	was := ocSrv
	ocSrv = &ocServer{base: srv.URL}
	ocMu.Unlock()
	checks := agentChecks
	agentChecks = []agentCheck{{engineOpenCode, func() string { return "" }, func() (agentInfo, error) { return agentInfo{State: agentNoPlan}, nil }}}
	defer func() {
		ocMu.Lock()
		ocSrv = was
		ocMu.Unlock()
		agentChecks = checks
	}()
	for _, c := range []struct{ status, want, error string }{{"complete", "done", ""}, {"failed", "failed", errSetupSignIn}, {"expired", "failed", errSetupLate}} {
		status.Store("pending")
		askSetup(t, "POST", "opencode/signin", `{}`)
		if s := setupOf(t, engineOpenCode, "open"); s.Code != "QHWB-QNJF" || s.Until != 1798186731541 || !strings.HasPrefix(s.URL, "https://opencode.ai/") {
			t.Errorf("%+v", s)
		}
		status.Store(c.status)
		if s := setupOf(t, engineOpenCode, c.want); s.Error != c.error {
			t.Errorf("%+v: %+v", c, s)
		}
	}
	if stateOf(engineOpenCode) != agentNoPlan {
		t.Error("without the subscription", stateOf(engineOpenCode))
	}
	status.Store("pending")
	askSetup(t, "POST", "opencode/signin", `{}`)
	setupOf(t, engineOpenCode, "open")
	askSetup(t, "DELETE", "opencode/setup", "")
	waitFor(t, "OpenCode is told", func() bool { return dropped.Load() })
}

// Claude's login ends in the middle of a task: said at once, the next task isn't thrown after it, and a sign-in has it go on.
func TestClaudeSignedOutInTask(t *testing.T) {
	r := newAutoRig(t)
	t.Cleanup(func() { claudeNoLogin.Store(false) })
	r.add("A", "B")
	r.want("A|A,B|true")
	r.lineIn(r.at(), `{"type":"result","subtype":"success","is_error":true,"result":"Login expired · Please run /login"}`)
	waitFor(t, "the task waits for the person", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		a, b := r.c.todos[r.c.todoAt("A")], r.c.todos[r.c.todoAt("B")]
		return a.Failed && a.Skipped == claudeTaskSignedOut && !b.Running && !b.Failed
	})
	// Signed in, in a terminal: the next check finds it.
	was := agentChecks
	agentChecks = []agentCheck{{agentClaude, func() string { return "" }, func() (agentInfo, error) { claudeNoLogin.Store(false); return agentInfo{State: agentReady}, nil }}}
	defer func() { agentChecks = was }()
	setAgent(agentInfo{ID: agentClaude, State: agentReady})
	checkAnew(agentClaude)
	waitFor(t, "a task goes on", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		a, b := r.c.todos[r.c.todoAt("A")], r.c.todos[r.c.todoAt("B")]
		return !a.Failed && (a.Running || b.Running)
	})
}

// The login ends in a chat: Claude's own words don't stand there as an answer, and after a sign-in the message is sent again, or
// it's told to go on if it had begun.
func TestChatGoesOnSignedIn(t *testing.T) {
	r := newAutoRig(t)
	t.Cleanup(func() { claudeNoLogin.Store(false) })
	signedOut := `{"type":"result","subtype":"success","is_error":true,"result":"Login expired · Please run /login"}`
	says := func(s string) {
		r.lineIn(r.c, `{"type":"assistant","message":{"id":"m-`+s[:5]+`","content":[{"type":"text","text":"`+s+`"}]}}`)
	}
	last := func(kind string) string {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		for i := len(r.c.items) - 1; i >= 0; i-- {
			if it := r.c.items[i]; it.Kind == kind {
				return it.Text + it.Error
			}
		}
		return ""
	}
	r.sayTo(r.c, "one", "a")
	says("Login expired · Please run /login")
	r.lineIn(r.c, signedOut)
	if last("text") != "" || last("turn") != claudeSignedOut {
		t.Fatalf("%q %q", last("text"), last("turn"))
	}
	if st := r.call("POST", "goon", nil); st != 200 {
		t.Fatal(st)
	}
	waitFor(t, "the message is sent again", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.c.busy() })
	if got := users(r.c); !strings.HasPrefix(got, "one:") || strings.Contains(got, "|") {
		t.Error("the message: ", got)
	}
	says("Half of it is done")
	r.lineIn(r.c, signedOut)
	r.call("POST", "goon", nil)
	waitFor(t, "it's told to go on", func() bool { return strings.Contains(users(r.c), "|Go on.:") })
	if it := lastOf(r.c, "user"); it.From != fromSignIn {
		t.Error(it.From)
	}
	r.lineIn(r.c, turnDone)
	was := users(r.c)
	r.call("POST", "goon", nil) // nothing broke off
	time.Sleep(100 * time.Millisecond)
	if users(r.c) != was {
		t.Error("asked for nothing: ", users(r.c))
	}
}

// The real installers and the real beginnings of a sign-in, in a home folder of its own; nobody is signed in, and no browser opens (on
// the Mac: put it under sandbox-exec too). HOME=<an empty folder> LUNOKOD_SETUP_LIVE=all PATH=/usr/bin:/bin:/usr/sbin:/sbin <the test's binary> -test.v -test.run TestSetupLive
func TestSetupLive(t *testing.T) {
	if os.Getenv("LUNOKOD_SETUP_LIVE") == "" {
		t.Skip("LUNOKOD_SETUP_LIVE=all (or one of them, by its id) installs the agents into HOME, which has to be an empty folder")
	}
	if l, _ := os.ReadDir(homeDir); len(l) > 0 {
		t.Fatal("HOME isn't empty: ", homeDir)
	}
	forgetAgents(t)
	for _, c := range agentChecks {
		if one := os.Getenv("LUNOKOD_SETUP_LIVE"); one != "all" && one != c.id {
			continue
		}
		for _, kind := range []string{"install", "signin"} {
			if kind == "signin" && agentWays[c.id].signIn != signInApp {
				continue
			}
			from := time.Now()
			if st, out := askSetup(t, "POST", c.id+"/"+kind, "{}"); st != 200 {
				t.Error(c.id, kind, st, out)
				continue
			}
			for {
				time.Sleep(200 * time.Millisecond)
				setupMu.Lock()
				s := *setups[c.id]
				setupMu.Unlock()
				if s.State != "working" {
					t.Logf("%s %s: %s %s %q in %s, link %v, code %v; now %s", c.id, kind, s.State, s.Error, s.Detail, time.Since(from).Round(time.Second), s.URL != "", s.Code != "", stateOf(c.id))
					if s.State == "failed" || kind == "signin" && (s.URL == "" || s.Code == "") {
						t.Error(c.id, kind)
					}
					break
				}
			}
			dropSetup(c.id)
		}
	}
	time.Sleep(2 * time.Second)
}
