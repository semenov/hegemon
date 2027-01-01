package main

// What Codex's threads do, as our items in Claude Code's shapes, so the app draws them as it draws
// Claude's: a command is Bash, a patch an Edit or a Write per file, its plan TodoWrite. The protocol is
// `codex app-server generate-ts --experimental --out <dir>` of the version installed (built on 0.153.4).

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strings"
	"time"
)

type cxItem struct {
	Type     string  `json:"type"`
	ID       string  `json:"id"`
	ClientID *string `json:"clientId"`
	Text     string  `json:"text"`
	Status   string  `json:"status"` // inProgress | completed | failed | declined
	// commandExecution
	Command   string  `json:"command"`
	ProcessID *string `json:"processId"`
	Output    *string `json:"aggregatedOutput"`
	Exit      *int    `json:"exitCode"`
	// fileChange
	Changes []cxChange `json:"changes"`
	// reasoning
	Summary []string `json:"summary"`
	// mcpToolCall, dynamicToolCall
	Server    string          `json:"server"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
	Result    json.RawMessage `json:"result"`
	Error     *cxError        `json:"error"`
	// webSearch
	Query  string `json:"query"`
	Action *struct {
		Type    string   `json:"type"`
		Query   string   `json:"query"`
		Queries []string `json:"queries"`
		URL     string   `json:"url"`
	} `json:"action"`
	// imageView, imageGeneration
	Path  string `json:"path"`
	Saved string `json:"savedPath"`
	// collabAgentToolCall, subAgentActivity (subagents.go)
	Prompt      *string  `json:"prompt"`
	Receivers   []string `json:"receiverThreadIds"`
	Kind        string   `json:"kind"` // started | interacted | interrupted | completed
	AgentThread string   `json:"agentThreadId"`
	AgentPath   string   `json:"agentPath"`
}

type cxChange struct {
	Path string `json:"path"`
	Kind struct {
		Type string `json:"type"` // add | delete | update
	} `json:"kind"`
	Diff string `json:"diff"`
}

// cxRun is a command that runs. One still running when its turn ends is in the background from then on.
type cxRun struct {
	turn, process string
	out           []byte   // the end of what it has written, until there's a file
	file          *os.File // where a background command's output goes (background_live.go reads it)
	size          int64    // of the file
}

func (r *cxRun) write(s string) {
	if r.file != nil {
		n, _ := r.file.WriteString(s)
		if r.size += int64(n); r.size > cxOutputMost {
			r.cut()
		}
		return
	}
	if r.out = append(r.out, s...); len(r.out) > maxResult {
		r.out = r.out[len(r.out)-maxResult:]
	}
}

// The file is only to look at, by its end: Codex itself has the output for the model. So past this only its end stays, and the
// command goes on, where Claude's is stopped (runaway.go).
var cxOutputMost int64 = 16 << 20

func (r *cxRun) cut() {
	b := make([]byte, min(outputEnds, r.size))
	n, _ := r.file.ReadAt(b, r.size-int64(len(b)))
	r.file.Truncate(0)
	r.file.Seek(0, io.SeekStart)
	n, _ = r.file.Write(b[:n])
	r.size = int64(n)
}

func (r *cxRun) end() {
	if r.file != nil {
		r.file.Close()
		os.Remove(r.file.Name())
		r.file = nil
	}
}

type cxParams struct {
	ThreadID string  `json:"threadId"`
	TurnID   string  `json:"turnId"`
	ItemID   string  `json:"itemId"`
	Delta    string  `json:"delta"`
	Index    int     `json:"summaryIndex"`
	Item     *cxItem `json:"item"`
	Turn     *struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Error  *struct {
			Message string          `json:"message"`
			Info    json.RawMessage `json:"codexErrorInfo"`
		} `json:"error"`
	} `json:"turn"`
	Plan []struct {
		Step   string `json:"step"`
		Status string `json:"status"`
	} `json:"plan"`
	Usage *struct {
		Total struct {
			Total int64 `json:"totalTokens"`
		} `json:"total"`
		Last   cxCounts `json:"last"`
		Window *int     `json:"modelContextWindow"`
	} `json:"tokenUsage"`
	Thread *struct {
		ID     string  `json:"id"`
		Parent *string `json:"parentThreadId"`
	} `json:"thread"`
	RequestID json.RawMessage `json:"requestId"`
	Message   string          `json:"message"`
	ToModel   string          `json:"toModel"`
}

func (s *cxServer) dispatch(l cxLine) { s.route(l, atOnce) }

// route finds the chat an event is for, and has do handle it.
func (s *cxServer) route(l cxLine, do func(*Chat, func())) {
	defer func() {
		if p := recover(); p != nil {
			log.Printf("codex: %s panicked: %v", l.Method, p)
		}
	}()
	if l.Method == "account/rateLimits/updated" {
		var lim cxLimits
		json.Unmarshal(l.Params, &lim)
		setCodexLimits(lim)
		return
	}
	var p cxParams
	json.Unmarshal(l.Params, &p)
	s.mu.Lock()
	c := s.threads[p.ThreadID]
	if l.Method == "thread/started" && p.Thread != nil && p.Thread.Parent != nil { // a subagent's: its questions are the chat's
		if c = s.threads[*p.Thread.Parent]; c != nil {
			s.threads[p.Thread.ID] = c
		}
	}
	s.mu.Unlock()
	if c == nil {
		if len(l.ID) > 0 {
			s.refuse(l.ID, "no such chat")
		}
		return
	}
	do(c, func() { s.event(c, l, &p) })
}

func (s *cxServer) event(c *Chat, l cxLine, p *cxParams) {
	defer func() {
		if p := recover(); p != nil {
			log.Printf("codex: %s panicked: %v", l.Method, p)
		}
	}()
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case c.cx.srv != s:
		if len(l.ID) > 0 {
			s.refuse(l.ID, "the chat has moved on")
		}
	case len(l.ID) > 0:
		c.cxAsked(l, p)
	case l.Method == "item/autoApprovalReview/completed":
		c.cxReviewed(l.Params)
	case p.ThreadID == c.meta.Session:
		c.cxEvent(l.Method, p)
	default:
		if l.Method == "thread/tokenUsage/updated" {
			c.codexCharge(p)
		}
		c.cxAgentEvent(l.Method, p)
	}
}

func cxItemID(id string) string { return "cx:" + id }

// cxEvent turns one notification into items and state. Caller holds c.mu.
func (c *Chat) cxEvent(method string, p *cxParams) {
	id := cxItemID(p.ItemID)
	switch method {
	case "turn/started":
		c.cx.turn, c.cx.signed, c.cx.stopping = p.Turn.ID, false, false
		c.startTurnIfIdle()
		if c.state.Status == "idle" || c.state.Status == "starting" {
			c.setStatus("thinking", "")
		}
	case "item/started":
		if p.Item != nil {
			c.cxStarted(p.Item, p.TurnID)
		}
	case "item/completed":
		if p.Item != nil {
			c.cxCompleted(p.Item, p.TurnID)
		}
	case "item/agentMessage/delta":
		c.cxWrite(id, p.Delta)
	case "item/reasoning/summaryTextDelta":
		it := c.item(id)
		if it == nil {
			return
		}
		if c.cx.reason[id] != p.Index && it.Text != "" {
			c.appendTo(id, "text", "\n\n")
		}
		c.cx.reason[id] = p.Index
		c.appendTo(id, "text", p.Delta)
	case "item/commandExecution/outputDelta":
		if r := c.cx.runs[id]; r != nil {
			r.write(p.Delta)
		}
	case "turn/plan/updated":
		c.cxPlan(p)
	case "thread/tokenUsage/updated":
		if u := p.Usage; u != nil {
			window := 0
			if u.Window != nil {
				window = *u.Window
			}
			c.setContext(int(u.Last["total"]), window)
			if c.codexCharge(p) {
				c.state.OutputTokens += int(u.Last["output"])
			}
		}
	case "model/rerouted":
		if p.ToModel != "" {
			c.meta.ModelID = p.ToModel
			c.emitMeta()
		}
	case "serverRequest/resolved": // answered, or not needed any more
		if req := cxRequestID(p.RequestID); c.asks[req] != "" {
			if it := c.item(c.asks[req]); it != nil && it.State == "pending" {
				cp := *it
				cp.State = "cancelled"
				c.put(&cp)
			}
			delete(c.asks, req)
			delete(c.cx.asks, req)
			if len(c.asks) == 0 && c.state.Status == "waiting" {
				c.setStatus("working", "")
			}
		}
	case "warning", "guardianWarning":
		log.Printf("chat %s: codex: %s", c.meta.ID[:8], clip(oneLine(p.Message), 200))
	case "turn/completed":
		if p.Turn != nil {
			c.cxTurnEnded(p)
		}
	}
}

// cxTools are the tool items of one of Codex's, still without their outcome: a patch is one per file.
func cxTools(x *cxItem) []*Item {
	tool := func(name string, input any) *Item {
		return &Item{ID: cxItemID(x.ID), Kind: "tool", Tool: name, ToolID: x.ID, Input: mustJSON(input)}
	}
	switch x.Type {
	case "commandExecution":
		return []*Item{tool("Bash", map[string]any{"command": cxCommand(x.Command)})}
	case "fileChange":
		var out []*Item
		for i, ch := range x.Changes {
			it := tool(cxFileTool(ch))
			if i > 0 {
				it.ID += fmt.Sprintf("-%d", i)
			}
			out = append(out, it)
		}
		return out
	case "mcpToolCall", "dynamicToolCall":
		name := x.Tool
		if x.Server != "" {
			name = "mcp__" + x.Server + "__" + x.Tool
		}
		it := tool(name, nil)
		it.Input = x.Arguments
		return []*Item{it}
	case "webSearch":
		if a := x.Action; a != nil && a.URL != "" {
			return []*Item{tool("WebFetch", map[string]any{"url": a.URL})}
		} else if a != nil && x.Query == "" {
			if x.Query = a.Query; x.Query == "" {
				x.Query = strings.Join(a.Queries, ", ")
			}
		}
		return []*Item{tool("WebSearch", map[string]any{"query": x.Query})}
	case "imageView":
		return []*Item{tool("Read", map[string]any{"file_path": x.Path})}
	case "imageGeneration":
		return []*Item{tool("Write", map[string]any{"file_path": x.Saved})}
	case "collabAgentToolCall", "subAgentActivity":
		if _, description, prompt, ok := x.agentTask(); ok { // else waiting for one, closing it
			return []*Item{tool("Task", map[string]any{"description": description, "prompt": prompt})}
		}
	}
	return nil
}

// cxFileTool is a file's change as Claude's tools have it.
func cxFileTool(ch cxChange) (string, any) {
	switch ch.Kind.Type {
	case "add":
		return "Write", map[string]any{"file_path": ch.Path, "content": ch.Diff}
	case "delete":
		return "Delete", map[string]any{"file_path": ch.Path}
	}
	edits := cxEdits(ch.Diff)
	if len(edits) == 1 {
		edits[0]["file_path"] = ch.Path
		return "Edit", edits[0]
	}
	return "MultiEdit", map[string]any{"file_path": ch.Path, "edits": edits}
}

// cxEdits are a unified diff's hunks, each as the text before and after.
func cxEdits(diff string) []map[string]any {
	var out []map[string]any
	var before, after []string
	flush := func() {
		if len(before)+len(after) > 0 {
			out = append(out, map[string]any{"old_string": strings.Join(before, "\n"), "new_string": strings.Join(after, "\n")})
		}
		before, after = nil, nil
	}
	in := false
	for _, l := range strings.Split(strings.TrimSuffix(diff, "\n"), "\n") {
		switch {
		case strings.HasPrefix(l, "@@"):
			flush()
			in = true
		case !in || strings.HasPrefix(l, `\`): // the files' names; "\ No newline at end of file"
		case strings.HasPrefix(l, "-"):
			before = append(before, l[1:])
		case strings.HasPrefix(l, "+"):
			after = append(after, l[1:])
		default:
			l = strings.TrimPrefix(l, " ")
			before, after = append(before, l), append(after, l)
		}
	}
	flush()
	return out
}

var cxShell = regexp.MustCompile(`^(?:/\S*/)?(?:zsh|bash|sh) -l?i?c `)

// cxCommand is the command as the model wrote it, without the shell Codex runs it in:
// /bin/zsh -lc 'echo "it'\”s"'.
func cxCommand(s string) string {
	loc := cxShell.FindStringIndex(s)
	if loc == nil {
		return s
	}
	var b strings.Builder
	quote := byte(0)
	rest := s[loc[1]:]
	for i := 0; i < len(rest); i++ {
		ch := rest[i]
		switch {
		case quote == '\'' && ch != '\'':
			b.WriteByte(ch)
		case quote == '"' && ch == '\\' && i+1 < len(rest) && strings.IndexByte("\"\\$`", rest[i+1]) >= 0,
			quote == 0 && ch == '\\' && i+1 < len(rest):
			i++
			b.WriteByte(rest[i])
		case ch == quote && quote != 0:
			quote = 0
		case quote != 0:
			b.WriteByte(ch)
		case ch == '\'' || ch == '"':
			quote = ch
		case ch == ' ' || ch == '\n' || ch == '\t':
			return s // more than one word: not what we think it is
		default:
			b.WriteByte(ch)
		}
	}
	if quote != 0 {
		return s
	}
	return b.String()
}

func (c *Chat) cxStarted(x *cxItem, turn string) {
	id := cxItemID(x.ID)
	switch x.Type {
	case "userMessage":
		if x.ClientID != nil {
			c.cxTaken(*x.ClientID)
		}
	case "agentMessage":
		c.put(&Item{ID: id, Kind: "text", State: "streaming"})
		c.cxWrite(id, x.Text)
		c.setStatus("writing", "")
	case "reasoning":
		c.put(&Item{ID: id, Kind: "thinking", State: "streaming"})
		c.setStatus("thinking", "")
	case "contextCompaction":
		c.setStatus("working", compactingWord)
	default:
		for _, it := range cxTools(x) {
			it.State = "running"
			c.put(it)
			c.setTool(it.Tool, it.Input)
		}
		if x.Type == "commandExecution" && c.item(id) != nil {
			c.cx.runs[id] = &cxRun{turn: turn}
			c.cxProcess(id, x)
		}
	}
}

// cxProcess learns the number Codex knows the command by; with a question first it comes at the end.
func (c *Chat) cxProcess(id string, x *cxItem) {
	if r := c.cx.runs[id]; r != nil && x.ProcessID != nil {
		r.process = *x.ProcessID
	}
}

func (c *Chat) cxCompleted(x *cxItem, turn string) {
	id := cxItemID(x.ID)
	switch x.Type {
	case "userMessage":
		return
	case "agentMessage", "reasoning":
		text := x.Text
		if x.Type == "reasoning" {
			text = strings.Join(x.Summary, "\n\n")
			delete(c.cx.reason, id)
		} else {
			if text == "" {
				text = c.cx.raw[id]
			}
			text = cxShown(text, false)
			delete(c.cx.raw, id)
		}
		it := c.item(id)
		if it == nil {
			it = &Item{ID: id, Kind: map[bool]string{true: "thinking", false: "text"}[x.Type == "reasoning"], TS: time.Now()}
		}
		cp := *it
		if text != "" || x.Type == "agentMessage" {
			cp.Text = text
		}
		if strings.TrimSpace(cp.Text) == "" {
			c.del(id)
			return
		}
		cp.State, cp.DurationMS = "done", time.Since(it.TS).Milliseconds()
		c.put(&cp)
		return
	case "contextCompaction":
		c.compacted("Conversation compacted", cxSummary(c.cx.path))
		// The instructions stay, the notes may not be in the summary: said again if they still hold.
		c.meta.PromptRev, c.meta.Told, c.meta.Heard = c.meta.ThreadRev, c.meta.ThreadTold, c.meta.ThreadHeard
		c.forgets()
		c.meta.ContextTokens = 0
		c.emitMeta()
		return
	}
	result, state := x.outcome()
	if thread, _, _, ok := x.agentTask(); ok && state != "error" { // begun: its end comes from its own thread
		if c.item(id) == nil {
			c.cxStarted(x, turn)
		}
		c.cxAgentOf(thread, id)
		return
	}
	if x.Type == "collabAgentToolCall" && x.Tool == "closeAgent" { // no more of it is wanted
		for _, thread := range x.Receivers {
			if a := c.cx.agents[thread]; a != nil && c.item(a.card) != nil && c.item(a.card).State == "running" {
				c.endAgent(a.card, "done", a.said)
			}
		}
	}
	run := c.cx.runs[id]
	for _, it := range cxTools(x) {
		old := c.item(it.ID)
		if old == nil { // some come whole
			it.State, it.Result = state, result
			c.put(it)
			continue
		}
		if old.State == "interrupted" { // Stop ended it, and its card says so
			continue
		}
		cp := *old
		if x.Type != "commandExecution" { // a search's words, a picture's file, come at the end
			cp.Input = it.Input
		}
		cp.Result, cp.State = result, state
		cp.DurationMS = time.Since(old.TS).Milliseconds()
		if old.Bg != nil { // it ran on after its turn
			b := *old.Bg
			b.Status, cp.State = "completed", "done"
			if state == "error" {
				b.Status = "failed"
			}
			cp.Bg = &b
		}
		c.put(&cp)
		c.showPicture(&cp)
		if cp.Bg != nil {
			c.lastUse = time.Now()
			if c.isRoom() || x.Exit == nil || *x.Exit >= 0 { // the user's own Stop needs no answer in a chat
				var in struct {
					Command string `json:"command"`
				}
				json.Unmarshal(cp.Input, &in)
				how := "finished"
				if x.Exit != nil {
					how = fmt.Sprintf("exit code %d", *x.Exit)
				}
				go c.cxWake("A command", clip(in.Command, 500), how, "The end of its output", clip(lastLines(plainOutput(result), 40), 4000))
			}
			c.cxBackgroundEnded(cp.Bg.Task, x.Exit)
		}
	}
	if run != nil {
		run.end()
		delete(c.cx.runs, id)
	}
	c.scheduleSave()
}

// outcome is a step's result and state.
func (x *cxItem) outcome() (result, state string) {
	state = "done"
	switch x.Status {
	case "failed":
		state = "error"
	case "declined":
		return "", "denied"
	}
	switch {
	case x.Type == "commandExecution":
		if x.Output != nil {
			result = clip(plainOutput(*x.Output), maxResult)
		}
		if x.Exit != nil && *x.Exit > 0 { // as Claude Code's results begin; -1 is one we stopped
			result = strings.TrimSpace(fmt.Sprintf("Exit code %d\n%s", *x.Exit, result))
		}
	case x.Error != nil:
		result = clip(x.Error.Message, maxResult)
	case len(x.Result) > 0:
		var r struct {
			Content json.RawMessage `json:"content"`
		}
		if json.Unmarshal(x.Result, &r) == nil && len(r.Content) > 0 {
			result = clip(resultText(r.Content), maxResult)
		}
	}
	return result, state
}

// cxPlan shows Codex's plan as Claude's list of steps, one card a turn.
func (c *Chat) cxPlan(p *cxParams) {
	todos := []map[string]string{}
	for _, s := range p.Plan {
		st := s.Status
		if st == "inProgress" {
			st = "in_progress"
		}
		todos = append(todos, map[string]string{"content": s.Step, "status": st})
	}
	id := cxItemID("plan-" + p.TurnID)
	it := &Item{ID: id, Kind: "tool", Tool: "TodoWrite", ToolID: "plan-" + p.TurnID, State: "done"}
	if old := c.item(id); old != nil {
		cp := *old
		it = &cp
	}
	it.Input = mustJSON(map[string]any{"todos": todos})
	c.put(it)
}

// cxSummary is what the last compact left, from Codex's record of the thread; "" where OpenAI made it
// (then it's encrypted).
func cxSummary(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		var l struct {
			Type    string `json:"type"`
			Payload struct {
				Message string `json:"message"`
			} `json:"payload"`
		}
		if !strings.Contains(lines[i][:min(len(lines[i]), 200)], `"compacted"`) || json.Unmarshal([]byte(lines[i]), &l) != nil || l.Type != "compacted" {
			continue
		}
		s := l.Payload.Message
		if _, after, ok := strings.Cut(s, "assist with your own analysis:\n"); ok {
			s = after
		}
		return strings.TrimSpace(s)
	}
	return ""
}

const cxSignedOut = "Codex is signed out: run `codex login` in a terminal on the " + computer + ", then send the message again"

func (c *Chat) cxTurnEnded(p *cxParams) {
	turn := &Item{ID: c.newID("turn"), Kind: "turn"}
	if c.state.TurnStart != nil {
		turn.DurationMS = time.Since(*c.state.TurnStart).Milliseconds()
		a, thread, since := c.allocation(), c.meta.Session, *c.state.TurnStart
		time.AfterFunc(2*time.Second, func() { codexReviews(a, thread, since) }) // Codex writes them down meanwhile
	}
	if e := p.Turn.Error; e != nil {
		turn.Error = e.Message
		// Without any login the server's own words come instead of the code.
		if string(e.Info) == `"unauthorized"` || strings.Contains(e.Message, "401 Unauthorized") {
			turn.Error, c.cx.signed = cxSignedOut, true
		}
	}
	c.noteLimit(turn)
	if e := p.Turn.Error; e != nil && string(e.Info) == `"usageLimitExceeded"` {
		turn.Limit = true
	}
	s, signed := c.cx.srv, c.cx.signed // cxClose and a fresh start below forget them
	stopped := p.Turn.Status == "interrupted"
	if stopped && !c.cx.stopping {
		stopped, turn.Error = false, "Codex's automatic review turned down several steps in a row"
	}
	if turn.Error == "" {
		if cxNoLogin.Swap(false) {
			go goOnSignedIn(engineCodex)
		}
	} else if c.cx.signed {
		cxNoLogin.Store(true)
	}
	if c.cx.turn == p.Turn.ID {
		c.cx.turn = "" // else a message has begun the next one already
	}
	c.cxLeave(p.Turn.ID, stopped && !c.easing)
	c.cxCutShort()
	c.finishOpenItems("interrupted")
	if stopped {
		c.dropReviews()
	}
	c.cx.asks = map[string]cxAsk{}
	if stopped {
		c.noteInterrupted()
	}
	empty := turn.Error == "" && !stopped && c.emptyTurn()
	if empty {
		turn.State = "quiet"
	}
	c.compactTurn(turn)
	failed := turn.Error // put may take it off (newsTurn)
	c.put(turn)
	c.meta.Updated = time.Now()
	c.lastUse = time.Now()
	c.state.TurnStart = nil
	if len(c.queued) > 0 {
		c.answeredBefore(turn, stopped)
		c.startTurnIfIdle()
		c.setStatus("thinking", "")
		time.AfterFunc(2*time.Second, c.cxResend) // unless a turn that takes them starts by itself
	} else {
		c.setStatus("idle", "")
		if strings.Contains(failed, "load workspace requirements") {
			// It stays with the loaded thread: the next turn failed the same way, and one loaded anew didn't.
			c.cxClose()
		}
		if of := getChat(c.meta.Of); c.isRoom() {
			if of != nil {
				go func(task string) {
					if s != nil && turn.Limit && turn.Until == 0 { // when it ends, for the queue (limitOf)
						if err := s.askLimits(); err != nil {
							log.Printf("codex: %v", err)
						}
					}
					of.roomTurnEnded(task, turn.Error, stopped)
				}(c.meta.Task)
			}
		} else {
			c.turnOver(turn, stopped)
		}
	}
	c.emitMeta()
	c.emitState()
	c.scheduleSave()
	if s == nil {
		return
	}
	if signed {
		go s.signedOut()
	} else {
		go func() {
			if err := s.askLimits(); err != nil {
				log.Printf("codex: %v", err)
			}
			if turn.Limit && turn.Until == 0 { // known only now
				c.mu.Lock()
				defer c.mu.Unlock()
				if it := c.item(turn.ID); it != nil { // as it is now: the user may have said not to go on
					cp := *it
					if c.noteLimit(&cp); cp.Until > 0 {
						c.put(&cp)
					}
				}
			}
		}()
	}
}

// signedOut: a server keeps the login it started with, so the next message gets a new one, after the
// user has signed in again.
func (s *cxServer) signedOut() {
	if !s.unused(0) {
		return
	}
	cxMu.Lock()
	if cxSrv == s {
		cxSrv = nil
	}
	cxMu.Unlock()
	s.stop()
}

// cxLeave: commands the turn started and didn't wait for go on in the background; after Stop they're
// ended, since Codex itself leaves them.
func (c *Chat) cxLeave(turn string, stopped bool) {
	for id, r := range c.cx.runs {
		it := c.item(id)
		if it == nil || r.file != nil || r.turn != turn {
			continue
		}
		if r.process == "" || stopped {
			if r.process != "" {
				go c.cx.srv.call("thread/backgroundTerminals/terminate", map[string]any{"threadId": c.meta.Session, "processId": r.process}, nil)
			}
			delete(c.cx.runs, id)
			continue
		}
		f, err := os.CreateTemp("", "lunokod-codex-*.out")
		if err != nil {
			log.Printf("chat %s: codex: %v", c.meta.ID[:8], err)
			continue
		}
		f.Write(r.out)
		r.out, r.file = nil, f
		var in struct {
			Command string `json:"command"`
		}
		json.Unmarshal(it.Input, &in)
		name := commandTitle(in.Command).en
		if name == "" {
			name = clip(oneLine(in.Command), 80)
		}
		cp := *it
		cp.State, cp.Bg = "done", &Background{Task: r.process, Type: "bash", Status: "running"}
		c.put(&cp)
		c.bgItems[r.process], c.bgOut[r.process] = id, f.Name()
		c.bgList = append(c.bgList, BgTask{Task: r.process, Type: "bash", Description: name, Start: it.TS.UnixMilli()})
	}
	if stopped {
		for thread, a := range c.cx.agents {
			if it := c.item(a.card); it != nil && it.State == "running" {
				c.cxStopAgent(thread, a)
			}
		}
	} else {
		c.cxAgentsStay()
	}
	c.showBackground()
}

func (c *Chat) cxBackgroundEnded(task string, exit *int) {
	t := taskLine{TaskID: task, Status: "completed"}
	if exit != nil && *exit != 0 {
		t.Status, t.Summary = "failed", fmt.Sprintf("exit code %d", *exit)
		if *exit < 0 {
			t.Status = "stopped"
			c.updateBg(task, func(it *Item) { it.Bg.Status = "stopped" })
		}
	}
	c.bgEnded(t)
}

// bgEnded takes a task off the background's list, for the engines that name each end by itself.
func (c *Chat) bgEnded(t taskLine) {
	task := t.TaskID
	c.noteEnd(t)
	for i, b := range c.bgList {
		if b.Task == task {
			c.bgList = append(c.bgList[:i:i], c.bgList[i+1:]...)
			break
		}
	}
	delete(c.bgItems, task)
	delete(c.bgOut, task)
	c.showBackground()
}

// ---- what Codex asks ----

// cxAsk is a request of Codex's that waits for the user.
type cxAsk struct {
	id        json.RawMessage
	method    string
	params    json.RawMessage
	questions []cxQuestion
}

type cxQuestion struct {
	ID       string `json:"id"`
	Header   string `json:"header"`
	Question string `json:"question"`
	Options  []struct {
		Label       string `json:"label"`
		Description string `json:"description"`
	} `json:"options"`
}

// cxRequestID: the numbers begin anew with each server, the cards stay.
func cxRequestID(id json.RawMessage) string { return "cx-" + strings.Trim(string(id), `"`) }

// cxAsked puts a request up as a card; what the phone has no card for is turned down. Caller holds c.mu.
func (c *Chat) cxAsked(l cxLine, p *cxParams) {
	var r struct {
		Reason  string `json:"reason"`
		Command string `json:"command"`
		Network *struct {
			Host string `json:"host"`
		} `json:"networkApprovalContext"`
		Permissions struct {
			Network *struct {
				Enabled *bool `json:"enabled"`
			} `json:"network"`
			Files *struct {
				Read    []string `json:"read"`
				Write   []string `json:"write"`
				Entries []struct {
					Access string          `json:"access"`
					Path   json.RawMessage `json:"path"`
				} `json:"entries"`
			} `json:"fileSystem"`
		} `json:"permissions"`
		Questions  []cxQuestion `json:"questions"`
		Cwd        string       `json:"cwd"`
		ServerName string       `json:"serverName"`
		Mode       string       `json:"mode"`
		Message    string       `json:"message"`
		Schema     struct {
			Required []string `json:"required"`
		} `json:"requestedSchema"`
	}
	json.Unmarshal(l.Params, &r)
	ask := &Item{Kind: "ask", ToolID: p.ItemID, Text: r.Reason, State: "pending"}
	switch l.Method {
	case "item/commandExecution/requestApproval":
		if r.Network != nil && r.Command == "" {
			ask.Tool, ask.Input = "Network", mustJSON(map[string]any{"detail": r.Network.Host})
			break
		}
		ask.Tool, ask.Input = "Bash", mustJSON(map[string]any{"command": cxCommand(r.Command)})
	case "item/fileChange/requestApproval":
		var files []string
		for i := 0; ; i++ {
			id := cxItemID(p.ItemID)
			if i > 0 {
				id += fmt.Sprintf("-%d", i)
			}
			it := c.item(id)
			if it == nil {
				break
			}
			var in struct {
				File string `json:"file_path"`
			}
			json.Unmarshal(it.Input, &in)
			files = append(files, tildePath(in.File))
		}
		ask.Tool, ask.Input = "ChangeFiles", mustJSON(map[string]any{"detail": strings.Join(files, "\n")})
	case "item/permissions/requestApproval":
		var want []string
		if n := r.Permissions.Network; n != nil && n.Enabled != nil && *n.Enabled {
			want = append(want, "network")
		}
		if f := r.Permissions.Files; f != nil {
			for _, x := range f.Read {
				want = append(want, "read "+tildePath(x))
			}
			for _, x := range f.Write {
				want = append(want, "write "+tildePath(x))
			}
			if len(f.Read)+len(f.Write) == 0 {
				for _, e := range f.Entries {
					want = append(want, e.Access+" "+string(e.Path))
				}
			}
		}
		ask.Tool, ask.Input = "MoreAccess", mustJSON(map[string]any{"detail": strings.Join(want, "\n")})
	case "mcpServer/elicitation/request":
		if r.Mode == "url" || len(r.Schema.Required) > 0 { // a form to fill in, a page to open: not from here
			c.cx.srv.reply(l.ID, map[string]any{"action": "decline", "content": nil, "_meta": nil})
			return
		}
		ask.Tool, ask.Input = "Confirm", mustJSON(map[string]any{"server": r.ServerName, "detail": r.Message})
	case "item/tool/requestUserInput":
		var qs []map[string]any
		for _, q := range r.Questions {
			opts := []map[string]string{}
			for _, o := range q.Options {
				opts = append(opts, map[string]string{"label": o.Label, "description": o.Description})
			}
			qs = append(qs, map[string]any{"question": q.Question, "header": clip(q.Header, 30), "options": opts, "multiSelect": false})
		}
		ask.Tool, ask.Input = "AskUserQuestion", mustJSON(map[string]any{"questions": qs})
	default:
		log.Printf("chat %s: codex asks %s: turned down", c.meta.ID[:8], l.Method)
		c.cx.srv.refuse(l.ID, "not supported here")
		return
	}
	req := cxRequestID(l.ID)
	ask.RequestID, ask.ID = req, c.newID("ask")
	c.asks[req] = ask.ID
	c.cx.asks[req] = cxAsk{id: l.ID, method: l.Method, params: l.Params, questions: r.Questions}
	if l.Method != "item/tool/requestUserInput" && softGateJudge != nil {
		go c.cxGateAsked(c.cx.srv, req, ask, r.Cwd)
		return
	}
	c.cxShowAsked(req, ask)
}

// cxGateAsked runs Lunokod's soft check on a Codex approval request before putting a card before the user. No lock held.
func (c *Chat) cxGateAsked(s *cxServer, req string, ask *Item, cwd string) {
	allow, judged, why := c.softGate(c.gateActionFor(ask.Tool, ask.Input, cwd))
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cx.srv != s {
		return
	}
	if _, ok := c.cx.asks[req]; !ok {
		return
	}
	if allow {
		if err := c.cxAnswer(req, true, nil, ""); err != nil {
			log.Printf("chat %s: codex: %v", c.meta.ID[:8], err)
		}
		delete(c.asks, req)
		return
	}
	if judged && why != "" && ask.Text == "" {
		ask.Text = why
	}
	c.cxShowAsked(req, ask)
}

// cxShowAsked finishes an approval request that wasn't auto-allowed. Caller holds c.mu.
func (c *Chat) cxShowAsked(req string, ask *Item) {
	if c.isRoom() { // what doesn't go to the reviewer: nobody is there
		ask.State, ask.Answer = "denied", "Nobody is here to answer"
		if err := c.cxAnswer(req, false, nil, autoDenied); err != nil {
			log.Printf("chat %s: codex: %v", c.meta.ID[:8], err)
		}
		delete(c.asks, req)
		c.put(ask)
		return
	}
	c.put(ask)
	c.setStatus("waiting", "Waiting for you")
	notifyWaiting(c, ask)
}

// cxAnswer passes the user's word on. Caller holds c.mu.
func (c *Chat) cxAnswer(req string, allow bool, answers map[string]string, message string) error {
	a, ok := c.cx.asks[req]
	if !ok || c.cx.srv == nil {
		return fmt.Errorf("Codex isn't running any more")
	}
	var result any
	switch a.method {
	case "item/permissions/requestApproval":
		var p struct {
			Permissions map[string]json.RawMessage `json:"permissions"`
		}
		json.Unmarshal(a.params, &p)
		grant := map[string]json.RawMessage{}
		for k, v := range p.Permissions {
			if allow && string(v) != "null" {
				grant[k] = v
			}
		}
		result = map[string]any{"permissions": grant, "scope": "turn"}
	case "mcpServer/elicitation/request":
		result = map[string]any{"action": "decline", "content": nil, "_meta": nil}
		if allow {
			result = map[string]any{"action": "accept", "content": map[string]any{}, "_meta": nil}
		}
	case "item/tool/requestUserInput":
		out := map[string]any{}
		for _, q := range a.questions {
			if v := answers[q.Question]; allow && v != "" {
				out[q.ID] = map[string]any{"answers": []string{v}}
			}
		}
		result = map[string]any{"answers": out}
	default:
		result = map[string]string{"decision": map[bool]string{true: "accept", false: "decline"}[allow]}
	}
	if err := c.cx.srv.reply(a.id, result); err != nil {
		return err
	}
	delete(c.cx.asks, req)
	if message = strings.TrimSpace(message); !allow && message != "" && c.cx.turn != "" { // why not: Codex's "no" has no words
		s, p := c.cx.srv, map[string]any{"threadId": c.meta.Session, "expectedTurnId": c.cx.turn, "input": []any{cxText(message)}}
		go s.call("turn/steer", p, nil)
	}
	return nil
}
