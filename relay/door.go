package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"log"
	"net/netip"
	"slices"
	"time"

	"github.com/coder/websocket"
)

// Who gets one of a computer's places. Anybody who knows a computer's ID can connect here, and only the computer can tell its own
// devices from others: it answers their first message with a "welcome". That and the first message go in the open (backend/e2e.go),
// so they're seen here, and:
//
//   - a connection that has said nothing yet takes no place, and the computer doesn't hear of it;
//   - from its first message to the welcome it's a stranger. Strangers have places of their own (maxStrangers), and when those are
//     taken, a new one isn't turned away: the oldest goes, of the network that holds the most. The computer answers within
//     moments, so one of its own devices is through before its turn to go comes, however many others keep connecting;
//   - welcomed, it has one of the devices' places (maxPhonesPerMac), which no stranger can take;
//   - the key a device was welcomed with is remembered (its hash, in memory, guest.devices): the next time it isn't a stranger.
//
// So servers and apps need to know nothing of it.

const (
	maxStrangers = 64
	maxKnown     = 32
	strangerSays = 8 << 10 // bytes in a message; the handshake's are some hundreds
	strangerMsgs = 4       // the longest talk before a welcome is the digits', two messages
)

// From connecting to the welcome. The app itself gives up after 15 s, with digits after 20. A variable for the tests.
var introduction = 25 * time.Second

// opening is what's read here of the messages before a channel is encrypted.
type opening struct {
	T   string `json:"t"`
	Key []byte `json:"key"`
}

func readOpening(data []byte) (o opening) {
	if len(data) > 0 && data[0] == '{' && len(data) <= strangerSays {
		json.Unmarshal(data, &o)
	}
	return o
}

// deviceMark is what's remembered of a device's key; 0 is none.
func deviceMark(key []byte) uint64 {
	if len(key) != 32 {
		return 0
	}
	sum := sha256.Sum256(key)
	return binary.BigEndian.Uint64(sum[:])
}

// neighbours is the network strangers are counted by: for IPv6 a /48, which one customer often has whole.
func neighbours(net string) string {
	if p, err := netip.ParsePrefix(net); err == nil && p.Addr().Is6() {
		if wide, err := p.Addr().Prefix(48); err == nil {
			return wide.String()
		}
	}
	return net
}

// isDevice: this key was welcomed by this computer.
func (rl *relay) isDevice(mac string, mark uint64) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	g := rl.guests[mac]
	return g != nil && mark != 0 && slices.Contains(g.devices, mark)
}

// noteDevice remembers a key that was welcomed, the latest last, or forgets one that was refused.
func (rl *relay) noteDevice(mac string, mark uint64, welcome bool) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	g := rl.guests[mac]
	if g == nil || mark == 0 {
		return
	}
	g.devices = slices.DeleteFunc(g.devices, func(x uint64) bool { return x == mark })
	if !welcome {
		return
	}
	if len(g.devices) >= maxKnown {
		g.devices = slices.Delete(g.devices, 0, 1)
	}
	g.devices = append(g.devices, mark)
}

// places counts the devices' places that are taken. With m.mu held.
func (m *mac) places() (n int) {
	for _, p := range m.phones {
		if !p.out && (p.known || p.welcomed) {
			n++
		}
	}
	return n
}

func (p *phone) stranger() bool { return !p.out && !p.known && !p.welcomed }

// letIn gives a connection that has said its first message a channel. false: its devices' places are all taken.
func (m *mac) letIn(p *phone) bool {
	m.mu.Lock()
	var out *phone
	if p.known {
		if m.places() >= maxPhonesPerMac {
			m.mu.Unlock()
			return false
		}
	} else if out = m.oneTooMany(); out != nil {
		out.out = true
		if time.Since(m.crowded) > 10*time.Minute {
			m.crowded = time.Now()
			log.Printf("mac %s…: many strangers at its door", m.id[:8])
		}
	}
	m.next++
	p.ch = m.next
	m.phones[p.ch] = p
	m.mu.Unlock()
	if out != nil {
		go out.conn.CloseNow()
	}
	return true
}

// oneTooMany is the stranger who goes when another comes, nil while there's room. With m.mu held.
func (m *mac) oneTooMany() (out *phone) {
	n, by := 0, map[string]int{}
	for _, p := range m.phones {
		if p.stranger() {
			n++
			by[p.net]++
		}
	}
	if n < maxStrangers {
		return nil
	}
	for _, p := range m.phones {
		if !p.stranger() {
			continue
		}
		if out == nil || by[p.net] > by[out.net] || by[p.net] == by[out.net] && p.ch < out.ch {
			out = p
		}
	}
	return out
}

// heard looks at what the computer says to one it hasn't welcomed yet. false: it's one of its devices, but there's no place.
func (rl *relay) heard(m *mac, p *phone, data []byte) bool {
	if readOpening(data).T != "welcome" {
		return true
	}
	m.mu.Lock()
	if m.phones[p.ch] != p || p.out { // gone meanwhile
		m.mu.Unlock()
		return true
	}
	if !p.known && m.places() >= maxPhonesPerMac {
		p.out = true
		m.mu.Unlock()
		p.close(codeTooMany, "too many connections")
		return false
	}
	p.welcomed = true
	m.mu.Unlock()
	rl.phoneCount.Add(1)
	p.conn.SetReadLimit(maxFrame) // before the welcome goes on: what comes after it may be long
	rl.noteDevice(m.id, p.mark, true)
	return true
}

// late sends away one that wasn't welcomed in time.
func (m *mac) late(p *phone) {
	m.mu.Lock()
	still := m.phones[p.ch] == p && !p.welcomed
	if still {
		p.out = true
	}
	m.mu.Unlock()
	if still {
		p.conn.CloseNow()
	}
}

// has: p still has its channel; and it was welcomed.
func (m *mac) has(p *phone) (here, welcomed bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.phones[p.ch] == p && !p.out, p.welcomed
}

// firstWords waits for what a new connection says first.
func firstWords(ctx context.Context, c *websocket.Conn) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, introduction)
	defer cancel()
	_, data, err := c.Read(ctx)
	return data, err
}
