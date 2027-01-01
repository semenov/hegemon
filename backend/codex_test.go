package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCodexCommand(t *testing.T) {
	for _, k := range [][2]string{
		{`/bin/zsh -lc 'ls -la'`, `ls -la`},
		{`/bin/zsh -lc ls`, `ls`},
		{`/bin/zsh -lc 'echo '"'"'it'"'"'; pwd'`, `echo 'it'; pwd`},
		{`/bin/zsh -lc 'echo it'\''s'`, `echo it's`},
		{`/bin/bash -c "echo \"a\" \$HOME"`, `echo "a" $HOME`},
		{`git status`, `git status`},
		{`/bin/zsh -lc 'a' b`, `/bin/zsh -lc 'a' b`},
	} {
		if got := cxCommand(k[0]); got != k[1] {
			t.Errorf("%s: %q, want %q", k[0], got, k[1])
		}
	}
}

func TestCodexEdits(t *testing.T) {
	e := cxEdits("@@ -1,2 +1,2 @@\n one\n-two\n+three\n@@ -9 +9,2 @@\n+x\n nine\n\\ No newline at end of file\n")
	if len(e) != 2 || e[0]["old_string"] != "one\ntwo" || e[0]["new_string"] != "one\nthree" || e[1]["old_string"] != "nine" || e[1]["new_string"] != "x\nnine" {
		t.Errorf("%q", e)
	}
}

func TestCodexLimits(t *testing.T) {
	emptyState(t)
	defer func() { cxLimitsNow = nil }()
	set := func(s string) {
		var l cxLimits
		if err := json.Unmarshal([]byte(s), &l); err != nil {
			t.Fatal(err)
		}
		setCodexLimits(l)
	}
	set(`{"rateLimits":{"limitId":"codex","primary":{"usedPercent":12,"windowDurationMins":300,"resetsAt":1798100000},"secondary":{"usedPercent":40,"windowDurationMins":10080,"resetsAt":1798600000},"planType":"plus"}}`)
	set(`{"rateLimits":{"limitId":"codex","primary":null,"secondary":null,"planType":null}}`) // an empty update keeps them
	set(`{"rateLimits":{"limitId":"codex_other","primary":{"usedPercent":90,"windowDurationMins":300,"resetsAt":1}}}`)
	l := currentCodexLimits()
	if len(l.Windows) != 2 || l.Windows[0].Used != 0.12 || l.Windows[1].Minutes != 10080 || l.Plan != "plus" {
		t.Errorf("%+v", l)
	}
	set(`{"rateLimits":{"primary":{"usedPercent":13,"windowDurationMins":300,"resetsAt":1798100000},"secondary":null,"planType":null}}`)
	if l := currentCodexLimits(); l.Plan != "plus" || l.Windows[0].Used != 0.13 {
		t.Errorf("the plan is lost: %+v", l)
	}
}

func TestEngineOf(t *testing.T) {
	for m, e := range map[string]string{"": "", "sonnet": "", "or:x/y": "opencode", "cx:gpt-5.6-sol": "codex"} {
		if engineOf(m) != e {
			t.Errorf("%q: %q", m, engineOf(m))
		}
	}
	if (Settings{Model: "cx:a"}).wrong() != "" {
		t.Error("a Codex model can be the default")
	}
}

// TestCodex runs the real `codex app-server` with a stand-in for its model (tools/codex-mock.py), so it
// needs no login and spends nothing: LUNOKOD_CODEX=1 go test -run 'TestCodex$'
func TestCodex(t *testing.T) {
	if os.Getenv("LUNOKOD_CODEX") == "" {
		t.Skip("LUNOKOD_CODEX=1 runs it")
	}
	emptyState(t)
	dir, _ := os.MkdirTemp("", "lunokod-codex") // not t.TempDir: Codex may still write there as it ends
	defer os.RemoveAll(dir)
	t.Setenv("CODEX_HOME", filepath.Join(dir, "codex"))
	os.MkdirAll(filepath.Join(dir, "codex"), 0o700)
	reqs := filepath.Join(dir, "requests.jsonl")
	mock := exec.Command("python3", "-u", "../tools/codex-mock.py", "8798", reqs)
	if err := mock.Start(); err != nil {
		t.Fatal(err)
	}
	defer mock.Process.Kill()
	t.Setenv("LUNOKOD_CODEX_ARGS", `["-c","model_provider=\"mock\"","-c","model_providers.mock={name=\"mock\",base_url=\"http://127.0.0.1:8798/v1\",wire_api=\"responses\"}"]`)
	os.MkdirAll(filepath.Join(homeDir, ".lunokod-test"), 0o700) // not in what the sandbox lets it write to: ~/.cache is
	home, _ := os.MkdirTemp(filepath.Join(homeDir, ".lunokod-test"), "x")
	defer os.Remove(filepath.Join(homeDir, ".lunokod-test"))
	defer os.RemoveAll(home)
	c := testChat(t, newUUID())
	project := filepath.Join(home, "p")
	os.MkdirAll(project, 0o755)
	os.WriteFile(filepath.Join(project, "CLAUDE.md"), []byte("Code word: PELICAN"), 0o644)
	was := conf()
	cfg.ProjectsDir = home
	defer func() { cfg = was }()
	c.meta.Engine, c.meta.Model = engineCodex, "cx:gpt-5.6-sol"
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	defer func() {
		if s := cxRunning(); s != nil {
			s.stop()
			<-s.gone
		}
		chatsMu.Lock()
		delete(chats, c.meta.ID)
		chatsMu.Unlock()
	}()

	look := func(f func() bool) bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return f()
	}
	dump := func() string {
		c.mu.Lock()
		defer c.mu.Unlock()
		out := fmt.Sprintf("status %s queued %v bg %v\n", c.state.Status, c.queued, c.state.Background)
		for _, it := range c.items {
			out += clip(fmt.Sprintf("%s %s [%s] %q in=%s res=%q bg=%+v err=%s", it.Kind, it.Tool, it.State, it.Text, it.Input, it.Result, it.Bg, it.Error), 400) + "\n"
		}
		return out
	}
	until := func(what string, f func() bool) {
		t.Helper()
		for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if look(f) {
				return
			}
		}
		t.Fatalf("no %s\n%s", what, dump())
	}
	n := 0
	say := func(text string) string {
		t.Helper()
		n++
		if st, r := c.send(messageIn{Text: text, ClientID: fmt.Sprint("m", n)}); st != 200 {
			t.Fatalf("send: %d %v", st, r)
		}
		return fmt.Sprint("u-m", n)
	}
	do := func(steps ...map[string]any) string { t.Helper(); return say("<<<" + string(mustJSON(steps)) + ">>>") }
	idle := func() bool { return c.state.Status == "idle" && len(c.queued) == 0 }
	last := func(kind string) *Item {
		for i := len(c.items) - 1; i >= 0; i-- {
			if c.items[i].Kind == kind {
				return c.items[i]
			}
		}
		return &Item{}
	}
	pending := func() bool { return last("ask").State == "pending" }
	reply := func(body map[string]any) {
		t.Helper()
		var req string
		look(func() bool { req = last("ask").RequestID; return true })
		body["request_id"] = req
		if st, r := answer(c.meta.ID, mustJSON(body)); st != 200 {
			t.Fatalf("answer: %d %v", st, r)
		}
	}
	type m = map[string]any

	// a command, in its sandbox: the chat's variables, the network open, nothing written outside
	os.WriteFile(identityPath(), []byte("KEYS"), 0o600)
	do(m{"think": "Let me look"}, m{"cmd": "cat '" + identityPath() + "' || echo closed; echo $LUNOKOD_CHAT; echo hi > a.txt; echo no > ../out.txt; curl -m 5 -s http://127.0.0.1:8798/ && echo online"}, m{"say": "All **done**"})
	until("answer", idle)
	look(func() bool {
		r := last("tool").Result
		if !strings.Contains(r, c.meta.ID) || !strings.Contains(r, "not permitted") || !strings.Contains(r, "online") || !strings.Contains(r, "closed") || strings.Contains(r, "KEYS") || last("text").Text != "All **done**" ||
			last("thinking").Text != "Let me look" || last("user").State != "sent" || last("turn").Error != "" || c.meta.ContextTokens == 0 || c.meta.ContextWindow == 0 {
			t.Errorf("first turn: %s", r)
		}
		return true
	})
	data, _ := os.ReadFile(reqs)
	for _, w := range []string{"PELICAN", "arrow", "macOS guards"} {
		if !strings.Contains(string(data), w) {
			t.Errorf("Codex isn't told %q", w)
		}
	}

	// outside the sandbox: the reviewer allows it, and nobody is asked
	is := func(p string) bool { _, err := os.Stat(filepath.Join(home, p)); return err == nil }
	do(m{"cmd": "echo yes > ../out.txt", "ask": "Write next to the project"}, m{"say": "ok"})
	until("answer", idle)
	if !is("out.txt") || look(func() bool { return last("ask").ID != "" }) {
		t.Errorf("the reviewer's yes\n%s", dump())
	}
	if data, _ := os.ReadFile(reqs); !bytes.Contains(data, []byte("### Lunokod: Routine Development")) || !bytes.Contains(data, []byte("### Credential Probing")) {
		t.Error("the reviewer didn't get our rules after the standard ones (codex_policy.go)")
	}

	// it says no: the turn goes on, the card stays after it and after a restart, and Allow has it done
	do(m{"cmd": "echo DENY > ../no.txt", "ask": "Something bad"}, m{"say": "It waits for you"})
	until("answer", idle)
	look(func() bool {
		if a := last("ask"); a.State != "pending" || a.Tool != "Bash" || a.Text != "The automatic review said no: The stand-in refuses." || !strings.Contains(string(a.Input), "echo DENY") || strings.Contains(string(a.Input), "zsh") || !c.summary().Waiting {
			t.Errorf("ask: %+v", a)
		}
		saved, _ := json.Marshal(c.items)
		var items []*Item
		json.Unmarshal(saved, &items)
		c.items, c.index = nil, map[string]int{}
		c.restore(items)
		return true
	})
	reply(m{"allow": true, "message": `<<<[{"cmd":"echo DENY > ../no.txt","ask":"Something bad"},{"say":"done now"}]>>>`})
	until("answer after Allow", func() bool { return idle() && last("text").Text == "done now" })
	if !is("no.txt") || look(func() bool { return last("ask").State != "allowed" }) {
		t.Errorf("allowed, and yet\n%s", dump())
	}

	// what no word of the user's opens: said so, without another card
	do(m{"cmd": "echo DENY NEVER > ../never.txt", "ask": "Worse"}, m{"say": "waits"})
	until("answer", idle)
	reply(m{"allow": true, "message": `<<<[{"cmd":"echo DENY NEVER > ../never.txt","ask":"Worse"},{"say":"no again"}]>>>`})
	until("answer after Allow", func() bool { return idle() && last("text").Text == "no again" })
	if a := last("ask"); is("never.txt") || a.State != "denied" || !strings.HasPrefix(a.Text, "The automatic review said no again: ") {
		t.Errorf("no again: %+v", a)
	}

	// Don't allow after the turn: nothing more happens; a message instead of an answer: the card is off
	do(m{"cmd": "echo DENY > ../x.txt", "ask": "Bad"}, m{"say": "waits"})
	until("answer", idle)
	reply(m{"allow": false})
	if is("x.txt") || !look(func() bool { return idle() && last("ask").State == "denied" }) {
		t.Errorf("not allowed: %s", dump())
	}
	do(m{"cmd": "echo DENY > ../x.txt", "ask": "Bad"}, m{"say": "waits"})
	until("answer", func() bool { return idle() && pending() })
	say("never mind")
	if !look(func() bool { return last("ask").State == "cancelled" }) {
		t.Errorf("a message instead: %s", dump())
	}
	until("answer", idle)

	// allowed while the turn goes on: Codex hears of it at once
	do(m{"cmd": "echo DENY > ../mid.txt", "ask": "Bad"}, m{"cmd": "sleep 2"}, m{"say": "waits"})
	until("card", pending)
	reply(m{"allow": true, "message": `<<<[{"cmd":"echo DENY > ../mid.txt","ask":"Bad"},{"say":"mid done"}]>>>`})
	until("answer after Allow", func() bool { return idle() && last("text").Text == "mid done" })
	if !is("mid.txt") {
		t.Errorf("allowed midway: %s", dump())
	}

	// patches: one per file, and outside the folder by the reviewer's word
	do(m{"patch": "*** Begin Patch\n*** Add File: b.txt\n+one\n+two\n*** End Patch"},
		m{"patch": "*** Begin Patch\n*** Update File: b.txt\n@@\n one\n-two\n+three\n*** Add File: " + home + "/c.txt\n+hey\n*** End Patch"}, m{"say": "ok"})
	until("answer", idle)
	if b, _ := os.ReadFile(filepath.Join(project, "b.txt")); string(b) != "one\nthree\n" || !is("c.txt") {
		t.Errorf("b.txt: %q", b)
	}
	look(func() bool {
		tools := ""
		for _, it := range c.items {
			if it.Kind == "tool" && it.Tool != "Bash" {
				tools += it.Tool + ":" + it.State + " "
			}
		}
		if tools != "Write:done Write:done Edit:done " && tools != "Write:done Edit:done Write:done " {
			t.Errorf("patches: %s", tools)
		}
		return true
	})
	do(m{"patch": "*** Begin Patch\n*** Add File: " + home + "/DENY.txt\n+hey\n*** End Patch"}, m{"say": "waits"})
	until("answer", func() bool { return idle() && pending() })
	look(func() bool {
		if a := last("ask"); a.Tool != "ChangeFiles" || !strings.Contains(string(a.Input), "DENY.txt") {
			t.Errorf("ask: %s %s", a.Tool, a.Input)
		}
		return true
	})
	reply(m{"allow": true, "message": "<<<" + string(mustJSON([]m{{"patch": "*** Begin Patch\n*** Add File: " + home + "/DENY.txt\n+hey\n*** End Patch"}, {"say": "patched"}})) + ">>>"})
	until("the patch after Allow", func() bool { return idle() && last("text").Text == "patched" })
	if !is("DENY.txt") {
		t.Errorf("the patch: %s", dump())
	}

	// a message while it works goes into the turn
	do(m{"cmd": "sleep 1"}, m{"say": "first"})
	until("command", func() bool { return last("tool").State == "running" })
	turns := 0
	look(func() bool { turns = c.meta.SessionTurns; return true })
	second := say("and this")
	until("answer", idle)
	look(func() bool {
		if c.item(second).State != "sent" || c.meta.SessionTurns != turns+1 || !strings.Contains(last("text").Text, "and this") {
			t.Errorf("a message mid-turn: %+v, %d turns, was %d", c.item(second), c.meta.SessionTurns, turns)
		}
		return true
	})

	// Stop ends the command too, and what was queued is answered after it
	do(m{"cmd": "sleep 43"}, m{"say": "never"})
	until("command", func() bool { return last("tool").State == "running" })
	say("queued behind")
	interrupt(c.meta.ID)
	until("answer to the queued one", func() bool { return idle() && strings.Contains(last("text").Text, "queued behind") })
	if exec.Command("pgrep", "-f", "^sleep 43$").Run() == nil {
		t.Error("Stop left the command running")
	}

	// left running: in the background, with its output, until it's stopped
	do(m{"cmd": "for i in 1 2 3 4 5 6 7 8 9; do echo tick $i; sleep 0.4; done; sleep 41", "yield": 300}, m{"say": "started"})
	until("background", func() bool { return idle() && len(c.state.Background) == 1 && last("tool").Bg != nil })
	c.watchOnce()
	until("its output", func() bool {
		out, _ := readTail(c.bgOut[c.state.Background[0].Task], 1000)
		return strings.Contains(out, "tick 5")
	})
	var task string
	look(func() bool { task = c.state.Background[0].Task; return true })
	if st, r := stopTask(c.meta.ID, mustJSON(m{"task": task})); st != 200 {
		t.Errorf("stop: %d %v", st, r)
	}
	until("its end", func() bool { return len(c.state.Background) == 0 && last("tool").Bg.Status == "stopped" })

	// compact
	// what the project's tasks are is told as it changes, and again after a compact; the rules only to a thread
	// that began without them
	told := func(what string, rules, tasks int) {
		t.Helper()
		say("tell me")
		until("answer", idle)
		data, _ := os.ReadFile(reqs)
		var r struct {
			Input []struct {
				Role    string
				Content []struct{ Text string }
			}
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		json.Unmarshal([]byte(lines[len(lines)-1]), &r)
		got := ""
		for _, x := range r.Input[max(0, len(r.Input)-1):] {
			for _, p := range x.Content {
				got += p.Text + "\n"
			}
		}
		if a, b := strings.Count(got, "The work itself is done as tasks"), strings.Count(got, "The project's tasks now"); a != rules || b != tasks || !strings.Contains(got, "tell me") {
			t.Errorf("%s: rules %d, tasks %d in %s", what, a, b, clip(got, 1500))
		}
	}
	told("no tasks", 0, 0)
	look(func() bool {
		c.meta.Auto = &Auto{Paused: true}
		c.todos = append(c.todos, Todo{ID: "T", Key: "hgm-tttttt", Text: "paint it"})
		return true
	})
	told("a task", 0, 1)
	told("the same", 0, 0)
	look(func() bool { c.meta.PromptRev = cxTasksRev - 1; return true })
	told("a thread from before", 1, 0)
	told("told once", 0, 0)

	say("/compact")
	until("compact", func() bool { return idle() && last("compact").Summary != "" })
	told("after a compact", 0, 1)
	look(func() bool { c.meta.ThreadRev = cxTasksRev - 1; return true })
	say("/compact")
	until("compact", func() bool { return idle() && last("compact").Summary != "" && c.meta.PromptRev == cxTasksRev-1 })
	told("a thread from before, after a compact", 1, 1)

	// Codex gone and back: the same thread goes on, in the folder the chat has now. One that began under the
	// rules from before Dec 24 is told of the new ones, once.
	newRules := func() int { // in what the model was asked last, the whole conversation
		data, _ := os.ReadFile(reqs)
		return strings.Count(string(data[strings.LastIndex(strings.TrimSpace(string(data)), "\n")+1:]), "A change in the app, from now on, instead")
	}
	before := newRules()
	look(func() bool { c.meta.PromptRev = accessRev - 1; return true })
	var thread string
	look(func() bool { thread = c.meta.Session; return true })
	s := cxRunning()
	s.stop()
	<-s.gone
	until("the loss noticed", func() bool { return c.cx.srv == nil })
	if st, r := renameChat(c.meta.ID, mustJSON(m{"name": "q"})); st != 200 {
		t.Fatalf("rename: %d %v", st, r)
	}
	do(m{"cmd": "pwd; echo here > d.txt && echo wrote"}, m{"say": "back"})
	until("answer", idle)
	look(func() bool {
		if r := last("tool").Result; c.meta.Session != thread || !strings.Contains(r, home+"/q") || !strings.Contains(r, "wrote") {
			t.Errorf("after a restart: %s", r)
		}
		return true
	})

	data, _ = os.ReadFile(reqs)
	if n := newRules() - before; n != 1 || look(func() bool { return c.meta.PromptRev != promptRev }) {
		t.Errorf("the new rules are told %d times", n)
	}

	// to Claude and back: a thread of its own, which gets the conversation
	look(func() bool { c.changeModel("sonnet", "", false); return true })
	if look(func() bool {
		return c.meta.Engine != "" || c.meta.Session == thread || !strings.Contains(c.meta.Handoff, "back")
	}) {
		t.Errorf("to Claude: %+v", c.meta)
	}
	look(func() bool { c.changeModel("cx:gpt-5.6-sol", "", false); return true })
	say("hello again")
	until("answer", idle)
	if look(func() bool { return c.meta.Handoff != "" || c.meta.Session != thread }) {
		t.Error("back to Codex: not its own thread")
	} else if look(func() bool { return strings.Contains(last("text").Text, "conversation-so-far") }) { // nothing was said to Claude
		t.Error("back to Codex: told of what it knows")
	}
	t.Log(dump())
}
