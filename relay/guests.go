package main

import (
	"errors"
	"log"
	"net/http"
	"time"
)

// Who may use what everybody shares here: the room for files, notifications, the speech model.
//
// A key costs nothing to make, so a signature alone proves nothing: with limits by computer only, four made-up keys
// filled all the room for files. And nobody has to sign in with an email. So:
//
//   - only a computer that's connected, or was within two days, gets anything (knows);
//   - what those without an email take is also counted by the network they connected from, which is harder to have many of;
//   - those who came less than a day ago are newcomers, and all of them together get only a part. However many keys and
//     networks somebody has today, the rest stays for who was here before. A newcomer alone notices nothing of it.
//
// All of it is in memory: about a computer without an email nothing is kept on the disk. So after a restart everybody
// would be new; those who come back in its first minutes were here before it, and count as such.

const (
	guestLife  = 48 * time.Hour // the model's tokens are good as long (modelMostAge)
	newFor     = 24 * time.Hour
	comingBack = 10 * time.Minute
	maxGuests  = 20000
	// Open connections of one network, computers and devices together: each takes some 30 KB of the container's 128 MB.
	maxOpen = 400
)

type guest struct {
	net         string // the network it connected from
	first, last time.Time
	early       bool     // came back right after a restart
	devices     []uint64 // the keys it has welcomed (door.go)
}

type standing struct {
	net    string // "": signed in with an email, not counted by network
	newbie bool
}

// here notes that a computer has connected from this network. With rl.mu held.
func (rl *relay) here(mac, net string) {
	now := time.Now()
	if now.Sub(rl.cleared) > 10*time.Minute || len(rl.guests) >= maxGuests && now.Sub(rl.cleared) > 10*time.Second {
		rl.cleared = now
		full := len(rl.guests) >= maxGuests
		for m, g := range rl.guests {
			if rl.macs[m] == nil && (now.Sub(g.last) > guestLife || full && g.isNew(now)) {
				delete(rl.guests, m)
			}
		}
	}
	g := rl.guests[mac]
	if g == nil {
		if len(rl.guests) >= maxGuests {
			return // it's connected all the same, and known while it is
		}
		g = &guest{first: now, early: now.Sub(rl.began) < comingBack}
		rl.guests[mac] = g
	}
	g.net, g.last = net, now
}

func (g *guest) isNew(now time.Time) bool { return !g.early && now.Sub(g.first) < newFor }

// standing: ok is that this computer is known here, connected now, lately, or signed in with an email.
func (rl *relay) standing(mac string) (s standing, ok bool) {
	rl.accounts.mu.Lock()
	_, c := rl.accounts.of(mac)
	required := rl.accounts.required
	rl.accounts.mu.Unlock()
	if c != nil {
		return standing{}, true
	}
	if required {
		return standing{}, false
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	m, g := rl.macs[mac], rl.guests[mac]
	switch {
	case g != nil && (m != nil || now.Sub(g.last) < guestLife):
		return standing{net: g.net, newbie: g.isNew(now)}, true
	case m != nil:
		return standing{net: m.net, newbie: true}, true
	}
	return standing{}, false
}

func (rl *relay) knows(mac string) bool {
	_, ok := rl.standing(mac)
	return ok
}

// notKnown answers a stranger. 503, so that a computer whose connection is just coming back after a restart of ours
// tries a notification again (backend/push.go does from 500 on).
func notKnown(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "5")
	fail(w, http.StatusServiceUnavailable, errors.New("this computer isn't connected"))
}

// enter counts an open connection of this network; false: it has too many.
func (rl *relay) enter(net string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if rl.open[net] >= maxOpen {
		return false
	}
	rl.open[net]++
	return true
}

func (rl *relay) exit(net string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if rl.open[net]--; rl.open[net] <= 0 {
		delete(rl.open, net)
	}
}

// report says in the log how many are here, when that has changed: /healthz, open to anybody, doesn't.
func (rl *relay) report() {
	var said [4]int64
	for ; ; time.Sleep(10 * time.Minute) {
		n, size := rl.blobs.usage()
		now := [4]int64{rl.macCount.Load(), rl.phoneCount.Load(), int64(n), size}
		if now != said {
			log.Printf("here now: %d computers, %d devices, %d files (%d bytes)", now[0], now[1], now[2], now[3])
			said = now
		}
	}
}
