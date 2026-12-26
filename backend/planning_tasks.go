package main

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

// What the chat over all the projects does with their tasks (planning.go): it sees those of every project, puts work
// on any project's list, and passes on the user's words. The project's own chat stays the manager of its tasks:
// what's given to it from here is told to it as such, and what comes of it comes here too, so each knows whose the
// matter is.
//
// Only that comes here by itself (a link of the kind "given", or moved work), and a wait of one project for another
// that has come to nothing in a day: all events of all projects would wake it hundreds of times a day. It goes the way
// of a project's news (manager.go): several at once, silently if there's nothing to say, not lost by a restart.

// fromPlanning goes with a command given there into the project it's about.
type fromPlanning struct {
	with []sentWith // the user's message there has it attached
	by   string     // whose words they are, as Chat.turnBy
	link string     // task add
}

// everyProject is the projects' chats, by name.
func everyProject() []*Chat {
	names := map[*Chat]string{}
	var out []*Chat
	for _, c := range allChats() {
		c.mu.Lock()
		if !c.isRoom() && !c.isPlanning() && !c.deleted {
			names[c] = strings.ToLower(c.name())
			out = append(out, c)
		}
		c.mu.Unlock()
	}
	slices.SortFunc(out, func(a, b *Chat) int {
		return cmp.Or(strings.Compare(names[a], names[b]), strings.Compare(a.meta.ID, b.meta.ID))
	})
	return out
}

// withTask is the project's chat that has the task.
func withTask(key string) *Chat {
	for _, c := range everyProject() {
		c.mu.Lock()
		has := c.findTask(key) != nil
		c.mu.Unlock()
		if has {
			return c
		}
	}
	return nil
}

// planningCommand is `hegemon task` in the chat over all the projects. No lock held.
func (c *Chat) planningCommand(req localRequest) (string, error) {
	c.mu.Lock()
	req.above = &fromPlanning{with: c.lastAttached(), by: c.turnBy(nil)}
	c.mu.Unlock()
	switch req.To {
	case "list":
		return projectsTasks(req.Key, req.Days)
	case "add":
		return c.giveTask(req)
	case "line":
		return lineText("", req.Key), nil
	case "move":
		if isTicket(req.Key) {
			return moveInLine(req, "", byPlanning)
		}
		return "", errors.New(moveUsage)
	case "show", "edit", "model", "start", "answer", "cancel", "restore", "stop", "runs", "halt":
	default:
		return "", errors.New("here there are list, show, add, answer, start, stop, runs, halt, line, move, edit, model, cancel and restore; the rest is for a task's own session")
	}
	to := withTask(req.Key)
	if to == nil {
		return "", fmt.Errorf("no task %q in any project (`hegemon task list`)", req.Key)
	}
	to.mu.Lock()
	t, name := *to.findTask(req.Key), to.name()
	to.mu.Unlock()
	out, err := to.chatCommand(req)
	if err != nil {
		return "", err
	}
	if req.To == "show" {
		return "Project: " + name + "\n" + out, nil
	}
	if t.Done > 0 && (req.To == "answer" || req.To == "restore") { // it goes on: what comes of that is heard here
		if l, ok := c.follow(to, t, cmp.Or(req.Text, t.name())); ok {
			to.mu.Lock()
			if i := to.todoAt(t.ID); i >= 0 {
				to.todos[i].For = append(slices.Clone(to.todos[i].For), l.ID)
				to.todosChanged()
			}
			to.mu.Unlock()
		}
	}
	return name + ": " + out, nil
}

// follow has what comes of a task told here, if it isn't already.
func (c *Chat) follow(to *Chat, t Todo, text string) (Link, bool) {
	if len(linksWhere(func(o *Link) bool { return o.Closed == 0 && o.Kind == linkGiven && o.does(t.ID) })) > 0 {
		return Link{}, false
	}
	l := Link{ID: linkName(), Kind: linkGiven, Created: time.Now().UnixMilli(), Text: clip(text, 2000), Tasks: []LinkTask{{ID: t.ID, Key: t.Key, Title: t.name()}}}
	c.mu.Lock()
	l.From = LinkSide{Chat: c.meta.ID, Project: c.folderKey(), Name: c.name()}
	c.mu.Unlock()
	to.mu.Lock()
	l.To = LinkSide{Chat: to.meta.ID, Project: to.folderKey(), Name: to.name()}
	to.mu.Unlock()
	addLink(l)
	return l, true
}

// giveTask puts work on a project's list.
func (c *Chat) giveTask(req localRequest) (string, error) {
	title := taskTitle(req.Title)
	switch {
	case req.Project == "":
		return "", errors.New(`which project? hegemon task add --project <project> --title "<title>", the text on standard input (hegemon projects lists them; hegemon handoff --new makes a new one)`)
	case title == "":
		return "", errors.New(`give it a title: hegemon task add --project ` + req.Project + ` --title "<what's to be done>", the text on standard input`)
	}
	if _, err := projectDir(req.Project); err != nil {
		return "", fmt.Errorf("%v (hegemon projects lists them; hegemon handoff --new makes a new one)", err)
	}
	to := chatOf(req.Project)
	if to == nil {
		var err error
		if to, err = openProject(req.Project); err != nil {
			return "", err
		}
	}
	to.mu.Lock()
	for _, t := range to.todos {
		if strings.EqualFold(t.name(), title) {
			to.mu.Unlock()
			return "", fmt.Errorf("%s has that on its list already: %s. What's new about it goes there with hegemon task answer %s", req.Project, t.Key, t.Key)
		}
	}
	to.mu.Unlock()

	to.unarchive()
	l := Link{ID: linkName(), Kind: linkGiven, Created: time.Now().UnixMilli(), Text: clip(req.Text, 2000)}
	c.mu.Lock()
	l.From = LinkSide{Chat: c.meta.ID, Project: c.folderKey(), Name: c.name()}
	c.mu.Unlock()
	to.mu.Lock()
	l.To = LinkSide{Chat: to.meta.ID, Project: to.folderKey(), Name: to.name()}
	to.mu.Unlock()
	addLink(l) // before the task: it may start at once, and is told by the link whose it is
	req.above.link = l.ID
	to.mu.Lock()
	out, err := to.claudeAdds(req, "chat")
	var made Todo
	for _, t := range to.todos {
		if slices.Contains(t.For, l.ID) {
			made = t
		}
	}
	paused := to.auto().Paused
	to.mu.Unlock()
	if err != nil {
		dropLink(l.ID)
		return "", err
	}
	told := ""
	switch { // it's said right here
	case paused:
		told = "paused"
		out += " The tasks of " + l.To.Name + " are on hold now: none starts until the user lets them go. Tell them."
	case req.Hold:
		told = "held"
	}
	editLink(l.ID, func(l *Link) { l.Tasks = []LinkTask{{ID: made.ID, Key: made.Key, Title: title, Told: told}} })
	l.show()
	c.mu.Lock()
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Task for " + l.To.Name + ": " + title, Chat: l.To.Chat})
	c.mu.Unlock()
	log.Printf("chat %s: gave task %s to %s", c.meta.ID[:8], made.Key, l.To.Chat[:8])
	return l.To.Name + ": " + out + " The user has a link to that project here. What comes of it comes here as a message.", nil
}

// byPlanning is who added it, in its history (evAdded).
const byPlanning = "hq"

// givenTo tells the project's own chat whose matter the task is.
const givenTo = "given from " + planningName + ", the chat over all the projects, as the user asked there. That one hears what comes of it, tells the user of the matter as a whole and takes the next steps in it; you watch over the task here as over any other, and take no steps for the matter yourself"

// ---- how things stand ----

const (
	listWaiting = 5   // of a project's waiting tasks, in the list of all
	listDone    = 150 // finished ones, in all
	maxListDays = 60
)

// projectsTasks is the tasks of one project, or of all that have any.
func projectsTasks(project string, days int) (string, error) {
	chats, waiting, where := everyProject(), listWaiting, "All projects"
	if project != "" {
		if _, err := projectDir(project); err != nil {
			return "", fmt.Errorf("%v (hegemon projects lists them)", err)
		}
		chats, waiting, where = nil, 50, project
		if c := chatOf(project); c != nil {
			chats = []*Chat{c}
		}
	}
	days = min(max(days, 1), maxListDays)
	period, result := "24 hours", 300
	if days > 1 {
		period, result = fmt.Sprintf("%d days", days), 120
	}
	since := time.Now().Add(-time.Duration(days) * 24 * time.Hour).UnixMilli()
	var b strings.Builder
	needs, running, waits, done, cancelled := 0, 0, 0, 0, 0 // done: with the cancelled
	for _, c := range chats {
		c.mu.Lock()
		for _, t := range c.todos {
			switch {
			case t.Running:
				running++
			case t.Skipped != "" && !t.Parked:
				needs++
			default:
				waits++
			}
		}
		n, off := 0, 0
		for _, t := range c.doneTodos {
			if t.Done >= since {
				n++
				off += btoi(t.Cancelled)
			}
		}
		if text := c.tasksSince(waiting, since, min(n, max(0, listDone-done)), result); text != "" {
			fmt.Fprintf(&b, "\n%s\n%s\n", c.name(), text)
		}
		done += n
		cancelled += off
		c.mu.Unlock()
	}
	head := fmt.Sprintf("%s: %d need the user, %d being done, %d waiting, %d done in the last %s.\n", where, needs, running, waits, done-cancelled, period)
	if cancelled > 0 {
		head = strings.TrimSuffix(head, ".\n") + fmt.Sprintf(", %d cancelled.\n", cancelled)
	}
	if done > listDone {
		head += fmt.Sprintf("Of the done and cancelled ones only %d are listed.\n", listDone)
	}
	return strings.TrimSpace(head + b.String()), nil
}

// ---- what comes here by itself ----

const (
	newsGiven = "given" // what came of something given out from here: How as a Reply's
	newsApart = "apart" // a task of one project waits long for another's
)

func (n TaskNews) ofProjects() bool { return n.What == newsGiven || n.What == newsApart }

// lasts: nobody else would tell it, so it isn't dropped with what the list of tasks says anyway.
func (n TaskNews) lasts() bool { return n.kept() || n.ofProjects() }

// hearsOf notes what has come of a link for this chat's agent, and tellNews takes it there; false: not saved, to be
// tried again. No lock held.
func (c *Chat) hearsOf(l Link) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	was := c.meta.News
	last := map[string]Reply{}
	var order []string
	for _, r := range l.Replies {
		if r.Sent {
			continue
		}
		if _, ok := last[r.Key]; !ok {
			order = append(order, r.Key)
		}
		last[r.Key] = r // only how it stands now
	}
	for _, k := range order {
		r := last[k]
		n := TaskNews{At: r.At, What: newsGiven, How: r.How, ID: cmp.Or(k, l.ID), Key: k, Title: r.Title, Project: l.To.Name, Text: clipReport(strings.TrimSpace(r.Text), newsReport)}
		if k == "" {
			n.Title = clip(oneLine(l.Text), 60)
		}
		c.addNews(n)
	}
	if err := c.writeLocked(); err != nil {
		log.Printf("chat %s: its news weren't saved: %v", c.meta.ID[:8], err)
		c.meta.News = was
		return false
	}
	return true
}

// tellApart: a task of one project has waited a day for another's and heard nothing. Each project's own chat sees
// only its half.
func tellApart(l Link, t LinkTask) {
	c := chatOf("")
	if c == nil || l.From.Task == "" || l.From.Project == l.To.Project {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.addNews(TaskNews{At: time.Now().UnixMilli(), What: newsApart, ID: l.ID, Key: l.From.Key, Title: l.From.Title, Project: l.From.Name,
		Text: fmt.Sprintf("%s %q of the project %s", t.Key, t.Title, l.To.Name)})
	c.scheduleSave()
}

// givenWords is one of these news for the agent.
func (n TaskNews) givenWords() string {
	title := clip(oneLine(n.Title), 120)
	if n.What == newsApart {
		return fmt.Sprintf("%s %q of the project %s has waited a day for %s, and nothing has come of it. Each of the two projects' chats sees only its half: look with hegemon task show what holds it up, and if the user can help, tell them.", n.Key, title, n.Project, n.Text)
	}
	who := fmt.Sprintf("%s %q of the project %s, which you gave out,", n.Key, title, n.Project)
	if n.Key == "" {
		who = fmt.Sprintf("What you moved to the chat of %s (%q)", n.Project, title)
	}
	body := ""
	if n.Text != "" {
		body = "\n" + indent(n.Text)
	}
	switch n.How {
	case "cancelled":
		return who + " was cancelled there, and won't be done. Why:" + body
	case "done":
		if n.Key == "" {
			return who + " was answered there, and the user sees the answer in that chat:" + body
		}
		more := ""
		if strings.HasSuffix(n.Text, "…") || len([]rune(n.Text)) >= newsReport-1 {
			more = " (shortened: hegemon task show " + n.Key + " has it whole)"
		}
		return who + " is done. The user has got a notification and sees the report in the app" + more + ":" + body
	case "asks", "blocked":
		return who + " needs the user, who has been asked by a notification and may have answered there by now; if you write to them about it, name it by its ID:" + body
	case "failed":
		return who + " didn't go through; if it's taken up again, you'll hear. Why:" + body
	case "paused", "held":
		return who + " is held up until the user lets it go:" + body
	case "late":
		return who + " hasn't come to anything in a day. hegemon task list " + n.Project + " tells what's before it."
	}
	return who + " won't be done:" + body
}
