package main

import (
	"slices"
	"strings"
)

// Whose turn it is (hgm-wchedc; the user, Dec 27, reading a chat while its agent was told some news: "the chat scrolls and thinking
// appears", "and Stop appears, the input changes during these quiet messages"). A turn that the app, a program, another agent or a
// background command began is the agent's own: the open chat shows nothing of it but what it says or does, and moves for nothing
// (ChatHold.swift). From the user's message on, a queued one too, it's theirs.

// whoseTurn looks once at a turn's beginning: when it ends, its messages are behind it already. Caller holds c.mu.
func (c *Chat) whoseTurn() {
	switch {
	case !c.busy():
		c.state.Own, c.turnKnown, c.turnSeen = false, false, nil
	case !c.turnKnown || c.state.TurnStart != nil && c.turnSeen != c.state.TurnStart: // the next may begin with no rest between
		c.turnKnown, c.turnSeen = true, c.state.TurnStart
		c.state.Own = c.ownTurn()
	}
}

// ownTurn: nothing of the user's led to the turn under way. In a task's session it's all its work. Caller holds c.mu.
func (c *Chat) ownTurn() bool {
	if c.isRoom() || c.userWaits {
		return false
	}
	for it := range c.backward() {
		switch {
		case it.Kind == "turn" && it.State != "quiet", it.Kind == "fresh":
			return true
		case it.Kind == "user" && it.byUser():
			return false
		}
	}
	return true
}

// noteWord keeps whether a message of the user's has no answer yet. One sent in the middle of a turn stands before that turn's end, and
// the turn that answers it begins after. Caller holds c.mu, with the item put.
func (c *Chat) noteWord(it *Item, fresh bool) {
	switch {
	case it.Kind == "user" && it.byUser():
		if fresh && it.State != "failed" { // not as it is only taken
			c.endWait()
		}
		c.userWaits = it.State == "queued" || it.State == "sent" || c.userWaits && it.State != "failed"
	case it.Kind == "turn" && fresh, it.Kind == "fresh":
		if it.Kind == "fresh" {
			c.endWait()
		} else if it.Error == "" && it.State != "quiet" {
			c.wentOn = false
		}
		c.userWaits = slices.ContainsFunc(append(slices.Clone(c.queued), c.heldIDs()...), func(id string) bool {
			q := c.item(id)
			return q != nil && q.byUser()
		})
	}
	if c.userWaits && c.state.Own {
		c.state.Own = false
		c.emitState()
	}
}

// byUser: words of the user's, taken or not, or what they have just done about the agent: a switch, a sign-in.
func (it *Item) byUser() bool {
	return it.Thread == "" && it.From != fromRestart && it.From != fromTasks && !ofPlanning(it.From) && !newsItem(it.ID) && !linkItem(it.ID) &&
		!strings.HasPrefix(it.From, "Moved from ")
}
