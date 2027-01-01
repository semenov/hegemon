package main

import (
	"log"
	"os"
	"strings"
	"time"
)

// A chat whose answer a used-up limit broke off goes on by itself a minute after the limit is back (Dec 31, hgm-wcv4bj; the tasks always
// did, auto.go). When, stands in the answer's own item (Item.GoesOn), so the app shows it and a restart doesn't lose it. The user's next
// message, a stop, another agent, a fresh start, the archive and "Don't go on" end the wait; the words of other agents and of the app don't.

const fromLimit = "After the limit"

const (
	limitLook  = 30 * time.Minute // the reset isn't known: look again then, as the queue does (taskTurnEnded)
	limitAfter = time.Minute      // after the reset
)

// goesOnAt is when to go on, unix seconds; until: when the limit is back, 0 if that isn't known.
func goesOnAt(until int64) int64 {
	now := time.Now()
	if at := time.Unix(until, 0).Add(limitAfter); until > 0 && at.After(now) {
		return at.Unix()
	}
	return now.Add(limitLook).Unix() // also if it should be back already, and isn't
}

// beginWait: the answer that ends now, not among the items yet, is taken up once the limit is back. Caller holds c.mu.
func (c *Chat) beginWait(turn *Item) {
	if !turn.Limit || turn.Error == "" || turn.State == "quiet" || turn.Thread != "" || c.isRoom() || c.deleted ||
		c.turnBy(turn) == "ask" || c.brokenAt(len(c.items), turn.Error) == nil { // who asked has been told that no answer comes
		return
	}
	turn.GoesOn = goesOnAt(turn.Until)
}

// waitingAt is the place of the answer that waits for the limit, the first if there are several; -1: none does. Caller holds c.mu.
func (c *Chat) waitingAt() int {
	at := -1
	for i := len(c.items) - 1; i >= 0; i-- {
		switch it := c.items[i]; {
		case it.Kind == "turn" && it.GoesOn > 0:
			at = i
		case it.Kind == "fresh", it.Kind == "user" && it.byUser() && it.State != "failed":
			return at
		}
	}
	return at
}

func (c *Chat) waitsForLimit() bool { return c.waitingAt() >= 0 }

// setWait puts the answer anew with these times. Caller holds c.mu.
func (c *Chat) setWait(i int, until, goesOn int64) {
	cp := *c.items[i]
	if cp.Until == until && cp.GoesOn == goesOn {
		return
	}
	cp.Until, cp.GoesOn = until, goesOn
	c.put(&cp)
	c.scheduleSave()
}

// endWait: the chat doesn't go on by itself. Caller holds c.mu.
func (c *Chat) endWait() {
	c.wentOn = false
	for i, it := range c.items {
		if it.Kind == "turn" && it.GoesOn > 0 {
			c.setWait(i, it.Until, 0)
		}
	}
}

// dontGoOn: the user's tap under the error.
func dontGoOn(id string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.endWait()
	return 200, map[string]bool{"ok": true}
}

// brokenAt is what the answer that broke off before the item at end has left to do; nil: nothing. Caller holds c.mu.
func (c *Chat) brokenAt(end int, failed string) *Cut {
	cut := &Cut{At: time.Now().UnixMilli(), Limit: true}
	c.whatWasCut(cut, end, failed)
	if cut.Turn && cut.Early {
		cut.Early = false
		for i := end - 1; i >= 0 && c.items[i].Kind != "turn" && c.items[i].Kind != "fresh"; i-- {
			// Nothing was done about the message: it's sent again, whole. None there: it was only told to go on, and does so again.
			if it := c.items[i]; it.Kind == "user" && it.State == "sent" && !appSaid(it.From) {
				cut.Turn, cut.Queued = false, []string{it.ID}
				break
			}
		}
	}
	if !cut.Turn && len(cut.Queued) == 0 {
		return nil
	}
	return cut
}

// dropVain takes away an answer that came to nothing, with the "Go on." it was to: else each try would leave these in the chat.
// Caller holds c.mu.
func (c *Chat) dropVain(i int) {
	turn := c.items[i]
	if turn.CostUSD > 0 {
		return
	}
	gone := []string{turn.ID}
look:
	for i--; i >= 0; i-- {
		switch it := c.items[i]; {
		case it.Kind == "thinking", it.Kind == "text" && strings.TrimSpace(it.Text) == strings.TrimSpace(turn.Error):
			gone = append(gone, it.ID)
		case it.Kind == "notice", it.Kind == "task", it.inThread():
		case it.Kind == "user":
			if it.From == fromLimit {
				gone = append(gone, it.ID)
			}
			break look
		default:
			return
		}
	}
	for _, id := range gone {
		c.del(id)
	}
	c.tallySession()
}

// waitOver is when the chat was to go on, if that's now or past and nothing is in the way; else 0. Caller holds c.mu.
func (c *Chat) waitOver() int64 {
	i := c.waitingAt()
	if i < 0 || c.deleted {
		return 0
	}
	if c.meta.Archived { // writing to it would bring it back
		c.endWait()
		return 0
	}
	it, now := c.items[i], time.Now().Unix()
	if it.Until == 0 || it.GoesOn <= now {
		if until, hit := limitOf(c.meta.Model); hit { // known only now, or used up further
			c.setWait(i, until.Unix(), goesOnAt(until.Unix()))
			return 0
		}
	}
	if it.GoesOn > now || c.down || c.busy() || len(c.queued)+len(c.heldBack) > 0 || c.compacting != nil || c.naming != nil || c.meta.Cut != nil || c.saying {
		return 0
	}
	return it.GoesOn
}

// goOnAfterLimits has one chat go on, the one that waits longest: those of one limit are all due at once.
func goOnAfterLimits() {
	if restarting.Load() || !serving.TryRLock() { // after the start
		return
	}
	defer serving.RUnlock() // held till it's sent, so that no stop comes between
	var first *Chat
	var at int64
	for _, c := range append(allChats(), allTopics()...) {
		if !c.lockSoon() {
			continue
		}
		c.clockRight(time.Now())
		if t := c.waitOver(); t > 0 && (first == nil || t < at) {
			first, at = c, t
		}
		c.mu.Unlock()
	}
	if first != nil {
		first.goOnAfterLimit()
	}
}

func (c *Chat) goOnAfterLimit() {
	c.mu.Lock()
	i, model := c.waitingAt(), c.meta.Model
	ask := i >= 0 && c.items[i].Until == 0 && os.Getenv("LUNOKOD_AGENTS") != "staged"
	c.mu.Unlock()
	if ask { // the agent is asked first, which costs nothing
		if err := askLimitsOf(engineOf(model)); err != nil {
			log.Printf("limits of %s: %v", agentName(engineOf(model)), err)
		}
	}
	c.mu.Lock()
	if c.waitOver() == 0 { // not back yet, or the user was quicker
		c.mu.Unlock()
		return
	}
	i = c.waitingAt()
	turn := c.items[i]
	cut := c.brokenAt(i, turn.Error)
	if cut == nil {
		c.endWait()
		c.mu.Unlock()
		return
	}
	c.setWait(i, turn.Until, time.Now().Add(limitLook).Unix()) // if it can't begin now
	if why, _ := agentFit(model); why != "" {
		log.Printf("chat %s: the limit is back, but %s", c.meta.ID[:8], why)
		c.mu.Unlock()
		return
	}
	c.dropVainFor(i, cut)
	c.meta.Cut = cut
	c.mu.Unlock()
	log.Printf("chat %s: the limit is back", c.meta.ID[:8])
	c.goOn()
	c.mu.Lock()
	c.wentOn = true
	c.mu.Unlock()
}

// dropVainFor: the message is sent again, or this was a "Go on." that came to nothing. Caller holds c.mu.
func (c *Chat) dropVainFor(i int, cut *Cut) {
	if !cut.Turn {
		c.dropVain(i)
		return
	}
	for j := i - 1; j >= 0; j-- {
		if it := c.items[j]; it.Kind == "user" {
			if it.From == fromLimit {
				c.dropVain(i)
			}
			return
		}
	}
}

// limitLoop: several chats begin one after another.
func limitLoop() {
	for range time.Tick(10 * time.Second) {
		goOnAfterLimits()
	}
}

// waitsNotLong: the chat goes on soon enough for the computer to stay awake for it. Caller holds c.mu.
func (c *Chat) waitsNotLong() bool {
	i := c.waitingAt()
	return i >= 0 && !c.deleted && !c.meta.Archived && time.Until(time.Unix(c.items[i].GoesOn, 0)) < autoLongWait
}
