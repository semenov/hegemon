package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// takeRows does what the app does with a change (RowsChange.applied in Models.swift).
func takeRows(t *testing.T, was []row, ch *rowsChange, id func(json.RawMessage) string) []row {
	if ch == nil {
		return was
	}
	out := map[string]bool{}
	for _, g := range ch.Gone {
		out[g] = true
	}
	for _, s := range ch.Set {
		out[id(s.Row)] = true
	}
	now := slices.DeleteFunc(slices.Clone(was), func(r row) bool { return out[r.id] })
	for _, s := range ch.Set {
		if s.At > len(now) {
			t.Fatalf("row %d of %d", s.At, len(now))
		}
		now = slices.Insert(now, s.At, row{id(s.Row), string(s.Row)})
	}
	if len(now) != ch.N {
		t.Fatalf("%d rows, said %d", len(now), ch.N)
	}
	return now
}

func TestChangedRows(t *testing.T) {
	id := func(r json.RawMessage) string {
		var x struct{ ID string }
		json.Unmarshal(r, &x)
		return x.ID
	}
	mk := func(id string, v int) row { return row{id, fmt.Sprintf(`{"ID":%q,"v":%d}`, id, v)} }
	for n := range 20000 {
		r := rand.New(rand.NewSource(int64(n)))
		var was []row
		for i := range r.Intn(8) {
			was = append(was, mk(fmt.Sprint("r", i), 0))
		}
		now := slices.Clone(was)
		for range r.Intn(4) {
			switch k := r.Intn(4); {
			case k == 0:
				now = slices.Insert(now, r.Intn(len(now)+1), mk(fmt.Sprint("new", r.Int()), 0))
			case len(now) == 0:
			case k == 1:
				i := r.Intn(len(now))
				now = slices.Delete(now, i, i+1)
			case k == 2:
				i := r.Intn(len(now))
				now[i] = mk(now[i].id, 1+r.Intn(9))
			default:
				i := r.Intn(len(now))
				x := now[i]
				now = slices.Delete(now, i, i+1)
				now = slices.Insert(now, r.Intn(len(now)+1), x)
			}
		}
		ch := changedRows(was, now)
		if ch == nil != slices.Equal(was, now) {
			t.Fatalf("%v → %v: %v", was, now, ch)
		}
		if got := takeRows(t, was, ch, id); !slices.Equal(got, now) {
			t.Fatalf("%v → %v: got %v", was, now, got)
		}
	}
	a, b, c, d := mk("a", 0), mk("b", 0), mk("c", 0), mk("d", 0)
	if ch := changedRows([]row{a, b, c, d}, []row{d, a, b, c}); len(ch.Set) != 1 { // a chat that comes to the top goes alone
		t.Fatalf("%+v", ch)
	}
}

// An app has the same list and the same tasks from the changes as another one that gets them whole; nothing comes
// when nothing changed.
func TestOnlyChanges(t *testing.T) {
	emptyState(t)
	synctest.Test(t, func(t *testing.T) {
		chatsMu.Lock()
		before := chats
		chats = map[string]*Chat{}
		for i := range 5 {
			c := newChat(ChatMeta{ID: fmt.Sprint("chat", i), Project: fmt.Sprint("p", i), Updated: time.Now()})
			c.down = true
			for j := range 3 {
				c.todos = append(c.todos, Todo{ID: fmt.Sprintf("t%d-%d", i, j), Text: "x"})
			}
			chats[c.meta.ID] = c
		}
		chatsMu.Unlock()
		defer func() { chatsMu.Lock(); chats = before; chatsMu.Unlock() }()

		type app struct {
			sync.Mutex  // its list and its chat come from two goroutines
			rev         int64
			chats       []row
			tasks       []row
			todos, done []row
			msgs, bytes int
		}
		chatID := func(r json.RawMessage) string {
			var x struct{ ID string }
			json.Unmarshal(r, &x)
			return x.ID
		}
		taskID := func(r json.RawMessage) string {
			var x struct{ ID, Chat string }
			json.Unmarshal(r, &x)
			return x.Chat + "/" + x.ID
		}
		rows := func(raw json.RawMessage, id func(json.RawMessage) string) (out []row) {
			var l []json.RawMessage
			json.Unmarshal(raw, &l)
			for _, r := range l {
				out = append(out, row{id(r), string(r)})
			}
			return
		}
		take := func(a *app) func([]byte) error {
			return func(b []byte) error {
				a.Lock()
				defer a.Unlock()
				a.msgs++
				a.bytes += len(b)
				var m map[string]json.RawMessage
				json.Unmarshal(b, &m)
				change := func(k string) *rowsChange {
					var ch *rowsChange
					json.Unmarshal(m[k], &ch)
					return ch
				}
				switch string(m["t"]) {
				case `"list"`:
					json.Unmarshal(m["rev"], &a.rev)
					a.chats, a.tasks = rows(m["chats"], chatID), rows(m["tasks"], taskID)
				case `"list+"`:
					var from int64
					json.Unmarshal(m["from"], &from)
					if from != a.rev {
						t.Errorf("a change from %d to an app at %d", from, a.rev)
					}
					json.Unmarshal(m["rev"], &a.rev)
					a.chats = takeRows(t, a.chats, change("chats"), chatID)
					a.tasks = takeRows(t, a.tasks, change("tasks"), taskID)
				case `"snap"`:
					a.todos, a.done = rows(m["todos"], chatID), rows(m["done_todos"], chatID)
				case `"evs"`:
					var evs []map[string]json.RawMessage
					json.Unmarshal(m["events"], &evs)
					for _, ev := range evs {
						m = ev
						switch string(ev["op"]) {
						case `"todos"`:
							a.todos, a.done = rows(ev["todos"], chatID), rows(ev["done_todos"], chatID)
						case `"todos+"`:
							a.todos = takeRows(t, a.todos, change("todos_new"), chatID)
							a.done = takeRows(t, a.done, change("done_new"), chatID)
						}
					}
				}
				return nil
			}
		}
		var a, old app
		c := getChat("chat2")
		var subs []*subscriber
		for _, x := range []struct {
			a  *app
			ch bool
		}{{&a, true}, {&old, false}} {
			l := subscribeList(x.ch, take(x.a))
			s, err := subscribeChat("chat2", 0, x.ch, true, take(x.a))
			if err != nil {
				t.Fatal(err)
			}
			l.start()
			s.start()
			subs = append(subs, l, s)
		}
		same := func(when string) {
			time.Sleep(time.Second)
			synctest.Wait()
			if !slices.Equal(a.chats, old.chats) || !slices.Equal(a.tasks, old.tasks) || !slices.Equal(a.todos, old.todos) || !slices.Equal(a.done, old.done) {
				t.Fatalf("%s: apart:\n%v\n%v", when, a.chats, old.chats)
			}
			now := listNow()
			if !slices.Equal(a.chats, now.chats) || !slices.Equal(a.tasks, now.tasks) {
				t.Fatalf("%s: not what's on the Mac", when)
			}
		}
		same("at first")
		n, m := a.msgs, old.msgs
		listChanged()
		c.mu.Lock()
		c.emitTodos()
		c.mu.Unlock()
		same("nothing changed")
		if a.msgs != n {
			t.Fatalf("%d messages for nothing", a.msgs-n)
		}
		if old.msgs != m {
			t.Fatalf("%d whole messages for nothing", old.msgs-m)
		}
		a.bytes, old.bytes = 0, 0
		r := rand.New(rand.NewSource(1))
		for i := range 300 {
			c := getChat(fmt.Sprint("chat", r.Intn(5)))
			c.mu.Lock()
			switch k := r.Intn(6); {
			case k == 0:
				c.setStatus("working", fmt.Sprint("Step ", i))
			case k == 1:
				c.meta.Updated = time.Now()
				c.emitMeta()
			case k == 2 && len(c.todos) > 0:
				d := c.todos[0]
				c.todos, d.Done = slices.Clone(c.todos[1:]), time.Now().UnixMilli()
				c.doneTodos = append([]Todo{d}, c.doneTodos...)
				c.emitTodos()
			case k == 3:
				c.todos = append(slices.Clone(c.todos), Todo{ID: fmt.Sprint("n", i), Text: strings.Repeat("y", 200)})
				c.emitTodos()
			case k == 4 && len(c.todos) > 1:
				c.todos = slices.Clone(c.todos)
				slices.Reverse(c.todos)
				c.emitTodos()
			case k == 5 && len(c.todos) > 0:
				c.todos = slices.Clone(c.todos)
				c.todos[0].Events = append(slices.Clone(c.todos[0].Events), TaskEvent{At: int64(i), Kind: evStep, Text: "s"})
				c.emitTodos()
			}
			c.mu.Unlock()
			if r.Intn(3) == 0 {
				same(fmt.Sprint("change ", i))
			}
		}
		same("at the end")
		if a.bytes*2 > old.bytes {
			t.Errorf("%d bytes of changes, %d whole", a.bytes, old.bytes)
		}
		for _, s := range subs {
			s.stop()
		}
	})
}

func TestTrafficLine(t *testing.T) {
	trafficLine()
	if l := trafficLine(); l != "" {
		t.Fatal(l)
	}
	countSent(callKind("GET", "/api/chats/abc/image?item=x&n=0"), 2_000_000)
	countSent(callKind("GET", "/api/version"), 100)
	countSent(pushKind(mustJSON(map[string]any{"t": "evs", "chat": "a", "events": []Event{{Op: "todos+"}}})), 5_000_000)
	countReceived(10_000)
	if l, want := trafficLine(), "sent 7.00 MB, received 0.01 MB: chat's tasks 5.00 MB in 1, GET chats :id image 2.00 MB in 1, GET version 0.00 MB in 1"; l != want {
		t.Fatal(l)
	}
}

// A change wakes all the apps: the list is made once for them, and anew after the next change.
func TestListOnceForAll(t *testing.T) {
	c := testChat(t, newUUID())
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	defer func() { chatsMu.Lock(); delete(chats, c.meta.ID); chatsMu.Unlock() }()
	made := func() int { listMade.Lock(); defer listMade.Unlock(); return listMade.n }
	apps := []*subscriber{{changes: true, list: listNow()}, {changes: true, list: listNow()}, {changes: true, list: listNow()}}
	for i := range 3 {
		title := fmt.Sprint("title ", i)
		c.mu.Lock()
		c.meta.Title = title
		c.todos = []Todo{{ID: "a", Text: title}}
		listChanged()
		c.mu.Unlock()
		before, revs := made(), map[int64]bool{}
		for _, s := range apps {
			if msg := s.listNews(); !strings.Contains(string(msg), title) {
				t.Fatalf("%d: %s", i, msg)
			}
			revs[s.list.rev] = true
		}
		if n := made() - before; n != 1 || len(revs) != 3 {
			t.Fatalf("made %d times, revs %v", n, revs)
		}
	}
}
