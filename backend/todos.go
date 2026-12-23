package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A chat's task list ("Tasks" in the app; todos here, since tasks are also what Claude runs in the
// background). The user asked, Dec 23: while Claude works on one thing they find another that has
// nothing to do with it; sent as a message it lands in the middle of the current work, and both end
// up in one conversation. A task waits here, unseen by Claude, until the user starts it, one after
// another: two Claudes in one folder would overwrite each other's edits. Where it starts is Claude's
// to decide (the user, Dec 23: "I don't want to think about it"): it gets the task in the current
// conversation and does it there if it continues it, or saves the notes and moves it to a new
// session (decideTodo). The user can still say which.

type Todo struct {
	ID       string    `json:"id"`
	Key      string    `json:"key,omitempty"` // hgm-k7f3xq, what it's known by (tasks.go)
	Text     string    `json:"text"`
	Title    string    `json:"title,omitempty"` // of a long text (todo_titles.go)
	Created  int64     `json:"created"`         // unix ms
	Thumb    string    `json:"thumb,omitempty"` // the first picture's
	Pictures int       `json:"pictures,omitempty"`
	Files    []FileRef `json:"files,omitempty"`
	Secrets  int       `json:"secrets,omitempty"`
	Starting bool      `json:"starting,omitempty"` // it begins when the running turn ends

	// Auto mode (auto.go). It works on the task now; why it wasn't done, and whether something
	// broke rather than Claude deciding so (then it's tried again when auto mode is next on).
	Running bool   `json:"running,omitempty"`
	Skipped string `json:"skipped,omitempty"`
	Failed  bool   `json:"failed,omitempty"`
	// It continues the task before it: the same session; Ready once that one is done.
	Follows bool `json:"follows,omitempty"`
	Ready   bool `json:"ready,omitempty"`
	// What it needs from the conversation it was moved out of, written by Claude there.
	Brief string `json:"brief,omitempty"`
	Tries int    `json:"tries,omitempty"` // times sent: each message needs an ID of its own

	// The rest is task_work.go. Skipped is what it needs from the user (blocked), or what broke.
	Session  *TaskSession `json:"session,omitempty"`  // Claude's, where it was worked on
	Steps    []TaskStep   `json:"steps,omitempty"`    // what Claude logged, for the app (from Events)
	Events   []TaskEvent  `json:"events,omitempty"`   // the whole timeline (tasks.go)
	Runs     []TaskRun    `json:"runs,omitempty"`     // each go at it
	Work     *TaskWork    `json:"work,omitempty"`     // what the runs came to, for the app (task_session.go)
	Replies  []string     `json:"replies,omitempty"`  // possible answers to Skipped
	Answer   string       `json:"answer,omitempty"`   // the user's, not sent to Claude yet
	Asked    string       `json:"asked,omitempty"`    // what it answers
	Waits    string       `json:"waits,omitempty"`    // it continues this one, which is blocked
	Result   string       `json:"result,omitempty"`   // what came of it
	Done     int64        `json:"done,omitempty"`     // when (unix ms); it's in doneTodos then
	By       string       `json:"by,omitempty"`       // "claude": found on the way
	Talk     bool         `json:"talk,omitempty"`     // a conversation of the user's, kept for its question
	Reopened bool         `json:"reopened,omitempty"` // the user had more to say after it was done
}

// todoExtra is what's attached to a task, kept in a file of its own: too big for the app's list.
type todoExtra struct {
	Images  []imageIn `json:"images,omitempty"`
	Paths   []string  `json:"paths,omitempty"` // the files, saved on this Mac
	Secrets []string  `json:"secrets,omitempty"`
}

func todoPath(id string) string { return filepath.Join(stateDir, "todos", safeName(id)+".json") }

func readTodoExtra(id string) (x todoExtra, err error) {
	data, err := os.ReadFile(todoPath(id))
	if os.IsNotExist(err) {
		return x, nil // nothing attached
	}
	if err == nil {
		err = json.Unmarshal(data, &x)
	}
	return x, err
}

func writeTodoExtra(id string, x todoExtra) error {
	if len(x.Images)+len(x.Paths)+len(x.Secrets) == 0 {
		return nil
	}
	data, _ := json.Marshal(x)
	if err := os.MkdirAll(filepath.Dir(todoPath(id)), 0o700); err != nil {
		return err
	}
	return os.WriteFile(todoPath(id), data, 0o600)
}

// todoList is the tasks as the app gets them. Caller holds c.mu.
func (c *Chat) todoList() []Todo {
	out := make([]Todo, len(c.todos))
	for i, t := range c.todos {
		out[i] = t.forApp()
		out[i].Starting = t.ID == c.nextTodo
	}
	return out
}

// doneList is the finished tasks as the app gets them: the latest (the store has them all).
func (c *Chat) doneList() []Todo {
	out := []Todo{}
	for _, t := range c.doneTodos[:min(len(c.doneTodos), keepDone)] {
		out = append(out, t.forApp())
	}
	return out
}

// todosChanged saves the tasks and shows them. Caller holds c.mu.
func (c *Chat) todosChanged() {
	c.saveTasks()
	c.showTasks()
	list, done := c.todoList(), c.doneList()
	c.emit(Event{Op: "todos", Todos: &list, DoneTodos: &done})
	listChanged()
}

func (c *Chat) todoAt(id string) int {
	for i, t := range c.todos {
		if t.ID == id {
			return i
		}
	}
	return -1
}

// addTodo: POST /api/chats/:id/todos, the same body as a message.
func addTodo(id string, body json.RawMessage) (status int, resp any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	var in messageIn
	if err := json.Unmarshal(body, &in); err != nil {
		return 400, errBody("bad request")
	}
	if in.empty() {
		return 400, errBody("Empty task")
	}
	if in.ClientID == "" {
		in.ClientID = newUUID()
	}
	t := Todo{ID: in.ClientID, Text: strings.TrimSpace(in.Text), Created: time.Now().UnixMilli(), Pictures: len(in.Images), Secrets: len(in.Secrets)}
	t.event(evAdded, "")
	ok := map[string]any{"ok": true, "id": t.ID}
	c.mu.Lock()
	// The same request again, its answer lost; the task may have started by now.
	known := c.todoAt(t.ID) >= 0 || c.isDone(t.ID) || c.item("u-"+t.ID) != nil
	oc, dir := c.meta.Engine == "opencode", c.projectDir()
	c.mu.Unlock()
	if known {
		return 200, ok
	}
	if oc && len(in.Images) > 0 {
		return 400, errBody("Pictures don't go to OpenRouter chats yet")
	}
	x := todoExtra{Images: in.Images}
	if len(in.Images) > 0 {
		t.Thumb = in.Images[0].Thumb
	}
	if len(in.Files) > 0 {
		var err error
		if x.Paths, err = fetchFiles(filepath.Join(filesDir(id), safeName("u-"+t.ID)), in.Files); err != nil {
			log.Printf("chat %s: a task's files: %v", id[:8], err)
			return 502, errBody("Couldn't get the file: " + err.Error())
		}
		for i, p := range x.Paths {
			t.Files = append(t.Files, FileRef{Name: filepath.Base(p), Size: in.Files[i].Size})
		}
	}
	if len(in.Secrets) > 0 {
		var err error
		if x.Secrets, err = addSecrets(dir, in.Secrets); err != nil {
			return 400, errBody("Couldn't keep the secret: " + err.Error())
		}
	}
	if err := writeTodoExtra(t.ID, x); err != nil {
		dropSecrets(x.Secrets)
		return 500, errBody(err.Error())
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.todoAt(t.ID) < 0 {
		c.todos = append(c.todos, t)
		c.todosChanged()
		if needsTitle(t.Text) {
			go c.titleTodo(t.ID, t.Text)
		}
		go c.autoStep()
	}
	return 200, ok
}

// editTodo: PATCH /api/chats/:id/todos {id, text} or {id, follows}.
func editTodo(id string, body json.RawMessage) (int, any) {
	var in struct {
		ID      string  `json:"id"`
		Text    *string `json:"text"`
		Follows *bool   `json:"follows"`
	}
	json.Unmarshal(body, &in)
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.todoAt(in.ID)
	if i < 0 {
		return 404, errBody("No such task")
	}
	if c.todos[i].Running {
		return 409, errBody("Claude is working on this task")
	}
	if in.Follows != nil {
		c.todos[i].Follows, c.todos[i].Ready, c.todos[i].Waits = *in.Follows, false, ""
	}
	if in.Text == nil {
		c.todosChanged()
		return 200, map[string]bool{"ok": true}
	}
	text := strings.TrimSpace(*in.Text)
	if t := c.todos[i]; text == "" && t.Pictures+len(t.Files)+t.Secrets == 0 {
		return 400, errBody("Empty task")
	}
	if text != c.todos[i].Text {
		c.todos[i].Text, c.todos[i].Title = text, ""
		c.todos[i].event(evEdited, text)
		c.unblock(i) // the answer it was waiting for, likely
		if needsTitle(text) {
			go c.titleTodo(in.ID, text)
		}
	}
	c.todosChanged()
	return 200, map[string]bool{"ok": true}
}

// orderTodos: POST /api/chats/:id/ordertodos {ids}. A task the app didn't know of stays at the end.
func orderTodos(id string, body json.RawMessage) (int, any) {
	var in struct {
		IDs []string `json:"ids"`
	}
	json.Unmarshal(body, &in)
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	rest := c.todos
	var out []Todo
	for _, want := range in.IDs {
		for i, t := range rest {
			if t.ID == want {
				out = append(out, t)
				rest = append(append([]Todo{}, rest[:i]...), rest[i+1:]...)
				break
			}
		}
	}
	// The one being done stays first: what continues it is found by its place.
	c.todos = append(out, rest...)
	for i, t := range c.todos {
		if t.Running && i > 0 {
			c.todos = append(append([]Todo{t}, c.todos[:i]...), c.todos[i+1:]...)
			break
		}
	}
	c.todosChanged()
	return 200, map[string]bool{"ok": true}
}

// deleteTodo: DELETE /api/chats/:id/todos?todo=, with what was attached.
func deleteTodo(id, todo string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.nextTodo != "" && c.nextTodo == todo {
		return 409, errBody("This task is starting: stop Claude first")
	}
	if i := c.todoAt(todo); i >= 0 && c.todos[i].Running {
		return 409, errBody("Claude is working on this task: stop it first")
	}
	for i, t := range c.doneTodos {
		if t.ID == todo {
			c.forgetDone(i)
			dropTask(todo)
			c.todosChanged()
			break
		}
	}
	if c.todoAt(todo) >= 0 {
		c.releaseWaiting(todo)
		if x, err := readTodoExtra(todo); err == nil {
			dropSecrets(x.Secrets)
		}
		os.RemoveAll(filepath.Join(filesDir(id), safeName("u-"+todo)))
		dropTask(todo)
		c.removeTodo(todo)
	}
	return 200, map[string]bool{"ok": true}
}

// removeTodo takes a task off the list. Caller holds c.mu.
func (c *Chat) removeTodo(todo string) {
	if i := c.todoAt(todo); i >= 0 {
		c.todos = append(append([]Todo{}, c.todos[:i]...), c.todos[i+1:]...)
		os.Remove(todoPath(todo))
		if !c.isDone(todo) {
			leftForChat(todo)
		}
	}
	if c.nextTodo == todo {
		c.nextTodo = ""
	}
	c.todosChanged()
}

const saveText = "Save what a later session needs to the project's notes."

const saveFrom = "Before the next task"

const saveNote = `<hegemon-note>
The user pressed Start on another task of this project, one they had put aside. When this turn ends, the app opens a new session that knows nothing of this conversation and starts that task there; it isn't yours to start. Before that, save to the project's notes (its CLAUDE.md, or where it keeps them) what a later session needs from this conversation and isn't there yet: decisions and their reasons, what was tried, what is left unfinished. Briefly, and nothing the code or the git history already says. If the project commits its notes, commit only them. If there is nothing worth saving, change nothing. Do no other work, ask nothing, and end with one short sentence.
</hegemon-note>`

func todoNote(t Todo) string {
	return "<hegemon-note>\n" + todoStory(t) + "\n</hegemon-note>"
}

// todoStory is how the task got here.
func todoStory(t Todo) string {
	s := keyNote(t) + "The user put this task aside on " + time.UnixMilli(t.Created).Format("Jan 2, 15:04")
	if t.Skipped != "" {
		s += fmt.Sprintf(". Auto mode took it while they were away and left it undone: %q. They have started it themselves now, and are here to answer.", t.Skipped)
	} else {
		s += ", while you were on something else, and has started it now. The project may have changed since then."
	}
	if t.Brief != "" {
		s += "\n\nWhat it needs from the previous session, written by Claude there:\n" + t.Brief
	}
	return s
}

// decideNote goes with a task into the conversation that's there: do it here, or move it.
func decideNote(t Todo, tokens int) string {
	return "<hegemon-note>\n" + todoStory(t) + fmt.Sprintf(`

First decide where to do it, by yourself: don't ask the user, and don't explain the choice.
- Here, if it continues this conversation or leans on what was said in it. Then just do it.
- In a new session, if it has little to do with this conversation, or the conversation is already long (over %s tokens; it's %s now) and the task is more than a small follow-up. Then don't start on it. Save to the project's notes what a later session needs and isn't there yet, briefly (if the project commits its notes, commit only them), and run

hegemon fresh <<'EOF'
<what the task needs from this conversation: what "this" or "that" in it means, decisions, files, what's unfinished; or "Nothing">
EOF

and end your turn with one short sentence. The app sends the task there itself, word for word and with its attachments, along with that text.
If you can't tell, take the new session with a good explanation. If the command is refused, do the task here.
</hegemon-note>`, shortTokens(settings().LongFrom), shortTokens(tokens))
}

// heldTodo is a task sent into the conversation, off the list, that may still move to a new session.
type heldTodo struct {
	todo  Todo
	extra todoExtra
}

// decideTodo sends the task into the current conversation, where Claude decides whether to do it
// there or have it moved (hegemon fresh: moveDecided).
func (c *Chat) decideTodo(todo string) (int, any) {
	c.mu.Lock()
	i := c.todoAt(todo)
	if i < 0 {
		c.mu.Unlock()
		return 404, errBody("No such task")
	}
	c.todos[i].Tries++
	t, tokens := c.todos[i], c.meta.ContextTokens
	c.mu.Unlock()
	x, err := readTodoExtra(todo)
	if err != nil {
		return 500, errBody("Couldn't read what's attached to the task: " + err.Error())
	}
	in := t.message(x)
	in.note = decideNote(t, tokens)
	status, resp := c.send(in)
	if status == 200 {
		c.mu.Lock()
		if i := c.todoAt(todo); i >= 0 {
			c.todos[i].runStart(c.projectDir())
			c.todos[i].event(evStarted, "here")
			t = c.todos[i]
			c.saveTasks()
		}
		c.removeTodo(todo)
		c.deciding = &heldTodo{t, x}
		c.mu.Unlock()
	}
	return status, resp
}

// moveDecided: Claude chose a new session. The task is back at the top of the list, and starts when
// the turn ends (runFresh); called off, it stays there. Caller holds c.mu.
func (c *Chat) moveDecided(brief string) {
	h := c.deciding
	c.deciding = nil
	t := h.todo
	if t.Brief = brief; strings.EqualFold(strings.Trim(brief, " .\n"), "nothing") {
		t.Brief = ""
	}
	if err := writeTodoExtra(t.ID, h.extra); err != nil {
		log.Printf("chat %s: a task's attachments: %v", c.meta.ID[:8], err)
	}
	c.todos = append([]Todo{t}, c.todos...)
	c.nextTodo = t.ID
	c.todosChanged()
}

// message is the task as the user's message. Its ID is new each time it's sent.
func (t Todo) message(x todoExtra) messageIn {
	id := t.ID
	if t.Tries > 1 {
		id = fmt.Sprintf("%s-%d", t.ID, t.Tries)
	}
	in := messageIn{Text: t.Text, ClientID: id, From: "From tasks", Images: x.Images, paths: x.Paths, secretIDs: x.Secrets, noLong: true}
	for _, f := range t.Files {
		in.Files = append(in.Files, fileIn{Name: f.Name, Size: f.Size})
	}
	return in
}

// startTodo: POST /api/chats/:id/starttodo {id, here}. Without "here" (and with nothing else in the
// settings) Claude decides where
// (decideTodo); true is this conversation; false a new session, after one more turn in the old one
// for its notes (and so for an OpenRouter chat, which has no `hegemon fresh`, and a command, which
// nothing may be said before).
func startTodo(id string, body json.RawMessage) (int, any) {
	var in struct {
		ID   string `json:"id"`
		Here *bool  `json:"here"`
	}
	json.Unmarshal(body, &in)
	if how := settings().StartTask; in.Here == nil && how != "auto" {
		here := how == "here"
		in.Here = &here
	}
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	if c.inAuto() {
		c.mu.Unlock()
		return 409, errBody("Auto mode is in the middle of a task: turn it off first")
	}
	decide := in.Here == nil && c.meta.Engine != "opencode" && !(c.meta.Auto != nil && c.meta.Auto.On)
	if i := c.todoAt(in.ID); i >= 0 && strings.HasPrefix(c.todos[i].Text, "/") {
		decide = false
	}
	here := in.Here != nil && *in.Here
	i, busy, bg, talk := c.todoAt(in.ID), c.busy() || len(c.queued) > 0, len(c.state.Background), c.hasConversation()
	c.mu.Unlock()
	switch {
	case i < 0:
		return 404, errBody("No such task")
	case busy:
		return 409, errBody("Claude is working: start it when it's done, or stop it first")
	case decide && talk:
		return c.decideTodo(in.ID)
	case !here && talk && bg > 0:
		return 409, errBody("Something still runs in the background here, and a new session would stop it. Wait for it, or start the task in this conversation.")
	case !here && talk:
		return c.send(messageIn{Text: saveText, From: saveFrom, note: saveNote, next: in.ID, noLong: true})
	}
	return c.sendTodo(in.ID)
}

// hasConversation: Claude has answered something in this session. Caller holds c.mu.
func (c *Chat) hasConversation() bool {
	for i := len(c.items) - 1; i >= 0; i-- {
		switch c.items[i].Kind {
		case "fresh":
			return false
		case "turn", "compact":
			return c.meta.Started
		}
	}
	return false
}

// sendTodo sends the task as the user's message, and takes it off the list once it's sent. The
// message has the task's id, so it can't go twice.
func (c *Chat) sendTodo(todo string) (status int, resp any) {
	c.mu.Lock()
	i := c.todoAt(todo)
	if i < 0 {
		c.mu.Unlock()
		return 404, errBody("No such task")
	}
	// In auto mode it stays in the list until Claude reports on it.
	a := c.meta.Auto
	if a == nil {
		a = &Auto{}
	}
	// An answered one goes on by itself also with auto mode off.
	auto := a.On || a.Now == todo || c.todos[i].Answer != ""
	c.todos[i].Tries++
	t := c.todos[i]
	back := c.inSession(t) && (t.Tries > 1 || t.Answer != "")
	if auto {
		c.todos[i].Running = true
		c.unblock(i)
		c.todos[i].runStart(c.projectDir())
		c.todos[i].event(evStarted, "")
		clean := a.Clean || !c.hasConversation()
		c.setAuto(func(a *Auto) { a.Now, a.Clean, a.Err, a.Until, a.Report, a.Said = todo, clean, "", 0, "", "" })
		c.todosChanged()
	}
	c.mu.Unlock()
	if auto {
		defer func() {
			if status != 200 {
				c.mu.Lock()
				// Not autoRelease: the count of failures (Tries) goes on.
				c.setAuto(func(a *Auto) { a.Now = "" })
				if i := c.todoAt(todo); i >= 0 {
					c.todos[i].Running = false
				}
				c.todosChanged()
				c.mu.Unlock()
			}
		}()
	}
	x, err := readTodoExtra(todo)
	if err != nil {
		return 500, errBody("Couldn't read what's attached to the task: " + err.Error())
	}
	in := t.message(x)
	if auto && t.Answer != "" {
		if back {
			in = messageIn{Text: t.Answer, ClientID: in.ClientID, From: "Your answer to a task", noLong: true}
		} else {
			in.Text += "\n\n" + t.Answer
		}
	}
	if !strings.HasPrefix(in.Text, "/") { // nothing may go before a command
		in.note = todoNote(t)
		if auto {
			in.note = autoNote(t, back)
		}
	}
	status, resp = c.send(in)
	if status == 200 && auto {
		c.mu.Lock()
		if i := c.todoAt(todo); i >= 0 && c.todos[i].Answer == t.Answer {
			c.todos[i].Answer, c.todos[i].Asked = "", ""
			c.todosChanged()
		}
		c.mu.Unlock()
	}
	if status == 200 && !auto {
		c.mu.Lock()
		if i := c.todoAt(todo); i >= 0 { // kept in the store as started in the conversation
			c.todos[i].runStart(c.projectDir())
			c.saveTasks()
		}
		c.removeTodo(todo)
		c.mu.Unlock()
	}
	return status, resp
}

func (c *Chat) isDone(id string) bool {
	for _, t := range c.doneTodos {
		if t.ID == id {
			return true
		}
	}
	return false
}
