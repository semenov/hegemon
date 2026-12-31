package main

import (
	"encoding/json"
	"sync/atomic"
)

// Only what changed goes to the app (docs/traffic.md): the list of chats and tasks was sent whole at every change,
// 85 KB packed, 160 MB in an hour of work to each app. An app that knows how says so when it subscribes ({"changes":
// true}); one from before Dec 24 still gets everything whole, but not twice the same.
//
// A list's rows are told apart by id. What goes is the rows gone, the new or changed ones with their place in the
// new list, and how many there are then: the app takes out the gone and the changed, and puts the latter in, from the
// first place to the last.

type row struct {
	id   string
	data string // JSON
}

type rowsChange struct {
	Gone []string `json:"gone,omitempty"`
	Set  []rowAt  `json:"set,omitempty"`
	N    int      `json:"n"`
}

type rowAt struct {
	At  int             `json:"at"`
	Row json.RawMessage `json:"row"`
}

func rowsOf[T any](list []T, id func(T) string) []row {
	out := make([]row, len(list))
	for i, x := range list {
		out[i] = row{id(x), string(mustJSON(x))}
	}
	return out
}

func todoRows(list []Todo) []row {
	return rowsOf(wireTodos(list), func(t wireTodo) string { return t.ID })
}

// changedRows is what makes `was` into `now`; nil if they are the same.
func changedRows(was, now []row) *rowsChange {
	old, stays := map[string]string{}, map[string]bool{}
	for _, r := range was {
		old[r.id] = r.data
	}
	for _, r := range now {
		if d, ok := old[r.id]; ok && d == r.data {
			stays[r.id] = true
		}
	}
	ch := &rowsChange{N: len(now)}
	in := map[string]bool{}
	for _, r := range now {
		in[r.id] = true
	}
	var order []string // the rows that stay, as the app has them
	for _, r := range was {
		if !in[r.id] {
			ch.Gone = append(ch.Gone, r.id)
		} else if stays[r.id] {
			order = append(order, r.id)
		}
	}
	for i, r := range now {
		if stays[r.id] {
			for len(order) > 0 && !stays[order[0]] { // moved up before
				order = order[1:]
			}
			if len(order) > 0 && order[0] == r.id {
				order = order[1:]
				continue
			}
			delete(stays, r.id) // it moved: goes as a changed one
		}
		ch.Set = append(ch.Set, rowAt{i, json.RawMessage(r.data)})
	}
	if ch.Gone == nil && ch.Set == nil {
		return nil
	}
	return ch
}

// listState is the list as one app has it.
type listState struct {
	rev          int64
	chats, tasks []row
	topics       []row
	rest         map[string]string // the limits, the settings and so on, JSON
}

// listRev numbers what goes to the apps, over all of them. A change says which it follows ("from"): the app sees one
// that was lost, or that is late, from a subscription since replaced.
var listRev atomic.Int64

func listNow() *listState {
	shown, older := topicList()
	tasks := []wireTask{}
	for _, t := range allTasks() {
		tasks = append(tasks, t.wire())
	}
	l := &listState{
		chats:  rowsOf(wireRows(summaries()), func(s wireRow) string { return s.ID }),
		tasks:  rowsOf(tasks, func(t wireTask) string { return t.Chat + "/" + t.ID }),
		topics: rowsOf(wireRows(shown), func(s wireRow) string { return s.ID }),
		rest:   map[string]string{},
	}
	for k, v := range map[string]any{"limits": currentLimits(), "forecast": meter.views(), "balance": currentBalance(), "codex": currentCodexLimits(),
		"go": currentGo(), "antigravity": currentAntigravityLimits(), "agents": currentAgents(), "models": modelsRev(),
		"settings": settings(), "sleep": sleepShown(), "system": computerKind, "start": startNow().wire(), "moves": moves(), "switched": switched(), "dictation": canDictate(), "feed": feedLatest(), "projects": projectsRev(), "older_topics": older, "inbox": inboxRows(), "schedules": wireSchedules()} {
		l.rest[k] = string(mustJSON(v))
	}
	return l
}

func (l *listState) whole() []byte {
	l.rev = listRev.Add(1)
	all := func(rows []row) []json.RawMessage {
		out := make([]json.RawMessage, len(rows))
		for i, r := range rows {
			out[i] = json.RawMessage(r.data)
		}
		return out
	}
	m := map[string]any{"t": "list", "rev": l.rev, "chats": all(l.chats), "tasks": all(l.tasks), "topics": all(l.topics)}
	for k, v := range l.rest {
		m[k] = json.RawMessage(v)
	}
	return mustJSON(m)
}

// since is the message that brings an app with `was` up to l; nil if it has all of it.
func (l *listState) since(was *listState) []byte {
	m := map[string]any{}
	if ch := changedRows(was.chats, l.chats); ch != nil {
		m["chats"] = ch
	}
	if ch := changedRows(was.tasks, l.tasks); ch != nil {
		m["tasks"] = ch
	}
	if ch := changedRows(was.topics, l.topics); ch != nil {
		m["topics"] = ch
	}
	for k, v := range l.rest {
		if was.rest[k] != v {
			m[k] = json.RawMessage(v)
		}
	}
	if len(m) == 0 {
		l.rev = was.rev
		return nil
	}
	l.rev = listRev.Add(1)
	m["t"], m["from"], m["rev"] = "list+", was.rev, l.rev
	return mustJSON(m)
}

// todosChange makes a "todos" event, the project's whole tasks, into what changed in them since this app got them;
// false if nothing did.
func (s *subscriber) todosChange(ev Event) (Event, bool) {
	if ev.Op != "todos" || ev.Todos == nil || ev.DoneTodos == nil {
		return ev, true
	}
	open, done := todoRows(*ev.Todos), todoRows(*ev.DoneTodos)
	known, a, b := s.hasTodos, changedRows(s.todos, open), changedRows(s.ended, done)
	s.todos, s.ended, s.hasTodos = open, done, true
	if !known {
		return ev, true
	}
	if a == nil && b == nil {
		return ev, false
	}
	if !s.changes {
		return ev, true
	}
	return Event{Seq: ev.Seq, Op: "todos+", TodosNew: a, DoneNew: b}, true
}
