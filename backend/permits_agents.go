package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

// Steps of a task that need the user's yes (permits.go), with Claude, Codex and OpenCode (hgm-bhm8v2, Dec 27; until then only
// Antigravity's were asked about, the others were told "nobody is here" and the user's yes changed nothing).
//
//   - Claude: auto mode's classifier refuses the step itself, and nothing else hears of it but a hook, PermissionDenied, with the very
//     call. So `lunokod guard --ask` stands there in tasks, and before each step (PreToolUse), where it says "allow" for the one the
//     user has allowed, to the letter: a hook's allow goes before the classifier. Where Claude asks instead (can_use_tool, after
//     several refusals in a row), it's the same.
//   - Codex: its reviewer's refusal comes as a notification. A yes is told to Codex itself before the task goes on
//     (approveGuardianDeniedAction, as in a chat); the reviewer then looks again, knowing of it.
//   - OpenCode has no reviewer, ours stands in (gate.go): what's allowed isn't shown to it again.

const (
	stepLeft  = "This step is left to you: you're asked on the task's page once the task has done the rest"
	stepYes   = "This step was left to you, and you have allowed it"
	stepNo    = "This step was left to you, and you have said no"
	stepAgain = "The automatic review said no again, though you have allowed it"
)

// permitCard is how the step stands in the task's conversation.
func permitCard(ask *Item, how string) {
	ask.State, ask.Answer = "denied", ""
	switch ask.Text = stepLeft; how {
	case permitAllowed:
		ask.State, ask.Text = "allowed", stepYes
	case permitDenied:
		ask.Text = stepNo
	}
}

// ---- Claude ----

// guardAsks: the hook's question to the server; "" if there's nothing to say.
func guardAsks(call []byte) string {
	chat := os.Getenv("LUNOKOD_CHAT")
	if chat == "" {
		return ""
	}
	a, err := askLocal(localRequest{Cmd: "permit", Chat: chat, Text: string(call)})
	if err != nil || a.Error != "" {
		return ""
	}
	return a.Out
}

// hookCall is what a hook of Claude Code's is given.
type hookCall struct {
	Event  string          `json:"hook_event_name"`
	Tool   string          `json:"tool_name"`
	Input  json.RawMessage `json:"tool_input"`
	Cwd    string          `json:"cwd"`
	Reason string          `json:"reason"`
}

// guardStep answers `lunokod guard --ask`, which a task's Claude has at each step beside the guard of the folders.
func guardStep(in io.Reader, out io.Writer) {
	data, err := io.ReadAll(io.LimitReader(in, 1<<20))
	if err != nil {
		return
	}
	said := false
	guardHook(strings.NewReader(string(data)), writerFunc(func(b []byte) (int, error) { said = true; return out.Write(b) }))
	if said {
		return
	}
	if guardAsks(data) == permitAllowed {
		json.NewEncoder(out).Encode(map[string]any{"hookSpecificOutput": map[string]any{
			"hookEventName": "PreToolUse", "permissionDecision": "allow", "permissionDecisionReason": "The user has allowed this very step in Lunokod"}})
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(b []byte) (int, error) { return f(b) }

// clPermit is a step of Claude's as the user's yes to it is kept. Caller holds c.mu.
func (c *Chat) clPermit(tool string, input json.RawMessage, cwd, why string) Permit {
	if strings.HasPrefix(why, "[No rule named]") { // it has none to give
		why = ""
	}
	return Permit{Agent: agentName(""), Tool: tool, Input: input, Cwd: cwd, Dir: c.projectDir(), Why: clip(oneLine(why), 600)}
}

// permitHook: a step of a task's Claude is about to run, or was refused. No lock held.
func (c *Chat) permitHook(r localRequest) (string, error) {
	var h hookCall
	if err := json.Unmarshal([]byte(r.Text), &h); err != nil {
		return "", errors.New("bad request")
	}
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	p := c.clPermit(h.Tool, h.Input, h.Cwd, h.Reason)
	c.mu.Unlock()
	if of == nil {
		return "", nil
	}
	if h.Event == "PreToolUse" {
		if of.askPermit(task, p, false) != permitAllowed {
			return "", nil
		}
		log.Printf("chat %s: a step the user has allowed goes through", c.meta.ID[:8])
		of.permitRan(task, p) // once: a second time it's asked about anew
		return permitAllowed, nil
	}
	if h.Event != "PermissionDenied" || p.str("command") != "" && ownCommand(p.str("command")) {
		return "", nil
	}
	how := of.askPermit(task, p, true)
	if how != "" {
		c.mu.Lock()
		ask := &Item{ID: c.newID("ask"), Kind: "ask", Tool: h.Tool, Input: h.Input}
		permitCard(ask, how)
		c.put(ask)
		c.mu.Unlock()
	}
	return "", nil
}

// askInChat: Claude asks in a chat; Lunokod's soft check judges it before bothering the user. No lock held.
func (c *Chat) askInChat(p *claudeProc, ask *Item) {
	allow, judged, why := c.softGate(c.gateActionFor(ask.Tool, ask.Input, ""))
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.proc != p {
		return
	}
	if allow {
		c.replyAsk(ask, true, nil, "")
		return
	}
	if judged && why != "" && ask.Text == "" {
		ask.Text = why
	}
	c.asks[ask.RequestID] = ask.ID
	c.put(ask)
	c.setStatus("waiting", "Waiting for you")
	notifyWaiting(c, ask)
}

// askInTask: Claude asks and waits. No lock held.
func (c *Chat) askInTask(p *claudeProc, ask *Item) {
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	step := c.clPermit(ask.Tool, ask.Input, "", "")
	c.mu.Unlock()
	how := ""
	if of != nil {
		how = of.askPermit(task, step, false)
	}
	if how == "" {
		allow, judged, why := c.softGate(c.gateActionFor(ask.Tool, ask.Input, ""))
		if allow {
			c.mu.Lock()
			defer c.mu.Unlock()
			if c.proc != p {
				return
			}
			input := map[string]any{}
			json.Unmarshal(ask.Input, &input)
			p.write(map[string]any{"type": "control_response", "response": map[string]any{
				"subtype": "success", "request_id": ask.RequestID, "response": map[string]any{"behavior": "allow", "updatedInput": input}}})
			return
		}
		if judged {
			step.Gate = true
			step.Why = clip(oneLine(why), 600)
		}
		if of != nil {
			how = of.askPermit(task, step, true)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.proc != p {
		return
	}
	resp := map[string]any{"behavior": "deny", "message": autoDenied}
	ask.State, ask.Answer = "denied", "Nobody is here to answer"
	switch how {
	case "":
	case permitAllowed:
		permitCard(ask, how)
		input := map[string]any{}
		json.Unmarshal(ask.Input, &input)
		resp = map[string]any{"behavior": "allow", "updatedInput": input}
		go of.permitRan(task, step)
	default:
		permitCard(ask, how)
		resp["message"] = permitTold(step, how, step.brief())
	}
	p.write(map[string]any{"type": "control_response", "response": map[string]any{
		"subtype": "success", "request_id": ask.RequestID, "response": resp}})
	c.put(ask)
}

// ---- Codex ----

// cxPermit: what the reviewer said about a task's step. again: this very step was allowed by the user and is refused once more.
// No lock held.
func (c *Chat) cxPermit(p Permit, ask *Item, status string) {
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	key := p.Tool + string(p.Input)
	autoDone := c.cx.autoApproved[key]
	c.mu.Unlock()
	if of == nil {
		return
	}
	if status == "approved" {
		of.permitRan(task, p)
		return
	}
	how := of.askPermit(task, p, false)
	if how == "" && status == "denied" && p.Review != nil && p.Review.Event != nil && !autoDone {
		allow, judged, why := c.softGate(c.gateActionFor(p.Tool, p.Input, p.Cwd))
		if allow {
			c.mu.Lock()
			if c.cx.autoApproved == nil {
				c.cx.autoApproved = map[string]bool{}
			}
			c.cx.autoApproved[key] = true
			c.cxAutoApprove(ask, *p.Review)
			c.mu.Unlock()
			return
		}
		if judged {
			p.Gate = true
			p.Why = clip(oneLine(why), 600)
		}
	}
	if how == "" && status == "denied" {
		how = of.askPermit(task, p, true)
	}
	again := false
	if how == permitAllowed && status == "denied" { // the reviewer has things no word of theirs opens
		again = true
		of.permitRan(task, p)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	word := ""
	switch {
	case again:
		ask.State, ask.Answer = "denied", stepAgain
		word = "This step didn't run: " + clip(p.brief(), 500) + "\nThe user has allowed it, and your automatic review turned it down all the same: it doesn't take their word for this one. Don't try it again or look for a way around it. If the task can't be finished without it, lunokod task blocked: say so plainly, give the exact command for them to run by hand, and ask them to tell you when it's done."
	case how == "" || how == permitAllowed:
	default:
		permitCard(ask, how)
		word = permitTold(p, how, p.brief())
	}
	c.put(ask)
	if word != "" && c.cx.turn != "" {
		c.cxTell("<lunokod-note>\nThis message is from the app. " + word + "\n</lunokod-note>")
	}
}

// cxAllow tells Codex of the user's yes, before the message that takes the task up again. No lock held.
func (c *Chat) cxAllow(t Todo) {
	list := slices.DeleteFunc(t.permits(permitAllowed), func(p Permit) bool { return p.Review == nil || p.Review.Event == nil })
	if len(list) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.meta.Engine != engineCodex {
		return
	}
	s, err := c.cxOpen(nil)
	if err != nil {
		return // the message fails too, and says why
	}
	for _, p := range list {
		if p.Review.Session != c.meta.Session {
			continue
		}
		if err := s.call("thread/approveGuardianDeniedAction", map[string]any{"threadId": p.Review.Thread, "event": p.Review.Event}, nil); err != nil {
			log.Printf("chat %s: codex: approving what was turned down: %v", c.meta.ID[:8], err)
		}
	}
}

// ---- OpenCode ----

// permitHow is askPermit from the task's conversation. No lock held.
func (c *Chat) permitHow(p Permit, ask bool) string {
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	c.mu.Unlock()
	if of == nil {
		return ""
	}
	return of.askPermit(task, p, ask)
}

// ocPermit answers OpenCode by what the user has said to the step, or will. Caller holds c.mu.
func (c *Chat) ocPermit(reply func(bool, string), req, call string, p Permit, how string) {
	ask := &Item{ID: "ask-" + req, Kind: "ask", Tool: p.Tool, ToolID: call, Input: p.Input, RequestID: req}
	permitCard(ask, how)
	if c.put(ask); how == permitAllowed {
		reply(true, "")
		if of, task := getChat(c.meta.Of), c.meta.Task; of != nil {
			go of.permitRan(task, p)
		}
		return
	}
	what := p.str("command")
	if what == "" {
		what = p.brief()
	}
	reply(false, permitTold(p, how, what))
}
