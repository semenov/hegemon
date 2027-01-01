package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// A browser as web/door.js is one: its key, and what it says at the door.
type testBrowser struct {
	key  *ecdsa.PrivateKey
	conn *websocket.Conn
	n    int64
}

func webRig(t *testing.T) *webDoor {
	t.Helper()
	forget := func() { os.Remove(webPath()) } // the state folder is one for all tests
	forget()
	t.Cleanup(forget)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	d := newWebDoor(l.Addr().(*net.TCPAddr).Port)
	d.wait = 300 * time.Millisecond
	go d.srv.Serve(l)
	t.Cleanup(func() { d.srv.Close() })
	return d
}

func newBrowser(t *testing.T) *testBrowser {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &testBrowser{key: k}
}

func (b *testBrowser) read(t *testing.T) (m map[string]any) {
	t.Helper()
	ctx, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	_, msg, err := b.conn.Read(ctx)
	if err != nil {
		return map[string]any{"t": "gone"}
	}
	json.Unmarshal(msg, &m)
	return m
}

// come opens the door and says who it is, signing for `origin`; what it hears then.
func (b *testBrowser) come(t *testing.T, d *webDoor, ticket, origin string) map[string]any {
	t.Helper()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(d.origin, "http")+"/door", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {d.origin}, "User-Agent": {"Mozilla/5.0 Chrome/140.0 Safari/537.36"}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	conn.SetReadLimit(16 << 20)
	b.conn = conn
	nonce, _ := hex.DecodeString(b.read(t)["nonce"].(string))
	sum := sha256.Sum256(webWords(nonce, origin))
	r, s, _ := ecdsa.Sign(rand.Reader, b.key, sum[:])
	sign := make([]byte, 64)
	r.FillBytes(sign[:32])
	s.FillBytes(sign[32:])
	pub, _ := b.key.PublicKey.Bytes()
	conn.Write(context.Background(), websocket.MessageText, mustJSON(webSays{T: "me", Key: pub, Sign: sign, Ticket: ticket}))
	return b.read(t)
}

func (b *testBrowser) call(t *testing.T, method, path string, body any) map[string]any {
	t.Helper()
	b.n++
	b.conn.Write(context.Background(), websocket.MessageText, mustJSON(map[string]any{"id": b.n, "method": method, "path": path, "body": body}))
	for {
		m := b.read(t)
		if m["t"] == "gone" || m["id"] == float64(b.n) {
			return m
		}
	}
}

// Who a page in the same browser, a name led here or a program may be: turned away before a word.
func TestWebStrangers(t *testing.T) {
	d := webRig(t)
	ask := func(method, path string, h map[string]string) *http.Response {
		t.Helper()
		req, _ := http.NewRequest(method, d.origin+path, nil)
		for k, v := range h {
			if k == "Host" {
				req.Host = v
			} else {
				req.Header.Set(k, v)
			}
		}
		c := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	own := strings.TrimPrefix(d.origin, "http://")
	_, port, _ := net.SplitHostPort(own)
	page := ask("GET", "/", nil)
	if page.StatusCode != 200 || !strings.Contains(page.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'") || page.Header.Get("Access-Control-Allow-Origin") != "" || page.Header.Get("Set-Cookie") != "" {
		t.Fatal(page.StatusCode, page.Header)
	}
	for path, kind := range map[string]string{"/": "text/html", "/app.js": "text/javascript", "/index.css": "text/css", "/icon.svg": "image/svg+xml", "/words/de.json": "application/json"} {
		if r := ask("GET", path, nil); r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), kind) {
			t.Errorf("%s: %d %q", path, r.StatusCode, r.Header.Get("Content-Type"))
		}
	}
	for _, host := range []string{"evil.example", "evil.example:" + port, "127.0.0.1", "127.0.0.1:1", "localhost.evil.example:" + port, "[::1]:" + port, "0.0.0.0:" + port, "192.168.1.5:" + port} {
		for _, path := range []string{"/", "/door", "/words/ru.json"} {
			if r := ask("GET", path, map[string]string{"Host": host, "Origin": "http://" + host}); r.StatusCode != 421 {
				t.Errorf("%s%s: %d", host, path, r.StatusCode)
			}
		}
	}
	if r := ask("GET", "/", map[string]string{"Host": "localhost:" + port}); r.StatusCode != 307 || r.Header.Get("Location") != d.origin+"/" {
		t.Error("localhost:", r.StatusCode, r.Header)
	}
	if r := ask("GET", "/door", map[string]string{"Host": "localhost:" + port, "Origin": "http://localhost:" + port}); r.StatusCode != 421 {
		t.Error("the door by localhost:", r.StatusCode)
	}
	ws := map[string]string{"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ=="}
	for _, origin := range []string{"", "null", "https://evil.example", "http://127.0.0.1:3000", "http://localhost:" + port, "https://" + own, d.origin + ".evil.example"} {
		h := map[string]string{"Origin": origin}
		for k, v := range ws {
			h[k] = v
		}
		if r := ask("GET", "/door", h); r.StatusCode != 403 {
			t.Errorf("origin %q: %d", origin, r.StatusCode)
		}
	}
	if r := ask("POST", "/", nil); r.StatusCode != 405 {
		t.Error("POST:", r.StatusCode)
	}
	if r := ask("GET", "/../web.go", nil); r.StatusCode == 200 {
		t.Error("a file that isn't the page's")
	}
}

func TestWebLogin(t *testing.T) {
	d := webRig(t)
	b := newBrowser(t)
	if m := b.come(t, d, "", d.origin); m["why"] != "unknown" {
		t.Fatal("a stranger's key:", m)
	}
	if m := b.come(t, d, "0123", d.origin); m["why"] != "ticket" {
		t.Fatal("a guessed ticket:", m)
	}
	word, err := newWebTicket()
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(webPath()); strings.Contains(string(data), word) {
		t.Fatal("the ticket itself is in the file")
	}
	if m := b.come(t, d, word, "http://127.0.0.1:3000"); m["why"] != "unknown" {
		t.Fatal("signed for another address:", m)
	}
	if m := b.come(t, d, word, d.origin); m["t"] != "welcome" || m["run"] != serverRun || m["page"] != d.page {
		t.Fatal(m)
	}
	if m := newBrowser(t).come(t, d, word, d.origin); m["why"] != "ticket" {
		t.Fatal("a ticket twice:", m)
	}
	if m := b.come(t, d, "", d.origin); m["t"] != "welcome" {
		t.Fatal("it's on the list:", m)
	}
	if m := b.call(t, "GET", "/api/projects", nil); m["status"] != float64(200) {
		t.Fatal(m)
	}
	if m := b.call(t, "SUB", "/chats", map[string]any{"changes": true}); m["status"] != float64(200) {
		t.Fatal(m)
	}
	if m := b.read(t); m["t"] != "list" {
		t.Fatal(m)
	}
	if m := b.call(t, "SUB", "/notes", map[string]any{"after": 0, "lang": "ru"}); m["status"] != float64(200) {
		t.Fatal(m)
	}
	if m := b.read(t); m["t"] != "notes" {
		t.Fatal(m)
	}
	for _, c := range [][2]string{{"POST", "/api/pairing"}, {"DELETE", "/api/devices/x"}, {"GET", "/api/account"}, {"POST", "/api/account"}, {"PATCH", "/api/devices/x"}, {"POST", "/api/agents/codex/install"},
		{"DELETE", "/api/chats/x"}, {"GET", "/api/projects/x/raw?path=a"}, {"GET", "/api/log"}, {"POST", "/api/push"}, {"GET", "/api/tasks/x/history"}, {"SUB", "/other"},
		{"GET", "/projects"}, {"GET", "//evil/api/projects"}, {"GET", "/api/chats/x/folder"}, {"GET", "/api/tasks/x/other"}, {"POST", "/api/projects/x/describe"}, {"GET", "/api/projects/"}, {"GET", "/api/chats/a%2Ffolder"},
		// Files are only looked at, and those with keys aren't
		{"GET", "/api/projects/x/file?path=.env&open=1"}, {"GET", "/api/projects/x/file?path=.env&%6fpen="}, {"GET", "/api/chats/x/taskfile?todo=t&path=.env&open=1"}, {"POST", "/api/projects/x/file"}, {"GET", "/api/folders?open=1"}, {"DELETE", "/api/topics/x"}, {"GET", "/api/topics/x"}, {"GET", "/api/chats/x/takeback"}, {"POST", "/api/chats/x/search"}, {"GET", "/api/search?q=a"}, {"POST", "/api/chats/x/undo"}, {"GET", "/api/chats/x/undotodo"}} {
		if m := b.call(t, c[0], c[1], nil); m["status"] != float64(403) {
			t.Errorf("%s %s: %v", c[0], c[1], m)
		}
	}

	for _, c := range []string{"/api/projects/x/files?path=", "/api/projects/x/changes", "/api/projects/x/file?path=a", "/api/projects/x/find?q=a", "/api/chats/x/taskchanges?todo=t", "/api/chats/x/taskfile?todo=t&path=a", "/api/chats/x/search?q=a&before=", "/api/chats/x/around?item=a", "/api/topics?q=a", "/api/chats/x/undo?todo=t"} {
		if m := b.call(t, "GET", c, nil); m["status"] == float64(403) {
			t.Errorf("%s: %v", c, m)
		}
	}
	if m := b.call(t, "POST", "/api/chats/x/undotodo", map[string]any{"id": "t"}); m["status"] != float64(404) {
		t.Error("let through, there's only no such chat:", m)
	}
	if m := b.call(t, "POST", "/api/topics", map[string]any{"text": "a", "model": "haiku", "about": map[string]any{"chat": "x", "item": "y"}}); m["status"] != float64(404) {
		t.Error("a topic is begun from a message, there's only no such chat:", m)
	}
	for _, c := range [][2]any{{"/api/settings", map[string]any{"push_done": true, "secret": 1}}, {"/api/settings", map[string]any{"Pace": nil}}, {"/api/chats/x", map[string]any{"about": "a"}}, {"/api/schedules/x", map[string]any{"agreed": "a"}}} {
		if m := b.call(t, "PATCH", c[0].(string), c[1].(map[string]any)); m["status"] != float64(403) {
			t.Errorf("%v: %v", c, m)
		}
	}
	if m := b.call(t, "PATCH", "/api/chats/x", map[string]any{"model": "haiku"}); m["status"] != float64(404) {
		t.Error("let through, there's only no such chat:", m)
	}
	m := b.call(t, "GET", "/api/devices", nil)["body"].(map[string]any)
	if d := m["devices"].([]any); len(d) != 1 || d[0].(map[string]any)["me"] != true || m["account"] != nil {
		t.Errorf("%v", m)
	}

	// In the apps' list, and off it: the connection ends at once.
	_, body := listDevices(nil)
	rows := body.(map[string]any)["devices"].([]deviceRow)
	if len(rows) != 1 || rows[0].Kind != "browser" || rows[0].Name != "Chrome" || !rows[0].Online {
		t.Fatalf("%+v", rows)
	}
	if s, _ := removeDevice(rows[0].ID); s != 200 {
		t.Fatal(s)
	}
	if m := b.read(t); m["t"] != "gone" {
		t.Fatal("still there:", m)
	}
	if m := b.come(t, d, "", d.origin); m["why"] != "unknown" {
		t.Fatal("removed:", m)
	}

	// Leaving by itself takes off only the one that asks.
	other := newBrowser(t)
	for _, x := range []*testBrowser{b, other} {
		word, err := newWebTicket()
		if err != nil {
			t.Fatal(err)
		}
		if m := x.come(t, d, word, d.origin); m["t"] != "welcome" {
			t.Fatal(m)
		}
	}
	if m := b.call(t, "POST", "/api/unpair", nil); m["status"] != float64(200) {
		t.Fatal(m)
	}
	if m := b.read(t); m["t"] != "gone" {
		t.Fatal("still there:", m)
	}
	if len(webRows()) != 1 || other.call(t, "GET", "/api/models", nil)["status"] != float64(200) {
		t.Fatal("the other one went too")
	}
}

func TestWebOld(t *testing.T) {
	d := webRig(t)
	word, _ := newWebTicket()
	f, _ := readWeb()
	f.Tickets[0].Until = time.Now().Add(-time.Second)
	writeAside(webPath(), mustJSON(f))
	b := newBrowser(t)
	if m := b.come(t, d, word, d.origin); m["why"] != "ticket" {
		t.Fatal("an old ticket:", m)
	}
	word, _ = newWebTicket()
	if m := b.come(t, d, word, d.origin); m["t"] != "welcome" {
		t.Fatal(m)
	}
	f, _ = readWeb()
	f.Browsers[0].Seen = time.Now().Add(-webForget - time.Hour)
	writeAside(webPath(), mustJSON(f))
	if m := b.call(t, "GET", "/api/projects", nil); m["t"] != "gone" {
		t.Fatal("not seen for months:", m)
	}
}

// A file goes there and back through the door, sealed; not without the word, and not for another site's page.
// An answer may link to a file with keys, and an app shows it: a browser doesn't get it, by whatever name it's linked.
func TestWebKeyFiles(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{".env", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, ".env"), filepath.Join(dir, "plain.txt")); err != nil {
		t.Fatal(err)
	}
	for n, keys := range map[string]bool{".env": true, "plain.txt": true, "notes.txt": false} {
		if _, body := passFile(filepath.Join(dir, n)); body.(fileToPass).keys != keys {
			t.Error(n, "keys should be", keys)
		}
	}
}

func TestWebFiles(t *testing.T) {
	d := webRig(t)
	b := newBrowser(t)
	word, _ := newWebTicket()
	if m := b.come(t, d, word, d.origin); m["t"] != "welcome" {
		t.Fatal(m)
	}
	m := b.call(t, "POST", "/api/uploads", map[string]any{"size": 5})
	up, _ := m["body"].(map[string]any)
	at, _ := up["url"].(string)
	token, _ := up["token"].(string)
	if m["status"] != float64(200) || !strings.HasPrefix(at, d.origin+"/v1/blobs/") || token == "" {
		t.Fatal(m)
	}
	ask := func(method, at, word, origin, host, body string) (int, string, http.Header) {
		t.Helper()
		req, _ := http.NewRequest(method, at, strings.NewReader(body))
		if word != "" {
			req.Header.Set("Authorization", "Bearer "+word)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if host != "" {
			req.Host = host
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		data, _ := io.ReadAll(r.Body)
		return r.StatusCode, string(data), r.Header
	}
	for _, c := range []struct {
		method, word, origin, host string
		status                     int
	}{
		{"PUT", "", d.origin, "", 404}, {"PUT", "guessed", d.origin, "", 404}, {"PUT", token, "", "", 403}, {"PUT", token, "https://evil.example", "", 403}, {"PUT", token, "http://127.0.0.1:3000", "", 403},
		{"PUT", token, d.origin, "evil.example", 421}, {"GET", token, "", "", 404}, {"OPTIONS", "", "https://evil.example", "", 403}, {"POST", token, d.origin, "", 404},
	} {
		s, _, h := ask(c.method, at, c.word, c.origin, c.host, "sealed")
		if s != c.status || h.Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%+v: %d %v", c, s, h)
		}
	}
	if s, _, _ := ask("PUT", d.origin+"/v1/blobs/../web.json", token, d.origin, "", "x"); s == 200 {
		t.Error("a path in place of a number:", s)
	}
	if s, _, _ := ask("PUT", at, token, d.origin, "", strings.Repeat("x", 5+65)); s != 400 {
		t.Error("more than was said:", s)
	}
	if s, _, _ := ask("PUT", at, token, d.origin, "", "sealed"); s != 200 {
		t.Fatal("the page's own:", s)
	}
	if got := string(takePassed(up["id"].(string))); got != "sealed" {
		t.Fatalf("%q", got)
	}
	dropFile(up["id"].(string))

	// From the computer
	ref, err := uploadBlob([]byte("a report"), d.origin)
	if err != nil {
		t.Fatal(err)
	}
	at, token = ref["url"].(string), ref["token"].(string)
	if s, _, _ := ask("GET", at, token, "https://evil.example", "", ""); s != 403 {
		t.Error("another site's page:", s)
	}
	s, body, h := ask("GET", at, token, "", "", "")
	if s != 200 || strings.Contains(body, "report") || len(body) != 8+28 || h.Get("Cache-Control") != "no-store" || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("%d %q %v", s, body, h)
	}
	if s, _, _ := ask("DELETE", at, token, d.origin, "", ""); s != 200 {
		t.Error("done with it:", s)
	}
	if s, _, _ := ask("GET", at, token, "", "", ""); s != 404 {
		t.Error("it's still there:", s)
	}

	// Only what's linked in the item it's asked by
	if m := b.call(t, "GET", "/api/chats/x/file?item=1&src=/etc/passwd", nil); m["status"] != float64(404) {
		t.Error(m)
	}
	if m := b.call(t, "GET", "/api/tasks/x/file?src=/etc/passwd", nil); m["status"] != float64(404) {
		t.Error(m)
	}
}

// Those that say nothing don't fill the door.
func TestWebGuests(t *testing.T) {
	d := webRig(t)
	at, h := "ws"+strings.TrimPrefix(d.origin, "http")+"/door", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {d.origin}}}
	for range webGuests {
		c, _, err := websocket.Dial(context.Background(), at, h)
		if err != nil {
			t.Fatal(err)
		}
		defer c.CloseNow()
	}
	if _, r, err := websocket.Dial(context.Background(), at, h); err == nil || r.StatusCode != 429 {
		t.Fatal("one more came in")
	}
	time.Sleep(2 * d.wait)
	if c, _, err := websocket.Dial(context.Background(), at, h); err != nil {
		t.Fatal("nobody comes after them:", err)
	} else {
		c.CloseNow()
	}
}

func TestWebNotForAgents(t *testing.T) {
	t.Setenv("LUNOKOD_CHAT", "x")
	if err := webAllowed(ownState()); err == nil || !strings.Contains(err.Error(), "agent's session") {
		t.Fatal(err)
	}
}

func TestWebInbox(t *testing.T) {
	for at, want := range map[string]bool{
		"GET /api/inbox": true, "GET /api/inbox?before=x": true, "GET /api/inbox/entry?id=q/c1/r1": true, "GET /api/inbox/picture?id=x&p=1": true, "POST /api/inbox/read": true,
		"POST /api/chats/c1/comment": true, "POST /api/inbox/entry": false, "GET /api/inbox/entry/x": false, "DELETE /api/inbox": false, "POST /api/chats/c1/comment/x": false,
	} {
		if m, p, _ := strings.Cut(at, " "); webMay(m, p) != want {
			t.Error(at)
		}
	}
}

// The names of the commands after "/" are all the page is told of them. A chat isn't deleted from a browser.
func TestWebCommands(t *testing.T) {
	id := "aaaaaaaa-1111-4222-8333-444444444444"
	for at, want := range map[string]bool{
		"GET /api/commands?project=x": true, "POST /api/commands": false,
		"POST /api/chats/" + id + "/reset": true, "DELETE /api/chats/" + id: false,
	} {
		if m, p, _ := strings.Cut(at, " "); webMay(m, p) != want {
			t.Error(at)
		}
	}
	for body, want := range map[string]bool{`{"model":"haiku","effort":"low"}`: true, `{"pinned":true}`: false, `{"archived":true}`: false, `{"name":"x"}`: false, `{"title":"x"}`: true} {
		if webBodyFits(rpcRequest{Method: "PATCH", Path: "/api/chats/" + id, Body: json.RawMessage(body)}) != want {
			t.Error(body)
		}
	}
}

// The main screen's: a project is pinned, put away or renamed, nothing is deleted.
func TestWebMainScreen(t *testing.T) {
	for at, want := range map[string]bool{
		"POST /api/topics": true, "POST /api/chats/x/pin": true, "POST /api/chats/x/archive": true, "POST /api/projects/my%20shop/pin": true, "POST /api/projects/x/archive": true,
		"GET /api/tasks/days?tz=Europe/Berlin": true, "DELETE /api/chats/x": false, "DELETE /api/projects/x": false, "POST /api/projects/x/rename": true, "POST /api/chats/x/rename": true, "POST /api/projects": false,
		"GET /api/projects/x/folder": true, "GET /api/chats/x/folder": false, "POST /api/projects/x/describe": false, "POST /api/projects/x/place": false, "GET /api/deleted": false, "POST /api/deleted/x/restore": false,
	} {
		if m, p, _ := strings.Cut(at, " "); webMay(m, p) != want {
			t.Error(at)
		}
	}
}

func TestWebHearing(t *testing.T) {
	for at, want := range map[string]bool{
		"GET /api/hearing": true, "POST /api/hearing": true, "POST /api/hearing/d1": true, "DELETE /api/hearing/d1": true,
		"GET /api/hearing/d1": false, "POST /api/hearing/": false, "POST /api/hearing/d1/x": false, "PATCH /api/hearing": false,
		"DELETE /api/hearing": false, "DELETE /api/hearing?model=x": false, "DELETE /api/hearing/": false, "DELETE /api//hearing": false,
	} {
		if m, p, _ := strings.Cut(at, " "); webMay(m, p) != want {
			t.Error(at)
		}
	}
	// A model is removed on the computer itself or from the apps
	if !webMayOf("DELETE", "/api/hearing", webHere) {
		t.Error("the page here can't remove a model")
	}
}

func TestWebTasks(t *testing.T) {
	for at, want := range map[string]bool{
		"GET /api/tasks/history?q=a&open=1": true, "GET /api/tasks/days?tz=Europe%2FBerlin": true, "GET /api/tasks/stats?days=7": true, "GET /api/tasks/feed?after=1": true,
		"GET /api/chats/a/parallel": true, "DELETE /api/chats/a/todos?todo=t": true,
		"GET /api/tasks/feed?open=1": false, "GET /api/tasks/T-1/file?src=.env&open=1": false, "GET /api/chats/a/file?src=.env&open=1": false, "GET /api/projects/a/file?path=.env&open=1": false,
		"GET /api/tasks/history/x?open=1": false, "POST /api/tasks/history": false, "DELETE /api/chats/a": false, "DELETE /api/tasks": false,
	} {
		if m, p, _ := strings.Cut(at, " "); webMay(m, p) != want {
			t.Error(at)
		}
	}
}

// Of a task the page changes who does it, whether it starts by itself and how it's done, not its text.
func TestWebTodoFields(t *testing.T) {
	for body, want := range map[string]bool{
		`{"id":"t","auto":true}`: true, `{"id":"t","model":"haiku","effort":"low"}`: true,
		`{"id":"t","text":"x"}`: false, `{"id":"t","Text":"x"}`: false, `{"id":"t","follows":true}`: true, `{"id":"t","readonly":false}`: true,
		`{"id":"t","alone":true}`: true, `{"id":"t","alone":true,"text":"x"}`: false, `{"id":"t","auto":true,"text":"x"}`: false, `{"id":"t","go_on":true}`: false, `[]`: false,
	} {
		if got := webMay("PATCH", "/api/chats/c/todos") && webBodyFits(rpcRequest{Method: "PATCH", Path: "/api/chats/c/todos", Body: json.RawMessage(body)}); got != want {
			t.Errorf("%s: %v", body, got)
		}
	}
	for path, body := range map[string]string{"/api/chats/c/todos?x=1": `{"id":"t","text":"x"}`, "/api/chats/c": `{"id":"t","auto":true}`, "/api/chats/c/other": `{"id":"t"}`} {
		if webMay("PATCH", path) && webBodyFits(rpcRequest{Method: "PATCH", Path: path, Body: json.RawMessage(body)}) {
			t.Error(path)
		}
	}
	if webMay("POST", "/api/chats/c/todos") {
		t.Error("a task is added so")
	}
}

// The review of a task's branch: only what its card and panel need.
func TestWebRequest(t *testing.T) {
	for at, want := range map[string]bool{
		"GET /api/chats/c/request?todo=t": true, "POST /api/chats/c/requesttodo": true, "GET /api/projects/p/repos": true,
		"POST /api/chats/c/request": false, "POST /api/projects/p/repos": false, "DELETE /api/projects/p/repos": false, "PATCH /api/projects/p/repos": false,
	} {
		if m, p, _ := strings.Cut(at, " "); webMay(m, p) != want {
			t.Error(at)
		}
	}
	for _, path := range []string{"/api/chats/c/requesttodo", "/api/chats/c/requesttodo?x=1", "/api/chats/c/request%74odo"} {
		for body, want := range map[string]bool{
			`{"id":"t","heads":{"shop":"abc"}}`: true, `{"id":"t","over":true}`: true, `{"id":"t","pass":true,"text":"x","client_id":"1"}`: true, `{"id":"t","fix":true,"text":"x","client_id":"1"}`: true,
			`{"id":"t","heads":{},"force":true}`: false, `{"id":"t","Over":true}`: false, `[]`: false, ``: false,
		} {
			if got := webMay("POST", path) && webBodyFits(rpcRequest{Method: "POST", Path: path, Body: json.RawMessage(body)}); got != want {
				t.Errorf("%s %s: %v", path, body, got)
			}
		}
	}
}

// What's by the clock and the queue's order; of each call only what it's for.
func TestWebSchedules(t *testing.T) {
	for at, want := range map[string]bool{
		"PATCH /api/schedules/s": true, "DELETE /api/schedules/s": true, "POST /api/schedules/s/run": true, "POST /api/chats/c/ordertodos": true,
		"GET /api/schedules": false, "POST /api/schedules": false, "POST /api/schedules/s": false, "DELETE /api/schedules": false, "DELETE /api/schedules/": false, "DELETE /api/schedules/s/run": false,
	} {
		if m, p, _ := strings.Cut(at, " "); webMay(m, p) != want {
			t.Error(at)
		}
	}
	for _, c := range []struct {
		at, body string
		want     bool
	}{
		{"PATCH /api/schedules/s", `{"paused":true}`, true}, {"PATCH /api/schedules/s", `{"title":"a","text":"b","at":["09:00"],"days":[1],"dates":[]}`, true}, {"PATCH /api/schedules/s", `{"once":1}`, true},
		{"PATCH /api/schedules/s", `{"agreed":"all"}`, false}, {"PATCH /api/schedules/s", `{"project":"x"}`, false}, {"PATCH /api/schedules/s", `{"model":"opus"}`, false}, {"PATCH /api/schedules/s", ``, false},
		{"PATCH /api/%73chedules/s", `{"agreed":"all"}`, false}, {"PATCH /api/schedules/s?x=1", `{"agreed":"all"}`, false},
		{"POST /api/chats/c/ordertodos", `{"ids":["a"]}`, true}, {"POST /api/chats/c/ordertodos", `{"ids":["a"],"start":true}`, false},
		{"POST /api/chats/c/rename", `{"name":"a"}`, true}, {"POST /api/chats/c/rename", `{"name":"a","path":"/"}`, false}, {"POST /api/projects/p/rename", `{"name":"a"}`, true}, {"POST /api/projects/p/ren%61me", `{"to":"a"}`, false},
	} {
		m, p, _ := strings.Cut(c.at, " ")
		if webBodyFits(rpcRequest{Method: m, Path: p, Body: json.RawMessage(c.body)}) != c.want {
			t.Error(c.at, c.body)
		}
	}
}
