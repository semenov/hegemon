package main

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// A task is a conversation of its own (the user, Dec 23: as much as possible done by itself from
// the list, "and then I come and check"). It keeps Claude's session, the main steps Claude logs,
// and what came of it. One that needs the user is blocked with its question while the next goes on
// (they're mostly unrelated); the answer puts it first in the queue, back in its own session.

// TaskSession is where a task was worked on, to go back there.
type TaskSession struct {
	ID        string  `json:"id"`
	Told      choices `json:"told,omitzero"`
	PromptRev int     `json:"prompt_rev,omitempty"`
	Tokens    int     `json:"tokens,omitempty"`
	Window    int     `json:"window,omitempty"`
}

type TaskStep struct {
	At   int64  `json:"at"` // unix ms
	Text string `json:"text"`
}

const (
	keepDone = 30 // finished tasks the app's list gets (the store keeps them all)
	// Tasks Claude added that nobody has looked at yet: more would be work making work.
	maxClaudeTasks = 10
)

// asked: the user has just asked for this one, by Start or an answer.
func (t Todo) asked() bool { return t.Go || t.Answer != "" }

// nextTask is the one to do next, -1 for none: those the user asked for, held queue or not, then the
// others in their order. Caller holds c.mu.
func (c *Chat) nextTask() int {
	free := func(t Todo) bool { return t.Skipped == "" && t.Waits == "" && !t.Running }
	for i, t := range c.todos {
		if free(t) && t.asked() {
			return i
		}
	}
	if c.auto().Paused || c.meta.Engine == "opencode" {
		return -1
	}
	for i, t := range c.todos {
		// One that continues the task before it waits for that, also where that one waits for Start.
		if free(t) && t.Auto && (!t.Follows || t.Ready || i == 0) {
			return i
		}
	}
	return -1
}

// taskWork: a task is being done, or one is to be. Caller holds c.mu.
func (c *Chat) taskWork() bool { return c.auto().Now != "" || c.nextTask() >= 0 }

// blockTask leaves the task until the user answers. What continues it waits with it; the rest
// goes on. Caller holds c.mu.
func (c *Chat) blockTask(i int, question string, failed bool) {
	t := &c.todos[i]
	t.Running, t.Failed = false, failed
	t.Skipped, t.Replies = splitReplies(question)
	if t.Skipped = strings.TrimSpace(t.Skipped); t.Skipped == "" {
		t.Skipped = "It needs you"
	}
	kind, how := evAsked, "blocked"
	if failed {
		kind, how = evFailed, "failed"
	}
	t.event(kind, t.Skipped)
	t.runEnd(c.projectDir(), how, c.sessionOf(t))
	for j := i + 1; j < len(c.todos) && c.todos[j].Follows && !c.todos[j].Ready; j++ {
		c.todos[j].Waits = t.ID
	}
}

// unblock lets the task be taken again, and what waits for it. Caller holds c.mu.
func (c *Chat) unblock(i int) {
	t := &c.todos[i]
	t.Skipped, t.Failed, t.Replies = "", false, nil
	c.releaseWaiting(t.ID)
}

func (c *Chat) releaseWaiting(id string) {
	for i := range c.todos {
		if c.todos[i].Waits == id {
			c.todos[i].Waits = ""
		}
	}
}

// finishTask moves the task to the finished ones. Caller holds c.mu.
func (c *Chat) finishTask(id, result string) {
	i := c.todoAt(id)
	if i < 0 {
		return
	}
	t := c.todos[i]
	t.Running, t.Skipped, t.Failed, t.Replies, t.Answer = false, "", false, nil, ""
	t.Result, t.Done = result, time.Now().UnixMilli()
	t.event(evDone, result)
	t.runEnd(c.projectDir(), "done", c.sessionOf(&t))
	for j := range c.todos { // what continues it goes on in this conversation, whatever comes between
		if n := &c.todos[j]; n.Waits == id || j == i+1 && n.Follows && !n.Ready {
			n.Ready, n.Room, n.Session = true, t.Room, t.Session
		}
	}
	c.doneTodos = append([]Todo{t}, c.doneTodos...)
	c.releaseWaiting(id)
	c.removeTodo(id)
}

// forgetDone drops a finished task. Caller holds c.mu.
func (c *Chat) forgetDone(i int) {
	id := c.doneTodos[i].ID
	c.doneTodos = append(append([]Todo{}, c.doneTodos[:i]...), c.doneTodos[i+1:]...)
	os.RemoveAll(filepath.Join(filesDir(c.meta.ID), safeName("u-"+id)))
}

// answerTodo: POST /api/chats/:id/answertodo {id, text}: the user's word on a task that waits for
// them, or something more on a finished one. It's next in the queue, auto mode on or off.
func answerTodo(id string, body json.RawMessage) (int, any) {
	var in struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}
	json.Unmarshal(body, &in)
	in.Text = strings.TrimSpace(in.Text)
	said := in.Text
	c := getChat(id)
	switch {
	case c == nil:
		return 404, errBody("No such chat")
	case in.Text == "":
		return 400, errBody("Empty answer")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.todoAt(in.ID)
	if i < 0 {
		for j, t := range c.doneTodos {
			if t.ID == in.ID {
				c.doneTodos = append(append([]Todo{}, c.doneTodos[:j]...), c.doneTodos[j+1:]...)
				t.Done, t.Follows, t.Ready, t.Reopened = 0, false, false, true
				t.event(evReopened, "")
				c.todos = append(c.todos, t)
				i = len(c.todos) - 1
				break
			}
		}
	}
	switch {
	case i < 0:
		return 404, errBody("No such task")
	case c.todos[i].Running: // into the work under way
		r := getChat(c.todos[i].Room)
		if r == nil {
			return 409, errBody("Claude is just starting on this task: try again in a moment")
		}
		c.todos[i].event(evAnswered, said)
		c.todosChanged()
		return r.send(messageIn{Text: in.Text, note: userNote, noLong: true})
	case c.todos[i].Answer == in.Text: // the same request again, its answer lost
		return 200, map[string]bool{"ok": true}
	case c.todos[i].Answer != "":
		in.Text = c.todos[i].Answer + "\n\n" + in.Text
	}
	c.todos[i].Answer = in.Text
	c.todos[i].event(evAnswered, said)
	if c.todos[i].Skipped != "" {
		c.todos[i].Asked = c.todos[i].Skipped
	}
	// First, with what continues it (the app keeps the blocked ones apart, so not by their place);
	// after the one being done and others already answered.
	moved, rest := []Todo{c.todos[i]}, []Todo{}
	for j, t := range c.todos {
		if t.Waits == in.ID {
			moved = append(moved, t)
		} else if j != i {
			rest = append(rest, t)
		}
	}
	at := 0
	for at < len(rest) && (rest[at].Running || rest[at].Answer != "" || at > 0 && rest[at].Follows) {
		at++
	}
	c.todos = append(append(append([]Todo{}, rest[:at]...), moved...), rest[at:]...)
	c.unblock(at)
	c.todosChanged()
	go c.autoStep()
	return 200, map[string]bool{"ok": true}
}

// taskCommand: `hegemon task ...` from Claude: in a task's conversation (r) about that task, in the
// project's chat about any of them (chatCommand).
func (c *Chat) taskCommand(r *Chat, req localRequest) (string, error) {
	how := req.To
	switch how {
	case "skip": // sessions started before there was "blocked"
		how = "blocked"
	case "done", "blocked", "stop", "step", "add":
	default:
		return "", errors.New("in a task's own session there are only done, blocked, stop, step and add")
	}
	r.mu.Lock()
	id, bg := r.meta.Task, len(r.state.Background)
	r.mu.Unlock()
	c.mu.Lock()
	dir, t := c.projectDir(), Todo{}
	if i := c.todoAt(id); i >= 0 && c.auto().Now == id {
		t = c.todos[i]
	}
	c.mu.Unlock()
	if how == "blocked" {
		if !asksClearly(req.Text) {
			return "", errors.New("the user sees no question to answer. End the report with one concrete question, a short paragraph of its own with a question mark, clear without the rest of the text; after it, if short answers will do, only the list of them (- → ...)")
		}
		// The next task would be built on this one's unfinished work.
		if bad := t.offBranch(dir); bad != "" {
			return "", fmt.Errorf("the next task starts in this folder, and %s; then report", bad)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if how == "add" {
		return c.claudeAdds(req, "claude")
	}
	i := c.todoAt(id)
	if i < 0 || c.auto().Now != id {
		return "This task isn't being done now: there's nothing to report on.", nil
	}
	if how == "step" {
		c.todos[i].event(evStep, clip(oneLine(req.Text), 300))
		c.todosChanged()
		return "Logged. Go on.", nil
	}
	if bg > 0 {
		return "", fmt.Errorf("%d background task(s) of this session still run, and it closes after the report: wait for them, or stop what isn't needed, then report", bg)
	}
	c.setAuto(func(a *Auto) { a.Report, a.Said = how, clipReport(req.Text, maxReport) })
	return "Noted. End your turn now with one short sentence.", nil
}

// maxReport is generous: at 1000 the end was cut off, and with it the question and its answers.
const maxReport = 12000

// theQuestion is what a blocked task's report asks: its last paragraph, before the quick replies.
func theQuestion(report string) string {
	body, _ := splitReplies(report)
	body = strings.TrimSpace(body)
	return strings.TrimSpace(body[strings.LastIndex(body, "\n\n")+1:])
}

// asksClearly: the report ends with a question the app can set apart, over the rest and in the
// notification (QuickReplies.question takes only plain prose).
func asksClearly(report string) bool {
	q := theQuestion(report)
	_, replies := splitReplies(report)
	return q != "" && utf8.RuneCountInString(q) <= 600 && !mdPrefix.MatchString(q) && !strings.HasPrefix(q, "```") &&
		(len(replies) > 0 || strings.ContainsAny(q, "?？؟"))
}

// clipReport shortens a report in its middle: the question at the end, and the replies, stay.
func clipReport(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	body, _ := splitReplies(s)
	replies := ""
	if strings.HasPrefix(s, body) {
		replies = s[len(body):]
	}
	body = strings.TrimSpace(body)
	at := strings.LastIndex(body, "\n\n")
	if at < 0 {
		return clip(body, n) + replies
	}
	q := clip(strings.TrimSpace(body[at:]), n*2/3)
	return clip(strings.TrimSpace(body[:at]), max(0, n-utf8.RuneCountInString(q))) + "\n\n" + q + replies
}

// chatCommand: the project's chat adds tasks, starts them and passes on what the user says.
func (c *Chat) chatCommand(req localRequest) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch req.To {
	case "add":
		return c.claudeAdds(req, "chat")
	case "list":
		if s := c.tasksText(50); s != "" {
			return s, nil
		}
		return "No tasks.", nil
	case "start", "answer":
	default:
		return "", errors.New("in the project's chat there are add, answer, start and list; the rest is for a task's own session")
	}
	t := c.findTask(req.Key)
	if t == nil {
		return "", fmt.Errorf("no task %q in this project (`hegemon task list`)", req.Key)
	}
	id, key := t.ID, t.Key
	path, body := startTodo, mustJSON(map[string]string{"id": id})
	if req.To == "answer" {
		path, body = answerTodo, mustJSON(map[string]string{"id": id, "text": req.Text})
	}
	c.mu.Unlock()
	status, resp := path(c.meta.ID, body)
	c.mu.Lock()
	if e, ok := resp.(map[string]string); status != 200 && ok {
		return "", errors.New(e["error"])
	}
	return "Passed on: the session of " + key + " goes on with it in its turn. Leave the work to it.", nil
}

// findTask is an open or finished task by its key. Caller holds c.mu.
func (c *Chat) findTask(key string) *Todo {
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for i := range list {
			if strings.EqualFold(list[i].Key, strings.TrimSpace(key)) {
				return &list[i]
			}
		}
	}
	return nil
}

// claudeAdds: by is "chat" (the user asked for it there) or "claude" (found on the way). Caller
// holds c.mu.
func (c *Chat) claudeAdds(req localRequest, by string) (string, error) {
	n := 0
	for _, t := range c.todos {
		if t.By == "claude" {
			n++
		}
	}
	if by == "claude" && n >= maxClaudeTasks {
		return "", fmt.Errorf("%d tasks you added are waiting already: mention this one in your report instead", n)
	}
	t := Todo{ID: newUUID(), Text: req.Text, Created: time.Now().UnixMilli(), By: by, Auto: !req.Hold}
	at := len(c.todos)
	if req.Key != "" {
		last := c.findTask(req.Key)
		switch {
		case last == nil:
			return "", fmt.Errorf("no task %q in this project (`hegemon task list`)", req.Key)
		case last.Done > 0: // on in its conversation, in its turn
			t.Follows, t.Ready, t.Room, t.Session = true, true, last.Room, last.Session
		default: // right after it and what else continues it
			t.Follows = true
			for at = c.todoAt(last.ID) + 1; at < len(c.todos) && c.todos[at].Follows && !c.todos[at].Ready; at++ {
			}
			if last.Skipped != "" {
				t.Waits = last.ID
			}
		}
	}
	if by == "chat" {
		c.attachLast(&t)
	}
	t.event(evAdded, by)
	c.todos = slices.Insert(c.todos, at, t)
	c.saveTasks() // gives it its key
	t = c.todos[at]
	card := t.short()
	c.put(&Item{ID: "task-" + t.ID, Kind: "task", Todo: &card})
	c.todosChanged()
	if needsTitle(t.Text) {
		go c.titleTodo(t.ID, t.Text)
	}
	if by == "claude" {
		return "Added to the task list as " + t.Key + ". Go on with your own work.", nil
	}
	go c.autoStep()
	when := "It starts by itself in its turn, not before this turn of yours ends."
	if req.Hold {
		when = "It waits for the user to start it."
	}
	return "Added as " + t.Key + ". " + when + " Leave the work to it.", nil
}

// attachLast gives the task the pictures and files of the message Claude is answering: its session
// sees only the task. Caller holds c.mu.
func (c *Chat) attachLast(t *Todo) {
	var x todoExtra
	for _, it := range slices.Backward(c.items) {
		if it.Kind == "turn" || it.Kind == "fresh" {
			break
		}
		if it.Kind != "user" {
			continue
		}
		for n, thumb := range it.Images {
			data, err := os.ReadFile(imagePath(c.meta.ID, it.ID, n))
			if err != nil {
				continue
			}
			if t.Thumb == "" {
				t.Thumb = thumb
			}
			x.Images = append(x.Images, imageIn{Data: base64.StdEncoding.EncodeToString(data), MediaType: http.DetectContentType(data), Thumb: thumb})
		}
		for _, f := range it.Files {
			p := filepath.Join(filesDir(c.meta.ID), safeName(it.ID), f.Name)
			if _, err := os.Stat(p); err == nil {
				x.Paths, t.Files = append(x.Paths, p), append(t.Files, f)
			}
		}
	}
	t.Pictures = len(x.Images)
	if err := writeTodoExtra(t.ID, x); err != nil {
		log.Printf("chat %s: a task's attachments: %v", c.meta.ID[:8], err)
	}
}

// gitBranch is the branch the folder is on: "" without git or on no branch.
func gitBranch(dir string) string {
	out, err := exec.Command("git", "-C", dir, "symbolic-ref", "--short", "-q", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// notifyTask tells the phones about a task: how is done, blocked or stop (the whole queue).
// Caller holds c.mu.
func (c *Chat) notifyTask(how string, t Todo, text string) {
	s := settings()
	n := pushNote{Chat: c.meta.ID, Task: t.ID}
	short := ""
	switch how {
	case "done":
		if !s.PushTaskDone {
			return
		}
		n.Title, n.Quiet, short = c.name()+": done", true, "A task is done"
		n.Body = t.name() + "\n" + pushPreview(text)
	case "blocked":
		if !s.PushTaskBlocked {
			return
		}
		n.Title, short = c.name()+" needs you", "A task needs you"
		n.Body = t.name() + "\n" + pushPreview(theQuestion(text))
	case "wait":
		if !s.PushTaskStop {
			return
		}
		n.Title, short = c.name()+": the tasks wait", "The tasks wait"
		n.Body = pushPreview(text)
	default:
		if !s.PushTaskStop {
			return
		}
		n.Title, short = c.name()+": the tasks stopped", "The tasks stopped"
		n.Body = pushPreview(text)
	}
	if !s.PushText {
		n.Body = short
	}
	log.Printf("chat %s: task push: %s", c.meta.ID[:8], how)
	notify(n)
}

const taskUsage = `usage, the text on standard input:
  hegemon task add [--after <task>] [--by-hand]
  in the project's chat: hegemon task answer <task>; hegemon task start <task>; hegemon task list
  in a task's own session: hegemon task done, blocked or stop; hegemon task step "<text>"`

func cmdTask(args []string) error {
	r := localRequest{Cmd: "task"}
	if len(args) == 0 {
		return errors.New(taskUsage)
	}
	r.To, args = args[0], args[1:]
	stdin := true
	switch {
	case r.To == "step" && len(args) > 0:
		r.Text, stdin = strings.Join(args, " "), false
	case r.To == "list" && len(args) == 0:
		stdin = false
	case r.To == "start" && len(args) == 1:
		r.Key, stdin = args[0], false
	case r.To == "answer" && len(args) == 1:
		r.Key = args[0]
	case r.To == "add":
		for ; len(args) > 0; args = args[1:] {
			if args[0] == "--by-hand" {
				r.Hold = true
			} else if args[0] == "--after" && len(args) > 1 {
				r.Key, args = args[1], args[1:]
			} else {
				return errors.New(taskUsage)
			}
		}
	case len(args) > 0 || r.To == "step" || r.To == "start" || r.To == "answer":
		return errors.New(taskUsage)
	}
	if stdin {
		var err error
		if r.Text, err = taskFromStdin(); err != nil {
			return err
		}
	}
	return askServer(r)
}

// TaskRow is a task in the list of all projects' (the main screen's Tasks): short, without its steps.
type TaskRow struct {
	Todo
	Chat    string `json:"chat"`
	Project string `json:"project"` // the chat's name, as in the list
}

// Finished tasks of all projects in the list: the latest, and all of the last day (Today counts them)
// up to a limit.
const (
	allDone  = 30
	allToday = 150
)

// allTasks is every chat's tasks, then the latest finished ones of the last week. The open ones go by
// project name, as on the screen of all tasks, each project's in its own order: allChats comes from a map,
// in another order each time, and Today's lines jumped with every update.
func allTasks() []TaskRow {
	out := []TaskRow{}
	var done []TaskRow
	week := time.Now().Add(-7 * 24 * time.Hour).UnixMilli()
	for _, c := range allChats() {
		c.mu.Lock()
		name := c.name()
		for _, t := range c.todoList() {
			out = append(out, TaskRow{Todo: t.short(), Chat: c.meta.ID, Project: name})
		}
		for _, t := range c.doneTodos[:min(len(c.doneTodos), 200)] {
			if t.Done > week {
				done = append(done, TaskRow{Todo: t.short(), Chat: c.meta.ID, Project: name})
			}
		}
		c.mu.Unlock()
	}
	byProject := func(a, b TaskRow) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Project), strings.ToLower(b.Project)), strings.Compare(a.Chat, b.Chat))
	}
	slices.SortStableFunc(out, byProject)
	slices.SortStableFunc(done, func(a, b TaskRow) int { return cmp.Or(cmp.Compare(b.Done, a.Done), byProject(a, b)) })
	day := time.Now().Add(-24 * time.Hour).UnixMilli()
	n := min(len(done), allDone)
	for n < min(len(done), allToday) && done[n].Done > day {
		n++
	}
	return append(out, done[:n]...)
}

// short is the task for a row: its texts clipped, nothing the row doesn't show.
func (t Todo) short() Todo {
	t.Text, t.Skipped, t.Result = clip(t.Text, 300), clipReport(t.Skipped, 600), clip(t.Result, 400)
	t.Steps = t.steps() // the last one: what it's at
	t.Steps = t.Steps[max(0, len(t.Steps)-1):]
	t.Events, t.Runs, t.Session, t.Brief, t.Thumb, t.Asked = nil, nil, nil, "", "", ""
	t.Work = nil
	return t
}
