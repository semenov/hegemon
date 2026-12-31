package main

import (
	"log"
	"time"
)

// An answer the server's crash cut off (kill -9, a panic, the computer's power). Nothing was noted then (cut.go), but each save says
// whether the agent was at an answer (ChatMeta.Answering), so the next server knows. It says so under the answer, and the user has it go on
// with a tap. Never by itself: a chat that brings the server down would do it again and again. A task goes on by its queue, which counts.

const serverCut = "The answer broke off: the server stopped"

// answering: a crash now would cut an answer off. A message not taken yet says so itself (unanswered). Caller holds c.mu.
func (c *Chat) answering() bool {
	if c.isRoom() {
		return false
	}
	if c.crashed { // not shown yet, and a save in between mustn't lose it
		return true
	}
	return c.busy() && c.underWay().Turn
}

// showCrash says under the answer that the last server's crash cut it off. Once at the start, before anybody can write.
func (c *Chat) showCrash() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.crashed || c.deleted {
		return
	}
	c.crashed = false
	c.notifyAnswer(c.brokeOff(serverCut, false))
	c.writeLocked()
	log.Printf("chat %s: its answer was cut off by a crash; it goes on when asked", c.meta.ID[:8])
}

// brokeOff ends the answer with why it broke off and the way to have it go on. again: it was asked to and couldn't, so the same end says why.
// Caller holds c.mu.
func (c *Chat) brokeOff(why string, again bool) *Item {
	turn := &Item{ID: c.newID("turn"), Kind: "turn"}
	if it := c.lastShown(); again && it != nil && it.Kind == "turn" && it.Error != "" {
		cp := *it
		turn = &cp
	}
	turn.Error, turn.Cut = why, true
	c.put(turn)
	return turn
}

// lastShown is the chat's last item but for what others put there. Caller holds c.mu.
func (c *Chat) lastShown() *Item {
	for i := len(c.items) - 1; i >= 0; i-- {
		if it := c.items[i]; it.Kind != "notice" && it.Kind != "task" {
			return it
		}
	}
	return nil
}

// goOnAsked takes up what the chat's last answer broke off, with the user's tap: after a crash, or once they've signed in.
func goOnAsked(id string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	it := c.lastShown()
	if it == nil || !it.Cut || c.busy() || c.meta.Cut != nil {
		c.mu.Unlock()
		return goOnAfterSignIn(id)
	}
	cut := c.unfinished()
	if cut == nil { // it had just begun on a message above an earlier answer's end
		cut = &Cut{At: time.Now().UnixMilli(), Turn: true}
	}
	cut.Background = nil
	c.meta.Cut = cut
	cp := *it
	cp.Cut = false // a second tap finds nothing to do
	c.put(&cp)
	c.mu.Unlock()
	go c.goOn()
	return 200, map[string]bool{"ok": true}
}
