package main

import (
	"regexp"
	"strings"
)

// Steps as a list, not in a line (the user, Dec 28, of "1) … 2) … 3) …" in one paragraph on the phone: "always make numbered lists in Markdown,
// because it's inconvenient to read like that"). Every agent is told so once (listPrompt), the shapes of the inbox's parts say it where steps
// come up most (briefWords), and since agents forget, a question or a report with such a line goes back to be written anew (runOn).

const listPrompt = `Lists. Steps, and whatever else you number, are always a Markdown list in what the user reads (messages, reports, questions, notices, the texts of tasks), in any language: each item on a line of its own, beginning with "1. ". Never in a row within a paragraph, "1) … 2) … 3) …": on a phone that's hard to read.`

// listsRev brought listPrompt to chats of every kind; a task's rules come with it (rulesFor).
const listsRev = aroundRev + 1

// tellLists: one older than inboxRev gets it with askingRules.
func (c *Chat) tellLists() bool {
	return !c.isRoom() && c.meta.PromptRev >= inboxRev && c.meta.PromptRev < listsRev
}

var (
	// A number that opens an item: at the start of the line, or after the end of a sentence or a part of one. So "steps 1) and 2)", "version 1. Then" aren't.
	runMark  = regexp.MustCompile(`(?:^|[.,:;!?…][»”"’'*_)]*)[\s*_]*\b([1-9]\d?)([.)])[*_]*\s+[*_«“"]*\p{L}`)
	inCode   = regexp.MustCompile("`[^`]*`")
	bulleted = regexp.MustCompile(`^\s*[-*+]\s+`)
)

// runOn tells whether three items or more, numbered from 1, stand in one line. Not in code, nor in a quote: those are the user's words.
func runOn(text string) bool {
	fence := false
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			fence = !fence
			continue
		}
		if fence || strings.HasPrefix(t, ">") || strings.HasPrefix(t, "|") {
			continue
		}
		t = inCode.ReplaceAllString(bulleted.ReplaceAllString(t, ""), "x")
		n, style := 0, ""
		for _, m := range runMark.FindAllStringSubmatch(t, -1) {
			switch {
			case m[1] == "1":
				n, style = 1, m[2]
			case n > 0 && m[2] == style && m[1] == string(rune('1'+n)):
				n++
			}
			if n == 3 {
				return true
			}
		}
	}
	return false
}
