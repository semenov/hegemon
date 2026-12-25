package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// compactRig: a chat on a stand-in for Claude, long enough, whose answer ended a while ago.
func compactRig(t *testing.T) (c *Chat, sent func() string) {
	file := focusSetup(t)
	c = addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	userAt.Store(0)
	c.meta.ContextWindow = 1_000_000
	return c, func() string { data, _ := os.ReadFile(file); return string(data) }
}

// answered plays an answer of so many tokens to what was sent last, long ago.
func answered(c *Chat, text string, tokens int) {
	c.mu.Lock()
	p := c.proc
	c.markSent(len(c.queued))
	c.mu.Unlock()
	id := newUUID()
	c.handleLine(p, mustJSON(map[string]any{"type": "assistant", "message": map[string]any{"id": id, "usage": map[string]int{"input_tokens": tokens},
		"content": []map[string]any{{"type": "text", "text": text}}}}))
	c.handleLine(p, []byte(`{"type":"result","subtype":"success"}`))
	past(c)
}

func past(c *Chat) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.compactDue.IsZero() {
		c.compactDue = c.compactDue.Add(-5 * time.Minute)
	}
	c.lastUse = c.lastUse.Add(-5 * time.Minute)
}

func compactingNow(c *Chat) bool {
	c.compactIfDue()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.compacting != nil
}

func kindsOf(c *Chat) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var k []string
	for _, it := range c.items {
		k = append(k, it.Kind)
	}
	return strings.Join(k, " ")
}

const boundary = `{"type":"system","subtype":"compact_boundary","compact_metadata":{"pre_tokens":210000,"post_tokens":9000}}`

// locked: a failure inside lets go of the chat, or the cleanup would wait for it.
func locked(c *Chat, f func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f()
}

func TestCompactItself(t *testing.T) {
	c, sent := compactRig(t)
	say := func(text string) {
		t.Helper()
		if status, resp := c.send(messageIn{Text: text, ClientID: newUUID()}); status != 200 {
			t.Fatal(resp)
		}
	}
	say("Всегда начинай с приветствия")
	answered(c, "Ладно", 150_000)
	if compactingNow(c) {
		t.Fatal("not long yet")
	}
	say("Что с README?")
	answered(c, "Удалить его?\n\n- → Да\n- → Нет", 210_000)
	unread := c.meta.AnsweredAt
	locked(c, func() {
		c.lastUse = time.Now()
	})
	if compactingNow(c) {
		t.Fatal("the user has just been here")
	}
	past(c)
	if !compactingNow(c) {
		t.Fatal("long, and not compacted")
	}
	waitFor(t, "the command", func() bool { return strings.Contains(sent(), `"/compact The app`) })
	locked(c, func() {
		if !c.busy() || !c.state.Compacting || c.underWay().Turn {
			t.Fatalf("%+v %+v", c.state, c.underWay())
		}
	})
	p := c.proc
	c.handleLine(p, []byte(`{"type":"user","isReplay":true,"message":{"content":"/compact The app"}}`))

	// What comes meanwhile waits, in order.
	say("Нет")
	say("И ещё одно")
	if strings.Contains(sent(), "И ещё") {
		t.Fatal("sent into the compact")
	}
	locked(c, func() {
		if cut := c.underWay(); cut.Turn || len(cut.Queued) != 2 || c.stateCopy().Queued != 2 {
			t.Fatalf("a restart now: %+v", cut)
		}
	})
	c.handleLine(p, []byte(boundary))
	c.handleLine(p, []byte(`{"type":"result","subtype":"success","total_cost_usd":0.1}`))
	waitFor(t, "the held messages", func() bool { return strings.Contains(sent(), `"И ещё одно"`) })
	s := sent()
	if strings.Index(s, `"text":"Нет"`) > strings.Index(s, `"И ещё одно"`) {
		t.Fatal("out of order")
	}
	note := s[strings.Index(s, "/compact The app"):]
	if strings.Count(note, "compacted it by itself") != 1 || !strings.Contains(note, "Всегда начинай") || !strings.Contains(note, "→ Нет") || !strings.Contains(note, "conversation.md") {
		t.Fatal(note)
	}
	if k := kindsOf(c); k != "user text turn user text turn user user compact turn" {
		t.Fatal(k)
	}
	locked(c, func() {
		last := c.items[len(c.items)-1]
		if last.State != "quiet" || c.meta.AnsweredAt != unread || !c.items[8].Auto || snapshotFrom(c.items) != 0 || c.meta.NextCompact != -1 {
			t.Fatalf("%+v %+v", last, c.meta)
		}
	})

	// Still long after it: not again and again.
	answered(c, "Хорошо", 205_000)
	if compactingNow(c) {
		t.Fatal("again at once")
	}
	say("Дальше")
	answered(c, "Да", 290_000)
	if compactingNow(c) {
		t.Fatal("too soon")
	}
	say("Дальше")
	answered(c, "Да", 310_000)
	if !compactingNow(c) {
		t.Fatal("it has grown by half of the setting")
	}
}

func TestCompactNot(t *testing.T) {
	c, sent := compactRig(t)
	long := func() {
		t.Helper()
		if status, resp := c.send(messageIn{Text: "и", ClientID: newUUID()}); status != 200 {
			t.Fatal(resp)
		}
		answered(c, "да", 210_000)
	}
	no := func(why string) {
		t.Helper()
		if compactingNow(c) {
			t.Fatal(why)
		}
	}
	// A chat from before an update, that nobody writes in.
	c.meta.ContextTokens = 900_000
	no("an old chat")

	patch(t, `{"compact_at":0}`)
	long()
	no("never")
	patch(t, `{"compact_at":400000}`)
	long()
	no("from 400")
	c.meta.ContextWindow = 200_000 // less than the setting
	if from := c.compactFrom(); from != 140_000 {
		t.Fatal(from)
	}
	c.meta.ContextWindow = 1_000_000
	patch(t, `{"compact_at":200000}`)

	setLimits(json.RawMessage(`{"status":"rejected","resetsAt":99999999999}`))
	long()
	no("the limit is used up")
	limits = nil

	long()
	locked(c, func() {
		c.state.Background = []BgTask{{Task: "b", Start: time.Now().UnixMilli()}}
	})
	no("something runs in the background")
	locked(c, func() {
		c.compactDue = c.compactDue.Add(-compactBehind)
		c.items = append(c.items, &Item{ID: "ask-1", Kind: "ask", State: "pending", Review: &deniedReview{}})
	})
	no("a card waits")
	locked(c, func() {
		c.items[len(c.items)-1].State = "allowed"
	})
	if !compactingNow(c) {
		t.Fatal("a server left running holds it up for good")
	}

	// It fails: nothing is shown, a message that came is answered, and it isn't tried at once.
	c.send(messageIn{Text: "жду", ClientID: "w"})
	c.handleLine(c.proc, []byte(`{"type":"result","subtype":"error","is_error":true,"result":"You've hit your session limit"}`))
	waitFor(t, "the message after a failure", func() bool { return strings.Contains(sent(), `"жду"`) })
	locked(c, func() {
		for _, it := range c.items {
			if it.Error != "" {
				t.Fatalf("%+v", it)
			}
		}
		if c.meta.AfterCompact != "" || c.meta.NextCompact != 235_000 {
			t.Fatalf("%+v", c.meta)
		}
	})
	answered(c, "да", 211_000)
	no("just failed")
}

// Claude goes during the compact: what was held goes to a new one.
func TestCompactClaudeGone(t *testing.T) {
	c, sent := compactRig(t)
	c.send(messageIn{Text: "и", ClientID: "a"})
	answered(c, "да", 210_000)
	if !compactingNow(c) {
		t.Fatal("no compact")
	}
	c.send(messageIn{Text: "/compact", ClientID: "c"}) // it's being done
	c.send(messageIn{Text: "жду", ClientID: "b"})
	locked(c, func() {
	})
	p := c.proc
	p.stdin.Close()
	waitFor(t, "a new Claude with the message", func() bool { return strings.Contains(sent(), `"жду"`) })
	c.mu.Lock()
	defer c.mu.Unlock()
	if it := c.item("u-b"); it.State != "queued" || c.compacting != nil || strings.Contains(sent(), `"text":"/compact"`) {
		t.Fatalf("%+v", it)
	}
}

// A switch to another agent in the middle takes what was held along, and nothing "goes on".
func TestCompactSwitched(t *testing.T) {
	c, _ := compactRig(t)
	c.send(messageIn{Text: "и", ClientID: "a"})
	answered(c, "да", 210_000)
	if !compactingNow(c) {
		t.Fatal("no compact")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if cut := c.unfinished(); cut != nil {
		t.Fatalf("%+v", cut)
	}
	c.hold("u-b", messageIn{Text: "жду", ClientID: "b"}, nil)
	cut := c.unfinished()
	c.switchEngine("cx:gpt-x", "", cut)
	if len(c.meta.Cut.Queued) != 1 || c.compacting != nil || len(c.heldBack) > 0 || c.busy() {
		t.Fatalf("%+v", c.meta.Cut)
	}
}

// Chats that knew of the offer are told once that it's gone.
func TestNoFreshTold(t *testing.T) {
	c, sent := compactRig(t)
	c.meta.PromptRev = compactRev - 1
	c.send(messageIn{Text: "раз", ClientID: "a"})
	c.send(messageIn{Text: "два", ClientID: "b"})
	waitFor(t, "both", func() bool { return strings.Contains(sent(), `"два"`) })
	if n := strings.Count(sent(), "`hegemon fresh` is gone"); n != 1 {
		t.Fatal(n)
	}
}
