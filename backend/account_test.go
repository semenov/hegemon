package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Deleting the email from an app: what the relay is asked, and what's kept and said after each of its answers.
func TestErase(t *testing.T) {
	emptyState(t)
	status, mail := 200, "vera@example.com"
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		op := strings.TrimPrefix(r.URL.Path, "/v1/computer/")
		asked = append(asked, op+string(body))
		if op == "erase" && status != 200 {
			w.WriteHeader(status)
			return
		}
		if op == "erase" {
			mail = ""
		}
		a := accountState{Mail: mail}
		if mail != "" {
			a.Computers = 2
		}
		json.NewEncoder(w).Encode(a)
	}))
	defer srv.Close()
	conf()
	was := cfg
	defer func() { cfg = was }()
	cfg.Relay = "ws" + strings.TrimPrefix(srv.URL, "http")
	defer relayAbout.Store(nil)
	call := func(method, path, body string) (int, string) {
		s, b := callAPI(rpcRequest{Method: method, Path: path, Body: []byte(body)})
		return s, string(mustJSON(b))
	}

	if s, b := call("GET", "/api/account", ""); s != 200 || b != `{"mail":"vera@example.com","computers":2}` {
		t.Fatalf("a relay that can't: %d %s", s, b)
	}
	relayAbout.Store(&relayInfo{API: 1, Can: []string{"erase"}})
	if _, b := call("GET", "/api/account", ""); !strings.Contains(b, `"erase":true`) {
		t.Fatalf("a relay that can: %s", b)
	}
	for _, c := range []struct {
		status int
		says   string
	}{{409, "isn't signed in with that email"}, {404, "can't delete an email yet"}, {429, "Too many"}, {500, "it's still there"}} {
		status = c.status
		if s, b := call("POST", "/api/account/erase", `{"mail":"vera@example.com"}`); s != 502 || !strings.Contains(b, c.says) || accountNow().Mail == "" {
			t.Errorf("%d: %d %s, kept %+v", c.status, s, b, accountNow())
		}
	}
	status, asked = 200, nil
	if s, _ := call("POST", "/api/account/erase", `{}`); s != 400 || asked != nil {
		t.Fatalf("no email named: %d %q", s, asked)
	}
	if s, _ := call("POST", "/api/account/other", `{"mail":"vera@example.com"}`); s != 404 || asked != nil {
		t.Fatalf("another call: %d %q", s, asked)
	}
	if s, b := call("POST", "/api/account/erase", `{"mail":"vera@example.com"}`); s != 200 || b != `{"erase":true}` || accountNow().Mail != "" {
		t.Fatalf("%d %s, kept %+v", s, b, accountNow())
	}
	if len(asked) != 1 || asked[0] != `erase{"mail":"vera@example.com"}` {
		t.Fatalf("asked %q", asked)
	}
	srv.Close()
	if s, b := call("GET", "/api/account", ""); s != 502 || !strings.Contains(b, "can't be reached") {
		t.Fatalf("no relay: %d %s", s, b)
	}
}
