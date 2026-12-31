package main

// Chats on other models, through opencode (the user asked, Dec 9: OpenRouter models, the
// cheapest first; putting them into Claude Code was a hack to them). opencode is an agent of its
// own with an HTTP server: one `opencode serve` for all such chats, started on first use, each
// chat an opencode session in its folder. Its event stream (SSE) becomes our items, as Claude's
// stream-json does in claude.go. The history lives in each agent: to another engine a chat goes with
// a new session (handoff.go). What a chat is told, its tasks and its background work: opencode_tasks.go.

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const ocPrefix = "or:" // a model value for an opencode chat: or:<OpenRouter model id>; or go:… (opencode_plan.go)

func isOC(model string) bool { return strings.HasPrefix(model, ocPrefix) || isGo(model) }

// ocModelID is the model's id at whoever serves it.
func ocModelID(model string) string {
	return strings.TrimPrefix(strings.TrimPrefix(model, ocPrefix), goPrefix)
}

// ocModels are the OpenRouter models offered, cheapest first (prices per million tokens, in/out).
// Descriptions are the prices per million tokens, short (the user asked, Dec 11).
var ocModels = []modelInfo{
	{Value: ocPrefix + "~deepseek/deepseek-flash-latest", Resolved: "~deepseek/deepseek-flash-latest", Name: "DeepSeek Flash",
		Description: "$0.02 in · $0.20 out", Engine: "opencode"},
	{Value: ocPrefix + "~z-ai/glm-flash-latest", Resolved: "~z-ai/glm-flash-latest", Name: "GLM Flash",
		Description: "$0.04 in · $0.08 out", Engine: "opencode"},
	{Value: ocPrefix + "minimax/minimax-m3.1-flash", Resolved: "minimax/minimax-m3.1-flash", Name: "MiniMax Flash",
		Description: "$0.08 in · $0.30 out", Engine: "opencode"},
	{Value: ocPrefix + "~deepseek/deepseek-pro-latest", Resolved: "~deepseek/deepseek-pro-latest", Name: "DeepSeek Pro",
		Description: "$0.13 in · $4.40 out", Engine: "opencode"},
	{Value: ocPrefix + "~moonshotai/kimi-pro-latest", Resolved: "~moonshotai/kimi-pro-latest", Name: "Kimi Pro",
		Description: "$0.24 in · $8.15 out", Engine: "opencode"},
}

// ocModelRef names the model to OpenCode, with the level it thinks at if one is given ("" is its usual).
func ocModelRef(model, effort string) map[string]any {
	provider := "openrouter"
	if isGo(model) {
		provider = "opencode-go"
	}
	ref := map[string]any{"providerID": provider, "id": ocModelID(model)}
	if effort != "" {
		ref["variant"] = effort
	}
	return ref
}

// The session's own rules on top of opencode's (which allow everything): edits in the folder go,
// as in Claude's auto mode; shell commands and anything outside the folder ask, and our gate
// (gate.go) answers or passes the question to the phone.
var ocRules = []map[string]string{
	{"action": "shell", "resource": "*", "effect": "ask"},
	{"action": "external_directory", "resource": "*", "effect": "ask"},
}

func openrouterKey() string {
	if k := os.Getenv("OPENROUTER_API_KEY"); k != "" {
		return k
	}
	data, _ := os.ReadFile(filepath.Join(homeDir, ".openrouter_token"))
	return strings.TrimSpace(string(data))
}

func opencodeBin() string {
	return cmp.Or(programAt("opencode", packagesBin+"/opencode", filepath.Join(homeDir, ".opencode", "bin", "opencode")), "opencode")
}

type ocServer struct {
	leash      *tether
	base, pass string
	cmd        *exec.Cmd
	out        *tailBuffer
	connected  chan struct{}
	once       sync.Once
	gone       chan struct{} // closed when it has ended
	mu         sync.Mutex
	chats      map[string]*Chat // by session; a subagent's session is its chat's
	windows    map[string]int   // how much context a model takes, by "provider/id" (window)
	asked      time.Time        // when they were asked for
	used       time.Time        // last wanted, by a chat or for the limits
}

var (
	ocMu     sync.Mutex
	ocSrv    *ocServer
	ocGuards = map[*ocServer]bool{} // those of single tasks (ocGuarded)
)

// ocUp starts opencode's server if it isn't running and waits until its event stream is open.
func ocUp() (*ocServer, error) {
	ocMu.Lock()
	defer ocMu.Unlock()
	if ocSrv != nil {
		ocSrv.wanted()
		return ocSrv, nil
	}
	s, err := ocStart("")
	if err != nil {
		return nil, err
	}
	s.wanted()
	ocSrv = s
	return s, nil
}

// ocStart starts a server for chats and waits until its event stream is open. With closed, nothing in that
// folder can be written by it.
func ocStart(closed string) (*ocServer, error) {
	s, err := ocSpawn(func(s *ocServer) {
		ocMu.Lock()
		if ocSrv == s {
			ocSrv = nil
		}
		delete(ocGuards, s)
		ocMu.Unlock()
		s.lost()
	}, closed)
	if err != nil {
		return nil, err
	}
	if closed != "" {
		ocMu.Lock()
		ocGuards[s] = true
		ocMu.Unlock()
	}
	go s.events()
	select {
	case <-s.connected:
	case <-time.After(10 * time.Second):
		s.stop()
		return nil, errors.New("OpenCode's event stream didn't open")
	}
	return s, nil
}

// ocSpawn starts a server and waits until it answers; gone (or nil) hears of its end.
func ocSpawn(gone func(*ocServer), closed string) (*ocServer, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	b := make([]byte, 16)
	rand.Read(b)
	s := &ocServer{base: fmt.Sprintf("http://127.0.0.1:%d", port), pass: hex.EncodeToString(b),
		out: &tailBuffer{}, connected: make(chan struct{}), gone: make(chan struct{}), chats: map[string]*Chat{}}
	bin, args := opencodeBin(), []string{"serve", "--hostname", "127.0.0.1", "--port", fmt.Sprint(port)}
	if closed != "" {
		if bin, args, err = guarded(closed, bin, args); err != nil {
			return nil, err
		}
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = homeDir
	cmd.Env = append(cleanEnv(), "OPENCODE_SERVER_PASSWORD="+s.pass)
	if k := openrouterKey(); k != "" {
		cmd.Env = append(cmd.Env, "OPENROUTER_API_KEY="+k)
	}
	// Not in our group: launchd ends that with us, and it would have no time to end its commands. The leash does (leash.go).
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdout, cmd.Stderr = s.out, s.out
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("couldn't start OpenCode: %v", err)
	}
	s.cmd = cmd
	log.Printf("opencode: started (pid %d) on port %d", cmd.Process.Pid, port)
	s.leash = leash(cmd, 0)
	go func() {
		err := cmd.Wait()
		s.leash.over()
		log.Printf("opencode: exited (%v): %s", err, clip(lastLines(s.out.String(), 4), 400))
		close(s.gone)
		if gone != nil {
			gone(s)
		}
	}()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if err := s.call("GET", "/api/agent", nil, nil); err == nil {
			break
		}
		if time.Now().After(deadline) {
			s.stop()
			return nil, fmt.Errorf("OpenCode didn't start: %s", clip(lastLines(s.out.String(), 4), 300))
		}
		select {
		case <-s.gone:
			return nil, fmt.Errorf("OpenCode didn't start: %s", clip(lastLines(s.out.String(), 4), 300))
		case <-time.After(300 * time.Millisecond):
		}
	}
	return s, nil
}

// stop ends the server, and kills it if it doesn't listen.
func (s *ocServer) stop() {
	if !s.leash.now() {
		s.cmd.Process.Signal(syscall.SIGTERM)
	}
	late := time.After(ocStopTime)
	go func() {
		select {
		case <-s.gone:
		case <-late:
			log.Printf("opencode: pid %d doesn't end, killing it", s.cmd.Process.Pid)
			s.cmd.Process.Kill()
		}
	}()
}

var ocStopTime = 5 * time.Second

func (s *ocServer) wanted() {
	s.mu.Lock()
	s.used = time.Now()
	s.mu.Unlock()
}

// reapOpenCode stops the common server once no chat has used it for as long as Codex's is kept: it was started for
// whoever only opened a chat on the subscription, too (goOpened), and stayed for good.
func reapOpenCode() {
	s := ocRunning()
	if s == nil {
		return
	}
	s.mu.Lock()
	recent := time.Since(s.used) < cxIdle
	list := map[*Chat]bool{}
	for _, c := range s.chats {
		list[c] = true
	}
	s.mu.Unlock()
	if recent {
		return
	}
	// Each chat is let go of on its own; the next message opens its session again (ocOpen), in this server while it's here.
	for c := range list {
		c.mu.Lock()
		idle := c.oc.srv != s || !c.busy() && !c.busyInBackground() && len(c.queued) == 0 && time.Since(c.lastUse) > c.idleAfter(cxIdle)
		if idle && c.oc.srv == s {
			c.ocClose()
		}
		c.mu.Unlock()
		if !idle {
			return
		}
	}
	ocMu.Lock()
	s.mu.Lock()
	free := ocSrv == s && len(s.chats) == 0 && time.Since(s.used) >= cxIdle // else wanted again meanwhile
	s.mu.Unlock()
	if free {
		ocSrv = nil
	}
	ocMu.Unlock()
	if free {
		log.Printf("opencode: idle, stopping it")
		s.stop()
	}
}

// ocStatus is an answer that isn't a good one.
type ocStatus struct {
	code int
	text string
}

func (e ocStatus) Error() string { return fmt.Sprintf("OpenCode: %s (%d)", e.text, e.code) }

func (s *ocServer) call(method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		rd = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, s.base+path, rd)
	if err != nil {
		return err
	}
	req.SetBasicAuth("opencode", s.pass)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		var e struct {
			Message string `json:"message"`
		}
		json.Unmarshal(data, &e)
		if e.Message == "" {
			e.Message = clip(string(data), 200)
		}
		return ocStatus{resp.StatusCode, e.Message}
	}
	if out != nil {
		var env struct {
			Data json.RawMessage `json:"data"`
		}
		if json.Unmarshal(data, &env) == nil && len(env.Data) > 0 {
			return json.Unmarshal(env.Data, out)
		}
		return json.Unmarshal(data, out)
	}
	return nil
}

// events reads opencode's event stream for as long as the server lives, reconnecting.
func (s *ocServer) events() {
	for {
		req, _ := http.NewRequest("GET", s.base+"/api/event", nil)
		req.SetBasicAuth("opencode", s.pass)
		resp, err := http.DefaultClient.Do(req)
		if err == nil && resp.StatusCode == 200 {
			s.once.Do(func() { close(s.connected) })
			r := bufio.NewReaderSize(resp.Body, 1<<20)
			for {
				line, err := r.ReadBytes('\n')
				if bytes.HasPrefix(line, []byte("data:")) {
					s.dispatch(bytes.TrimSpace(line[5:]))
				}
				if err != nil {
					break
				}
			}
			resp.Body.Close()
		} else if resp != nil {
			resp.Body.Close()
		}
		select {
		case <-s.gone:
			return
		case <-time.After(time.Second):
		}
	}
}

// chat is the one a session belongs to; a subagent's session is its chat's.
func (s *ocServer) chat(sid string) *Chat {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.chats[sid]
}

// window is how much context the model takes, 0 till OpenCode has said. It's asked beside: this is called with
// a chat's lock held.
func (s *ocServer) window(model string) int {
	if s == nil {
		return 0
	}
	ref := ocModelRef(model, "")
	key := fmt.Sprint(ref["providerID"], "/", ref["id"])
	s.mu.Lock()
	defer s.mu.Unlock()
	if n := s.windows[key]; n > 0 || time.Since(s.asked) < 10*time.Second {
		return n
	}
	s.asked = time.Now()
	go func() {
		list, _ := s.models()
		s.mu.Lock()
		defer s.mu.Unlock()
		s.windows = map[string]int{}
		for _, m := range list {
			s.windows[m.Provider+"/"+m.ID] = m.Limit.Context
		}
	}()
	return 0
}

func (s *ocServer) forget(c *Chat) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, of := range s.chats {
		if of == c {
			delete(s.chats, id)
		}
	}
}

// lost: the server died; the chats that were working stop there.
func (s *ocServer) lost() {
	s.mu.Lock()
	seen := map[*Chat]bool{}
	for _, c := range s.chats {
		seen[c] = true
	}
	s.mu.Unlock()
	for c := range seen {
		c.mu.Lock()
		if c.oc.srv != s {
			c.mu.Unlock()
			continue
		}
		c.oc = ocOwn{}
		if !c.down {
			c.endBackground()
		}
		if c.busy() && !c.down {
			const why = "OpenCode stopped unexpectedly"
			c.finishOpenItems("interrupted")
			c.markSent(len(c.queued))
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: why, State: "error"})
			c.notifyStopped(why)
			c.state.TurnStart = nil
			c.setStatus("idle", "")
			c.emitState()
			c.roomBroke(why)
		}
		c.mu.Unlock()
	}
}

type ocData struct {
	Model struct {
		ID       string
		Provider string `json:"providerID"`
	} `json:"model"`
	SessionID string          `json:"sessionID"`
	MsgID     string          `json:"assistantMessageID"`
	Ordinal   int             `json:"ordinal"`
	Delta     string          `json:"delta"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	Content   []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error   json.RawMessage `json:"error"`
	InboxID string          `json:"inboxID"`
	Item    struct {
		Type    string `json:"type"`
		Payload struct {
			Text string `json:"text"`
		} `json:"payload"`
	} `json:"item"`
	ParentID string `json:"parentID"`
	Metadata struct {
		Session string `json:"sessionID"` // the subagent's that a step has started
	} `json:"metadata"`
	Tokens *struct {
		Input  int `json:"input"`
		Output int `json:"output"`
		Cache  struct {
			Read  int `json:"read"`
			Write int `json:"write"`
		} `json:"cache"`
	} `json:"tokens"`
	Cost   float64 `json:"cost"`
	Reason string  `json:"reason"`
}

func (s *ocServer) dispatch(raw []byte) {
	var ev struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(raw, &ev) != nil {
		return
	}
	defer func() {
		if p := recover(); p != nil {
			log.Printf("opencode: %s panicked: %v", ev.Type, p)
		}
	}()
	with := func(sid string, f func(*Chat)) {
		if c := s.chat(sid); c != nil {
			c.mu.Lock()
			defer c.mu.Unlock()
			if c.oc.srv == s {
				f(c)
			}
		}
	}
	switch ev.Type {
	case "form.created":
		var f struct {
			Form ocForm `json:"form"`
		}
		json.Unmarshal(ev.Data, &f)
		with(f.Form.SessionID, func(c *Chat) { c.ocQuestion(f.Form) })
		return
	case "shell.created":
		var d struct {
			Info struct {
				ID       string `json:"id"`
				File     string `json:"file"`
				Metadata struct {
					Session string `json:"sessionID"`
					Call    string `json:"callID"`
				} `json:"metadata"`
			} `json:"info"`
		}
		json.Unmarshal(ev.Data, &d)
		m := d.Info.Metadata
		with(m.Session, func(c *Chat) {
			if m.Session == c.meta.Session {
				c.ocShellStarted(d.Info.ID, ocShell{call: m.Call, file: d.Info.File})
			}
		})
		return
	case "shell.exited": // names no session
		var d struct {
			ID   string `json:"id"`
			Exit *int   `json:"exit"`
		}
		json.Unmarshal(ev.Data, &d)
		s.mu.Lock()
		of := map[*Chat]bool{}
		for _, c := range s.chats {
			of[c] = true
		}
		s.mu.Unlock()
		for c := range of {
			c.mu.Lock()
			c.ocShellEnded(d.ID, d.Exit)
			c.mu.Unlock()
		}
		return
	case "experimental.job.updated":
		var d struct {
			Info ocJob `json:"info"`
		}
		json.Unmarshal(ev.Data, &d)
		with(d.Info.Session, func(c *Chat) {
			if d.Info.Session == c.meta.Session { // not what a subagent runs
				c.ocJobUpdated(d.Info)
			}
		})
		return
	}
	if !strings.HasPrefix(ev.Type, "session.") && ev.Type != "permission.asked" {
		return
	}
	var d ocData
	json.Unmarshal(ev.Data, &d)
	if ev.Type == "session.created" { // a subagent's: what it asks is the chat's
		if c := s.chat(d.ParentID); c != nil {
			s.mu.Lock()
			s.chats[d.SessionID] = c
			s.mu.Unlock()
			go func() {
				c.mu.Lock()
				env := c.ocEnv()
				c.mu.Unlock()
				s.call("PUT", "/api/session/"+d.SessionID+"/environment", map[string]any{"variables": env}, nil)
			}()
		}
		return
	}
	with(d.SessionID, func(c *Chat) {
		if strings.HasPrefix(ev.Type, "session.step.") && !c.ocCharge(&d, ev.Data, ev.Type == "session.step.ended") {
			return
		}
		if card := c.oc.agents[d.SessionID]; card != "" && strings.HasPrefix(ev.Type, "session.tool.") {
			c.ocTool(ev.Type, &d, card)
		}
		switch {
		case ev.Type == "permission.asked":
			go c.ocPermission(s, d.SessionID, ev.Data)
		case d.SessionID == c.meta.Session:
			c.ocEvent(ev.Type, &d)
		case ev.Type == "session.tool.called": // a subagent's
			if ocShellCommand(d.Input) != "" {
				c.oc.cmds[d.ID] = d.Input
			}
		case ev.Type == "session.tool.success", ev.Type == "session.tool.failed":
			delete(c.oc.cmds, d.ID)
		case ev.Type == "session.step.ended": // its money is the chat's all the same
			c.ocCost += d.Cost
		}
	})
}

func ocShellCommand(input json.RawMessage) string {
	var in struct {
		Command string `json:"command"`
	}
	json.Unmarshal(input, &in)
	return in.Command
}

// ocTools: opencode's tool names and input keys as Claude Code's, so the app draws them as it
// draws Claude's (Bash, Read, Edit with file_path, old_string...).
var ocTools = map[string]string{"shell": "Bash", "bash": "Bash", "read": "Read", "write": "Write", "edit": "Edit",
	"multiedit": "MultiEdit", "grep": "Grep", "glob": "Glob", "webfetch": "WebFetch", "websearch": "WebSearch",
	"todowrite": "TodoWrite", "task": "Task", "subagent": "Task", "question": "AskUserQuestion"}

var ocKeys = map[string]string{"path": "file_path", "filePath": "file_path", "oldString": "old_string",
	"newString": "new_string", "replaceAll": "replace_all"}

func ocInput(raw json.RawMessage) json.RawMessage {
	var in map[string]any
	if json.Unmarshal(raw, &in) != nil {
		return raw
	}
	for k, v := range in {
		if to, ok := ocKeys[k]; ok {
			delete(in, k)
			in[to] = v
		}
	}
	out, _ := json.Marshal(in)
	return out
}

func ocToolName(name string) string {
	if n, ok := ocTools[name]; ok {
		return n
	}
	return name
}

func ocError(raw json.RawMessage) string {
	var e struct {
		Message string `json:"message"`
		Tag     string `json:"_tag"`
	}
	if json.Unmarshal(raw, &e) == nil && (e.Message != "" || e.Tag != "") {
		if e.Message != "" {
			return e.Message
		}
		return e.Tag
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return clip(string(raw), 300)
}

// ocEvent turns one opencode event into items and state. Caller holds c.mu.
func (c *Chat) ocEvent(t string, d *ocData) {
	block := func(kind string) string { return fmt.Sprintf("%s:%s%d", d.MsgID, kind[:1], d.Ordinal) }
	finish := func(id, text string) {
		it := c.item(id)
		if it == nil {
			return
		}
		cp := *it
		if text != "" {
			cp.Text = text
		}
		if strings.TrimSpace(cp.Text) == "" {
			c.del(id)
			return
		}
		cp.State = "done"
		cp.DurationMS = time.Since(it.TS).Milliseconds()
		c.put(&cp)
	}
	switch t {
	case "session.inbox.enqueued":
		if d.Item.Type == "synthetic" {
			c.ocHeard(d.Item.Payload.Text)
		}
	case "session.inbox.delivered":
		if id := c.ocInbox[d.InboxID]; id != "" {
			delete(c.ocInbox, d.InboxID)
			delete(c.loose, id)
			for i, q := range c.queued {
				if q == id {
					c.queued = append(c.queued[:i:i], c.queued[i+1:]...)
					break
				}
			}
			if it := c.item(id); it != nil {
				cp := *it
				cp.State = "sent"
				c.put(&cp)
			}
			c.emitState()
		}
	case "session.inbox.cancelled": // taken back (take_back.go)
		if id := c.ocInbox[d.InboxID]; id != "" {
			c.gaveBack(id, true)
		}
	case "session.execution.started":
		c.startTurnIfIdle()
		if c.state.Status == "idle" || c.state.Status == "starting" {
			c.setStatus("thinking", "")
		}
	case "session.reasoning.started":
		c.put(&Item{ID: block("reasoning"), Kind: "thinking", State: "streaming"})
		c.setStatus("thinking", "")
	case "session.reasoning.delta":
		c.appendTo(block("reasoning"), "text", d.Delta)
	case "session.reasoning.ended":
		finish(block("reasoning"), d.Text)
	case "session.text.started":
		c.put(&Item{ID: block("text"), Kind: "text", State: "streaming"})
		c.setStatus("writing", "")
	case "session.text.delta":
		c.appendTo(block("text"), "text", d.Delta)
	case "session.text.ended":
		finish(block("text"), d.Text)
	case "session.tool.input.started", "session.tool.input.delta", "session.tool.called", "session.tool.progress", "session.tool.success", "session.tool.failed":
		c.ocTool(t, d, "")
	case "session.step.ended":
		c.ocCost += d.Cost // nothing for the Go subscription
		if d.Tokens != nil {
			c.setContext(d.Tokens.Input+d.Tokens.Cache.Read+d.Tokens.Cache.Write+d.Tokens.Output, c.oc.srv.window(c.meta.Model))
			c.state.OutputTokens += d.Tokens.Output
		}
	case "session.compaction.started":
		c.startTurnIfIdle()
		c.setStatus("working", compactingWord)
	case "session.compaction.ended":
		c.compacted("Conversation compacted", d.Text)
		c.meta.ContextTokens = 0
		c.forgets() // how the tasks stand may not be in the summary: said again
		if c.isRoom() {
			go c.ocRemind()
		}
		c.setStatus("thinking", "")
		c.emitMeta()
	case "session.execution.succeeded", "session.execution.failed", "session.execution.interrupted":
		c.ocTurnEnded(t, d)
	}
}

// ocTool: a step begins, goes on or is over; with card it's a subagent's, shown there. Caller holds c.mu.
func (c *Chat) ocTool(t string, d *ocData, card string) {
	put := func(it *Item) {
		if card != "" {
			c.putStep(card, it)
			return
		}
		c.put(it)
		if it.State == "streaming" || it.State == "running" {
			c.setTool(it.Tool, it.Input)
		}
	}
	switch t {
	case "session.tool.input.started":
		id := "oc:" + d.ID
		c.tools[d.ID] = id
		put(&Item{ID: id, Kind: "tool", Tool: ocToolName(d.Name), ToolID: d.ID, State: "streaming"})
	case "session.tool.input.delta":
		if id := c.tools[d.ID]; id != "" {
			c.appendTo(id, "input_raw", d.Delta)
		}
	case "session.tool.called":
		id := c.tools[d.ID]
		it := c.item(id)
		if it == nil {
			return
		}
		cp := *it
		cp.Input, cp.InputRaw = ocInput(d.Input), ""
		cp.State, cp.TS = "running", time.Now()
		put(&cp)
	case "session.tool.progress":
		if it := c.item(c.tools[d.ID]); it != nil && it.Tool == "Task" && d.Metadata.Session != "" {
			if c.oc.agents == nil {
				c.oc.agents = map[string]string{}
			}
			c.oc.agents[d.Metadata.Session] = it.ID
		}
	case "session.tool.success", "session.tool.failed":
		id := c.tools[d.ID]
		it := c.item(id)
		if it == nil {
			return
		}
		cp := *it
		var parts []string
		for _, p := range d.Content {
			if p.Type == "text" {
				parts = append(parts, p.Text)
			}
		}
		cp.Result = clip(strings.Join(parts, "\n"), maxResult)
		cp.InputRaw = ""
		cp.DurationMS = time.Since(it.TS).Milliseconds()
		cp.State = "done"
		if cp.Tool == "Task" && cp.Bg != nil && cp.Bg.Status == "running" {
			cp.Result = "" // what OpenCode tells the model about it; the answer comes when there is one (ocHeard)
		}
		if t == "session.tool.failed" {
			cp.State = "error"
			if cp.Result == "" {
				cp.Result = ocError(d.Error)
			}
			if strings.Contains(strings.ToLower(cp.Result), "rejected") {
				cp.State = "denied"
			}
		}
		put(&cp)
		c.showPicture(&cp)
	}
}

// ocTurnEnded: caller holds c.mu.
func (c *Chat) ocTurnEnded(t string, d *ocData) {
	turn := &Item{ID: c.newID("turn"), Kind: "turn", CostUSD: c.ocCost}
	balanceSoon()
	if isGo(c.meta.Model) {
		goSoon(5 * time.Second)
	}
	if c.state.TurnStart != nil {
		turn.DurationMS = time.Since(*c.state.TurnStart).Milliseconds()
	}
	stopped := t == "session.execution.interrupted" && d.Reason == "user"
	switch {
	case t == "session.execution.failed":
		turn.Error = ocError(d.Error)
		if isGo(c.meta.Model) {
			turn.Error = goError(d.Error, turn.Error)
		} else {
			turn.Error = orError(d.Error, turn.Error)
			orHalt(turn.Error)
		}
		if text, until, hit := goLimitError(d.Error); hit {
			turn.Error = text
			if !until.IsZero() {
				turn.Until = until.Unix()
				goUsedUp(until)
			}
		}
	case t == "session.execution.interrupted" && !stopped && c.isRoom():
		turn.Error = "OpenCode stopped the work: " + d.Reason
	}
	c.noteLimit(turn)
	if turn.Error == "" && c.ocCost > 0 && paid(c.meta.Model) {
		orHalt("")
	}
	c.finishOpenItems("interrupted")
	if stopped {
		c.noteInterrupted()
		if jobs := c.ocJobs(); c.isRoom() && len(jobs) > 0 && !c.easing { // else their end would wake it, and it would go on
			go ocCancel(c.oc.srv, jobs)
		}
	}
	empty := turn.Error == "" && !stopped && c.emptyTurn()
	if empty {
		turn.State = "quiet"
	}
	c.compactTurn(turn)
	c.put(turn)
	c.meta.CostUSD += c.ocCost
	c.ocCost = 0
	c.meta.Updated = time.Now()
	c.lastUse = time.Now()
	c.state.TurnStart = nil
	if len(c.queued) > 0 {
		c.answeredBefore(turn, t == "session.execution.interrupted")
		c.setStatus("thinking", "")
	} else {
		c.setStatus("idle", "")
		if c.isRoom() {
			if of := getChat(c.meta.Of); of != nil {
				go of.roomTurnEnded(c.meta.Task, turn.Error, stopped)
			}
		} else {
			c.turnOver(turn, t == "session.execution.interrupted")
		}
	}
	c.emitMeta()
	c.emitState()
	c.scheduleSave()
}

// ocSend sends a message to the chat's opencode session, starting the server and the session
// if need be. Caller holds c.mu.
func (c *Chat) ocSend(itemID string, in messageIn, paths []string) (int, any) {
	compact := strings.TrimSpace(in.Text) == "/compact"
	if compact && c.busy() {
		return 409, coded(whyBusy, errBody("It's working: stop it first, then compact"))
	}
	session, was := c.meta.Session, c.meta.Told
	l := c.loosen(itemID, &in)
	s, err := c.ocOpen()
	if err != nil {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: err.Error(), State: "error"})
		return 500, errBody(err.Error())
	}
	if compact { // before what goes with a message, and what one takes out (ocForget): the task's rules stay
		it := &Item{ID: itemID, Kind: "user", Text: in.Text, From: in.From, Re: in.re, State: "sent"}
		c.putMessage(it, in.again)
		if err := c.ocCompact(s); err != nil {
			cp := *it
			cp.State = "failed"
			c.put(&cp)
			return 500, errBody("couldn't reach OpenCode: " + err.Error())
		}
		c.lastUse = time.Now()
		c.startTurnIfIdle()
		c.setStatus("working", compactingWord)
		c.emitState()
		return 200, map[string]any{"ok": true, "id": itemID}
	}
	text := in.Text
	note, tasksTold := c.tasksNote()
	c.withRules(&in)
	if note != "" {
		text = note + "\n\n" + text
	}
	if len(paths) > 0 {
		text = filesNote(paths, in.Files) + "\n\n" + text
	}
	if len(in.secretIDs) > 0 {
		text = secretsNote(in.secretIDs) + "\n\n" + text
	}
	for _, s := range []string{in.note, c.changedWord(session, was), c.movedWord(), c.meta.AfterCompact} {
		if s != "" {
			text = s + "\n\n" + text
		}
	}
	if in.rules != "" || !c.isRoom() || !strings.Contains(in.note, userNote) { // a word in the middle of the work brings no rules
		c.ocForget()
	}
	var refs []FileRef
	for i, f := range in.Files {
		refs = append(refs, FileRef{Name: filepath.Base(paths[i]), Size: f.Size})
	}
	it := &Item{ID: itemID, Kind: "user", Text: in.Text, Files: refs, Secrets: in.secretIDs, From: in.From, Re: in.re, State: "queued"}
	it.Takeable = l != nil
	for _, im := range in.Images {
		if im.Thumb != "" {
			it.Images = append(it.Images, im.Thumb)
		}
	}
	saveImages(c.meta.ID, itemID, in.Images)
	c.putMessage(it, in.again)
	c.queued = append(c.queued, itemID)
	var msg struct {
		ID string `json:"id"`
	}
	if c.meta.Handoff != "" { // after a switch from Claude: the conversation so far (handoff.go)
		text = c.meta.Handoff + "\n\n" + text
	}
	prompt := map[string]any{"text": text}
	if len(in.Images) > 0 {
		prompt["files"] = ocPictures(c.meta.ID, itemID, in.Images)
	}
	if err := s.call("POST", "/api/session/"+c.meta.Session+"/prompt", prompt, &msg); err != nil {
		c.queued = c.queued[:len(c.queued)-1]
		it.State = "failed"
		c.put(it)
		return 500, errBody("couldn't reach OpenCode: " + err.Error())
	}
	c.ocInbox[msg.ID] = itemID
	if l := c.loose[itemID]; l != nil {
		l.inbox = msg.ID
	}
	c.meta.Handoff, c.meta.AfterCompact, c.meta.MovedFrom, c.meta.TasksTold = "", "", "", tasksTold
	c.gaveRules(in, itemID)
	c.meta.Updated = time.Now()
	c.lastUse = time.Now()
	if !c.busy() {
		c.startTurnIfIdle()
		c.setStatus("thinking", "")
	}
	c.emitState()
	c.emitMeta()
	return 200, map[string]any{"ok": true, "id": itemID}
}

// ocCompact: its beginning and end come as events. Caller holds c.mu.
func (c *Chat) ocCompact(s *ocServer) error {
	return s.call("POST", "/api/session/"+c.meta.Session+"/compact", map[string]any{}, nil)
}

func (c *Chat) ocInterrupt() {
	if s := c.oc.srv; s != nil && c.meta.Session != "" {
		if err := s.call("POST", "/api/session/"+c.meta.Session+"/interrupt", nil, nil); err != nil {
			log.Printf("chat %s: interrupt: %v", c.meta.ID[:8], err)
		}
	}
}

func (c *Chat) ocSetModel(model, effort string) error {
	if c.oc.srv == nil {
		return nil // set when the session is opened
	}
	if err := c.oc.srv.call("POST", "/api/session/"+c.meta.Session+"/model", map[string]any{"model": ocModelRef(model, effort)}, nil); err != nil {
		return err
	}
	c.oc.model = model + "#" + effort
	return nil
}

// ocReply answers a permission request: once or reject.
func (c *Chat) ocReply(reqID string, allow bool, message string) error {
	session := c.oc.asks[reqID]
	delete(c.oc.asks, reqID)
	return c.ocReplyTo(session, reqID, allow, message)
}

func (c *Chat) ocReplyTo(session, reqID string, allow bool, message string) error {
	if c.oc.srv == nil {
		return errors.New("OpenCode isn't running any more")
	}
	if session == "" {
		session = c.meta.Session
	}
	body := map[string]any{"decision": "reject"}
	if allow {
		body["decision"] = "once"
	} else if message != "" {
		body["message"] = message
	}
	return c.oc.srv.call("POST", "/api/session/"+session+"/permission/"+reqID+"/reply", body, nil)
}

// ocPermission: opencode asks before a shell command or a step outside the folder. The gate
// decides as Claude's auto mode would; what it won't allow becomes a question on the phone.
func (c *Chat) ocPermission(s *ocServer, session string, raw json.RawMessage) {
	var r struct {
		ID        string   `json:"id"`
		Action    string   `json:"action"`
		Resources []string `json:"resources"`
		Metadata  struct {
			Files []struct {
				File  string `json:"file"`
				Patch string `json:"patch"`
			} `json:"files"`
		} `json:"metadata"`
		Source struct {
			ID string `json:"id"`
		} `json:"source"`
	}
	json.Unmarshal(raw, &r)
	dir, request, rules, agreed, task := c.gateContext()
	c.mu.Lock()
	// The whole command as the model wrote it: the request's resources are its pieces without
	// the && and | between them, and the gate took "brew info ... | head" for an install.
	command, cwd, ofShell := "", dir, false
	from, input := "", json.RawMessage(nil) // the tool that asks, and what it was given
	if it := c.item(c.tools[r.Source.ID]); it != nil {
		from, input = it.Tool, it.Input
	} else if in := c.oc.cmds[r.Source.ID]; in != nil { // a subagent's
		from, input = "Bash", in
	}
	if from == "Bash" {
		ofShell = ocShellCommand(input) != ""
		if r.Action == "shell" {
			command = ocShellCommand(input)
		}
		var in struct{ Workdir, Cwd string }
		json.Unmarshal(input, &in)
		if at := cmp.Or(in.Workdir, in.Cwd); at != "" {
			cwd = absIn(at, dir)
		}
	}
	reply := func(allow bool, message string) { // under c.mu
		if c.oc.srv != s {
			return // it has been closed meanwhile
		}
		if err := c.ocReplyTo(session, r.ID, allow, message); err != nil {
			log.Printf("chat %s: permission reply: %v", c.meta.ID[:8], err)
		}
	}
	// A command that goes beyond the folder is asked about twice, first for the folder: the question about the command itself comes
	// in any case (ocRules) and says what it does there.
	if ownCommand(command) || r.Action == "external_directory" && ofShell {
		reply(true, "")
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	if command != "" {
		r.Resources = []string{command}
	}
	if what := homeSearch(command, dir); what != "" { // as Claude's hook does (folders.go)
		log.Printf("chat %s: a search of the home folder stopped: %s", c.meta.ID[:8], clip(what, 80))
		c.mu.Lock()
		defer c.mu.Unlock()
		reply(false, searchRefusal(what))
		return
	}
	tool, asked := "Bash", map[string]any{"command": strings.Join(r.Resources, "\n")}
	if r.Action != "shell" {
		tool, asked = r.Action, map[string]any{"file_path": strings.Join(r.Resources, "\n")}
		if r.Action == "external_directory" {
			tool = "Outside the folder"
		}
	}
	step := Permit{Agent: agentName(engineOpenCode), Tool: tool, Input: mustJSON(asked), Dir: dir, Gate: true}
	if task { // what the user has said to it (permits.go)
		if how := c.permitHow(step, false); how == permitAllowed || how == permitDenied || how == permitOpen {
			c.mu.Lock()
			defer c.mu.Unlock()
			c.ocPermit(reply, r.ID, r.Source.ID, step, how)
			return
		}
	}
	c.mu.Lock()
	if !task && c.takePermit(tool, mustJSON(asked)) {
		defer c.mu.Unlock()
		reply(true, "")
		return
	}
	c.mu.Unlock()
	g := gateAction{Dir: dir, Request: request, Rules: rules, Agreed: agreed, Task: task, Action: r.Action, Resources: r.Resources, Cwd: cwd, Open: c.gateFolders(), Pieces: r.Action == "shell" && command == ""}
	if r.Action == "external_directory" && (from == "Read" || from == "Grep" || from == "Glob") {
		var in struct {
			Path string `json:"file_path"`
		}
		json.Unmarshal(input, &in)
		if in.Path != "" { // what it looks at there, not all that lies beside it
			g.Action, g.Resources = "read", []string{absIn(in.Path, dir)}
			if from != "Read" {
				g.Action = "grep"
			}
		}
	}
	for _, f := range r.Metadata.Files {
		g.Patch += f.Patch
	}
	v := c.gated(g)
	allow, why := v.allow, v.why
	if !v.judged {
		if why = "The gate couldn't decide"; task {
			why = gateCant
		}
	}
	how := ""
	if task && !allow && v.judged {
		step.Why = clip(oneLine(why), 600)
		how = c.permitHow(step, true)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ocCost += v.cost
	if allow {
		reply(true, "")
		return
	}
	if c.oc.srv != s {
		return
	}
	if how != "" {
		c.ocPermit(reply, r.ID, r.Source.ID, step, how)
		return
	}
	if task {
		c.ocRefused(session, r.ID, r.Source.ID, tool, asked, why)
		return
	}
	in, _ := json.Marshal(asked)
	id := "ask-" + r.ID
	c.asks[r.ID], c.oc.asks[r.ID] = id, session
	ask := &Item{ID: id, Kind: "ask", Tool: tool, ToolID: r.Source.ID, Input: in, RequestID: r.ID,
		Text: why, State: "pending"}
	c.put(ask)
	c.setStatus("waiting", "Waiting for you")
	notifyWaiting(c, ask)
}

// lastRequest is the user's latest message, for the gate. Caller holds c.mu.
func (c *Chat) lastRequest() string {
	for it := range c.backward() {
		if it.Kind == "user" && !appSaid(it.From) && strings.TrimSpace(it.Text) != "" {
			return it.Text
		}
	}
	return ""
}

// Questions: opencode's question tool opens a form; it becomes the app's question card, as
// Claude's AskUserQuestion does (a question per field, its options), and the answers go back
// as the form's values.
type ocForm struct {
	ID        string    `json:"id"`
	SessionID string    `json:"sessionID"`
	Title     string    `json:"title"`
	Fields    []ocField `json:"fields"`
}

type ocField struct {
	Key         string `json:"key"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Options     []struct {
		Value       string `json:"value"`
		Label       string `json:"label"`
		Description string `json:"description"`
	} `json:"options"`
}

// question is the field's text in the card, and the key its answer comes back under.
func (f ocField) question() string {
	if f.Description != "" {
		return f.Description
	}
	if f.Title != "" {
		return f.Title
	}
	return f.Key
}

// ocQuestion puts a form up as a question card. Caller holds c.mu.
func (c *Chat) ocQuestion(f ocForm) {
	if c.isRoom() { // its rules leave it no such tool; a plugin may still ask
		if err := c.oc.srv.call("DELETE", "/api/session/"+f.SessionID+"/form/"+f.ID, nil, nil); err != nil {
			log.Printf("chat %s: a question refused: %v", c.meta.ID[:8], err)
		}
		return
	}
	var qs []map[string]any
	for _, fl := range f.Fields {
		var opts []map[string]string
		for _, o := range fl.Options {
			opts = append(opts, map[string]string{"label": o.Label, "description": o.Description})
		}
		if fl.Type == "boolean" && len(opts) == 0 {
			opts = []map[string]string{{"label": "Yes"}, {"label": "No"}}
		}
		qs = append(qs, map[string]any{"question": fl.question(), "header": clip(fl.Title, 30),
			"options": opts, "multiSelect": fl.Type == "multiselect"})
	}
	in, _ := json.Marshal(map[string]any{"questions": qs})
	id := "ask-" + f.ID
	c.asks[f.ID] = id
	c.ocForms[f.ID] = f.Fields
	ask := &Item{ID: id, Kind: "ask", Tool: "AskUserQuestion", Input: in, RequestID: f.ID, Text: f.Title, State: "pending"}
	c.put(ask)
	c.setStatus("waiting", "Waiting for you")
	notifyWaiting(c, ask)
}

// ocAnswer sends the card's answers (question text → chosen labels, ", "-joined, or typed text)
// as the form's values; no answer cancels it. Caller holds c.mu.
func (c *Chat) ocAnswer(formID string, answers map[string]string, message string) error {
	s := c.oc.srv
	if s == nil {
		return errors.New("OpenCode isn't running any more")
	}
	fields := c.ocForms[formID]
	delete(c.ocForms, formID)
	path := "/api/session/" + c.meta.Session + "/form/" + formID
	if answers == nil {
		return s.call("DELETE", path, nil, nil)
	}
	out := map[string]any{}
	for _, f := range fields {
		a, ok := answers[f.question()]
		if !ok {
			continue
		}
		value := func(label string) string {
			for _, o := range f.Options {
				if o.Label == label {
					return o.Value
				}
			}
			return label // typed, not picked
		}
		switch f.Type {
		case "multiselect":
			var vs []string
			for _, l := range strings.Split(a, ", ") {
				if l != "" {
					vs = append(vs, value(l))
				}
			}
			out[f.Key] = vs
		case "boolean":
			out[f.Key] = a == "Yes"
		default:
			out[f.Key] = value(a)
		}
	}
	return s.call("POST", path+"/reply", map[string]any{"answer": out}, nil)
}
