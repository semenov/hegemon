package main

import (
	"bytes"
	"compress/flate"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"
)

// The bytes of a site (site.go) between a device and this computer, inside the ordinary sealed connection of the app: whatever that goes
// through, the relay or a network of one's own, sees only sealed messages. The app opens a stream for each connection its web view makes;
// here it leads to the project's server, or to the project's pages.
//
// A message has "tun", the stream's number, given by the device, and one of: "open" (the device's), "ok", "d" (bytes), "z" (the same, raw
// DEFLATE), "got" (so many bytes have been passed on), "end" (with "why" if it never opened: "stopped", "refused").
//
// Neither side has more than tunWindow bytes of a stream on their way, nor the computer more than tunAll of all of them: a big file waits
// for the phone here, and not in the relay, which cuts off who is behind (docs/traffic.md).

const (
	tunWindow = 256 << 10
	tunAll    = 1 << 20
	tunPiece  = 32 << 10
	tunMost   = 64 // of a connection at once
)

type tunMsg struct {
	T    string   `json:"t,omitempty"` // "tun" in what the computer sends
	Tun  int      `json:"tun"`
	Open *tunOpen `json:"open,omitempty"`
	OK   bool     `json:"ok,omitempty"`
	D    []byte   `json:"d,omitempty"`
	Z    []byte   `json:"z,omitempty"`
	Got  int      `json:"got,omitempty"`
	End  bool     `json:"end,omitempty"`
	Why  string   `json:"why,omitempty"`
}

type tunOpen struct {
	Chat    string `json:"chat,omitempty"`
	Project string `json:"project,omitempty"`
	Port    int    `json:"port,omitempty"`
	Page    string `json:"page,omitempty"`
	Copy    int    `json:"copy,omitempty"`
}

// tunnels are a device's connection's streams.
type tunnels struct {
	send func(tunMsg) error
	mu   sync.Mutex
	room *sync.Cond // some of what was on its way has arrived, or a stream ended
	all  map[int]*tunnel
	out  int // of all, on their way
	shut bool
}

type tunnel struct {
	conn net.Conn // nil until it's open
	in   [][]byte // from the device, not yet passed on
	held int      // bytes in it
	out  int      // on their way to the device
	more *sync.Cond
	over bool
	last bool // the device has ended it: what's in `in` still goes
}

func newTunnels(send func(tunMsg) error) *tunnels {
	t := &tunnels{send: func(m tunMsg) error { m.T = "tun"; return send(m) }, all: map[int]*tunnel{}}
	t.room = sync.NewCond(&t.mu)
	return t
}

var tunMark = []byte(`"tun"`)

// tunnelMessage: whether it's one of these. Called by the loop that reads the relay, in the order they came, so nothing here waits.
func (m *macMux) tunnelMessage(ch uint32, pc *phoneChannel, plain []byte) bool {
	if !bytes.Contains(plain, tunMark) {
		return false
	}
	var in tunMsg
	if json.Unmarshal(plain, &in) != nil || in.Tun <= 0 {
		return false
	}
	pc.subMu.Lock()
	if pc.closed {
		pc.subMu.Unlock()
		return true
	}
	if pc.tuns == nil {
		pc.tuns = newTunnels(func(out tunMsg) error { return m.send(ch, pc, "sites", mustJSON(out)) })
	}
	ts := pc.tuns
	pc.subMu.Unlock()
	if in.Open != nil {
		if d := findDevice(pc.phoneKey); d == nil || !mayAll(d.ID) {
			return true
		}
	}
	ts.take(in, dialSite)
	return true
}

func (ts *tunnels) take(in tunMsg, dial func(tunOpen) (net.Conn, string)) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if ts.shut {
		return
	}
	t := ts.all[in.Tun]
	if in.Open != nil {
		if t != nil {
			return
		}
		if len(ts.all) >= tunMost {
			go ts.send(tunMsg{Tun: in.Tun, End: true, Why: "refused"})
			return
		}
		t = &tunnel{more: sync.NewCond(&ts.mu)}
		ts.all[in.Tun] = t
		go ts.run(in.Tun, t, *in.Open, dial)
		return
	}
	if t == nil { // ended here meanwhile
		return
	}
	if in.Got > 0 {
		n := min(in.Got, t.out)
		t.out -= n
		ts.out -= n
		ts.room.Broadcast()
	}
	if len(in.D) > 0 {
		if t.held += len(in.D); t.held > tunWindow+tunPiece { // it doesn't keep to what was agreed
			go ts.send(tunMsg{Tun: in.Tun, End: true})
			ts.drop(in.Tun, t)
			return
		}
		t.in = append(t.in, in.D)
		t.more.Broadcast()
	}
	if in.End {
		t.last = true
		t.more.Broadcast()
		if t.conn == nil || len(t.in) == 0 {
			ts.drop(in.Tun, t)
		}
	}
}

// drop: ts.mu is held.
func (ts *tunnels) drop(n int, t *tunnel) {
	if t.over {
		return
	}
	t.over = true
	ts.out -= t.out
	t.out = 0
	if ts.all[n] == t {
		delete(ts.all, n)
	}
	if t.conn != nil {
		go t.conn.Close()
	}
	t.more.Broadcast()
	ts.room.Broadcast()
}

func (ts *tunnels) close() {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.shut = true
	for n, t := range ts.all {
		ts.drop(n, t)
	}
}

func (ts *tunnels) run(n int, t *tunnel, to tunOpen, dial func(tunOpen) (net.Conn, string)) {
	conn, why := dial(to)
	ts.mu.Lock()
	if conn == nil {
		over := t.over
		ts.drop(n, t)
		ts.mu.Unlock()
		if !over {
			ts.send(tunMsg{Tun: n, End: true, Why: why})
		}
		return
	}
	if t.over {
		ts.mu.Unlock()
		conn.Close()
		return
	}
	t.conn = conn
	ts.mu.Unlock()
	if ts.send(tunMsg{Tun: n, OK: true}) != nil {
		ts.end(n, t, false)
		return
	}
	go ts.toSite(n, t)
	ts.toDevice(n, t)
}

func (ts *tunnels) end(n int, t *tunnel, tell bool) {
	ts.mu.Lock()
	over := t.over
	ts.drop(n, t)
	ts.mu.Unlock()
	if tell && !over {
		ts.send(tunMsg{Tun: n, End: true})
	}
}

func (ts *tunnels) toSite(n int, t *tunnel) {
	for {
		ts.mu.Lock()
		for len(t.in) == 0 && !t.over && !t.last {
			t.more.Wait()
		}
		if t.over || len(t.in) == 0 {
			ts.mu.Unlock()
			ts.end(n, t, false)
			return
		}
		data := t.in[0]
		t.in = t.in[1:]
		ts.mu.Unlock()
		if _, err := t.conn.Write(data); err != nil {
			ts.end(n, t, true)
			return
		}
		ts.mu.Lock()
		t.held -= len(data)
		ts.mu.Unlock()
		if ts.send(tunMsg{Tun: n, Got: len(data)}) != nil {
			ts.end(n, t, false)
			return
		}
	}
}

func (ts *tunnels) toDevice(n int, t *tunnel) {
	buf := make([]byte, tunPiece)
	for {
		ts.mu.Lock()
		for !t.over && (t.out+tunPiece > tunWindow || ts.out+tunPiece > tunAll) {
			ts.room.Wait()
		}
		over := t.over
		ts.mu.Unlock()
		if over {
			return
		}
		k, err := t.conn.Read(buf)
		if k > 0 {
			ts.mu.Lock()
			if t.over {
				ts.mu.Unlock()
				return
			}
			t.out += k
			ts.out += k
			ts.mu.Unlock()
			if ts.send(packPiece(n, buf[:k])) != nil {
				ts.end(n, t, false)
				return
			}
		}
		if err != nil {
			ts.end(n, t, true)
			return
		}
	}
}

// packPiece: packed here if that helps, since in base64 it would hardly pack; the letters of that take no room then, by the message's own packing.
func packPiece(n int, data []byte) tunMsg {
	if len(data) > compressAbove {
		var b bytes.Buffer
		w, _ := flate.NewWriter(&b, flate.BestSpeed)
		w.Write(data)
		w.Close()
		if b.Len() < len(data)*9/10 {
			return tunMsg{Tun: n, Z: b.Bytes()}
		}
	}
	return tunMsg{Tun: n, D: bytes.Clone(data)}
}

// dialSite connects a stream, or says why not.
func dialSite(to tunOpen) (net.Conn, string) {
	if to.Page != "" {
		main := ""
		if to.Project != "" {
			main, _ = projectDir(to.Project)
		} else if r, err := roomOfChat(to.Chat); err == nil {
			main = r.main
		}
		if main == "" || to.Copy < 0 {
			return nil, "refused"
		}
		p, _, _ := openPages(main, to.Copy, to.Page)
		if p == nil {
			return nil, "refused"
		}
		ours, theirs := net.Pipe()
		go p.serve(theirs)
		return ours, ""
	}
	r, err := roomOfChat(to.Chat)
	if err != nil {
		return nil, "refused"
	}
	addr, err := r.find(to.Port, false)
	if errors.Is(err, errNobody) {
		return nil, "stopped"
	}
	if err != nil {
		return nil, "refused"
	}
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, "stopped"
	}
	return conn, ""
}
