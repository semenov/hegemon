package main

import (
	"slices"
	"strings"
)

// The silent word is never seen by the user, whatever led to it (hgm-wbnzqw; the user, Dec 27, of a "SILENT" with its time and
// price under it: "what's this, it's not the first time"). It was veiled only in a turn about the tasks' news, but an agent that knows
// the word says it to other things too: a background command that ended, another project's message, "Go on." after a restart.
//
// So the word is hidden by what it is, not by what began the turn: while it streams (veil), after other words (shownText), and in
// what was saved before (unsaid). What began the turn decides only what is left when it's over (newsTurn): nothing if it was the
// app, a program or another agent; a line that says so (nothingToAdd) if the user has written and got no word.
// Outside the news only "SILENT" itself counts: "Silent" may be somebody's answer.

const nothingToAdd = "Read, nothing to add"

func trimWord(s string) string { return strings.Trim(s, wordMarks) }

func isWord(s string) bool { return trimWord(s) == silentWord }

// mayWord: what has come so far may still become the word.
func mayWord(s string) bool { return strings.HasPrefix(silentWord, trimWord(s)) }

// shownText is a text without the word at its end, on a line of its own. While it streams, what may become the word is held back
// as well; what's shown then only ever grows, so that appendTo can send the difference.
func shownText(s string, streaming bool) string {
	t := strings.TrimRight(s, " \n\t")
	i := strings.LastIndex(t, "\n") + 1
	line := t[i:]
	switch {
	case streaming && line != "" && mayWord(line):
		return s[:i]
	case !streaming && isWord(line):
		return strings.TrimRight(t[:i], " \n\t")
	}
	return s
}

// forApp is the item as the apps get it: itself, or a copy.
func (it *Item) forApp() *Item {
	if it.Kind != "text" {
		return it
	}
	s := shownText(it.Text, it.State == "streaming")
	if s == it.Text {
		return it
	}
	cp := *it
	cp.Text = s
	return &cp
}

// fromUser: a message of the user's that the agent has taken, and not the app's, a program's or another agent's.
func (it *Item) fromUser() bool {
	return it.usersOwn() && !newsItem(it.ID) && !strings.HasPrefix(it.ID, "u-"+replyItem) && !it.asksChat() && it.From != fromTasks
}

// fromTasks: the queue's own messages to a task's session.
const fromTasks = "Tasks"

// fromList: until Dec 23 a task of the user's was done in the chat itself, in their own words.
const fromList = "From tasks"

// whoWaits tells who waits for the words of the turn under way: the user, or a task that has asked the chat something. Neither: the
// agent goes on by itself. Caller holds c.mu.
func (c *Chat) whoWaits() (user, asked bool) {
	for it := range c.backward() {
		switch {
		case it.Kind == "turn" && it.State != "quiet", it.Kind == "fresh":
			return false, asked
		case it.fromUser():
			return true, asked
		case it.asksChat() && it.State != "queued":
			asked = true
		}
	}
	return false, asked
}

// silentTurn: a turn that isn't about the tasks' news has ended with the word; what's left of it. Caller holds c.mu.
func (c *Chat) silentTurn(turn *Item, user, asked, spoke, acted bool) {
	switch {
	case user:
		turn.State = "" // it looked empty
		if !spoke {
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: nothingToAdd})
		}
	case asked:
		turn.State = "" // the task gets its answer, and goes on (linkTurn)
	case !spoke || !c.asksUser():
		turn.State = "quiet"
		if !spoke && !acted {
			c.dropThoughts()
		}
	}
}

// dropThoughts takes off what the agent thought in the turn that ends. Caller holds c.mu.
func (c *Chat) dropThoughts() {
	for i := len(c.items) - 1; i >= 0 && c.items[i].Kind != "turn" && c.items[i].Kind != "fresh"; i-- {
		if c.items[i].Kind == "thinking" {
			c.del(c.items[i].ID)
		}
	}
}

// unsaid is a saved conversation without the words in it, as newsTurn would have left it.
func unsaid(items []*Item) []*Item {
	has := func(it *Item) bool { return it.Kind == "text" && it.Text != shownText(it.Text, false) }
	if !slices.ContainsFunc(items, has) {
		return items
	}
	out := make([]*Item, 0, len(items))
	var word *Item // the last one of this turn
	user, asked, spoke := false, false, false
	for _, it := range items {
		switch {
		case has(it):
			cp := *it
			if cp.Text = shownText(it.Text, false); cp.Text == "" {
				word = it
				continue
			}
			it, spoke = &cp, true
		case it.Kind == "text" && it.Parent == "":
			spoke = true
		case it.fromUser():
			user, spoke = true, false
		case it.asksChat():
			asked = true
		case it.Kind == "turn":
			if word != nil && !spoke && it.Error == "" {
				cp := *it
				switch {
				case user:
					cp.State = ""
					out = append(out, &Item{ID: word.ID, Kind: "notice", Text: nothingToAdd, TS: word.TS})
				case !asked:
					cp.State = "quiet"
				}
				it = &cp
			}
			word, spoke = nil, false
			if it.State != "quiet" {
				user, asked = false, false
			}
		case it.Kind == "fresh":
			word, user, asked, spoke = nil, false, false, false
		}
		out = append(out, it)
	}
	return out
}

// ---- what the agents are told ----

// silentRev brought silentPrompt to the chats that know the word from managerPrompt or planningPrompt.
const silentRev = wholeRev + 1

const silentPrompt = "- The same word alone when something of your own has ended in the background, a command or an agent, and what came of it means nothing to the user or was said already. If they wait for it, or something went wrong that they should know of, tell them. A message the user has written themselves is never answered with that word: say something, however short."

const silentNews = "About the single word " + silentWord + ", with which you answer the news when there's nothing to say:\n\n"

func (c *Chat) tellSilent() bool {
	from := managerRev
	if c.isPlanning() {
		from = planningRev
	}
	return c.ofProject() && c.meta.PromptRev >= from && c.meta.PromptRev < silentRev
}
