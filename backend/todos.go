package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// A project's task list ("Tasks" in the app; todos here, since tasks are also what Claude runs in the
// background). The user asked, Dec 23: while Claude works on one thing they find another that has
// nothing to do with it; sent as a message it lands in the middle of the current work, and both end
// up in one conversation. A task waits here for its turn (auto.go), one after another: two Claudes in
// one folder would overwrite each other's edits. Each is done in a conversation of its own (rooms.go),
// by itself or started by hand; one that continues another goes on in that one's.

// Todo is what's kept, with what the server works out for the app; that gets a wireTodo (wire.go).
type Todo struct {
	ID       string    `json:"id"`
	Key      string    `json:"key,omitempty"` // t-k7f3xq, what it's known by (tasks.go)
	Text     string    `json:"text"`
	Title    string    `json:"title,omitempty"`  // from who added it (todo_titles.go)
	Created  int64     `json:"created"`          // unix ms
	Queued   int64     `json:"queued,omitempty"` // since when it could start by itself, if not at once: let go, or what it waited for is over (task_pauses.go)
	Thumb    string    `json:"thumb,omitempty"`  // the first picture's
	Pictures int       `json:"pictures,omitempty"`
	Files    []FileRef `json:"files,omitempty"`
	Secrets  int       `json:"secrets,omitempty"`
	// It starts by itself in its turn; false (also for those from before Dec 23) and it waits for Start.
	Auto bool `json:"auto"`
	Go   bool `json:"go,omitempty"` // the user pressed Start: it's next
	// It changes nothing in the project's files: beside the queue, in a session that can't write there (lanes.go).
	ReadOnly bool `json:"readonly"`
	// Where two go at once (copies.go): no other that changes files beside it.
	Alone bool `json:"alone"`
	// What does it, if that was named: a model, or claudeNamed; "" and it goes by the chat's (codex_tasks.go). A finished
	// one's is who did it, "" for Claude. To the app always the model that does it, and Chosen, never saved: it was named.
	Model string `json:"model"`
	// The level it thinks at, chosen with the model ("" is the usual one): the chat's when Model is "" (effort.go).
	Effort string `json:"effort,omitempty"`
	Chosen bool   `json:"chosen,omitempty"`
	// For the app, never saved: what it took from the OpenRouter balance, in dollars, while there was one.
	Cost float64 `json:"cost,omitempty"`
	Room string  `json:"room,omitempty"` // its conversation (rooms.go)
	Sent bool    `json:"sent,omitempty"` // Claude in it has the text
	// The key of the task whose session does this one along with it, until it's reported on (together.go).
	Group string `json:"group,omitempty"`
	// For the app, never saved: the keys of those done in one session with it.
	With []string `json:"with,omitempty"`
	// The text was changed since Claude in it got it (task_edit.go).
	Changed bool `json:"changed,omitempty"`

	// Claude works on the task now; why it wasn't done, and whether something
	// broke rather than Claude deciding so (then it's tried again when the queue is let go).
	Running bool   `json:"running,omitempty"`
	Skipped string `json:"skipped,omitempty"`
	Failed  bool   `json:"failed,omitempty"`
	// For the apps, with Skipped: the agent that has to be signed in to (forApp, signedOutAgent).
	SignIn string `json:"signin,omitempty"`
	// It continues the task before it: the same session; Ready once that one is done.
	Follows bool `json:"follows,omitempty"`
	Ready   bool `json:"ready,omitempty"`
	// Where it was put on purpose, until it starts (order.go).
	Place *Place `json:"place,omitempty"`
	// The task it follows, once that has started: others may come between them on the list.
	After string `json:"after,omitempty"`
	// Whose session it goes on in: kept once that one is done, and told to the app before that too (continues.go).
	Continues *Continued `json:"continues,omitempty"`
	// What it needs from the conversation it was moved out of, written by Claude there.
	Brief string `json:"brief,omitempty"`
	Tries int    `json:"tries,omitempty"` // times sent: each message needs an ID of its own

	// The rest is task_work.go. Skipped is what it needs from the user (blocked), or what broke.
	Session *TaskSession `json:"session,omitempty"` // Claude's, the one in its room
	Steps   []TaskStep   `json:"steps,omitempty"`   // what Claude logged, for the app (from Events)
	Events  []TaskEvent  `json:"events,omitempty"`  // the whole timeline (tasks.go)
	Runs    []TaskRun    `json:"runs,omitempty"`    // each go at it
	// For the app, never saved: while it's being done, it waits till then (unix ms) for a limit or after an error.
	Until int64 `json:"until,omitempty"`
	// The same: what holds it is a used-up limit of the agent that does it.
	Limit bool `json:"limit,omitempty"`
	// With Limit: it isn't used up, so much of it is left, in percent, and kept for the chats (spare.go).
	Spare int `json:"spare,omitempty"`
	// With that: it's the user's ceiling for tasks that is reached, in percent. And why a new one waits though there's enough (pace.go).
	Cap  int    `json:"cap,omitempty"`
	Pace *Paced `json:"pace,omitempty"`
	// The same: "waits" for its turn to merge, or has it, "now" (copies.go).
	Merge string `json:"merge,omitempty"`
	// What its conversation left running in the background, for the app; never saved.
	Background []BgTask  `json:"background,omitempty"`
	Work       *TaskWork `json:"work,omitempty"`        // what the runs came to, for the app (task_session.go)
	Replies    []string  `json:"replies,omitempty"`     // possible answers to Skipped
	Answer     string    `json:"answer,omitempty"`      // the user's, not sent to Claude yet
	AnswerWith *Attached `json:"enclosed,omitempty"`    // what came with it (answer.go)
	AnswerID   string    `json:"answer_id,omitempty"`   // of the last request that brought one
	AnswerFrom []string  `json:"answer_from,omitempty"` // the chat's messages whose attachments went with one
	Asked      string    `json:"asked,omitempty"`       // what it answers
	Waits      string    `json:"waits,omitempty"`       // it continues this one, which is blocked
	Result     string    `json:"result,omitempty"`      // what came of it
	Done       int64     `json:"done,omitempty"`        // when (unix ms); it's in doneTodos then
	Member     string    `json:"member,omitempty"`      // who of the members set it (members.go); none: not known, or nobody, as with By
	By         string    `json:"by,omitempty"`          // "claude", "codex": found on the way; "chat": asked for in the chat; "script": sent by a program (send.go); "schedule": a run of one (schedules.go)
	Talk       bool      `json:"talk,omitempty"`        // before rooms: a conversation kept for its question
	Reopened   bool      `json:"reopened,omitempty"`    // the user had more to say after it was done
	Ran        string    `json:"ran,omitempty"`         // the id of the Claude model that did it, noted once it's done (task_stats.go)
	// For the app, never saved: a running one's work so far is the time since Began (unix ms), and most like it in the
	// project take from Usual[0] to Usual[1] minutes (task_stats.go).
	Began int64 `json:"began,omitempty"`
	Usual []int `json:"usual,omitempty"`

	// What the user said about it in a talk, and the agent hasn't answered yet (task_talk.go); Thread is for the app, never
	// saved: what was said since the last report. Talked: the answer came out of a talk, which the session knows.
	Talking *TaskTalk  `json:"talking,omitempty"`
	Thread  []TalkLine `json:"thread,omitempty"`
	Talked  bool       `json:"talked,omitempty"`

	// Between projects (links.go): the links it's done for; put aside until others' work is there; the link by which
	// it asked the one it's done for (the question is in Asked); what the user agreed to; who said Answer, if not the user.
	For      []string `json:"for,omitempty"`
	Parked   bool     `json:"parked,omitempty"`
	Relay    string   `json:"relay,omitempty"`
	Agreed   string   `json:"agreed,omitempty"`
	AnswerBy string   `json:"answer_by,omitempty"`
	// Steps that only the user can let through: asked about, allowed, denied (permits.go). Never to the app, the question has them.
	Permits []Permit `json:"permits,omitempty"`
	// The parts of Skipped, for the inbox (brief.go); how often the manager was asked whether it still stands (context.go).
	Need    *Brief `json:"need,omitempty"`
	Checked int    `json:"checked,omitempty"`
	// The copy of the project that stays its own while it waits for a long command (long.go).
	Holds int `json:"holds,omitempty"`
	// For the app, never saved: its long commands that run now, and why its place isn't given to another meanwhile (keepsPlaceFor).
	Long  []LongTask `json:"long,omitempty"`
	Keeps string     `json:"keeps,omitempty"`
	// The shared things its commands hold or wait for, while anybody waits (line_move.go).
	Lines []LineView `json:"things,omitempty"`
	// Finished, and put aside till it can be merged (merging.go): since when (unix ns).
	MergeAt int64 `json:"finished,omitempty"`

	// Cancelled (cancel.go): it's in doneTodos, Result is why; how it stood, never to the app; "folder": what it did
	// stays in the project's folder; and, of one still to do, what it was to continue.
	Cancelled bool   `json:"cancelled,omitempty"`
	Was       *Todo  `json:"was,omitempty"`
	Left      string `json:"left,omitempty"`
	Lost      *Lost  `json:"lost,omitempty"`
	// Its changes taken out of the project again once it was done, and put back (undo.go); one asked for and not done yet; for the app, never
	// saved: since when they're out.
	Undos   []UndoMark `json:"undos,omitempty"`
	Undoing *Undoing   `json:"undoing,omitempty"`
	Undone  int64      `json:"undone,omitempty"`
	// Why no copy of the project could be made for it: it's done in the project's folder itself, once that's free (noPlace).
	NoCopy string `json:"no_copy,omitempty"`
	// For the app, never saved: the task it's merged after.
	MergeAfter *Named `json:"behind,omitempty"`
	// Another task's question that it answers now, out of turn (links_asked.go).
	Answering *Answering `json:"answering,omitempty"`
	// For the app, never saved: why it doesn't start yet (Chat.stands).
	Stands string `json:"stands,omitempty"`
	// What it made outside the project: what was removed, what stays and why (made.go).
	Made []MadeThing `json:"made,omitempty"`
	// What of it was sent to the repositories' servers for review, and what its agent wrote for that (requests.go).
	Requests []Request      `json:"requests,omitempty"`
	Drafts   []RequestDraft `json:"drafts,omitempty"`
	// For the app, never saved: what it waits for, and what goes on after it.
	Awaits []Linked `json:"awaits,omitempty"`
	Next   []Linked `json:"next,omitempty"`
}

// Named is a task by its key and name.
type Named struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// todoExtra is what's attached to a task, kept in a file of its own: too big for the app's list.
type todoExtra struct {
	Images  []imageIn `json:"images,omitempty"`
	Paths   []string  `json:"paths,omitempty"` // the files, saved on this Mac
	Secrets []string  `json:"secrets,omitempty"`
	Lent    []string  `json:"lent,omitempty"` // secrets of a message in the chat: not deleted with the task
}

func todoPath(id string) string { return filepath.Join(stateDir, "todos", safeName(id)+".json") }

func readTodoExtra(id string) (todoExtra, error) { return readExtra(todoPath(id)) }

func readExtra(path string) (x todoExtra, err error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return x, nil // nothing attached
	}
	if err == nil {
		err = json.Unmarshal(data, &x)
	}
	return x, err
}

func writeTodoExtra(id string, x todoExtra) error { return writeExtra(todoPath(id), x) }

func writeExtra(path string, x todoExtra) error {
	if len(x.Images)+len(x.Paths)+len(x.Secrets)+len(x.Lent) == 0 {
		return nil
	}
	data, _ := json.Marshal(x)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return writeAside(path, data)
}

// todoList is the tasks as the app gets them. Caller holds c.mu.
func (c *Chat) todoList() []Todo {
	out := make([]Todo, len(c.todos))
	for i, t := range c.todos {
		out[i] = c.withDoer(t).forApp()
		out[i].Long = longList(t.ID)
		out[i].Lines = linesOf(t.ID)
		if t.Running {
			out[i].Background = roomBackground(t.Room)
			j, _ := c.auto().lead(t.ID)
			if j.Until > time.Now().UnixMilli() && (j.Sent || j.Err != "") { // else it's on its way to another agent
				out[i].Until = j.Until
				out[i].Limit = isLimit(j.Err) || j.Spare
				if j.Spare {
					out[i].Spare, out[i].Cap = spareLeft(out[i].Model), cappedAt(out[i].Model) // 0: used up since
				}
			}
			out[i].Merge = j.Merge
			out[i].Keeps = j.Waits
		} else if t.Skipped == "" && t.Waits == "" && (t.Auto || t.asked()) {
			if _, out[i].Limit = taskLimit(out[i].Model); out[i].Limit {
				out[i].Spare, out[i].Cap = spareLeft(out[i].Model), cappedAt(out[i].Model)
			} else if t.Auto && !c.auto().Paused {
				out[i].Pace = c.pacedTask(t)
			}
			out[i].Stands = c.stands(t)
			if f := c.mergeAfter(); f != nil && t.toMerge() {
				out[i].MergeAfter = &Named{f.Key, f.name()}
			}
		}
	}
	return out
}

// doneList is the finished tasks as the app gets them: the latest (the store has them all).
func (c *Chat) doneList() []Todo {
	out := []Todo{}
	for i, t := range c.doneTodos {
		if i >= keepDone && !t.inReview() {
			continue
		}
		out = append(out, c.withContinued(t).forApp())
	}
	return out
}

// todosChanged saves the tasks and shows them. Caller holds c.mu.
func (c *Chat) todosChanged() {
	c.saveTasks()
	c.showTasks()
	c.emitTodos()
}

// emitTodos sends the tasks to the app. Caller holds c.mu.
func (c *Chat) emitTodos() {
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
	var in struct {
		messageIn
		Auto     *bool `json:"auto"`
		ReadOnly bool  `json:"readonly"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		return 400, errBody("bad request")
	}
	if in.empty() {
		return 400, errBody("Empty task")
	}
	if in.ClientID == "" {
		in.ClientID = newUUID()
	}
	t := Todo{ID: in.ClientID, Text: strings.TrimSpace(in.Text), Created: time.Now().UnixMilli(), Pictures: len(in.Images), Secrets: len(in.Secrets),
		Auto: in.Auto == nil || *in.Auto, ReadOnly: in.ReadOnly, Member: in.Member}
	t.event(evAdded, "")
	ok := map[string]any{"ok": true, "id": t.ID}
	c.mu.Lock()
	// The same request again, its answer lost; the task may have started by now.
	known := c.todoAt(t.ID) >= 0 || c.isDone(t.ID)
	dir := c.projectDir()
	c.mu.Unlock()
	if known {
		return 200, ok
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
		if x.Secrets, err = addSecrets(dir, in.Secrets, in.SharedSecrets...); err != nil {
			return 400, errBody("Couldn't keep the secret: " + err.Error())
		}
	}
	if err := writeTodoExtra(t.ID, x); err != nil {
		dropSecrets(x.Secrets)
		return 500, errBody(err.Error())
	}
	c.unarchive() // as a message to it does
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.todoAt(t.ID) < 0 {
		c.todos = append(c.todos, t)
		c.saveTasks()
		if err := c.notKept(t.ID); err != nil {
			dropSecrets(x.Secrets)
			os.RemoveAll(filepath.Join(filesDir(id), safeName("u-"+t.ID)))
			return 500, errBody(err.Error())
		}
		c.todosChanged()
		c.stepSoon()
	}
	return 200, ok
}

// notKept: a new task the disk didn't take isn't added, and whoever added it hears why: else it would be gone after a restart, unseen.
// nil: it's on the disk. Caller holds c.mu.
func (c *Chat) notKept(id string) error {
	i := c.todoAt(id)
	if i < 0 {
		return nil
	}
	err := lateError(taskFile(c.todos[i].Key))
	if err == nil {
		return nil
	}
	dropTask(id)
	c.removeTodo(id)
	return errors.New("The task isn't added, it can't be saved: " + diskTrouble(err))
}

// byChat: the task goes by the chat's model again.
const byChat = "chat"

// editTodo: PATCH /api/chats/:id/todos {id, text} (only apps from before Dec 24: task_edit.go), {id, follows}, {id, auto}, {id, readonly}, {id, alone} or {id, model}.
func editTodo(id string, body json.RawMessage) (int, any) {
	var in struct {
		ID      string  `json:"id"`
		Text    *string `json:"text"`
		Follows *bool   `json:"follows"`
		Auto    *bool   `json:"auto"`

		ReadOnly *bool `json:"readonly"`
		Alone    *bool `json:"alone"`

		Model  *string `json:"model"`
		Effort string  `json:"effort"` // with Model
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
	if c.todos[i].Running && (in.Model == nil || in.Text != nil || in.Follows != nil || in.Auto != nil || in.ReadOnly != nil || in.Alone != nil) {
		return 409, coded(whyBusy, errBody(c.withDoer(c.todos[i]).by()+" is working on this task"))
	}
	if in.Model != nil && *in.Model != "" && *in.Model != claudeNamed && *in.Model != byChat && engineOf(*in.Model) == "" &&
		!slices.ContainsFunc(availableModels(), func(m modelInfo) bool { return m.Value == *in.Model }) {
		return 400, errBody("A task is done by Claude, Codex, OpenCode or Antigravity")
	}
	if in.Follows != nil {
		if t := &c.todos[i]; t.Ready && !t.begun() { // else it would still go on in that one's session
			t.Room, t.Session = "", nil
		}
		c.todos[i].Continues = nil
		c.todos[i].Follows, c.todos[i].Ready, c.todos[i].Waits, c.todos[i].Lost = *in.Follows, false, "", nil
		c.todos[i].After = ""
		if *in.Follows && i > 0 {
			for k := range c.todos { // what was to go on after that one goes on after this one: two at once would lose their way without it
				if k != i && c.todos[k].After == c.todos[i-1].ID && !c.todos[k].Ready {
					c.todos[k].After = c.todos[i].ID
				}
			}
			if c.todos[i-1].Running {
				c.todos[i].After = c.todos[i-1].ID
			}
		}
	}
	if in.Auto != nil {
		if *in.Auto && !c.todos[i].Auto {
			c.todos[i].queuedNow()
		}
		if c.todos[i].Auto, c.todos[i].Go = *in.Auto, false; *in.Auto {
			c.todos[i].Lost = nil
		}
	}
	if in.ReadOnly != nil {
		c.todos[i].ReadOnly = *in.ReadOnly
	}
	if in.Alone != nil {
		c.todos[i].Alone = *in.Alone
	}
	if in.Model != nil {
		m := *in.Model
		if m == byChat {
			m = ""
		} else if m == "" && c.meta.Engine != "" { // "Claude", from an app that couldn't yet leave it to the chat
			m = claudeNamed
		}
		effort := in.Effort
		if m == "" {
			effort = ""
		} else if m != claudeNamed {
			m, effort = leveled(m, effort)
		}
		t := c.todos[i]
		t.Model, t.Effort = m, effort
		if t.Running { // it goes on from where it is, with what's done in the same session
			if j, on := c.auto().lead(t.ID); on && j.Report != "" {
				return 409, errBody("It has just reported: look again in a moment")
			}
			model, level := c.goesBy(t)
			if err := c.moveRunning(t.ID, model, level); err != nil {
				return 409, errBody(err.Error())
			}
			for _, id := range c.together(t.ID) {
				o := &c.todos[c.todoAt(id)]
				o.Model, o.Effort = m, effort
			}
		} else if t.Failed && agentsFault(t.Skipped) && payer(c.modelFor(t)) != payer(c.modelFor(c.todos[i])) {
			c.todos[i].Model, c.todos[i].Effort = m, effort
			c.unblock(i) // what it lacked was its agent's
		}
		c.todos[i].Model, c.todos[i].Effort = m, effort
	}
	c.stepSoon()
	if in.Text == nil {
		c.todosChanged()
		return 200, map[string]bool{"ok": true}
	}
	text := strings.TrimSpace(*in.Text)
	if t := c.todos[i]; text == "" && t.Pictures+len(t.Files)+t.Secrets == 0 {
		return 400, errBody("Empty task")
	}
	if text != c.todos[i].Text {
		c.todos[i].setText(text, Author{Kind: auUser})
		c.unblock(i) // the answer it was waiting for, likely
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
	rest, was := c.todos, c.inLine()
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
	c.todos = append(out, rest...)
	// Those being done come first.
	slices.SortStableFunc(c.todos, func(a, b Todo) int {
		return cmp.Compare(btoi(b.Running), btoi(a.Running))
	})
	moved := dragged(was, c.inLine())
	// What follows one that isn't being done goes by its place again, but where the user's Start or answer
	// had put them apart, or the manager had and neither was dragged now.
	for i, t := range c.todos {
		if moved != nil && !slices.Contains(moved, t.ID) && !slices.Contains(moved, t.After) {
			continue
		}
		if j := c.todoAt(t.After); t.After != "" && (j < 0 || !c.todos[j].Running && !c.todos[j].asked() && !t.asked()) {
			c.todos[i].After = ""
		}
	}
	c.settle(moved, Place{}, false)
	c.askedFirst("")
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
	if i := c.todoAt(todo); i >= 0 && c.todos[i].Running {
		return 409, coded(whyBusy, errBody("It's being worked on: stop it first"))
	}
	if t := c.anyTask(todo); t != nil && t.Talking != nil {
		return 409, coded(whyBusy, errBody("Its agent is answering you: try again in a moment"))
	} else if t != nil && t.Answering != nil {
		return 409, coded(whyBusy, errBody("Its agent is answering another task: try again in a moment"))
	}
	stopRuns(todo, "gone")
	for i, t := range c.doneTodos {
		if t.ID == todo {
			if t.Cancelled { // all it had is still there, in case it's wanted after all
				for _, p := range []string{todoPath(todo), answerPath(todo)} {
					if x, err := readExtra(p); err == nil {
						dropSecrets(x.Secrets)
					}
					os.Remove(p)
				}
			}
			c.forgetDone(i)
			dropTask(todo)
			c.dropRoom(t.Room)
			c.todosChanged()
			break
		}
	}
	if i := c.todoAt(todo); i >= 0 {
		room := c.todos[i].Room
		defer func() { c.dropRoom(room) }()
		c.releaseWaiting(todo)
		if x, err := readTodoExtra(todo); err == nil {
			dropSecrets(x.Secrets)
		}
		if x, err := readExtra(answerPath(todo)); err == nil { // not passed on yet
			dropSecrets(x.Secrets)
		}
		os.RemoveAll(filepath.Join(filesDir(id), safeName("u-"+todo)))
		dropTask(todo)
		if next := c.chain(i); len(next) > 0 { // else it would continue the one above, which it has nothing to do with
			c.todos[next[0]].Follows = false
		}
		c.removeTodo(todo)
	}
	return 200, map[string]bool{"ok": true}
}

// removeTodo takes a task off the list. Caller holds c.mu.
func (c *Chat) removeTodo(todo string) {
	for i := range c.todos {
		if c.todos[i].After == todo {
			c.todos[i].After = ""
		}
	}
	if i := c.todoAt(todo); i >= 0 {
		c.todos = append(append([]Todo{}, c.todos[:i]...), c.todos[i+1:]...)
		os.Remove(todoPath(todo))
		os.Remove(answerPath(todo))
	}
	c.todosChanged()
}

// message is the task as the user's message. Its ID is new each time it's sent.
func (t Todo) message(x todoExtra) messageIn {
	id := t.ID
	if t.Tries > 1 {
		id = fmt.Sprintf("%s-%d", t.ID, t.Tries)
	}
	return messageIn{Text: t.Text, ClientID: id, Images: x.Images, Files: x.files(t.Files), paths: x.Paths, secretIDs: x.Secrets, Member: t.Member}
}

// startTodo: POST /api/chats/:id/starttodo {id}: the user starts it by hand: it's next, whether the
// queue is held or not.
func startTodo(id string, body json.RawMessage) (int, any) {
	var in struct {
		ID string `json:"id"`
	}
	json.Unmarshal(body, &in)
	return startFrom(id, in.ID, false)
}

// startFrom: byAgent is one of ours, with no word of the user's: with little left of the limit, it's then only next once
// that's back (spare.go).
func startFrom(id, todo string, byAgent bool) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.todoAt(todo)
	switch {
	case i < 0:
		if t := c.anyTask(todo); t != nil && t.Cancelled {
			return 409, errBody(cancelledFirst)
		}
		return 404, errBody("No such task")
	case c.todos[i].Running:
		if !byAgent {
			c.ownWord(todo)
		}
		c.stepSoon()
		return 200, map[string]bool{"ok": true}
	case c.todos[i].Skipped != "":
		if !c.todos[i].Failed {
			return 409, errBody("It needs your answer first")
		}
		c.unblock(i)
	case c.todos[i].Waits != "":
		return 409, errBody("It continues a task that needs you: answer that one first")
	case c.todos[i].toMerge() && !c.mergeOpen():
		return 409, errBody("It's finished, and is merged by itself once the task before it ends")
	}
	if !c.todos[i].asked() {
		c.askedFirst(todo)
		i = c.todoAt(todo)
	}
	if !c.todos[i].Auto {
		c.todos[i].queuedNow()
	}
	c.todos[i].Go, c.todos[i].Lost = true, nil
	if model := c.modelFor(c.todos[i]); byAgent && (lowOf(model) != nil || !c.todos[i].begun() && pacedBy(model) != nil) {
		c.todos[i].Go, c.todos[i].Auto = false, true
	}
	c.todosChanged()
	c.stepSoon()
	return 200, map[string]bool{"ok": true}
}

func (c *Chat) isDone(id string) bool {
	return slices.ContainsFunc(c.doneTodos, func(t Todo) bool { return t.ID == id })
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
