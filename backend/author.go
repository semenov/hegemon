package main

import (
	"slices"
	"strings"
)

// Who wrote it (hgm-bhm8v2; the user, Dec 27: "it has to be seen everywhere who wrote what, where it's my words, where the agent's
// that does the task, where the project manager's… now it gets mixed up"). The server knows it by where the words came in: from an
// app that's the user's, or from an agent's command, whose session it knows. What a text says of itself doesn't count, so nobody signs
// as the user. Of what was saved before that and can't be told, the author is unknown, and the app says so.
//
// Words of the user's that a chat passes on are the chat's, with theirs as a quote in it ("> ").
type Author struct {
	Kind   string `json:"kind"`
	Name   string `json:"name,omitempty"`   // the project's, the program's, the other task's
	Engine string `json:"engine,omitempty"` // of an agent: "claude", "codex", "opencode", "antigravity"
	Key    string `json:"key,omitempty"`    // task: which
	Member string `json:"member,omitempty"` // user: who of them (members.go); of an agent that passes on their words, whose; none: not known
}

const (
	auUser    = "user"
	auAgent   = "agent"   // the one that does the task
	auChat    = "chat"    // the project's chat, its manager
	auTopic   = "topic"   // a topic's agent
	auHQ      = "hq"      // the chat over all the projects
	auTask    = "task"    // another task
	auProject = "project" // another project's chat
	auProgram = "program"
	auApp     = "app"
	auUnknown = "unknown"
)

func agentAuthor(engine string) Author {
	if engine == "" || engine == "here" {
		engine = "claude"
	}
	return Author{Kind: auAgent, Engine: engine}
}

// chatAuthor is the chat's own agent. Caller holds c.mu.
func (c *Chat) chatAuthor() Author {
	a := Author{Kind: auChat, Name: c.name(), Engine: agentAuthor(c.meta.Engine).Engine}
	switch {
	case c.isPlanning():
		a.Kind, a.Name = auHQ, ""
	case c.isTopic():
		a.Kind, a.Name = auTopic, ""
	case c.isRoom():
		a = agentAuthor(c.meta.Engine)
	}
	return a
}

// author of a message in a chat that the user didn't write; nil for theirs. Caller holds the chat's mu, or has the item alone.
func (it *Item) author() *Author {
	if it.Kind != "user" || it.byUser() && it.From == "" {
		return nil
	}
	from := it.From
	switch {
	case newsItem(it.ID):
		if len(it.News) == 1 && it.News[0].What == newsSaid {
			return &Author{Kind: auProgram, Name: it.News[0].Title}
		}
		return &Author{Kind: auApp}
	case from == "" || from == fromList:
		return nil
	case from == fromTasks || appSaid(from):
		return &Author{Kind: auApp}
	case ofPlanning(from):
		return &Author{Kind: auHQ}
	case strings.HasPrefix(it.ID, "u-"+askItem), strings.HasPrefix(it.ID, "u-"+replyItem):
		id := strings.TrimPrefix(strings.TrimPrefix(it.ID, "u-"+askItem), "u-"+replyItem)
		if l, ok := linkByID(id); ok {
			side := l.From
			if strings.HasPrefix(it.ID, "u-"+replyItem) {
				side = l.To
			}
			if side.Key != "" {
				return &Author{Kind: auTask, Name: side.Name, Key: side.Key}
			}
			return &Author{Kind: auProject, Name: side.Name}
		}
		return &Author{Kind: auProject}
	}
	if s, ok := strings.CutPrefix(from, "Message from "); ok { // a program's, by the server's own word
		return &Author{Kind: auProgram, Name: s}
	}
	for _, p := range []string{"Moved from ", "From the topic "} {
		if s, ok := strings.CutPrefix(from, p); ok {
			return &Author{Kind: auProject, Name: s}
		}
	}
	return &Author{Kind: auApp}
}

// signed is the item with its author, for an app; what's kept has none, so nothing old can be wrong.
func (it *Item) signed() *Item {
	by := it.author()
	if by == nil {
		return it
	}
	cp := *it
	cp.By = by
	return &cp
}

func signedAll(items []*Item) []*Item {
	if !slices.ContainsFunc(items, func(it *Item) bool { return it.Kind == "user" && it.From != "" }) {
		return items
	}
	out := make([]*Item, len(items))
	for i, it := range items {
		out[i] = it.signed()
	}
	return out
}

// author of a line of a task's history. engine: of the run it stands in.
func (e TaskEvent) author(t *Todo, engine string) Author {
	if e.By != nil {
		return *e.By
	}
	who := func(s string) Author {
		switch s {
		case byChat:
			return Author{Kind: auChat}
		case byPlanning, planningName, "HQ":
			return Author{Kind: auHQ}
		case "":
			return Author{Kind: auUser}
		}
		return Author{Kind: auProject, Name: s}
	}
	switch e.Kind {
	case evAdded:
		switch e.Text {
		case "":
			return Author{Kind: auUser}
		case "chat":
			return Author{Kind: auChat}
		case byPlanning:
			return Author{Kind: auHQ}
		case "script":
			return Author{Kind: auProgram, Name: e.Who}
		case bySchedule:
			return Author{Kind: auApp}
		}
		if e.Who != "" {
			return Author{Kind: auProject, Name: e.Who}
		}
		return Author{Kind: auTask}
	case evStep, evAsked, evDone, evReplied, evNeeds, evInquired, evWaits, evRuns:
		return agentAuthor(engine)
	case evSaid:
		return Author{Kind: auUser} // only the app's own page brings these
	case evUndone, evReturned:
		if e.Who == byAgent {
			return agentAuthor(engine)
		}
		return Author{Kind: auUser}
	case evReview:
		if slices.Contains([]string{reqSent, reqOpen, "update", reqOver}, e.Who) {
			return Author{Kind: auUser}
		}
		return Author{Kind: auApp}
	case evSorted:
		return Author{Kind: auChat}
	case evStopped, evMoved, evCancelled, evRestored, evFreed, evLine:
		return who(e.Who)
	case evPassed:
		if e.Who == "" {
			return Author{Kind: auUnknown}
		}
		return who(e.Who)
	case evAnswered, evEdited: // from before the author was kept: the user's in the app, or passed on by a chat
		return Author{Kind: auUnknown}
	case evHeard:
		return Author{Kind: auProject, Name: e.Who}
	}
	return Author{Kind: auApp}
}
