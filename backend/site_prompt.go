package main

// What the agents are told of sites (site.go). Most of what they make to be looked at was linked as localhost or not at all, and the server
// behind it was gone by the time the user came: cleaning up is what they're told to do. And a picture in a report was shown by the app for
// long, while nobody had told the agents (docs/instructions.md).
const sitePrompt = `Made or changed a page or a site? Your message or report about it must have a link that opens it: the user looks at it on their phone, by one tap, inside the app. A page that needs no server: [<what it is>](path/to/page.html), its path in the project. One that needs a server: before you report, run from its folder hegemon site --port <port> -- <the command that serves it on that port>. That tries the command, stops it again and notes it for the app, which starts it when the user opens [<what it is>](http://localhost:<port>/); so leave no server running for them. Only the project's own ports open so, no others on this ` + computer + `. After a visible change also show it, if you have a picture of it or can easily take one: ![<what's seen>](path to the picture). One is enough, and it isn't worth installing anything for.`

// siteRev brought it to the chats that go on; a task's rules come with it (rulesFor).
const siteRev = tagRev + 1

func (c *Chat) hasSites() bool { return !c.isRoom() && c.meta.Project != "" }

// tellSite: one older than inboxRev gets it with askingRules.
func (c *Chat) tellSite() bool {
	return c.hasSites() && c.meta.PromptRev >= inboxRev && c.meta.PromptRev < siteRev
}
