package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// claudeProc is one `claude -p` in stream-json mode: user messages and control requests go in on
// stdin, everything Claude does comes out on stdout, one JSON object per line.
type claudeProc struct {
	cmd     *exec.Cmd
	leash   *tether
	stdin   io.WriteCloser
	in      agentInput
	done    chan struct{}
	stopped bool // we ended it (idle, model change, delete): not an error
	stderr  *tailBuffer
	nextReq atomic.Int64
	// What Claude has spent so far: its results carry this running total, not the turn's own.
	spent    float64
	readOnly bool    // started so that it can't write to the project (lanes.go)
	copy     int     // started in this copy of the project (copies.go)
	heard    *having // what its system prompt speaks of (has.go): what a session begun or compacted in it knows
}

func (p *claudeProc) write(v any) error { return p.tell(v, nil) }

// tell writes it after what was written before, beside the chat's lock. late (or nil) hears of an error that didn't come at once; Claude is
// ended by then.
func (p *claudeProc) tell(v any, late func(error)) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return p.in.put(p.stdin, append(data, '\n'), func(err error) {
		if late != nil {
			late(err)
		}
		p.end()
	})
}

func (p *claudeProc) control(req map[string]any) (string, error) {
	id := fmt.Sprintf("lunokod-%d", p.nextReq.Add(1))
	return id, p.write(map[string]any{"type": "control_request", "request_id": id, "request": req})
}

// stop ends it because we want it to.
func (p *claudeProc) stop() {
	p.stopped = true
	p.end()
}

// end closes stdin (Claude exits when its input ends) and ends it with its commands if it lingers. Without waiting for a write that
// hangs on a Claude that doesn't read.
func (p *claudeProc) end() {
	p.in.close(p.stdin)
	go func() {
		select {
		case <-p.done:
		case <-time.After(p.in.patience()):
			endAgent(p.leash, p.cmd, p.done)
		}
	}()
}

type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (t *tailBuffer) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, b...)
	if len(t.buf) > 8192 {
		t.buf = t.buf[len(t.buf)-8192:]
	}
	return len(b), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.buf))
}

// claudeInstructions go to its system prompt; what changes for a session that goes on: promptRev, has.go. Caller holds c.mu.
func (c *Chat) claudeInstructions() string {
	return paragraphs(repliesPrompt, c.askingRules(), backgroundPrompt, secretsPrompt, c.foldersWords(), stepsPrompt) + c.ownPrompt()
}

// ensureProc starts Claude for the chat if it isn't running. Caller holds c.mu.
func (c *Chat) ensureProc() error {
	if c.proc != nil {
		return nil
	}
	dir := c.projectDir()
	if err := folderReady(dir); err != nil {
		return err
	}
	heard := c.hasNow()
	args := []string{"-p",
		"--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
		"--include-partial-messages", "--replay-user-messages",
		"--permission-mode", conf().PermissionMode, "--permission-prompt-tool", "stdio",
		"--append-system-prompt", c.claudeInstructions(),
	}
	if m := claudeRuns(c.meta.Model); m != "" {
		args = append(args, "--model", m)
	}
	if c.meta.Effort != "" {
		args = append(args, "--effort", c.meta.Effort)
	}
	if s := claudeSettings(answersIn, c.isRoom()); s != "" {
		args = append(args, "--settings", s)
	}
	// Files sent from the phone are saved there (files.go): Claude may read them.
	if err := os.MkdirAll(filesDir(c.meta.ID), 0o700); err == nil {
		args = append(args, "--add-dir", filesDir(c.meta.ID))
	}
	if c.isRoom() && os.MkdirAll(filesDir(c.meta.Of), 0o700) == nil { // what's attached to the task is there
		args = append(args, "--add-dir", filesDir(c.meta.Of))
	}
	if c.meta.Started {
		args = append(args, "--resume", c.session())
	} else {
		args = append(args, "--session-id", c.session())
	}
	bin := claudeBin()
	if c.meta.ReadOnly {
		var err error
		if bin, args, err = guarded(dir, bin, args); err != nil {
			return err
		}
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(cleanEnv(), c.localEnv()...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	p := &claudeProc{cmd: cmd, stdin: stdin, done: make(chan struct{}), stderr: &tailBuffer{}, readOnly: c.meta.ReadOnly, copy: c.meta.Copy, heard: &heard}
	cmd.Stderr = p.stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("couldn't start claude: %v", err)
	}
	p.leash = leash(cmd, 0) // left without its input it would go on with its turn
	log.Printf("chat %s: claude started (pid %d) in %s", c.meta.ID[:8], cmd.Process.Pid, dir)
	c.proc = p
	listChanged() // the list shows whether Claude is running
	c.blocks, c.msgID = nil, ""
	p.control(map[string]any{"subtype": "initialize"})

	go func() {
		r := bufio.NewReaderSize(stdout, 1<<20)
		for {
			line, err := r.ReadBytes('\n')
			if len(line) > 1 {
				c.handleLine(p, line)
			}
			if err != nil {
				break
			}
		}
		err := cmd.Wait()
		p.leash.over()
		c.mu.Lock()
		died, session := !p.stopped && !c.down, c.session()
		c.mu.Unlock()
		if died {
			endOrphans(session)
		}
		close(p.done)
		c.procExited(p, err)
	}()
	return nil
}

func (c *Chat) procExited(p *claudeProc, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.proc != p || c.down {
		return
	}
	c.proc = nil
	log.Printf("chat %s: claude exited (%v)", c.meta.ID[:8], err)
	wasBusy := c.busy()
	for _, id := range c.queued {
		if it := c.item(id); it != nil {
			cp := *it
			cp.State = "failed"
			c.put(&cp)
		}
	}
	c.queued, c.loose = nil, nil
	c.endBackground()
	c.finishOpenItems("interrupted")
	if !p.stopped {
		msg := "Claude stopped unexpectedly"
		if p.in.gaveUp() {
			msg = "Claude didn't answer and was ended. What it hasn't taken is kept: send it again"
		} else if tail := p.stderr.String(); tail != "" {
			msg += ": " + clip(lastLines(tail, 6), 600)
		}
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: msg, State: "error"})
		if wasBusy {
			c.notifyStopped(msg)
			c.roomBroke(msg)
		}
	} else if wasBusy {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Stopped"})
	}
	c.state.TurnStart = nil
	c.setStatus("idle", "")
	c.emitState()
	listChanged()
}

// roomBroke tells the queue that the agent died in the middle of a task: else it takes it for a silence, and asks how it's
// going 20 s later as if nothing had happened. Caller holds c.mu.
func (c *Chat) roomBroke(why string) {
	if of := getChat(c.meta.Of); c.isRoom() && of != nil {
		go of.roomTurnEnded(c.meta.Task, why, false)
	}
}

// finishOpenItems ends whatever was still streaming or waiting when a turn ended abruptly.
func (c *Chat) finishOpenItems(toolState string) {
	still := map[string]bool{} // agents at work in the background: their steps go on
	for _, it := range c.items {
		if it.Kind == "tool" && it.ToolID != "" && (it.Bg != nil && it.Bg.Status == "running" || still[it.Parent]) {
			still[it.ToolID] = true
		}
		switch {
		case still[it.Parent]:
		case it.Kind == "tool" && (it.State == "running" || it.State == "streaming"):
			cp := *it
			cp.State, cp.InputRaw = toolState, ""
			c.put(&cp)
		case (it.Kind == "text" || it.Kind == "thinking") && it.State == "streaming":
			cp := *it
			cp.State = "done"
			c.put(&cp)
		case it.Kind == "ask" && it.State == "pending" && it.Review == nil: // that one Codex doesn't wait for
			cp := *it
			cp.State = "cancelled"
			c.put(&cp)
		}
	}
	c.asks = map[string]string{}
}

func lastLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// ---- reading what Claude streams ----

type streamLine struct {
	Type            string          `json:"type"`
	Subtype         string          `json:"subtype"`
	Event           *apiEvent       `json:"event"`
	Message         *apiMessage     `json:"message"`
	ParentToolUseID string          `json:"parent_tool_use_id"`
	IsReplay        bool            `json:"isReplay"`
	UUID            string          `json:"uuid"`
	SessionID       string          `json:"session_id"`
	Model           string          `json:"model"`
	Status          string          `json:"status"`
	RequestID       string          `json:"request_id"`
	Request         json.RawMessage `json:"request"`
	Response        json.RawMessage `json:"response"`
	// result
	DurationMS   int64    `json:"duration_ms"`
	TotalCostUSD float64  `json:"total_cost_usd"`
	IsError      bool     `json:"is_error"`
	Result       string   `json:"result"`
	Errors       []string `json:"errors"`
	// thinking_tokens
	EstimatedTokens int `json:"estimated_tokens"`
	// rate_limit_event
	RateLimitInfo json.RawMessage `json:"rate_limit_info"`
	// user: a tool's result as data; for a background command, where its output goes
	ToolUseResult json.RawMessage `json:"tool_use_result"`
	// result: per model, with its context window
	ModelUsage map[string]struct {
		ContextWindow int `json:"contextWindow"`
	} `json:"modelUsage"`
	// result: what this turn alone used, per model (total_cost_usd is the session's)
	SinceLast map[string]struct {
		CostUSD float64 `json:"costUSD"`
	} `json:"model_usage_since_last_result"`
	// compact_boundary
	CompactMetadata *struct {
		PreTokens  int `json:"pre_tokens"`
		PostTokens int `json:"post_tokens"`
	} `json:"compact_metadata"`
}

type apiEvent struct {
	Type         string      `json:"type"`
	Index        int         `json:"index"`
	Message      *apiMessage `json:"message"`
	ContentBlock *apiBlock   `json:"content_block"`
	Delta        *apiDelta   `json:"delta"`
	Usage        *struct {
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type apiDelta struct {
	Type        string `json:"type"`
	Text        string `json:"text"`
	Thinking    string `json:"thinking"`
	PartialJSON string `json:"partial_json"`
}

type apiMessage struct {
	ID      string          `json:"id"`
	Role    string          `json:"role"`
	Model   string          `json:"model"`
	Content json.RawMessage `json:"content"`
	Usage   *apiUsage       `json:"usage"`
}

type apiUsage struct {
	InputTokens         int `json:"input_tokens"`
	CacheCreationTokens int `json:"cache_creation_input_tokens"`
	CacheReadTokens     int `json:"cache_read_input_tokens"`
	OutputTokens        int `json:"output_tokens"`
}

// context is what the conversation fills: everything sent, plus the answer.
func (u *apiUsage) context() int {
	return u.InputTokens + u.CacheCreationTokens + u.CacheReadTokens + u.OutputTokens
}

type apiBlock struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Text      string          `json:"text"`
	Thinking  string          `json:"thinking"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

func (m *apiMessage) blocks() []apiBlock {
	if m == nil || len(m.Content) == 0 {
		return nil
	}
	if m.Content[0] == '"' {
		var s string
		json.Unmarshal(m.Content, &s)
		return []apiBlock{{Type: "text", Text: s}}
	}
	var bs []apiBlock
	json.Unmarshal(m.Content, &bs)
	return bs
}

const maxResult = 24 << 10

func (c *Chat) handleLine(p *claudeProc, line []byte) {
	var d streamLine
	if err := json.Unmarshal(line, &d); err != nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.proc != p {
		return
	}
	c.lastUse = time.Now()
	c.lines++
	switch d.Type {
	case "stream_event":
		if d.Event != nil {
			c.onStreamEvent(d.Event, d.ParentToolUseID)
		}
	case "assistant":
		c.onAssistant(d.Message, d.ParentToolUseID)
	case "user":
		c.onUser(&d)
	case "result":
		a := c.allocation()
		a.Model = c.meta.ModelID
		claudeCharge(a, line)
		c.onResult(&d)
	case "system":
		if strings.HasPrefix(d.Subtype, "task_") || d.Subtype == "background_tasks_changed" {
			c.onTask(d.Subtype, line)
		} else {
			c.onSystem(&d)
		}
	case "control_request":
		c.onControlRequest(d.RequestID, d.Request)
	case "control_response":
		c.onControlResponse(d.Response)
	case "rate_limit_event":
		setLimits(d.RateLimitInfo)
	}
}

func (c *Chat) startTurnIfIdle() {
	if c.state.TurnStart == nil {
		now := time.Now()
		c.state.TurnStart = &now
		c.state.ThinkingTokens, c.state.OutputTokens = 0, 0
	}
}

func (c *Chat) onStreamEvent(ev *apiEvent, parent string) {
	if parent != "" {
		return // subagents' messages arrive whole, as "assistant" lines
	}
	switch ev.Type {
	case "message_start":
		if ev.Message != nil {
			c.msgID = ev.Message.ID
			c.streamed[c.msgID] = true
		}
		c.blocks = map[int]string{}
	case "content_block_start":
		cb := ev.ContentBlock
		if cb == nil || c.blocks == nil {
			return
		}
		id := fmt.Sprintf("%s:%d", c.msgID, ev.Index)
		switch cb.Type {
		case "text":
			c.put(&Item{ID: id, Kind: "text", State: "streaming"})
			c.setStatus("writing", "")
		case "thinking", "redacted_thinking":
			c.put(&Item{ID: id, Kind: "thinking", State: "streaming"})
			c.setStatus("thinking", "")
		case "tool_use", "server_tool_use":
			c.put(&Item{ID: id, Kind: "tool", Tool: cb.Name, ToolID: cb.ID, State: "streaming"})
			c.tools[cb.ID] = id
			c.setTool(cb.Name, nil)
		default:
			return
		}
		c.blocks[ev.Index] = id
	case "content_block_delta":
		id := c.blocks[ev.Index]
		if id == "" || ev.Delta == nil {
			return
		}
		switch ev.Delta.Type {
		case "text_delta":
			c.appendTo(id, "text", ev.Delta.Text)
		case "thinking_delta":
			c.appendTo(id, "text", ev.Delta.Thinking)
		case "input_json_delta":
			c.appendTo(id, "input_raw", ev.Delta.PartialJSON)
		}
	case "content_block_stop":
		id := c.blocks[ev.Index]
		it := c.item(id)
		if it == nil {
			return
		}
		cp := *it
		switch it.Kind {
		case "text", "thinking":
			if it.Kind == "text" && strings.TrimSpace(it.Text) == "" {
				c.del(id)
				return
			}
			cp.State = "done"
			cp.DurationMS = time.Since(it.TS).Milliseconds()
		case "tool":
			if json.Valid([]byte(it.InputRaw)) {
				cp.Input = json.RawMessage(it.InputRaw)
			}
			cp.InputRaw = ""
			cp.State = "running"
			cp.TS = time.Now() // the input is complete: the tool's run time counts from here
			c.setTool(it.Tool, cp.Input)
		}
		c.put(&cp)
	case "message_delta":
		if ev.Usage != nil {
			c.state.OutputTokens += ev.Usage.OutputTokens
		}
	}
}

func (c *Chat) onAssistant(m *apiMessage, parent string) {
	if m == nil {
		return
	}
	if m.Model != "" && m.Model != c.meta.ModelID && parent == "" && !strings.HasPrefix(m.Model, "<") {
		c.meta.ModelID = m.Model
		c.emitMeta()
	}
	if parent == "" && m.Usage != nil {
		c.setContext(m.Usage.context(), 0)
	}
	streamed := c.streamed[m.ID] && parent == ""
	for i, b := range m.blocks() {
		switch b.Type {
		case "tool_use", "server_tool_use":
			if id, ok := c.tools[b.ID]; ok {
				if it := c.item(id); it != nil {
					cp := *it
					cp.Input, cp.InputRaw = b.Input, ""
					if cp.State == "streaming" {
						cp.State = "running"
						cp.TS = time.Now()
					}
					c.put(&cp)
					c.setTool(b.Name, b.Input)
				}
				continue
			}
			id := fmt.Sprintf("%s:t:%s", m.ID, b.ID)
			c.tools[b.ID] = id
			c.put(&Item{ID: id, Kind: "tool", Tool: b.Name, ToolID: b.ID, Input: b.Input, State: "running", Parent: parent})
			if parent == "" {
				c.setTool(b.Name, b.Input)
			}
		case "text":
			if streamed || strings.TrimSpace(b.Text) == "" {
				continue
			}
			if parent != "" {
				continue // a subagent's prose; its tool calls are enough to follow along
			}
			c.put(&Item{ID: fmt.Sprintf("%s:%d", m.ID, i), Kind: "text", Text: b.Text, State: "done"})
		case "thinking":
			if streamed || parent != "" || strings.TrimSpace(b.Thinking) == "" {
				continue
			}
			c.put(&Item{ID: fmt.Sprintf("%s:%d", m.ID, i), Kind: "thinking", Text: b.Thinking, State: "done"})
		}
	}
}

func (c *Chat) onUser(d *streamLine) {
	if d.IsReplay {
		if c.compacting != nil {
			return // our own /compact: what the user sent is held
		}
		// Claude picked up a message we sent: it is no longer just queued. By its text, when it
		// matches: a replay that never came (a message folded into a running turn) would
		// otherwise leave every later one a step behind, and the last "queued" for good.
		if len(c.queued) > 0 {
			n := 1
			if i := slices.IndexFunc(c.queued, func(id string) bool { return d.UUID != "" && c.loose[id] != nil && c.loose[id].uuid == d.UUID }); i >= 0 {
				n = i + 1
			} else if text := replayText(d); text != "" {
				for i, id := range c.queued {
					if it := c.item(id); it != nil && strings.TrimSpace(it.Text) == text {
						n = i + 1
						break
					}
				}
			}
			c.markSent(n)
			c.startTurnIfIdle()
			if c.state.Status == "idle" || c.state.Status == "starting" {
				c.setStatus("thinking", "")
			}
			c.emitState()
		}
		return
	}
	c.learnOutput(d.ToolUseResult)
	for _, b := range d.Message.blocks() {
		switch b.Type {
		case "tool_result":
			id, ok := c.tools[b.ToolUseID]
			if !ok {
				continue
			}
			it := c.item(id)
			if it == nil {
				continue
			}
			cp := *it
			cp.Result = clip(resultText(b.Content), maxResult)
			if pics := resultImages(b.Content); len(pics) > 0 {
				savePictures(c.meta.ID, id, pics)
				cp.Pictures = len(pics)
				if strings.TrimSpace(strings.ReplaceAll(cp.Result, "[image]", "")) == "" {
					cp.Result = ""
				}
			}
			cp.InputRaw = ""
			cp.DurationMS = time.Since(it.TS).Milliseconds()
			if it.Bg != nil && !b.IsError {
				// "Command running in background with ID…", "Async agent launched…": the
				// outcome comes with the task's end (background.go).
				cp.Result = ""
			}
			switch {
			case strings.Contains(cp.Result, "doesn't want to proceed") || strings.Contains(cp.Result, "was rejected"):
				cp.State = "denied"
			case b.IsError:
				cp.State = "error"
			default:
				cp.State = "done"
			}
			c.put(&cp)
		case "text":
			t := strings.TrimSpace(b.Text)
			switch {
			case strings.HasPrefix(t, "[Request interrupted"):
				c.noteInterrupted()
			case strings.Contains(t, "<local-command-stdout>"):
				out := between(t, "<local-command-stdout>", "</local-command-stdout>")
				if strings.TrimSpace(out) != "" && c.compacting == nil {
					c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: strings.TrimSpace(out)})
				}
			}
		}
	}
}

func between(s, a, b string) string {
	_, rest, ok := strings.Cut(s, a)
	if !ok {
		return ""
	}
	in, _, _ := strings.Cut(rest, b)
	return in
}

func resultText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	if raw[0] == '"' {
		var s string
		json.Unmarshal(raw, &s)
		return s
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	json.Unmarshal(raw, &parts)
	var out []string
	for _, p := range parts {
		switch p.Type {
		case "text":
			out = append(out, p.Text)
		case "image":
			out = append(out, "[image]")
		}
	}
	return strings.Join(out, "\n")
}

// "Login expired · Please run /login"; since 2.1.318, with -p: "Failed to authenticate: this login reached its time limit and cannot be
// renewed. Run `claude auth login`…", before: "Failed to authenticate: OAuth session expired and could not be refreshed".
var claudeLoginRe = regexp.MustCompile(`(?i)please run /login|login expired|not logged in|login reached its time limit|failed to authenticate: (this login|oauth session)`)

const claudeSignedOut = "Claude is signed out: run `claude auth login` in a terminal on the " + computer + ", then send the message again"

func (c *Chat) onResult(d *streamLine) {
	// total_cost_usd is the session's running total, restored on --resume (the user saw $9.96
	// under an answer that cost $0.16, and $28.10 under the first one after a restart): the
	// turn's own cost is in model_usage_since_last_result. Older Claude Codes without it: what
	// the total added in this process.
	cost := d.TotalCostUSD
	if d.SinceLast != nil {
		cost = 0
		for _, u := range d.SinceLast {
			cost += u.CostUSD
		}
	} else if c.proc != nil && cost >= c.proc.spent {
		cost -= c.proc.spent
	}
	if c.proc != nil {
		c.proc.spent = d.TotalCostUSD
	}
	turn := &Item{ID: c.newID("turn"), Kind: "turn", DurationMS: d.DurationMS, CostUSD: cost}
	if c.state.TurnStart != nil {
		turn.DurationMS = time.Since(*c.state.TurnStart).Milliseconds()
	}
	if d.IsError {
		switch d.Subtype {
		case "error_during_execution":
			// an interrupt: the "Interrupted" notice already says so
		case "error_max_turns":
			turn.Error = "Reached the turn limit"
		default:
			turn.Error = strings.TrimSpace(d.Result)
			if turn.Error == "" && len(d.Errors) > 0 {
				turn.Error = strings.Join(d.Errors, "; ")
			}
			if turn.Error == "" {
				turn.Error = d.Subtype
			}
		}
	}
	if !d.IsError {
		if claudeNoLogin.Swap(false) {
			go goOnSignedIn(agentClaude)
		}
	} else if claudeLoginRe.MatchString(turn.Error) {
		claudeNoLogin.Store(true)
		claudeOutAt.Store(knownAgent(agentClaude).SignInEnds)
		// Its own words name a command of its terminal's, and come as an answer too.
		for i := len(c.items) - 1; i >= 0 && c.items[i].Kind != "user" && c.items[i].Kind != "turn"; i-- {
			if it := c.items[i]; it.Kind == "text" && strings.TrimSpace(it.Text) == turn.Error {
				c.del(it.ID)
				break
			}
		}
		turn.Error = claudeSignedOut
		go listChanged()
	}
	c.noteLimit(turn)
	c.finishOpenItems("interrupted")
	// A turn Claude Code runs by itself when a background task ends may say nothing: it's kept
	// "quiet", with no footer (an empty "11:06 · 0.0s" under the last answer), no push, and not
	// counted as an answer; its cost still is.
	// A background task's end may have begun a turn just before our /compact came: that one is still to be done.
	other := c.compacting != nil && !c.compacting.done && !d.IsError && !c.emptyTurn()
	if !other {
		c.compactTurn(turn)
	}
	empty := turn.Error == "" && c.emptyTurn()
	if empty {
		turn.State = "quiet" // the app draws no footer; the cost is tallied
	}
	c.put(turn)
	c.meta.CostUSD += cost
	for _, u := range d.ModelUsage {
		learnWindow(c.meta.ModelID, u.ContextWindow)
		c.setContext(0, u.ContextWindow)
	}
	c.meta.Updated = time.Now()
	c.meta.Started = true
	c.state.TurnStart = nil
	if len(c.queued) > 0 {
		c.answeredBefore(turn, d.IsError && d.Subtype == "error_during_execution")
		c.setStatus("thinking", "")
		c.settleQueued()
	} else if other {
		c.startTurnIfIdle()
		c.setStatus("working", compactingWord)
	} else {
		c.setStatus("idle", "")
		stopped := d.IsError && d.Subtype == "error_during_execution"
		switch {
		case c.isRoom():
			if of := getChat(c.meta.Of); of != nil {
				go of.roomTurnEnded(c.meta.Task, turn.Error, stopped)
			}
		default:
			c.turnOver(turn, stopped)
		}
	}
	c.emitMeta()
	c.emitState()
}

// emptyTurn: nothing of the answer since the last one ended or the last message was sent.
func (c *Chat) emptyTurn() bool {
	for it := range c.backward() {
		if it.Veiled { // news that came in the middle of it, and nothing said to them
			continue
		}
		switch it.Kind {
		case "turn", "user", "fresh":
			return true
		case "compact":
			return false
		case "text", "tool", "ask":
			if it.Parent == "" {
				return false
			}
		}
	}
	return true
}

// markSent marks the first n queued messages as picked up by Claude.
func (c *Chat) markSent(n int) {
	for _, id := range c.queued[:min(n, len(c.queued))] {
		delete(c.loose, id)
		if it := c.item(id); it != nil {
			cp := *it
			cp.State = "sent"
			c.put(&cp)
		}
	}
	c.queued = c.queued[min(n, len(c.queued)):]
}

// replayText is the text of a message Claude echoes back as picked up (ours: the last text block).
func replayText(d *streamLine) string {
	text := ""
	for _, b := range d.Message.blocks() {
		if b.Type == "text" {
			text = b.Text
		}
	}
	return strings.TrimSpace(text)
}

// settleQueued: an answer ended with messages still "queued". Claude starts on a waiting one at
// once; if nothing at all comes from it for a while, they were taken without the usual echo
// (folded into the turn that just ended), and the chat would say Thinking forever (the user saw
// it for a day, and Claude was never stopped for being idle): mark them sent and go idle.
func (c *Chat) settleQueued() {
	p, seen := c.proc, c.lines
	time.AfterFunc(settleAfter, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.proc != p || c.lines != seen || len(c.queued) == 0 {
			return
		}
		log.Printf("chat %s: %d queued message(s) never echoed by Claude; marked sent", c.meta.ID[:8], len(c.queued))
		c.markSent(len(c.queued))
		c.state.TurnStart = nil
		c.setStatus("idle", "")
		c.emitState()
		c.scheduleSave()
	})
}

var settleAfter = 20 * time.Second

func (c *Chat) onSystem(d *streamLine) {
	switch d.Subtype {
	case "init":
		if d.Model != "" && d.Model != c.meta.ModelID {
			c.meta.ModelID = d.Model
			c.emitMeta()
		}
		if !c.meta.Started {
			c.meta.Started = true // the transcript exists from now on
			c.scheduleSave()
		}
		// /clear starts a new session inside the same process: follow it, so a restart resumes
		// that one and not the conversation before it.
		if d.SessionID != "" && d.SessionID != c.session() {
			c.meta.Session = d.SessionID
			c.meta.Told, c.meta.MovedFrom, c.meta.Heard = choices{}, "", c.promptHeard()
			c.forgets()
			c.meta.ContextTokens, c.meta.NextCompact, c.meta.AfterCompact = 0, 0, ""
			c.put(&Item{ID: c.newID("n"), Kind: "fresh", Text: freshText, Session: d.SessionID})
			c.emitMeta()
			c.scheduleSave()
		}
	case "status":
		if d.Status == "compacting" {
			c.startTurnIfIdle()
			c.setStatus("working", compactingWord)
		}
		if d.Status == "requesting" && c.state.Status != "writing" {
			c.startTurnIfIdle()
			c.setStatus("thinking", "")
		}
	case "thinking_tokens":
		c.state.ThinkingTokens = d.EstimatedTokens
		c.emitState()
	case "compact_boundary":
		c.meta.Heard = c.promptHeard()
		c.forgets()
		c.meta.Told = choices{} // the note may not be in the summary: said again if it still holds
		text := "Conversation compacted"
		if m := d.CompactMetadata; m != nil && m.PreTokens > 0 {
			text += fmt.Sprintf(": %s → %s tokens", shortTokens(m.PreTokens), shortTokens(m.PostTokens))
			c.setContext(m.PostTokens, 0)
		}
		it := c.compacted(text, "")
		go c.fetchSummary(it.ID, it.TS)
	}
}

func (c *Chat) onControlRequest(reqID string, raw json.RawMessage) {
	var r struct {
		Subtype     string          `json:"subtype"`
		ToolName    string          `json:"tool_name"`
		Input       json.RawMessage `json:"input"`
		ToolUseID   string          `json:"tool_use_id"`
		Description string          `json:"description"`
	}
	json.Unmarshal(raw, &r)
	if r.Subtype != "can_use_tool" {
		// Nothing else is expected; answer so Claude doesn't wait.
		c.proc.write(map[string]any{"type": "control_response", "response": map[string]any{
			"subtype": "error", "request_id": reqID, "error": "not supported by Lunokod"}})
		return
	}
	id := "ask-" + reqID
	ask := &Item{ID: id, Kind: "ask", Tool: r.ToolName, ToolID: r.ToolUseID, Input: r.Input, RequestID: reqID,
		Text: r.Description, State: "pending"}
	if c.isRoom() {
		if ask.Tool != "ExitPlanMode" && ask.Tool != "AskUserQuestion" {
			go c.askInTask(c.proc, ask)
			return
		}
		c.autoAnswer(ask)
		return
	}
	if c.takePermit(ask.Tool, ask.Input) {
		ask.State = "allowed"
		c.replyAsk(ask, true, nil, "")
		c.put(ask)
		return
	}
	if ask.Tool != "ExitPlanMode" && ask.Tool != "AskUserQuestion" && softGateJudge != nil {
		go c.askInChat(c.proc, ask)
		return
	}
	c.asks[reqID] = id
	c.put(ask)
	c.setStatus("waiting", "Waiting for you")
	notifyWaiting(c, ask)
}

func (c *Chat) onControlResponse(raw json.RawMessage) {
	var r struct {
		Subtype   string `json:"subtype"`
		RequestID string `json:"request_id"`
		Response  struct {
			Commands  []Command `json:"commands"`
			Cancelled *bool     `json:"cancelled"` // cancel_async_message
		} `json:"response"`
	}
	json.Unmarshal(raw, &r)
	if len(r.Response.Commands) > 0 {
		setCommands(c.meta.Project, r.Response.Commands)
	}
	if r.Response.Cancelled != nil {
		c.claudeGaveBack(r.RequestID, *r.Response.Cancelled)
	}
}

// toolActivity is the status line while a tool runs.
func toolActivity(tool string, input json.RawMessage) titled {
	var in map[string]any
	json.Unmarshal(input, &in)
	str := func(k string) string {
		s, _ := in[k].(string)
		return s
	}
	base := func(p string) string {
		if i := strings.LastIndex(p, "/"); i >= 0 {
			return p[i+1:]
		}
		return p
	}
	switch tool {
	case "Bash":
		if d := str("description"); d != "" {
			return titled{d, d}
		}
		if t := commandTitle(str("command")); t.en != "" {
			return t
		}
		if cmd := str("command"); cmd != "" {
			cmd = clip(oneLine(cmd), 40)
			return titled{"Running " + cmd, "Запуск " + cmd}
		}
		return titled{"Running a command", "Запуск команды"}
	case "Read":
		return withArg("Reading", "Чтение", base(str("file_path")))
	case "Edit", "MultiEdit":
		return withArg("Editing", "Правка", base(str("file_path")))
	case "Write":
		return withArg("Writing", "Запись", base(str("file_path")))
	case "Grep":
		return withArg("Searching for", "Поиск:", clip(str("pattern"), 30))
	case "Glob":
		return withArg("Finding", "Поиск файлов:", clip(str("pattern"), 30))
	case "WebSearch", "web_search":
		return withArg("Searching the web for", "Поиск в интернете:", clip(str("query"), 30))
	case "WebFetch":
		return titled{"Reading a web page", "Чтение веб-страницы"}
	case "Task", "Agent":
		return withArg("Agent:", "Агент:", clip(str("description"), 40))
	case "TodoWrite":
		return titled{"Updating the plan", "Обновление плана"}
	case "Delete":
		return withArg("Deleting", "Удаление", base(str("file_path")))
	// what Codex asks about (cxAsked)
	case "ChangeFiles":
		return withArg("Changing", "Изменение", base(str("detail")))
	case "Network":
		return withArg("Connecting to", "Подключение к", str("detail"))
	case "MoreAccess":
		return titled{"Getting more access", "Расширение доступа"}
	case "Confirm":
		return withArg("Using", "Использование", str("server"))
	}
	return titled{"Using " + tool, "Инструмент " + tool}
}

func withArg(verb, ru, arg string) titled {
	if arg == "" {
		return titled{verb + "…", strings.TrimSuffix(ru, ":") + "…"}
	}
	return titled{verb + " " + arg, ru + " " + arg}
}

// setContext records how full the context is (tokens) and how big it is (window); 0 keeps a value.
func (c *Chat) setContext(tokens, window int) {
	c.nextCompact(tokens)
	m := &c.meta
	if (tokens == 0 || tokens == m.ContextTokens) && (window == 0 || window == m.ContextWindow) {
		return
	}
	if tokens > 0 {
		if m.Engine == engineAntigravity && m.ContextTokens > 30_000 && tokens < m.ContextTokens*2/3 { // it has compacted by itself, and doesn't say so
			c.forgets()
		}
		m.ContextTokens = tokens
	}
	if window > 0 {
		m.ContextWindow = window
	}
	c.emitMeta()
	c.scheduleSave()
}

func shortTokens(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return fmt.Sprint(n)
}
