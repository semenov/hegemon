package main

import (
	"os"
)

// A message that never got to the agent ("failed": it couldn't be reached, or the server stopped before) is sent again by the app under the
// same client_id; it goes to the chat's end as one after a restart does (putMessage, cut.go). Until Dec 31 such a request was taken for one that had been answered, and nobody saw the message.

const (
	errTooOld  = "This message is too old to be sent again: copy its words into a new one"
	errNotKept = "What was attached to this message isn't there any more: attach it again in a new one"
)

// failedBefore: the message came before and didn't get to the agent, so this is another try. Only a person's own: what other agents and
// the app say has rules of its own. Caller holds c.mu.
func failedBefore(it *Item, in *messageIn) bool {
	return it != nil && it.Kind == "user" && it.State == "failed" && it.From == "" && in.From == "" && !in.byAgent && !in.quiet
}

// fromFailed fills in what the request doesn't bring from what the chat keeps of the failed one: the app sends all of it, or, once the
// message is here, only its words. Not empty: why it can't be sent. Caller holds c.mu.
func (c *Chat) fromFailed(it *Item, in *messageIn) string {
	if c.item(it.ID) == nil { // in a page, which isn't changed any more
		return errTooOld
	}
	was, whole := c.sentAgain(it)
	if in.Text == "" {
		in.Text = was.Text
	}
	if len(in.Images) == 0 {
		if !whole {
			return errNotKept
		}
		in.Images = was.Images
	}
	if len(in.Files) == 0 && len(was.Files) > 0 {
		for _, p := range was.paths {
			if _, err := os.Stat(p); err != nil {
				return errNotKept
			}
		}
		in.Files, in.paths = was.Files, was.paths
	}
	kept := true
	for _, id := range was.secretIDs {
		kept = kept && there(secretPath(id))
	}
	if kept && len(was.secretIDs) > 0 {
		in.Secrets, in.secretIDs = nil, was.secretIDs
	} else if len(in.Secrets) < len(was.secretIDs) {
		return errNotKept
	}
	if in.Answers == "" && in.Shown == "" { // else the question is looked up anew
		in.Answers, in.re, in.thread, in.resent = was.Answers, was.re, was.thread, true
		if was.note != "" {
			if in.note != "" {
				in.note += "\n\n"
			}
			in.note += was.note
		}
	}
	return ""
}
