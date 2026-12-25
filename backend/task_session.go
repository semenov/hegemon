package main

import (
	"encoding/json"
	"slices"
	"strings"
)

// A task's page shows what its runs came to: the commits, and its conversation, opened as a chat
// (the user, Dec 23, step 2 of the plan). That's its room (rooms.go), which the app opens like any
// chat. What's here is for tasks from before rooms, done in the project's chat: each "fresh" item
// names the Claude session that begins there, so the task's part is found by its sessions' ids.

// TaskWork is a task's runs as its page shows them.
type TaskWork struct {
	Parts   []WorkPart `json:"parts,omitempty"`
	Spent   int64      `json:"spent,omitempty"` // ms, all the runs
	Session bool       `json:"session,omitempty"`
}

// WorkPart is a repository's commits, the first ones first; with Branch, those left on that branch.
type WorkPart struct {
	Repo    string   `json:"repo,omitempty"` // "" for the project's folder itself
	Branch  string   `json:"branch,omitempty"`
	Commits []Commit `json:"commits"`
	More    int      `json:"more,omitempty"` // older ones left out
}

const maxCommits = 20 // of a part, on the page

func (t Todo) work() *TaskWork {
	w := TaskWork{Session: t.Room != "" || t.Running || len(t.sessions()) > 0}
	add := func(repo, branch string, latestFirst []Commit) {
		if len(latestFirst) == 0 {
			return
		}
		p := WorkPart{Repo: repo, Branch: branch}
		if repo == "." {
			p.Repo = ""
		}
		n := min(len(latestFirst), maxCommits)
		p.More = len(latestFirst) - n
		for _, c := range slices.Backward(latestFirst[:n]) {
			p.Commits = append(p.Commits, Commit{Hash: c.Hash, Subject: clip(c.Subject, 160)})
		}
		w.Parts = append(w.Parts, p)
	}
	var repos []string
	commits := map[string][]Commit{}
	for _, r := range slices.Backward(t.Runs) {
		if r.Ended > 0 {
			w.Spent += r.Ended - r.Started
		}
		for _, p := range r.Repos {
			if !slices.Contains(repos, p.Path) {
				repos = append(repos, p.Path)
			}
			for _, c := range p.Commits {
				if !slices.Contains(commits[p.Path], c) {
					commits[p.Path] = append(commits[p.Path], c)
				}
			}
		}
	}
	slices.Sort(repos)
	for _, p := range repos {
		add(p, "", commits[p])
	}
	// As the last finished run left them: the next one may have merged a branch.
	for _, r := range slices.Backward(t.Runs) {
		if r.Ended == 0 {
			continue
		}
		for _, p := range r.Repos {
			for _, b := range p.Unfinished {
				add(p.Path, b.Name, b.Commits)
			}
		}
		break
	}
	if len(w.Parts) == 0 && w.Spent == 0 && !w.Session {
		return nil
	}
	return &w
}

// sessions is the Claude sessions the task was worked on in; more than one if it began again.
func (t Todo) sessions() []string {
	var out []string
	for _, r := range t.Runs {
		if r.Session != "" && !slices.Contains(out, r.Session) {
			out = append(out, r.Session)
		}
	}
	if t.Session != nil && !slices.Contains(out, t.Session.ID) {
		out = append(out, t.Session.ID)
	}
	return out
}

// sessionItems is what was said in these sessions, and whether the chat is in one now. Caller holds c.mu.
func (c *Chat) sessionItems(ids []string) (out []*Item, active bool) {
	in := slices.Contains(ids, c.meta.ID) // the first session has the chat's own id
	for _, it := range c.whole() {
		if it.Kind == "fresh" {
			if in = it.Session != "" && slices.Contains(ids, it.Session); !in || len(out) == 0 {
				continue // where the whole of it begins needs no mark
			}
		}
		if in && !strings.HasPrefix(it.ID, "auto-") { // auto mode's summary is the chat's
			out = append(out, it)
		}
	}
	return out, in
}

// taskConversation: GET /api/chats/:id/session?todo=&before=: the task's part of the chat, as much
// as fits a frame; before an item the app has, if given.
func taskConversation(id, todo, before string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	var t Todo
	if i := c.todoAt(todo); i >= 0 {
		t = c.todos[i]
	} else if i := slices.IndexFunc(c.doneTodos, func(t Todo) bool { return t.ID == todo }); i >= 0 {
		t = c.doneTodos[i]
	} else {
		return 404, errBody("No such task")
	}
	if r := getChat(t.Room); r != nil { // an app from before rooms asks here
		r.mu.Lock()
		defer r.mu.Unlock()
		items := []Item{} // copies: it goes on changing
		for _, it := range r.items[max(0, len(r.items)-200):] {
			items = append(items, *it)
		}
		return 200, map[string]any{"items": items, "earlier": 0, "sessions": []string{}, "active": false,
			"seq": c.seq, "state": r.stateCopy()}
	}
	ids := t.sessions()
	if t.Running && !slices.Contains(ids, c.session()) { // known to the task when the run ends
		ids = append(ids, c.session())
	}
	all, active := c.sessionItems(ids)
	if before != "" {
		i := slices.IndexFunc(all, func(it *Item) bool { return it.ID == before })
		if i < 0 {
			return 404, errBody("No such message")
		}
		all = all[:i]
	}
	items := all
	for {
		data, _ := json.Marshal(items)
		if len(data) < 6<<20 || len(items) <= 20 {
			break
		}
		items = items[len(items)/3:]
	}
	if items == nil {
		items = []*Item{}
	}
	return 200, map[string]any{"items": items, "earlier": countMessages(all[:len(all)-len(items)]),
		"sessions": ids, "active": active, "seq": c.seq, "state": c.stateCopy()}
}

// backfillSessions: "fresh" items from before Dec 23 don't name their session; the last one's is
// the chat's own now.
func backfillSessions() {
	for _, c := range chats {
		for _, it := range slices.Backward(c.items) {
			if it.Kind == "fresh" {
				if it.Session == "" {
					it.Session = c.session()
				}
				break
			}
		}
	}
}
