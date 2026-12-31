package main

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"strings"
	"testing"

	"github.com/coder/websocket"
)

func TestWebOrigin(t *testing.T) {
	for s, want := range map[string]string{"": "", "https://web.lunokod.app": "https://web.lunokod.app", "http://127.0.0.1:4000": "http://127.0.0.1:4000",
		"*": "", "https://*": "", "https://*.lunokod.app": "", "http://web.lunokod.app": "", "https://a.b/": "", "https://a.b/x": "", "web.lunokod.app": ""} {
		if got := webOrigin(s); got != want {
			t.Errorf("%q: %q", s, got)
		}
	}
}

// Of all pages only ours may be a device, and none at all while there's no address for it.
func TestWebPage(t *testing.T) {
	srv, ws := newTestRelay(t)
	key := newKey()
	connect(t, ws, key)
	const ours = "https://web.lunokod.app"
	knock := func(origin string) bool {
		c, r, err := websocket.Dial(context.Background(), ws+"/v1/phone?id="+macID(key.Public().(ed25519.PublicKey)), &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}})
		if err == nil {
			c.CloseNow()
			return true
		}
		if r == nil || r.StatusCode != http.StatusForbidden {
			t.Fatalf("%s: %v", origin, err)
		}
		return false
	}
	reads := func(origin string) string {
		req, _ := http.NewRequest("GET", srv.URL+"/v1/code/999", nil)
		req.Header.Set("Origin", origin)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.Header.Get("Access-Control-Allow-Origin")
	}
	asks := func(origin, method string) (int, string) { // before a file, and with a file but no word for it
		req, _ := http.NewRequest(method, srv.URL+"/v1/blobs/"+strings.Repeat("a", 32), nil)
		req.Header.Set("Origin", origin)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.StatusCode, r.Header.Get("Access-Control-Allow-Origin")
	}
	if s, o := asks(ours, "OPTIONS"); s != 403 || o != "" {
		t.Fatal("files without WEB_ORIGIN:", s, o)
	}
	if knock(ours) || reads(ours) != "" {
		t.Fatal("let in without WEB_ORIGIN")
	}
	relayOf(srv).web = ours
	if !knock(ours) || reads(ours) != ours {
		t.Fatal("our page isn't let in")
	}
	if s, o := asks(ours, "OPTIONS"); s != 204 || o != ours {
		t.Error(s, o)
	}
	for _, m := range []string{"GET", "PUT", "DELETE"} { // the page is only let ask: a file needs the computer's word still
		if s, o := asks(ours, m); s < 400 || s == 404 || o != ours {
			t.Error(m, s, o)
		}
	}
	for _, o := range []string{"https://evil.example", "http://web.lunokod.app", "https://web.lunokod.app.evil.example", "https://x.web.lunokod.app", "null"} {
		if knock(o) || reads(o) != "" {
			t.Error("let in:", o)
		}
		if s, a := asks(o, "OPTIONS"); s != 403 || a != "" {
			t.Error("files for:", o, s, a)
		}
	}
	// A computer's place isn't a page's
	if _, r, err := websocket.Dial(context.Background(), ws+"/v1/mac?id="+strings.Repeat("a", 32), &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {ours}}}); err == nil || r == nil || r.StatusCode != http.StatusForbidden {
		t.Error("a page as a computer:", err)
	}
}
