package main

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/coder/websocket"
)

// A phone's way out: what its Mac sent waits here for the phone's own connection, written by a goroutine of its own. One
// on a bad network (a train, a lift) held the Mac's reading loop before, up to writeTimeout for each frame, and with it
// the Mac's other phones, the iPad and the Mac app (Dec 25).
//
// Frames can't be left out, the encryption counts them. So a phone too far behind is disconnected: it comes back
// by itself and asks for what's new, as after any break.

// Variables for the tests.
var (
	phoneBehind = 16 << 20 // for one phone: a long chat and a few pictures at once are several MB
	allBehind   = 48 << 20 // for all of them, of the container's 128 MB: past it those with more than fairShare waiting go
	fairShare   = 1 << 20
)

var waiting atomic.Int64 // bytes in all the queues

type phone struct {
	conn *websocket.Conn
	net  string // whose turn it is to go (door.go)
	mark uint64 // of its key
	// Of the computer's list, under its mu:
	ch       uint32
	known    bool // welcomed here before with this key
	welcomed bool
	out      bool // sent away: counts no more, and its own goroutine tells the computer, after the channel's opening

	mu    sync.Mutex
	queue [][]byte
	size  int
	bye   func()        // after the last frame
	over  bool          // nothing more is taken
	news  chan struct{} // something in the queue, or bye
}

func newPhone(c *websocket.Conn) *phone { return &phone{conn: c, news: make(chan struct{}, 1)} }

// send queues a frame; it never waits for the phone.
func (p *phone) send(data []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.over {
		return
	}
	if behind := p.size + len(data); p.size > 0 && (behind > phoneBehind || behind > fairShare && int(waiting.Load())+len(data) > allBehind) {
		p.drop()
		go p.conn.CloseNow()
		return
	}
	p.queue = append(p.queue, data)
	p.size += len(data)
	waiting.Add(int64(len(data)))
	p.poke()
}

// close says goodbye after what's still in the queue ("not paired" comes right before it).
func (p *phone) close(code websocket.StatusCode, why string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.over {
		return
	}
	p.over = true
	p.bye = func() { p.conn.Close(code, why) }
	p.poke()
}

func (p *phone) poke() {
	select {
	case p.news <- struct{}{}:
	default:
	}
}

// drop forgets what's waiting. Caller holds p.mu.
func (p *phone) drop() {
	waiting.Add(-int64(p.size))
	p.queue, p.size, p.over = nil, 0, true
}

// run writes until the phone is gone (ctx) or was said goodbye to.
func (p *phone) run(ctx context.Context) {
	defer func() {
		p.mu.Lock()
		p.drop()
		p.mu.Unlock()
	}()
	for {
		p.mu.Lock()
		var next []byte
		if len(p.queue) > 0 {
			next = p.queue[0]
		}
		bye := p.bye
		p.mu.Unlock()
		switch {
		case next != nil:
			if write(ctx, p.conn, next) != nil {
				p.conn.CloseNow()
				return
			}
			p.mu.Lock()
			if len(p.queue) > 0 { // else dropped meanwhile
				p.queue[0] = nil
				p.queue = p.queue[1:]
				p.size -= len(next)
				waiting.Add(-int64(len(next)))
			}
			p.mu.Unlock()
		case bye != nil:
			bye()
			return
		default:
			select {
			case <-ctx.Done():
				return
			case <-p.news:
			}
		}
	}
}
