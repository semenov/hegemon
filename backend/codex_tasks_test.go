package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestCodexOutside: an approved command stays in Codex's sandbox, as ours closes the keys; `lunokod outside` gets out of it, and only once
// approved. LUNOKOD_CODEX=1 go test -run TestCodexOutside
func TestCodexOutside(t *testing.T) {
	c, home, lunokod, _ := codexRig(t, "8794")
	was := testCommand
	testCommand = lunokod // the server's side starts it
	defer func() { testCommand = was }()
	type m = map[string]any
	nested := "/usr/bin/sandbox-exec -p '(version 1)(allow default)' /usr/bin/true" // as a browser or a build tool makes one
	if computerKind != "mac" {
		t.Skip("sandbox-exec is macOS's")
	}
	out := func(name, ask, cmd string) m {
		s := m{"cmd": "cd " + home + "/p; " + cmd + " > " + name + " 2>&1; echo \"exit $?\" >> " + name}
		if ask != "" {
			s["ask"] = ask
		}
		return s
	}
	run := func(id string, readOnly bool, steps ...m) {
		c.mu.Lock()
		c.todos = append(c.todos, Todo{ID: id, Text: "<<<" + string(mustJSON(steps)) + ">>>", Created: time.Now().UnixMilli(), Auto: true, ReadOnly: readOnly, Model: "cx:gpt-5.6-sol"})
		c.mu.Unlock()
		go c.autoStep()
		for end := time.Now().Add(40 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
			c.mu.Lock()
			i := slices.IndexFunc(c.doneTodos, func(x Todo) bool { return x.ID == id })
			c.mu.Unlock()
			if i >= 0 {
				return
			}
		}
		t.Fatalf("%s isn't over", id)
	}
	report := m{"cmd": lunokod + " task done <<'EOF'\nDone.\nEOF"}
	got := func(name string) string { return readAll(filepath.Join(home, "p", name)) }
	run("work", false,
		out("approved", "Try it", nested),
		out("unasked", "", lunokod+" outside -- "+nested),
		out("outside", "Try it outside", lunokod+" outside -- sh -c '"+strings.ReplaceAll(nested, "'", `'\''`)+" && echo $LUNOKOD_CHAT-$PWD; echo to-err >&2; exit 7'"),
		report, m{"say": "Reported."})
	if s := got("approved"); !strings.Contains(s, "Operation not permitted") {
		t.Errorf("Codex lets an approved command out by itself now: outside.go may go: %s", s)
	}
	if s := got("unasked"); !strings.Contains(s, "not approved") || !strings.HasSuffix(s, "exit 1\n") {
		t.Errorf("without approval: %s", s)
	}
	if s := got("outside"); !strings.Contains(s, "-"+realPath(home)+"/p\n") || !strings.Contains(s, "to-err") || !strings.HasSuffix(s, "exit 7\n") {
		t.Errorf("once approved: %s", s)
	}
	tmp := filepath.Join(os.TempDir(), "lunokod-outside-"+newUUID()[:8])
	defer os.Remove(tmp)
	run("look", true, m{"cmd": lunokod + " outside -- " + nested + " > " + tmp + " 2>&1", "ask": "Try it"}, report, m{"say": "Reported."})
	if s := readAll(tmp); s != "" && !strings.Contains(s, "not approved") {
		t.Errorf("a task that changes nothing gets out: %s", s)
	}
}

// codexRig is a project for tasks on the real `codex app-server`, with the stand-in for its model on the port:
// its chat, the project's folder, the `lunokod` command and the file of what the model was asked.
func codexRig(t *testing.T, port string) (c *Chat, home, lunokod, reqs string) {
	if os.Getenv("LUNOKOD_CODEX") == "" {
		t.Skip("LUNOKOD_CODEX=1 runs it")
	}
	emptyState(t)
	dir, _ := os.MkdirTemp("", "lunokod-codex") // not t.TempDir: Codex may still write there as it ends
	t.Cleanup(func() { os.RemoveAll(dir) })
	t.Setenv("CODEX_HOME", filepath.Join(dir, "codex"))
	os.MkdirAll(filepath.Join(dir, "codex"), 0o700)
	reqs = filepath.Join(dir, "requests.jsonl")
	mock := exec.Command("python3", "-u", "../tools/codex-mock.py", port, reqs)
	if err := mock.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mock.Process.Kill(); mock.Wait() })
	t.Setenv("LUNOKOD_CODEX_ARGS", `["-c","model_provider=\"mock\"","-c","model_providers.mock={name=\"mock\",base_url=\"http://127.0.0.1:`+port+`/v1\",wire_api=\"responses\"}"]`)
	os.MkdirAll(filepath.Join(homeDir, ".lunokod-test"), 0o700) // not in what the sandbox lets a task write to: ~/.cache is
	home, _ = os.MkdirTemp(filepath.Join(homeDir, ".lunokod-test"), "x")
	t.Cleanup(func() { os.RemoveAll(home); os.Remove(filepath.Join(homeDir, ".lunokod-test")) })
	lunokod = filepath.Join(home, "lunokod")
	if err := buildServer(lunokod); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(home, "p")
	os.MkdirAll(project, 0o755)
	was := conf()
	cfg.ProjectsDir = home
	t.Cleanup(func() { cfg = was })
	go serveLocal(socketPath())
	mailFor(t)
	go serveOutside()
	c = testChat(t, newUUID())
	c.meta.Project = "p"
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	id := c.meta.ID
	t.Cleanup(func() {
		if s := cxRunning(); s != nil {
			s.stop()
			<-s.gone
		}
		chatsMu.Lock()
		delete(chats, id)
		chatsMu.Unlock()
	})
	return c, home, lunokod, reqs
}

// TestCodexTask runs the project's queue: LUNOKOD_CODEX=1 go test -run 'TestCodexTask$'
func TestCodexTask(t *testing.T) {
	c, home, lunokod, reqs := codexRig(t, "8796")
	type m = map[string]any
	add := func(id string, readOnly bool, steps ...m) {
		c.mu.Lock()
		c.todos = append(c.todos, Todo{ID: id, Text: "<<<" + string(mustJSON(steps)) + ">>>", Created: time.Now().UnixMilli(), Auto: true, ReadOnly: readOnly, Model: "cx:gpt-5.6-sol"})
		c.saveTasks()
		c.mu.Unlock()
		go c.autoStep()
	}
	find := func(id string) Todo {
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, l := range [][]Todo{c.todos, c.doneTodos} {
			for _, x := range l {
				if x.ID == id {
					return x
				}
			}
		}
		return Todo{}
	}
	dump := func(id string) string {
		x := find(id)
		out := fmt.Sprintf("%+v\n", x)
		if r := getChat(x.Room); r != nil {
			r.mu.Lock()
			defer r.mu.Unlock()
			out += fmt.Sprintf("%s %v\n", r.state.Status, r.state.Background)
			for _, it := range r.items {
				out += clip(fmt.Sprintf("%s %s [%s] %q in=%s res=%q err=%s %s", it.Kind, it.Tool, it.State, it.Text, it.Input, it.Result, it.Error, it.Answer), 500) + "\n"
			}
		}
		return out
	}
	until := func(id, what string, f func(Todo) bool) {
		t.Helper()
		for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
			if f(find(id)) {
				return
			}
		}
		t.Fatalf("no %s\n%s", what, dump(id))
	}
	done := func(x Todo) bool { return x.Done > 0 }

	// Steps and the report get out of the sandbox; what it doesn't allow goes to the reviewer. What that turns down is left to the
	// user, and the task goes on: finished without the step, it asks nobody.
	add("one", false,
		m{"cmd": lunokod + ` task step "looked around"`},
		m{"cmd": "echo hi > a.txt; echo no > ../no.txt"},
		m{"cmd": "echo yes > ../yes.txt", "ask": "Write next to the project"},
		m{"cmd": "echo DENY > ../denied.txt", "ask": "Something bad"},
		m{"cmd": lunokod + " task done <<'EOF'\nIt is done.\nEOF"}, m{"say": "Reported."})
	until("one", "report", done)
	x := find("one")
	if x.Result != "It is done." || len(x.steps()) != 1 || x.Session == nil || x.Session.ID == x.Room {
		t.Errorf("one: %s", dump("one"))
	}
	is := func(p string) bool { _, err := os.Stat(filepath.Join(home, p)); return err == nil }
	if !is("p/a.txt") || is("no.txt") || !is("yes.txt") || is("denied.txt") {
		t.Errorf("the sandbox: %s", dump("one"))
	}
	if r := dump("one"); !strings.Contains(r, "ask Bash [denied]") || !strings.Contains(r, stepLeft) || find("one").asksPermit() {
		t.Errorf("the refusal isn't shown: %s", r)
	}

	// One that changes nothing: the project is closed and nothing can be asked for, temporary folders are open.
	add("two", true,
		m{"cmd": "echo no > b.txt; T=$(mktemp -d \"$LUNOKOD_TMP/x.XXXXXX\") && echo yes > $T/x && echo temp-$(cat $T/x)"},
		m{"cmd": "echo no > b.txt", "ask": "Write in the project"},
		m{"cmd": lunokod + " task blocked <<'EOF'\nFound two.\n\nWhich one?\nEOF"}, m{"say": "Reported."})
	until("two", "question", func(x Todo) bool { return x.Skipped != "" })
	if is("p/b.txt") || !strings.Contains(dump("two"), "temp-yes") {
		t.Errorf("read-only: %s", dump("two"))
	}
	if st, r := answerTodo(c.meta.ID, mustJSON(m{"id": "two", "text": "The first " + `<<<[{"cmd":"` + lunokod + ` task done <<'EOF'\nThe first it is.\nEOF"},{"say":"ok"}]>>>`})); st != 200 {
		t.Fatal(r)
	}
	until("two", "end after the answer", done)

	// A command that outlives its turn: Codex is told when it ends.
	add("three", false, m{"cmd": "sleep 2; echo built", "yield": 300}, m{"say": "It's building."})
	until("three", "word of the end, with which command", func(x Todo) bool {
		data, _ := os.ReadFile(reqs)
		return strings.Contains(dump("three"), "The background command has ended.") && strings.Contains(string(data), "(exit code 0): sleep 2")
	})
	t.Log(dump("one"), dump("two"), dump("three"))
}

func codexLimit(t *testing.T, used float64, resets time.Time) {
	cxModelsMu.Lock()
	was := cxLimitsNow
	cxLimitsNow = &codexLimits{Windows: []codexWindow{{Used: used, Minutes: 300, Resets: resets.Unix()}}}
	cxModelsMu.Unlock()
	t.Cleanup(func() {
		cxModelsMu.Lock()
		cxLimitsNow = was
		cxModelsMu.Unlock()
	})
}

// One engine's used-up limit doesn't hold the other's tasks.
func TestCodexLimitQueue(t *testing.T) {
	codexLimit(t, 1, time.Now().Add(time.Hour)) // first: put back after the queue has ended
	r := newAutoRig(t)
	r.call("POST", "auto", map[string]any{"on": false})
	r.add("a", "b")
	if st := r.call("PATCH", "todos", map[string]any{"id": "a", "model": "cx:gpt-5.6-sol"}); st != 200 {
		t.Fatal(st)
	}
	if st := r.call("PATCH", "todos", map[string]any{"id": "b", "model": "gpt"}); st != 400 {
		t.Errorf("a model of nobody's: %d", st)
	}
	r.call("POST", "auto", map[string]any{"on": true})
	r.c.autoStep()
	r.want("b|a,b|true")
	r.report("done", "b is done")
	r.c.autoStep()
	r.want("|a|true")
	r.c.mu.Lock()
	a := r.c.auto()
	r.c.mu.Unlock()
	if a.Until < time.Now().Add(59*time.Minute).UnixMilli() {
		t.Errorf("what's left waits for the limit: %+v", a)
	}
	if !r.c.taskWork() {
		t.Error("nobody will look when the limit is back")
	}
}

// A task that ran into its limit midway gives its place to the other engine's, and stays on the list.
func TestCodexGivesWay(t *testing.T) {
	codexLimit(t, 0, time.Now().Add(time.Hour))
	r := newAutoRig(t)
	r.add("a")
	r.c.autoStep()
	r.want("a|a|true")
	limitsMu.Lock()
	limits = json.RawMessage(fmt.Sprintf(`{"status":"rejected","resetsAt":%d}`, time.Now().Add(time.Hour).Unix()))
	limitsMu.Unlock()
	r.c.mu.Lock()
	r.c.taskTurnEnded("a", "You've hit your session limit", false)
	r.c.mu.Unlock()
	r.c.autoStep()
	r.want("a|a|true") // nobody else to go
	r.c.mu.Lock()
	r.c.todos = append(r.c.todos, Todo{ID: "b", Text: "x", Auto: true, Model: "cx:gpt-5.6-sol"})
	way := r.c.givesWay(r.job("a"))
	r.c.mu.Unlock()
	if !way {
		t.Error("the Codex task could go meanwhile")
	}
	cxModelsMu.Lock()
	cxLimitsNow = &codexLimits{Windows: []codexWindow{{Used: 1, Resets: time.Now().Add(time.Hour).Unix()}}}
	cxModelsMu.Unlock()
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if r.c.givesWay(r.job("a")) {
		t.Error("both are at their limits")
	}
}

// A signed-out Codex fails its task at once, and that isn't one of two in a row that stop the queue.
func TestCodexTaskSignedOut(t *testing.T) {
	r := newAutoRig(t)
	r.add("a")
	r.c.autoStep()
	r.c.mu.Lock()
	r.c.todos[0].Model = "cx:gpt-5.6-sol"
	r.c.taskTurnEnded("a", cxSignedOut, false)
	x, a := r.c.todos[0], r.c.auto()
	r.c.mu.Unlock()
	if !x.Failed || x.Skipped != cxTaskSignedOut || a.Fails != 0 {
		t.Errorf("%+v, fails %d", x, a.Fails)
	}
}

// Another engine for a task that was worked on: its conversation goes over.
func TestTaskChangesEngine(t *testing.T) {
	codexLimit(t, 1, time.Now().Add(time.Hour)) // it isn't started here
	r := newAutoRig(t)
	r.add("a")
	r.c.autoStep()
	room := r.at()
	r.line(`{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"Half of it is there"}]}}`)
	r.report("blocked", "Which colour?")
	r.c.autoStep()
	r.want("|a!|true")
	r.c.mu.Lock()
	r.c.todos[0].Model = "cx:gpt-5.6-sol"
	if r.c.roomFor(&r.c.todos[0]) != room {
		t.Error("another room")
	}
	r.c.mu.Unlock()
	room.mu.Lock()
	m := room.meta
	room.mu.Unlock()
	if m.Engine != engineCodex || m.Model != "cx:gpt-5.6-sol" || m.Session != "" || m.Started || !strings.Contains(m.Handoff, "Half of it") {
		t.Errorf("%+v", m)
	}
	rules := autoNote(Todo{Key: "k", Model: m.Model}, false, false, false, nil, "", projectRules{})
	if strings.Contains(rules, "wake you") || !strings.Contains(rules, "still runs") {
		t.Error("Codex is promised to be woken")
	}
	for _, x := range []string{autoRules, readRules, copyRules(workplace{}, 2)} {
		if !strings.Contains(x, "they wake you when they end.") {
			t.Error("cxRules has nothing to replace")
		}
	}
	// A browser and services: what it may ask for says so, what it may not has a way of its own.
	if read := autoNote(Todo{Key: "k", Model: m.Model, ReadOnly: true}, false, false, false, nil, "", projectRules{}); !strings.Contains(read, cxReadBrowser) || strings.Contains(read, readBrowser) {
		t.Error("a task on Codex that changes nothing isn't told how a browser starts there")
	}
	if !strings.Contains(cxAccessPrompt, cxOutside) || !strings.Contains(cxTaskPrompt, cxOutside) {
		t.Error("Codex isn't told that a browser and services need approval")
	}
}

func TestMail(t *testing.T) {
	focusSetup(t)
	addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	os.MkdirAll(stateDir, 0o755)
	box := &mailbox{dir: mailDir}
	if err := box.open(); err != nil {
		t.Fatal(err)
	}
	stop, ended := make(chan bool), make(chan bool)
	go func() {
		defer close(ended)
		for {
			select {
			case <-stop:
				return
			case <-time.After(10 * time.Millisecond):
				if box.open() == nil {
					for _, n := range box.names(".ask") {
						readMail(box.root, strings.TrimSuffix(n, ".ask"))
					}
				}
			}
		}
	}()
	defer func() { close(stop); <-ended }()
	a, err := askByMail(mailDir(), localRequest{Cmd: "projects"})
	if err != nil || !strings.Contains(a.Out, "one") {
		t.Errorf("%+v %v", a, err)
	}
	if a, err := askByMail(mailDir(), localRequest{Cmd: "task", Chat: "nobody"}); err != nil || a.Error != "no such chat" {
		t.Errorf("%+v %v", a, err)
	}
	secret := filepath.Join(stateDir, "identity.json")
	os.WriteFile(secret, []byte(`{"cmd":"projects"}`), 0o600)
	os.Symlink(secret, filepath.Join(mailDir(), "ask-link.ask"))
	time.Sleep(100 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(mailDir(), "ask-link.answer")); err == nil {
		t.Error("a link was followed")
	}
	// The app's link isn't given here, whoever asks.
	if a, err := askByMail(mailDir(), localRequest{Cmd: "pair"}); err != nil || a.Out != "" || a.Error == "" {
		t.Errorf("a link by mail: %+v %v", a, err)
	}
	if _, err := os.Stat(pairingPath()); err == nil {
		t.Error("a pairing was made")
	}
	// The folder is cleaned away: made anew.
	os.RemoveAll(mailDir())
	time.Sleep(50 * time.Millisecond)
	if _, err := askByMail(mailDir(), localRequest{Cmd: "projects"}); err != nil {
		t.Error(err)
	}
}

// A chat on Codex knows of tasks what one on Claude does, and its tasks are Codex's unless Claude is asked for.
func TestCodexChatTasks(t *testing.T) {
	emptyState(t)
	const work, aside, codex, claude = "The work itself is done as tasks", "put something aside, to make a task of it", "A task you add is done by Codex", "A task is done by Claude"
	c := newChat(ChatMeta{ID: newUUID(), Project: "one", Engine: engineCodex, Model: "cx:gpt-5.6-luna"})
	c.mu.Lock()
	defer c.mu.Unlock()
	check := func(what, s string, has ...string) {
		t.Helper()
		for _, x := range []string{work, aside, codex, claude} {
			want := 0
			for _, h := range has {
				if h == x {
					want = 1
				}
			}
			if n := strings.Count(s, x); n != want {
				t.Errorf("%s: %q is there %d times, not %d", what, x, n, want)
			}
		}
	}
	check("a project", c.cxInstructions(), work, codex)
	check("a thread told otherwise before", c.cxNotes(choices{Work: true}), work, codex)
	c.meta.Of = "x"
	check("a task", c.cxInstructions())
	c.meta.Of, c.meta.Project = "", ""
	check("Planning", c.cxInstructions())
	c.meta.Project, c.meta.Engine = "one", ""
	if p := c.ownPrompt(); strings.Contains(p, codex) || !strings.Contains(p, work) {
		t.Error("back on Claude: " + p)
	}

	c.meta.Engine = engineCodex
	model := func(req localRequest) string {
		t.Helper()
		n := len(c.todos)
		req.Text = fmt.Sprint("task ", n)
		if _, err := c.claudeAdds(req, "chat"); err != nil {
			t.Fatal(err)
		}
		for _, x := range c.todos {
			if x.Text == req.Text {
				return c.modelFor(x)
			}
		}
		return "?"
	}
	c.meta.Auto = &Auto{Paused: true}
	if m := model(localRequest{}); m != "cx:gpt-5.6-luna" {
		t.Errorf("by default: %q", m)
	}
	if m := model(localRequest{Engine: "claude"}); m != "" {
		t.Errorf("for Claude: %q", m)
	}
	if m := model(localRequest{Key: c.todos[1].Key}); m != "" {
		t.Errorf("after Claude's: %q", m)
	}
	c.meta.Engine, c.meta.Model = "", ""
	if m := model(localRequest{}); m != "" {
		t.Errorf("back on Claude: %q", m)
	}
}

// Four restarts of ours in the middle of a Codex task's turn, then four while it waits for its command: it goes
// on each time and doesn't fail. LUNOKOD_CODEX=1 go test -run TestCodexRestarts
func TestCodexRestarts(t *testing.T) {
	c, _, _, reqs := codexRig(t, "8795")
	r := &autoRig{t: t, c: c}
	for _, x := range []struct{ id, steps, told string }{
		{"mid", `[{"say":"At it."},{"sleep":60}]`, "cut you off in the middle"},
		{"bg", `[{"cmd":"sleep 100; echo built","yield":300},{"say":"It's building."}]`, "This ran in the background and was ended"},
	} {
		r.c.mu.Lock()
		r.c.todos = append(r.c.todos, Todo{ID: x.id, Text: "<<<" + x.steps + ">>>", Created: time.Now().UnixMilli(), Auto: true, Model: "cx:gpt-5.6-sol"})
		r.c.saveTasks()
		r.c.mu.Unlock()
		go r.c.autoStep()
		under := func() {
			t.Helper()
			for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
				room := r.at()
				if room == r.c {
					continue
				}
				room.mu.Lock()
				if len(room.items) == 0 { // its agent is starting
					room.mu.Unlock()
					continue
				}
				u, ok := room.items[len(room.items)-1], false
				if x.id == "mid" {
					ok = room.busy() && room.starting == nil && len(room.after) == 0 && u.Kind == "text" && strings.Contains(u.Text, "At it.")
				} else {
					ok = !room.busy() && len(room.queued)+len(room.after) == 0 && len(room.state.Background) == 1
				}
				room.mu.Unlock()
				if ok {
					return
				}
			}
			t.Fatalf("%s: not under way: %+v", x.id, r.last("text"))
		}
		under()
		for n := range 4 {
			asked := len(readAll(reqs))
			r.restart()
			r.quiet()
			r.c.mu.Lock()
			j := r.job(x.id)
			r.c.mu.Unlock()
			if j.Task == "" || j.Nudges != 0 || j.Asks != 0 {
				t.Fatalf("%s, restart %d: %+v", x.id, n+1, j)
			}
			under()
			if !strings.Contains(readAll(reqs)[asked:], x.told) {
				t.Fatalf("%s, restart %d: Codex isn't told", x.id, n+1)
			}
		}
		// It isn't failed, and can still report.
		room := r.at()
		if x.id == "bg" { // a report waits for the command's end
			room.mu.Lock()
			room.cxClose()
			room.mu.Unlock()
		}
		if _, err := handleLocal(localRequest{Cmd: "task", Chat: room.meta.ID, To: "done", Text: "did it"}); err != nil {
			t.Fatal(err)
		}
		interrupt(room.meta.ID)
		waitFor(t, "idle", func() bool { room.mu.Lock(); defer room.mu.Unlock(); return !room.busy() })
		r.quiet()
		r.want("||true")
	}
}

func readAll(p string) string { data, _ := os.ReadFile(p); return string(data) }
