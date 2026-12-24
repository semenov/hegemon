package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestNameProject(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	calls, status, says := 0, 200, "City Bike\nbecause…"
	var got struct {
		Model    string
		Messages []struct{ Role, Content string }
		Max      int `json:"max_tokens"`
		Provider map[string]string
	}
	var auth string
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		auth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
		if status != 200 {
			io.WriteString(w, `{"error":{"message":"about: `+got.Messages[1].Content+`"}}`)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": says}}}})
	}))
	defer model.Close()

	rl, srv, _ := accountsRig(t)
	rl.names = namer{url: model.URL + "/", client: &http.Client{Timeout: 200 * time.Millisecond}}
	key := newKey()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	name := func(text string) (int, string) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"text": text})
		s, b := call(t, "POST", srv.URL+"/v1/computer/name", signOp(key, key, "name", body), body)
		return s, strings.TrimSpace(string(b))
	}
	const secret = "Какой велосипед выбрать?"

	if s, b := name(secret); s != 403 {
		t.Fatalf("a computer that isn't connected: %d %s", s, b)
	}
	m, _ := signIn(t, ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), key, key)
	defer m.conn.CloseNow()
	for i := 0; ; i++ { // it's on the list a moment after it's let in
		if s, _ := name(secret); s != 403 {
			break
		} else if i > 100 {
			t.Fatal("still not connected")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if s, b := name(secret); s != 503 {
		t.Fatalf("no key: %d %s", s, b)
	}
	rl.names.key = "k"
	body := []byte(`{"text":"x"}`)
	for what, tok := range map[string]string{"no token": "", "another's key": signOp(key, newKey(), "name", body), "another call": signOp(key, key, "account", body)} {
		if s, b := call(t, "POST", srv.URL+"/v1/computer/name", tok, body); s != 403 {
			t.Errorf("%s: %d %s", what, s, b)
		}
	}
	for _, text := range []string{"", "  \n", strings.Repeat("ы", maxNameText+1)} {
		if s, b := name(text); s != 400 {
			t.Errorf("%d characters: %d %s", len([]rune(text)), s, b)
		}
	}
	if calls != 0 {
		t.Fatalf("%d refused ones went to the model", calls)
	}

	if s, b := name(secret); s != 200 || b != `{"name":"city-bike"}` {
		t.Fatalf("%d %s", s, b)
	}
	if auth != "Bearer k" || got.Model != nameModel || got.Max != 30 || got.Provider["data_collection"] != "deny" ||
		len(got.Messages) != 2 || got.Messages[0].Content != namePrompt || got.Messages[1].Content != secret {
		t.Fatalf("%q %+v", auth, got)
	}
	// The most a computer sends still fits, in whatever letters.
	if s, b := name(strings.Repeat("<", maxNameText)); s != 200 {
		t.Fatalf("a long one: %d %s", s, b)
	}
	says = "велосипед"
	if s, b := name(secret); s != 502 || strings.Contains(b, "велосипед") {
		t.Fatalf("no name in the answer: %d %s", s, b)
	}
	status = 402
	if s, b := name(secret); s != 502 || strings.Contains(b, "велосипед") {
		t.Fatalf("no money: %d %s", s, b)
	}
	status, says = 200, "bike"
	for i := 0; i < int(nameMacRate.most); i++ {
		name(secret)
	}
	before := calls
	if s, _ := name(secret); s != 429 || calls != before {
		t.Fatalf("over the limit: %d, asked %v", s, calls != before)
	}
	rl.names.limits = limits{}
	model.Close()
	if s, _ := name(secret); s != 502 {
		t.Fatalf("no model: %d", s)
	}
	if l := logged.String(); strings.Contains(l, "велосипед") || strings.Contains(l, "bike") || !strings.Contains(l, "name for mac") {
		t.Fatalf("the log: %s", l)
	}
}

func TestFolderName(t *testing.T) {
	for in, want := range map[string]string{
		"  Photo Renamer\nbecause...": "photo-renamer",
		"`ai-forkable-software`":      "ai-forkable-software",
		"Ремонт":                      "",
		"../../etc":                   "etc",
		"a-very-long-name-that-goes-on-and-on-forever": "a-very-long-name-that-goes-on-and-on",
		strings.Repeat("a", 50):                        strings.Repeat("a", 40),
	} {
		if got := folderName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// NAME_LIVE=1 OPENROUTER_KEY=… go test -run TestNameLive -v asks the real model for a few names (0.002 cents each).
func TestNameLive(t *testing.T) {
	n := loadNamer()
	if os.Getenv("NAME_LIVE") == "" || n.key == "" {
		t.Skip("NAME_LIVE=1 and OPENROUTER_KEY")
	}
	for _, m := range []string{
		"Хочу научиться печь хлеб на закваске, с чего начать?",
		"Посмотри, почему вайфай на маке отваливается после сна",
		"Есть идея: сервис, где соседи делятся инструментами. Прикинь, что уже существует",
		"Что грузит процессор на маке?",
	} {
		start := time.Now()
		name, cost, err := n.ask(context.Background(), m)
		if err != nil {
			t.Error(err)
		}
		t.Logf("%s ← %s (%.1f s, $%.6f)", name, m, time.Since(start).Seconds(), cost)
	}
}
