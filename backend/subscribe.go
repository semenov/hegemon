package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// A subscriber pushes one chat's events (or the chat list) to one phone channel. Events are
// collected and sent every flushEvery, with consecutive text deltas to the same item merged, so a
// fast stream is a steady ~25 messages a second rather than one per token.

const flushEvery = 40 * time.Millisecond

// The list goes at once when it changes, but no more often than this while it keeps changing.
const listEvery = 500 * time.Millisecond

type subscriber struct {
	mu      sync.Mutex
	chatID  string // "" for the list
	pending []Event
	first   []byte // sent before anything else (the snapshot or the list)
	changes bool   // the app takes changes instead of the whole (changes.go)
	packs   bool   // the device takes messages packed (frame.go)
	kick    chan struct{}
	done    chan struct{}
	once    sync.Once
	send    func([]byte) error
	chat    *Chat

	// What this app has, to send only what's new. Used by the sending goroutine alone once it's started.
	list         *listState
	todos, ended []row
	hasTodos     bool
	notes        *noteFeed // it's told of notifications, not of the list (notes_open.go)
}

func newSubscriber(chatID string, send func([]byte) error) *subscriber {
	return &subscriber{chatID: chatID, kick: make(chan struct{}, 1), done: make(chan struct{}), send: send}
}

func (s *subscriber) push(ev Event) {
	s.mu.Lock()
	if n := len(s.pending); n > 0 && ev.Op == "append" {
		last := &s.pending[n-1]
		if last.Op == "append" && last.ID == ev.ID && last.Field == ev.Field {
			last.S += ev.S
			last.Seq = ev.Seq
			s.mu.Unlock()
			s.poke()
			return
		}
	}
	s.queue(ev)
	s.mu.Unlock()
	s.poke()
}

// queue adds an event to those on their way. The project's tasks go whole into it: only the last ones count.
// Caller holds s.mu, or has the subscriber to itself.
func (s *subscriber) queue(ev Event) {
	if ev.Op == "todos" {
		s.pending = slices.DeleteFunc(s.pending, func(e Event) bool { return e.Op == "todos" })
	}
	s.pending = append(s.pending, ev)
}

func (s *subscriber) poke() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// start sends the snapshot or the list, and begins sending what changes, after the answer to the SUB request went out.
func (s *subscriber) start() {
	first := s.first
	s.first = nil
	if first != nil && s.send(first) != nil {
		s.stop()
		return
	}
	go s.run()
}

func (s *subscriber) run() {
	var last time.Time // the list's
	for {
		select {
		case <-s.done:
			return
		case <-s.kick:
		}
		wait := flushEvery
		if s.chatID == "" {
			wait = max(wait, listEvery-time.Since(last))
		}
		select {
		case <-s.done:
			return
		case <-time.After(wait):
		}
		s.mu.Lock()
		evs := s.pending
		s.pending = nil
		s.mu.Unlock()
		if len(evs) == 0 {
			continue
		}
		var msg []byte
		if s.notes != nil {
			msg = s.notes.news()
		} else if s.chatID == "" {
			msg = s.listNews()
		} else {
			msg = s.chatNews(evs)
		}
		last = time.Now()
		if msg == nil {
			continue
		}
		err := s.send(msg)
		if errors.Is(err, errBigFrame) && s.chat != nil { // much was missed, with pictures: the chat whole is cut to fit
			err = s.send(s.afresh())
		}
		if err != nil {
			log.Printf("push to phone failed: %v", err)
			s.stop()
			return
		}
		if os.Getenv("LUNOKOD_DEBUG") != "" {
			log.Printf("push %s: %d events, %d bytes", s.chatID, len(evs), len(msg))
		}
	}
}

// listNews is the list for this app: what changed in it, or all of it if the app is from before; nil if nothing did.
func (s *subscriber) listNews() []byte {
	was, now := s.list, listForAll()
	msg := now.since(was)
	s.list = now
	if msg != nil && !s.changes {
		return now.whole()
	}
	return msg
}

func (s *subscriber) chatNews(evs []Event) []byte {
	out := make([]wireEvent, 0, len(evs))
	for _, ev := range evs {
		if ev, ok := s.todosChange(ev); ok {
			out = append(out, ev.wire())
		}
	}
	if len(out) == 0 {
		return nil
	}
	return mustJSON(map[string]any{"t": "evs", "chat": s.chatID, "events": out})
}

// whole is the chat's snapshot for this app. Caller holds the chat's lock.
func (s *subscriber) whole() []byte {
	s.todos, s.ended, s.hasTodos = todoRows(s.chat.todoList()), todoRows(s.chat.doneList()), true
	return s.chat.snapshotFor(s.packs)
}

// afresh is the chat whole in place of all the events until now.
func (s *subscriber) afresh() []byte {
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	s.mu.Lock()
	s.pending = nil
	s.mu.Unlock()
	return s.whole()
}

func (s *subscriber) stop() {
	s.once.Do(func() {
		close(s.done)
		if s.chat != nil {
			s.chat.mu.Lock()
			delete(s.chat.subs, s)
			s.chat.mu.Unlock()
		}
		if s.chatID == "" {
			listMu.Lock()
			delete(listSubs, s)
			listMu.Unlock()
		}
	})
}

// subscribeChat sends the events after `after` if they are still in memory, or else a snapshot,
// and then every new event.
func subscribeChat(id string, after int64, changes, packs bool, send func([]byte) error) (*subscriber, error) {
	c := getChat(id)
	if c == nil {
		return nil, fmt.Errorf("no chat %s", id)
	}
	s := newSubscriber(id, send)
	s.chat, s.changes, s.packs = c, changes, packs
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastUse = time.Now()
	if isGo(c.meta.Model) {
		goOpened()
	}
	switch {
	case after > 0 && after == c.seq:
		// up to date
	case after > 0 && len(c.ring) > 0 && c.ring[0].Seq <= after+1 && after < c.seq:
		var list, done []Todo
		for _, ev := range c.ring {
			if ev.Seq > after {
				if ev.Op == "todos" {
					if list == nil {
						list, done = c.todoList(), c.doneList()
					}
					ev.Todos, ev.DoneTodos = &list, &done
				}
				s.queue(ev)
			}
		}
		s.poke()
	default:
		s.first = s.whole()
	}
	c.subs[s] = struct{}{}
	return s, nil
}

// ---- the chat list ----

var (
	listMu   sync.Mutex
	listSubs = map[*subscriber]struct{}{}
)

func subscribeList(changes bool, send func([]byte) error) *subscriber {
	s := newSubscriber("", send)
	s.changes = changes
	listMu.Lock()
	listSubs[s] = struct{}{} // first: what changes while the list is made is sent after it
	listMu.Unlock()
	s.list = listNow()
	s.first = s.list.whole()
	return s
}

// The list costs some 12 ms (350 tasks, Dec 31), and a change wakes all the apps at once: it's made once for them.
var listMade struct {
	sync.Mutex
	at   int64 // listChanges before it was made
	list *listState
	n    int // how many were made, for the test
}

var listChanges atomic.Int64

// listForAll is the list as it is since the last listChanged, a listState of the app's own (its rev is), with shared rows.
// Its lock comes before the chats'.
func listForAll() *listState {
	listMade.Lock()
	defer listMade.Unlock()
	if at := listChanges.Load(); listMade.list == nil || listMade.at != at {
		listMade.list, listMade.at = listNow(), at
		listMade.n++
	}
	l := *listMade.list
	return &l
}

// listChanged tells list subscribers to look what changed in the list, and send that (at most every listEvery).
// Safe to call with a chat's lock held: the list is built later, in the subscriber's goroutine.
func listChanged() {
	listChanges.Add(1)
	listMu.Lock()
	defer listMu.Unlock()
	for s := range listSubs {
		s.lookAgain()
	}
}

func (s *subscriber) lookAgain() {
	s.mu.Lock()
	if len(s.pending) == 0 {
		s.pending = append(s.pending, Event{Op: "list"})
	}
	s.mu.Unlock()
	s.poke()
}
