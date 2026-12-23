package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// A task is a conversation of its own (the user, Dec 23: as much as possible done by itself from
// the list, "and then I come and check"). It keeps Claude's session, the main steps Claude logs,
// and what came of it. One that needs the user is blocked with its question while the next goes on
// (they're mostly unrelated); the answer puts it first in the queue, back in its own session.
// Before, auto mode only looked whether Claude had finished, and ran over questions.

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

// taskSession is the session the chat is in, if Claude has it saved. Caller holds c.mu.
func (c *Chat) taskSession() *TaskSession {
	if !c.meta.Started || c.meta.Engine == "opencode" {
		return nil
	}
	return &TaskSession{ID: c.session(), Told: c.meta.Told, PromptRev: c.meta.PromptRev,
		Tokens: c.meta.ContextTokens, Window: c.meta.ContextWindow}
}

// inSession: the chat is in the task's session now. Caller holds c.mu.
func (c *Chat) inSession(t Todo) bool {
	return t.Session != nil && c.meta.Started && t.Session.ID == c.session()
}

// openFor gives the chat, idle, the session for the task: its own, or a new one. Caller holds c.mu.
func (c *Chat) openFor(t Todo) {
	if c.inSession(t) {
		return
	}
	s := t.Session
	if s == nil || c.meta.Engine == "opencode" {
		c.startOver()
		return
	}
	c.leaveSession(backText + t.name())
	c.meta.Session, c.meta.Started = s.ID, true
	c.meta.Told, c.meta.PromptRev = s.Told, s.PromptRev
	c.meta.ContextTokens, c.meta.ContextWindow = s.Tokens, s.Window
	c.emitMeta()
	c.scheduleSave()
}

// backText begins the "fresh" item where a task's own session goes on; the app knows it by this.
const backText = "Back to the task: "

// nextTask is the one auto mode takes next, -1 for none: answered ones even with auto mode off (the
// user has just asked for them). Caller holds c.mu.
func (c *Chat) nextTask() int {
	on := c.meta.Auto != nil && c.meta.Auto.On
	for i, t := range c.todos {
		if t.Skipped == "" && t.Waits == "" && (on || t.Answer != "") {
			return i
		}
	}
	return -1
}

// taskWork: auto mode is on, in the middle of a task, or a task was answered. Caller holds c.mu.
func (c *Chat) taskWork() bool {
	if a := c.meta.Auto; a != nil && (a.On || a.Now != "") {
		return true
	}
	return c.nextTask() >= 0
}

// blockTask leaves the task until the user answers. What continues it waits with it; the rest
// goes on. Caller holds c.mu.
func (c *Chat) blockTask(i int, question string, failed bool) {
	t := &c.todos[i]
	t.Running, t.Failed = false, failed
	t.Skipped, t.Replies = splitReplies(question)
	if t.Skipped = strings.TrimSpace(t.Skipped); t.Skipped == "" {
		t.Skipped = "It needs you"
	}
	if s := c.taskSession(); s != nil {
		t.Session = s
	}
	kind, how := evAsked, "blocked"
	if failed {
		kind, how = evFailed, "failed"
	}
	t.event(kind, t.Skipped)
	t.runEnd(c.projectDir(), how, c.sessionOf(t))
	for j := i + 1; j < len(c.todos) && c.todos[j].Follows; j++ {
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
	if s := c.taskSession(); s != nil {
		t.Session = s
	}
	t.event(evDone, result)
	t.runEnd(c.projectDir(), "done", c.sessionOf(&t))
	if i+1 < len(c.todos) && c.todos[i+1].Follows { // it goes on in this session, whatever comes between
		c.todos[i+1].Ready, c.todos[i+1].Session = true, t.Session
	}
	for j := range c.todos {
		if c.todos[j].Waits == id {
			c.todos[j].Ready, c.todos[j].Session = true, t.Session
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
	if c.item("u-"+id) == nil { // the chat still shows what was attached
		os.RemoveAll(filepath.Join(filesDir(c.meta.ID), safeName("u-"+id)))
	}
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
	if c.meta.Engine == "opencode" {
		return 409, errBody("Tasks go on by themselves only with Claude, not in OpenRouter chats")
	}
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
	case c.todos[i].Running:
		return 409, errBody("Claude is working on this task")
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

// holdQuestion keeps a question of the user's own conversation before the next task takes the
// chat: it becomes a task that waits for the answer. Caller holds c.mu. It gives the task's ID.
func (c *Chat) holdQuestion() string {
	if c.taskSession() == nil {
		return ""
	}
	last := c.lastAnswer()
	if !asksUser(last) {
		return ""
	}
	var said *Item
	for i := len(c.items) - 1; i >= 0 && said == nil; i-- {
		if c.items[i].Kind == "user" {
			said = c.items[i]
		}
	}
	if said == nil || said.From == saveFrom {
		return ""
	}
	i := -1
	for j, t := range c.todos {
		if t.Session != nil && t.Session.ID == c.session() {
			i = j
		}
	}
	if i < 0 {
		t := Todo{ID: "q-" + said.ID, Text: said.Text, Created: time.Now().UnixMilli(), Talk: true}
		t.event(evAdded, "talk")
		if len([]rune(t.Text)) < 25 { // "Yes", "Go on": says nothing in a list
			body, _ := splitReplies(last)
			t.Title = clip(oneLine(lastParagraph(body)), 80)
		} else if needsTitle(t.Text) {
			go c.titleTodo(t.ID, t.Text)
		}
		c.todos = append(c.todos, t)
		i = len(c.todos) - 1
	} else if c.todos[i].Running || c.todos[i].Answer != "" {
		return ""
	}
	body, replies := splitReplies(last)
	c.blockTask(i, lastParagraph(body), false)
	c.todos[i].Replies = replies
	id := c.todos[i].ID
	c.todosChanged()
	return id
}

// asksUser: the answer ends with a question.
func asksUser(answer string) bool {
	body, replies := splitReplies(answer)
	return len(replies) > 0 || strings.HasSuffix(strings.TrimRight(body, " \n*_)"), "?")
}

func lastParagraph(s string) string {
	s = strings.TrimSpace(s)
	return strings.TrimSpace(s[strings.LastIndex(s, "\n\n")+1:])
}

// taskCommand: `hegemon task done|blocked|stop|step|add`, from Claude in the chat.
func (c *Chat) taskCommand(how, text string) (string, error) {
	switch how {
	case "skip": // sessions started before there was "blocked"
		how = "blocked"
	case "done", "blocked", "stop", "step", "add":
	default:
		return "", errors.New(taskUsage)
	}
	c.mu.Lock()
	dir, t := c.projectDir(), Todo{}
	if i := c.todoAt(c.taskNow()); i >= 0 {
		t = c.todos[i]
	}
	c.mu.Unlock()
	if how == "blocked" {
		// The next task would be built on this one's unfinished work.
		if bad := t.offBranch(dir); bad != "" {
			return "", fmt.Errorf("the next task starts in this folder, and %s; then report", bad)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	switch how {
	case "add":
		return c.claudeAdds(text)
	case "step":
		i := c.todoAt(c.taskNow())
		if i < 0 {
			return "No task is being done here: nothing to log.", nil
		}
		c.todos[i].event(evStep, clip(oneLine(text), 300))
		c.todosChanged()
		return "Logged. Go on.", nil
	}
	if !c.inAuto() {
		i := c.todoAt(c.taskNow())
		if i < 0 {
			return "Noted. Auto mode isn't running here (the user is back): just tell them in your answer.", nil
		}
		// The user went on with the task in the chat, and it's settled there.
		if how == "done" {
			c.finishTask(c.todos[i].ID, clip(text, 1000))
		} else {
			c.blockTask(i, clip(text, 1000), false)
			c.todosChanged()
		}
		return "Noted. The user is here: tell them the same in your answer.", nil
	}
	if n := len(c.state.Background); n > 0 {
		return "", fmt.Errorf("%d background task(s) of this chat still run, and the next session would stop them: wait for them, or stop what isn't needed, then report", n)
	}
	c.setAuto(func(a *Auto) { a.Report, a.Said = how, clip(text, 1000) })
	return "Noted. End your turn now with one short sentence.", nil
}

// taskNow is the task this session works on: auto mode's, or one the user went on with in the chat.
// Caller holds c.mu.
func (c *Chat) taskNow() string {
	if c.inAuto() {
		return c.meta.Auto.Now
	}
	for _, t := range c.todos {
		if c.inSession(t) && t.Answer == "" {
			return t.ID
		}
	}
	return ""
}

func (c *Chat) claudeAdds(text string) (string, error) {
	n := 0
	for _, t := range c.todos {
		if t.By == "claude" {
			n++
		}
	}
	if n >= maxClaudeTasks {
		return "", fmt.Errorf("%d tasks you added are waiting already: mention this one in your report instead", n)
	}
	t := Todo{ID: newUUID(), Text: text, Created: time.Now().UnixMilli(), By: "claude"}
	t.event(evAdded, "claude")
	c.todos = append(c.todos, t)
	c.saveTasks() // gives it its key
	t = c.todos[len(c.todos)-1]
	card := t.short()
	c.put(&Item{ID: "task-" + t.ID, Kind: "task", Todo: &card})
	c.todosChanged()
	if needsTitle(t.Text) {
		go c.titleTodo(t.ID, t.Text)
	}
	return "Added to the end of the task list as " + t.Key + ". Go on with your own work.", nil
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
		n.Body = t.name() + "\n" + pushPreview(text)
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

const taskUsage = `usage: hegemon task done, blocked, stop or add, with the text on standard input; hegemon task step "<text>"`

func cmdTask(args []string) error {
	if len(args) >= 2 && args[0] == "step" {
		return askServer(localRequest{Cmd: "task", To: "step", Text: strings.Join(args[1:], " ")})
	}
	if len(args) != 1 {
		return errors.New(taskUsage)
	}
	text, err := taskFromStdin()
	if err != nil {
		return err
	}
	return askServer(localRequest{Cmd: "task", To: args[0], Text: text})
}

// TaskRow is a task in the list of all projects' (the main screen's Tasks): short, without its steps.
type TaskRow struct {
	Todo
	Chat    string `json:"chat"`
	Project string `json:"project"` // the chat's name, as in the list
}

const allDone = 30 // finished tasks of all projects in the list, the latest

// allTasks is every chat's tasks, then the latest finished ones of the last week.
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
	sort.Slice(done, func(i, j int) bool { return done[i].Done > done[j].Done })
	return append(out, done[:min(len(done), allDone)]...)
}

// short is the task for a row: its texts clipped, nothing the row doesn't show.
func (t Todo) short() Todo {
	t.Text, t.Skipped, t.Result = clip(t.Text, 300), clip(t.Skipped, 600), clip(t.Result, 400)
	t.Steps = t.steps() // the last one: what it's at
	t.Steps = t.Steps[max(0, len(t.Steps)-1):]
	t.Events, t.Runs, t.Session, t.Brief, t.Thumb, t.Asked = nil, nil, nil, "", "", ""
	return t
}
