package main

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The feed (the user, Dec 25: "what tasks were created, what happened... for all projects at once"): what the tasks'
// timelines have, of all projects together, the latest first, and the projects as they came. Nothing of its own is kept:
// so it had all of the past from its first day.

// feedPage is how many rows go at once.
const feedPage = 50

// feedFold: what follows this soon is one thing with what it follows (added and begun at once, answered and gone on).
const feedFold = 2 * time.Minute

// feedRow is one thing that happened. The kinds are TaskEvent's added, started, asked, failed, answered, done, reopened,
// cancelled and restored, and "project".
type feedRow struct {
	ID      string `json:"id"`
	At      int64  `json:"at"` // unix ms
	Kind    string `json:"kind"`
	Text    string `json:"text,omitempty"`  // the question, what broke, the answer, the report's beginning; added: by whom, as in the event; started: the agent
	Who     string `json:"who,omitempty"`   // added: the other project or the program; cancelled: by whom (cancel.go)
	Began   bool   `json:"began,omitempty"` // added: and was begun at once
	Again   bool   `json:"again,omitempty"` // started: not for the first time
	Chat    string `json:"chat,omitempty"`  // the project's; none if that's deleted
	Project string `json:"project"`
	Task    string `json:"task,omitempty"`
	Key     string `json:"key,omitempty"`
	Title   string `json:"title,omitempty"`
}

// shownProject is a project as the app shows it.
type shownProject struct {
	name, chat string
	created    int64
	planning   bool
}

// shownProjects is those with a chat, by folderKey.
func shownProjects() map[string]shownProject {
	out := map[string]shownProject{}
	for _, c := range allChats() {
		if !c.isRoom() {
			at := seen(c, "project", func() (p struct {
				key string
				shownProject
			}) {
				p.key, p.shownProject = c.folderKey(), shownProject{c.name(), c.meta.ID, c.meta.Created.UnixMilli(), c.isPlanning()}
				return p
			})
			if at.chat != "" {
				out[at.key] = at.shownProject
			}
		}
	}
	return out
}

// projectOf is the task's project, by its folder's name if its chat was deleted.
func projectOf(t *storedTask, all map[string]shownProject) shownProject {
	p, ok := all[t.Project]
	if !ok {
		p.name = path.Base(t.Project)
		if t.Project == "" {
			p.name = planningName
		}
	}
	return p
}

// feedTasks is the tasks the feed tells of. They are only to read, as doneTasks'.
func feedTasks() []*storedTask {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	out := make([]*storedTask, 0, len(taskStore.byID))
	for _, t := range taskStore.byID {
		if t.Status != stChat && !strings.HasPrefix(t.Project, "trash/") && len(t.Events) > 0 {
			out = append(out, t)
		}
	}
	return out
}

// feedOf is what of a task's timeline is news, the earliest first: not the steps, nor what goes on between agents.
func feedOf(t *storedTask, p shownProject) []feedRow {
	var out []feedRow
	begun := false
	soon := func(e TaskEvent, kinds ...string) bool { // right after one of these
		if len(out) == 0 {
			return false
		}
		last := out[len(out)-1]
		return slices.Contains(kinds, last.Kind) && e.At-last.At < feedFold.Milliseconds()
	}
	for i, e := range t.Events {
		if e.Kind == evStarted && soon(e, evRestored) {
			begun = true
			continue
		}
		r := feedRow{ID: fmt.Sprintf("%s:%d", t.ID, i), At: e.At, Kind: e.Kind, Chat: p.chat, Project: p.name, Task: t.ID, Key: t.Key,
			Title: cmp.Or(t.Title, clip(strings.Join(strings.Fields(t.Text), " "), 120))}
		switch e.Kind {
		case evAdded:
			r.Text, r.Who = e.Text, e.Who
		case evStarted:
			again := begun
			begun = true
			if soon(e, evAdded) {
				out[len(out)-1].Began = true
				continue
			}
			if soon(e, evAnswered, evReopened) {
				continue
			}
			r.Text, r.Again = e.Text, again
		case evAsked:
			if t.askedAgent(i) {
				continue
			}
			r.Text = clip(theQuestion(e.Text), 300)
		case evFailed:
			r.Text = clip(e.Text, 300)
		case evAnswered:
			// A word to a task at work isn't news, nor what's said with taking up a done one.
			if n := len(out); n == 0 || out[n-1].Kind != evAsked && out[n-1].Kind != evFailed {
				continue
			}
			r.Text = clip(e.Text, 300)
		case evDone:
			first, _, _ := strings.Cut(strings.TrimSpace(e.Text), "\n\n")
			r.Text = clip(first, 300)
		case evCancelled:
			r.Text, r.Who = clip(e.Text, 300), e.Who
		case evReopened, evRestored:
		case evUndone, evReturned:
			r.Who = e.Who
		case evReview:
			r.Text, r.Who = e.Text, e.Who
		default:
			continue
		}
		out = append(out, r)
	}
	return out
}

// askedAgent: the question at i went to the task this one is done for (relayTask), not to the user.
func (t *Todo) askedAgent(i int) bool {
	for _, e := range t.Events[i+1:] {
		switch e.Kind {
		case evCancelled:
			return t.Was != nil && t.Was.Relay != ""
		case evPassed, evAsked: // the agent answered; or couldn't, and the user was asked
			return true
		case evAnswered, evStarted, evDone, evFailed, evReopened, evRestored:
			return false
		}
	}
	return t.Relay != ""
}

func projectRow(p shownProject) feedRow {
	return feedRow{ID: "project:" + p.chat, At: p.created, Kind: "project", Chat: p.chat, Project: p.name}
}

func laterFirst(a, b feedRow) int {
	return cmp.Or(cmp.Compare(b.At, a.At), strings.Compare(b.ID, a.ID))
}

// feed: GET /api/tasks/feed?after=: a page, the latest first; after is the last page's "next".
func feed(after string) (int, any) {
	var last *feedRow
	if after != "" {
		at, id, ok := strings.Cut(after, ".")
		ms, err := strconv.ParseInt(at, 10, 64)
		if !ok || err != nil {
			return 400, errBody("bad path")
		}
		last = &feedRow{At: ms, ID: id}
	}
	rows, projects := []feedRow{}, shownProjects()
	add := func(r feedRow) {
		if last == nil || laterFirst(r, *last) > 0 {
			rows = append(rows, r)
		}
	}
	for _, p := range projects {
		if !p.planning {
			add(projectRow(p))
		}
	}
	for _, t := range feedTasks() {
		for _, r := range feedOf(t, projectOf(t, projects)) {
			add(r)
		}
	}
	slices.SortFunc(rows, laterFirst)
	next := ""
	if len(rows) > feedPage {
		rows = rows[:feedPage]
		end := rows[feedPage-1]
		next = fmt.Sprintf("%d.%s", end.At, end.ID)
	}
	return 200, map[string]any{"rows": rows, "next": next}
}

// feedLatest is the feed's first row, for the main screen; nil if nothing has happened yet. It goes with every
// change of the list, so only the tasks that may have it are gone through.
func feedLatest() *feedRow {
	var best *feedRow
	take := func(r feedRow) {
		if best == nil || laterFirst(r, *best) < 0 {
			best = &r
		}
	}
	projects := shownProjects()
	for _, p := range projects {
		if !p.planning {
			take(projectRow(p))
		}
	}
	for _, t := range feedTasks() {
		if best != nil && t.Events[len(t.Events)-1].At < best.At {
			continue
		}
		if rows := feedOf(t, projectOf(t, projects)); len(rows) > 0 {
			take(rows[len(rows)-1])
		}
	}
	if best != nil { // the main screen has only the title
		best.Text = ""
	}
	return best
}

// place is when the project last had something for the user, what the app's list goes by and shows (the user, Dec 25:
// the work goes by tasks, and a project at work sank): the chat's last message, or a task that came, from wherever (Dec 30),
// began, needs the user or ended. Not the steps, else the rows would jump under the finger; nor the turn that hears of it, till it has
// said something (keepsPlace). Caller holds c.mu.
func (c *Chat) place() time.Time {
	at := c.meta.Updated
	if !c.newsUpdated.IsZero() && (c.saying || c.askedNow || len(c.meta.Telling) > 0) {
		at = c.newsUpdated
	}
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for i := range list {
			if ms := list[i].moved(); ms > at.UnixMilli() {
				at = time.UnixMilli(ms)
			}
		}
	}
	return at
}

// moved is when the task last moved its project up the list, unix ms; 0 if it never did.
func (t *Todo) moved() int64 {
	for i := len(t.Events) - 1; i >= 0; i-- {
		switch t.Events[i].Kind {
		case evAdded, evStarted, evFailed, evDone:
			return t.Events[i].At
		case evAsked:
			if !t.askedAgent(i) {
				return t.Events[i].At
			}
		}
	}
	return 0
}
