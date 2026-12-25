package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// What an agent gets of a conversation it wasn't in: Claude Code, OpenCode, Codex and Antigravity each keep
// their own history, so after a switch (switching.go), or when an agent has lost its session, the
// conversation goes with the next message, as a block before the user's text (Claude's echo is matched by
// the last text block, so that stays the user's).
//
// Nobody is asked to sum it up: the agent that was there is often the one whose limit has just run out, and
// it would cost a turn and a wait. So it's put together here (Dec 24, hgm-g4z6fd): the last compact's
// summary, what was said before the latest part in short, the user's words first, the latest part whole, and
// the path of a file with all of it. Until then it was the latest 48,000 bytes and nothing else: in a long
// chat the summary and what had been agreed on were gone.

// In bytes, about 32k tokens in all: every model here has room for that beside its own work.
const (
	handoffLatest  = 80000 // the latest messages, whole
	handoffSummary = 24000
	handoffUser    = 16000 // from before them: what the user said, each message shortened
	handoffAnswers = 8000  // and how the answers ended
	handoffResults = 12    // the latest steps, with the end of what came of them
)

// saidPart is a piece of the conversation, as it's told to another agent.
type saidPart struct {
	who   string // user | answer | step
	text  string
	short string // for the earlier part; "" isn't told there
}

// conversation is what was said since the last fresh start, or after the item named; skip: messages that
// will be sent again. "" when there's nothing. Caller holds c.mu.
func (c *Chat) conversation(after string, skip ...string) string {
	is := func(it *Item) bool { return it.Kind == "fresh" || after != "" && it.ID == after }
	items, start := c.itemsFrom(is), 0
	for i, it := range items {
		if is(it) {
			start = i + 1
		}
	}
	all := items[start:]
	summary, from := "", 0
	for i, it := range all {
		// Codex's and Antigravity's may come without one: then what was before goes over itself.
		if it.Kind == "compact" && it.Summary != "" {
			summary, from = strings.TrimSpace(it.Summary), i+1
		}
	}
	parts := c.saidParts(all[from:], skip, true)
	if len(parts) == 0 && summary == "" {
		return ""
	}
	// The latest part, whole messages, within the limit.
	n, cut := 0, len(parts)
	for cut > 0 && n+len(parts[cut-1].text) < handoffLatest {
		cut--
		n += len(parts[cut].text) + 2
	}
	if cut == len(parts) && cut > 0 { // one message longer than the limit
		cut--
		parts[cut].text = clipMiddle(parts[cut].text, handoffLatest)
	}
	var b strings.Builder
	if summary != "" {
		fmt.Fprintf(&b, "Summary of the earlier part:\n%s\n\n", clipMiddle(summary, handoffSummary))
	}
	if cut > 0 {
		if before := inShort(parts[:cut]); before != "" {
			fmt.Fprintf(&b, "Before the latest messages, in short:\n\n%s\n\nThe latest messages, whole:\n\n", before)
		} else {
			b.WriteString("(Earlier messages left out.)\n\n")
		}
	}
	for i, p := range parts[cut:] {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(p.text)
	}
	if cut > 0 || summary != "" { // there's more than what's here
		if path := c.keepConversation(c.itemsFrom(isFresh), skip); path != "" {
			fmt.Fprintf(&b, "\n\n(The whole conversation, with what the commands gave, is in %s. It may be long: search it for what you need when something said earlier matters and isn't above.)", path)
		}
	}
	return strings.TrimSpace(b.String())
}

// inShort is the earlier part: the user's words, the newest of them if there's no room for all, and how the
// answers ended.
func inShort(parts []saidPart) string {
	room := map[string]int{"user": handoffUser, "answer": handoffAnswers}
	keep, left := make([]bool, len(parts)), false
	for i := len(parts) - 1; i >= 0; i-- {
		p := parts[i]
		if p.short == "" {
			continue
		}
		if room[p.who] -= len(p.short) + 2; room[p.who] < 0 {
			room[p.who], left = 0, true
			continue
		}
		keep[i] = true
	}
	var out []string
	if left {
		out = append(out, "(Some messages left out.)")
	}
	for i, p := range parts {
		if keep[i] {
			out = append(out, p.short)
		}
	}
	return strings.Join(out, "\n\n")
}

// saidParts puts the items into words; results: with what came of the latest steps. Caller holds c.mu.
func (c *Chat) saidParts(items []*Item, skip []string, results bool) []saidPart {
	steps, list := 0, -1
	for i, it := range items {
		if it.Kind == "tool" && it.Parent == "" {
			steps++
			if it.Tool == "TodoWrite" {
				list = i
			}
		}
	}
	var parts []saidPart
	add := func(who, text, short string) {
		if text = strings.TrimSpace(text); text != "" {
			parts = append(parts, saidPart{who, text, short})
		}
	}
	step := 0
	for i, it := range items {
		if it.Parent != "" || slices.Contains(skip, it.ID) {
			continue
		}
		switch it.Kind {
		case "user":
			if it.From == fromRestart || it.From == fromSwitch {
				continue // the app's own "Go on."
			}
			who := "User: "
			if it.From == "Tasks" {
				who = "App: "
			} else if it.From != "" {
				who = "User (" + it.From + "): "
			}
			text := strings.TrimSpace(it.Text)
			more := c.attachedTo(it)
			if text == "" && more == "" {
				continue
			}
			add("user", who+text+more, who+clipMiddle(text, 700)+more)
		case "text":
			text := strings.TrimSpace(it.Text)
			if text == "" {
				continue
			}
			short := ""
			if lastWords(items[i+1:]) { // not what was said on the way
				short = "Assistant: " + clipMiddle(text, 500)
			}
			add("answer", "Assistant: "+text, short)
		case "ask":
			s := askedWords(it)
			add("user", s, clipMiddle(s, 700))
		case "tool":
			step++
			if it.Tool == "TodoWrite" {
				if i == list {
					add("step", todoWords(it.Input), "")
				}
				continue
			}
			s := "[" + it.Tool + toolGist(it.Input) + "]" + howEnded(it)
			most := 0
			switch {
			case !results:
				most = 4000
			case it.Tool == "Agent" || it.Tool == "Task": // what it found is only there
				most = 3000
			case steps-step < handoffResults:
				most = 1000
			}
			if r := strings.TrimSpace(plainOutput(it.Result)); r != "" && most > 0 {
				s += "\n" + indent(tailOf(r, most))
			}
			add("step", s, "")
		case "compact":
			if !results && it.Summary != "" {
				add("answer", "(The conversation was compacted here. The summary:)\n"+it.Summary, "")
			}
		case "notice":
			if it.Text == "Interrupted" || it.Text == "Stopped" {
				add("step", "[The answer was stopped here]", "")
			}
		case "task":
			if t := it.Todo; t != nil {
				add("step", fmt.Sprintf("[A task of the project: %s %q]", t.Key, clip(oneLine(t.name()), 100)), "")
			}
		case "turn":
			if it.Error != "" {
				add("step", "[The answer broke off here: "+clip(oneLine(it.Error), 200)+"]", "")
			}
		}
	}
	return parts
}

// lastWords: nothing more was said before the next message or the turn's end.
func lastWords(rest []*Item) bool {
	for _, it := range rest {
		switch it.Kind {
		case "text":
			if it.Parent == "" {
				return false
			}
		case "user", "turn", "fresh":
			return true
		}
	}
	return true
}

// attachedTo names what came with a message, with paths an agent can open. Caller holds c.mu.
func (c *Chat) attachedTo(it *Item) string {
	var out []string
	for n := range it.Images {
		if p := pictureFile(c.meta.ID, it.ID, n); p != "" {
			out = append(out, "[attached picture: "+p+"]")
		}
	}
	for _, f := range it.Files {
		p := filepath.Join(filesDir(c.meta.ID), safeName(it.ID), f.Name)
		if c.isRoom() && !isFile(p) { // attached to the task, not to the message
			p = filepath.Join(filesDir(c.meta.Of), safeName("u-"+c.meta.Task), f.Name)
		}
		out = append(out, "[attached file: "+p+"]")
	}
	if len(it.Secrets) > 0 {
		out = append(out, "[a secret was attached; `hegemon secret list` shows the names of those there are]")
	}
	if len(out) == 0 {
		return ""
	}
	return "\n" + strings.Join(out, "\n")
}

// pictureFile is a message's picture under a name with its kind, which the agents' tools go by; it's kept
// without one. In the chat's files, as they may read there.
func pictureFile(chat, item string, n int) string {
	src := imagePath(chat, item, n)
	f, err := os.Open(src)
	if err != nil {
		return ""
	}
	head := make([]byte, 512)
	k, _ := f.Read(head)
	f.Close()
	ext := map[string]string{"image/png": ".png", "image/gif": ".gif", "image/webp": ".webp"}[http.DetectContentType(head[:k])]
	if ext == "" {
		ext = ".jpg"
	}
	dst := filepath.Join(filesDir(chat), "pictures", filepath.Base(src)+ext)
	if isFile(dst) {
		return dst
	}
	os.MkdirAll(filepath.Dir(dst), 0o700)
	if os.Link(src, dst) != nil {
		data, err := os.ReadFile(src)
		if err != nil || os.WriteFile(dst, data, 0o600) != nil {
			return ""
		}
	}
	return dst
}

// askedWords is a card: a question with the user's choice, a plan, or a step they didn't allow.
func askedWords(it *Item) string {
	var in struct {
		Plan      string `json:"plan"`
		Questions []struct {
			Question string `json:"question"`
			Options  []struct {
				Label string `json:"label"`
			} `json:"options"`
		} `json:"questions"`
	}
	json.Unmarshal(it.Input, &in)
	answer := strings.TrimSpace(it.Answer)
	switch {
	case len(in.Questions) > 0:
		var qs []string
		for _, q := range in.Questions {
			var opts []string
			for _, o := range q.Options {
				opts = append(opts, o.Label)
			}
			s := q.Question
			if len(opts) > 0 {
				s += " (" + strings.Join(opts, " / ") + ")"
			}
			qs = append(qs, s)
		}
		s := "Assistant asked: " + strings.Join(qs, "; ") + "\n"
		switch {
		case it.State == "answered" && answer != "":
			return s + "User chose: " + answer
		case it.State == "denied" && answer != "":
			return s + "User answered in words: " + answer
		}
		return s + "(No answer.)"
	case in.Plan != "":
		s := "Assistant's plan:\n" + in.Plan + "\n"
		switch it.State {
		case "allowed", "answered":
			return s + "User agreed to it."
		case "denied":
			return s + strings.TrimSpace("User didn't agree to it. "+answer)
		}
		return s + "(No answer.)"
	case it.State == "denied":
		return strings.TrimSpace("User didn't allow " + it.Tool + toolGist(it.Input) + ". " + answer)
	}
	return ""
}

// howEnded: only what isn't an ordinary end.
func howEnded(it *Item) string {
	switch it.State {
	case "interrupted":
		return " (cut off)"
	case "error":
		return " (failed)"
	case "denied":
		return " (not allowed)"
	}
	if it.Bg != nil && it.Bg.Status != "" && it.Bg.Status != "completed" {
		return " (in the background: " + it.Bg.Status + ")"
	}
	return ""
}

func todoWords(input json.RawMessage) string {
	var in struct {
		Todos []struct {
			Content string `json:"content"`
			Status  string `json:"status"`
		} `json:"todos"`
	}
	if json.Unmarshal(input, &in) != nil || len(in.Todos) == 0 {
		return ""
	}
	s := "[The list of steps, as it stood:"
	for _, t := range in.Todos {
		s += "\n- " + t.Content + " (" + strings.ReplaceAll(t.Status, "_", " ") + ")"
	}
	return s + "]"
}

func indent(s string) string { return "  " + strings.ReplaceAll(s, "\n", "\n  ") }

// tailOf is the end of what a command gave: how it went is said there.
func tailOf(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return "…" + string(r[len(r)-n:])
}

// clipMiddle keeps the beginning and the end within n bytes: a long message has its request at either.
func clipMiddle(s string, n int) string {
	if len(s) <= n {
		return s
	}
	head, tail := strings.ToValidUTF8(s[:n/3], ""), strings.ToValidUTF8(s[len(s)-n*2/3:], "")
	return head + "\n[…]\n" + tail
}

// keepConversation writes all of the conversation for the next agent to look into: what was before a
// compact too, but not before a fresh start, which was asked for to leave that behind. Where the chat's
// files are, as every agent may read there. Caller holds c.mu.
func (c *Chat) keepConversation(items []*Item, skip []string) string {
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].Kind == "fresh" {
			items = items[i+1:]
			break
		}
	}
	var b strings.Builder
	for _, p := range c.saidParts(items, skip, false) {
		b.WriteString(p.text + "\n\n")
	}
	path := filepath.Join(filesDir(c.meta.ID), "conversation.md")
	os.MkdirAll(filepath.Dir(path), 0o700)
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		log.Printf("chat %s: the conversation for the next agent: %v", c.meta.ID[:8], err)
		return ""
	}
	return path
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

// handoffNote is the block that goes before the first message to an agent new to the conversation.
func handoffNote(from, conversation string) string {
	return fmt.Sprintf(`<conversation-so-far>
This chat started with another AI model (%s), working in this same folder; you're taking over from here. Its conversation with the user so far is below, for context: what was asked, decided and done (any files it changed are on disk as it left them). What the user said and agreed to there holds for you too. Don't repeat its work; continue from where it stopped.

%s
</conversation-so-far>`, from, conversation)
}

// backNote is for one that was in it before and comes back into its own session.
func backNote(from, conversation string) string {
	return fmt.Sprintf(`<conversation-so-far>
The user switched this chat to another AI model (%s) after your last answer here, and now back to you. What was said and done meanwhile, in this same folder, is below (any files changed are on disk as they were left: look at them again before you rely on what you remember). What the user said and agreed to there holds for you too. Don't repeat that work; continue from where it stopped.

%s
</conversation-so-far>`, from, conversation)
}

// sessionLost: the agent doesn't have the chat's session any more. A new one gets the conversation, all of
// it, whatever was waiting to be told to the old. Caller holds c.mu.
func (c *Chat) sessionLost(agent string) {
	c.meta.Session, c.meta.Started, c.meta.Handoff = "", false, ""
	c.meta.AfterCompact, c.meta.NextCompact = "", 0
	if conv := c.conversation(""); conv != "" {
		c.meta.Handoff = handoffNote("an earlier "+agent+" session", conv)
	}
}
