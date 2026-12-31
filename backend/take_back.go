package main

import (
	"encoding/json"
	"errors"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// A message the agent hasn't read yet is taken back into the box it was written in (hgm-x3bx4b). Whether it was read only the agent knows, so
// it's asked: Claude by cancel_async_message, OpenCode by its inbox. Codex and Antigravity have no such call: what's in the turn under way stays
// there. What we hold ourselves (while a conversation is compacted) goes with any of them. The app shows it by Item.Takeable alone. docs/engines.md.

const errReadAlready = "It has been read already, so it can't be taken back"

var errNoAgent = errors.New("the agent isn't running")

// takeBackWait is how long the agent has to answer; a var for the tests.
var takeBackWait = 10 * time.Second

// loose is a message on its way that can still be taken back.
type loose struct {
	uuid   string // Claude's name for it
	asked  string // the request that takes it back
	asking int    // apps waiting for the answer
	inbox  string // OpenCode's name for it
	was    toldSo
}

// toldSo is what the chat takes for told as a message goes: notes went along with it, and go with the next one if it's taken back.
type toldSo struct {
	told                                    choices
	tasksTold, handoff, afterCompact, moved string
	promptRev                               int
	heard                                   *having
	userWaits                               bool
}

func (c *Chat) toldNow() toldSo {
	m := &c.meta
	return toldSo{m.Told, m.TasksTold, m.Handoff, m.AfterCompact, m.MovedFrom, m.PromptRev, m.Heard, c.userWaits}
}

// canTake: a plain message of the user's, which nothing else hangs on: no question is answered by it, no secret note of ours has gone for good.
// Caller holds c.mu.
func (c *Chat) canTake(in *messageIn, answered bool) bool {
	return !c.isRoom() && !answered && !in.Task && in.From == "" && !in.byAgent && !in.quiet && !in.again && !in.resent && !in.unnamed &&
		in.thread == "" && in.Answers == "" && !strings.HasPrefix(strings.TrimSpace(in.Text), "/")
}

// loosen notes a message that's about to go to an agent at work, if it can be taken back from there. Caller holds c.mu.
func (c *Chat) loosen(itemID string, in *messageIn) *loose {
	delete(c.loose, itemID)
	if !in.takeable || !c.busy() || c.meta.Engine != engineOpenCode && c.meta.Engine != "" {
		return nil
	}
	l := &loose{uuid: newUUID(), was: c.toldNow()}
	if c.loose == nil {
		c.loose = map[string]*loose{}
	}
	c.loose[itemID] = l
	return l
}

// giveBack: the message is out of the chat and of the agent's queue, or 409, and nothing has changed. One that isn't there was taken back before:
// the answer to that was lost.
func giveBack(id string, body json.RawMessage) (int, any) {
	var in struct {
		Item string `json:"item"`
	}
	if json.Unmarshal(body, &in) != nil || in.Item == "" {
		return 400, errBody("bad request")
	}
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	ok := map[string]any{"ok": true}
	tooLate := func() (int, any) { return 409, coded(whyRead, errBody(errReadAlready)) }
	c.mu.Lock()
	defer c.mu.Unlock()
	it := c.find(in.Item)
	if it == nil {
		return 200, ok
	}
	if it.Kind != "user" || it.State != "queued" || !it.Takeable {
		return tooLate()
	}
	if i := slices.IndexFunc(c.heldBack, func(h heldMessage) bool { return h.id == in.Item }); i >= 0 {
		if undo := c.heldBack[i].in.undo; undo != nil {
			undo()
		}
		c.heldBack = slices.Delete(slices.Clone(c.heldBack), i, i+1)
		c.takeOut(in.Item)
		return 200, ok
	}
	l := c.loose[in.Item]
	if l == nil {
		return tooLate()
	}
	if err := c.askBack(l); err != nil {
		return 502, errBody("The agent didn't answer. The message stays in the queue")
	}
	l.asking++
	defer func() { l.asking-- }()
	for end := time.Now().Add(takeBackWait); time.Now().Before(end); {
		c.mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		c.mu.Lock()
		if it = c.item(in.Item); it == nil {
			return 200, ok
		}
		if it.State != "queued" || !it.Takeable {
			return tooLate()
		}
	}
	return 504, errBody("The agent didn't answer. The message stays in the queue")
}

// askBack asks the agent for it; what it says comes as an event. Caller holds c.mu.
func (c *Chat) askBack(l *loose) error {
	if l.asked != "" {
		return nil // by another device, or the same again
	}
	if c.meta.Engine == engineOpenCode {
		if c.oc.srv == nil {
			return errNoAgent
		}
		l.asked = l.inbox
		s, path := c.oc.srv, "/api/session/"+c.meta.Session+"/inbox/"+l.inbox
		go func() {
			if err := s.call("DELETE", path, nil, nil); err != nil {
				log.Printf("chat %s: taking a message back: %v", c.meta.ID[:8], err)
				c.mu.Lock()
				l.asked = ""
				c.mu.Unlock()
			}
		}()
		return nil
	}
	if c.proc == nil {
		return errNoAgent
	}
	id, err := c.proc.control(map[string]any{"subtype": "cancel_async_message", "message_uuid": l.uuid})
	if err == nil {
		l.asked = id
	}
	return err
}

// claudeGaveBack is Claude's answer to that. Caller holds c.mu.
func (c *Chat) claudeGaveBack(request string, cancelled bool) {
	for id, l := range c.loose {
		if l.asked == request && request != "" {
			c.gaveBack(id, cancelled)
			return
		}
	}
}

// gaveBack: the agent has let go of it, or has read it. Caller holds c.mu.
func (c *Chat) gaveBack(id string, yes bool) {
	l, it := c.loose[id], c.item(id)
	if it == nil || it.State != "queued" {
		return
	}
	switch {
	case yes && (l == nil || l.asking == 0):
		// Nobody waits for the answer any more, so the words would be nowhere: they stay here, to be sent again.
		c.unqueue(id)
		cp := *it
		cp.State, cp.Takeable = "failed", false
		c.put(&cp)
		c.nothingLeft()
	case yes:
		c.takeOut(id)
	default: // its echo is on its way, or was swallowed (settleQueued)
		cp := *it
		cp.Takeable = false
		c.put(&cp)
	}
}

func (c *Chat) unqueue(id string) {
	c.queued = slices.DeleteFunc(slices.Clone(c.queued), func(q string) bool { return q == id })
	for k, v := range c.ocInbox {
		if v == id {
			delete(c.ocInbox, k)
		}
	}
	if l := c.loose[id]; l != nil {
		m := &c.meta
		if m.Told == (choices{}) {
			m.Told = l.was.told
		}
		back := func(now *string, was string) {
			if *now == "" {
				*now = was
			}
		}
		back(&m.Handoff, l.was.handoff)
		back(&m.AfterCompact, l.was.afterCompact)
		back(&m.MovedFrom, l.was.moved)
		m.TasksTold, m.Heard, m.PromptRev = l.was.tasksTold, l.was.heard, min(m.PromptRev, l.was.promptRev)
		if len(c.queued) == 0 {
			c.userWaits = l.was.userWaits
		}
	}
	delete(c.loose, id)
}

// takeOut takes it out of the chat. Its secrets go too: the app shows this only where it has them itself. Caller holds c.mu.
func (c *Chat) takeOut(id string) {
	it := c.item(id)
	if it == nil {
		return
	}
	c.unqueue(id)
	c.del(id)
	dropSecrets(it.Secrets)
	log.Printf("chat %s: a message was taken back", c.meta.ID[:8])
	c.nothingLeft()
}

// nothingLeft: the answer had ended, and the chat waited only for this one to be taken up. Caller holds c.mu.
func (c *Chat) nothingLeft() {
	if len(c.queued) == 0 && c.state.TurnStart == nil && c.state.Status == "thinking" {
		c.setStatus("idle", "")
	}
	c.emitState()
	c.emitMeta()
	c.scheduleSave()
}

// sentFile is a file attached to a message, for it to be taken back with; "" if it has none of that name.
func (c *Chat) sentFile(it *Item, name string) string {
	if it == nil || it.Kind != "user" || !slices.ContainsFunc(it.Files, func(f FileRef) bool { return f.Name == name }) {
		return ""
	}
	return filepath.Join(filesDir(c.meta.ID), safeName(it.ID), filepath.Base(name))
}
