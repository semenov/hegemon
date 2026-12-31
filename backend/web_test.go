package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"os"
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
	for _, c := range [][2]string{{"POST", "/api/pairing"}, {"DELETE", "/api/devices/x"}, {"GET", "/api/account"}, {"POST", "/api/account"}, {"PATCH", "/api/devices/x"}, {"POST", "/api/agents/codex/install"},
		{"DELETE", "/api/chats/x"}, {"GET", "/api/projects/x/raw?path=a"}, {"GET", "/api/log"}, {"POST", "/api/push"}, {"GET", "/api/tasks/history"}, {"SUB", "/other"},
		{"GET", "/projects"}, {"GET", "//evil/api/projects"}, {"GET", "/api/chats/x/file?item=1&src=a"}, {"POST", "/api/projects/x/rename"}, {"GET", "/api/projects/"}, {"GET", "/api/chats/a%2Ffile"},
		// Files are only looked at, and those with keys aren't
		{"GET", "/api/projects/x/file?path=.env&open=1"}, {"GET", "/api/projects/x/file?path=.env&%6fpen="}, {"GET", "/api/chats/x/taskfile?todo=t&path=.env&open=1"}, {"POST", "/api/projects/x/file"}, {"GET", "/api/folders?open=1"}} {
		if m := b.call(t, c[0], c[1], nil); m["status"] != float64(403) {
			t.Errorf("%s %s: %v", c[0], c[1], m)
		}
	}

	for _, c := range []string{"/api/projects/x/files?path=", "/api/projects/x/changes", "/api/projects/x/file?path=a", "/api/projects/x/find?q=a", "/api/chats/x/taskchanges?todo=t", "/api/chats/x/taskfile?todo=t&path=a"} {
		if m := b.call(t, "GET", c, nil); m["status"] == float64(403) {
			t.Errorf("%s: %v", c, m)
		}
	}
	for _, c := range [][2]any{{"/api/settings", map[string]any{"push_done": true, "secret": 1}}, {"/api/settings", map[string]any{"Pace": nil}}, {"/api/chats/x", map[string]any{"title": "a"}}} {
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
	t.Setenv("HEGEMON_CHAT", "x")
	if err := webAllowed(ownState()); err == nil || !strings.Contains(err.Error(), "agent's session") {
		t.Fatal(err)
	}
}
