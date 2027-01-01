package main

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestSiteServer is the program that the tests of sites start: a server on SITE_PORT, in whatever folder.
func TestSiteServer(t *testing.T) {
	port := os.Getenv("SITE_PORT")
	if port == "" {
		t.Skip("a part of the others")
	}
	http.ListenAndServe("127.0.0.1:"+port, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "hello from "+port) }))
}

func freeTestPort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func siteProgram(t *testing.T, dir string, port int, env ...string) {
	cmd := exec.Command(os.Args[0], "-test.run", "^TestSiteServer$")
	cmd.Dir, cmd.Env = dir, append(append(os.Environ(), "SITE_PORT="+strconv.Itoa(port), "LUNOKOD_CHAT="), env...)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	waitPort(t, port)
}

func waitPort(t *testing.T, port int) {
	for range 100 {
		if portAnswers(port) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("nothing on %d", port)
}

func emptySites(t *testing.T) {
	clear := func() {
		siteStore.Lock()
		siteStore.loaded, siteStore.list = false, nil
		siteStore.Unlock()
		siteSeen.Lock()
		siteSeen.at = nil
		siteSeen.Unlock()
	}
	clear()
	t.Cleanup(clear)
}

func siteChat(t *testing.T, id, project string) *Chat {
	c := newChat(ChatMeta{ID: id, Project: project})
	chatsMu.Lock()
	chats[id] = c
	chatsMu.Unlock()
	t.Cleanup(func() {
		endChat(c)
		chatsMu.Lock()
		delete(chats, id)
		chatsMu.Unlock()
	})
	return c
}

const siteA, siteB = "aaaaaaaa-0000-4000-8000-000000000001", "bbbbbbbb-0000-4000-8000-000000000002"

// Only the project's own port opens.
func TestSitePorts(t *testing.T) {
	focusSetup(t)
	emptySites(t)
	one, two := siteChat(t, siteA, "one"), siteChat(t, siteB, "two")
	outside := t.TempDir()
	byFolder, byChat, others, strange := freeTestPort(t), freeTestPort(t), freeTestPort(t), freeTestPort(t)
	siteProgram(t, one.mainDir(), byFolder)
	siteProgram(t, outside, byChat, "LUNOKOD_CHAT="+siteA)
	siteProgram(t, one.mainDir(), others, "LUNOKOD_CHAT="+siteB) // the other project's, though it works in this folder
	siteProgram(t, outside, strange)
	own, _ := net.Listen("tcp", "127.0.0.1:0") // the server's own
	defer own.Close()
	try := func(chat string, port int) string {
		conn, why := dialSite(tunOpen{Chat: chat, Port: port})
		if conn != nil {
			conn.Close()
			return "open"
		}
		return why
	}
	for _, k := range []struct {
		what, chat string
		port       int
		want       string
	}{
		{"by its folder", siteA, byFolder, "open"}, {"by its chat", siteA, byChat, "open"}, {"another's in this folder", siteA, others, "refused"},
		{"that one from its own chat", siteB, others, "open"}, {"this one's from another chat", siteB, byChat, "refused"}, {"somebody's", siteA, strange, "refused"},
		{"the server's own", siteA, own.Addr().(*net.TCPAddr).Port, "refused"}, {"nobody there", siteA, freeTestPort(t), "stopped"},
		{"no port", siteA, 0, "refused"}, {"no chat", "", byFolder, "refused"},
	} {
		if got := try(k.chat, k.port); got != k.want {
			t.Errorf("%s: %s, want %s", k.what, got, k.want)
		}
	}
	r, _ := roomOfChat(siteA)
	if s := r.state(strange); s.State != "busy" {
		t.Errorf("a strange port: %+v", s)
	}
	_ = two
}

// A port that opens between the list of listeners and the try to connect is the project's all the same (hgm-yrtrat).
func TestSiteJustOpened(t *testing.T) {
	focusSetup(t)
	emptySites(t)
	dir, outside := siteChat(t, siteA, "one").mainDir(), t.TempDir()
	r, _ := roomOfChat(siteA)
	t.Cleanup(func() { siteListeners = listenersOn })
	for _, k := range []struct{ dir, want string }{{dir, "running"}, {outside, "busy"}} {
		opened := false
		siteListeners = func(port int) ([]listener, error) {
			all, err := listenersOn(port)
			if !opened {
				opened = true
				siteProgram(t, k.dir, port)
			}
			return all, err
		}
		if s := r.state(freeTestPort(t)); s.State != k.want {
			t.Errorf("in %s: %s, want %s", k.dir, s.State, k.want)
		}
	}
}

// A site is told, started by a tap, found again, and ended when nobody looks.
func TestSiteStart(t *testing.T) {
	focusSetup(t)
	emptySites(t)
	c := siteChat(t, siteA, "one")
	port := freeTestPort(t)
	cmd := []string{"/bin/sh", "-c", fmt.Sprintf("SITE_PORT=%d '%s' -test.run '^TestSiteServer$'", port, os.Args[0])}
	if _, err := handleLocal(localRequest{Cmd: "site", Chat: siteA, Site: &siteAsk{Port: port, Cmd: cmd, Dir: t.TempDir()}}); err == nil {
		t.Error("told from outside the project")
	}
	tell := func() {
		if out, err := handleLocal(localRequest{Cmd: "site", Chat: siteA, Site: &siteAsk{Port: port, Cmd: cmd, Dir: c.mainDir()}}); err != nil || !strings.Contains(out, fmt.Sprintf("localhost:%d/", port)) {
			t.Fatal(out, err)
		}
	}
	tell()
	state := func() siteState {
		_, s := siteNow(siteA, "", strconv.Itoa(port), "", "")
		return s.(siteState)
	}
	if s := state(); s.State != "stopped" || s.Command != cmd[2] || s.Agreed {
		t.Fatalf("%+v", s)
	}
	start := func(command string) int {
		status, _ := startSite(mustJSON(map[string]any{"chat": siteA, "port": port, "command": command}))
		return status
	}
	if start("something else") != 409 {
		t.Error("started with another command than was shown")
	}
	if start(cmd[2]) != 200 {
		t.Fatal("not started")
	}
	t.Cleanup(func() {
		if s, _ := siteOf(siteA, port); s.alive() {
			endTree(s.Pid, MadeThing{})
		}
	})
	if !within5(func() bool { return state().State == "running" }) {
		s, _ := siteOf(siteA, port)
		t.Fatalf("%+v %s", state(), s.output())
	}
	if !state().Agreed {
		t.Error("the user's yes isn't kept")
	}
	siteStore.Lock() // the server is started anew
	siteStore.loaded = false
	siteStore.Unlock()
	endSites(time.Now(), func(int) bool { return false })
	if state().State != "running" {
		t.Error("it didn't outlive the server's restart")
	}
	endSites(time.Now().Add(siteIdle-time.Minute), func(int) bool { return false })
	if s, _ := siteOf(siteA, port); !s.alive() {
		t.Error("ended too early")
	}
	endSites(time.Now().Add(siteIdle+time.Minute), func(int) bool { return false })
	if s, _ := siteOf(siteA, port); s.Pid != 0 || portAnswers(port) {
		t.Error("it still runs")
	}
	tell()
	if !state().Agreed {
		t.Error("the same command told again has to be agreed to again")
	}
	cmd = []string{"/bin/sh", "-c", "echo no luck; exit 3"}
	tell()
	if state().Agreed {
		t.Error("another command goes by the old yes")
	}
	start(cmd[2])
	if !within5(func() bool { return state().State == "failed" && state().Output == "no luck" }) {
		t.Errorf("%+v", state())
	}
}

func TestSiteFiles(t *testing.T) {
	focusSetup(t)
	c := siteChat(t, siteA, "one")
	dir := c.mainDir()
	put := func(name, text string) {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
		os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644)
	}
	put("dist/index.html", "<p>built</p>")
	put("dist/assets/x.js", "x()")
	put("dist/sub/index.html", "sub")
	put("css/a.css", "a{}")
	put(".env", "KEY=1")
	put("web/.env.local", "KEY=1")
	put(".git/config", "token")
	put("secrets.json", "{}")
	out := t.TempDir()
	os.WriteFile(filepath.Join(out, "far.txt"), []byte("far"), 0o644)
	os.Symlink(out, filepath.Join(dir, "far"))
	os.Symlink(".env", filepath.Join(dir, "plain.txt"))

	status, body := siteNow(siteA, "", "", "dist/index.html", "")
	s, _ := body.(siteState)
	if status != 200 || s.State != "page" || s.Page != "dist/index.html" {
		t.Fatal(status, body)
	}
	if status, _ := siteNow(siteA, "", "", filepath.Join(out, "far.txt"), ""); status != 409 {
		t.Error("a page out of the project:", status)
	}
	h, _, _ := openPages(dir, 0, "dist/index.html")
	defer h.root.Close()
	for path, want := range map[string]string{
		"/dist/index.html": "200 <p>built</p>", "/dist/": "200 <p>built</p>", "/assets/x.js": "200 x()", "/css/a.css": "200 a{}", "/dist/assets/../../css/a.css": "200 a{}",
		"/.env": "403", "/web/.env.local": "403", "/.git/config": "403", "/secrets.json": "403", "/plain.txt": "403", "/far/far.txt": "404", "/../one/.env": "403",
		"/no.js": "404", "/dist/sub": "302", "/dist/sub/": "200 sub",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, &http.Request{Method: "GET", URL: &url.URL{Path: path}, Header: http.Header{}})
		got := strconv.Itoa(w.Code)
		if w.Code == 200 {
			got += " " + w.Body.String()
		}
		if got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/dist/assets/x.js", nil))
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Error("a script's type:", ct)
	}
}

// device is the app's side of a tunnel, on a line that can be slow.
type device struct {
	ts   *tunnels
	mu   sync.Mutex
	got  bytes.Buffer
	end  bool
	why  string
	most int  // unacknowledged at once
	acks bool // it passes on what it gets
	seen int
}

func (d *device) receive(m tunMsg) error {
	data, _ := json.Marshal(m)
	var in tunMsg
	json.Unmarshal(data, &in)
	b := in.D
	if in.Z != nil {
		b, _ = io.ReadAll(flate.NewReader(bytes.NewReader(in.Z)))
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.got.Write(b)
	d.end, d.why = d.end || in.End, d.why+in.Why
	d.seen += len(b)
	d.most = max(d.most, d.seen)
	if d.acks && len(b) > 0 {
		d.seen -= len(b)
		go d.ts.take(tunMsg{Tun: in.Tun, Got: len(b)}, nil)
	}
	return nil
}

func (d *device) text() (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.got.String(), d.end
}

func TestTunnel(t *testing.T) {
	big := make([]byte, 5<<20) // over a frame of the relay's
	rand.New(rand.NewSource(1)).Read(big)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/big":
			w.Header().Set("Content-Length", strconv.Itoa(len(big)))
			w.Write(big)
		case "/slow": // piece by piece
			for i := range 3 {
				fmt.Fprintf(w, "part %d;", i)
				w.(http.Flusher).Flush()
				time.Sleep(100 * time.Millisecond)
			}
		case "/up":
			n, _ := io.Copy(io.Discard, r.Body)
			fmt.Fprint(w, "took ", n)
		}
	}))
	t.Cleanup(srv.Close) // after the tunnels: it waits for its connections
	dial := func(tunOpen) (net.Conn, string) { c, _ := net.Dial("tcp", srv.Listener.Addr().String()); return c, "" }
	start := func(acks bool) *device {
		d := &device{acks: acks}
		d.ts = newTunnels(d.receive)
		t.Cleanup(d.ts.close)
		return d
	}
	ask := func(d *device, n int, text string) {
		d.ts.take(tunMsg{Tun: n, D: []byte(text)}, dial)
	}
	get := "GET %s HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"

	d := start(true)
	d.ts.take(tunMsg{Tun: 1, Open: &tunOpen{}}, dial)
	ask(d, 1, fmt.Sprintf(get, "/big")) // before it's open: it waits
	if !within5(func() bool { _, end := d.text(); return end }) {
		t.Fatal("the big one didn't come")
	}
	if s, _ := d.text(); !strings.HasSuffix(s, string(big[len(big)-1000:])) || len(s) < len(big) {
		t.Error("the big one is damaged:", len(s))
	}

	d = start(false) // a phone that takes nothing: the computer waits
	d.ts.take(tunMsg{Tun: 1, Open: &tunOpen{}}, dial)
	ask(d, 1, fmt.Sprintf(get, "/big"))
	time.Sleep(500 * time.Millisecond)
	d.mu.Lock()
	if d.most > tunWindow || d.most < tunWindow/2 {
		t.Error("on its way at once:", d.most)
	}
	d.mu.Unlock()

	d = start(true)
	d.ts.take(tunMsg{Tun: 7, Open: &tunOpen{}}, dial)
	ask(d, 7, fmt.Sprintf(get, "/slow"))
	if !within5(func() bool { s, end := d.text(); return strings.Contains(s, "part 0") && !end }) {
		t.Error("the first part came only with the last")
	}

	d = start(true)
	d.ts.take(tunMsg{Tun: 2, Open: &tunOpen{}}, func(tunOpen) (net.Conn, string) { return nil, "stopped" })
	if !within5(func() bool { d.mu.Lock(); defer d.mu.Unlock(); return d.end && d.why == "stopped" }) {
		t.Error("why it didn't open isn't said")
	}
	d.ts.take(tunMsg{Tun: 3, Open: &tunOpen{}}, func(tunOpen) (net.Conn, string) { time.Sleep(time.Second); return nil, "" })
	ask(d, 3, strings.Repeat("x", tunWindow+tunPiece+1)) // more than was agreed
	d.ts.mu.Lock()
	if d.ts.all[3] != nil {
		t.Error("it takes in without end")
	}
	d.ts.mu.Unlock()
}

// Packed twice, a text goes small; what's packed already doesn't grow by base64's third.
func TestTunnelPacks(t *testing.T) {
	code, _ := os.ReadFile("tunnel.go")
	noise := make([]byte, tunPiece)
	rand.New(rand.NewSource(2)).Read(noise)
	code = code[:min(len(code), tunPiece)]
	if n := len(packMessage(mustJSON(packPiece(1, code)))); n > len(code)/2 {
		t.Errorf("%d bytes of code go as %d", len(code), n)
	}
	if n := len(packMessage(mustJSON(packPiece(1, noise)))); n > len(noise)*105/100 {
		t.Errorf("%d bytes of noise go as %d (base64 %d)", len(noise), n, base64.StdEncoding.EncodedLen(len(noise)))
	}
}

func TestTrySite(t *testing.T) {
	port := freeTestPort(t)
	a := siteAsk{Port: port, Dir: t.TempDir(), Cmd: []string{"/bin/sh", "-c", fmt.Sprintf("SITE_PORT=%d '%s' -test.run '^TestSiteServer$'", port, os.Args[0])}}
	if err := trySite(a, 20*time.Second); err != nil || portAnswers(port) {
		t.Error(err, "still there:", portAnswers(port))
	}
	a.Cmd = []string{"/bin/sh", "-c", "echo broken; exit 1"}
	if err := trySite(a, 20*time.Second); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Error(err)
	}
	a.Cmd = []string{"/bin/sleep", "60"}
	if err := trySite(a, time.Second); err == nil || !strings.Contains(err.Error(), "nothing answered") {
		t.Error(err)
	}
}

func within5(ok func() bool) bool {
	for range 100 {
		if ok() {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

// Once in the instructions of every chat with a folder and in every task's rules, by a note once in chats that go on.
func TestSiteTold(t *testing.T) {
	newNewsRig(t)
	for project, want := range map[string]int{"one": 1, "topic/1a2b3c4d": 1, "": 0} {
		for _, rev := range []int{siteRev - 1, inboxRev, inboxRev - 1} {
			c := newChat(ChatMeta{Project: project, Started: true, PromptRev: rev})
			if note := c.promptNote(); strings.Count(note, sitePrompt) != want {
				t.Errorf("%q, %d: %s", project, rev, note)
			}
			if c.meta.PromptRev = promptRev; c.needsNote() {
				t.Errorf("%q: told again", project)
			}
			for engine, text := range map[string]string{"claude": c.claudeInstructions(), "codex": c.cxInstructions(), "opencode": c.ocInstructions(), "antigravity": c.agInstructions()} {
				if strings.Count(text, sitePrompt) != want {
					t.Errorf("%s, %q: there %d times", engine, project, strings.Count(text, sitePrompt))
				}
			}
		}
	}
	for name, rules := range map[string]string{"autoRules": autoRules, "readRules": readRules, "copyRules": copyRulesText} {
		if strings.Count(rules, sitePrompt) != 1 {
			t.Error(name)
		}
	}
}

// A report without the link to a site that its session has noted is sent back, once.
func TestSiteUnlinked(t *testing.T) {
	siteStore.Lock()
	was, loaded := siteStore.list, siteStore.loaded
	siteStore.list, siteStore.loaded = []*Site{{Chat: "p", Port: 5173, By: "room"}, {Chat: "p", Port: 5174, By: "other"}}, true
	if siteStore.used == nil {
		siteStore.used = map[string]time.Time{}
	}
	siteStore.Unlock()
	t.Cleanup(func() {
		siteStore.Lock()
		siteStore.list, siteStore.loaded = was, loaded
		siteStore.Unlock()
	})
	if p := unlinkedSite("room", "Made it."); p != 5173 {
		t.Fatal(p)
	}
	if p := unlinkedSite("room", "Made it."); p != 0 {
		t.Fatal("asked twice", p)
	}
	if p := unlinkedSite("other", "See [it](http://localhost:5174/)."); p != 0 {
		t.Fatal(p)
	}
}
