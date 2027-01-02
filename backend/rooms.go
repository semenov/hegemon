package main

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Each task has a conversation of its own beside the project's chat (the user, Dec 23, step 4 of the
// plan: "each project gets a control session, its chat, and each task a session of its own"): a room.
// A room is a Chat like any other, with its own Claude, items and events, so the app opens it as a
// chat; but it isn't in the list (allChats) and has no folder state or tasks of its own. Its meta.Of
// is the project's chat, meta.Task the task it works on. A task that continues another one goes on in
// that one's room. Before, tasks took turns in the project's chat, one Claude session after another,
// and nobody could talk there meanwhile.
//
// Rooms are read from disk when they're needed, and leave the memory again (restRoom): every task ever done has one.

var rooms = map[string]*Chat{} // with chatsMu

func roomsDir() string { return filepath.Join(stateDir, "rooms") }

// isRoom: Of never changes, so with or without c.mu.
func (c *Chat) isRoom() bool { return c.meta.Of != "" }

// loadRoom: caller holds chatsMu.
func loadRoom(id string) *Chat {
	if r := rooms[id]; r != nil || id == "" || safeName(id) != id {
		return r
	}
	saved, err := readChat(filepath.Join(roomsDir(), id+".json"))
	if err != nil || saved.Meta.ID != id {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("room %s: %v", id, err)
		}
		return nil
	}
	r := newChat(saved.Meta)
	r.restore(r.takePages(roomsDir(), saved.Items))
	r.countOn()
	rooms[id] = r
	return r
}

// openRooms is those in memory.
func openRooms() []*Chat {
	chatsMu.Lock()
	defer chatsMu.Unlock()
	out := make([]*Chat, 0, len(rooms))
	for _, r := range rooms {
		out = append(out, r)
	}
	return out
}

// roomFor is the task's conversation: the one it has, or a new one. Caller holds c.mu.
func (c *Chat) roomFor(t *Todo) *Chat {
	model, effort := c.doer(*t) // before there's a new room, and its lock
	r := getChat(t.Room)
	if r == nil {
		meta := ChatMeta{ID: newUUID(), Of: c.meta.ID, Created: time.Now(), TurnCosts: true, ResumedCosts: true}
		var items []*Item
		if s := t.Session; s != nil && t.Room == "" && !(s.ID == c.session() && c.busy()) {
			// From before there were rooms: its session and its part of the chat move over.
			meta.Session, meta.Started, meta.Task, meta.PromptRev = s.ID, true, t.ID, promptRev
			old, _ := c.sessionItems(t.sessions())
			for _, it := range old {
				cp := *it
				items = append(items, &cp)
			}
			if s.ID == c.session() { // two Claudes can't go on with one session
				c.startOver()
			}
		}
		r = newChat(meta)
		r.restore(items)
		t.Room, t.Sent = r.meta.ID, len(items) > 0
		chatsMu.Lock()
		rooms[r.meta.ID] = r
		chatsMu.Unlock()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.meta.Project, r.meta.Idea, r.meta.Title = c.meta.Project, c.meta.Idea, t.name()
	switch engine := engineOf(model); {
	case engine == r.meta.Engine:
	case r.meta.Started: // to the other engine, with the conversation so far
		r.switchEngine(model, effort, nil)
	default:
		r.callOff(errLetGo)
		r.meta.Engine, r.meta.Session = engine, ""
	}
	r.meta.Model, r.meta.Effort = model, effort
	r.scheduleSave()
	return r
}

// closeRoom ends a room's Claude once its task is over; an answer resumes the session. It may hold
// the project's chat's lock, not the room's.
func closeRoom(id string) {
	r := getChat(id)
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.busy() {
		r.letGo()
	}
	if r.proc != nil && !r.busy() {
		r.proc.stop()
		r.proc = nil // it is idle; its exit has nothing to finish
		r.endBackground()
		r.emitState()
	}
}

// dropRoom deletes a deleted task's room, unless another task shares it. Caller holds c.mu.
func (c *Chat) dropRoom(id string) {
	if id == "" || slices.ContainsFunc(append(slices.Clone(c.todos), c.doneTodos...), func(t Todo) bool { return t.Room == id }) {
		return
	}
	closeRoom(id)
	chatsMu.Lock()
	r := rooms[id]
	delete(rooms, id)
	chatsMu.Unlock()
	if r != nil {
		r.mu.Lock()
		r.deleted = true // a save still waiting writes nothing
		r.letGo()
		r.mu.Unlock()
	} else {
		r = &Chat{file: chatFile{id: id}}
	}
	r.file.remove(roomsDir(), true)
	os.RemoveAll(filepath.Join(roomsDir(), safeName(id)))
}

// moveRooms follows the project's folder. Caller holds c.mu.
func (c *Chat) moveRooms() { c.moveRoomsFrom("") }

// moveRoomsFrom: with was, only the folder has moved, from there. Caller holds c.mu.
func (c *Chat) moveRoomsFrom(was string) {
	for _, t := range append(slices.Clone(c.todos), c.doneTodos...) {
		if r := getChat(t.Room); r != nil {
			r.mu.Lock()
			from := r.projectDir()
			if was != "" && r.meta.Copy == 0 {
				from = was
			}
			r.letGo() // opened again in the new folder
			r.meta.Project, r.meta.Idea = c.meta.Project, c.meta.Idea
			r.movedFrom(from)
			r.scheduleSave()
			r.mu.Unlock()
		}
	}
}

// roomRoutes is what the app may do with a room by its id; all else goes through the task.
var roomRoutes = []string{"messages", "interrupt", "stoptask", "bgoutput", "read", "earlier", "image", "file", "picture"}

func roomRefuses(id, what string) bool {
	r := getChat(id)
	return r != nil && r.isRoom() && !slices.Contains(roomRoutes, what)
}

// topicRefuses: what a topic has none of, or does another way.
func topicRefuses(id, what string) bool {
	c := getChat(id)
	return c != nil && c.isTopic() && !slices.Contains(topicRoutes, what)
}

// sayInRoom: the user writes in a task's conversation: into the work under way, or as an answer that
// takes it up again.
func sayInRoom(r *Chat, in messageIn) (int, any) {
	r.mu.Lock()
	of, task := r.meta.Of, r.meta.Task
	r.mu.Unlock()
	c := getChat(of)
	if c == nil {
		return 404, errBody("The project's chat was deleted")
	}
	c.mu.Lock()
	_, running := c.auto().job(task)
	opening := c.gettingReady(task)
	if i := c.todoAt(task); !running && (i < 0 || c.todos[i].Skipped == "") { // of several done there, the one that asks
		if i := slices.IndexFunc(c.todos, func(t Todo) bool { return t.Room == r.meta.ID && t.Skipped != "" }); i >= 0 {
			task = c.todos[i].ID
		}
	}
	c.mu.Unlock()
	if opening {
		return 409, coded(whyBusy, errBody(justStarting))
	}
	if !running {
		return answerTask(of, task, in)
	}
	said := in.Text
	command := strings.HasPrefix(strings.TrimSpace(in.Text), "/") // no note goes with one, and it adds nothing to do
	c.mu.Lock()
	c.ownWord(task) // paused with little left of the limit, it answers and goes on
	if !command {
		in.note = withTakenBack(userNote, c.takenBack(task))
	}
	c.mu.Unlock()
	status, resp := r.say(in)
	if status == 200 && !command {
		c.mu.Lock()
		c.saidMore(task, resp)
		c.mu.Unlock()
	}
	if status == 200 && strings.TrimSpace(said) != "" {
		c.mu.Lock()
		c.meta.ByItself = 0
		if i := c.todoAt(task); i >= 0 {
			c.tellAnswer(c.todos[i], messageIn{}, said, nil)
			t := &c.todos[i]
			t.event(evAnswered, said)
			t.Events[len(t.Events)-1].By = &Author{Kind: auUser, Member: in.Member}
			if in.ClientID != "" {
				r.awaitReply("u-"+in.ClientID, task)
			}
			c.todosChanged()
		}
		c.mu.Unlock()
	}
	return status, resp
}

// ---- what the project's chat knows of its tasks ----

// showOutcome puts the task's card at the end of the chat when it's done or needs the user, unless
// the one there is still in sight: nothing was said since. Caller holds c.mu.
func (c *Chat) showOutcome(id string) {
	c.meta.AnsweredAt = time.Now().UnixMilli() // something new to see in the project
	c.showCard(id)
}

// showCard puts the task's card at the end of the chat, unless there's one since the last message.
// Caller holds c.mu.
func (c *Chat) showCard(id string) {
	for it := range c.backward() {
		if it.Kind == "task" && it.Todo != nil && it.Todo.ID == id {
			return // showTasks keeps it up to date
		}
		if it.Kind == "user" || it.Kind == "fresh" {
			break
		}
	}
	if i := slices.IndexFunc(c.doneTodos, func(t Todo) bool { return t.ID == id }); i >= 0 {
		card := c.doneTodos[i].short()
		c.put(&Item{ID: c.newID("task-" + id), Kind: "task", Todo: &card})
	} else if i := c.todoAt(id); i >= 0 {
		card := c.withDoer(c.todos[i]).short()
		c.put(&Item{ID: c.newID("task-" + id), Kind: "task", Todo: &card})
	}
}

// tasksText is the project's tasks for its chat's Claude, at most n of the waiting ones. Caller
// holds c.mu.
func (c *Chat) tasksText(n int) string {
	return c.tasksSince(n, time.Now().Add(-24*time.Hour).UnixMilli(), 5, 300)
}

// tasksSince is that with at most `most` of those finished since then, and so much of their reports. Caller holds c.mu.
func (c *Chat) tasksSince(n int, since int64, most, result int) string {
	var b strings.Builder
	if a := c.auto(); a.Paused && len(c.todos) > 0 {
		b.WriteString("- the whole list is on hold, by the user: none starts\n")
		if a.Why != "" {
			b.Reset()
			b.WriteString("- the whole list has stopped, none starts until it's let go on (lunokod task start all): " + clip(oneLine(a.Why), 300) + "\n")
		}
	}
	line := func(what string, t Todo, more string) {
		fmt.Fprintf(&b, "- %s: %s %q", what, t.Key, clip(oneLine(t.name()), 100))
		if more = clip(oneLine(more), 300); more != "" {
			b.WriteString(": " + more)
		}
		b.WriteString("\n")
	}
	left := 0
	for _, t := range c.todos {
		switch {
		case t.Running:
			line("being done now"+c.pausedWords(t)+reads(t)+c.doneBy(t)+c.mergeStage(t.ID)+c.inSessionOf(t.ID), t, "")
		case t.Relay != "" || t.Parked && !t.asked():
			line("waits for "+t.waitsFor(), t, "")
		case t.Failed:
			line("failed, waits to be started again", t, t.Skipped)
		case t.Skipped != "":
			line("needs the user", t, theQuestion(t.Skipped))
		case t.toMerge():
			s := "finished, waits to be merged"
			if f := c.mergeAfter(); f != nil {
				s += " after " + f.Key
			}
			line(s, t, "")
		case left >= n:
			left++
		case t.Auto || t.asked():
			left++
			line("next"+c.waitsWords(t)+reads(t)+c.doneBy(t)+t.movedBy(), t, "")
		default:
			left++
			if who, why, ok := t.stoppedBy(); ok && who != "" {
				line("stopped by its manager, waits for lunokod task start", t, why)
				continue
			} else if ok {
				line("stopped by the user, who starts it again themselves", t, "")
				continue
			}
			line("waits for the user to start it"+reads(t)+c.doneBy(t)+t.movedBy(), t, "")
		}
	}
	if left > n {
		fmt.Fprintf(&b, "- and %d more waiting\n", left-n)
	}
	for i, t := range c.doneTodos {
		if i >= most || t.Done < since {
			break
		}
		if t.Cancelled {
			line("cancelled"+onDay(t.Done, since), t, clip(oneLine(t.Result), result))
			continue
		}
		out := ""
		if t.undone() {
			out = ", but the user has had its changes taken out of the project again"
		}
		line("done"+onDay(t.Done, since)+out, t, clip(oneLine(t.Result), result))
	}
	return strings.TrimSpace(b.String())
}

// onDay names the day a task was finished, where the list goes back further than one.
func onDay(at, since int64) string {
	if time.Since(time.UnixMilli(since)) < 25*time.Hour {
		return ""
	}
	return " " + time.UnixMilli(at).Format("Mon, Jan 2")
}

// inCopies is what the chat has to know where tasks work in copies (copies.go), and severalAtOnce more where several go
// at once. Not in the system prompt: a project gets git later, the number is a setting, and a change there doesn't reach chats that go on.
const inCopies = `Each task that changes files works in a copy of the project (a git worktree) begun from the last commit of the branch this folder is on, and is merged into it by itself.
- What isn't committed here isn't in the copy. If a task builds on such work, commit that first, when it's yours or the user agrees; else say in the task what lies here uncommitted.
- A small thing the user wants done right here can be, also while tasks are being done: commit it at once, by itself, and stay on this branch.`

const severalAtOnce = `Up to %d of them go at once here, and are merged one at a time. As you add a task, think whether it can go beside those on the list. If it will change the same places as most other work here (a rename all over, a big rework, an upgrade), add it with --alone: it waits till the others are done, and none starts beside it. If it touches the same places as one task only, it's best added with --after and that one's ID. Otherwise add it as it is: small overlaps are sorted out when merging.`

// nothingTold is TasksTold where there were no tasks to tell of, but something else was told.
const nothingTold = "-"

// tasksNote goes with a message to a project's chat when its tasks have changed since the last one:
// they're done in sessions of their own, and Claude in the chat hears of them only here. "" for
// nothing to say. Caller holds c.mu.
func (c *Chat) tasksNote() (note, text string) {
	if !c.ofProject() || c.isPlanning() {
		return "", c.meta.TasksTold
	}
	list := c.tasksText(5)
	about := "" // told also with no tasks: it's about how to add one
	if c.copies() {
		about += "\n" + inCopies
		if n := c.atOnce(); n > 1 {
			about += "\n" + fmt.Sprintf(severalAtOnce, n)
		}
	}
	about += c.aroundNote()
	if c.meta.TaskRules != "" {
		about += "\nThe project's rules for tasks, which each of them gets (lunokod parallel):\n" + c.meta.TaskRules
	}
	text = list + about
	open := "" // an agent that begins, or has lost the conversation, gets what's open too
	if c.meta.TasksTold == "" {
		if open = c.ledgerNote(); open != "" {
			open = "\n" + open
			text = cmp.Or(text, nothingTold)
		}
	} else if text == "" && c.meta.TasksTold == nothingTold {
		text = nothingTold
	}
	if text == c.meta.TasksTold {
		return "", text
	}
	was, same := strings.CutSuffix(c.meta.TasksTold, about) // how to add one stands as it was told
	if about == "" && strings.Contains(was, "\n"+inCopies) {
		same = false
	}
	changes := ""
	if same && c.meta.TasksTold != "" && c.meta.TasksTold != nothingTold {
		changes = listSince(was, list, len(c.meta.Telling) > 0)
	}
	if changes != "" {
		about = ""
		note = "<lunokod-note>\nWhat has changed in the list of the project's tasks since you were last told (don't mention this note); the rest stands as it was:\n" + changes
	} else if list == "" {
		note = "<lunokod-note>\nThe project has no tasks now."
	} else {
		note = "<lunokod-note>\nThe project's tasks now, for you to know (don't mention this note):\n" + list
	}
	if changes == "" && len(c.meta.Telling) > 0 && list != "" { // with the news of them: only how the list stands
		short := []string{}
		for _, l := range strings.Split(list, "\n") {
			if !strings.HasPrefix(l, "- done: ") {
				short = append(short, clip(l, 200))
			}
		}
		if note = ""; len(short) > 0 {
			note = "\nThe rest of the list now:\n" + strings.Join(short, "\n")
		}
		note = "<lunokod-note>" + note
	}
	note += about + open
	if f := c.inFolder(); f != nil {
		note += "\nWhile " + f.Key + " is being done, change nothing in this folder yourself: its session works there."
	}
	return note + "\n</lunokod-note>", text
}
