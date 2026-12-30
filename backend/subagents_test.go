package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func brief1(it *Item) string {
	if it == nil {
		return "none"
	}
	bg := ""
	if it.Bg != nil {
		bg = " bg:" + it.Bg.Status
	}
	return strings.TrimSpace(fmt.Sprintf("%s %s%s %s", it.Tool, it.State, bg, it.Result))
}

func wantItem(t *testing.T, c *Chat, id, want string) {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	if got := brief1(c.item(id)); got != want {
		t.Errorf("%s: %q, want %q", id, got, want)
	}
}

// By the events as Codex 0.180.0 sends them: with GPT-5.6 Luna (collabAgentToolCall) and with GPT-6 Sol (subAgentActivity).
func TestCodexSubagents(t *testing.T) {
	c := testChat(t, newUUID())
	s := &cxServer{threads: map[string]*Chat{"T0": c}, calls: map[int]chan cxLine{}, gone: make(chan struct{}), out: &tailBuffer{}}
	close(s.gone)
	s.stdin = nopWriter{}
	c.meta.Engine, c.meta.Session = engineCodex, "T0"
	c.cx = cxChat{srv: s, runs: map[string]*cxRun{}, asks: map[string]cxAsk{}, reason: map[string]int{}}
	send := func(method, thread, rest string) {
		t.Helper()
		p := `{"threadId":"` + thread + `","turnId":"t-` + thread + `",` + rest + `}`
		if !json.Valid([]byte(p)) {
			t.Fatalf("not JSON: %s", p)
		}
		s.dispatch(cxLine{Method: method, Params: json.RawMessage(p)})
	}
	spawn := func(id, thread string) {
		send("item/started", "T0", `"item":{"type":"collabAgentToolCall","id":"`+id+`","tool":"spawnAgent","status":"inProgress","receiverThreadIds":[],"prompt":"Count the lines"}`)
		send("item/completed", "T0", `"item":{"type":"collabAgentToolCall","id":"`+id+`","tool":"spawnAgent","status":"completed","receiverThreadIds":["`+thread+`"],"prompt":"Count the lines"}`)
		send("turn/started", thread, `"turn":{"id":"t-`+thread+`"}`)
	}
	command := func(thread, id, end string) {
		if end == "" {
			send("item/started", thread, `"item":{"type":"commandExecution","id":"`+id+`","command":"/bin/zsh -lc 'wc -l a.py'","processId":"1","status":"inProgress"}`)
			return
		}
		send("item/completed", thread, `"item":{"type":"commandExecution","id":"`+id+`","command":"/bin/zsh -lc 'wc -l a.py'","processId":"1","status":"completed","aggregatedOutput":"`+end+`","exitCode":0}`)
	}
	over := func(thread, said, status string) {
		if said != "" {
			send("item/completed", thread, `"item":{"type":"agentMessage","id":"m-`+thread+`","text":"`+said+`"}`)
		}
		send("turn/completed", thread, `"turn":{"id":"t-`+thread+`","status":"`+status+`"}`)
	}

	send("turn/started", "T0", `"turn":{"id":"t-T0"}`)
	spawn("a1", "T1")
	command("T1", "c1", "")
	wantItem(t, c, "cx:a1", "Task running")
	wantItem(t, c, "cx:c1", "Bash running")
	if p := c.item("cx:c1").Parent; p != "a1" {
		t.Errorf("the step is in %q", p)
	}
	command("T1", "c1", "8 a.py")
	send("item/completed", "T0", `"item":{"type":"collabAgentToolCall","id":"w1","tool":"wait","status":"completed","receiverThreadIds":["T1"],"prompt":null}`)
	over("T1", "Eight.", "completed")
	wantItem(t, c, "cx:a1", "Task done Eight.")
	wantItem(t, c, "cx:c1", "Bash done 8 a.py")
	if c.item("cx:w1") != nil {
		t.Error("waiting has a card")
	}

	// The newer kind: no assignment, only a name.
	send("item/started", "T0", `"item":{"type":"subAgentActivity","id":"a2","kind":"started","agentThreadId":"T2","agentPath":"/root/fix_discount"}`)
	send("item/completed", "T0", `"item":{"type":"subAgentActivity","id":"a2","kind":"started","agentThreadId":"T2","agentPath":"/root/fix_discount"}`)
	send("turn/started", "T2", `"turn":{"id":"t-T2"}`)
	command("T2", "c2", "")
	wantItem(t, c, "cx:a2", "Task running")
	if in := string(c.item("cx:a2").Input); !strings.Contains(in, `"fix discount"`) {
		t.Error(in)
	}
	// One of its own, inside it.
	send("item/completed", "T2", `"item":{"type":"collabAgentToolCall","id":"a3","tool":"spawnAgent","status":"completed","receiverThreadIds":["T3"],"prompt":"Deeper"}`)
	send("turn/started", "T3", `"turn":{"id":"t-T3"}`)
	over("T3", "Deep.", "completed")
	wantItem(t, c, "cx:a3", "Task done Deep.")

	// The turn ends before it: it goes on in the background, its steps too.
	over("T0", "Started.", "completed")
	wantItem(t, c, "cx:a2", "Task done bg:running")
	wantItem(t, c, "cx:c2", "Bash running")
	if b := c.state.Background; len(b) != 1 || b[0].Item != "cx:a2" || b[0].Type != "agent" || b[0].Description != "fix discount" {
		t.Fatalf("%+v", b)
	}
	command("T2", "c2", "8 a.py")
	command("T2", "c4", "")
	if bg := c.item("cx:a2").Bg; bg.Steps != 3 || c.state.Background[0].Last != "3 steps · Bash" {
		t.Errorf("%+v %+v", bg, c.state.Background)
	}
	over("T2", "Fixed.", "completed")
	wantItem(t, c, "cx:a2", "Task done bg:completed Fixed.")
	wantItem(t, c, "cx:c4", "Bash interrupted")
	if len(c.state.Background) != 0 {
		t.Errorf("%+v", c.state.Background)
	}

	// Stop: Codex itself lets it go on.
	send("turn/started", "T0", `"turn":{"id":"t-T0"}`)
	spawn("a5", "T5")
	command("T5", "c5", "")
	c.cx.stopping = true
	over("T0", "", "interrupted")
	wantItem(t, c, "cx:a5", "Task interrupted")
	wantItem(t, c, "cx:c5", "Bash interrupted")
	over("T5", "Too late.", "interrupted")
	wantItem(t, c, "cx:a5", "Task interrupted")
	if len(c.state.Background) != 0 {
		t.Errorf("%+v", c.state.Background)
	}
}

type nopWriter struct{}

func (nopWriter) Write(p []byte) (int, error) { return len(p), nil }
func (nopWriter) Close() error                { return nil }

// By the events as OpenCode 2.4.6 sends them: it always goes on in the background.
func TestOpenCodeSubagents(t *testing.T) {
	c := testChat(t, newUUID())
	s := &ocServer{chats: map[string]*Chat{"ses_1": c, "ses_2": c}} // ses_2: by session.created
	c.meta.Engine, c.meta.Session = engineOpenCode, "ses_1"
	c.oc = ocOwn{srv: s, cmds: map[string]json.RawMessage{}, asks: map[string]string{}, shells: map[string]ocShell{}}
	send := func(lines ...string) {
		t.Helper()
		for _, l := range lines {
			if !json.Valid([]byte(l)) {
				t.Fatalf("not JSON: %s", l)
			}
			s.dispatch([]byte(l))
		}
	}
	send(`{"type":"session.execution.started","data":{"sessionID":"ses_1"}}`,
		`{"type":"session.tool.input.started","data":{"sessionID":"ses_1","id":"call_1","name":"subagent"}}`,
		`{"type":"session.tool.called","data":{"sessionID":"ses_1","id":"call_1","input":{"agent":"general","description":"Count lines","prompt":"Count"}}}`,
		`{"type":"session.tool.progress","data":{"sessionID":"ses_1","id":"call_1","metadata":{"sessionID":"ses_2","status":"running"}}}`,
		`{"type":"experimental.job.updated","data":{"info":{"kind":"subagent","id":"ses_2","sessionID":"ses_1","status":"running","description":"Count lines","time":{"started":2}}}}`,
		`{"type":"session.tool.success","data":{"sessionID":"ses_1","id":"call_1","content":[{"type":"text","text":"The subagent is working in the background"}]}}`,
		`{"type":"session.tool.input.started","data":{"sessionID":"ses_2","id":"call_2","name":"read"}}`,
		`{"type":"session.tool.called","data":{"sessionID":"ses_2","id":"call_2","input":{"path":"a.py"}}}`,
		`{"type":"session.execution.succeeded","data":{"sessionID":"ses_1"}}`)
	wantItem(t, c, "oc:call_1", "Task done bg:running")
	wantItem(t, c, "oc:call_2", "Read running")
	if it := c.item("oc:call_2"); it.Parent != "call_1" || !strings.Contains(string(it.Input), "file_path") || c.state.Status != "idle" {
		t.Errorf("%+v %s", it, c.state.Status)
	}
	send(`{"type":"session.tool.success","data":{"sessionID":"ses_2","id":"call_2","content":[{"type":"text","text":"1: x"}]}}`,
		`{"type":"session.inbox.enqueued","data":{"sessionID":"ses_1","item":{"type":"synthetic","payload":{"text":"<background-result kind=\"subagent\" sessionID=\"ses_2\" state=\"completed\" description=\"Count lines\">\nOne.\n</background-result>"}}}}`,
		`{"type":"experimental.job.updated","data":{"info":{"kind":"subagent","id":"ses_2","sessionID":"ses_1","status":"completed"}}}`)
	wantItem(t, c, "oc:call_1", "Task done bg:completed One.")
	wantItem(t, c, "oc:call_2", "Read done 1: x")
}

// By the journals as agy 1.6.4 writes them.
func TestAntigravitySubagents(t *testing.T) {
	was := homeDir
	homeDir = t.TempDir()
	defer func() { homeDir = was }()
	c := testChat(t, newUUID())
	p := &agProc{}
	c.meta.Engine, c.meta.Session = engineAntigravity, "main-conversation"
	c.ag = agChat{p: p, turn: 1, asks: map[string]agAsk{}}
	locked := func(f func()) { c.mu.Lock(); defer c.mu.Unlock(); f() }
	write := func(conversation string, lines ...string) {
		t.Helper()
		path := agBrain(conversation, "logs", "transcript_full.jsonl")
		os.MkdirAll(filepath.Dir(path), 0o700)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		for _, l := range lines {
			if !json.Valid([]byte(l)) {
				t.Fatalf("not JSON: %s", l)
			}
			f.WriteString(l + "\n")
		}
	}
	started := func(of, id, prompt string) {
		os.MkdirAll(agBrain(of, "subagents"), 0o700)
		os.WriteFile(agBrain(of, "subagents", id+".json"), []byte(`{}`), 0o600)
		write(id, `{"step_index":0,"type":"SYSTEM_MESSAGE","status":"DONE","content":"[Message] content=`+prompt+`\n</SYSTEM_MESSAGE>"}`)
	}
	invoke := func(id, prompt string) {
		for _, status := range []string{"in_progress", "completed"} {
			c.agDispatch(p, cxLine{Method: "session/update", Params: json.RawMessage(`{"sessionId":"main-conversation","update":{"sessionUpdate":"tool_call","toolCallId":"` + id +
				`","name":"invoke_subagent","kind":"other","title":"Run invoke_subagent","status":"` + status + `","rawInput":{"Prompt":"` + prompt + `","Role":"Reader"}}}`)})
		}
	}
	invoke("call_1", "Read README")
	invoke("call_2", "Count lines")
	one, two := c.agItemID("call_1"), c.agItemID("call_2")
	wantItem(t, c, one, "Task running")

	started("main-conversation", "bbbbbbbb-2", "Count lines")
	started("main-conversation", "aaaaaaaa-1", "Read README")
	write("aaaaaaaa-1",
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[{"name":"read_file","args":{"Path":"/p/README.md"}},{"name":"run_command","args":{"CommandLine":"false","toolSummary":"Fail"}}]}`,
		`{"step_index":2,"type":"GENERIC","status":"DONE","content":"Created At: 2026-12-24T20:57:59+01:00\nCompleted At: 2026-12-24T20:57:59+01:00\n# Shop"}`)
	write("bbbbbbbb-2",
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[{"name":"run_command","args":{"CommandLine":"sleep 25; wc -l a"}}]}`,
		`{"step_index":2,"type":"GENERIC","status":"RUNNING","content":"Tool is running as a background task"}`,
		`{"step_index":3,"type":"PLANNER_RESPONSE","status":"DONE","content":"Waiting."}`)
	locked(func() { c.agAgentsRead() })
	s1, s2, s3 := c.agItemID("aaaaaaaa-2"), c.agItemID("aaaaaaaa-3"), c.agItemID("bbbbbbbb-2")
	wantItem(t, c, s1, "Read done # Shop")
	wantItem(t, c, s2, "Bash running")
	wantItem(t, c, s3, "Bash running")
	wantItem(t, c, two, "Task running")
	if c.item(s1).Parent != "call_1" || c.item(s3).Parent != "call_2" {
		t.Errorf("%q %q", c.item(s1).Parent, c.item(s3).Parent)
	}

	write("aaaaaaaa-1",
		`{"step_index":3,"type":"GENERIC","status":"DONE","exit_code":1,"content":"Created At: 2026-12-24T20:57:59+01:00\nCompleted At: 2026-12-24T20:57:59+01:00\nCommand exited with code 1.\n\nCommand output:\nno\r\n"}`,
		`{"step_index":4,"type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[{"name":"send_message","args":{"Message":"A [shop](file:///p/README.md).","Recipient":"main-conversation"}}]}`,
		`{"step_index":5,"type":"GENERIC","status":"DONE","content":"Message sent"}`,
		`{"step_index":6,"type":"PLANNER_RESPONSE","status":"DONE","content":"Reported."}`)
	write("bbbbbbbb-2",
		`{"step_index":4,"type":"SYSTEM_MESSAGE","status":"DONE","content":"<SYSTEM_MESSAGE>\n[Message] content=Task id \"bbbbbbbb-2/task-2\" finished with result:\nDuration: 25s\nCommand exited with code 0.\n\nCommand output:\n8 a\r\n\nLog: file:///x/task-2.log\n</SYSTEM_MESSAGE>"}`,
		`{"step_index":5,"type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[{"name":"send_message","args":{"Message":"Eight.","Recipient":"main-conversation"}}]}`)
	locked(func() { c.agAgentsRead() })
	wantItem(t, c, s2, "Bash error Exit code 1\nno")
	wantItem(t, c, one, "Task done A [shop](/p/README.md).")
	wantItem(t, c, s3, "Bash done 8 a")
	wantItem(t, c, two, "Task running")

	// The turn may end before the last line of one that has reported.
	locked(func() { c.agOver("", false) })
	wantItem(t, c, two, "Task done Eight.")

	// Stopped.
	locked(func() { c.ag.turn = 2 })
	invoke("call_3", "Sleep")
	started("main-conversation", "cccccccc-3", "Sleep")
	write("cccccccc-3", `{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[{"name":"run_command","args":{"CommandLine":"sleep 99"}}]}`)
	locked(func() { c.agOver("", true) })
	wantItem(t, c, c.agItemID("call_3"), "Task interrupted")
	wantItem(t, c, c.agItemID("cccccccc-2"), "Bash interrupted")
}
