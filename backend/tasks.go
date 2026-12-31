package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// The task store (the user asked, Dec 23: tasks are the app's center, a local issue tracker). A
// task belongs to a project, not a chat: one file each in tasks/, kept with its whole history (the
// chat's file had them before, and only the last 30 done). The chat still holds its project's open
// and finished tasks in memory (c.todos, c.doneTodos) and works on them as before; todosChanged
// writes them here.
//
// Each task has a key, hgm-k7f3xq: "hgm-" and 6 random characters. The user wanted one that can be
// found in any text, log or commit and is ours beyond doubt, typed on a keyboard and said aloud; a
// counter (#17, hgm17) repeats as soon as two people use it, and a code of the person's (initials)
// has to be agreed on. Random needs neither; on this Mac a key is never given twice.

// TaskEvent is a line of a task's timeline.
type TaskEvent struct {
	At    int64     `json:"at"` // unix ms
	Kind  string    `json:"kind"`
	Text  string    `json:"text,omitempty"`
	With  *Attached `json:"with,omitempty"`  // answered: what came with it
	Who   string    `json:"who,omitempty"`   // the other project, in the kinds from links.go; added: whose task asked for it, or which program
	Place string    `json:"place,omitempty"` // moved: where to, as Place.To
	By    *Author   `json:"by,omitempty"`    // who wrote it, as the server saw it (author.go)
	Was   string    `json:"was,omitempty"`   // edited: the text before
}

// The kinds of TaskEvent.
const (
	evAdded     = "added"     // by the user; Text "chat" when asked for there, "hq" in the chat over all projects (byPlanning), "claude", "codex" or "opencode" when it found it, "script" from a program, Who (send.go), "schedule" by the clock (schedules.go)
	evEdited    = "edited"    // the text changed
	evStarted   = "started"   // a run began (Text: "here", in the conversation that was there; "codex", "opencode": by it)
	evStep      = "step"      // Claude's
	evAsked     = "asked"     // it needs the user: the question
	evFailed    = "failed"    // what broke
	evAnswered  = "answered"  // the user's word
	evSaid      = "said"      // the user's, in a talk: nothing is decided by it (task_talk.go)
	evReplied   = "replied"   // the agent's answer to them, there or while at work
	evSilent    = "silent"    // no answer came, and why
	evMerged    = "merged"    // its commits are in the project's main branch (copies.go)
	evJoined    = "joined"    // where it's done: in one session with others, whose, or which (together.go); in the project's folder, no copy made (noPlace)
	evDone      = "done"      // the result
	evReopened  = "reopened"  // more after it was done
	evCancelled = "cancelled" // why; Who: by whom (cancel.go)
	evRestored  = "restored"  // to be done after all; Who
	evUndone    = "undone"    // its changes were taken out of the project: the commits; Who: byAgent, or the user in the app (undo.go)
	evReturned  = "returned"  // and put back
	evReview    = "review"    // its branch was sent for review, or what came of that: Who, "sent", "open", "update", "remarks", "merged", "closed", "over" (requests.go)
	evNeeds     = "needs"     // it asked for a task in another project (links.go)
	evInquired  = "inquired"  // it asked another project's agent something, or answered one
	evHeard     = "heard"     // what came from there
	evWaits     = "waits"     // it was put aside until that comes
	evStopped   = "stopped"   // by the user, or Who (byChat, byPlanning) with why as its Text
	evMoved     = "moved"     // Who (byChat, byPlanning) put it elsewhere in the list: Place, and why (order.go)
	evFreed     = "freed"     // Who ended a process in its long command that hung: why (manage.go)
	evLine      = "line"      // Who moved its command in the line for a shared thing (line_move.go): the thing and why
	evRuns      = "runs"      // it has left a long command running: its title (long.go)
	evRan       = "ran"       // that has ended, or was looked at: its title; Who is how (LongRun.How, or quiet)
	evReady     = "ready"     // finished, put aside to be merged after another task: which (merging.go)
	evSorted    = "sorted"    // the project's chat has read its report: Who says what came of it, sortedNothing and the rest (ledger.go)
	evPassed    = "passed"    // another agent's word on it, not the user's
	evAgreed    = "agreed"    // what the user said yes to for the whole matter
	evChat      = "chat"      // it left the list for the conversation, with no report expected
)

// TaskRun is one go at a task: a session of Claude's, and what it did to the project's repositories.
type TaskRun struct {
	Started int64      `json:"started"`
	Ended   int64      `json:"ended,omitempty"`
	Session string     `json:"session,omitempty"`
	How     string     `json:"how,omitempty"`    // done, blocked, failed, stopped, cancelled, waiting, merge (putAsideToMerge)
	Pauses  []Pause    `json:"pauses,omitempty"` // when it stood still (task_pauses.go); since Dec 25
	Repos   []RepoMark `json:"repos,omitempty"`
	With    []string   `json:"with,omitempty"` // the tasks done in the same session at once, by key (together.go)
	// What it took from the OpenRouter balance, in dollars, and what its conversation had taken before (openrouter_tasks.go).
	Cost     float64 `json:"cost,omitempty"`
	CostFrom float64 `json:"cost_from,omitempty"`
}

// RepoMark is a git repository in the project's folder: where it was when the run began, and the
// commits made since. A project may be one repository, several side by side, or none.
type RepoMark struct {
	Path    string   `json:"path"`           // in the project's folder; "." for the folder itself
	Copy    int      `json:"copy,omitempty"` // done in this copy of it, on a branch of its own, and merged into Branch (copies.go)
	Branch  string   `json:"branch,omitempty"`
	Head    string   `json:"head,omitempty"`
	Commits []Commit `json:"commits,omitempty"`
	// The branches the run began with, dropped at its end; and those it left with work not in HEAD.
	Branches   map[string]string `json:"branches,omitempty"`
	Unfinished []BranchWork      `json:"unfinished,omitempty"`
}

type BranchWork struct {
	Name    string   `json:"name"`
	Commits []Commit `json:"commits"`
}

type Commit struct {
	Hash    string `json:"hash"`
	Subject string `json:"subject"`
}

// Task statuses as stored (the app works them out from the fields for now).
const (
	stNew      = "new"
	stRunning  = "running"
	stNeedsYou = "needs_you"
	stDone     = "done"
	stChat     = "chat" // from before rooms: started in the conversation, off the list, kept for its history
)

// storedTask is a task's file.
type storedTask struct {
	Todo
	Project string `json:"project"` // folderKey: "hegemon"; "" for Planning
	Status  string `json:"status"`
	Order   int    `json:"order"` // its place among the project's open ones
	Updated int64  `json:"updated"`
}

const keyPrefix = "hgm-"

// The key's characters: no 0/o, 1/l/i, which look and sound alike.
const keyChars = "23456789abcdefghjkmnpqrstuvwxyz"

// keyRe finds keys in text; not inside base64 (an image in a log: "+HGm2...").
var keyRe = regexp.MustCompile(`(?i)(?:^|[^\w/+=-])(hgm-[a-z0-9]{6})\b`)

var taskStore struct {
	sync.Mutex
	dir     string                 // the folder it was read from: tests change stateDir
	byID    map[string]*storedTask // by Todo.ID: what each file has, or gets as soon as the disk takes it (late.go)
	usual   map[string][]int       // usualOf each project, until another of its tasks is done
	turns   map[string]*fileTurn   // by path: whose write of a file is the latest
	written int                    // how many writes were asked for, for the tests
}

func tasksDir() string { return filepath.Join(stateDir, "tasks") }

func taskFile(key string) string { return filepath.Join(tasksDir(), key+".json") }

// loadTasks reads the store, once per state folder. Caller holds taskStore.
func loadTasks() {
	if taskStore.dir == tasksDir() && taskStore.byID != nil {
		return
	}
	taskStore.dir = tasksDir()
	taskStore.byID, taskStore.usual = map[string]*storedTask{}, nil
	files, _ := filepath.Glob(filepath.Join(tasksDir(), keyPrefix+"*.json"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			log.Printf("tasks: %v", err)
			continue
		}
		var t storedTask
		good := func(b []byte) bool {
			t = storedTask{}
			return json.Unmarshal(b, &t) == nil && t.ID != "" && t.Key != ""
		}
		if !good(data) {
			if data, _ = mend(f, good); data == nil {
				log.Printf("tasks: %s can't be read, and stays where it is", filepath.Base(f))
				continue
			}
		}
		taskStore.byID[t.ID] = &t
	}
}

// newKey is a key no task here has. Caller holds taskStore.
func newKey() string {
	used := map[string]bool{}
	for _, t := range taskStore.byID {
		used[t.Key] = true
	}
	for {
		b := []byte(keyPrefix)
		for range 6 {
			n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(keyChars))))
			b = append(b, keyChars[n.Int64()])
		}
		if k := string(b); !used[k] {
			return k
		}
	}
}

// projectTasks is a project's open tasks, in their order, and the finished ones, the latest first.
func projectTasks(project string) (open, done []Todo) {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	var o, d []*storedTask
	for _, t := range taskStore.byID {
		if t.Project != project {
			continue
		}
		switch t.Status {
		case stDone:
			d = append(d, t)
		case stChat:
		default:
			o = append(o, t)
		}
	}
	sort.SliceStable(o, func(i, j int) bool {
		if o[i].Order != o[j].Order {
			return o[i].Order < o[j].Order
		}
		return o[i].Created < o[j].Created
	})
	sort.SliceStable(d, func(i, j int) bool { return d[i].Done > d[j].Done })
	for _, t := range o {
		x := t.Todo.own()
		x.Running = false // nothing runs after a restart; auto mode takes it again
		open = append(open, x)
	}
	for _, t := range d {
		done = append(done, t.Todo.own())
	}
	return open, done
}

// own is the task with lists of its own. The chat changes its tasks' runs and events in place, under its lock; what the store
// has is read under the store's, or none (storedTasks): they share nothing (Dec 25) but the texts, which nobody can change.
func (t Todo) own() Todo {
	ownLists(reflect.ValueOf(&t).Elem())
	return t
}

// ownLists gives the value lists, maps and pointers of its own, all the way down. An empty list stays empty, not nil: the copy
// is equal to what it's of (reflect.DeepEqual).
func ownLists(v reflect.Value) {
	if !v.CanSet() { // a field of another package's type, as time.Time's
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			n := reflect.New(v.Type().Elem())
			n.Elem().Set(v.Elem())
			ownLists(n.Elem())
			v.Set(n)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			ownLists(v.Field(i))
		}
	case reflect.Slice:
		if !v.IsNil() {
			n := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
			reflect.Copy(n, v)
			v.Set(n)
			if holdsLists(v.Type().Elem()) {
				for i := range v.Len() {
					ownLists(v.Index(i))
				}
			}
		}
	case reflect.Map:
		if !v.IsNil() {
			n := reflect.MakeMapWithSize(v.Type(), v.Len())
			for it := v.MapRange(); it.Next(); {
				x := reflect.New(v.Type().Elem()).Elem()
				x.Set(it.Value())
				ownLists(x)
				n.SetMapIndex(it.Key(), x)
			}
			v.Set(n)
		}
	}
}

// holdsLists: a value of this type may have something to copy in it.
func holdsLists(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.Struct, reflect.Slice, reflect.Map:
		return true
	}
	return false
}

// saveTasks writes those of a project's tasks that changed, as the chat has them, and gives each a key it lacks. When it's back,
// they're on the disk (or late.go has them): `hegemon task step` and `done` answer after it. The store is locked only to find
// them, not while the disk writes. Caller holds c.mu.
func (c *Chat) saveTasks() {
	if c.deleted { // the project's next chat has them, or they went to the Trash with it
		return
	}
	project := c.folderKey()
	var writes []taskWrite
	taskStore.Lock()
	loadTasks()
	now := time.Now().UnixMilli()
	put := func(t *Todo, status string, order int) {
		if t.Key == "" {
			if old := taskStore.byID[t.ID]; old != nil {
				t.Key = old.Key
			} else {
				t.Key = newKey()
			}
		}
		if w, changed := storeTask(t, project, status, order, now); changed {
			writes = append(writes, w)
		}
	}
	last := -1
	for i := range c.todos {
		t := &c.todos[i]
		status := stNew
		switch {
		case t.Running:
			status = stRunning
		case t.Skipped != "":
			status = stNeedsYou
		}
		last++ // the place it has, if that's still after the one before: when the first is done, the others needn't be written
		if old := taskStore.byID[t.ID]; old != nil && old.Status != stDone && old.Order > last {
			last = old.Order
		}
		put(t, status, last)
	}
	for i := range c.doneTodos {
		put(&c.doneTodos[i], stDone, 0)
	}
	taskStore.Unlock()
	for _, w := range writes {
		w.do()
	}
}

// fileTurn keeps the writes of one task's file in their order, though they're made without the store's lock.
type fileTurn struct {
	sync.Mutex     // held while the disk writes; before late's locks, and never taken under taskStore's
	asked      int // the latest write asked for; under taskStore
	done       int // the latest made; under its own lock
}

// taskWrite is a task's file to be written, or removed (data nil).
type taskWrite struct {
	path, what, project string
	data                []byte
	turn                *fileTurn
	n                   int
	after               func()
}

// newWrite: caller holds taskStore, and calls do once it has let go of it.
func newWrite(key, what, project string, data []byte) taskWrite {
	path := taskFile(key)
	f := taskStore.turns[path]
	if f == nil {
		f = &fileTurn{}
		if taskStore.turns == nil {
			taskStore.turns = map[string]*fileTurn{}
		}
		taskStore.turns[path] = f
	}
	f.asked++
	taskStore.written++
	return taskWrite{path: path, what: what, project: project, data: data, turn: f, n: f.asked}
}

// do writes it, unless a later one was quicker: that one has all of this one's too, and is on the disk by now.
func (w taskWrite) do() {
	w.turn.Lock()
	if w.n > w.turn.done {
		keepFile(w.path, w.data, w.what, lateTasks, func() *Chat { return chatOf(w.project) })
		w.turn.done = w.n
	}
	w.turn.Unlock()
	if w.after != nil {
		w.after()
	}
}

// storeTask takes the task into the store if anything in it changed, and gives its file to write; what the disk doesn't take is
// written later (late.go). One that didn't change is only compared, 1 ms for 350 of them. Caller holds taskStore.
func storeTask(t *Todo, project, status string, order int, now int64) (w taskWrite, changed bool) {
	was := taskStore.byID[t.ID]
	if was != nil && was.Status == status && was.Order == order && was.Project == project && reflect.DeepEqual(&was.Todo, t) {
		return w, false
	}
	s := &storedTask{Todo: t.own(), Project: project, Status: status, Order: order}
	if was != nil {
		s.Updated = was.Updated
		if bytes.Equal(mustJSON(was), mustJSON(s)) { // an empty list for none
			taskStore.byID[s.ID] = s
			return w, false
		}
	}
	s.Updated = now
	data, _ := json.MarshalIndent(s, "", " ")
	w = newWrite(s.Key, "task "+s.Key, project, data)
	if s.Status == stDone || was != nil && was.Status == stDone {
		delete(taskStore.usual, s.Project)
	}
	taskStore.byID[s.ID] = s
	if len(answerPictures(strings.Join(s.shown(), "\n"))) > 0 {
		t := *s
		w.after = func() { keeping.Go(func() { keepTaskPictures(t) }) }
	}
	return w, true
}

// dropTask deletes a task for good (the user's Delete).
func dropTask(id string) {
	taskStore.Lock()
	loadTasks()
	t := taskStore.byID[id]
	if t == nil {
		taskStore.Unlock()
		return
	}
	w := newWrite(t.Key, "task "+t.Key+", deleted", t.Project, nil)
	delete(taskStore.usual, t.Project)
	delete(taskStore.byID, id)
	taskStore.Unlock()
	w.do()
	os.RemoveAll(imagesDir(taskPictures(id)))
}

// moveTasks follows a project's folder: renamed, or put in the Trash
// (to: "" keeps them apart, under "trash/"); it says what they go by now.
func moveTasks(from, to string) string {
	if to == "" {
		to = "trash/" + from + "@" + time.Now().Format("20060102-150405")
	}
	var writes []taskWrite
	moveSchedules(from, to) // its lock comes before the store's
	taskStore.Lock()
	loadTasks()
	now := time.Now().UnixMilli()
	taskStore.usual = nil
	for _, t := range taskStore.byID {
		if t.Project == from {
			if w, changed := storeTask(&t.Todo, to, t.Status, t.Order, now); changed {
				writes = append(writes, w)
			}
		}
	}
	taskStore.Unlock()
	for _, w := range writes {
		w.do()
	}
	return to
}

// storedTasks is every task in the store, the latest first (GET /api/tasks; the history).
func storedTasks() []storedTask {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	out := make([]storedTask, 0, len(taskStore.byID))
	for _, t := range taskStore.byID {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created > out[j].Created })
	return out
}

// foundTask is a task asked for by its key, as the app opens it from a link in a text.
type foundTask struct {
	storedTask
	Chat string `json:"chat,omitempty"` // its project's; none if that's deleted
}

// findTask is the task with this key: an array of one, or an empty one.
func findTask(key string) []foundTask {
	out := []foundTask{}
	for _, t := range storedTasks() {
		if !strings.EqualFold(t.Key, key) {
			continue
		}
		f, whole := foundTask{storedTask: t}, t.Todo
		f.Todo = whole.forApp()
		for _, c := range allChats() {
			c.mu.Lock()
			if !c.isRoom() && c.folderKey() == t.Project {
				f.Chat = c.meta.ID
				f.Todo = c.withDoer(whole).forApp()
				if i := c.todoAt(t.ID); i >= 0 { // with what it's at and waits for
					f.Todo = c.todoList()[i]
				}
			}
			c.mu.Unlock()
		}
		out = append(out, f)
	}
	return out
}

// listTasks: GET /api/tasks?project=&status=&key=: tasks from the store; with a
// key alone, that task as the app shows it.
func listTasks(project, status, key string) (int, any) {
	if key != "" && project == "" && status == "" {
		out := []wireTask{}
		for _, f := range findTask(key) {
			out = append(out, f.wire(f.Chat))
		}
		return 200, out
	}
	out := []wireTask{}
	for _, t := range storedTasks() {
		if project != "" && t.Project != project || status != "" && t.Status != status || key != "" && !strings.EqualFold(t.Key, key) {
			continue
		}
		t.Todo = t.forApp()
		out = append(out, t.wire(""))
	}
	return 200, out
}

// findKeys is the task keys in a text, lowercased, each once.
func findKeys(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range keyRe.FindAllStringSubmatch(text, -1) {
		k := strings.ToLower(m[1])
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// event adds a line to the task's timeline. Caller holds c.mu.
func (t *Todo) event(kind, text string) {
	t.Events = append(t.Events, TaskEvent{At: time.Now().UnixMilli(), Kind: kind, Text: text})
}

// maxEntry is how long an entry of the history may be: the task's page shows it whole (the user asked,
// Dec 25; steps were cut at 300). A bound only so that a log put there by mistake doesn't go to the phone.
const maxEntry = 2000

// steps is what Claude logged, briefly, for the cards; the page has them whole from Events.
func (t Todo) steps() []TaskStep {
	var out []TaskStep
	for _, e := range t.Events {
		if e.Kind == evStep {
			out = append(out, TaskStep{At: e.At, Text: clip(e.Text, 300)})
		}
	}
	return out
}

// forApp is the task as the app's lists get it: the steps, not the whole timeline and runs.
func (t Todo) forApp() Todo {
	t.Work, t.With, t.Cost, t.Undone, t.Undos = t.work(), t.withKeys(), t.cost(), t.undoneAt(), nil
	t.Steps, t.Runs, t.Session, t.AnswerFrom, t.Was, t.Permits = t.steps(), nil, nil, nil, nil, nil
	t.Drafts = nil
	t.Awaits, t.Next = t.linked()
	t.SignIn = signedOutAgent(t.Skipped)
	if t.Place != nil && t.Place.To == "" { // not the manager's doing
		t.Place = nil
	}
	var events []TaskEvent
	t.Thread, events = t.thread()
	t.Result, t.Skipped = cutReport(t.Result, shownReport, "[…]"), cutReport(t.Skipped, shownReport, "[…]") // the page has it whole in its comments
	ev := make([]TaskEvent, len(events))
	for i, e := range events {
		if e.Kind == evEdited { // the whole text each time; the page shows it once
			e.Text, e.Was = "", ""
		}
		if e.Kind == evAsked {
			e.Text = theQuestion(e.Text)
		}
		if e.Kind == evDone { // the page has the result itself
			e.Text = clip(e.Text, 600)
		}
		e.Text = clip(e.Text, maxEntry)
		ev[i] = e
	}
	t.Events = ev
	return t
}

// showTasks brings the cards of tasks added in this chat up to date. Each keeps the task as it was
// last, so it still shows when the task is off the app's list; State then says why: "chat" (started
// by hand in the conversation) or "deleted". Caller holds c.mu.
func (c *Chat) showTasks() {
	for _, it := range slices.Clone(c.items) {
		if now := c.cardNow(it); now != it {
			c.put(now)
		}
	}
}

// cardNow is the item, or for a card whose task has changed another one with the task as it is now. Caller holds c.mu.
func (c *Chat) cardNow(it *Item) *Item {
	if it.Kind != "task" || it.Todo == nil {
		return it
	}
	now, state := *it.Todo, ""
	if i := c.todoAt(it.Todo.ID); i >= 0 {
		now = c.withDoer(c.todos[i]).short()
	} else if i := slices.IndexFunc(c.doneTodos, func(t Todo) bool { return t.ID == it.Todo.ID }); i >= 0 {
		now = c.doneTodos[i].short()
	} else if state = "deleted"; storedStatus(now.ID) == stChat {
		state = "chat"
	}
	if state == it.State && reflect.DeepEqual(now, *it.Todo) {
		return it
	}
	next := *it
	next.Todo, next.State = &now, state
	return &next
}

func storedStatus(id string) string {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	if t := taskStore.byID[id]; t != nil {
		return t.Status
	}
	return ""
}

// workPrompt is a project's chat's (the last step of the plan, Dec 23): work asked for there becomes a
// task by itself, and the chat stays free to talk in.
const workPrompt = `This chat is where the user talks about the project. The work itself is done as tasks: each in a session of its own, in this folder or in a copy of it (a hegemon-note says how it is here), while the chat stays free: those that change files one after another, those that change nothing at once, beside them; the user sees each task's progress, result and history in the app.

- When the user asks for work (a change, a fix, something to build or to look into at length), don't do it here: add it as a task. Don't ask whether to. One task per separate thing; what is one piece of work stays one task.
- Questions, talking something over, a quick look into the code, the notes or a log: just answer here. If it isn't clear what they want, and a wrong guess would waste the work, ask first and add the task after.
- A small action that changes nothing in the project's files (push, restart, run one command, show a file) you do here yourself. And anything the user tells you to do right here, unless a task that changes files is being done in this folder itself at that moment (a hegemon-note says so): two sessions must not change the same folder at once.

hegemon task add ` + titleArg + ` <<'EOF'
<the task>
EOF

The session that does it knows nothing of this conversation. So write the task in the user's language: what they want, in their own words where these matter, what was found out and agreed here, paths and links, what's still open. Always give it a title: the app shows it wherever it names the task, in lists, notifications and the history; the text has to be clear without it. Don't make up requirements or decide how to do it where they didn't. Pictures and files attached to the user's last message go along by themselves. A request moved here from another chat becomes a task in the same way, its text whole. No passwords or keys; name a secret by its name. The task starts by itself in its turn. If the user wants it kept but not started yet, add --by-hand.

{agreed}

A task that needs no change in the project's files (research, finding a cause, a comparison, a plan): hegemon task add --read-only. It doesn't wait for the others, and its session can't write in this folder; if something has to be changed, it adds a task for that itself. Only when that's clear from what the user asked: "find out why and fix it" is an ordinary task, and so is one whose result has to be written into the project. The user sees the mark on the task and can change it.

Something that plainly continues a task (a fix to what it did, "now the same for…"): hegemon task add --after <its ID>, the text in the same way: it goes on in that task's session, which knows the work. The user's answer to a task that needs them, or a word on the one being done now: hegemon task answer <its ID>, with their words on standard input. Also: hegemon task start <its ID>, hegemon task list.

` + editPrompt + `

` + cancelPrompt + `

The app shows the new task in the chat as a card with its title and text: don't repeat it, just say in a few words that it's in the list. Each task has an ID like hgm-k7f3xq; use it when you mention one. With a message you may get a hegemon-note on how the tasks stand: that's how you know what was done.`

// ownPrompt is the part of the system prompt on what this chat is for. A task's own session gets
// its rules with the task (autoNote).
func (c *Chat) ownPrompt() string {
	if c.isRoom() {
		return ""
	}
	return "\n\n" + c.placePrompt() + c.tasksPart()
}

// tasksPart: not in the chat over all projects, which has its own (planningPrompt), nor in a topic, which has no tasks.
func (c *Chat) tasksPart() string {
	if c.isPlanning() || c.isTopic() {
		return ""
	}
	h := c.hasNow()
	rest := "\n\n" + parallelPrompt + "\n\n" + aroundPrompt + after(c.whoPrompt()) + after(managerWords(h)+"\n\n"+sendPrompt+"\n\n"+c.scheduleWords())
	return "\n\n" + strings.Replace(workPrompt, "{agreed}", agreedWords(h), 1) + rest
}

// ---- moving the tasks out of the chats' files (Dec 23, once) ----

// migrateTasks takes the tasks a chat's file had into the store, keeping a copy of the file as it
// was in chats/pre-tasks/. Steps become the timeline. Nothing happens if the store has the
// project's tasks already.
func migrateTasks(c *Chat, file string, open, done []Todo) {
	if len(open)+len(done) == 0 {
		return
	}
	if o, d := projectTasks(c.folderKey()); len(o)+len(d) > 0 {
		return
	}
	backup := filepath.Join(chatsDir(), "pre-tasks")
	os.MkdirAll(backup, 0o700)
	if data, err := os.ReadFile(file); err == nil {
		os.WriteFile(filepath.Join(backup, filepath.Base(file)), data, 0o600)
	}
	conv := func(t Todo) Todo {
		ev := []TaskEvent{{At: t.Created, Kind: evAdded, Text: map[string]string{"claude": "claude"}[t.By]}}
		if t.Talk {
			ev[0].Text = "talk"
		}
		for _, s := range t.Steps {
			ev = append(ev, TaskEvent{At: s.At, Kind: evStep, Text: s.Text})
		}
		if t.Skipped != "" {
			kind := evAsked
			if t.Failed {
				kind = evFailed
			}
			ev = append(ev, TaskEvent{At: time.Now().UnixMilli(), Kind: kind, Text: t.Skipped})
		}
		if t.Done > 0 {
			ev = append(ev, TaskEvent{At: t.Done, Kind: evDone, Text: t.Result})
		}
		t.Events, t.Steps = append(ev, t.Events...), nil
		if t.Session != nil {
			t.Runs = []TaskRun{{Started: t.Created, Ended: t.Done, Session: t.Session.ID}}
		}
		return t
	}
	c.mu.Lock()
	c.todos, c.doneTodos = nil, nil
	for _, t := range open {
		c.todos = append(c.todos, conv(t))
	}
	for _, t := range done {
		c.doneTodos = append(c.doneTodos, conv(t))
	}
	c.saveTasks()
	c.writeLocked() // without them now
	c.mu.Unlock()
	log.Printf("tasks: %d from chat %s (%s) into the store", len(open)+len(done), c.meta.ID[:8], c.name())
}

// ---- runs and repositories ----

// findRepos is the git repositories of a project's folder: the folder itself, or those in it, up to
// two levels down (a project may hold several side by side). None without git.
func findRepos(dir string) []RepoMark {
	isRepo := func(p string) bool {
		_, err := os.Stat(filepath.Join(p, ".git"))
		return err == nil
	}
	var paths []string
	if isRepo(dir) {
		paths = []string{"."}
	} else {
		skip := func(name string) bool {
			return strings.HasPrefix(name, ".") || name == "node_modules" || name == "build" || name == "vendor"
		}
		top, _ := os.ReadDir(dir)
		for _, e := range top {
			if !e.IsDir() || skip(e.Name()) {
				continue
			}
			if isRepo(filepath.Join(dir, e.Name())) {
				paths = append(paths, e.Name())
				continue
			}
			sub, _ := os.ReadDir(filepath.Join(dir, e.Name()))
			for _, s := range sub {
				if p := filepath.Join(e.Name(), s.Name()); s.IsDir() && !skip(s.Name()) && isRepo(filepath.Join(dir, p)) {
					paths = append(paths, p)
				}
			}
		}
	}
	for _, name := range innerRepos(dir) {
		if p := reposFolder + "/" + name; !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	out := []RepoMark{}
	for _, p := range paths {
		full := filepath.Join(dir, p)
		out = append(out, RepoMark{Path: p, Branch: gitBranch(full), Head: gitHead(full), Branches: gitBranches(full)})
	}
	return out
}

func gitHead(dir string) string {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "-q", "--verify", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// gitBranches is the repository's own branches and where each is; more only those not merged into HEAD.
func gitBranches(dir string, more ...string) map[string]string {
	args := append([]string{"-C", dir, "for-each-ref", "--format=%(objectname) %(refname:short)"}, more...)
	out, err := exec.Command("git", append(args, "refs/heads")...).Output()
	if err != nil {
		return nil
	}
	m := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if hash, name, ok := strings.Cut(l, " "); ok {
			m[name] = hash
		}
	}
	return m
}

// unfinished is the branches with commits HEAD doesn't have, made or moved since the run began, or
// left so by the run before.
func (r RepoMark) unfinished(dir string, before []BranchWork) []BranchWork {
	var out []BranchWork
	for name, hash := range gitBranches(dir, "--no-merged=HEAD") {
		was := slices.ContainsFunc(before, func(b BranchWork) bool { return b.Name == name })
		if !was && r.Branches[name] == hash {
			continue
		}
		if cs := commitsIn(dir, "HEAD..refs/heads/"+name); len(cs) > 0 {
			out = append(out, BranchWork{Name: name, Commits: cs})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// commitsSince is what was committed in the repository since head, the latest first.
func commitsSince(dir, head string) []Commit {
	if head == "" {
		return commitsIn(dir, "HEAD")
	}
	return commitsIn(dir, head+"..HEAD")
}

// more: revisions besides, "^x" to leave out what x has.
func commitsIn(dir, revs string, more ...string) []Commit {
	out, err := git(dir, append(append([]string{"log", "-n", "100", "--format=%h%x09%s", revs}, more...), "--")...)
	if err != nil {
		return nil
	}
	var cs []Commit
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if h, s, ok := strings.Cut(l, "\t"); ok {
			cs = append(cs, Commit{Hash: h, Subject: s})
		}
	}
	return cs
}

// lastRun is the last run, to be changed: in a new list with its repositories in a new one, since copies of the task are about and are read
// without the lock (startTask's, tellCancelled's). What was got before by an earlier call is then the old list's. Caller holds c.mu.
func (t *Todo) lastRun() *TaskRun {
	t.Runs = slices.Clone(t.Runs)
	r := &t.Runs[len(t.Runs)-1]
	r.Repos = slices.Clone(r.Repos)
	return r
}

// runStart begins a go at the task: where the repositories are now (dir "": they aren't its business). One still open was cut off.
func (t *Todo) runStart(dir string) {
	t.runEnd(dir, "stopped", "")
	run := TaskRun{Started: time.Now().UnixMilli()}
	if dir != "" {
		run.Repos = findRepos(dir)
	}
	t.Runs = append(t.Runs, run)
}

// runEnd closes the open run: how it ended, its session, the commits made meanwhile.
func (t *Todo) runEnd(dir, how, session string) {
	if len(t.Runs) == 0 || t.Runs[len(t.Runs)-1].Ended > 0 {
		return
	}
	t.pause("", time.Now())
	t.adopt(dir)
	r := t.lastRun()
	r.Ended, r.How = time.Now().UnixMilli(), how
	if session != "" {
		r.Session = session
	}
	var last []RepoMark
	if len(t.Runs) > 1 {
		last = t.Runs[len(t.Runs)-2].Repos
	}
	for i := range r.Repos {
		p := &r.Repos[i]
		full := filepath.Join(dir, p.Path)
		if p.Copy > 0 { // its commits were noted as they were merged; the rest is on its branch
			if p.Unfinished = nil; how != "done" || p.Path != "." { // in a repository inside, the work stays on the branch
				revs := "refs/heads/" + p.Branch + "..refs/heads/" + t.branch()
				var not []string
				if p.Path != "." {
					not = notTheirs(full, p.Branch)
				}
				if cs := ofTask(commitsIn(full, revs, not...), commitTasks(full, revs), t.Key, r.With); len(cs) > 0 {
					p.Unfinished = []BranchWork{{Name: t.branch(), Commits: cs}}
				}
			}
			continue
		}
		if gitHead(full) != "" {
			p.Commits = commitsSince(full, p.Head)
			if len(r.With) > 0 && p.Head != "" {
				p.Commits = ofTask(p.Commits, commitTasks(full, p.Head+"..HEAD"), t.Key, r.With)
			}
			var before []BranchWork
			if j := slices.IndexFunc(last, func(l RepoMark) bool { return l.Path == p.Path }); j >= 0 {
				before = last[j].Unfinished
			}
			p.Unfinished = slices.DeleteFunc(p.unfinished(full, before), func(b BranchWork) bool { return slices.Contains(r.With, b.Name) })
		}
		p.Branches = nil
	}
}

// offBranch tells which repositories the open run left on another branch than it began on: the
// next task would be built on them. "" when none.
func (t Todo) offBranch(dir string) string {
	if len(t.Runs) == 0 || t.Runs[len(t.Runs)-1].Ended > 0 {
		return ""
	}
	var bad []string
	for _, r := range t.Runs[len(t.Runs)-1].Repos {
		if r.Branch == "" || r.Copy > 0 {
			continue
		}
		if now := gitBranch(filepath.Join(dir, r.Path)); now != r.Branch {
			where := ""
			if r.Path != "." {
				where = " in " + r.Path
			}
			bad = append(bad, fmt.Sprintf("the folder%s is on %q: commit the unfinished work to that branch and go back to %q", where, now, r.Branch))
		}
	}
	return strings.Join(bad, "; ")
}

// sessionOf is the Claude session a task was in, "" when none is known.
func (c *Chat) sessionOf(t *Todo) string {
	if t.Session != nil {
		return t.Session.ID
	}
	return ""
}

// keyNote tells Claude the task's key, for its commits: any commit can be traced to its task.
func keyNote(t Todo) string {
	if t.Key == "" {
		return ""
	}
	name := t.Key
	if t.Title != "" {
		name += fmt.Sprintf(" (%q)", t.Title)
	}
	return fmt.Sprintf("This task is %s. End the message of each commit you make for it with the line \"Task: %s\" (before any other trailers), so it can be found by that.\n\n", name, t.Key)
}
