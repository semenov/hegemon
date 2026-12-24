package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Switching a chat between engines (the user asked, Dec 11): Claude Code, opencode, Codex and
// Antigravity each keep their own history, so the new engine starts a session of its own in the same folder, and the
// conversation so far goes to it with the next message, as a block before the user's text
// (Claude's echo is matched by the last text block, so that stays the user's). The chat on the
// phone goes on as one: the switch is a notice in it.

// handoffLimit is how much of the conversation goes over, from the end: ~12k tokens.
const handoffLimit = 48000

// handoffText is the conversation since the last fresh start, from the last compact's summary
// if there is one: the user's messages, the answers, and a line per tool step.
func (c *Chat) handoffText() string {
	start := 0
	summary := ""
	for i, it := range c.items {
		switch it.Kind {
		case "fresh":
			start, summary = i+1, ""
		case "compact":
			// Codex's may come without one (OpenAI encrypts it): then what was before goes over itself.
			if it.Summary != "" {
				start, summary = i+1, it.Summary
			}
		}
	}
	var parts []string
	for _, it := range c.items[start:] {
		switch {
		case it.Kind == "user" && strings.TrimSpace(it.Text) != "":
			parts = append(parts, "User: "+strings.TrimSpace(it.Text))
		case it.Kind == "text" && strings.TrimSpace(it.Text) != "":
			parts = append(parts, "Assistant: "+strings.TrimSpace(it.Text))
		case it.Kind == "tool" && it.Parent == "":
			parts = append(parts, "["+it.Tool+toolGist(it.Input)+"]")
		}
	}
	// The latest part, whole messages, within the limit.
	n, from := 0, len(parts)
	for from > 0 && n+len(parts[from-1]) < handoffLimit {
		from--
		n += len(parts[from]) + 2
	}
	if from == len(parts) && from > 0 { // one message longer than the limit: its end
		from--
		p := []rune(parts[from])
		parts[from] = "…" + string(p[len(p)-handoffLimit/2:])
	}
	var b strings.Builder
	if summary != "" && from == 0 {
		fmt.Fprintf(&b, "Summary of the earlier part:\n%s\n\n", strings.TrimSpace(summary))
	}
	if from > 0 {
		b.WriteString("(Earlier messages left out.)\n\n")
	}
	b.WriteString(strings.Join(parts[from:], "\n\n"))
	return b.String()
}

// toolGist is a tool step's main argument, for a line in the handoff: the command, the file.
func toolGist(input json.RawMessage) string {
	var in map[string]any
	if json.Unmarshal(input, &in) != nil {
		return ""
	}
	for _, k := range []string{"command", "file_path", "pattern", "url", "query", "description"} {
		if s, ok := in[k].(string); ok && s != "" {
			return ": " + clip(oneLine(s), 200)
		}
	}
	return ""
}

// handoffNote is the block that goes before the first message to the new engine.
func handoffNote(from, conversation string) string {
	return fmt.Sprintf(`<conversation-so-far>
This chat started with another AI model (%s), working in this same folder; you're taking over from here. Its conversation with the user so far is below, for context: what was asked, decided and done (any files it changed are on disk as it left them). Don't repeat its work; continue from where it stopped.

%s
</conversation-so-far>`, from, conversation)
}

// switchEngine moves the chat to model's engine: a new session there, and the
// conversation goes over with the next message. Called with the lock held.
func (c *Chat) switchEngine(model, label string) (int, any) {
	if c.busy() {
		return 409, errBody("It's working: stop it first, then switch")
	}
	if c.proc != nil {
		c.proc.stop()
		c.proc = nil // it is idle; its exit has nothing to finish
		c.endBackground()
	}
	from := modelLabel(c.meta.Model, c.meta.Engine)
	if conv := c.handoffText(); strings.TrimSpace(conv) != "" {
		c.meta.Handoff = handoffNote(from, conv)
	}
	c.letGo()
	c.dropReviews()
	where := "Claude Code"
	c.meta.Session = "" // ocSend, cxSend and agSend start one
	switch c.meta.Engine = engineOf(model); c.meta.Engine {
	case "opencode":
		where = "OpenCode"
	case engineCodex:
		where = "Codex"
	case engineAntigravity:
		where = "Antigravity"
	default:
		c.meta.Session = newUUID()
	}
	c.meta.Model, c.meta.ModelID = model, ""
	c.meta.Started = false
	c.meta.Told, c.meta.TasksTold = choices{}, ""
	c.meta.ContextTokens, c.meta.ContextWindow = 0, 0
	text := "Switched to " + label + " on " + where + ": a new session, it gets this conversation with your next message"
	if c.meta.Handoff == "" {
		text = "Switched to " + label + " on " + where
	}
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: text})
	c.emitMeta()
	c.scheduleSave()
	if !c.isRoom() {
		c.todosChanged() // those that go by the chat's model
	}
	listChanged()
	return 200, c.summary()
}

// modelLabel names a model as the menu does: "Sonnet 5.5", "DeepSeek Flash".
func modelLabel(model, engine string) string {
	for _, m := range slices.Concat(availableModels(), codexModels(), antigravityModels(), goPicked, ocModels) {
		if m.Value == model && m.Value != "default" {
			return m.Name
		}
	}
	if model == "" {
		if engine == "opencode" {
			return "a model on OpenCode"
		}
		if engine == engineCodex {
			return "Codex"
		}
		if engine == engineAntigravity {
			return "Antigravity"
		}
		return "Claude"
	}
	return strings.TrimPrefix(strings.TrimPrefix(ocModelID(model), cxPrefix), agPrefix)
}
