package main

import "strings"

// Quick replies (the user asked, Dec 18): Claude often ends an answer with a question that
// takes a short answer, which then has to be typed on the phone. Told to (repliesPrompt), it
// lists such answers at the very end, "- → Yes, restart it"; the apps hide that list and show
// its lines as buttons under the last answer, and a tap sends that line. An ordinary list with
// an arrow, since the same chat may be read in other clients (the user asked, Dec 22): until
// then it was a ```replies code block, which older chats still have.

const repliesPrompt = `The user reads your answers in Lunokod, a chat app, often on a phone, where typing is slow. When your message ends with a question the user would answer briefly (yes or no, pick one of a few options, go ahead or wait), or with a request to do something only they can do and tell you when it's done (sign in to a site, plug in the phone), or with the way to check something they asked to check themselves, end it with these two, in this order:

1. The question or request, as the last paragraph, with no remark, suggestion or next step after it. ` + wholePrompt + `
2. After a blank line, the replies: a Markdown list where every item starts with an arrow, exactly like "- → Yes, at night": 2 to 4 items, each under 40 characters, plain text, written in the user's language and as the user would say it (for example "Yes, at night", "No, keep it as is"; for a request "Done, signed in", "It won't let me in"). They answer exactly that question. The app recognizes the list by its arrows and shows the items as buttons; the user can still type something else.

Leave the list out when you ask nothing, or when the question needs a real explanation. At most one such list per message, and nothing after it; don't start the items of other lists with an arrow. Earlier messages may have the replies in a "replies" code block: that is the old format, don't use it.`

// wholePrompt: the question stands in a card over the field, without its message, and may be answered when the chat is long at something
// else (open_question.go). The user, Dec 27: questions are to be asked "in full, not just do it, yes, no". For the agents' own question
// tools too: the same card.
const wholePrompt = `The app shows this paragraph with the buttons apart from the message, often later, when the chat is about something else. So write it for someone who has read nothing else: in one or two short sentences, in the user's language, name the thing and what you propose to do with it, or what they are to do. Repeat the thing's name instead of "it" or "this", and say what an option does, not its number. Not "Shall I do it?", "Which option do you choose?" or "I'd take the first. Do we take it?" but "Shall the shop's backup run at night, so that it doesn't slow down orders?"; not "Tell me when it's done" but "Sign in to the shop's hosting in the browser on the computer: its backups can't be moved there without that." The same holds for a question you ask with a tool.`

// wholeRev brought wholePrompt. Not for tasks' sessions, whose rules come with each task (blockedWords).
const wholeRev = orderRev + 1

const wholeNote = "How to write the last paragraph of a message that ends with a question or a request to the user, the one right before the quick replies. " + wholePrompt

func (c *Chat) tellWhole() bool { return !c.isRoom() && c.meta.PromptRev < wholeRev }

// promptRev is the revision of what's appended to Claude's system prompt; raise it, and rewrite
// repliesNote, when a change has to reach chats that already go on. Claude Code records the system
// prompt with a conversation's first request and sends that record on every resume, whatever
// --append-system-prompt says by then, until a compact (--system-prompt-snapshot; off would lose
// the cache, so a resumed chat's whole context would be read anew at full price).
const promptRev = limitsRev

// sketchRev is what an old sketch, a project now, knows at most: its session has recorded a sketch's
// prompt, whatever its number, so with the next message it's told that work becomes tasks (workPrompt).
const sketchRev = 4

// repliesNote goes once, before the next message, to a chat started with an older prompt.
const repliesNote = `<lunokod-note>
A change in the app, from now on: write the quick replies at the end of a message not as a "replies" code block, as the system prompt says, but as a Markdown list after a blank line, where every item starts with an arrow, exactly like this:

- → Yes, restart it
- → No, keep it as is

The rest of the rules for them stay the same. Don't mention this note.
</lunokod-note>`

// ownRev is the last revision that changed what this kind of chat is told of its own (ownPrompt).
func (c *Chat) ownRev() int {
	switch {
	case !c.ofProject(): // a task's rules come with it, a topic's are all its session begins with
		return 0
	case c.isPlanning():
		return 3
	}
	return 6
}

// foldersRev is the revision that brought foldersPrompt, for every kind of chat.
const foldersRev = 7

// stepsRev brought stepsPrompt, for every kind of chat too.
const stepsRev = 8

// codexRev brought codexTasksPrompt, for the chats that add tasks.
const codexRev = 9

// noSketchesRev took the sketches out of placePrompt.
const noSketchesRev = 12

const noSketchesNote = "There are no sketches any more, only projects: each is a folder in the projects' folder with a chat of its own. Work that belongs to no project gets a new one: `lunokod handoff --new`, the task on standard input as before, makes it and names it after the task (`--new <name>` with a name agreed on). Where you were told of `lunokod handoff --sketch`, use that instead."

// tellNoSketches: only those that heard of them; if older than placePrompt, they get it whole.
func (c *Chat) tellNoSketches() bool {
	return c.ofProject() && c.meta.PromptRev >= 3 && c.meta.PromptRev < noSketchesRev
}

// compactRev took the offer of a new session in a long chat out of placePrompt (autocompact.go).
const compactRev = 19

const noFreshNote = "The app no longer offers a new session for a new task in a long chat, and the command `lunokod fresh` is gone: don't offer it. A conversation that grows long is compacted by the app between two answers."

// tellNoFresh: only those that heard of it; if older than placePrompt, they get it whole, as it is now.
func (c *Chat) tellNoFresh() bool {
	heard := 3
	if c.meta.Engine == engineCodex {
		heard = placeRev
	}
	return c.ofProject() && c.meta.PromptRev >= heard && c.meta.PromptRev < compactRev
}

// accessRev changed what a chat on Codex may do without asking (cxAccessNote); Claude's have nothing new.
const accessRev = 27 // browsers and services (cxOutside)

// placeRev brought placePrompt, the end of a background command and the exception to "work goes into tasks" to
// the chats on Codex (Dec 24): Claude's had them, OpenCode's and Antigravity's instructions are given anew by themselves.
const placeRev = 18

// cxTasksRev brought the rules on tasks (tasksPart) to the chats on Codex; Claude's have nothing new.
const cxTasksRev = 11

const codexTasksPrompt = "A task is done by Claude. Only when the user asks for Codex to do it: lunokod task add --codex, with the other options as usual. One added with --after goes to what did the task it continues, unless it says --codex or --claude. The user can also change it on the task's page."

// claudeTasksPrompt is for a chat on Codex begun when Claude wasn't there (hasNote).
const claudeTasksPrompt = "Claude can do a task too. Only when the user asks for Claude to do it: lunokod task add --claude, with the other options as usual."

// tasksOf: a chat's tasks are done by its own agent (the user, Dec 24), and by which others when the user asks for them.
func (c *Chat) tasksOf(h having, names ...string) string {
	s := "A task you add is done by " + agentName(c.meta.Engine) + ", as this chat is."
	var others, flags []string
	for _, n := range names {
		if there := map[string]bool{"Claude": h.Claude, "Codex": h.Codex, "OpenCode": h.OpenCode}[n]; there {
			others, flags = append(others, n), append(flags, "--"+strings.ToLower(n))
		}
	}
	if len(others) == 0 {
		return s
	}
	or := func(l []string) string {
		if len(l) == 1 {
			return l[0]
		}
		return strings.Join(l[:len(l)-1], ", ") + " or " + l[len(l)-1]
	}
	return s + " Only when the user asks for " + or(others) + " to do it: lunokod task add " + or(flags) + ", with the other options as usual. One added with --after goes to what did the task it continues, unless it says who. The user can also change it on the task's page."
}

// cxTasksPrompt goes on from there for a chat on Codex.
const cxTasksPrompt = "When a message has both work and a question, only the work goes into the task: look the question up and answer it here, in the same turn. " + cxHerePrompt + " The lunokod commands work inside the sandbox: run them as they are, without asking for approval."

// openCodeRev brought openCodeTasksPrompt, for the chats on Claude and Codex.
const openCodeRev = 16

const openCodeTasksPrompt = "OpenCode can do a task too, on the user's OpenCode Go subscription. Only when they ask for OpenCode to do it, or for a model of its (DeepSeek, GLM, Kimi): lunokod task add --opencode, with the other options as usual."

// antigravityRev brought antigravityTasksPrompt, for the chats on Claude and Codex.
const antigravityRev = 17

const antigravityTasksPrompt = "Google's Antigravity can do a task too. Only when the user asks for Antigravity or Gemini to do it: lunokod task add --antigravity, with the other options as usual."

// ocTasksPrompt goes on from tasksOf for a chat on OpenCode or Antigravity.
const ocTasksPrompt = "When a message has both work and a question, only the work goes into the task: look the question up and answer it here, in the same turn. The text of a task starts with the user's message about it copied word for word, every detail and remark in it, also what seems unimportant or odd: the session that does the task sees nothing else of this chat. What you found out goes after it." +
	" You may read the code here to answer or to write the task well, but never go on from that to the change itself, however small and clear it is: the moment you're about to edit a file or commit in this chat, add the task instead. The one exception is when the user says to do it right here, in the chat."

// whoPrompt tells who does the tasks the chat adds, and how to have another do one.
func (c *Chat) whoPrompt() string {
	h := c.hasNow()
	return strings.TrimSpace(c.whichAgent(h) + "\n\n" + modelsWords(h))
}

func (c *Chat) whichAgent(h having) string {
	var parts []string
	switch {
	case c.meta.Engine == engineAntigravity:
		return c.tasksOf(h, "Claude", "Codex", "OpenCode") + " " + ocTasksPrompt
	case c.meta.Engine == engineOpenCode:
		parts = append(parts, c.tasksOf(h, "Claude", "Codex"), ocTasksPrompt)
	case c.meta.Engine == engineCodex:
		parts = append(parts, c.tasksOf(h, "Claude"), cxTasksPrompt)
	case h.Codex:
		parts = append(parts, codexTasksPrompt)
	}
	if h.OpenCode && c.meta.Engine != engineOpenCode {
		parts = append(parts, openCodeTasksPrompt)
	}
	if h.Antigravity {
		parts = append(parts, antigravityTasksPrompt)
	}
	return strings.Join(parts, " ")
}

func (c *Chat) tellOpenCode() bool {
	return c.ofProject() && !c.isPlanning() && c.meta.PromptRev < openCodeRev && goTaskModel() != ""
}

func (c *Chat) tellAntigravity() bool {
	return c.ofProject() && !c.isPlanning() && c.meta.PromptRev < antigravityRev && antigravityModel() != ""
}

func (c *Chat) tellCodex() bool {
	return c.ofProject() && !c.isPlanning() && c.meta.PromptRev < codexRev && codexModel() != ""
}

// needsNote tells whether the chat's session has recorded an older prompt.
func (c *Chat) needsNote() bool {
	return c.meta.Started && (c.meta.PromptRev < max(c.ownRev(), foldersRev, stepsRev) || c.tellCodex() || c.tellNoSketches() || c.tellNoFresh() || c.tellEdits() || c.tellAnswers() || c.tellParallel() || c.tellOpenCode() || c.tellAntigravity() || c.tellLinks() || c.tellModels() || c.tellManager() || c.tellSend() || c.tellPlanning() || c.tellCancel() || c.tellManage() || c.tellLine() || c.tellOrder() || c.tellWhole() || c.tellSilent() || c.tellTag() || c.tellLedger() || c.tellName() || c.tellPictures() || c.tellInbox() || c.tellAround() || c.tellLists() || c.tellClean() || c.tellCheck() || c.tellSite() || c.tellSchedules() || c.tellProjectLinks() || c.tellWords() || c.tellKeys() || c.tellLimits() || c.tellSecrets() || c.hasNote() != "")
}

// promptNote is what changed since the prompt the chat knows.
func (c *Chat) promptNote() string {
	var notes []string
	if rev := c.meta.PromptRev; rev < c.ownRev() {
		if rev < 2 {
			notes = append(notes, repliesNote)
		}
		if rev < 3 {
			notes = append(notes, focusNote(c.placePrompt()+c.tasksPart()))
		} else {
			notes = append(notes, focusNote(strings.TrimSpace(c.tasksPart())))
		}
	}
	if c.meta.PromptRev < foldersRev && foldersGuarded {
		notes = append(notes, focusNote(foldersPrompt))
	}
	if c.meta.PromptRev < stepsRev {
		notes = append(notes, focusNote(stepsPrompt))
	}
	if c.tellCodex() && c.meta.PromptRev >= c.ownRev() { // else it's in tasksPart above
		notes = append(notes, focusNote(codexTasksPrompt))
	}
	if c.tellNoSketches() {
		notes = append(notes, focusNote(noSketchesNote))
	}
	if c.tellNoFresh() {
		notes = append(notes, focusNote(noFreshNote))
	}
	if c.meta.PromptRev >= c.ownRev() { // else it's in tasksPart above
		notes = append(notes, c.taskNotes()...)
	}
	if c.tellLinks() {
		notes = append(notes, c.linksNews())
	}
	if c.tellWhole() {
		notes = append(notes, focusNote(wholeNote))
	}
	if c.tellInbox() {
		notes = append(notes, focusNote(inboxNews+c.askingRules()))
	}
	if c.tellAround() {
		notes = append(notes, focusNote(aroundPrompt))
	}
	if c.tellLists() {
		notes = append(notes, focusNote(listPrompt))
	}
	if c.tellClean() {
		notes = append(notes, focusNote(cleanPrompt))
	}
	if c.tellCheck() {
		notes = append(notes, focusNote(checkNews+checkPrompt))
	}
	if c.tellSite() {
		notes = append(notes, focusNote(sitePrompt))
	}
	if c.tellSchedules() {
		notes = append(notes, focusNote(c.scheduleWords()))
	}
	if c.tellProjectLinks() {
		notes = append(notes, focusNote(projectLinkPrompt))
	}
	if c.tellTag() {
		notes = append(notes, focusNote(tagNote))
	}
	if c.tellLedger() {
		notes = append(notes, focusNote(ledgerNews+ledgerPrompt))
	}
	if c.tellName() {
		notes = append(notes, focusNote(nameNote))
	}
	if c.tellPictures() {
		notes = append(notes, focusNote(picturesNews+picturesPrompt))
	}
	if c.tellSecrets() {
		notes = append(notes, focusNote(secretsNews+secretsPrompt))
	}
	if c.tellCommand() {
		notes = append(notes, focusNote(commandNote))
	}
	if s := c.hasNote(); s != "" {
		notes = append(notes, s)
	}
	return strings.Join(notes, "\n\n")
}

// splitReplies takes the quick replies off the end of an answer: the text without them, and the
// replies. A list or a block still being written goes too. QuickReplies.split in the app is the
// same.
func splitReplies(text string) (string, []string) {
	body, raw := splitRaw(text)
	return body, plainReplies(raw)
}

// splitRaw leaves the pictures beside the replies (question_pictures.go).
func splitRaw(text string) (string, []string) {
	if body, r, ok := splitArrows(text); ok {
		return body, r
	}
	return splitBlock(text)
}

// splitArrows takes off a closing list whose every item starts with an arrow.
func splitArrows(text string) (string, []string, bool) {
	var out []string
	found := false
	rest := strings.TrimRight(text, " \n")
	for rest != "" {
		i := strings.LastIndex(rest, "\n") + 1
		l := strings.TrimSpace(rest[i:])
		item := strings.TrimSpace(strings.TrimLeft(l, "-*•"))
		if item == l {
			break // not a list item
		}
		if r, ok := strings.CutPrefix(item, "→"); ok {
			found = true
			if r = strings.TrimSpace(r); r != "" {
				out = append([]string{r}, out...)
			}
		} else if item != "" || found {
			break // an item without an arrow (a bare "-" at the end is one being written)
		}
		rest = strings.TrimRight(rest[:i], " \n")
	}
	// Inside a code block it's an example.
	if !found || strings.Count("\n"+rest, "\n```")%2 == 1 {
		return text, nil, false
	}
	return rest, out, true
}

// splitBlock takes off a trailing ```replies block, the format until Dec 22.
func splitBlock(text string) (string, []string) {
	i := strings.LastIndex(text, "```replies")
	if i < 0 || (i > 0 && text[i-1] != '\n') {
		return text, nil
	}
	rest := text[i+len("```replies"):]
	if end := strings.Index(rest, "```"); end >= 0 {
		if strings.TrimSpace(rest[end+3:]) != "" {
			return text, nil // something after it: not ours
		}
		rest = rest[:end]
	}
	var out []string
	for _, l := range strings.Split(rest, "\n") {
		if l = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "-*•")); l != "" {
			out = append(out, l)
		}
	}
	return strings.TrimRight(text[:i], " \n"), out
}
