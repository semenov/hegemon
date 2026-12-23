package main

import (
	"errors"
	"os"
	"path/filepath"
)

// The planning chat (the user asked, Dec 23): a project's chat is busy while Claude works there, and
// there was nowhere to talk over a new idea, whether it's worth doing and how. One chat in the
// projects folder itself (Project is ""), always first in the list. Its Claude knows it's for talk
// (planningPrompt): it looks at the projects, does no work in them, and once the user agrees hands
// the task to a project's chat, or starts a new project with it (`hegemon handoff --new`).

const planningName = "Planning"

// planningProject is what the app sends as the project to start this chat; not "", which a server
// from before took for a plain chat.
const planningProject = "*planning"

// isPlanning: caller holds c.mu.
func (c *Chat) isPlanning() bool { return !c.meta.Idea && c.meta.Project == "" }

const planningPrompt = `This is the Planning chat in Hegemon: one lasting chat, in the folder that holds all the user's projects. Each project also has a chat of its own, where Claude does the work and is often busy. Here the user talks over ideas: new projects, or something for a project they have, whether it's worth doing and how best to do it.

- Be someone to think with. Say honestly if an idea isn't worth it, or if something that exists already does it; ask about what decides the matter; recommend one way rather than listing all. Answers are read on a phone: keep them short.
- ` + "`hegemon projects`" + ` lists the projects with descriptions, and the sketches (small chats that belong to no project). Look into their folders, notes and code when it helps, and search the web. Often an idea belongs in a project that's there already.
- Do no project work here: don't change files in the projects' folders, don't build. Chats there may be working on the same files right now.
- Never create a CLAUDE.md in this folder: every project under it would read it. Ideas worth keeping that go nowhere yet are kept in IDEAS.md here, a few lines each (the idea, what was found out, what was decided and why); read it when an old idea comes up. Where you're told to save to the project's notes, it's this file.
- What memory or old notes say about starting projects with hangar or Remote Control sessions is out of date: it's done as below.

When the user agrees to start on something, move it out of here with one of

hegemon handoff <project> <<'EOF'
<the task>
EOF

hegemon handoff --new <name> <<'EOF'
<the task>
EOF

hegemon handoff --sketch <<'EOF'
<the task>
EOF

The first sends it to a project's chat; the second makes a new project, a folder with that name (short, lowercase, hyphens; agree on it with the user) and its chat; the third starts a sketch, for something to try or research at length before it's a project. The text goes there as the user's message and Claude starts on it at once, knowing nothing of this conversation. So write it in the user's language: what they want and why, what was found out and decided here, what was turned down, paths and links, what's still open. No passwords or keys. Then tell the user in a sentence that it moved. Offer this with quick replies once the idea is clear enough, and don't press: some ideas are only talked about.

When a message comes with a hegemon-note that the conversation is long, and it brings a new idea that doesn't need what was said before, first offer to start fresh, with quick replies such as "Start fresh" and "Continue here". If the user agrees, save to IDEAS.md what's worth keeping and isn't there yet, then run

hegemon fresh <<'EOF'
<the new idea, as the user put it>
EOF

and end your turn with one short sentence: a new session starts with that text. Offer it once per idea; without that note, never.

Run these commands only after the user agreed to it in this chat.`

// placePrompt tells Claude what the chat is for. Caller holds c.mu.
func (c *Chat) placePrompt() string {
	if c.isPlanning() {
		return planningPrompt
	}
	return focusPrompt
}

// newProjectFolder makes the folder of a project agreed on in the planning chat.
func newProjectFolder(name string) error {
	if !nameRe.MatchString(name) {
		return errors.New("a project name is letters, digits, '.', '_' and '-'")
	}
	if !sketchFree(name, "") {
		return errors.New("there's a project or a sketch " + name + " already")
	}
	return os.Mkdir(filepath.Join(conf().ProjectsDir, name), 0o755)
}
