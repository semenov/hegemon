package main

// What the instructions say only to those it's about (the user, Dec 25: "I have some 150 projects there, and others may have
// 1, 2, 3, in no way connected"): of other projects where there's another one, of an agent where it's installed and signed
// in, of OpenRouter where there's a key. OpenCode and Antigravity get their instructions anew with each change; what a session
// of Claude's or Codex's began with stays (promptRev), so a chat remembers what it has heard of (ChatMeta.Heard), and
// is told once of what has come since. Of what has gone it's told nothing: the commands say so themselves, and an agent signed
// out for an hour would be announced twice. What may be written into the instructions at all: docs/instructions.md.

import (
	"slices"
	"strings"
)

type having struct {
	Others      bool `json:"others,omitempty"` // projects beside this one
	Claude      bool `json:"claude,omitempty"`
	Codex       bool `json:"codex,omitempty"`
	OpenCode    bool `json:"opencode,omitempty"` // with a plan its tasks can go on
	Antigravity bool `json:"antigravity,omitempty"`
}

// hasNow: caller holds c.mu.
func (c *Chat) hasNow() having {
	h := having{
		Others:      otherProjects(c.meta.Project),
		Claude:      agentHere(agentClaude),
		Codex:       codexModel() != "" && agentHere(engineCodex),
		OpenCode:    goTaskModel() != "" && agentHere(engineOpenCode),
		Antigravity: antigravityModel() != "" && agentHere(engineAntigravity),
	}
	switch c.meta.Engine { // it's here: it reads this
	case engineCodex:
		h.Codex = true
	case engineOpenCode:
		h.OpenCode = true
	case engineAntigravity:
		h.Antigravity = true
	default:
		h.Claude = true
	}
	return h
}

// agentHere: as far as is known; an agent not asked yet counts as here.
func agentHere(agent string) bool {
	switch stateOf(agent) {
	case agentAbsent, agentOut, agentClosed:
		return false
	}
	return true
}

// otherProjects: there's a project beside this one, not archived.
func otherProjects(but string) bool {
	return slices.ContainsFunc(allProjects(), func(p projectAt) bool { return p.Name != but && !getFolder(p.Name).Archived })
}

func (h having) several() bool {
	n := 0
	for _, there := range []bool{h.Claude, h.Codex, h.OpenCode, h.Antigravity} {
		if there {
			n++
		}
	}
	return n > 1
}

// and is what a session knows that knew h and is told of now.
func (h having) and(now having) *having {
	return &having{h.Others || now.Others, h.Claude || now.Claude, h.Codex || now.Codex, h.OpenCode || now.OpenCode, h.Antigravity || now.Antigravity}
}

// hears is what the chat's session knows of once it has had the next message. One from before this was counted has heard of
// other projects, and of the agents there were. Caller holds c.mu.
func (c *Chat) hears() *having {
	now := c.hasNow()
	if c.meta.Heard == nil {
		now.Others = true
		return &now
	}
	return c.meta.Heard.and(now)
}

// promptHeard is what the running Claude's system prompt speaks of: a session begun or compacted in it knows that, and
// nothing told since. Caller holds c.mu.
func (c *Chat) promptHeard() *having {
	if c.proc == nil {
		return nil
	}
	return c.proc.heard
}

// hasNote tells a session that goes on of what has come since it began, "" if nothing has. Caller holds c.mu.
func (c *Chat) hasNote() string {
	if c.isTopic() {
		return c.topicNote()
	}
	if c.isRoom() || c.isPlanning() || c.meta.Heard == nil {
		return ""
	}
	was, now := *c.meta.Heard, c.hasNow()
	var parts []string
	if now.Others && !was.Others {
		parts = append(parts, "This isn't the user's only project any more.", focusPrompt)
		parts = append(parts, agreedPrompt, managerOthers, wordsOthers, projectLinkPrompt)
	}
	for _, a := range []struct {
		was, now bool
		text     string
	}{{was.Claude, now.Claude, claudeTasksPrompt}, {was.Codex, now.Codex, codexTasksPrompt},
		{was.OpenCode, now.OpenCode, openCodeTasksPrompt}, {was.Antigravity, now.Antigravity, antigravityTasksPrompt}} {
		if a.now && !a.was {
			parts = append(parts, a.text)
		}
	}
	if now.several() && !was.several() {
		parts = append(parts, modelsWords(now))
	}
	if len(parts) == 0 {
		return ""
	}
	return focusNote(strings.Join(parts, "\n\n"))
}

// ---- the texts that go by it: pairs of what's in the whole one, and what comes in its place. TestInstructionsFit checks
// that all of them are still found. ----

func swapped(text string, pairs []string) string { return strings.NewReplacer(pairs...).Replace(text) }

func managerWords(h having) string {
	words := "\n\n" + appWords(h)
	if h.Others {
		return managerPrompt + "\n" + managerOthers + words
	}
	return swapped(managerPrompt, managerAlone) + words
}

var managerAlone = []string{
	"gets done; and for its dealings with other projects.", "gets done.",
	"has failed, was stopped, or asks something of another project.", "has failed, or was stopped.",
	" other projects' tasks;", "",
}

func agreedWords(h having) string {
	if h.Others {
		return agreedPrompt
	}
	return swapped(agreedPrompt, agreedAlone)
}

var agreedAlone = []string{
	"A task can have work done in other projects by itself: it asks for a task there, waits, and goes on. So what the user wants finished", "What the user wants finished",
	"(say, a site put online, for which two other projects have to change something)", "(say, a site put online)",
}

// modelsWords: how a model is named for a task. With one agent only its own are spoken of.
func modelsWords(h having) string {
	s := modelsPrompt
	if !h.several() {
		s = swapped(s, modelsOfOne)
	}
	if openrouterKey() != "" {
		s += modelsPaid
	}
	return s
}

var modelsOfOne = []string{
	`("let Carbon do it", "on Opus, high")`, `("on the quickest one", "think harder")`,
	"lists the models of every agent and their levels", "lists the models and their levels",
	` ("карбон" is Carbon)`, "",
	` ("Luna" is GPT-6 Luna, not GPT-5.6 Luna)`, "",
	"with --model, --effort or the agent's flag (hegemon models has them), or --as-chat", "with --model or --effort, or --as-chat",
	"Name an agent, a model or a level", "Name a model or a level",
	`("the cleverest of Antigravity's")`, `("the cleverest")`,
}

// linksWords is the part of a task's rules on getting what's needed from elsewhere.
func linksWords(alone bool) string {
	if alone {
		return linksAlone
	}
	return linksPrompt + "\n- " + projectLinkPrompt
}

// foldersWords is foldersPrompt for this project's chat. Caller holds c.mu.
func (c *Chat) foldersWords() string {
	s := foldersWords()
	if dir := c.mainDir(); s != "" && isConnected(c.meta.Project) && guardedFolder(dir) {
		s += " This project itself is in one of these, " + tildePath(dir) + ": that folder is open to you."
	}
	return s
}

// foldersWords is foldersPrompt for where this user keeps the projects.
func foldersWords() string {
	s := inProjects(foldersPrompt)
	if dir := conf().ProjectsDir; s != "" && guardedFolder(dir) {
		s += " The user keeps the projects themselves in one of these, " + tildePath(dir) + ": that folder is open to you."
	}
	return s
}

func inProjects(text string) string {
	at := ", " + tildePath(conf().ProjectsDir)
	if wholeHome(conf().ProjectsDir, "/") { // not to be searched itself
		at = ""
	}
	return strings.ReplaceAll(text, "{projects}", at)
}

// guardedFolder: the system asks before a program opens it.
func guardedFolder(dir string) bool {
	in := tildePath(dir)
	for _, f := range guardedFolders {
		if in == f || strings.HasPrefix(in, f+"/") {
			return true
		}
	}
	return false
}
