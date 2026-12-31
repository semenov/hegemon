package main

import (
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
)

// Codex, OpenCode and Antigravity take seconds to start and to open a chat's session, two minutes if they don't answer. That goes on beside
// the chat's lock and the queue's: the chat is "starting" meanwhile, and all else goes its way. (Claude takes messages from its first
// moment on, so it's started where the message is sent.)
//
//   - What the user writes meanwhile is held, as during a compact (Chat.heldBack), and goes to the agent in its order.
//   - Whoever has to know what came of a message (send), and holds no lock, waits for the start. The queue has the rest of its step done
//     after it (whenUp).
//   - Stop, a cancelled task, a deleted chat and a switch call it off (callOff): the agent started for this chat alone is ended.
//   - Codex's and OpenCode's common server is waited for by those who need it (sharedStart), and ended if nobody does any more.

type starting struct {
	quit    chan struct{} // called off
	done    chan struct{} // over, and err says how
	err     error
	aside   bool // for a compact by the app: an error is the log's alone
	awaited bool // somebody sends a message right after it, so the chat isn't shown at rest in between
}

// called is closed once the start is called off; nil without one.
func (l *starting) called() <-chan struct{} {
	if l == nil {
		return nil
	}
	return l.quit
}

// afterStart is a step of a project's queue that waits for the agent.
type afterStart struct {
	of   *Chat
	f    func(err error)
	err  error
	over bool // the start is, and err says how
}

var (
	errCalledOff = errors.New("Stopped before the agent had started")
	errLetGo     = errors.New("The chat moved on before the agent had started")
)

// toldAs is what the agent's session had been told before it was opened anew: what changed since goes with the next message (changedWord).
type toldAs struct {
	session string
	told    choices
}

// toldBefore: caller holds c.mu.
func (c *Chat) toldBefore() (session string, told choices) {
	if t := c.toldAs; t != nil {
		return t.session, t.told
	}
	return c.meta.Session, c.meta.Told
}

// needsStart: a message can't be given to the chat's agent before it's started, or its session opened. Caller holds c.mu.
func (c *Chat) needsStart() bool {
	switch c.meta.Engine {
	case engineCodex:
		return c.meta.Session == "" || c.cx.srv == nil || c.cx.srv != cxRunning()
	case engineOpenCode:
		return c.meta.Session == "" || c.oc.srv == nil
	case engineAntigravity:
		return c.meta.Session == "" || c.ag.p == nil || c.ag.turn == 0 && c.ag.told != c.agInstructions()
	}
	return false
}

// holds: a message sent now waits. Caller holds c.mu.
func (c *Chat) holds() bool {
	return c.compacting != nil || c.naming != nil || c.starting != nil || len(c.heldBack)+len(c.after) > 0
}

// start starts the agent, if that isn't under way. Caller holds c.mu.
func (c *Chat) start() *starting {
	if c.starting != nil {
		return c.starting
	}
	l := &starting{quit: make(chan struct{}), done: make(chan struct{})}
	c.starting = l
	if c.toldAs == nil {
		c.toldAs = &toldAs{c.meta.Session, c.meta.Told}
	}
	c.startTurnIfIdle()
	c.setStatus("starting", "Starting "+agentName(c.meta.Engine))
	go c.startUp(l)
	return l
}

// openAgent has the agent running and the chat's session open in it. Caller holds c.mu, which is let go of meanwhile (beside); with no
// starting it's held all the time, for where the agent is up already.
func (c *Chat) openAgent(l *starting) (err error) {
	switch c.meta.Engine {
	case engineCodex:
		_, err = c.cxOpen(l)
	case engineOpenCode:
		_, err = c.ocOpen(l)
	case engineAntigravity:
		_, err = c.agOpen(l)
	}
	return err
}

// beside runs f with the chat's lock let go. errCalledOff: the start isn't wanted any more, and the chat may be another by now.
func (c *Chat) beside(l *starting, f func() error) error {
	if l == nil {
		return f()
	}
	c.mu.Unlock()
	err := f()
	c.mu.Lock()
	if c.starting != l || c.down || c.deleted {
		return errCalledOff
	}
	return err
}

func (c *Chat) startUp(l *starting) {
	c.mu.Lock()
	if c.starting != l || c.down || c.deleted {
		c.mu.Unlock()
		return
	}
	err := c.openAgent(l)
	if c.starting != l || c.down { // callOff has said so to those who wait, or the server stops
		c.mu.Unlock()
		return
	}
	if err == nil && c.needsStart() {
		err = fmt.Errorf("%s stopped right after its start", agentName(c.meta.Engine))
	}
	c.starting = nil
	c.state.Status, c.state.Activity, c.state.ActivityRu = "idle", "", "" // not shown: a message begins the turn at once
	var lost []Item
	if err != nil {
		log.Printf("chat %s: %s didn't start: %v", c.meta.ID[:8], agentName(c.meta.Engine), err)
		if l.aside {
			c.compactDue, c.meta.NextCompact = time.Time{}, c.meta.ContextTokens+c.compactFrom()/8
		} else {
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: err.Error(), State: "error"})
		}
		lost = c.dropHeld(agentRefused)
	} else if len(c.after) == 0 && serving.TryRLock() { // else the server is stopping: they're noted for the next one (underWay)
		c.sayHeldNow()
		serving.RUnlock()
	}
	if !c.busy() && (!l.awaited || err != nil) {
		c.atRest()
	}
	c.tellAfter(err)
	c.mu.Unlock()
	l.err = err
	close(l.done)
	c.notDelivered(lost, err)
}

// atRest shows that nothing has come of the start. Caller holds c.mu.
func (c *Chat) atRest() {
	c.state.TurnStart = nil
	c.emitState()
	listChanged()
}

// callOff: the start isn't wanted any more; what it has begun for this chat alone ends. Caller holds c.mu.
func (c *Chat) callOff(why error) {
	l := c.starting
	if l == nil {
		return
	}
	c.starting = nil
	close(l.quit)
	c.ocClose()
	c.agClose()
	c.state.TurnStart = nil
	c.setStatus("idle", "")
	c.tellAfter(why)
	l.err = why
	close(l.done)
	log.Printf("chat %s: the agent's start is called off", c.meta.ID[:8])
}

// stopStart is Stop during the start: what waits for the agent isn't sent. Caller holds c.mu.
func (c *Chat) stopStart() {
	lost := c.dropHeld(startStopped)
	c.callOff(errCalledOff)
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Stopped"})
	go c.notDelivered(lost, errCalledOff)
}

// dropHeld: no agent takes the messages held; they stay in the chat, to be sent again. Caller holds c.mu.
func (c *Chat) dropHeld(why string) (lost []Item) {
	for _, h := range c.heldBack {
		lost = append(lost, c.notTaken(h.id, why))
		if h.in.undo != nil {
			h.in.undo()
		}
	}
	c.heldBack = nil
	return lost
}

// notDelivered tells the tasks and chats they came from. No lock held.
func (c *Chat) notDelivered(lost []Item, err error) {
	for _, it := range lost {
		c.linkNotTaken(it, err.Error())
	}
}

// cantStart: there's no use in trying, and the chat says why. Caller holds c.mu.
func (c *Chat) cantStart() error {
	err := folderReady(c.projectDir())
	if err == nil && (c.meta.Engine == engineCodex && codexBin() == "" || c.meta.Engine == engineAntigravity && agyBin() == "") {
		err = errors.New(agentName(c.meta.Engine) + " isn't installed on this " + computer)
	}
	if err != nil {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: err.Error(), State: "error"})
	}
	return err
}

// agentUp returns once the chat's agent is running and its session open. For whoever sends a message right after; no lock held.
func (c *Chat) agentUp() error {
	c.mu.Lock()
	if c.starting == nil && (c.holds() || !c.needsStart() || c.deleted || c.down) {
		c.mu.Unlock()
		return nil
	}
	if err := c.cantStart(); err != nil && c.starting == nil {
		c.mu.Unlock()
		return err
	}
	l := c.start()
	l.awaited = true
	c.mu.Unlock()
	<-l.done
	return l.err
}

// whenUp calls f once the agent is up, or with why it isn't: at once, or later, in the order of the calls. Called under of's autoMu, and f is
// too; no other lock held.
func (c *Chat) whenUp(of *Chat, f func(err error)) {
	c.mu.Lock()
	if len(c.after) == 0 && (c.starting == nil && !c.needsStart() || c.compacting != nil || c.naming != nil || c.deleted) {
		c.mu.Unlock()
		f(nil)
		return
	}
	c.after = append(c.after, &afterStart{of: of, f: f})
	if len(c.after) == 1 || c.starting != nil {
		c.start().awaited = true
	}
	c.mu.Unlock()
}

// sayFirst is say for such a step: its message goes before what was written meanwhile.
func (c *Chat) sayFirst(in messageIn) (int, any) {
	in.first = true
	return c.say(in)
}

// tellAfter has the steps that waited for the start done, one after another. Caller holds c.mu.
func (c *Chat) tellAfter(err error) {
	for _, a := range c.after {
		if !a.over {
			a.err, a.over = err, true
		}
	}
	if len(c.after) == 0 || c.stepping {
		return
	}
	c.stepping = true
	go func() {
		for {
			c.mu.Lock()
			if len(c.after) == 0 || c.starting != nil && !c.after[0].over {
				c.stepping = false
				if c.starting == nil {
					if len(c.heldBack) > 0 {
						go c.sayHeld()
					} else if !c.busy() {
						c.atRest()
					}
				}
				c.mu.Unlock()
				return
			}
			a := c.after[0]
			c.mu.Unlock()
			if serving.TryRLock() { // else the server is stopping: the queue begins anew after it
				a.of.autoMu.Lock()
				a.f(a.err)
				a.of.autoMu.Unlock()
				serving.RUnlock()
				a.of.stepSoon()
			}
			c.mu.Lock()
			c.after = c.after[1:]
			c.mu.Unlock()
		}
	}()
}

// ---- a server that several chats use ----

// sharedStart is one that's starting: whoever needs it waits for it, and nobody else.
type sharedStart[S any] struct {
	done  chan struct{}
	quit  chan struct{} // nobody waits for it any more
	waits int
	s     *S
	err   error
}

// upShared is the server in *up, started by begin if there's none. mu guards *up and *under, and isn't held meanwhile. quit: whoever asks
// doesn't want it any more.
func upShared[S any](mu *sync.Mutex, up **S, under **sharedStart[S], quit <-chan struct{}, begin func(quit <-chan struct{}) (*S, error), gone func(*S) <-chan struct{}, stop func(*S)) (*S, error) {
	mu.Lock()
	if *up != nil {
		defer mu.Unlock()
		return *up, nil
	}
	st := *under
	if st == nil {
		st = &sharedStart[S]{done: make(chan struct{}), quit: make(chan struct{})}
		*under = st
		go func() {
			s, err := begin(st.quit)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				select {
				case <-gone(s):
					err = errors.New("It stopped right after its start")
				case <-st.quit:
					go stop(s)
					err = errCalledOff
				default:
					*up = s
				}
			}
			if *under == st {
				*under = nil
			}
			st.s, st.err = s, err
			close(st.done)
		}()
	}
	st.waits++
	mu.Unlock()
	select {
	case <-st.done:
		if st.err != nil {
			return nil, st.err
		}
		return st.s, nil
	case <-quit:
		mu.Lock()
		defer mu.Unlock()
		if st.waits--; st.waits == 0 {
			select {
			case <-st.done:
			default:
				close(st.quit)
				if *under == st {
					*under = nil
				}
			}
		}
		return nil, errCalledOff
	}
}

// stopOn ends a program that's starting once quit is closed, until over is called.
func stopOn(quit, gone <-chan struct{}, stop func()) (over func()) {
	ch := make(chan struct{})
	go func() {
		select {
		case <-quit:
			stop()
		case <-gone:
		case <-ch:
		}
	}()
	return func() { close(ch) }
}

// ---- events of one server for many chats ----

// lanes take the events of a server's chats: each chat's one after another, and one that's held up holds up no other.
type lanes struct {
	mu sync.Mutex
	of map[*Chat][]func()
}

func (l *lanes) do(c *Chat, f func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.of == nil {
		l.of = map[*Chat][]func(){}
	}
	waiting, going := l.of[c]
	l.of[c] = append(waiting, f)
	if !going {
		go l.run(c)
	}
}

func (l *lanes) run(c *Chat) {
	for {
		l.mu.Lock()
		if len(l.of[c]) == 0 {
			delete(l.of, c)
			l.mu.Unlock()
			return
		}
		f := l.of[c][0]
		l.of[c] = l.of[c][1:]
		l.mu.Unlock()
		f()
	}
}

// atOnce is lanes.do without the lanes.
func atOnce(_ *Chat, f func()) { f() }
