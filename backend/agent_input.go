package main

import (
	"errors"
	"io"
	"sync"
	"time"
)

// What an agent is told goes into its input beside the chat's lock, line after line in the order it was given: an agent that doesn't
// read (a big picture is more than the pipe holds) would else hold the chat, and with it whatever goes through all the chats.
// One that reads nothing for writeMost is given up: its input is closed, which ends it.

var (
	writeMost  = time.Minute            // for one line; a busy Mac may keep an agent from reading for a while
	writeGrace = 100 * time.Millisecond // whoever writes waits so long, to hear at once that the agent is gone
	writeLast  = time.Second            // for what's still to be written, when the input is closed
	writeStuck = 5 * time.Second        // from then on it's taken for one that doesn't listen
)

var errNotReading = errors.New("it doesn't answer")

// agentInput is a program's input. The zero value is ready.
type agentInput struct {
	mu      sync.Mutex
	lines   []*inputLine
	going   bool          // something is being written
	since   time.Time     // the line under way
	idle    chan struct{} // closed once nothing is being written
	closing bool
	err     error // nothing more goes in
}

type inputLine struct {
	data []byte
	done chan struct{}
	err  error
	late func(error) // hears of a failure whoever wrote it didn't wait for
	left bool        // they didn't
}

// put writes data after all that was put before. An error that comes at once is returned; late (or nil) hears of a later one, with no lock held.
func (in *agentInput) put(w io.WriteCloser, data []byte, late func(error)) error {
	l := &inputLine{data: data, done: make(chan struct{}), late: late}
	in.mu.Lock()
	if in.err != nil || in.closing {
		defer in.mu.Unlock()
		if in.err == nil {
			return io.ErrClosedPipe
		}
		return in.err
	}
	in.lines = append(in.lines, l)
	if !in.going {
		in.going, in.since, in.idle = true, time.Now(), make(chan struct{})
		go in.run(w)
	}
	stuck := time.Since(in.since) > writeStuck
	in.mu.Unlock()
	if !stuck {
		t := time.NewTimer(writeGrace)
		defer t.Stop()
		select {
		case <-l.done:
		case <-t.C:
		}
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	select {
	case <-l.done:
		return l.err
	default:
		l.left = true
		return nil
	}
}

func (in *agentInput) run(w io.WriteCloser) {
	for {
		in.mu.Lock()
		if len(in.lines) == 0 || in.err != nil {
			rest, err := in.lines, in.err
			in.lines, in.going = nil, false
			for _, l := range rest {
				l.err = err
				close(l.done)
			}
			close(in.idle)
			in.mu.Unlock()
			for _, l := range rest {
				l.failed()
			}
			return
		}
		l := in.lines[0]
		in.since = time.Now()
		in.mu.Unlock()
		over := time.AfterFunc(writeMost, func() {
			in.mu.Lock()
			if in.err == nil {
				in.err = errNotReading
			}
			in.mu.Unlock()
			w.Close() // the write ends with an error
		})
		_, err := w.Write(l.data)
		over.Stop()
		in.mu.Lock()
		if err != nil {
			if in.err == nil {
				in.err = err
			}
			in.mu.Unlock()
			continue // it's still the first of those that failed
		}
		in.lines = in.lines[1:]
		close(l.done)
		in.mu.Unlock()
	}
}

// failed tells whoever didn't wait. l.done is closed, so left doesn't change any more.
func (l *inputLine) failed() {
	if l.left && l.late != nil {
		l.late(l.err)
	}
}

// stuck: it hasn't read a line for some time.
func (in *agentInput) stuck() bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.err == errNotReading || in.going && time.Since(in.since) > writeStuck
}

// gaveUp: it was ended since it didn't read.
func (in *agentInput) gaveUp() bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.err == errNotReading
}

// patience is how long the agent is given to end by itself once its input is closed: none if it doesn't read that anyway.
func (in *agentInput) patience() time.Duration {
	if in.gaveUp() {
		return 0
	}
	return 5 * time.Second
}

// close closes the input after what's been put, or in a moment in any case: a pipe may be closed during a write, which then fails.
// Never waits.
func (in *agentInput) close(w io.WriteCloser) {
	in.mu.Lock()
	in.closing = true
	going, idle := in.going, in.idle
	in.mu.Unlock()
	if !going {
		w.Close()
		return
	}
	go func() {
		select {
		case <-idle:
		case <-time.After(writeLast):
		}
		w.Close()
	}()
}
