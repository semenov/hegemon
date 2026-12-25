package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAntigravityShown(t *testing.T) {
	for _, k := range []struct {
		raw    string
		coming bool
		want   string
	}{
		{"[a.go](file:///p/a.go#L1-L2) and [b](file:///p/b.go).", false, "[a.go](/p/a.go) and [b](/p/b.go)."},
		{"see [a.go](file:///p/a", true, "see [a.go"},
		{"see [a.go](fi", true, "see [a.go"},
		{"see [a.go]", true, "see [a.go"},
		{"see [a.go](https://x", true, "see [a.go](https://x"},
		{"[ф](file:///p/%D1%84.go)", false, "[ф](/p/ф.go)"},
		{"[s](file:///p/a%20b.go)", false, "[s](/p/a%20b.go)"},
		{"a[0] = 1", true, "a[0] = 1"},
	} {
		if got := agShown(k.raw, k.coming); got != k.want {
			t.Errorf("%q: %q, want %q", k.raw, got, k.want)
		}
	}
}

func TestAntigravitySteps(t *testing.T) {
	step := func(s string) *agUpdate {
		u := &agUpdate{}
		if err := json.Unmarshal([]byte(s), u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	for _, k := range [][3]string{
		{`{"kind":"execute","rawInput":{"CommandLine":"git status","toolSummary":"Check git status"}}`, "Bash", `{"command":"git status","description":"Check git status"}`},
		{`{"kind":"edit","rawInput":{"Path":"/p/a","Target":"x","Replacement":"y"}}`, "Edit", `{"file_path":"/p/a","new_string":"y","old_string":"x"}`},
		{`{"kind":"edit","content":[{"type":"diff","path":"/p/a","oldText":"1\n2\n3\n4\n5\n","newText":"1\n2\nx\n4\n5\n"}]}`, "Edit", `{"file_path":"/p/a","new_string":"2\nx\n4","old_string":"2\n3\n4"}`},
		{`{"kind":"edit","content":[{"type":"diff","path":"/p/a","newText":"new\n"}]}`, "Write", `{"content":"new\n","file_path":"/p/a"}`},
		{`{"name":"update_steps","kind":"other","rawInput":{"steps":[{"status":"done","title":"Look"},{"status":"in_progress","title":"Do"}]}}`, "TodoWrite", `{"todos":[{"content":"Look","status":"completed"},{"content":"Do","status":"in_progress"}]}`},
		{`{"kind":"read","locations":[{"path":"/p/a"}]}`, "Read", `{"file_path":"/p/a"}`},
	} {
		tool, in := step(k[0]).tool()
		if got := string(mustJSON(in)); tool != k[1] || got != k[2] {
			t.Errorf("%s: %s %s", k[0], tool, got)
		}
	}
	for in, want := range map[string]string{
		"Command exited with code 0.\n\nCommand output:\nok\r\n":                                                                                               "ok",
		"Command exited with code 0.\n\nNo output from the command.":                                                                                           "",
		"Duration: 15s\nCommand exited with code 0.\n\nCommand output:\nlate\r\n":                                                                              "late",
		"Command exited with code 128.\n\nThere were sandbox errors that may help. You can request explicit user permission.\n\nCommand output:\nfatal: x\r\n": "fatal: x",
	} {
		if got := step(`{"rawOutput":` + string(mustJSON(map[string]any{"output": in, "exit_code": 0})) + `}`).result(); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
	if got := step(`{"rawOutput":{"output":"Command exited with code 2.\n\nCommand output:\nbad\r\n","exit_code":2}}`).result(); got != "Exit code 2\nbad" {
		t.Errorf("%q", got)
	}
}

func TestAntigravityForm(t *testing.T) {
	fields, _ := agQuestions([]byte(`{"requestedSchema":{"properties":{"q1":{"type":"string","title":"Which?","oneOf":[{"const":"1","title":"red"},{"const":"2","title":"green"}]},"q1_other":{"type":"string"},
		"q2":{"type":"array","title":"What else?","items":{"oneOf":[{"const":"1","title":"a"},{"const":"2","title":"b"}]}}}}}`))
	if len(fields) != 2 {
		t.Fatalf("%+v", fields)
	}
	for _, k := range []struct {
		in   map[string]string
		want string
	}{
		{map[string]string{"Which?": "green", "What else?": "a, b"}, `{"q1":"2","q2":["1","2"]}`},
		{map[string]string{"Which?": "a bit of both"}, `{"q1_other":"a bit of both"}`},
	} {
		if got := string(mustJSON(agForm(fields, k.in))); got != k.want {
			t.Errorf("%v: %s", k.in, got)
		}
	}
}

func TestAntigravityLimits(t *testing.T) {
	// as agy 1.6.4 gives it
	l := parseAgyUsage([]byte(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Gemini Models","buckets":[{"id":"gemini-weekly","name":"Weekly Limit Remaining","window":"weekly","remaining_fraction":0.75,"reset_time":"2026-12-31T14:46:40Z"}]}]}}}`))
	if l == nil || len(l.Windows) != 1 || l.Windows[0].Used != 0.25 || l.Windows[0].Minutes != 10080 || l.Windows[0].Resets != 1798728400 {
		t.Errorf("%+v", l)
	}
	// a paid plan
	l = parseAgyUsage([]byte(`{"command":{"data":{"groups":[
		{"name":"Claude and GPT models","buckets":[{"id":"3p-weekly","window":"weekly","remaining_fraction":0.98},{"id":"3p-5h","window":"5h","remaining_fraction":0.96}]},
		{"name":"Gemini Models","buckets":[{"id":"gemini-weekly","window":"weekly","remaining_fraction":0.5},{"id":"gemini-5h","window":"5h","remaining_fraction":0.25}]}]}}}`))
	got := ""
	for _, w := range l.Windows {
		got += fmt.Sprintf("%s %d %.2f, ", w.Group, w.Minutes, w.Used)
	}
	if got != "gemini 300 0.75, gemini 10080 0.50, others 300 0.04, others 10080 0.02, " {
		t.Error(got)
	}
	if parseAgyUsage([]byte("Not signed in")) != nil {
		t.Error("limits out of nothing")
	}
	ms := parseAgyModels("Fetching available models...\ngemini-helium-high\tGemini Helium (High)\n")
	if len(ms) != 1 || ms[0].Value != "ag:gemini-helium-high" || ms[0].Name != "Gemini Helium (High)" || engineOf(ms[0].Value) != engineAntigravity {
		t.Errorf("%+v", ms)
	}
	for text, want := range map[string]string{
		"Authentication required":                           agSignedOut,
		"You have exhausted your quota for this model":      agLimitText,
		"This account was disabled for violating the Terms": agClosedText + "This account was disabled for violating the Terms",
		"connection reset":                                  "connection reset",
	} {
		if got := agError(errors.New(text)); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
	if agError(cxError{Code: -32000, Message: "x"}) != agSignedOut || noUseTrying(agSignedOut) != agTaskSignedOut || noUseTrying(agClosedText+"x") == "" {
		t.Error("what the user has to see to isn't told")
	}
}

// agRig is a project on a stand-in for `agy` (tools/agy-mock.py): its chat, its folder, and the file of all
// that was sent there.
func agRig(t *testing.T) (c *Chat, project, sent string) {
	emptyState(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)
	mock, _ := filepath.Abs("../tools/agy-mock.py")
	os.Symlink(mock, filepath.Join(bin, "agy"))
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "hegemon"), ".").CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	sent = filepath.Join(dir, "sent.jsonl")
	t.Setenv("AGY_MOCK_LOG", sent)
	project = filepath.Join(dir, "p")
	os.MkdirAll(project, 0o755)
	was := conf()
	cfg.ProjectsDir = dir
	agModelsList, agLimitsNow = nil, nil
	agHalted.Store(false)
	go serveLocal(socketPath())
	go serveMail()
	c = testChat(t, newUUID())
	c.meta.Project, c.meta.Model, c.meta.Engine = "p", "ag:gemini-helium-high", engineAntigravity
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	id := c.meta.ID
	t.Cleanup(func() {
		for _, x := range append(openRooms(), append(allChats(), c)...) { // after a restart c is another
			x.mu.Lock()
			p := x.ag.p
			x.agClose()
			x.mu.Unlock()
			if p != nil {
				<-p.gone
			}
		}
		cfg = was
		agModelsList, agLimitsNow = nil, nil
		agHalted.Store(false)
		chatsMu.Lock()
		delete(chats, id)
		chatsMu.Unlock()
	})
	return c, project, sent
}

func agDump(c *Chat) string {
	out := c.state.Status + " " + c.state.Activity + "\n"
	for _, it := range c.items {
		out += clip(fmt.Sprintf("%s %s [%s] %q in=%s res=%q err=%s %s", it.Kind, it.Tool, it.State, it.Text, it.Input, it.Result, it.Error, it.Answer), 400) + "\n"
	}
	return out
}

func agWait(t *testing.T, c *Chat, what string, f func() bool) {
	t.Helper()
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		c.mu.Lock()
		ok := f()
		c.mu.Unlock()
		if ok {
			return
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t.Fatalf("%s never came:\n%s", what, agDump(c))
}

func TestAntigravity(t *testing.T) {
	c, project, sent := agRig(t)
	type m = map[string]any
	say := func(text string, steps ...m) {
		t.Helper()
		if len(steps) > 0 {
			text += " <<<" + string(mustJSON(steps)) + ">>>"
		}
		if status, resp := c.send(messageIn{Text: text}); status != 200 {
			t.Fatalf("%d %v", status, resp)
		}
	}
	idle := func() bool { return c.state.Status == "idle" }
	last := func(kind string) *Item {
		for i := len(c.items) - 1; i >= 0; i-- {
			if c.items[i].Kind == kind {
				return c.items[i]
			}
		}
		return &Item{}
	}
	os.WriteFile(filepath.Join(project, "a.txt"), []byte("one\ntwo\n"), 0o644)

	say("Look", m{"say": "Looking at [a](file:///x/a.txt#L1)."}, m{"cmd": "cat a.txt; echo $HEGEMON_CHAT"}, m{"edit": "a.txt", "to": "one\nthree\n"}, m{"say": "Done"})
	agWait(t, c, "the first answer", idle)
	c.mu.Lock()
	var got []string
	for _, it := range c.items {
		got = append(got, it.Kind+" "+it.Tool+" "+it.State+" "+it.Text+it.Result)
	}
	want := []string{"text  done Looking at [a](/x/a.txt).", "tool Bash done one\ntwo\n" + c.meta.ID, "tool Edit done ", "text  done Done"}
	if s := strings.Join(got, "|"); !strings.Contains(s, strings.Join(want, "|")) || c.meta.ContextTokens != 1234 || last("tool").Tool != "Edit" {
		t.Errorf("%s\n%s", s, agDump(c))
	}
	session := c.meta.Session
	c.mu.Unlock()

	// A step the review leaves to the user: allowed, then not.
	for _, allow := range []bool{true, false} {
		say("Go", m{"cmd": "echo asked", "ask": 1}, m{"say": "after"})
		agWait(t, c, "the card", func() bool { return c.state.Status == "waiting" })
		c.mu.Lock()
		req := last("ask").RequestID
		c.mu.Unlock()
		if status, resp := answer(c.meta.ID, mustJSON(m{"request_id": req, "allow": allow, "message": "too soon"})); status != 200 {
			t.Fatal(resp)
		}
		agWait(t, c, "the turn after the card", idle)
		c.mu.Lock()
		if a := last("ask"); allow && (a.State != "allowed" || last("tool").Result != "asked") || !allow && (a.State != "denied" || last("tool").State != "error" || !strings.Contains(last("text").Text, "You said")) {
			t.Errorf("allow %v:\n%s", allow, agDump(c))
		}
		c.mu.Unlock()
	}
	if data, _ := os.ReadFile(sent); !strings.Contains(string(data), "and why: too soon") {
		t.Error("why not wasn't passed on")
	}

	say("Ask me", m{"question": "Which?", "options": []string{"red", "green"}})
	agWait(t, c, "the question", func() bool { return c.state.Status == "waiting" })
	c.mu.Lock()
	req := last("ask").RequestID
	c.mu.Unlock()
	answer(c.meta.ID, mustJSON(m{"request_id": req, "allow": true, "answers": map[string]string{"Which?": "green"}}))
	agWait(t, c, "the turn after the question", idle)
	c.mu.Lock()
	if !strings.Contains(last("text").Text, `"q1": "2"`) {
		t.Errorf("the answer:\n%s", agDump(c))
	}
	c.mu.Unlock()

	// A message into the turn, and Stop.
	say("Wait", m{"sleep": 10})
	say("And this")
	agWait(t, c, "the second message taken", func() bool { return len(c.queued) == 0 && c.busy() })
	interrupt(c.meta.ID)
	agWait(t, c, "Stop", idle)
	c.mu.Lock()
	if last("notice").Text != "Interrupted" {
		t.Errorf("no word on Stop:\n%s", agDump(c))
	}
	c.mu.Unlock()

	say("Busy", m{"busy": 5}, m{"say": "Here"})
	agWait(t, c, "word of the full servers", func() bool { return strings.Contains(c.state.Activity, "servers are full") })
	agWait(t, c, "the answer after them", idle)
	c.mu.Lock()
	if last("text").Text != "Here" {
		t.Errorf("after the full servers:\n%s", agDump(c))
	}
	c.mu.Unlock()

	say("/compact")
	agWait(t, c, "the compact", func() bool { return idle() && last("compact").Text != "" })
	say("Fail", m{"error": "You have exhausted your quota"})
	agWait(t, c, "the error", func() bool { return idle() && last("turn").Error == agLimitText })

	// The process goes: the session is taken up again; and one that's lost gets the conversation anew.
	c.mu.Lock()
	c.agClose()
	c.mu.Unlock()
	say("Again")
	agWait(t, c, "the answer after a restart", idle)
	c.mu.Lock()
	if c.meta.Session != session {
		t.Error("another session")
	}
	c.agClose()
	c.meta.Session = "lost"
	c.mu.Unlock()
	say("Once more")
	agWait(t, c, "the answer in a new session", idle)
	data, _ := os.ReadFile(sent)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if l := lines[len(lines)-1]; !strings.Contains(l, "conversation-so-far") || !strings.Contains(l, "Again") {
		t.Errorf("a new session without the conversation: %s", clip(l, 600))
	}
	for _, l := range lines {
		if strings.Contains(l, `"session/new"`) && strings.Contains(l, "systemPrompt") {
			t.Error("instructions given to a new session stay in it for good")
		}
		if strings.Contains(l, `"session/resume"`) && !strings.Contains(l, "You work in Hegemon") {
			t.Errorf("a session opened without instructions: %s", clip(l, 300))
		}
	}
	if status, resp := func() (int, any) {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.changeModel("sonnet", "", false)
	}(); status != 200 || c.ag.p != nil || !strings.Contains(c.meta.Handoff, "Once more") {
		t.Errorf("the switch to Claude: %d %v", status, resp)
	}
}

func TestAntigravityTasks(t *testing.T) {
	c, project, sent := agRig(t)
	exec.Command("git", "-C", project, "init", "-q").Run()
	type m = map[string]any
	find := func(id string) Todo {
		for _, l := range [][]Todo{c.todos, c.doneTodos} {
			for _, x := range l {
				if x.ID == id {
					return x
				}
			}
		}
		return Todo{}
	}
	add := func(id string, steps ...m) {
		c.mu.Lock()
		c.todos = append(c.todos, Todo{ID: id, Text: "<<<" + string(mustJSON(steps)) + ">>>", Created: time.Now().UnixMilli(), Auto: true, Model: "ag:gemini-helium-high"})
		c.saveTasks()
		c.mu.Unlock()
		go c.autoStep()
	}
	add("T-a", m{"cmd": "hegemon task step 'Half way'"}, m{"cmd": "curl example.com", "ask": 1}, m{"say": "never"})
	agWait(t, c, "the task under way", func() bool { return find("T-a").Room != "" })
	c.mu.Lock()
	room := getChat(find("T-a").Room)
	c.mu.Unlock()
	agWait(t, room, "the refusal and the word on it", func() bool {
		data, _ := os.ReadFile(sent)
		return strings.Contains(string(data), "This step wasn't allowed: curl example.com")
	})
	needSandbox(t)
	c.mu.Lock() // one that changes nothing: the project is closed, and what the review leaves to the user isn't allowed there either
	c.todos = append(c.todos, Todo{ID: "T-r", Text: `<<<[{"cmd":"echo no > b.txt; echo $(mktemp -d) | wc -l"},{"cmd":"rm -rf ../x","ask":1}]>>>`, Created: time.Now().UnixMilli(), Auto: true, ReadOnly: true, Model: "ag:gemini-helium-high"})
	c.saveTasks()
	c.mu.Unlock()
	go c.autoStep()
	agWait(t, c, "the read-only task under way", func() bool { return find("T-r").Room != "" })
	c.mu.Lock()
	closed := getChat(find("T-r").Room)
	c.mu.Unlock()
	agWait(t, closed, "its refusal", func() bool {
		data, _ := os.ReadFile(sent)
		return strings.Contains(string(data), "This step wasn't allowed: rm -rf ../x") && strings.Contains(string(data), "set BypassSandbox on every command")
	})
	if _, err := os.Stat(filepath.Join(project, "b.txt")); err == nil {
		t.Error("a read-only task wrote in the project")
	}
	add("T-b", m{"cmd": "echo 'All right' | hegemon task done"})
	c.mu.Lock()
	steps := string(mustJSON(find("T-a").Events))
	c.mu.Unlock()
	if !strings.Contains(steps, "Half way") {
		t.Errorf("no step: %s", steps)
	}
	c.mu.Lock()
	id, err := c.claudeAdds(localRequest{Text: "x", Title: "y"}, "chat")
	model := c.modelFor(c.todos[len(c.todos)-1])
	c.mu.Unlock()
	if err != nil || model != c.meta.Model {
		t.Errorf("a chat on Antigravity adds a task for %q (%s, %v)", model, id, err)
	}
	c.mu.Lock()
	for _, k := range []struct{ out, goes string }{{agGemini, "ag:claude-opus-5-5-high"}, {agOthers, "ag:gemini-4-neon-high"}} {
		used := map[string]float64{agGemini: 0.3, agOthers: 0.3}
		used[k.out] = 1
		reset := time.Now().Add(time.Hour).Unix()
		agLimitsNow = &codexLimits{Windows: []codexWindow{{Used: used[agGemini], Resets: reset, Group: agGemini}, {Used: used[agOthers], Resets: reset, Group: agOthers}}}
		for _, model := range []string{"ag:gemini-4-neon-high", "ag:claude-opus-5-5-high"} {
			if c.canRun(Todo{Model: model}) != (model == k.goes) || agRoom(model) != (model == k.goes) {
				t.Errorf("%s is used up: %s", k.out, model)
			}
		}
		if !c.canRun(Todo{Model: "cx:x"}) {
			t.Error("Antigravity's limit holds Codex's tasks")
		}
	}
	c.mu.Unlock()
}

func TestAntigravityRestarts(t *testing.T) {
	c, _, sent := agRig(t)
	(&autoRig{t: t, c: c}).agentRestarts(sent, c.meta.Model, true)
}

// The automatic review couldn't run, Google's servers being full: nobody said no, so the task asks again later.
func TestAntigravityReviewFull(t *testing.T) {
	c, _, sent := agRig(t)
	c.mu.Lock()
	c.todos = append(c.todos, Todo{ID: "T-f", Text: `<<<[{"cmd":"git commit -m x","ask":"full"}]>>>`, Created: time.Now().UnixMilli(), Auto: true, Model: "ag:gemini-helium-high"})
	c.saveTasks()
	c.mu.Unlock()
	go c.autoStep()
	agWait(t, c, "the task under way", func() bool { return len(c.todos) > 0 && c.todos[0].Room != "" })
	c.mu.Lock()
	room := getChat(c.todos[0].Room)
	c.mu.Unlock()
	agWait(t, room, "word that the review couldn't run", func() bool {
		data, _ := os.ReadFile(sent)
		return strings.Contains(string(data), "This step didn't run: git commit -m x") && !strings.Contains(string(data), "This step wasn't allowed")
	})
	room.mu.Lock()
	defer room.mu.Unlock()
	if d := agDump(room); !strings.Contains(d, "It asks again in a minute") {
		t.Errorf("the card doesn't say it:\n%s", d)
	}
}

// A plan is bought: the models and the limits come by themselves, and a task that waited for the old limit goes on.
func TestAntigravityNewPlan(t *testing.T) {
	c, _, _ := agRig(t)
	agModelsList = []modelInfo{{Value: "ag:gemini-old", Name: "Old"}}
	was := modelsRev()
	reset := time.Now().Add(time.Hour)
	agLimitsNow = &codexLimits{Windows: []codexWindow{{Used: 1, Minutes: 10080, Resets: reset.Unix()}}}
	c.mu.Lock()
	c.todos = append(c.todos, Todo{ID: "T-w", Text: `<<<[{"cmd":"echo Done | hegemon task done"}]>>>`, Created: time.Now().UnixMilli(), Auto: true, Model: "ag:gemini-helium-high"})
	c.saveTasks()
	c.mu.Unlock()
	c.autoStep()
	c.mu.Lock()
	if c.todos[0].Running || c.auto().Until == 0 {
		t.Errorf("it doesn't wait for the limit: %+v", c.auto())
	}
	c.mu.Unlock()
	if err := refreshAntigravity(); err != nil {
		t.Fatal(err)
	}
	if modelsRev() == was || antigravityModel() != "ag:gemini-helium-medium" {
		t.Error("the models are still the old ones")
	}
	go c.autoStep()
	agWait(t, c, "the task done on the new plan", func() bool { return len(c.doneTodos) == 1 })
}

// Our Antigravities' settings folder: the user's by links, their hooks beside ours, and theirs left as it was.
func TestAntigravityHome(t *testing.T) {
	needGuardedFolders(t)
	emptyState(t)
	was, command := homeDir, testCommand
	homeDir, testCommand = t.TempDir(), "/opt/it's/hegemon"
	defer func() { homeDir, testCommand = was, command }()
	if home, err := agHome(); home != "" || err != nil {
		t.Fatal("without ~/.gemini:", home, err)
	}
	theirs := filepath.Join(homeDir, ".gemini")
	os.MkdirAll(filepath.Join(theirs, "antigravity-cli", "conversations"), 0o755)
	os.MkdirAll(filepath.Join(theirs, "config"), 0o755)
	write := func(path, text string) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const own = `{"lint":{"PostToolUse":[]}}`
	write(filepath.Join(theirs, "config", "config.json"), "one")
	write(filepath.Join(theirs, "config", "gone.json"), "x")
	write(filepath.Join(theirs, "config", "hooks.json"), own)
	home, err := agHome()
	if err != nil || home == "" {
		t.Fatal(home, err)
	}
	// Antigravity saves over a link, the user adds and removes files: the next start sees to it
	os.Remove(filepath.Join(home, "config", "config.json"))
	write(filepath.Join(home, "config", "config.json"), "stale")
	os.Remove(filepath.Join(theirs, "config", "gone.json"))
	write(filepath.Join(theirs, "GEMINI.md"), "rules")
	write(filepath.Join(home, "antigravity-cli", "conversations", "new"), "kept with theirs")
	if _, err = agHome(); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		filepath.Join(home, "config", "config.json"):                     "one",
		filepath.Join(home, "GEMINI.md"):                                 "rules",
		filepath.Join(theirs, "antigravity-cli", "conversations", "new"): "kept with theirs",
		filepath.Join(theirs, "config", "hooks.json"):                    own,
	} {
		if data, _ := os.ReadFile(path); string(data) != want {
			t.Errorf("%s: %q", path, data)
		}
	}
	if _, err := os.Lstat(filepath.Join(home, "config", "gone.json")); err == nil {
		t.Error("a link to nothing is left")
	}
	data, _ := os.ReadFile(filepath.Join(home, "config", "hooks.json"))
	var hooks map[string]struct {
		PreToolUse []struct {
			Matcher string
			Hooks   []struct{ Command string }
		}
	}
	if err := json.Unmarshal(data, &hooks); err != nil {
		t.Fatal(err)
	}
	g := hooks["hegemon-guard"].PreToolUse
	if _, ok := hooks["lint"]; !ok || len(g) != 1 || g[0].Matcher != "run_command" || g[0].Hooks[0].Command != `'/opt/it'\''s/hegemon' guard` {
		t.Errorf("%s", data)
	}
}
