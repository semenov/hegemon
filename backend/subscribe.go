package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

// A subscriber pushes one chat's events (or the chat list) to one phone channel. Events are
// collected and sent every flushEvery, with consecutive text deltas to the same item merged, so a
// fast stream is a steady ~25 messages a second rather than one per token.

const flushEvery = 40 * time.Millisecond

type subscriber struct {
	mu      sync.Mutex
	chatID  string // "" for the list
	pending []Event
	first   []byte // sent before anything else (the snapshot or the list)
	kick    chan struct{}
	done    chan struct{}
	once    sync.Once
	send    func([]byte) error
	chat    *Chat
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
	s.pending = append(s.pending, ev)
	s.mu.Unlock()
	s.poke()
}

func (s *subscriber) poke() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// start begins sending, after the answer to the SUB request went out.
func (s *subscriber) start() {
	go func() {
		s.mu.Lock()
		first := s.first
		s.first = nil
		s.mu.Unlock()
		if first != nil {
			if s.send(first) != nil {
				s.stop()
				return
			}
		}
		for {
			select {
			case <-s.done:
				return
			case <-s.kick:
			}
			select {
			case <-s.done:
				return
			case <-time.After(flushEvery):
			}
			s.mu.Lock()
			evs := s.pending
			s.pending = nil
			s.mu.Unlock()
			if len(evs) == 0 {
				continue
			}
			var msg []byte
			if s.chatID == "" {
				msg = listMessage()
			} else {
				msg, _ = json.Marshal(map[string]any{"t": "evs", "chat": s.chatID, "events": evs})
			}
			if err := s.send(msg); err != nil {
				log.Printf("push to phone failed: %v", err)
				s.stop()
				return
			}
			if os.Getenv("TOWER_DEBUG") != "" {
				log.Printf("push %s: %d events, %d bytes", s.chatID, len(evs), len(msg))
			}
		}
	}()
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
func subscribeChat(id string, after int64, send func([]byte) error) (*subscriber, error) {
	c := getChat(id)
	if c == nil {
		return nil, fmt.Errorf("no chat %s", id)
	}
	s := newSubscriber(id, send)
	s.chat = c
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
		for _, ev := range c.ring {
			if ev.Seq > after {
				s.pending = append(s.pending, ev)
			}
		}
		s.poke()
	default:
		s.first = c.snapshot()
	}
	c.subs[s] = struct{}{}
	return s, nil
}

// ---- the chat list ----

var (
	listMu   sync.Mutex
	listSubs = map[*subscriber]struct{}{}
)

func subscribeList(send func([]byte) error) *subscriber {
	s := newSubscriber("", send)
	s.first = listMessage()
	listMu.Lock()
	listSubs[s] = struct{}{}
	listMu.Unlock()
	return s
}

// listChanged tells list subscribers to send the list again (at most every flushEvery).
// Safe to call with a chat's lock held: the list is built later, in the subscriber's goroutine.
func listChanged() {
	listMu.Lock()
	defer listMu.Unlock()
	for s := range listSubs {
		s.mu.Lock()
		if len(s.pending) == 0 {
			s.pending = append(s.pending, Event{Op: "list"})
		}
		s.mu.Unlock()
		s.poke()
	}
}

func listMessage() []byte {
	msg, _ := json.Marshal(map[string]any{"t": "list", "chats": summaries(), "limits": currentLimits(), "balance": currentBalance(), "codex": currentCodexLimits(), "go": currentGo(), "antigravity": currentAntigravityLimits(), "agents": currentAgents(), "models": modelsRev(), "settings": settings(), "start": startNow(), "moves": moves(), "tasks": allTasks()})
	return msg
}
