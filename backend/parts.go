package main

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// A bad network (docs/bad-network.md). A long message goes in parts, each a frame of its own: whoever waits sees that it's coming, pings get
// through between them, and no write of one frame takes longer than it may. Agreed in the handshake (`parts`), after `deflate`: the flag byte
// is then 2 for a part with more to come and 3 for the last one; put together they're the message with its own flag byte.
const (
	partBytes  = 32 << 10
	partsWhole = 48 << 20 // the most a device may send in parts
	flagPart   = 2
	flagLast   = 3
)

var errPart = errors.New("a part that doesn't fit")

// inParts cuts a message, flag byte and all, into what goes frame by frame; a short one stays as it is.
func inParts(msg []byte) [][]byte {
	if len(msg) <= partBytes {
		return [][]byte{msg}
	}
	var out [][]byte
	for len(msg) > 0 {
		n, flag := min(len(msg), partBytes), byte(flagPart)
		if n == len(msg) {
			flag = flagLast
		}
		out = append(out, append([]byte{flag}, msg[:n]...))
		msg = msg[n:]
	}
	return out
}

// whole takes a frame's content: the message once it's all there, nil while parts are missing. got: a part came, so the device is told.
// Short messages may come between the parts of a long one.
func (pc *phoneChannel) whole(plain []byte) (msg []byte, got bool, err error) {
	if !pc.parts || len(plain) == 0 || plain[0] != flagPart && plain[0] != flagLast {
		return plain, false, nil
	}
	if len(pc.coming)+len(plain) > partsWhole {
		return nil, false, errPart
	}
	pc.coming = append(pc.coming, plain[1:]...)
	if plain[0] == flagPart {
		return nil, true, nil
	}
	msg, pc.coming = pc.coming, nil
	return msg, true, nil
}

// ---- the way to the relay, looked after ----

// A dead connection says nothing of itself: after a sleep, in another network. So it's pinged often, at once when either has happened, and a
// server that isn't connected tries often too, since somebody may be waiting on a phone.
var (
	pingEvery   = 10 * time.Second
	pingPatient = 10 * time.Second
	pingHurried = 3 * time.Second // when there's a reason to think it's dead
	relayWaits  = 5 * time.Second // between two tries, at most
)

var stirred = struct {
	sync.Mutex
	c chan struct{} // closed when the network may be another one, or the computer has woken
}{c: make(chan struct{})}

func stirs() <-chan struct{} {
	stirred.Lock()
	defer stirred.Unlock()
	return stirred.c
}

func stir() {
	stirred.Lock()
	defer stirred.Unlock()
	close(stirred.c)
	stirred.c = make(chan struct{})
}

// waitForRelay is the pause between two tries, cut short by a new network.
func waitForRelay(d time.Duration) {
	d += time.Duration(rand.Int64N(int64(d)/4 + 1)) // not all the computers in one moment, after the relay's restart
	select {
	case <-time.After(d):
	case <-stirs():
	}
}

// keepAlive pings; a connection that doesn't answer is closed.
func keepAlive(ctx context.Context, conn *websocket.Conn) {
	for {
		patience, news := pingPatient, stirs()
		select {
		case <-ctx.Done():
			return
		case <-time.After(pingEvery):
		case <-news:
			patience = pingHurried
		}
		pctx, done := context.WithTimeout(ctx, patience)
		err := conn.Ping(pctx)
		done()
		if err != nil {
			conn.CloseNow() // a dead one won't answer a goodbye either, and that waits for 5 s
			return
		}
	}
}

// slept: by the clock on the wall much more has passed than the loop meant to wait. The other clock stands still in sleep.
func slept(from, to time.Time, meant time.Duration) bool {
	return to.Round(0).Sub(from.Round(0)) > meant+10*time.Second
}
