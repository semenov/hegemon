package main

import (
	"strings"
	"testing"
	"time"
)

// The same with the other three agents, each on the stand-in for its model: news is its own turn from the first state to the last, and the
// user's message in the middle of one makes it theirs. Codex and OpenCode want TOWER_CODEX=1, TOWER_OPENROUTER_TASKS=1.
func TestOwnTurnAntigravity(t *testing.T) {
	c, _, _ := agRig(t)
	ownTurns(t, c)
}

func TestOwnTurnCodex(t *testing.T) {
	c, _, _, _ := codexRig(t, "8787")
	c.meta.Engine, c.meta.Model = engineCodex, "cx:gpt-5.6-sol"
	ownTurns(t, c)
}

func TestOwnTurnOpenCode(t *testing.T) {
	c, _, _ := openrouterRig(t, "8788")
	ownTurns(t, c)
}

func ownTurns(t *testing.T, c *Chat) {
	r := &newsRig{autoRig: &autoRig{t: t, c: c}}
	send := func(in messageIn) {
		t.Helper()
		if st, resp := c.send(in); st != 200 {
			t.Fatal(st, resp)
		}
	}
	over := func() {
		t.Helper()
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			c.mu.Lock()
			done := c.state.Status == "idle" && len(c.queued) == 0
			c.mu.Unlock()
			if done {
				return
			}
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		t.Fatalf("it doesn't end: %s %v\n%s", c.state.Status, c.queued, ownItems(c))
	}
	news := func(id, steps string) messageIn {
		return messageIn{Text: "**A** <<<" + steps + ">>>", ClientID: replyItem + id, From: "Done in two", byAgent: true}
	}
	for _, words := range []string{"SILENT", "Something came of it."} {
		from := r.seq()
		send(news(words[:3], `[{"cmd":"echo ok"},{"say":"`+words+`"}]`))
		over()
		if got := r.states(from); got != "own idle " {
			t.Errorf("%s: %q", words, got)
		}
	}
	from := r.seq()
	send(news("long", `[{"sleep":2},{"say":"SILENT"}]`))
	waitFor(t, "its turn", r.own)
	send(messageIn{Text: `and now? <<<[{"say":"All well."}]>>>`, ClientID: "me"})
	over()
	if got := r.states(from); !strings.HasPrefix(got, "own user ") || strings.Count(got, "own") > 1 || !strings.HasSuffix(got, "idle ") {
		t.Errorf("the user wrote: %q", got)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if last := c.items[len(c.items)-1]; !strings.Contains(ownItems(c), "All well.") || last.Kind != "turn" {
		t.Errorf("no answer to the user:\n%s", ownItems(c))
	}
}

func ownItems(c *Chat) (out string) {
	for _, it := range c.items {
		out += it.Kind + " " + it.State + " " + it.Text + "\n"
	}
	return out
}
