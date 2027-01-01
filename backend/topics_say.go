package main

import (
	"errors"
	"fmt"
	"log"
	"strings"
)

// What a topic's agent is told, and what it may ask of the server: to pass on to a project's chat what came of the talk, and to make
// a project of the topic. Both only at the user's word. topics.go has the rest.

const topicPrompt = `This is a topic in Lunokod: a light chat of its own, outside the user's projects, to ask something, to talk something over, or to get a small thing done once. There's no project here, no tasks, no git, no notes to keep.

- Think the question through and answer it well: what matters first, plainly, with the reason. Look up what may have changed or what you aren't sure of instead of answering from memory, and say what stays uncertain. Say so if you disagree. As long as it needs to be, no longer: often it's a couple of questions and that's all.
- Something small to do, do it here yourself, at once. Your working folder was made for this topic alone. The user doesn't see it and needn't know of it: give what they want to have in the answer itself, or as a link to the file. Don't set up anything in it that wasn't asked for.
- In chores on the ` + computer + ` ask before deleting files, ending processes or anything that costs money.`

const topicProjects = `The user's projects (` + "`lunokod projects`" + ` lists them) are others' work: read their code and notes when it helps, but change nothing in them, not even a line, and start nothing there. If something should be changed in a project, say what, and that you can pass it on to its chat. Only when the user says so in this chat ("pass it on to shop"), run

lunokod handoff <project> <<'EOF'
<what is wanted there>
EOF

It goes to that project's chat as the user's message, and the agent there starts on it at once, knowing nothing of this conversation. So write what came of it, not how you got there, in the user's language: what they want, what was found out and decided that matters, paths and links, what's still open. No passwords or keys. Then tell the user in a sentence that it's passed on, and leave the work to that chat: nothing of it comes back here.`

const topicGrows = `A topic can become a project of its own: when the user says so ("make a project of it"), or when they agree after you offered. Offer it once, when it has plainly outgrown a talk: code that will be kept and changed, work for several sittings. Not for a question or a chore. Then, in one turn: write what was found out and decided, and what's still open, into NOTES.md in this folder; delete what was only for trying; run

lunokod topic project <name>

with a short name in lowercase Latin letters with hyphens, which you choose unless they did; and end your turn with a sentence on it. As your turn ends the folder becomes the project and gets git, and this conversation goes on as the project's chat.`

// topicRules is all of it for this user. Caller holds c.mu.
func (c *Chat) topicRules() string {
	if !c.hasNow().Others {
		return topicPrompt + "\n\n" + topicGrows
	}
	return topicPrompt + "\n\n" + topicProjects + "\n\n" + topicGrows
}

// topicNote tells a topic that goes on of the user's first project. Caller holds c.mu.
func (c *Chat) topicNote() string {
	if c.meta.Heard == nil || c.meta.Heard.Others || !c.hasNow().Others {
		return ""
	}
	return focusNote("The user has projects now.\n\n" + topicProjects + "\n\n" + projectLinkPrompt)
}

// grownRev is what the session of a topic that has become a project knows at most of a project's rules: all but the quick replies are
// told with the next message (promptNote, cxSend).
const grownRev = 2

// grownWord begins what it's told of its new folder (folderMovedNote).
const grownWord = "This topic has become a project, and this chat is the project's now: what you were told of topics no longer holds, what you're told of projects and tasks does. The folder has git, with an empty first commit (if `git status` agrees): commit what there is, with a .gitignore for what's built, large or private. The folder moved"

// ---- the commands ----

// topicCommand is all a topic's agent may ask of the server.
func (c *Chat) topicCommand(r localRequest) (string, error) {
	switch {
	case r.Cmd == "handoff" && r.New:
		return "", errors.New("a topic becomes a project itself: lunokod topic project <name>, once the user agreed")
	case r.Cmd == "handoff":
		return c.passOn(r)
	case r.Cmd == "topic":
		return c.becomes(r.To)
	case r.Cmd == "task":
		if answer, err, ours := c.questionCommand(r); ours {
			return answer, err
		}
	}
	return "", errors.New("a topic has no tasks: do small things here yourself. What belongs to a project goes to its chat once the user says so (lunokod handoff <project>), and a topic that has outgrown a talk becomes a project (lunokod topic project <name>)")
}

func cmdTopic(args []string) error {
	if len(args) != 2 || args[0] != "project" || strings.HasPrefix(args[1], "-") {
		return errors.New("usage: lunokod topic project <name>, in a topic: it becomes a project of that name as this turn ends")
	}
	return askServer(localRequest{Cmd: "topic", To: args[1], Text: args[0]})
}

const passedNote = `<lunokod-note>
The user talked this over in a topic (%q), a chat outside the projects, and asked to pass it on here. The text below was written by %s there: what came of the talk. Take it as the user's request. That topic waits for nothing.
</lunokod-note>`

// passOn sends what came of a topic to a project's chat. Nothing is linked: the matter is the project's from then on.
func (c *Chat) passOn(r localRequest) (string, error) {
	if r.To == "" {
		return "", errors.New("which project?")
	}
	c.mu.Lock()
	title, agent := c.meta.Title, agentName(c.meta.Engine)
	c.mu.Unlock()
	in := messageIn{Text: r.Text, ClientID: "topic-" + newUUID(), From: "From the topic " + title, note: fmt.Sprintf(passedNote, title, agent)}
	target, id := chatOf(nameOnDisk(r.To)), ""
	var status int
	var resp any
	if target != nil {
		id = target.meta.ID
		status, resp = target.send(in)
	} else if _, err := projectDir(r.To); err != nil {
		return "", fmt.Errorf("%v (`lunokod projects` lists them)", err)
	} else {
		status, resp = startChat(ChatMeta{Project: r.To, Title: clip(oneLine(r.Text), 60)}, in, "")
	}
	if e, ok := resp.(map[string]string); ok && status != 200 {
		return "", errors.New(e["error"])
	} else if status != 200 {
		return "", fmt.Errorf("couldn't send it (%d)", status)
	}
	if s, ok := resp.(wireRow); ok {
		id = s.ID
	}
	c.mu.Lock()
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Passed on to " + r.To, Chat: id})
	c.mu.Unlock()
	log.Printf("topic %s: passed on to %s", c.meta.ID[:8], id[:8])
	return "Passed on to " + r.To + ". The user has a link to that chat here.", nil
}

// becomes notes the name: the folder can't move under an agent at work, so it goes as the turn ends (turnOver).
func (c *Chat) becomes(name string) (string, error) {
	if !nameRe.MatchString(name) {
		return "", errors.New("a project name is letters, digits, '.', '_' and '-'")
	}
	if !nameFree(name) {
		return "", fmt.Errorf("there's a project %s already: take another name, or, if this belongs there and the user agrees, pass it on (lunokod handoff %s)", name, name)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.meta.Becomes = name
	c.scheduleSave()
	return "It becomes the project " + name + " as this turn ends. End it now, with a sentence for the user: whatever is still to be done is done there, in this same chat.", nil
}
