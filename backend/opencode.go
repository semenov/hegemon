package main

// Chats on other models, through opencode (the user asked, Dec 9: OpenRouter models, the
// cheapest first; putting them into Claude Code was a hack to them). opencode is an agent of its
// own with an HTTP server: one `opencode serve` for all such chats, started on first use, each
// chat an opencode session in its folder. Its event stream (SSE) becomes our items, as Claude's
// stream-json does in claude.go. A chat's engine is chosen when it starts (a model "or:..."):
// the history lives in each agent, so Claude and opencode chats don't switch into each other.

import (
	"bufio"
	"bytes"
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

func ocModelRef(model string) map[string]any {
	provider := "openrouter"
	if isGo(model) {
		provider = "opencode-go"
	}
	return map[string]any{"providerID": provider, "id": ocModelID(model)}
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
	if p, err := exec.LookPath("opencode"); err == nil {
		return p
	}
	for _, p := range []string{"/opt/homebrew/bin/opencode", filepath.Join(homeDir, ".opencode", "bin", "opencode")} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "opencode"
}

type ocServer struct {
	base, pass string
	cmd        *exec.Cmd
	out        *tailBuffer
	connected  chan struct{}
	once       sync.Once
}

var (
	ocMu  sync.Mutex
	ocSrv *ocServer
)

// ocUp starts opencode's server if it isn't running and waits until its event stream is open.
func ocUp() (*ocServer, error) {
	ocMu.Lock()
	defer ocMu.Unlock()
	if ocSrv != nil {
		return ocSrv, nil
	}
	s, err := ocSpawn(func(s *ocServer) {
		ocMu.Lock()
		if ocSrv == s {
			ocSrv = nil
		}
		ocMu.Unlock()
		ocLost()
	})
	if err != nil {
		return nil, err
	}
	go s.events()
	select {
	case <-s.connected:
	case <-time.After(10 * time.Second):
		s.stop()
		return nil, errors.New("OpenCode's event stream didn't open")
	}
	ocSrv = s
	return s, nil
}

// ocSpawn starts a server and waits until it answers; gone (or nil) hears of its end.
func ocSpawn(gone func(*ocServer)) (*ocServer, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	b := make([]byte, 16)
	rand.Read(b)
	s := &ocServer{base: fmt.Sprintf("http://127.0.0.1:%d", port), pass: hex.EncodeToString(b),
		out: &tailBuffer{}, connected: make(chan struct{})}
	cmd := exec.Command(opencodeBin(), "serve", "--hostname", "127.0.0.1", "--port", fmt.Sprint(port))
	cmd.Dir = homeDir
	cmd.Env = append(cleanEnv(), "OPENCODE_SERVER_PASSWORD="+s.pass)
	if k := openrouterKey(); k != "" {
		cmd.Env = append(cmd.Env, "OPENROUTER_API_KEY="+k)
	}
	// In our process group (not a session of its own, as Claude's are): when launchd stops us,
	// it goes too, instead of serving on as an orphan.
	cmd.Stdout, cmd.Stderr = s.out, s.out
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("couldn't start OpenCode: %v", err)
	}
	s.cmd = cmd
	log.Printf("opencode: started (pid %d) on port %d", cmd.Process.Pid, port)
	go func() {
		err := cmd.Wait()
		log.Printf("opencode: exited (%v): %s", err, clip(lastLines(s.out.String(), 4), 400))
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
			cmd.Process.Signal(syscall.SIGTERM)
			return nil, fmt.Errorf("OpenCode didn't start: %s", clip(lastLines(s.out.String(), 4), 300))
		}
		time.Sleep(300 * time.Millisecond)
	}
	return s, nil
}

func (s *ocServer) stop() { s.cmd.Process.Signal(syscall.SIGTERM) }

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
		return fmt.Errorf("OpenCode: %s (%d)", e.Message, resp.StatusCode)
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
					ocDispatch(bytes.TrimSpace(line[5:]))
				}
				if err != nil {
					break
				}
			}
			resp.Body.Close()
		} else if resp != nil {
			resp.Body.Close()
		}
		ocMu.Lock()
		gone := ocSrv != s && ocSrv != nil
		ocMu.Unlock()
		if gone || s.cmd.ProcessState != nil {
			return
		}
		time.Sleep(time.Second)
	}
}

// ocChat is the chat of an opencode session.
func ocChat(sid string) *Chat {
	if sid == "" {
		return nil
	}
	chatsMu.Lock()
	defer chatsMu.Unlock()
	for _, c := range chats {
		if c.meta.Engine == "opencode" && c.meta.Session == sid {
			return c
		}
	}
	return nil
}

// ocLost: the server died; the chats that were working stop there.
func ocLost() {
	chatsMu.Lock()
	var list []*Chat
	for _, c := range chats {
		if c.meta.Engine == "opencode" {
			list = append(list, c)
		}
	}
	chatsMu.Unlock()
	for _, c := range list {
		c.mu.Lock()
		if c.busy() && !c.down {
			c.finishOpenItems("interrupted")
			c.markSent(len(c.queued))
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "OpenCode stopped unexpectedly", State: "error"})
			c.state.TurnStart = nil
			c.setStatus("idle", "")
			c.emitState()
		}
		c.mu.Unlock()
	}
}

type ocData struct {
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
	Tokens  *struct {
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

func ocDispatch(raw []byte) {
	var ev struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(raw, &ev) != nil || !strings.HasPrefix(ev.Type, "session.") && ev.Type != "permission.asked" && ev.Type != "form.created" {
		return
	}
	var d ocData
	json.Unmarshal(ev.Data, &d)
	if ev.Type == "form.created" {
		var f struct {
			Form ocForm `json:"form"`
		}
		json.Unmarshal(ev.Data, &f)
		if c := ocChat(f.Form.SessionID); c != nil {
			c.mu.Lock()
			c.ocQuestion(f.Form)
			c.mu.Unlock()
		}
		return
	}
	c := ocChat(d.SessionID)
	if c == nil {
		return
	}
	if ev.Type == "permission.asked" {
		go c.ocPermission(ev.Data)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ocEvent(ev.Type, &d)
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
	case "session.inbox.delivered":
		if id := c.ocInbox[d.InboxID]; id != "" {
			delete(c.ocInbox, d.InboxID)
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
	case "session.tool.input.started":
		id := "oc:" + d.ID
		c.tools[d.ID] = id
		c.put(&Item{ID: id, Kind: "tool", Tool: ocToolName(d.Name), ToolID: d.ID, State: "streaming"})
		c.setTool(ocToolName(d.Name), nil)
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
		c.put(&cp)
		c.setTool(cp.Tool, cp.Input)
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
		if t == "session.tool.failed" {
			cp.State = "error"
			if cp.Result == "" {
				cp.Result = ocError(d.Error)
			}
			if strings.Contains(strings.ToLower(cp.Result), "rejected") {
				cp.State = "denied"
			}
		}
		c.put(&cp)
	case "session.step.ended":
		c.ocCost += d.Cost // nothing for the Go subscription
		if d.Tokens != nil {
			c.setContext(d.Tokens.Input+d.Tokens.Cache.Read+d.Tokens.Cache.Write+d.Tokens.Output, 0)
			c.state.OutputTokens += d.Tokens.Output
		}
	case "session.compaction.started":
		c.startTurnIfIdle()
		c.setStatus("working", "Compacting the conversation")
	case "session.compaction.ended":
		c.put(&Item{ID: c.newID("n"), Kind: "compact", Text: "Conversation compacted", Summary: d.Text})
		c.meta.ContextTokens = 0
		c.emitMeta()
	case "session.execution.succeeded", "session.execution.failed", "session.execution.interrupted":
		turn := &Item{ID: c.newID("turn"), Kind: "turn", CostUSD: c.ocCost}
		balanceSoon()
		if isGo(c.meta.Model) {
			goSoon(5 * time.Second)
		}
		if c.state.TurnStart != nil {
			turn.DurationMS = time.Since(*c.state.TurnStart).Milliseconds()
		}
		if t == "session.execution.failed" {
			turn.Error = ocError(d.Error)
			if isGo(c.meta.Model) {
				turn.Error = goError(d.Error, turn.Error)
			}
			if text, until, hit := goLimitError(d.Error); hit {
				turn.Error = text
				if !until.IsZero() {
					turn.Until = until.Unix()
				}
			}
		}
		c.finishOpenItems("interrupted")
		if t == "session.execution.interrupted" && d.Reason == "user" {
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Interrupted"})
		}
		c.put(turn)
		c.meta.CostUSD += c.ocCost
		c.ocCost = 0
		c.meta.Updated = time.Now()
		c.state.TurnStart = nil
		if len(c.queued) > 0 {
			c.setStatus("thinking", "")
		} else {
			c.setStatus("idle", "")
			if turn.Error != "" || t == "session.execution.interrupted" {
				c.dropFresh()
			}
			if t != "session.execution.interrupted" {
				c.notifyAnswer(turn)
			}
			go c.autoStep()
		}
		c.emitMeta()
		c.emitState()
		c.scheduleSave()
	}
}

// ocSend sends a message to the chat's opencode session, starting the server and the session
// if need be. Caller holds c.mu.
func (c *Chat) ocSend(itemID string, in messageIn, paths []string) (int, any) {
	if len(in.Images) > 0 {
		return 400, errBody("Pictures don't go to OpenCode chats yet")
	}
	text := in.Text
	if len(paths) > 0 {
		text = filesNote(paths, in.Files) + "\n\n" + text
	}
	if len(in.secretIDs) > 0 {
		text = secretsNote(in.secretIDs) + "\n\n" + text
	}
	if in.note != "" {
		text = in.note + "\n\n" + text
	}
	s, err := ocUp()
	if err != nil {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: err.Error(), State: "error"})
		return 500, errBody(err.Error())
	}
	if c.meta.Session == "" {
		var ses struct {
			ID string `json:"id"`
		}
		err := s.call("POST", "/api/session", map[string]any{
			"location": map[string]string{"directory": c.projectDir()}, "model": ocModelRef(c.meta.Model),
			"permissions": ocRules, "title": c.meta.Title}, &ses)
		if err != nil || ses.ID == "" {
			msg := fmt.Sprintf("Couldn't start the OpenCode session: %v", err)
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: msg, State: "error"})
			return 500, errBody(msg)
		}
		c.meta.Session, c.meta.Started = ses.ID, true
		c.meta.ModelID = ocModelID(c.meta.Model)
		c.scheduleSave()
	}
	var refs []FileRef
	for i, f := range in.Files {
		refs = append(refs, FileRef{Name: filepath.Base(paths[i]), Size: f.Size})
	}
	it := &Item{ID: itemID, Kind: "user", Text: in.Text, Files: refs, Secrets: in.secretIDs, From: in.From, State: "queued"}
	c.put(it)
	if strings.TrimSpace(in.Text) == "/compact" {
		it.State = "sent"
		c.put(it)
		if err := s.call("POST", "/api/session/"+c.meta.Session+"/compact", map[string]any{}, nil); err != nil {
			return 500, errBody(err.Error())
		}
		return 200, map[string]any{"ok": true, "id": itemID}
	}
	c.queued = append(c.queued, itemID)
	var msg struct {
		ID string `json:"id"`
	}
	if c.meta.Handoff != "" { // after a switch from Claude: the conversation so far (handoff.go)
		text = c.meta.Handoff + "\n\n" + text
	}
	if err := s.call("POST", "/api/session/"+c.meta.Session+"/prompt", map[string]any{"text": text}, &msg); err != nil {
		c.queued = c.queued[:len(c.queued)-1]
		it.State = "failed"
		c.put(it)
		return 500, errBody("couldn't reach OpenCode: " + err.Error())
	}
	c.ocInbox[msg.ID] = itemID
	c.meta.Handoff = ""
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

func (c *Chat) ocInterrupt() {
	if s, err := ocUp(); err == nil && c.meta.Session != "" {
		if err := s.call("POST", "/api/session/"+c.meta.Session+"/interrupt", nil, nil); err != nil {
			log.Printf("chat %s: interrupt: %v", c.meta.ID[:8], err)
		}
	}
}

func (c *Chat) ocSetModel(model string) error {
	if c.meta.Session == "" {
		return nil // the session starts with it
	}
	s, err := ocUp()
	if err != nil {
		return err
	}
	return s.call("POST", "/api/session/"+c.meta.Session+"/model", map[string]any{"model": ocModelRef(model)}, nil)
}

// ocReply answers a permission request: once or reject.
func (c *Chat) ocReply(reqID string, allow bool, message string) error {
	s, err := ocUp()
	if err != nil {
		return err
	}
	body := map[string]any{"decision": "reject"}
	if allow {
		body["decision"] = "once"
	} else if message != "" {
		body["message"] = message
	}
	return s.call("POST", "/api/session/"+c.meta.Session+"/permission/"+reqID+"/reply", body, nil)
}

// ocPermission: opencode asks before a shell command or a step outside the folder. The gate
// decides as Claude's auto mode would; what it won't allow becomes a question on the phone.
func (c *Chat) ocPermission(raw json.RawMessage) {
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
	c.mu.Lock()
	request, dir := c.lastRequest(), c.projectDir()
	// The whole command as the model wrote it: the request's resources are its pieces without
	// the && and | between them, and the gate took "brew info ... | head" for an install.
	command := ""
	if it := c.item(c.tools[r.Source.ID]); it != nil && r.Action == "shell" {
		var in struct {
			Command string `json:"command"`
		}
		json.Unmarshal(it.Input, &in)
		command = in.Command
	}
	c.mu.Unlock()
	if command != "" {
		r.Resources = []string{command}
	}
	if what := homeSearch(command, dir); what != "" { // as Claude's hook does (folders.go)
		log.Printf("chat %s: a search of the home folder stopped: %s", c.meta.ID[:8], clip(what, 80))
		c.mu.Lock()
		defer c.mu.Unlock()
		if err := c.ocReply(r.ID, false, searchRefusal(what)); err != nil {
			log.Printf("chat %s: permission reply: %v", c.meta.ID[:8], err)
		}
		return
	}
	g := gateAction{Dir: dir, Request: request, Action: r.Action, Resources: r.Resources}
	for _, f := range r.Metadata.Files {
		g.Patch += f.Patch
	}
	allow, why, cost := gate(g)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ocCost += cost
	if allow {
		log.Printf("chat %s: gate allowed %s %s (%s)", c.meta.ID[:8], r.Action, clip(strings.Join(r.Resources, " "), 80), why)
		if err := c.ocReply(r.ID, true, ""); err != nil {
			log.Printf("chat %s: permission reply: %v", c.meta.ID[:8], err)
		}
		return
	}
	log.Printf("chat %s: gate asks about %s %s (%s)", c.meta.ID[:8], r.Action, clip(strings.Join(r.Resources, " "), 80), why)
	tool, input := "Bash", map[string]any{"command": strings.Join(r.Resources, "\n")}
	if r.Action != "shell" {
		tool, input = r.Action, map[string]any{"file_path": strings.Join(r.Resources, "\n")}
		if r.Action == "external_directory" {
			tool = "Outside the folder"
		}
	}
	in, _ := json.Marshal(input)
	id := "ask-" + r.ID
	c.asks[r.ID] = id
	ask := &Item{ID: id, Kind: "ask", Tool: tool, ToolID: r.Source.ID, Input: in, RequestID: r.ID,
		Text: why, State: "pending"}
	c.put(ask)
	c.setStatus("waiting", "Waiting for you")
	notifyWaiting(c, ask)
}

func (c *Chat) engine() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.meta.Engine
}

// lastRequest is the user's latest message, for the gate. Caller holds c.mu.
func (c *Chat) lastRequest() string {
	for i := len(c.items) - 1; i >= 0; i-- {
		if it := c.items[i]; it.Kind == "user" && it.From != fromRestart && strings.TrimSpace(it.Text) != "" {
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
	s, err := ocUp()
	if err != nil {
		return err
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
