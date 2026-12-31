package main

// What Antigravity's session does, as our items in Claude Code's shapes, so the app draws them as it draws
// Claude's. The protocol: https://agentclientprotocol.com, and what's Antigravity's own in it was seen with
// agy 1.6.4 (docs/antigravity.md).

import (
	"cmp"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

type agUpdate struct {
	Kind    string          `json:"sessionUpdate"`
	Content json.RawMessage `json:"content"` // a message's piece, or a tool's results
	Message string          `json:"messageId"`
	// tool_call, tool_call_update
	ID     string          `json:"toolCallId"`
	Name   string          `json:"name"`
	Status string          `json:"status"` // pending | in_progress | completed | failed
	Is     string          `json:"kind"`   // read | edit | delete | move | search | execute | think | fetch | other
	Title  string          `json:"title"`
	Input  map[string]any  `json:"rawInput"`
	Output json.RawMessage `json:"rawOutput"`
	Places []struct {
		Path string `json:"path"`
	} `json:"locations"`
	// plan
	Entries []struct {
		Content string `json:"content"`
		Status  string `json:"status"` // pending | in_progress | completed
	} `json:"entries"`
	// usage_update
	Used int `json:"used"`
	Size int `json:"size"`
	Meta struct {
		Own struct {
			Turn json.RawMessage `json:"turnUsage"`
		} `json:"antigravity"`
	} `json:"_meta"`
}

func (c *Chat) agDispatch(p *agProc, l cxLine) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("antigravity: %s panicked: %v", l.Method, r)
		}
	}()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ag.p != p {
		return // it has moved on, and this one is ending
	}
	c.ag.heard = time.Now()
	if c.ag.waiting {
		c.ag.waiting = false
		c.setStatus("thinking", "")
	}
	switch {
	case l.Method == "session/update":
		var u struct {
			Session string   `json:"sessionId"`
			Update  agUpdate `json:"update"`
		}
		if json.Unmarshal(l.Params, &u) == nil && u.Session == c.meta.Session {
			c.agEvent(&u.Update)
		}
	case l.Method == "session/request_permission", l.Method == "elicitation/create":
		c.agAsked(l)
	case l.Method != "" && len(l.ID) > 0:
		log.Printf("chat %s: antigravity asks %s: turned down", c.meta.ID[:8], l.Method)
		p.write(map[string]any{"id": l.ID, "error": cxError{Code: -32601, Message: "not supported here"}})
	case l.Method == "":
		var id int
		if json.Unmarshal(l.ID, &id) == nil {
			c.agAnswered(id, l)
		}
	}
}

// agItemID: steps are numbered anew in each session.
func (c *Chat) agItemID(id string) string { return "ag:" + clip(c.meta.Session, 8) + ":" + id }

// agEvent turns one update into items and state. Caller holds c.mu.
func (c *Chat) agEvent(u *agUpdate) {
	switch u.Kind {
	case "agent_message_chunk", "agent_thought_chunk":
		var part struct {
			Text string `json:"text"`
		}
		json.Unmarshal(u.Content, &part)
		kind, status := "text", "writing"
		if u.Kind == "agent_thought_chunk" {
			kind, status = "thinking", "thinking"
		}
		message := kind + "-" + u.Message
		if c.ag.text == "" || c.ag.message != message {
			if strings.TrimSpace(part.Text) == "" {
				return
			}
			c.agTextOver()
			id := c.agItemID(message)
			if c.item(id) != nil { // on after a step
				id += "-" + c.newID("t")
			}
			c.ag.text, c.ag.message, c.ag.raw = id, message, ""
			c.put(&Item{ID: id, Kind: kind, State: "streaming"})
			part.Text = strings.TrimLeft(part.Text, "\n")
		}
		c.ag.raw += part.Text
		c.agShow(true)
		c.setStatus(status, "")
	case "tool_call", "tool_call_update":
		c.agTextOver()
		c.agStep(u)
	case "plan":
		c.agTextOver()
		todos := []map[string]string{}
		for _, e := range u.Entries {
			todos = append(todos, map[string]string{"content": e.Content, "status": e.Status})
		}
		id := c.agItemID(fmt.Sprintf("plan-%d", c.ag.turn))
		it := &Item{ID: id, Kind: "tool", Tool: "TodoWrite", ToolID: id, State: "done"}
		if old := c.item(id); old != nil {
			cp := *old
			it = &cp
		}
		it.Input = mustJSON(map[string]any{"todos": todos})
		c.put(it)
	case "usage_update":
		c.setContext(u.Used, u.Size)
		c.agCharge(u.Meta.Own.Turn)
		if n := int(c.agLast["output"]); n > 0 {
			c.state.OutputTokens = n
		}
	}
}

// agShow puts what has come of the answer into its item.
func (c *Chat) agShow(coming bool) {
	it := c.item(c.ag.text)
	if it == nil {
		return
	}
	text := agShown(c.ag.raw, coming)
	if more, ok := strings.CutPrefix(text, it.Text); ok {
		if more != "" {
			c.appendTo(it.ID, "text", more)
		}
		return
	}
	cp := *it
	cp.Text = text
	c.put(&cp)
}

// agTextOver: the answer being written is whole. Nothing says so but what comes after it.
func (c *Chat) agTextOver() {
	if c.ag.text == "" {
		return
	}
	c.agShow(false)
	if it := c.item(c.ag.text); it != nil {
		cp := *it
		cp.State, cp.DurationMS = "done", time.Since(it.TS).Milliseconds()
		c.put(&cp)
	}
	c.ag.text, c.ag.raw = "", ""
}

var agFileLink = regexp.MustCompile(`\]\(file://(/[^)\s]*?)(#L\d+(?:-L?\d+)?)?\)`)

// agShown is an answer as we show it: it writes links to files as file:///path#L1-L2, the app takes a plain
// path. While it's `coming`, a link not written to its end is held back.
func agShown(raw string, coming bool) string {
	if i := strings.LastIndex(raw, "]("); coming && i >= 0 && !strings.Contains(raw[i:], ")") {
		if rest := raw[i+2:]; strings.HasPrefix("file://", rest) || strings.HasPrefix(rest, "file://") {
			raw = raw[:i]
		}
	} else if coming {
		raw = strings.TrimSuffix(raw, "]") // it may begin with the next piece
	}
	return agFileLink.ReplaceAllStringFunc(raw, func(s string) string {
		path := agFileLink.FindStringSubmatch(s)[1]
		if p, err := url.PathUnescape(path); err == nil && !strings.ContainsAny(p, " ()<>\n") {
			path = p
		}
		return "](" + path + ")"
	})
}

// ---- steps ----

func (u *agUpdate) arg(names ...string) string {
	for _, n := range names {
		if s, ok := u.Input[n].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func (u *agUpdate) path() string {
	if p := u.arg("Path", "AbsolutePath", "TargetFile", "FilePath", "DirectoryPath", "SearchPath"); p != "" {
		return p
	}
	if len(u.Places) > 0 {
		return u.Places[0].Path
	}
	return ""
}

// tool is the step as one of Claude's: by the tool's name where it's known, else by the kind the protocol gives.
func (u *agUpdate) tool() (string, map[string]any) {
	switch {
	case u.Is == "execute" || u.Name == "run_command":
		in := map[string]any{"command": cmp.Or(u.arg("CommandLine", "Command", "command"), u.Title)}
		if d := u.arg("toolSummary"); d != "" {
			in["description"] = d
		}
		return "Bash", in
	case u.Is == "edit":
		return u.edit()
	case u.Is == "delete":
		return "Delete", map[string]any{"file_path": u.path()}
	case u.Is == "fetch" && u.arg("Url", "URL", "url") != "":
		return "WebFetch", map[string]any{"url": u.arg("Url", "URL", "url")}
	case u.Is == "fetch", strings.Contains(u.Name, "search_web"), strings.Contains(u.Name, "web_search"):
		return "WebSearch", map[string]any{"query": cmp.Or(u.arg("Query", "query"), u.Title)}
	case u.Is == "search" && strings.Contains(u.Name, "grep"):
		return "Grep", map[string]any{"pattern": cmp.Or(u.arg("Query", "Pattern", "query"), u.Title), "path": u.path()}
	case u.Is == "search":
		return "Glob", map[string]any{"pattern": cmp.Or(u.arg("Pattern", "Query", "query"), u.Title), "path": u.path()}
	case u.Is == "read" && u.path() != "":
		return "Read", map[string]any{"file_path": u.path()}
	case strings.Contains(u.Name, "subagent") || strings.Contains(u.Name, "invoke_agent"):
		return "Task", map[string]any{"description": clip(oneLine(cmp.Or(u.arg("toolSummary", "TaskName"), u.Title)), 80), "prompt": u.arg("Prompt", "Task", "prompt")}
	}
	if steps, ok := u.Input["steps"].([]any); ok && u.Name == "update_steps" { // Carbon keeps such a list
		todos := []map[string]any{}
		for _, s := range steps {
			if s, ok := s.(map[string]any); ok {
				status, _ := s["status"].(string)
				if status == "done" {
					status = "completed"
				}
				todos = append(todos, map[string]any{"content": s["title"], "status": status})
			}
		}
		return "TodoWrite", map[string]any{"todos": todos}
	}
	in := map[string]any{}
	for k, v := range u.Input {
		in[k] = v
	}
	return cmp.Or(u.Name, u.Title, "tool"), in
}

type agContent struct {
	Type    string  `json:"type"` // content | diff
	Path    string  `json:"path"`
	Old     *string `json:"oldText"`
	New     string  `json:"newText"`
	Content struct {
		Text string `json:"text"`
	} `json:"content"`
}

func (u *agUpdate) contents() []agContent {
	var list []agContent
	json.Unmarshal(u.Content, &list)
	return list
}

// edit is a file's change: from the words the model gave, or from the file before and after.
func (u *agUpdate) edit() (string, map[string]any) {
	path := u.path()
	for _, d := range u.contents() {
		if d.Type != "diff" {
			continue
		}
		path = cmp.Or(path, d.Path)
		if d.Old == nil || *d.Old == "" {
			return "Write", map[string]any{"file_path": path, "content": d.New}
		}
		if u.arg("Target") == "" {
			before, after := changedLines(*d.Old, d.New)
			return "Edit", map[string]any{"file_path": path, "old_string": before, "new_string": after}
		}
	}
	if s := u.arg("Target"); s != "" {
		return "Edit", map[string]any{"file_path": path, "old_string": s, "new_string": u.arg("Replacement")}
	}
	return "Write", map[string]any{"file_path": path, "content": u.arg("Content", "CodeContent", "FileContent", "Replacement")}
}

// changedLines is what differs between two versions of a file, with a line around it.
func changedLines(before, after string) (string, string) {
	a, b := strings.Split(before, "\n"), strings.Split(after, "\n")
	from := 0
	for from < len(a) && from < len(b) && a[from] == b[from] {
		from++
	}
	end := 0
	for end < len(a)-from && end < len(b)-from && a[len(a)-1-end] == b[len(b)-1-end] {
		end++
	}
	from, end = max(0, from-1), max(0, end-1)
	return strings.Join(a[from:len(a)-end], "\n"), strings.Join(b[from:len(b)-end], "\n")
}

var agOutputHead = regexp.MustCompile(`(?s)^(?:Duration: \S+\s+)?(?:Command exited with code (-?\d+)\.|Command was terminated by signal or canceled\.)\s*(?:There were sandbox errors.*?explicit user permission\.\s*)?(?:Command output:\n|No output from the command\.\s*)?`)

// result is what the step gave, without what Antigravity says to the model around it.
func (u *agUpdate) result() string {
	var out struct {
		Output string `json:"output"`
		Exit   *int   `json:"exit_code"`
	}
	var s string
	switch {
	case json.Unmarshal(u.Output, &s) == nil:
	case json.Unmarshal(u.Output, &out) == nil && out.Output != "":
		s = plainOutput(agOutputHead.ReplaceAllString(out.Output, ""))
		if out.Exit != nil && *out.Exit > 0 { // as Claude Code's results begin
			s = strings.TrimSpace(fmt.Sprintf("Exit code %d\n%s", *out.Exit, s))
		}
	default:
		for _, d := range u.contents() {
			if d.Type == "content" {
				s += d.Content.Text
			}
		}
	}
	return clip(strings.TrimRight(s, "\n"), maxResult)
}

func (u *agUpdate) exit() int {
	var out struct {
		Exit int `json:"exit_code"`
	}
	json.Unmarshal(u.Output, &out)
	return out.Exit
}

// agStep: a step began, goes on or is over. Caller holds c.mu.
func (c *Chat) agStep(u *agUpdate) {
	id := c.agItemID(u.ID)
	it := c.item(id)
	if it == nil {
		it = &Item{ID: id, Kind: "tool", ToolID: u.ID, TS: time.Now(), State: "running"}
	}
	if it.State != "running" {
		return // over: Stop ended it, or the user said no
	}
	cp := *it
	if len(u.Input) > 0 || cp.Tool == "" {
		tool, in := u.tool()
		cp.Tool, cp.Input = tool, mustJSON(in)
	}
	if cp.Tool == "Task" && u.Status == "completed" { // begun: what it does is in its journal (subagents.go)
		c.put(&cp)
		c.setStatus("thinking", "")
		return
	}
	switch u.Status {
	case "completed", "failed":
		cp.State, cp.Result = "done", u.result()
		cp.DurationMS = time.Since(it.TS).Milliseconds()
		if u.Status == "failed" || u.exit() > 0 {
			cp.State = "error"
		}
		if c.ag.stopping && u.Status == "failed" {
			cp.State = "interrupted"
		}
		c.put(&cp)
		if of := getChat(c.meta.Of); of != nil && u.Status == "completed" {
			go of.permitRan(c.meta.Task, c.agPermit(&cp, u))
		}
		c.showPicture(&cp)
		c.setStatus("thinking", "")
		c.scheduleSave()
	default:
		c.put(&cp)
		if c.state.Status != "waiting" {
			c.setTool(cp.Tool, cp.Input)
		}
	}
}

// ---- what it asks ----

// agAsk is a request that waits for the user: a step the automatic review didn't let through, or a question.
type agAsk struct {
	id        json.RawMessage
	allow     string // the options' ids
	deny      string
	what      string // the step, for the word on a refusal
	step      Permit // the same, for the user's yes to it in a task
	questions []agField
}

type agField struct {
	key, other string
	title      string
	labels     []string
	values     map[string]string
	several    bool
}

func (a agAsk) cancelled() any {
	if a.questions != nil {
		return map[string]any{"action": "cancel"}
	}
	return map[string]any{"outcome": map[string]any{"outcome": "cancelled"}}
}

const (
	agReviewed   = "Antigravity's automatic review leaves this to you"
	agToAllow    = "Antigravity's automatic review left this step to you: you're asked on the task's page once the task has done the rest"
	agYes        = "Antigravity's automatic review left this step to you, and you have allowed it"
	agNo         = "Antigravity's automatic review left this step to you, and you have said no"
	agUnreviewed = "Antigravity's automatic review couldn't run, Google's servers are full, so this is up to you"
)

func (c *Chat) agAsked(l cxLine) {
	c.agTextOver()
	a := agAsk{id: l.ID}
	req := "ag-" + strings.Trim(string(l.ID), `"`) + "-" + c.newID("r") // the numbers begin anew with each process, the cards stay
	ask := &Item{ID: c.newID("ask"), Kind: "ask", RequestID: req, State: "pending"}
	if l.Method == "elicitation/create" {
		if c.isRoom() { // nobody is there
			c.agReply(a, map[string]any{"action": "decline"})
			return
		}
		var in any
		if a.questions, in = agQuestions(l.Params); len(a.questions) == 0 {
			c.agReply(a, map[string]any{"action": "decline"})
			return
		}
		ask.Tool, ask.Input = "AskUserQuestion", mustJSON(in)
	} else {
		var r struct {
			Call    agUpdate `json:"toolCall"`
			Options []struct {
				ID   string `json:"optionId"`
				Kind string `json:"kind"`
			} `json:"options"`
		}
		json.Unmarshal(l.Params, &r)
		for _, o := range r.Options {
			switch o.Kind {
			case "allow_once":
				a.allow = o.ID
			case "reject_once":
				a.deny = o.ID
			}
		}
		tool, in := r.Call.tool()
		ask.Tool, ask.ToolID, ask.Input, ask.Text = tool, r.Call.ID, mustJSON(in), agReviewed
		command, _ := in["command"].(string)
		a.what = cmp.Or(command, r.Call.Title)
		a.step = c.agPermit(ask, &r.Call)
		if tool == "Bash" && ownCommand(command) {
			c.agReply(a, a.said(true))
			return
		}
		if path, _ := in["file_path"].(string); (tool == "Edit" || tool == "Write") && c.inScratch(path) {
			c.agReply(a, a.said(true)) // its commands write there anyway; its review left even that to the user (Dec 28)
			return
		}
		if what := homeSearch(command, c.projectDir()); what != "" { // as Claude's hook does (folders.go)
			log.Printf("chat %s: a search of the home folder stopped: %s", c.meta.ID[:8], clip(what, 80))
			c.agRefuse(a, searchRefusal(what))
			return
		}
		if !c.isRoom() && c.takePermit(ask.Tool, ask.Input) {
			c.agReply(a, a.said(true))
			return
		}
		go c.agReviewOver(c.ag.p, a, ask)
		return
	}
	c.agCard(a, ask)
}

// agCard puts the question before the user.
func (c *Chat) agCard(a agAsk, ask *Item) {
	c.asks[ask.RequestID], c.ag.asks[ask.RequestID] = ask.ID, a
	c.put(ask)
	c.setStatus("waiting", "Waiting for you")
	notifyWaiting(c, ask)
}

// agPermit is a step as the user's yes to it is kept. Caller holds c.mu.
func (c *Chat) agPermit(it *Item, u *agUpdate) Permit {
	return Permit{Agent: "Antigravity", Tool: it.Tool, Input: it.Input, Cwd: u.arg("Cwd", "WorkingDirectory"), Dir: c.projectDir()}
}

// agReviewOver: Antigravity's automatic review hands a step over when it leaves it to the user, or when it couldn't run
// (Google's servers being full). Hegemon's soft check (gate.go) judges it first: routine development work goes ahead via
// allow_once on the standard acp protocol, and only what the soft check also refuses (or can't judge) goes to the user.
func (c *Chat) agReviewOver(p *agProc, a agAsk, ask *Item) {
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	c.mu.Unlock()
	how := ""
	if of != nil {
		how = of.askPermit(task, a.step, false)
	}
	judged := false
	if how == "" {
		allow, ok, why := c.softGate(c.gateActionFor(ask.Tool, ask.Input, a.step.Cwd))
		if allow {
			c.mu.Lock()
			defer c.mu.Unlock()
			if c.ag.p != p {
				return
			}
			if c.ag.turn == 0 || c.ag.stopping {
				c.agReply(a, a.cancelled())
				return
			}
			c.agReply(a, a.said(true))
			return
		}
		if ok {
			judged = true
			a.step.Gate = true
			a.step.Why = clip(oneLine(why), 600)
			if why != "" {
				ask.Text = why
			}
		}
	}
	failed := false
	for i := 0; i < 10 && how != permitAllowed && !judged; i++ {
		if failed = p.gateFailed(); failed {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	c.mu.Lock()
	on := c.ag.p == p && c.ag.turn != 0 && !c.ag.stopping
	c.mu.Unlock()
	if of != nil && on && !failed && how == "" {
		how = of.askPermit(task, a.step, true)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ag.p != p {
		return
	}
	if c.ag.turn == 0 || c.ag.stopping {
		c.agReply(a, a.cancelled())
		return
	}
	if failed {
		ask.Text = agUnreviewed
	}
	if !c.isRoom() {
		c.agCard(a, ask)
		return
	}
	if how == permitAllowed {
		if ask.State, ask.Text = "allowed", agYes; c.agReply(a, a.said(true)) == nil {
			c.put(ask)
			go of.permitRan(task, a.step)
		}
		return
	}
	if how != "" {
		if a.step.Gate {
			permitCard(ask, how)
			if how != permitDenied {
				c.ag.forUser = true
			}
		} else {
			if ask.State, ask.Text = "denied", agToAllow; how == permitDenied {
				ask.Text = agNo
			} else {
				c.ag.forUser = true
			}
		}
		c.put(ask)
		c.ag.refused = "<hegemon-note>\nThis message is from the app. " + permitTold(a.step, how, a.what) + "\n</hegemon-note>"
		c.ag.refusals++
		c.agReply(a, a.said(false))
		return
	}
	ask.State, ask.Answer = "denied", "Nobody is here to answer"
	if failed && c.ag.unreviewed < 5 {
		c.ag.unreviewed++
		ask.Answer = "It asks again in a minute"
		c.put(ask)
		c.ag.refused = fmt.Sprintf("<hegemon-note>\nThis message is from the app. This step didn't run: %s\nNobody said no to it: the automatic review itself couldn't run, Google's servers are full. Wait a minute (run `sleep 60` alone, without BypassSandbox), then run the very same command once more, with BypassSandbox as before. Then go on with the task.\n</hegemon-note>", clip(a.what, 500))
		c.agReply(a, a.said(false))
		return
	}
	c.put(ask)
	c.agRefuse(a, autoDenied)
}

func (a agAsk) said(yes bool) any {
	id := a.deny
	if yes {
		id = a.allow
	}
	return map[string]any{"outcome": map[string]any{"outcome": "selected", "optionId": id}}
}

func (c *Chat) agReply(a agAsk, result any) error {
	if c.ag.p == nil {
		return fmt.Errorf("Antigravity isn't running any more")
	}
	return c.ag.p.write(map[string]any{"id": a.id, "result": result})
}

// agRefuse says no. Antigravity then ends the turn without a word, so why goes to it as a message of
// its own once it has (agAnswered). Caller holds c.mu.
func (c *Chat) agRefuse(a agAsk, why string) error {
	c.ag.refused = fmt.Sprintf("<hegemon-note>\nThis message is from the app. This step wasn't allowed: %s\n%s\nGo on with what doesn't depend on it; don't try it again or look for a way around it.\n</hegemon-note>", clip(a.what, 500), why)
	c.ag.refusals++
	return c.agReply(a, a.said(false))
}

// agAnswer passes the user's word on. Caller holds c.mu.
func (c *Chat) agAnswer(req string, allow bool, answers map[string]string, message string) error {
	a, ok := c.ag.asks[req]
	if !ok || c.ag.p == nil {
		return fmt.Errorf("Antigravity isn't running any more")
	}
	delete(c.ag.asks, req)
	switch {
	case a.questions != nil && allow:
		return c.agReply(a, map[string]any{"action": "accept", "content": agForm(a.questions, answers)})
	case a.questions != nil:
		return c.agReply(a, map[string]any{"action": "decline"})
	case allow:
		return c.agReply(a, a.said(true))
	}
	why := "The user said no."
	if message = strings.TrimSpace(message); message != "" {
		why = "The user said no, and why: " + message
	}
	return c.agRefuse(a, why)
}

type agProperty struct {
	Type        string     `json:"type"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	OneOf       []agChoice `json:"oneOf"`
	Enum        []string   `json:"enum"`
	Items       struct {
		OneOf []agChoice `json:"oneOf"`
		AnyOf []agChoice `json:"anyOf"`
		Enum  []string   `json:"enum"`
	} `json:"items"`
}

type agChoice struct {
	Const       string `json:"const"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// agQuestions reads a form of its question tool: q1, and q1_other for an answer in the user's own words.
func agQuestions(params json.RawMessage) ([]agField, any) {
	var r struct {
		Schema struct {
			Properties map[string]agProperty `json:"properties"`
		} `json:"requestedSchema"`
	}
	json.Unmarshal(params, &r)
	var keys []string
	for k := range r.Schema.Properties {
		if !strings.HasSuffix(k, "_other") {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, func(a, b string) int { return cmp.Or(len(a)-len(b), strings.Compare(a, b)) }) // q2 before q10
	var fields []agField
	var qs []map[string]any
	for _, k := range keys {
		p := r.Schema.Properties[k]
		f := agField{key: k, title: cmp.Or(p.Title, p.Description, k), values: map[string]string{}, several: p.Type == "array"}
		if _, ok := r.Schema.Properties[k+"_other"]; ok {
			f.other = k + "_other"
		}
		choices := slices.Concat(p.OneOf, p.Items.OneOf, p.Items.AnyOf)
		for _, e := range append(p.Enum, p.Items.Enum...) {
			choices = append(choices, agChoice{Const: e, Title: e})
		}
		opts := []map[string]string{}
		for _, o := range choices {
			label := cmp.Or(o.Title, o.Const)
			f.values[label] = o.Const
			opts = append(opts, map[string]string{"label": label, "description": o.Description})
		}
		fields = append(fields, f)
		qs = append(qs, map[string]any{"question": f.title, "header": "", "options": opts, "multiSelect": f.several})
	}
	return fields, map[string]any{"questions": qs}
}

// agForm is the form filled in with the card's answers (question → the labels picked, ", " between them, or
// the user's own words).
func agForm(fields []agField, answers map[string]string) map[string]any {
	out := map[string]any{}
	for _, f := range fields {
		a := strings.TrimSpace(answers[f.title])
		if a == "" {
			continue
		}
		if v, ok := f.values[a]; ok && !f.several {
			out[f.key] = v
			continue
		}
		if f.several {
			var vs []string
			for _, l := range strings.Split(a, ", ") {
				if v, ok := f.values[l]; ok {
					vs = append(vs, v)
				}
			}
			if len(vs) > 0 && len(vs) == len(strings.Split(a, ", ")) {
				out[f.key] = vs
				continue
			}
		}
		out[cmp.Or(f.other, f.key)] = a
	}
	return out
}

// ---- a turn's end ----

// agAnswered: a prompt has its answer. Only the last one's ends the turn: one that got another message
// into it is answered at once, which says that message is taken. Caller holds c.mu.
func (c *Chat) agAnswered(id int, l cxLine) {
	if id != c.ag.turn {
		if len(c.queued) > 0 {
			c.markSent(1)
			c.emitState()
		}
		return
	}
	var r struct {
		Usage  json.RawMessage
		Reason string `json:"stopReason"` // end_turn | cancelled | refusal | max_tokens | max_turn_requests
	}
	json.Unmarshal(l.Result, &r)
	c.agCharge(r.Usage)
	c.agLast = nil
	c.agTextOver()
	c.markSent(len(c.queued))
	failed := ""
	switch {
	case l.Error != nil:
		failed = agError(*l.Error)
	case r.Reason == "refusal":
		failed = "The model wouldn't answer this"
	case r.Reason == "max_tokens", r.Reason == "max_turn_requests":
		failed = "Antigravity stopped the turn: it reached a limit of its own (" + r.Reason + ")"
	}
	if note := c.ag.refused; note != "" && failed == "" && r.Reason != "cancelled" {
		if c.ag.refused = ""; c.ag.refusals > 4 && c.ag.forUser { // the turn is over, and the user is asked (stepJob)
		} else if c.ag.refusals > 4 {
			failed = "Antigravity's automatic review turned down several steps in a row"
		} else if err := c.agTurn([]map[string]any{agText(note)}); err == nil {
			c.setStatus("thinking", "")
			return
		}
	}
	if c.ag.compacts && failed == "" && r.Reason != "cancelled" {
		c.compacted("Conversation compacted", "") // what it remembers it doesn't say
		c.meta.TasksTold = ""
		if c.isRoom() {
			go c.agRemind()
		}
	}
	c.agOver(failed, r.Reason == "cancelled")
}

// agRemind: a task's conversation was compacted, and its rules may be lost. No lock held.
func (c *Chat) agRemind() {
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	c.mu.Unlock()
	text := of.taskReminder(task)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.meta.Task == task {
		c.ag.remind = text
	}
}

// agOver ends the turn. Caller holds c.mu.
func (c *Chat) agOver(failed string, stopped bool) {
	turn := &Item{ID: c.newID("turn"), Kind: "turn", Error: failed}
	if c.state.TurnStart != nil {
		turn.DurationMS = time.Since(*c.state.TurnStart).Milliseconds()
	}
	c.noteLimit(turn)
	switch {
	case failed == agSignedOut, strings.HasPrefix(failed, agClosedText):
		agHalted.Store(true)
		agClosed.Store(failed != agSignedOut)
	case failed == "" && !stopped:
		agHalted.Store(false)
		agClosed.Store(false)
	}
	c.agAgentsOver(stopped)
	c.ag.turn, c.ag.stopping, c.ag.waiting, c.ag.compacts, c.ag.refused = 0, false, false, false, ""
	c.ag.asks = map[string]agAsk{}
	c.finishOpenItems("interrupted")
	if stopped {
		c.noteInterrupted()
	}
	empty := failed == "" && !stopped && c.emptyTurn()
	if empty {
		turn.State = "quiet"
	}
	c.compactTurn(turn)
	c.put(turn)
	c.meta.Updated, c.lastUse = time.Now(), time.Now()
	c.state.TurnStart = nil
	c.setStatus("idle", "")
	if of := getChat(c.meta.Of); c.isRoom() {
		if of != nil {
			go func(task string) {
				if failed == agLimitText { // when it ends, for the queue (limitOf)
					if err := askAntigravityLimits(); err != nil {
						log.Printf("antigravity: %v", err)
					}
				}
				of.roomTurnEnded(task, failed, stopped)
			}(c.meta.Task)
		}
	} else {
		c.turnOver(turn, stopped)
	}
	agLimitsSoon()
	c.emitMeta()
	c.emitState()
	c.scheduleSave()
}
