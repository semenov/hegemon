package main

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// What an app says it can is kept with its device, until another version of it comes.
func TestAppCan(t *testing.T) {
	emptyState(t)
	key := []byte(strings.Repeat("k", 32))
	addDevice("Phone", "", key)
	say := func(body string) *pairedDevice {
		callAPI(rpcRequest{Method: "POST", Path: "/api/device", Body: json.RawMessage(body), from: key})
		return findDevice(key)
	}
	touchDevice(key, "android", "1.0", 1)
	if d := say(`{"kind":"android","can":["topics","files","topics","<b>"],"more":1}`); d.Kind != "android" || !d.can("files") || d.can("sites") || len(d.Can) != 2 {
		t.Fatalf("%+v", d)
	}
	touchDevice(key, "android", "1.0", 1)
	if !findDevice(key).can("files") {
		t.Fatal("the same app has come again, and what it can is forgotten")
	}
	touchDevice(key, "android", "0.9", 1)
	if d := say(`{"kind":"android"}`); d.can("files") {
		t.Fatalf("an older one is taken to do the same: %+v", d)
	}
	if d := say(`{"kind":"fridge"}`); d.Kind != "android" {
		t.Fatalf("%+v", d)
	}
}

// An app from before Dec 31 doesn't say which it is: that goes by the device.
func TestClientOf(t *testing.T) {
	for _, x := range [][3]string{{"", "", "ios"}, {"", "iphone", "ios"}, {"", "ipad", "ios"}, {"", "mac", "mac"}, {"", "android", "android"},
		{"android", "", "android"}, {"windows", "mac", "windows"}, {"A B", "mac", "mac"}} {
		if got := clientOf(x[0], x[1]); got != x[2] {
			t.Errorf("%q on %q: %s, want %s", x[0], x[1], got, x[2])
		}
	}
}

// Every error has a code, and the words that apps from before go by are as they were.
func TestRefusals(t *testing.T) {
	emptyState(t)
	ask := func(method, path, body string) (int, map[string]string) {
		status, b := callAPI(rpcRequest{Method: method, Path: path, Body: json.RawMessage(body)})
		m, _ := b.(map[string]string)
		return status, m
	}
	for _, x := range []struct {
		method, path, body string
		status             int
		code, begins       string
	}{
		{"GET", "/api/nothing", "", 404, whyUnknownCall, "no such call: "},
		{"POST", "/api/chats/none/messages", `{"text":"x"}`, 404, whyNotFound, "No such chat"},
		{"POST", "/api/chats", `[`, 400, whyBadRequest, ""},
	} {
		if status, m := ask(x.method, x.path, x.body); status != x.status || m["code"] != x.code || !strings.HasPrefix(m["error"], x.begins) || m["error"] == "" {
			t.Errorf("%s %s: %d %v", x.method, x.path, status, m)
		}
	}
	c := testChat(t, "refusals")
	c.state.Status = "working"
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	t.Cleanup(func() { chatsMu.Lock(); delete(chats, c.meta.ID); chatsMu.Unlock() })
	if status, m := ask("POST", "/api/chats/refusals/reset", ""); status != 409 || m["code"] != whyBusy {
		t.Errorf("reset at work: %d %v", status, m)
	}
	if b := withCode(200, map[string]string{"error": "x"}); b.(map[string]string)["code"] != "" {
		t.Error("what went well has a code")
	}

	r := newMuxRig(t)
	stranger, _ := ecdh.X25519().GenerateKey(rand.Reader)
	msg := map[string]any{"t": "hello", "key": stranger.PublicKey().Bytes(), "eph": stranger.PublicKey().Bytes()}
	r.m.handle(1, frameOpen, nil)
	if w := r.say(1, msg); w["error"] != "not paired" || w["code"] != whyNotPaired {
		t.Errorf("a stranger: %v", w)
	}
	msg["t"] = "pair"
	r.m.handle(2, frameOpen, nil)
	if w := r.say(2, msg); w["code"] != whyPairing {
		t.Errorf("an old link: %v", w)
	}
}

// An answer and a task that a sign-in would mend say so by the agent's name, not only in words.
func TestSignedOut(t *testing.T) {
	c := testChat(t, "signed-out")
	c.mu.Lock()
	defer c.mu.Unlock()
	for why, agent := range map[string]string{claudeSignedOut: "claude", cxSignedOut: "codex", goSignedOut: "opencode", agSignedOut: "antigravity", "It broke": "", "": ""} {
		it := &Item{ID: c.newID("t"), Kind: "turn", Error: why}
		c.put(it)
		if it.SignIn != agent {
			t.Errorf("%q: %q", why, it.SignIn)
		}
	}
	if x := (Todo{ID: "T-1", Skipped: cxTaskSignedOut, Failed: true}).forApp(); x.SignIn != "codex" {
		t.Errorf("a task: %q", x.SignIn)
	}
}

// The relay's word of itself: a new one, one from before it said anything, one that doesn't answer.
func TestRelayAbout(t *testing.T) {
	emptyState(t)
	answer, status := `{"api":1,"can":["mail","<b>"],"frame":2097152,"apps":{"ios":"0.3.1","mac":"new!"}}`, 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/about" {
			t.Errorf("asked for %s", r.URL.Path)
		}
		w.WriteHeader(status)
		w.Write([]byte(answer))
	}))
	defer srv.Close()
	conf()
	was := cfg
	defer func() { cfg = was }()
	cfg.Relay = "ws" + strings.TrimPrefix(srv.URL, "http")
	defer relayAbout.Store(nil)

	key := []byte(strings.Repeat("r", 32))
	addDevice("Phone", "iphone", key)
	if v := versionNow(key); v.Relay != nil || v.AppOut != "" || frameLimit() != frameMost {
		t.Fatalf("before it has answered: %+v", v)
	}
	askRelayAbout(context.Background())
	v := versionNow(key)
	if v.Relay == nil || v.Relay.API != 1 || !slices.Equal(v.Relay.Can, []string{"mail"}) || v.AppOut != "0.3.1" || frameLimit() != 2<<20 {
		t.Fatalf("%+v %+v", v, v.Relay)
	}
	if b, _ := json.Marshal(v); !strings.Contains(string(b), `"relay":{"api":1,"can":["mail"],"frame":2097152}`) {
		t.Errorf("%s", b)
	}
	addDevice("Mac", "mac", []byte(strings.Repeat("m", 32)))
	if v := versionNow([]byte(strings.Repeat("m", 32))); v.AppOut != "" {
		t.Errorf("the Mac's app is told of another's version: %q", v.AppOut)
	}
	answer, status = "404 page not found", 404
	askRelayAbout(context.Background())
	if v := versionNow(key); v.Relay == nil || v.Relay.API != 0 || v.AppOut != "" || frameLimit() != frameMost {
		t.Fatalf("a relay from before: %+v", v)
	}
	status = 500
	if _, err := fetchRelayAbout(context.Background()); err == nil {
		t.Error("a broken one is taken at its word")
	}
	answer, status = `{"api":2,"can":[],"frame":5}`, 200
	askRelayAbout(context.Background())
	if frameLimit() != frameMost {
		t.Errorf("a frame of 5 bytes is believed: %d", frameLimit())
	}
}

// The app gives an older server its names by the number: the same names as here, and none missing.
func TestNamesInApp(t *testing.T) {
	b, err := os.ReadFile("../ios/Lunokod/Model/Versions.swift")
	if err != nil {
		t.Fatal(err)
	}
	_, s, _ := strings.Cut(string(b), "static let since: [String: Int] = [")
	s, _, ok := strings.Cut(s, "]")
	if !ok {
		t.Fatal("no table `since` in Versions.swift")
	}
	since := map[string]int{}
	for _, m := range regexp.MustCompile(`"([a-z_]+)": (\d+)`).FindAllStringSubmatch(s, -1) {
		since[m[1]], _ = strconv.Atoi(m[2])
	}
	for i, name := range serverCan[:14] { // later names have no number
		if since[name] != i+3 {
			t.Errorf("%s is since API %d, in the app %d", name, i+3, since[name])
		}
	}
	if len(since) != 14 {
		t.Errorf("%d names in the app: a new one has no number", len(since))
	}
}
