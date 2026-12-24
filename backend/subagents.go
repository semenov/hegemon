package main

// What a subagent does, in its card (hgm-te57j2). Claude Code's lines name the card they belong to
// (parent_tool_use_id); here it's the same for the others, each of which tells of its subagents in its own way: Codex runs
// one as a thread of its own, OpenCode as a session, Antigravity as a conversation it says nothing of, but keeps a journal
// of on the disk. A step is an item with Parent, the card's ToolID; only tool calls, as with Claude. The card is at work
// till the subagent has answered, and its Result is that answer.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// putStep shows a subagent's step in its card. Caller holds c.mu.
func (c *Chat) putStep(card string, step *Item) {
	of := c.item(card)
	if of == nil {
		return
	}
	step.Parent = of.ToolID
	fresh := c.item(step.ID) == nil
	c.put(step)
	if fresh && of.Bg != nil && of.Bg.Status == "running" { // its row among what runs in the background
		n := 0
		for _, it := range c.items {
			if it.Kind == "tool" && it.Parent == of.ToolID {
				n++
			}
		}
		c.updateBg(of.Bg.Task, func(it *Item) { it.Bg.Steps, it.Bg.LastTool = n, step.Tool })
		t := taskLine{TaskID: of.Bg.Task, LastToolName: step.Tool}
		json.Unmarshal(fmt.Appendf(nil, `{"usage":{"tool_uses":%d}}`, n), &t)
		c.agentStep(t)
	}
}

// endSteps: the subagent is over, and so is whatever of its steps had no end. Caller holds c.mu.
func (c *Chat) endSteps(toolID string) {
	for _, it := range slices.Clone(c.items) {
		if toolID != "" && it.Kind == "tool" && it.Parent == toolID && (it.State == "running" || it.State == "streaming") {
			cp := *it
			cp.State, cp.InputRaw = "interrupted", ""
			c.put(&cp)
			c.endSteps(it.ToolID)
		}
	}
}

// endAgent closes a subagent's card with its answer. Caller holds c.mu.
func (c *Chat) endAgent(card, state, answer string) {
	it := c.item(card)
	if it == nil || it.State == "interrupted" { // Stop ended it, and its card says so
		return
	}
	cp := *it
	cp.State, cp.Result = state, clip(strings.TrimSpace(answer), maxResult)
	cp.DurationMS = time.Since(it.TS).Milliseconds()
	c.put(&cp)
	c.endSteps(cp.ToolID)
	c.scheduleSave()
}

// ---- Codex ----

// cxAgent is a subagent of Codex's: a thread of its own.
type cxAgent struct {
	card string // our item
	turn string // what goes on in it, "" when it's done
	said string // its last answer
}

// cxAgentTask is the card of a subagent set to work: started, or given more to do. Codex has two kinds of tools for it, by
// the model. The older ones (seen with GPT-5.6 Luna) give the assignment; the newer (GPT-6 Sol) only the subagent's name.
func (x *cxItem) agentTask() (thread, description, prompt string, ok bool) {
	switch {
	case x.Type == "collabAgentToolCall" && (x.Tool == "spawnAgent" || x.Tool == "sendInput") && x.Prompt != nil && *x.Prompt != "":
		if len(x.Receivers) > 0 {
			thread = x.Receivers[0]
		}
		return thread, clip(oneLine(*x.Prompt), 80), *x.Prompt, true
	case x.Type == "subAgentActivity" && x.Kind == "started" && x.AgentPath != "":
		return x.AgentThread, strings.ReplaceAll(filepath.Base(x.AgentPath), "_", " "), "", true
	}
	return "", "", "", false
}

// cxAgentOf ties a subagent's thread to its card. Caller holds c.mu.
func (c *Chat) cxAgentOf(thread, card string) {
	if thread == "" || c.cx.srv == nil {
		return
	}
	a := c.cx.agents[thread]
	if a != nil && a.card != card { // more to do for one that was there: from now on in the new card
		if it := c.item(a.card); it != nil && it.State == "running" {
			c.endAgent(a.card, "done", a.said)
		}
		a.card = card
	}
	if a == nil {
		if c.cx.agents == nil {
			c.cx.agents = map[string]*cxAgent{}
		}
		c.cx.agents[thread] = &cxAgent{card: card}
	}
	c.cx.srv.mu.Lock()
	c.cx.srv.threads[thread] = c // what it does and asks comes to this chat
	c.cx.srv.mu.Unlock()
}

// cxAgentEvent: something happens in a subagent's thread. Caller holds c.mu.
func (c *Chat) cxAgentEvent(method string, p *cxParams) {
	a := c.cx.agents[p.ThreadID]
	if a == nil {
		return
	}
	card := c.item(a.card)
	if card == nil {
		return
	}
	switch {
	case method == "turn/started" && p.Turn != nil:
		a.turn, a.said = p.Turn.ID, ""
		if card.State == "interrupted" { // stopped before it had begun
			c.cxStopAgent(p.ThreadID, a)
			return
		}
		if card.State != "running" && (card.Bg == nil || card.Bg.Status != "running") { // told to go on
			cp := *card
			cp.State, cp.Result, cp.Bg = "running", "", nil
			c.put(&cp)
			if c.cx.turn == "" {
				c.cxAgentsStay()
			}
		}
	case method == "item/started" && p.Item != nil, method == "item/completed" && p.Item != nil:
		x, done := p.Item, method == "item/completed"
		if done && x.Type == "agentMessage" && strings.TrimSpace(x.Text) != "" {
			a.said = cxShown(x.Text, false)
		}
		if card.State != "interrupted" {
			c.cxAgentStep(a.card, x, done)
		}
	case method == "turn/completed" && p.Turn != nil:
		c.cxAgentOver(p.ThreadID, a, p)
	}
}

func (c *Chat) cxAgentStep(card string, x *cxItem, done bool) {
	result, state := "", "running"
	if done {
		result, state = x.outcome()
	}
	for _, it := range cxTools(x) {
		if old := c.item(it.ID); old != nil {
			if !done {
				continue
			}
			in := it.Input
			cp := *old
			if it = &cp; x.Type != "commandExecution" {
				it.Input = in
			}
			it.DurationMS = time.Since(old.TS).Milliseconds()
		}
		if thread, _, _, ok := x.agentTask(); ok { // one of its own
			if it.State == "" {
				it.State = "running"
			}
			if done && state == "error" {
				it.State, it.Result = state, result
			}
			c.putStep(card, it)
			c.cxAgentOf(thread, it.ID)
			continue
		}
		it.State, it.Result = state, result
		c.putStep(card, it)
		if done {
			c.showPicture(it)
		}
	}
}

// cxAgentOver: a subagent has answered, failed or was stopped.
func (c *Chat) cxAgentOver(thread string, a *cxAgent, p *cxParams) {
	a.turn = ""
	card := c.item(a.card)
	state, status, answer := "done", "completed", a.said
	switch {
	case p.Turn.Error != nil:
		state, status, answer = "error", "failed", p.Turn.Error.Message
	case p.Turn.Status == "interrupted":
		status = "stopped"
	case p.Turn.Status == "failed":
		state, status = "error", "failed"
	}
	bg := card.Bg != nil && card.Bg.Status == "running"
	if !bg {
		if status == "stopped" {
			state = "interrupted"
		}
		c.endAgent(a.card, state, answer)
		return
	}
	c.updateBg(thread, func(it *Item) { it.Bg.Status = status })
	c.endAgent(a.card, state, answer)
	c.lastUse = time.Now()
	if status != "stopped" { // the user's own Stop needs no answer
		var in struct {
			Description string `json:"description"`
		}
		json.Unmarshal(card.Input, &in)
		go c.cxWake("A subagent", in.Description, status, "What it answered", clip(answer, 4000))
	}
	c.bgEnded(taskLine{TaskID: thread, Status: status})
}

// cxAgentsStay: the turn is over and its subagents aren't: they go on in the background. Caller holds c.mu.
func (c *Chat) cxAgentsStay() {
	for thread, a := range c.cx.agents {
		it := c.item(a.card)
		if it == nil || it.State != "running" || it.Parent != "" { // one of a subagent's own goes by that one
			continue
		}
		var in struct {
			Description string `json:"description"`
		}
		json.Unmarshal(it.Input, &in)
		cp := *it
		cp.State, cp.Bg = "done", &Background{Task: thread, Type: "agent", Status: "running"}
		c.put(&cp)
		c.bgItems[thread] = a.card
		c.bgList = append(c.bgList, BgTask{Task: thread, Type: "agent", Description: in.Description, Start: it.TS.UnixMilli()})
	}
	c.showBackground()
}

// cxStopAgent ends what a subagent does, its commands too: Codex leaves both when the turn that began it is
// stopped. Caller holds c.mu.
func (c *Chat) cxStopAgent(thread string, a *cxAgent) {
	s, turn := c.cx.srv, a.turn
	if s == nil || turn == "" {
		return
	}
	go func() {
		if err := s.call("turn/interrupt", map[string]any{"threadId": thread, "turnId": turn}, nil); err != nil {
			log.Printf("codex: stopping a subagent: %v", err)
		}
		s.call("thread/backgroundTerminals/clean", map[string]any{"threadId": thread}, nil)
	}()
}

// ---- Antigravity ----

// agBrain is where it keeps what it knows of a conversation. The journal in it is the one it names to the model itself, when
// a subagent starts ("logAbsoluteUri"): a line for each step, only ever added to. We only read it.
func agBrain(conversation string, more ...string) string {
	return filepath.Join(append([]string{homeDir, ".gemini", "antigravity-cli", "brain", conversation, ".system_generated"}, more...)...)
}

// agAgent is a subagent of Antigravity's: a conversation of its own.
type agAgent struct {
	card  string         // our item
	of    string         // the conversation it reports to
	read  int64          // how much of its journal we've seen
	calls int            // the step the last calls were made at
	names []string       // our items of those calls, "" for one that isn't shown
	runs  map[int]string // commands it left running, by step
	said  string         // what it has reported
	idle  bool           // it has nothing more to do
}

type agLine struct {
	Step    int    `json:"step_index"`
	Type    string `json:"type"`   // PLANNER_RESPONSE: the model's; GENERIC: what a call gave; SYSTEM_MESSAGE
	Status  string `json:"status"` // DONE | RUNNING: a command goes on by itself
	Exit    *int   `json:"exit_code"`
	Content string `json:"content"`
	Calls   []struct {
		Name string         `json:"name"`
		Args map[string]any `json:"args"`
	} `json:"tool_calls"`
}

const agAgentsEvery = 700 * time.Millisecond

// agAgentsWatch reads on in the subagents' journals while a turn lasts.
func (c *Chat) agAgentsWatch(p *agProc) {
	t := time.NewTicker(agAgentsEvery)
	defer t.Stop()
	for {
		select {
		case <-p.gone:
			return
		case <-t.C:
		}
		c.mu.Lock()
		if c.ag.p == p && c.ag.turn != 0 && !c.ag.stopping {
			c.agAgentsRead()
		}
		c.mu.Unlock()
	}
}

// agAgentsRead finds the subagents that have cards and shows what's new of them. Caller holds c.mu.
func (c *Chat) agAgentsRead() {
	c.agAgentsFind(c.meta.Session)
	for again := true; again; { // one's own subagents are found on the way
		again = false
		for id, a := range c.ag.agents {
			n := len(c.ag.agents)
			c.agJournal(id, a)
			c.agAgentsFind(id)
			again = again || len(c.ag.agents) > n
		}
	}
}

// agAgentsFind ties the subagents a conversation started to their cards, by the assignment. Caller holds c.mu.
func (c *Chat) agAgentsFind(conversation string) {
	var open []*Item
	for _, it := range c.items {
		if it.Kind == "tool" && it.Tool == "Task" && it.State == "running" && c.agAgentAt(it.ID) == nil {
			open = append(open, it)
		}
	}
	if len(open) == 0 || conversation == "" {
		return
	}
	files, _ := filepath.Glob(agBrain(conversation, "subagents", "*.json"))
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".json")
		if c.ag.agents[id] != nil {
			continue
		}
		data, _ := readFrom(agBrain(id, "logs", "transcript_full.jsonl"), 0)
		first, _, whole := bytes.Cut(data, []byte("\n"))
		var l agLine
		if !whole || json.Unmarshal(first, &l) != nil {
			continue
		}
		for i, it := range open {
			var in struct {
				Prompt string `json:"prompt"`
			}
			if json.Unmarshal(it.Input, &in); in.Prompt == "" || !strings.Contains(l.Content, strings.TrimSpace(in.Prompt)) {
				continue
			}
			if c.ag.agents == nil {
				c.ag.agents = map[string]*agAgent{}
			}
			c.ag.agents[id] = &agAgent{card: it.ID, of: conversation, runs: map[int]string{}}
			open = slices.Delete(open, i, i+1)
			break
		}
	}
}

func (c *Chat) agAgentAt(card string) *agAgent {
	for _, a := range c.ag.agents {
		if a.card == card {
			return a
		}
	}
	return nil
}

func readFrom(path string, at int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.Size() <= at {
		return nil, err
	}
	data := make([]byte, st.Size()-at)
	n, err := f.ReadAt(data, at)
	if n > 0 {
		err = nil
	}
	return data[:n], err
}

// agJournal shows what a subagent's journal has got since. Caller holds c.mu.
func (c *Chat) agJournal(id string, a *agAgent) {
	data, _ := readFrom(agBrain(id, "logs", "transcript_full.jsonl"), a.read)
	for {
		line, rest, whole := bytes.Cut(data, []byte("\n"))
		if !whole {
			break
		}
		a.read, data = a.read+int64(len(line))+1, rest
		var l agLine
		if json.Unmarshal(line, &l) == nil {
			c.agJournalLine(id, a, &l)
		}
	}
	card := c.item(a.card)
	switch {
	case card == nil:
	case a.idle && card.State == "running":
		c.endAgent(a.card, "done", a.said)
	case !a.idle && card.State == "done": // it was given more to do
		cp := *card
		cp.State, cp.Result = "running", ""
		c.put(&cp)
	}
}

var (
	agStepHead = regexp.MustCompile(`^(?:Created At: \S+\n)?(?:Completed At: \S+\n)?`)
	agStepTail = regexp.MustCompile(`\nLog: file://\S+\s*$`)
	agTaskOver = regexp.MustCompile(`(?s)Task id "[^"]*/task-(\d+)" (finished|was canceled) with result:\n(.*?)\s*</SYSTEM_MESSAGE>`)
)

func (c *Chat) agJournalLine(id string, a *agAgent, l *agLine) {
	switch l.Type {
	case "PLANNER_RESPONSE":
		a.calls, a.names = l.Step, nil
		for i, call := range l.Calls {
			if call.Name == "send_message" { // its report, or a word to another
				if to, _ := call.Args["Recipient"].(string); to == a.of || to == "" {
					said, _ := call.Args["Message"].(string)
					a.said = agShown(said, false)
				}
				a.names = append(a.names, "")
				continue
			}
			u := &agUpdate{Name: call.Name, Is: agKind(call.Name), Input: call.Args}
			u.Title = cmp.Or(u.arg("toolSummary"), u.path(), call.Name)
			tool, in := u.tool()
			step := &Item{ID: c.agItemID(fmt.Sprintf("%s-%d", id[:min(8, len(id))], l.Step+1+i)), Kind: "tool", Tool: tool, Input: mustJSON(in), State: "running"}
			step.ToolID = step.ID
			c.putStep(a.card, step)
			a.names = append(a.names, step.ID)
		}
		if a.idle = len(l.Calls) == 0 && len(a.runs) == 0; a.idle && a.said == "" {
			a.said = agShown(l.Content, false)
		}
	case "SYSTEM_MESSAGE", "USER_INPUT":
		a.idle = false
		if m := agTaskOver.FindStringSubmatch(l.Content); m != nil {
			n, _ := strconv.Atoi(m[1])
			if step := a.runs[n]; step != "" {
				delete(a.runs, n)
				state := "done"
				if m[2] != "finished" {
					state = "interrupted"
				}
				c.agJournalStep(a, step, m[3], state, nil)
			}
		}
	default:
		if i := l.Step - a.calls - 1; i >= 0 && i < len(a.names) && a.names[i] != "" {
			if l.Status == "RUNNING" {
				a.runs[l.Step] = a.names[i]
				return
			}
			state := "done"
			if l.Status != "DONE" {
				state = "error"
			}
			if it := c.item(a.names[i]); it != nil && it.Tool == "Task" && state == "done" {
				return // one of its own, only begun
			}
			c.agJournalStep(a, a.names[i], l.Content, state, l.Exit)
		}
	}
}

func (c *Chat) agJournalStep(a *agAgent, step, text, state string, exit *int) {
	it := c.item(step)
	if it == nil {
		return
	}
	text = agStepTail.ReplaceAllString(agStepHead.ReplaceAllString(text, ""), "")
	if exit == nil { // a command that ran on says it in words only
		if m := agOutputHead.FindStringSubmatch(text); m != nil && m[1] != "" {
			n, _ := strconv.Atoi(m[1])
			exit = &n
		}
	}
	u := agUpdate{Output: mustJSON(map[string]any{"output": text, "exit_code": exit})}
	cp := *it
	cp.State, cp.Result, cp.DurationMS = state, u.result(), time.Since(it.TS).Milliseconds()
	if exit != nil && *exit > 0 {
		cp.State = "error"
	}
	c.putStep(a.card, &cp)
	c.showPicture(&cp)
}

// agKind is a tool's kind as the protocol would have it; the journal has only names.
func agKind(name string) string {
	switch {
	case name == "run_command":
		return "execute"
	case name == "search_web", strings.HasPrefix(name, "read_url"):
		return "fetch"
	case strings.HasPrefix(name, "grep"), strings.HasPrefix(name, "find_"), strings.HasPrefix(name, "list_dir"):
		return "search"
	case name == "read_file", name == "view_file":
		return "read"
	case name == "delete_file":
		return "delete"
	case strings.HasPrefix(name, "edit_"), strings.HasPrefix(name, "write_"), strings.HasPrefix(name, "create_file"), strings.Contains(name, "replace_file"):
		return "edit"
	}
	return "other"
}

// agAgentsOver: the turn has ended, and with it the subagents. One that has reported may not have written its
// last line yet. Caller holds c.mu.
func (c *Chat) agAgentsOver(stopped bool) {
	c.agAgentsRead()
	if !stopped {
		for _, it := range slices.Clone(c.items) {
			if it.Kind != "tool" || it.Tool != "Task" || it.State != "running" {
				continue
			}
			said := ""
			if a := c.agAgentAt(it.ID); a != nil {
				said = a.said
			}
			c.endAgent(it.ID, "done", said)
		}
	}
}
