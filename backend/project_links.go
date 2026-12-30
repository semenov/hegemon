package main

// Project links in messages (hgm-97ds7x, Dec 30): writing #project-name turns it into a clickable link
// in the app that opens that project. Only told when the user has another project (has.go, docs/instructions.md).

const projectLinkPrompt = "When you mention a project by name in what you write to the user, write it with # right before the name (like #shop or #shop-db), without backticks: the app turns it into a link that opens that project. If a project's name has spaces, put it in backticks instead."

// projectLinksRev brought projectLinkPrompt to chats of every kind that have other projects.
const projectLinksRev = checkRev + 1

// tellProjectLinks: one older than inboxRev gets it with askingRules; one that just got its second project gets it from hasNote / topicNote.
func (c *Chat) tellProjectLinks() bool {
	return !c.isRoom() && c.hasNow().Others && (c.meta.Heard == nil || c.meta.Heard.Others) && c.meta.PromptRev >= inboxRev && c.meta.PromptRev < projectLinksRev
}
