package main

import "strings"

// A task's title is written by who adds it, along with the text (`hegemon task add --title`; the user
// asked, Dec 24: the chat knows what the talk was about). For a day before that DeepSeek made it from the
// text. A task without one (added in the app, or by a session that doesn't know of titles yet) is shown
// by its text; one whose text is edited keeps its title.

// titleArg is the option as the rules of all who add tasks have it.
const titleArg = `--title "<2 to 6 words in the user's language: what is to be done or what is wrong, to tell it from other tasks; no backticks or $>"`

// titlesNote brings it to the chats that already add tasks without one.
const titlesNote = "Always give a task you add a title of your own, which the app shows wherever it names the task: hegemon task add " + titleArg + ", with the other options and the text on standard input as before. The text still has to be clear without it."

// titlesRev brought the titles, for the chats that add tasks.
const titlesRev = 13

// tellTitles: a chat whose rules on tasks are from before the titles. Caller holds c.mu.
func (c *Chat) tellTitles() bool {
	return c.ofProject() && !c.isPlanning() && c.meta.PromptRev < titlesRev
}

const titleHint = " It has no title, so the user sees its text instead: give the next one a title, hegemon task add " + titleArg

// taskTitle is a title as it's kept: one line, not too long for a row, without a period.
func taskTitle(s string) string {
	s = oneLine(s)
	if !strings.HasSuffix(s, "..") {
		s = strings.TrimSuffix(s, ".")
	}
	return clip(strings.TrimSpace(s), 80)
}
