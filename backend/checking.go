package main

// Finished work isn't handed to the user to check (the user, Dec 29: "if something doesn't work, I'll tell you; I don't want to check everything
// myself", and of being told who should look at what: "I'll sort out myself who has to check what"). Our own texts had led to it: "install it
// and try … let me know", "It works", "Still broken", a report's "what to check". docs/instructions.md, Who checks.

const checkPrompt = `Checking is yours, not the user's. Check your work yourself, by every means you have. What you couldn't check, say once, briefly, as a fact ("not tried on a real iPhone"), and leave it at that: no request, and no "worth checking" either. Once work is done, installed or deployed, it's finished: don't ask the user whether it works, don't ask them to open, try or look at it, and don't say who else should; if something is broken, they'll write. The one exception is a check only a person can make, without which you can't go on or a dangerous mistake would stay unnoticed: then a single request, with why it's needed. If the user asks how to check something, tell them.`

// checkTask is that for a task, in the three rules.
const checkTask = checkPrompt + ` So a check of finished work is no reason to report a task as blocked, and a report has no part on what to try or look at.`

// checkNews goes before it in a chat whose instructions still have the old examples.
const checkNews = "This goes before what you were told earlier about requests to install, try or check something.\n\n"

// checkRev brought checkPrompt to chats of every kind; a task's rules come with it (rulesFor).
const checkRev = wordsRev + 1

// tellCheck: one older than inboxRev gets it with askingRules.
func (c *Chat) tellCheck() bool {
	return !c.isRoom() && c.meta.PromptRev >= inboxRev && c.meta.PromptRev < checkRev
}
