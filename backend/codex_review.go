package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
	"unicode"
)

// What Codex's sandbox doesn't allow, its automatic reviewer (`auto_review`) decides, in chats as in tasks
// (the user, Dec 24: a card for each harmless command was too much). What it turns down in a chat, the user
// decides. Codex doesn't wait for that: the command has failed for it, and its turn goes on. So the card stays
// after the turn, and after a restart of ours; Allow tells Codex the user has approved that very action
// (thread/approveGuardianDeniedAction, as its own terminal app does) and has it try again. The reviewer then looks
// once more, knowing of the approval.

const reviewPrefix = "review-" // the request id of such a card

// deniedReview is what Allow needs, kept with the card.
type deniedReview struct {
	Session string          `json:"session"`         // the chat's thread then
	Thread  string          `json:"thread"`          // where it was asked: a subagent's has its own
	Why     string          `json:"why,omitempty"`   // the reviewer's reason
	Event   json.RawMessage `json:"event,omitempty"` // the refusal as Codex wants it back; none if the reviewer didn't answer
}

// cxReviewed shows what the automatic reviewer turned down: in a chat as a card the user can still allow,
// in a task as a word of it. Caller holds c.mu.
func (c *Chat) cxReviewed(params json.RawMessage) {
	var r struct {
		ID     string  `json:"reviewId"`
		Thread string  `json:"threadId"`
		Target *string `json:"targetItemId"`
		Review struct {
			Status    string  `json:"status"`
			Rationale *string `json:"rationale"`
		} `json:"review"`
		Action struct {
			Type    string   `json:"type"`
			Command string   `json:"command"`
			Cwd     string   `json:"cwd"`
			Host    string   `json:"host"`
			Files   []string `json:"files"`
			Server  string   `json:"server"`
			Tool    string   `json:"toolName"`
			Reason  *string  `json:"reason"`
		} `json:"action"`
	}
	json.Unmarshal(params, &r)
	if r.Review.Status == "inProgress" {
		return
	}
	it := &Item{ID: c.newID("ask"), Kind: "ask", State: "denied", Answer: "The automatic review said no"}
	if r.Review.Status != "denied" {
		it.Answer = "The automatic review didn't answer"
	}
	if r.Target != nil {
		it.ToolID = *r.Target
	}
	rationale := ""
	if r.Review.Rationale != nil {
		rationale = strings.TrimSpace(*r.Review.Rationale)
	}
	it.Text = rationale
	switch a := r.Action; a.Type {
	case "command":
		it.Tool, it.Input = "Bash", mustJSON(map[string]any{"command": cxCommand(a.Command)})
	case "networkAccess":
		it.Tool, it.Input = "Network", mustJSON(map[string]any{"detail": a.Host})
	case "applyPatch":
		for i, f := range a.Files {
			a.Files[i] = tildePath(f)
		}
		it.Tool, it.Input = "ChangeFiles", mustJSON(map[string]any{"detail": strings.Join(a.Files, "\n")})
	case "mcpToolCall":
		it.Tool, it.Input = "Confirm", mustJSON(map[string]any{"server": a.Server, "detail": a.Tool})
	default:
		it.Tool, it.Input = "MoreAccess", mustJSON(map[string]any{"detail": ""})
	}
	// The same action asked for again: the card from before has had its time.
	allowed := false
	for i := len(c.items) - 1; i >= 0 && c.items[i].Kind != "user"; i-- {
		if old := c.items[i]; old.Review != nil && old.Tool == it.Tool && bytes.Equal(old.Input, it.Input) {
			allowed = allowed || old.State == "allowed"
			c.dropReview(old)
		}
	}
	step := Permit{Agent: agentName(engineCodex), Tool: it.Tool, Input: it.Input, Cwd: r.Action.Cwd, Dir: c.projectDir(), Why: clip(oneLine(rationale), 600)}
	if c.isRoom() {
		if r.Review.Status == "denied" {
			step.Review = &deniedReview{Session: c.meta.Session, Thread: r.Thread, Why: rationale, Event: cxDenial(params)}
		}
		go c.cxPermit(step, it, r.Review.Status)
		return
	}
	if r.Review.Status == "approved" {
		return
	}
	// Allowed by the user, and turned down once more: the reviewer has things no word of theirs opens
	// ("critical"), and the same card again would only go round.
	if allowed {
		it.Answer = "The automatic review said no again"
	}
	if it.Text = it.Answer; rationale != "" {
		it.Text += ": " + rationale
	}
	if allowed || r.Review.Status == "aborted" {
		c.put(it)
		return
	}
	d := deniedReview{Session: c.meta.Session, Thread: r.Thread, Why: rationale}
	if r.Review.Status == "denied" {
		d.Event = cxDenial(params)
	}
	it.State, it.Answer, it.RequestID, it.Review = "pending", "", reviewPrefix+r.ID, &d
	key := it.Tool + string(it.Input)
	if r.Review.Status == "denied" && d.Event != nil && softGateJudge != nil && !c.cx.autoApproved[key] {
		go c.cxReviewGate(c.cx.srv, it, d, key, r.Action.Cwd)
		return
	}
	c.put(it)
	notifyWaiting(c, it)
}

// cxReviewGate runs Lunokod's soft check on a step Codex's own reviewer denied in a chat. No lock held.
func (c *Chat) cxReviewGate(s *cxServer, it *Item, d deniedReview, key, cwd string) {
	allow, judged, why := c.softGate(c.gateActionFor(it.Tool, it.Input, cwd))
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cx.srv != s || c.meta.Session != d.Session {
		return
	}
	if allow {
		if c.cx.autoApproved == nil {
			c.cx.autoApproved = map[string]bool{}
		}
		c.cx.autoApproved[key] = true
		c.cxAutoApprove(it, d)
		return
	}
	if judged && why != "" && it.Text == it.Answer {
		it.Text += ": " + why
	}
	c.put(it)
	notifyWaiting(c, it)
}

// cxAutoApprove tells Codex that Lunokod's soft check allowed a guardian-denied step and asks it to retry once. Caller holds c.mu.
func (c *Chat) cxAutoApprove(it *Item, d deniedReview) {
	if c.cx.srv == nil || c.meta.Session != d.Session {
		return
	}
	if d.Event != nil {
		if err := c.cx.srv.call("thread/approveGuardianDeniedAction", map[string]any{"threadId": d.Thread, "event": d.Event}, nil); err != nil {
			log.Printf("chat %s: codex: approving what was turned down: %v", c.meta.ID[:8], err)
		}
	}
	var in struct {
		Command string `json:"command"`
		Detail  string `json:"detail"`
	}
	json.Unmarshal(it.Input, &in)
	what := strings.TrimSpace(it.Tool + ": " + in.Command + in.Detail)
	note := "<lunokod-note>\nThis message is from the app. Lunokod's automatic check has allowed the step your automatic review turned down. Do exactly that now, asking for approval as before, then go on with the work:\n" + what + "\n</lunokod-note>"
	c.cxTell(note)
}

// cxDenial is the refusal in the shape thread/approveGuardianDeniedAction takes: Codex's own event, which has the
// fields of the notification under names of its own.
func cxDenial(params json.RawMessage) json.RawMessage {
	var n map[string]any
	json.Unmarshal(params, &n)
	review, _ := n["review"].(map[string]any)
	action, _ := snakeKeys(n["action"]).(map[string]any)
	for _, k := range []string{"type", "source", "protocol"} {
		if v, ok := action[k].(string); ok {
			action[k] = snake(v)
		}
	}
	return mustJSON(map[string]any{"id": n["reviewId"], "target_item_id": n["targetItemId"], "turn_id": n["turnId"],
		"started_at_ms": n["startedAtMs"], "completed_at_ms": n["completedAtMs"], "status": "denied",
		"risk_level": review["riskLevel"], "user_authorization": review["userAuthorization"], "rationale": review["rationale"],
		"decision_source": n["decisionSource"], "action": action})
}

func snake(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsUpper(r) {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func snakeKeys(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, x := range v {
			out[snake(k)] = snakeKeys(x)
		}
		return out
	case []any:
		for i, x := range v {
			v[i] = snakeKeys(x)
		}
	}
	return v
}

// dropReview: the card has nothing to decide any more. Caller holds c.mu.
func (c *Chat) dropReview(it *Item) {
	if it.Review != nil && it.State == "pending" {
		cp := *it
		cp.State = "cancelled"
		c.put(&cp)
	}
}

// dropReviews: the user went on without them, or the session is over. Caller holds c.mu.
func (c *Chat) dropReviews() {
	for _, it := range c.items {
		c.dropReview(it)
	}
}

// answerReview is the user's word on what the reviewer turned down. Caller holds c.mu.
func (c *Chat) answerReview(req string, allow bool, message string) (int, any) {
	var it *Item
	for _, x := range c.items {
		if x.RequestID == req && x.Review != nil && x.State == "pending" {
			it = x
		}
	}
	if it == nil {
		return 200, map[string]bool{"ok": true} // answered already, or not needed any more
	}
	cp := *it
	cp.State = "allowed"
	if message = strings.TrimSpace(message); !allow {
		cp.State, cp.Answer = "denied", message
	}
	if allow || message != "" || c.cx.turn != "" { // else Codex has ended its turn without it, and that's that
		if err := c.cxDecided(it, allow, message); err != nil {
			return 502, errBody(err.Error())
		}
	}
	c.put(&cp)
	c.emitState()
	c.emitMeta()
	c.scheduleSave()
	return 200, map[string]bool{"ok": true}
}

// reviewPending: Codex is to hear what the user says to it. No lock held.
func (c *Chat) reviewPending(req string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.ContainsFunc(c.items, func(it *Item) bool { return it.RequestID == req && it.Review != nil && it.State == "pending" })
}

func (c *Chat) cxDecided(it *Item, allow bool, message string) error {
	s, err := c.cxOpen(nil)
	if err != nil {
		return err
	}
	if c.meta.Session != it.Review.Session { // Codex had lost it
		return fmt.Errorf("That Codex session is over: ask for it in a message")
	}
	if allow && it.Review.Event != nil {
		if err := s.call("thread/approveGuardianDeniedAction", map[string]any{"threadId": it.Review.Thread, "event": it.Review.Event}, nil); err != nil {
			log.Printf("chat %s: codex: approving what was turned down: %v", c.meta.ID[:8], err) // the words below say it too
		}
	}
	var in struct {
		Command string `json:"command"`
		Detail  string `json:"detail"`
	}
	json.Unmarshal(it.Input, &in)
	what := strings.TrimSpace(it.Tool + ": " + in.Command + in.Detail)
	note := "The user has seen on the phone what the automatic review turned down"
	if it.Review.Why != "" {
		note += ", with its reason (" + it.Review.Why + ")"
	}
	if allow {
		note += ", and pressed Allow. Do exactly that now, asking for approval as before, then go on with the work:\n" + what
	} else {
		note += ", and pressed Don't allow. Leave it out:\n" + what
	}
	input := []map[string]any{cxText("<lunokod-note>\nThis message is from the app. " + note + "\n</lunokod-note>")}
	if message != "" {
		input = append(input, cxText(message))
	}
	if err := c.cxTurn(input, map[string]any{}); err != nil {
		return fmt.Errorf("couldn't reach Codex: %v", err)
	}
	c.meta.Updated, c.lastUse = time.Now(), time.Now()
	if !c.busy() {
		c.startTurnIfIdle()
		c.setStatus("thinking", "")
	}
	return nil
}
