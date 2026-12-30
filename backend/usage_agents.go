package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Select numeric fields explicitly. In particular never marshal an agent event into the journal.
func counters(raw json.RawMessage, pairs ...string) amounts {
	var data map[string]json.RawMessage
	json.Unmarshal(raw, &data)
	v := amounts{}
	for i := 0; i < len(pairs); i += 2 {
		var n *float64
		if json.Unmarshal(data[pairs[i]], &n) == nil && n != nil && *n >= 0 {
			v[pairs[i+1]] = *n
		}
	}
	return v
}

func (v amounts) sum(parts ...string) {
	if _, ok := v["total"]; ok {
		return
	}
	var total float64
	for _, k := range parts {
		x, ok := v[k]
		if !ok {
			return
		}
		total += x
	}
	v["total"] = total
}

func (v amounts) include(k string, parts ...string) {
	if _, ok := v[k]; !ok {
		return
	}
	for _, p := range parts {
		v[k] += v[p]
	}
}

// model_usage_since_last_result already includes child agents and auxiliary models.
// An empty map really does add nothing (e.g. background notifications).
func claudeCharge(a allocation, raw []byte) {
	var d struct {
		UUID    string
		Session string                     `json:"session_id"`
		Since   map[string]json.RawMessage `json:"model_usage_since_last_result"`
		Usage   json.RawMessage
		Replay  bool `json:"isReplay"`
	}
	if json.Unmarshal(raw, &d) != nil || d.Replay {
		return
	}
	var rows []charge
	for model, b := range d.Since {
		v := counters(b, "inputTokens", "input", "outputTokens", "output", "cacheReadInputTokens", "read", "cacheCreationInputTokens", "write", "thinkingTokens", "reason", "cacheCreationEphemeral5mInputTokens", "write5m", "cacheCreationEphemeral1hInputTokens", "write1h", "costUSD", "estimate", "webSearchRequests", "search")
		v.include("input", "read", "write")
		v.sum("input", "output")
		rows = append(rows, a.on("Claude", model, v))
	}
	if d.Since == nil {
		v := counters(d.Usage, "input_tokens", "input", "output_tokens", "output", "cache_read_input_tokens", "read", "cache_creation_input_tokens", "write")
		var u struct {
			Details json.RawMessage `json:"output_tokens_details"`
		}
		json.Unmarshal(d.Usage, &u)
		for k, x := range counters(u.Details, "thinking_tokens", "reason") {
			v[k] = x
		}
		v.include("input", "read", "write")
		v.sum("input", "output")
		rows = append(rows, a.on("Claude", a.Model, v))
	}
	id := d.UUID
	if id == "" {
		id = usageID(string(raw))
	}
	recordCharge(usageID("claude", d.Session, id), rows...)
}

type cxCounts amounts

func (v *cxCounts) UnmarshalJSON(raw []byte) error {
	*v = cxCounts(counters(raw, "inputTokens", "input", "cachedInputTokens", "read", "cacheWriteInputTokens", "write", "outputTokens", "output", "reasoningOutputTokens", "reason", "totalTokens", "total"))
	return nil
}

// The first total on resume can contain months of history. Only last belongs
// to this notification. Use total for ordering, never as an amount to add.
func (c *Chat) codexCharge(p *cxParams) bool {
	u := p.Usage
	if u == nil || p.ThreadID == "" || u.Total.Total <= 0 {
		return false
	}
	a := c.allocation()
	model := cmp.Or(c.meta.ModelID, strings.TrimPrefix(c.meta.Model, cxPrefix))
	if p.ThreadID == c.meta.Session {
		if c.cx.turn == "" || p.TurnID != "" && c.cx.turn != p.TurnID {
			return false
		}
	} else {
		model = ""
	}
	v := amounts(u.Last)
	return meter.record(observation{Thread: usageID(p.ThreadID), High: u.Total.Total, Charges: []charge{a.on("Codex", model, v)}})
}

// codexReviews counts what Codex's automatic review of permissions took: threads of its own, of which the
// app-server says nothing, so they're read from the files Codex keeps (only numbers and ids). Afterwards nothing
// more is written there. since: the turn's beginning.
func codexReviews(a allocation, thread string, since time.Time) {
	a.Purpose = "gate"
	for day := since.Local().AddDate(0, 0, -1); !day.After(time.Now()); day = day.AddDate(0, 0, 1) {
		files, _ := filepath.Glob(filepath.Join(codexHome(), "sessions", day.Format("2006/01/02"), "rollout-*.jsonl"))
		for _, path := range files {
			if st, err := os.Stat(path); err == nil && !st.ModTime().Before(since) {
				a.codexReview(path, thread, since)
			}
		}
	}
}

func (a allocation) codexReview(path, thread string, since time.Time) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	id, model := "", "codex-auto-review"
	for r := bufio.NewReader(f); ; {
		line, err := r.ReadBytes('\n')
		if err != nil { // the end, or a line not written to its end
			return
		}
		if id != "" && !bytes.Contains(line, []byte(`"token_count"`)) && !bytes.Contains(line, []byte(`"turn_context"`)) {
			continue
		}
		var d struct {
			At      time.Time `json:"timestamp"`
			Type    string
			Payload struct {
				Type, ID, Model string
				Parent          string `json:"parent_thread_id"`
				Source          any    `json:"thread_source"`
				Info            *struct {
					Total struct {
						Total int64 `json:"total_tokens"`
					} `json:"total_token_usage"`
					Last json.RawMessage `json:"last_token_usage"`
				}
			}
		}
		if json.Unmarshal(line, &d) != nil {
			continue
		}
		p := d.Payload
		switch {
		case id == "":
			if d.Type != "session_meta" || p.Parent != thread || p.Source != "guardian_review" || p.ID == "" {
				return
			}
			id = p.ID
		case d.Type == "turn_context" && p.Model != "":
			model = p.Model
		case p.Type == "token_count" && p.Info != nil && !d.At.Before(since):
			v := counters(p.Info.Last, "input_tokens", "input", "cached_input_tokens", "read", "cache_write_input_tokens", "write", "output_tokens", "output", "reasoning_output_tokens", "reason", "total_tokens", "total")
			if len(v) > 0 { // the same total again is dropped by the watermark
				meter.record(observation{Thread: usageID(id), High: p.Info.Total.Total, Charges: []charge{a.on("Codex", model, v)}})
			}
		}
	}
}

func (c *Chat) ocCharge(d *ocData, raw []byte, ended bool) bool {
	if d.MsgID == "" {
		return true
	}
	key := usageID("oc", d.SessionID, d.MsgID)
	if !ended {
		if d.Model.ID != "" {
			if c.ocModels == nil {
				c.ocModels = map[string]string{}
			}
			prefix := ocPrefix
			if d.Model.Provider == "opencode-go" {
				prefix = goPrefix
			}
			c.ocModels[key] = prefix + d.Model.ID
		}
		return true
	}
	model := cmp.Or(c.ocModels[key], c.meta.Model)
	delete(c.ocModels, key)
	var data struct{ Tokens json.RawMessage }
	json.Unmarshal(raw, &data)
	v := counters(data.Tokens, "input", "input", "output", "output", "reasoning", "reason", "total", "total")
	var t struct{ Cache json.RawMessage }
	json.Unmarshal(data.Tokens, &t)
	for k, x := range counters(t.Cache, "read", "read", "write", "write") {
		v[k] = x
	}
	v.include("input", "read", "write")
	v.include("output", "reason")
	v.sum("input", "output")
	for k, x := range counters(raw, "cost", "usd") {
		v[k] = x
	}
	return meter.record(observation{ID: key, Charges: []charge{c.allocation().openCode(model, v)}})
}

// ACP sends cumulative turnUsage, then the same counters on the last prompt.
// Persist increments so an interrupted turn keeps what it already reported.
func (c *Chat) agCharge(raw json.RawMessage) {
	if c.ag.turn == 0 || len(raw) == 0 {
		return
	}
	v := counters(raw, "inputTokens", "input", "outputTokens", "output", "cachedReadTokens", "read", "cachedWriteTokens", "write", "thoughtTokens", "reason", "totalTokens", "total")
	if len(v) == 0 {
		return
	}
	v.include("input", "read", "write")
	v.sum("input", "output")
	if c.agLast == nil {
		c.agLast = amounts{}
	}
	delta := amounts{}
	changed := false
	for k, x := range v {
		prev, ok := c.agLast[k]
		if x < prev {
			continue
		}
		delta[k] = x - prev
		changed = changed || !ok || x > prev
		c.agLast[k] = x
	}
	if changed {
		recordCharge("", c.allocation().gravity(c.meta.Model, delta))
	}
}

func recordLimits(pool, plan string, windows []codexWindow) {
	var rows []quota
	for _, w := range windows {
		name := pool
		if pool == "Antigravity" {
			name += " · " + w.Group
			w.Group = ""
		}
		rows = append(rows, quota{Pool: name, Plan: plan, At: time.Now().Unix(), codexWindow: w})
	}
	if len(rows) > 0 {
		was := string(mustJSON(meter.views()))
		meter.record(observation{Limits: rows})
		if string(mustJSON(meter.views())) != was {
			go listChanged()
		}
	}
}

func claudeLimitsSeen(raw []byte) {
	var data struct {
		UnifiedWindows map[string]struct {
			Utilization *float64
			ResetsAt    int64
		}
	}
	json.Unmarshal(raw, &data)
	var windows []codexWindow
	for key, w := range data.UnifiedWindows {
		if w.Utilization == nil {
			continue
		}
		mins, group := 10080, ""
		switch key {
		case "five_hour":
			mins = 300
		case "seven_day":
		default:
			if !strings.HasPrefix(key, "seven_day_") {
				continue
			}
			group = strings.TrimPrefix(key, "seven_day_")
		}
		windows = append(windows, codexWindow{Used: *w.Utilization, Minutes: mins, Resets: w.ResetsAt, Group: group})
	}
	plan := ""
	for _, agent := range currentAgents() {
		if agent.ID == agentClaude {
			plan = agent.Plan
		}
	}
	recordLimits("Claude", plan, windows)
}

func (r cxBucket) observed(group string) []codexWindow {
	v := amounts{}
	number := func(k, s string) {
		if x, e := strconv.ParseFloat(s, 64); e == nil && !math.IsInf(x, 0) && !math.IsNaN(x) {
			v[k] = x
		}
	}
	flag := func(k string, b *bool) {
		if b != nil {
			v[k] = 0
			if *b {
				v[k] = 1
			}
		}
	}
	flag("reached", r.Reached)
	if c := r.Credits; c != nil {
		flag("unlimited", c.Unlimited)
		flag("hasCredits", c.HasCredits)
		if c.Balance != nil {
			number("balance", *c.Balance)
		}
	}
	if l := r.Individual; l != nil && (l.Unit == "credit" || l.Unit == "usd" || l.Unit == "") {
		unit := cmp.Or(l.Unit, "credit")
		number(unit+"Used", l.Used)
		if l.Limit == "unlimited" {
			v["noCap"] = 1
		} else {
			number(unit+"Limit", l.Limit)
			if l.RemainingPercent != nil {
				v["remainingPercent"] = *l.RemainingPercent
			}
		}
		if l.ResetsAt > 0 {
			v["resets"] = float64(l.ResetsAt)
		}
	}
	recordAccount("Codex", group, v)
	var windows []codexWindow
	for _, w := range []*cxWindow{r.Primary, r.Secondary} {
		if w == nil || w.Used == nil {
			continue
		}
		window := codexWindow{Used: *w.Used / 100, Group: group}
		if w.Minutes != nil {
			window.Minutes = *w.Minutes
		}
		if w.Resets != nil {
			window.Resets = *w.Resets
		}
		windows = append(windows, window)
	}
	plan := ""
	if r.Plan != nil {
		plan = *r.Plan
	}
	recordLimits("Codex", plan, windows)
	return windows
}

// One-shot commands also do work, even though no turn appears in a chat.
func (a allocation) haikuResult(out string) string {
	var d struct{ Result string }
	if json.Unmarshal([]byte(out), &d) != nil {
		return out
	}
	a.Model = "haiku"
	// A call of its own: what it calls the session's total is this call's, by model and with the price.
	var all map[string]json.RawMessage
	json.Unmarshal([]byte(out), &all)
	if all["model_usage_since_last_result"] == nil && len(all["modelUsage"]) > 2 {
		all["model_usage_since_last_result"] = all["modelUsage"]
		claudeCharge(a, mustJSON(all))
	} else {
		claudeCharge(a, []byte(out))
	}
	return d.Result
}

func (a allocation) codexResult(model, out string) string {
	var answer string
	for _, line := range strings.Split(out, "\n") {
		var d struct {
			Type  string
			Item  struct{ Type, Text string }
			Usage json.RawMessage
		}
		if json.Unmarshal([]byte(line), &d) != nil {
			continue
		}
		if d.Type == "item.completed" && d.Item.Type == "agent_message" {
			answer = d.Item.Text
		}
		if d.Type == "turn.completed" {
			v := counters(d.Usage, "input_tokens", "input", "cached_input_tokens", "read", "cache_write_input_tokens", "write", "output_tokens", "output", "reasoning_output_tokens", "reason")
			v.sum("input", "output")
			recordCharge("", a.on("Codex", strings.TrimPrefix(model, cxPrefix), v))
		}
	}
	return answer
}

func (a allocation) agResult(model string, out []byte) string {
	var d struct {
		Response string
		Usage    json.RawMessage
	}
	if json.Unmarshal(out, &d) != nil {
		return string(out)
	}
	v := counters(d.Usage, "input_tokens", "input", "output_tokens", "output", "cache_read_tokens", "read", "cache_write_tokens", "write", "thinking_tokens", "reason", "total_tokens", "total")
	if total, ok := v["total"]; ok && total >= v["output"] {
		v["input"] = total - v["output"]
	}
	recordCharge("", a.gravity(model, v))
	return d.Response
}

func (a allocation) routerResult(model string, raw []byte) {
	var r struct {
		Model string
		Usage json.RawMessage
	}
	json.Unmarshal(raw, &r)
	var u struct {
		Input  json.RawMessage `json:"prompt_tokens_details"`
		Output json.RawMessage `json:"completion_tokens_details"`
	}
	json.Unmarshal(r.Usage, &u)
	v := counters(r.Usage, "prompt_tokens", "input", "completion_tokens", "output", "total_tokens", "total", "cost", "usd")
	for k, n := range counters(u.Input, "cached_tokens", "read", "cache_write_tokens", "write") {
		v[k] = n
	}
	for k, n := range counters(u.Output, "reasoning_tokens", "reason") {
		v[k] = n
	}
	v.sum("input", "output")
	recordCharge("", a.openCode(ocPrefix+cmp.Or(r.Model, model), v))
}
