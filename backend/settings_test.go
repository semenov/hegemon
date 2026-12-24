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
	patch(t, `{"compact_at":400000}`)
	s := patch(t, `{"push_text":false,"model":"default"}`)
	if s.CompactAt != 400_000 || s.PushText || !s.PushAnswers || s.Model != "" {
		t.Fatalf("%+v", s)
	}
	settingsNow = nil // a restart
	if settings() != s {
		t.Fatalf("%+v", settings())
	}
	for _, bad := range []string{`{"compact_at":1}`, `{"compact_at":-5}`, `{"model":"cx:"}`, `{"model":"--x"}`, `[`} {
		if status, _ := patchSettings(json.RawMessage(bad)); status != 400 {
			t.Fatalf("%s: %d", bad, status)
		}
	}
	if settings() != s {
		t.Fatal("a refused change stayed")
	}
	os.WriteFile(settingsPath(), []byte(`{"other_project":"x"}`), 0o600)
	settingsNow = nil
	if settings() != defaultSettings() {
		t.Fatal("a broken file is used")
	}
	// one from before the chat compacted itself
	os.WriteFile(settingsPath(), []byte(`{"new_task":"ask","long_from":200000,"push_text":false}`), 0o600)
	settingsNow = nil
	if s := settings(); s.CompactAt != 200_000 || s.PushText {
		t.Fatalf("%+v", s)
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
