package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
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
	if !reflect.DeepEqual(settings(), defaultSettings()) {
		t.Fatalf("%+v", settings())
	}
	s := patch(t, `{"push_done":false,"model":"default"}`)
	if s.PushDone || s.Model != "" {
		t.Fatalf("%+v", s)
	}
	settingsNow = nil // a restart
	if !reflect.DeepEqual(settings(), s) {
		t.Fatalf("%+v", settings())
	}
	for _, bad := range []string{`{"model":"cx:"}`, `{"model":"--x"}`, `[`} {
		if status, _ := patchSettings(json.RawMessage(bad)); status != 400 {
			t.Fatalf("%s: %d", bad, status)
		}
	}
	if !reflect.DeepEqual(settings(), s) {
		t.Fatal("a refused change stayed")
	}
	os.WriteFile(settingsPath(), []byte(`{"model":"--x"}`), 0o600)
	settingsNow = nil
	if !reflect.DeepEqual(settings(), defaultSettings()) {
		t.Fatal("a broken file is used")
	}
}

// Settings that are gone, all of them switched away from what holds now: nothing comes of them, neither in an old file nor from an
// app of before, and the next change leaves none in the file.
func TestGoneSettings(t *testing.T) {
	emptyState(t)
	const gone = `"new_task":"ask","long_from":1,"compact_at":0,"other_project":"here","work_tasks":false,"quick_replies":false,"language":"english",
		"push_answers":false,"push_waiting":false,"push_text":false,"push_task_done":false,"push_task_blocked":false,"push_task_stop":false`
	os.WriteFile(settingsPath(), []byte(`{`+gone+`,"model":"cx:gpt-6-luna"}`), 0o600)
	settingsNow = nil
	want := defaultSettings()
	want.Model = "cx:gpt-6-luna"
	if s := settings(); !reflect.DeepEqual(s, want) {
		t.Fatalf("%+v", s)
	}
	if s := patch(t, `{`+gone+`}`); !reflect.DeepEqual(s, want) {
		t.Fatalf("%+v", s)
	}
	data, _ := os.ReadFile(settingsPath())
	if strings.Contains(string(data), "work_tasks") || strings.Contains(string(data), "push_text") {
		t.Fatal(string(data))
	}
	c := testChat(t, "gone")
	c.meta.Engine = engineCodex
	if s := c.cxInstructions(); !strings.Contains(s, workPrompt[:60]) || !strings.Contains(s, "→ Yes, at night") || !strings.Contains(s, "Always respond in the language the user writes in.") {
		t.Fatal(s)
	}
	if c.compactFrom() != 200_000 {
		t.Fatal(c.compactFrom())
	}
}

// The one about notifications: what's finished may be left out, what waits for the user or went wrong never.
func TestPushDone(t *testing.T) {
	emptyState(t)
	var got []pushNote
	onNotify.Store(new(func(n pushNote) { got = append(got, n) }))
	t.Cleanup(func() { onNotify.Store(nil) })
	c := testChat(t, "push-done")
	all := func() string {
		got = nil
		notifyIf(false, pushNote{Chat: c.meta.ID, Title: "answer"})
		notifyIf(true, pushNote{Chat: c.meta.ID, Title: "question"})
		for _, how := range []string{"done", "blocked", "wait", "stop"} {
			c.notifyTask(how, Todo{ID: how, Title: "a"}, how, how)
		}
		var out []string
		for _, n := range got {
			out = append(out, lastWord(n.Title))
		}
		return strings.Join(out, " ")
	}
	if s := all(); s != "answer question finished you wait stopped" {
		t.Fatal(s)
	}
	patch(t, `{"push_done":false}`)
	if s := all(); s != "question you wait stopped" {
		t.Fatal(s)
	}
}

func lastWord(s string) string { w := strings.Fields(s); return w[len(w)-1] }

// A chat that was told otherwise by the settings of before hears once that the rules hold again, and not before a command.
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
	const note = "Changed in the app"
	if s := say("first"); strings.Contains(s, note) {
		t.Fatal(s)
	}
	c.mu.Lock()
	c.meta.Told = choices{Here: true, Plain: true, Work: true}
	c.mu.Unlock()
	if s := say("/context"); strings.Contains(s, note) {
		t.Fatal("before a command: " + s)
	}
	if s := say("second"); !strings.Contains(s, "offer to move it again") || !strings.Contains(s, "becomes tasks again") || !strings.Contains(s, "Quick replies are on again") {
		t.Fatal(s)
	}
	if s := say("third"); strings.Contains(s, note) {
		t.Fatal("told twice: " + s)
	}
}

// Claude is told the language at its start.
func TestLanguage(t *testing.T) {
	sent := focusSetup(t)
	dir := filepath.Dir(sent)
	os.WriteFile(filepath.Join(dir, "claude"), []byte("#!/bin/sh\necho \"$@\" >> '"+dir+"/args'\nexec cat >> '"+sent+"'\n"), 0o755)
	c := addChat("aaaaaaaa-2222-4333-8444-666666666666", "one")
	if status, resp := c.send(messageIn{Text: "first"}); status != 200 {
		t.Fatal(resp)
	}
	waitFor(t, "its arguments", func() bool {
		args, _ := os.ReadFile(filepath.Join(dir, "args"))
		return strings.Contains(string(args), `--settings {"language":"the language the user writes in"}`)
	})
}
