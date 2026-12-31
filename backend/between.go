package main

import "strings"

// What agents say to each other in a project's chat isn't said to the user (hgm-ywa979; the user, Dec 26, of a long answer
// to a task that asked its chat something: "was this message meant for me?"). A task's question (`hegemon task ask`) and all
// that comes of it till the turn ends is an exchange of theirs: the app folds it into one card (AgentTalk.swift, by the
// same rules), and here it's no new answer: not unread, no notification, no line in the list, and the chat keeps its place.
//
// Never folded, since it's for the user: what comes after a message of theirs in the same turn, a request that waits for
// their tap, a text that ends with quick replies, a turn that failed. And a question the chat had asked them before stays its last word.

const askedFrom = "Question from task " // the message's From, as stepAsk writes it

func (it *Item) asksChat() bool {
	return it.Kind == "user" && strings.HasPrefix(it.ID, "u-"+askItem) && strings.HasPrefix(it.From, askedFrom)
}

// usersOwn: a message of the user's that the agent has taken, or anything else that isn't the exchange's.
func (it *Item) usersOwn() bool {
	return it.Kind == "user" && it.State != "queued" && !it.Veiled && !appSaid(it.From)
}

// exchanges is the items of the exchanges, by ID, each with its question's, and that itself. A turn says itself which question it was about (Item.About), if it was
// about nothing else: a message sent meanwhile and taken after it stands in the middle. Older ones go without.
func exchanges(items []*Item) map[string]string {
	var in map[string]string
	for i := 0; i < len(items); i++ {
		if !items[i].asksChat() {
			continue
		}
		if in == nil {
			in = map[string]string{}
		}
		end := i + 1
		for end < len(items) && (items[end].Kind != "turn" || items[end].State == "quiet") && items[end].Kind != "fresh" && !items[end].asksChat() {
			end++
		}
		whole := end < len(items) && items[end].About == items[i].ID
		in[items[i].ID] = items[i].ID
		toUser := false
		for _, it := range items[i+1 : end] {
			if it.usersOwn() && !whole {
				toUser = true
				break
			}
			switch it.Kind {
			case "text":
				if _, replies := splitReplies(it.Text); len(replies) > 0 && it.Parent == "" {
					toUser = true
					continue
				}
				in[it.ID] = items[i].ID
			case "thinking", "tool":
				in[it.ID] = items[i].ID
			case "ask":
				if it.State != "pending" && it.State != "held" {
					in[it.ID] = items[i].ID
				}
			case "user":
				if appSaid(it.From) {
					in[it.ID] = items[i].ID
				}
			}
		}
		if end < len(items) && items[end].Kind == "turn" && items[end].Error == "" && !toUser {
			in[items[end].ID] = items[i].ID
		}
		i = end - 1
	}
	return in
}

// aboutAsk is the question the turn about to be put was about, "" if the user has a part in it. Caller holds c.mu.
func (c *Chat) aboutAsk() string {
	for i := len(c.items) - 1; i >= 0; i-- {
		it := c.items[i]
		switch {
		case it.asksChat():
			return it.ID
		case it.Kind == "turn" && it.State != "quiet", it.Kind == "fresh", it.usersOwn():
			return ""
		}
	}
	return ""
}

// notForUser: the turn, which is among the items, was an exchange between agents, with nothing in it for the user. Caller holds c.mu.
func (c *Chat) notForUser(turn *Item) bool {
	return turn.About != "" && exchanges(c.items)[turn.ID] != ""
}
