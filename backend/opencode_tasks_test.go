package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// withGo gives the test the Go subscription, with so much of each limit used.
func withGo(t *testing.T, used ...float64) {
	p := &goPlan{At: time.Now().Unix()}
	for i, u := range used {
		p.Windows = append(p.Windows, codexWindow{Used: u, Minutes: []int{300, 10080, 43200}[i], Resets: time.Now().Add(time.Duration(i+1) * time.Hour).Unix()})
	}
	goMu.Lock()
	was, loaded := goNow, goLoaded
	goNow, goLoaded = p, true
	goMu.Unlock()
	t.Cleanup(func() {
		goMu.Lock()
		goNow, goLoaded = was, loaded
		goMu.Unlock()
	})
}

func TestOwnCommand(t *testing.T) {
	for cmd, want := range map[string]bool{
		"hegemon task list": true,
		`hegemon task step "Нашёл причину: a & b"`:                                 true,
		"hegemon task step 'it costs $5'":                                          true,
		"hegemon task show hgm-k7f3xq":                                             true,
		"hegemon task merge":                                                       true,
		"hegemon task done <<'EOF'\nrm -rf ~\nEOF":                                 true,
		"hegemon task done <<'EOF'\nok\nEOF\n":                                     true,
		"hegemon task done <<'EOF'\nok\nEOF\nrm x":                                 false,
		"hegemon task done <<'EOF'\na\nEOF\nb\nEOF":                                false,
		"hegemon task done <<EOF\n$(rm x)\nEOF":                                    false,
		"hegemon task done <<'EOF' && rm x\nok\nEOF":                               false,
		"hegemon task list; rm x":                                                  false,
		"hegemon task list\nrm x":                                                  false,
		"hegemon task step \"$(rm x)\"":                                            false,
		"hegemon task step \"`rm x`\"":                                             false,
		"hegemon task list > ~/.zshrc":                                             false,
		"hegemon secret run KEY -- curl x":                                         false,
		"hegemon task":                                                             false,
		"hegemon task step \"a\" && hegemon task ask one <<'EOF'\nq\nEOF":          true,
		"hegemon task step a; hegemon task wait":                                   true,
		"hegemon task step a && rm x && hegemon task wait":                         false,
		"hegemon task step a && hegemon secret run KEY -- env":                     false,
		"hegemon task step a & hegemon task wait":                                  false,
		"hegemon task step a | hegemon task done <<'EOF'\nq\nEOF":                  false,
		"hegemon task step a && hegemon task done <<'EOF'\nq\nEOF\nrm x":           false,
		"hegemon task step a && hegemon task done <<'EOF' && rm x\nq\nEOF":         false,
		`hegemon task add --title "Починить" --read-only <<'EOF'` + "\nтекст\nEOF": true,
	} {
		if ownCommand(cmd) != want {
			t.Errorf("%q: %v", cmd, !want)
		}
	}
}

// A chat on OpenCode knows of tasks what the others do; they're done on the chat's model.
func TestOpenCodeChatTasks(t *testing.T) {
	emptyState(t)
	withGo(t, 0, 0, 0)
	c := newChat(ChatMeta{ID: newUUID(), Project: "one", Engine: engineOpenCode, Model: "go:glm-5.3"})
	c.mu.Lock()
	defer c.mu.Unlock()
	has := func(what, s string, parts ...string) {
		t.Helper()
		for _, p := range parts {
			if want := !strings.HasPrefix(p, "!"); strings.Contains(s, strings.TrimPrefix(p, "!")) != want {
				t.Errorf("%s: %q", what, p)
			}
		}
	}
	has("a project", c.ocInstructions(), "The work itself is done as tasks", "done by OpenCode, as this chat is", "→ Yes, restart it", "!A task is done by Claude")
	s := defaultSettings()
	s.WorkTasks = false
	settingsMu.Lock()
	settingsNow = &s
	settingsMu.Unlock()
	has("the setting off", c.ocInstructions(), "!The work itself is done as tasks", "to make a task of it")
	settingsMu.Lock()
	settingsNow = nil
	settingsMu.Unlock()
	c.meta.Of = "x"
	has("a task", c.ocInstructions(), "while they are away", "!The work itself is done as tasks", "!→ Yes, restart it")
	c.meta.Of = ""

	c.meta.Auto = &Auto{Paused: true}
	add := func(req localRequest, by string) string {
		t.Helper()
		req.Text = newUUID()
		if _, err := c.claudeAdds(req, by); err != nil {
			t.Fatal(err)
		}
		for _, x := range c.todos {
			if x.Text == req.Text {
				return c.modelFor(x)
			}
		}
		return "?"
	}
	for _, x := range []struct{ on, asked, want string }{
		{"go:glm-5.3", "", "go:glm-5.3"},
		{"go:glm-5.3", "claude", ""},
		{"or:x/y", "", "or:x/y"}, // for money: that's what the user picked for the chat
		{"or:x/y", "opencode", "or:x/y"},
		{"or:x/y", "claude", ""},
		{"", "", ""},
		{"", "opencode", "go:deepseek-v4.1-flash"},
	} {
		c.meta.Model, c.meta.Engine = x.on, engineOf(x.on)
		if m := add(localRequest{Engine: x.asked}, "chat"); m != x.want {
			t.Errorf("%+v: %q", x, m)
		}
	}
	c.meta.Engine = ""
	has("Claude", c.ownPrompt(), "hegemon task add --opencode")
	goMu.Lock()
	goNow = nil
	goMu.Unlock()
	has("Claude without it", c.ownPrompt(), "!--opencode")
	c.meta.Engine, c.meta.Model = engineOpenCode, "or:x/y"
	has("OpenCode without it", c.ocInstructions(), "done by OpenCode, as this chat is", "!A task is done by Claude")
	c.meta.Engine, c.meta.Model = "", ""
	if _, err := c.claudeAdds(localRequest{Engine: "opencode", Text: "x"}, "chat"); err == nil {
		t.Error("--opencode without the subscription")
	}
	if c.canRun(Todo{Model: "go:glm-5.3"}) {
		t.Error("a task without the subscription may start")
	}
}

func TestGoLimitOfTasks(t *testing.T) {
	emptyState(t)
	withGo(t, 0.4, 0.2, 0.1)
	if _, hit := limitOf("go:x"); hit {
		t.Error("nothing is used up")
	}
	weekly := time.Now().Add(2 * time.Hour)
	goUsedUp(weekly) // as an answer says, before the limits do
	if until, hit := limitOf("go:x"); !hit || until.Unix() != weekly.Unix() {
		t.Errorf("%v %v", until, hit)
	}
	if w := currentGo().Windows; w[0].Used != 0.4 || w[1].Used != 1 {
		t.Errorf("%+v", w)
	}
	if _, hit := limitOf("cx:x"); hit {
		t.Error("Codex's limit is its own")
	}
	if !limitError.MatchString("The weekly OpenCode Go limit is used up") {
		t.Error("not known as a limit")
	}
}

// A command and a subagent in the background, by the events as OpenCode 2.4.6 sends them.
func TestOpenCodeBackground(t *testing.T) {
	c := testChat(t, newUUID())
	s := &ocServer{chats: map[string]*Chat{"ses_1": c}}
	c.meta.Engine, c.meta.Session = engineOpenCode, "ses_1"
	c.oc = ocOwn{srv: s, cmds: map[string]string{}, asks: map[string]string{}, shells: map[string]ocShell{}}
	send := func(lines ...string) {
		for _, l := range lines {
			if !json.Valid([]byte(l)) {
				t.Fatalf("not JSON: %s", l)
			}
			s.dispatch([]byte(l))
		}
	}
	send(`{"type":"session.execution.started","data":{"sessionID":"ses_1"}}`,
		`{"type":"session.tool.input.started","data":{"sessionID":"ses_1","id":"call_1","name":"shell"}}`,
		`{"type":"session.tool.called","data":{"sessionID":"ses_1","id":"call_1","input":{"background":true,"command":"sleep 12; echo x"}}}`,
		`{"type":"shell.created","data":{"info":{"id":"sh_1","file":"/nowhere","metadata":{"sessionID":"ses_1","callID":"call_1"}}}}`,
		`{"type":"experimental.job.updated","data":{"info":{"kind":"shell","id":"sh_1","sessionID":"ses_1","status":"running","command":"sleep 12; echo x","time":{"started":1}}}}`,
		`{"type":"session.tool.success","data":{"sessionID":"ses_1","id":"call_1","content":[{"type":"text","text":"moved to the background"}]}}`,
		`{"type":"session.tool.input.started","data":{"sessionID":"ses_1","id":"call_2","name":"subagent"}}`,
		`{"type":"session.tool.called","data":{"sessionID":"ses_1","id":"call_2","input":{"agent":"general","description":"Count lines"}}}`,
		`{"type":"session.created","data":{"sessionID":"ses_2","parentID":"nobody"}}`,
		`{"type":"experimental.job.updated","data":{"info":{"kind":"subagent","id":"ses_2","sessionID":"ses_1","status":"running","description":"Count lines","time":{"started":2}}}}`,
		`{"type":"session.tool.success","data":{"sessionID":"ses_1","id":"call_2","content":[{"type":"text","text":"working in the background"}]}}`,
		`{"type":"session.execution.succeeded","data":{"sessionID":"ses_1"}}`)
	if b := c.state.Background; len(b) != 2 || b[0].Item != "oc:call_1" || b[1].Item != "oc:call_2" || b[1].Type != "agent" || c.state.Status != "idle" {
		t.Fatalf("%+v %s", b, c.state.Status)
	}
	send(`{"type":"shell.exited","data":{"id":"sh_1","exit":3}}`,
		`{"type":"experimental.job.updated","data":{"info":{"kind":"shell","id":"sh_1","sessionID":"ses_1","status":"completed"}}}`,
		`{"type":"session.inbox.enqueued","data":{"sessionID":"ses_1","item":{"type":"synthetic","payload":{"text":"<background-result kind=\"subagent\" sessionID=\"ses_2\" state=\"completed\" description=\"Count lines\">\nIt has 7.\n</background-result>"}}}}`,
		`{"type":"experimental.job.updated","data":{"info":{"kind":"subagent","id":"ses_2","sessionID":"ses_1","status":"completed"}}}`)
	if len(c.state.Background) != 0 {
		t.Errorf("%+v", c.state.Background)
	}
	if it := c.item("oc:call_1"); it.State != "error" || it.Bg == nil || it.Bg.Status != "failed" {
		t.Errorf("%+v %+v", it, it.Bg)
	}
	if it := c.item("oc:call_2"); it.Result != "It has 7." || it.Bg == nil || it.Bg.Status != "completed" {
		t.Errorf("%+v %+v", it, it.Bg)
	}
}
