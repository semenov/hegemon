package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func patch(t *testing.T, body string) Settings {
	t.Helper()
	status, resp := callAPI(rpcRequest{Method: "PATCH", Path: "/api/settings", Body: json.RawMessage(body)})
	if status != 200 {
		t.Fatalf("%s: %d %v", body, status, resp)
	}
	return resp.(Settings)
}

func TestSettingsKept(t *testing.T) {
	emptyState(t)
	if settings() != defaultSettings() {
		t.Fatalf("%+v", settings())
	}
	patch(t, `{"new_task":"fresh"}`)
	s := patch(t, `{"push_text":false,"model":"default"}`)
	if s.NewTask != "fresh" || s.PushText || !s.PushAnswers || s.Model != "" {
		t.Fatalf("%+v", s)
	}
	settingsNow = nil // a restart
	if settings() != s {
		t.Fatalf("%+v", settings())
	}
	for _, bad := range []string{`{"new_task":"no"}`, `{"long_from":1}`, `{"model":"or:x/y"}`, `{"model":"--x"}`, `[`} {
		if status, _ := patchSettings(json.RawMessage(bad)); status != 400 {
			t.Fatalf("%s: %d", bad, status)
		}
	}
	if settings() != s {
		t.Fatal("a refused change stayed")
	}
	os.WriteFile(settingsPath(), []byte(`{"new_task":"x"}`), 0o600)
	settingsNow = nil
	if settings() != defaultSettings() {
		t.Fatal("a broken file is used")
	}
}

func TestNewChatModel(t *testing.T) {
	emptyState(t)
	patch(t, `{"model":"sonnet"}`)
	for asked, want := range map[string]string{"": "sonnet", "default": "", "haiku": "haiku", "or:x": "or:x"} {
		if got := newChatModel(asked); got != want {
			t.Errorf("%q: %q", asked, got)
		}
	}
}

func TestLongNote(t *testing.T) {
	s := defaultSettings()
	if longNote(100_000, s) != "" || !strings.Contains(longNote(150_000, s), "long now") {
		t.Fatal("ask")
	}
	s.NewTask = "fresh"
	if n := longNote(150_000, s); !strings.Contains(n, "don't ask") || !strings.Contains(n, "150.0k") {
		t.Fatal(n)
	}
	s.NewTask = "stay"
	if longNote(900_000, s) != "" {
		t.Fatal("stay")
	}
	s.NewTask, s.LongFrom = "ask", 200_000
	if longNote(150_000, s) != "" {
		t.Fatal("not long yet")
	}
}

// What Claude is told of the settings: once, in a chat that already goes on, again after a new
// session, and back when they're switched back.
func TestChoicesTold(t *testing.T) {
	sent := focusSetup(t)
	c := addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	seen := 0
	say := func(text string) string { // what went to Claude with it
		t.Helper()
		if status, resp := c.send(messageIn{Text: text}); status != 200 {
			t.Fatal(resp)
		}
		var data []byte
		waitFor(t, text, func() bool {
			data, _ = os.ReadFile(sent)
			return strings.Contains(string(data[seen:]), text) && data[len(data)-1] == '\n'
		})
		out := string(data[seen:])
		seen = len(data)
		return out
	}
	if s := say("first"); strings.Contains(s, "settings") {
		t.Fatal(s)
	}
	patch(t, `{"other_project":"here","quick_replies":false}`)
	if s := say("/context"); strings.Contains(s, "settings") {
		t.Fatal("before a command: " + s)
	}
	if s := say("second"); !strings.Contains(s, "do it here without asking") || !strings.Contains(s, "Quick replies are off") {
		t.Fatal(s)
	}
	if s := say("third"); strings.Contains(s, "settings") {
		t.Fatal("told twice: " + s)
	}
	patch(t, `{"quick_replies":true}`)
	if s := say("fourth"); !strings.Contains(s, "on again") || strings.Contains(s, "without asking") {
		t.Fatal(s)
	}
	c.mu.Lock()
	c.queued = nil
	c.startOver()
	c.mu.Unlock()
	if s := say("fifth"); !strings.Contains(s, "do it here without asking") {
		t.Fatal("a new session isn't told: " + s)
	}
	planning := addChat("bbbbbbbb-2222-4333-8444-555555555555", "")
	if planning.choices().Here {
		t.Fatal("the planning chat does no work of its own")
	}
}

// The language goes to Claude at its start and, changed, to one that runs already.
func TestLanguage(t *testing.T) {
	sent := focusSetup(t)
	dir := filepath.Dir(sent)
	os.WriteFile(filepath.Join(dir, "claude"), []byte("#!/bin/sh\necho \"$@\" >> '"+dir+"/args'\nexec cat >> '"+sent+"'\n"), 0o755)
	c := addChat("aaaaaaaa-2222-4333-8444-666666666666", "one")
	seen := 0
	say := func(text string) string {
		t.Helper()
		if status, resp := c.send(messageIn{Text: text}); status != 200 {
			t.Fatal(resp)
		}
		var data []byte
		waitFor(t, text, func() bool {
			data, _ = os.ReadFile(sent)
			return strings.Contains(string(data[seen:]), text) && data[len(data)-1] == '\n'
		})
		out := string(data[seen:])
		seen = len(data)
		return out
	}
	if s := say("first"); strings.Contains(s, "apply_flag_settings") {
		t.Fatal(s)
	}
	if args, _ := os.ReadFile(filepath.Join(dir, "args")); !strings.Contains(string(args), `--settings {"language":"the language the user writes in"}`) {
		t.Fatal(string(args))
	}
	for _, x := range [][2]string{{"russian", `"language":"Russian"`}, {"english", `"language":"English"`}, {"claude", `"language":null`}} {
		patch(t, `{"language":"`+x[0]+`"}`)
		if s := say("now " + x[0]); !strings.Contains(s, "apply_flag_settings") || !strings.Contains(s, x[1]) ||
			strings.Index(s, x[1]) > strings.Index(s, "now "+x[0]) {
			t.Fatal(s)
		}
		if s := say("again " + x[0]); strings.Contains(s, "apply_flag_settings") {
			t.Fatal("told twice: " + s)
		}
	}
	if status, _ := patchSettings(json.RawMessage(`{"language":"klingon"}`)); status != 400 {
		t.Fatal(status)
	}
	s := defaultSettings()
	if n := inLanguage(autoRules, s); n != autoRules {
		t.Fatal(n)
	}
	s.Language = "russian"
	if n := inLanguage(autoRules, s); strings.Contains(n, "user's language") || !strings.Contains(n, "in Russian") {
		t.Fatal(n)
	}
}
