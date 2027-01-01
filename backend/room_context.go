package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// What a task's session carries along, and so pays for again with every request (hgm-4x59s7, Dec 31):
//
//   - Claude Code compacts a task's conversation from taskCompactAt on, not where the model's window ends (claudeSettings).
//   - The account's skills and connectors from claude.ai stay out of it.
//   - The rules of tasks, some 4 thousand tokens, are given once. As long as the session has them, a line stands for them
//     (withRules); after a compact, in a new session or with another agent they come whole again.
//   - A compact comes in the middle of the work, when no message of ours does. OpenCode and Antigravity get the task and its
//     rules again by ocRemind and agRemind; Claude by a hook it calls after each compact (`lunokod guard --rules`).

// taskCompactAt: a week of tasks counted, from 250 thousand saves 7.4% of all the tokens with 189 compacts, from 200 thousand
// 8.0% with 380. LUNOKOD_TASK_COMPACT_AT is for a scratch server; under 67 thousand Claude Code doesn't go.
var taskCompactAt = func() int {
	if n, err := strconv.Atoi(os.Getenv("LUNOKOD_TASK_COMPACT_AT")); err == nil {
		return n
	}
	return 250_000
}()

// claudeSpare is how long before the end of the window it's given Claude Code compacts (2.1.354, measured: a window of 100
// thousand is compacted at 67).
const claudeSpare = 33_000

const (
	reminderParts = 5    // so many hooks, each asks for its part
	reminderPart  = 9000 // Claude Code takes 10,000 characters of a hook's words; of more it shows the beginning alone
)

// roomSettings is what a task's Claude gets besides. By the settings and not by --autocompact: a Claude too old for a key
// passes over it, an unknown flag stops it.
func roomSettings(s map[string]any) {
	s["autoCompactWindow"] = max(100_000, taskCompactAt+claudeSpare)
	s["syncClaudeAiSkills"] = false
	s["disableClaudeAiConnectors"] = true
}

// ---- after a compact ----

// remindHooks are for the settings' SessionStart.
func remindHooks(command func(args string) map[string]any) []any {
	var hooks []any
	for n := range reminderParts {
		hooks = append(hooks, command(fmt.Sprintf("guard --rules %d", n+1)))
	}
	return []any{map[string]any{"matcher": "compact", "hooks": hooks}}
}

// guardRules prints a part of the reminder for the hook; nothing without a server.
func guardRules(part string) {
	if chat := os.Getenv("LUNOKOD_CHAT"); chat != "" {
		if a, err := askLocal(localRequest{Cmd: "rules", Chat: chat, Key: part}); err == nil && a.Error == "" && a.Out != "" {
			fmt.Println(a.Out)
		}
	}
}

// reminderPartOf is that part of what a task's Claude is told after a compact; "" if there's no such. No lock held.
func (c *Chat) reminderPartOf(part string) string {
	n, _ := strconv.Atoi(part)
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	c.mu.Unlock()
	parts := reminderSplit(of.taskReminder(task))
	if n < 1 || n > len(parts) {
		return ""
	}
	if n == 1 {
		log.Printf("chat %s: compacted: the task and its rules again, %d parts", c.meta.ID[:8], len(parts))
	}
	return fmt.Sprintf("From Lunokod, the app this task is done in, part %d of %d (they may come out of order):\n\n%s", n, len(parts), parts[n-1])
}

// reminderSplit cuts it between lines where it can. What's too long for all the parts loses its middle: that's the task's
// text, the rules stand at the end.
func reminderSplit(s string) (parts []string) {
	const cut = "\n[… more is left out here: lunokod task show has the task's text whole …]\n"
	room := reminderPart - 200 // for the line above it
	if r := []rune(s); len(r) > room*(reminderParts-1) {
		most := room*(reminderParts-1) - utf8.RuneCountInString(cut)
		s = string(r[:most/4]) + cut + string(r[len(r)-most*3/4:])
	}
	for r := []rune(s); len(r) > 0; {
		n := min(len(r), room)
		if n < len(r) {
			if i := strings.LastIndex(string(r[:n]), "\n"); i > 0 {
				if at := utf8.RuneCountInString(string(r[:n])[:i]) + 1; at > n*3/4 {
					n = at
				}
			}
		}
		parts = append(parts, strings.TrimSpace(string(r[:n])))
		r = r[n:]
	}
	return parts
}

// ---- the rules once ----

const sameRules = "The rules for this work are the ones this session was given before, word for word, and all of them hold. As they say, the task ends with exactly one of `lunokod task done` and `lunokod task blocked`, with the report on standard input (<<'EOF'), and then your turn ends."

// withRules puts a line in place of the rules in the message's note, if the session has the very same. The session is open by
// now: one just begun has none. Caller holds c.mu.
func (c *Chat) withRules(in *messageIn) {
	if in.rules != "" && c.hasRules(in.rules) {
		in.note = strings.Replace(in.note, in.rules, sameRules, 1)
		in.rules = ""
	}
}

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}

// gaveRules: the agent has taken the message. Caller holds c.mu.
func (c *Chat) gaveRules(in messageIn, itemID string) {
	switch {
	case in.rules != "":
		c.meta.RulesTold, c.meta.RulesIn = hashOf(in.rules), itemID
	case itemID == c.meta.RulesIn: // sent again after a restart, without its note
		c.meta.RulesTold, c.meta.RulesIn = "", ""
	}
}

// hasRules: they were given in this conversation, and the agent has done something since. Else, cut off at once, it may not
// have kept the message. Caller holds c.mu.
func (c *Chat) hasRules(rules string) bool {
	if c.meta.RulesTold != hashOf(rules) {
		return false
	}
	for it := range c.backward() {
		if it.ID == c.meta.RulesIn {
			return false
		}
		if it.Kind == "tool" || it.Kind == "text" {
			break
		}
	}
	it := c.find(c.meta.RulesIn)
	return it != nil && it.State == "sent"
}

// forgets: what the conversation was told may be gone from it (a compact, a new session, another agent). Caller holds c.mu.
func (c *Chat) forgets() {
	c.meta.TasksTold, c.meta.RulesTold, c.meta.RulesIn = "", "", ""
}
