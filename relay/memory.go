package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"syscall"
	"time"

	"github.com/coder/websocket"
)

// The container has 128 MB, and past that it's killed, with everybody's connections. So whatever can grow at somebody else's
// will is counted here: each connection and request, the message that's being read from it, what waits for a phone (phone.go).
//
// Over the limit nobody waits and nobody new is turned away: the one who holds the most goes, of the network that holds the most,
// and by that is meant how much and for how long: an ordinary message, a big one too, is through in a moment, and what
// somebody wants to fill the memory with stays. By the size alone a chat with a message of 3 MB was cut off as soon as a dozen
// networks had 4 MB each (tried). Who was cut off comes back by itself.

// limits of the memory's; the tests have their own.
type memoryLimits struct {
	forAll  int           // the rest is for the program, what it no longer needs but still has, and the system's buffers (smallBuffers)
	forNet  int           // of it for one network, neighbours(): two devices as far behind as they may be
	message time.Duration // from a message's first byte to its last. One that takes longer than 40 s mostly fails anyway: a ping's answer can't get past it
	body    time.Duration // for the body of a small request
}

var usualLimits = memoryLimits{48 << 20, 32 << 20, time.Minute, 20 * time.Second}

const (
	connCosts  = 32 << 10 // a connection that does nothing
	frameCosts = 64       // a frame that waits, beside its bytes
	authSays   = 4 << 10  // bytes in a computer's answer to the challenge: some 250
	mostBody   = 64 << 10 // of a small request (accounts.go)
	goLimit    = 64 << 20 // where Go begins to collect harder
	unsent     = 32 << 10 // smallBuffers
	unread     = 32 << 10
)

type memory struct {
	mu   sync.Mutex
	most memoryLimits
	all  int
	nets map[string]*netMemory
}

type netMemory struct {
	size  int
	holds map[*hold]bool
}

// hold is what one connection, request or queue has of the room.
type hold struct {
	of   *memory
	net  string
	size int
	idle int       // of it what it costs doing nothing
	busy time.Time // since when it has had more than that
	out  bool      // sent away, or done: counts nothing any more
	end  func()    // cuts it off; called in a goroutine of its own
}

func newMemory() *memory { return &memory{most: usualLimits, nets: map[string]*netMemory{}} }

func (r *memory) open(net string, end func()) *hold {
	return &hold{of: r, net: neighbours(net), end: end}
}

// take counts n more. false: this one is cut off, or was before, and is to forget what it has.
func (h *hold) take(n int) bool {
	r := h.of
	r.mu.Lock()
	defer r.mu.Unlock()
	if h.out {
		return false
	}
	mine := r.nets[h.net]
	if mine == nil {
		mine = &netMemory{holds: map[*hold]bool{}}
		r.nets[h.net] = mine
	}
	mine.holds[h] = true
	now := time.Now()
	if h.size <= h.idle {
		h.busy = now
	}
	h.size, mine.size, r.all = h.size+n, mine.size+n, r.all+n
	for mine.size > r.most.forNet {
		r.cut(mine, now)
	}
	for r.all > r.most.forAll {
		var most *netMemory
		weighs := -1.0
		for _, x := range r.nets {
			all := 0.0
			for h := range x.holds {
				all += h.weight(now)
			}
			if all > weighs {
				most, weighs = x, all
			}
		}
		r.cut(most, now)
	}
	return !h.out
}

// weight is how much it holds times how long; what's idle counts only when there's nothing else to go by.
func (h *hold) weight(now time.Time) float64 {
	return float64(max(0, h.size-h.idle))*now.Sub(h.busy).Seconds() + float64(h.size)/1000
}

// cut sends away the one that weighs the most of this network's. With r.mu held.
func (r *memory) cut(of *netMemory, now time.Time) {
	var most *hold
	weighs := -1.0
	for h := range of.holds {
		if x := h.weight(now); x > weighs {
			most, weighs = h, x
		}
	}
	r.forget(most)
	if most.end != nil {
		go most.end()
	}
}

func (r *memory) forget(h *hold) {
	if h.out {
		return
	}
	h.out = true
	if of := r.nets[h.net]; of != nil && of.holds[h] {
		of.size, r.all = of.size-h.size, r.all-h.size
		if delete(of.holds, h); len(of.holds) == 0 {
			delete(r.nets, h.net)
		}
	}
	h.size = 0
}

func (h *hold) give(n int) {
	h.of.mu.Lock()
	defer h.of.mu.Unlock()
	if !h.out {
		h.size -= n
		h.of.nets[h.net].size -= n
		h.of.all -= n
	}
}

func (h *hold) done() {
	h.of.mu.Lock()
	defer h.of.mu.Unlock()
	h.of.forget(h)
}

// endsBy says how it's cut off from now on.
func (h *hold) endsBy(end func()) {
	h.of.mu.Lock()
	defer h.of.mu.Unlock()
	if h.end = end; h.out {
		go end()
	}
}

func (r *memory) limits() memoryLimits {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.most
}

func (r *memory) size() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.all
}

var errNoRoom = errors.New("no room for this message")

// reader reads a connection's messages, each counted as it comes and until the next is asked for.
type reader struct {
	c    *websocket.Conn
	hold *hold
	has  int
}

// next is the next message, with `before` empty bytes in front of it. It waits for one as long as ctx lets it, but not for
// the rest of one that has begun.
func (r *reader) next(ctx context.Context, before int) ([]byte, error) {
	r.hold.give(r.has)
	r.has = 0
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	_, from, err := r.c.Reader(ctx)
	if err != nil {
		return nil, err
	}
	defer time.AfterFunc(r.hold.of.limits().message, cancel).Stop()
	// In pieces, and only then in one: a buffer that grows would have to be copied each time.
	var pieces [][]byte
	n, size := 0, 1<<10
	for err == nil {
		if r.has += size; !r.hold.take(size) {
			r.c.CloseNow()
			return nil, errNoRoom
		}
		piece, got := make([]byte, size), 0
		for got < size && err == nil {
			var k int
			k, err = from.Read(piece[got:])
			got += k
		}
		pieces, n = append(pieces, piece[:got]), n+got
		size = min(2*size, 256<<10)
	}
	if err != io.EOF {
		return nil, err
	}
	whole, pieced := before+n+frameCosts, r.has
	r.has += whole
	if !r.hold.take(whole) {
		r.c.CloseNow()
		return nil, errNoRoom
	}
	data := make([]byte, before, before+n)
	for _, p := range pieces {
		data = append(data, p...)
	}
	r.has = whole
	r.hold.give(pieced)
	return data, nil
}

type holdKey struct{}

func holdOf(r *http.Request) *hold { return r.Context().Value(holdKey{}).(*hold) }

// countIn: each request, a WebSocket too, is one of its network's open connections and has its part of the room. A small
// request's body has to come in time; the uploads of files have times of their own (unhurried).
func (rl *relay) countIn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctl := http.NewResponseController(w)
		small := r.Method != http.MethodPut && r.ContentLength != 0
		if r.ContentLength != 0 { // also of one that's refused: its body is still read then, by net/http
			ctl.SetReadDeadline(time.Now().Add(rl.memory.limits().body))
			r.Body = &inTime{r.Body, ctl}
		}
		from := clientAddress(r)
		refuse := func() { // without waiting for the rest of its body, which would lie in the system's buffers
			w.Header().Set("Connection", "close")
			tooMany(w, "this network")
			ctl.SetReadDeadline(time.Now())
		}
		if !rl.enter(from) {
			refuse()
			return
		}
		defer rl.exit(from)
		h := rl.memory.open(from, func() {
			ctl.SetReadDeadline(time.Now())
			ctl.SetWriteDeadline(time.Now())
		})
		defer h.done()
		h.idle = connCosts
		if !h.take(connCosts) || small && !h.take(2*mostBody) { // the body as it's read, and what's made of it
			refuse()
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), holdKey{}, h)))
	})
}

// inTime takes the time limit off once the body is here: one that runs out later would end the request while it's being answered.
type inTime struct {
	io.ReadCloser
	ctl *http.ResponseController
}

func (b *inTime) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err == io.EOF {
		b.ctl.SetReadDeadline(time.Time{})
	}
	return n, err
}

// smallBuffers: the system's own buffers are of the container's memory too, and grow to some MB for each connection that isn't
// read. What goes out is held back by TCP_NOTSENT_LOWAT and not by the buffer's size: with a small buffer a message of 3 MB took 5 s
// between programs on one machine (tried).
func smallBuffers(ctx context.Context, c net.Conn) context.Context {
	if t, ok := c.(*net.TCPConn); ok {
		if raw, err := t.SyscallConn(); err == nil && runtime.GOOS == "linux" {
			raw.Control(func(fd uintptr) { syscall.SetsockoptInt(int(fd), syscall.IPPROTO_TCP, 25, unsent) })
		}
	}
	return ctx
}

// listen: what comes in is held back from the listening socket on, since it lies in the system's buffers before the connection is ours:
// 1500 requests at once with 50 KB each were enough to have the container killed (tried).
func listen(addr string) (net.Listener, error) {
	lc := net.ListenConfig{Control: func(_, _ string, raw syscall.RawConn) error {
		return raw.Control(func(fd uintptr) { syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, unread) })
	}}
	return lc.Listen(context.Background(), "tcp", addr)
}

func limitGo() {
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(goLimit)
	}
}
