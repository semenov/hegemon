package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// A computer that answers as the server does (backend/relay.go), `delay` after it's asked.
type doorMac struct {
	*testMac
	mu    sync.Mutex
	ours  map[string]bool // keys it welcomes
	open  map[uint32]bool // channels
	said  map[uint32]bool // that it has welcomed
	most  int
	mute  atomic.Bool // answers nobody
	delay time.Duration
}

func (d *doorMac) serve(ctx context.Context) {
	later := func(f func()) { time.AfterFunc(d.delay, f) }
	for {
		_, f, err := d.conn.Read(ctx)
		if err != nil {
			return
		}
		ch, data := binary.BigEndian.Uint32(f), f[5:]
		d.mu.Lock()
		switch f[4] {
		case frameOpen:
			d.open[ch] = true
			d.most = max(d.most, len(d.open))
		case frameClose:
			delete(d.open, ch)
		case frameData:
			o := readOpening(data)
			switch {
			case d.said[ch]:
				d.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameData, data)) // echo
			case d.mute.Load():
			case d.ours[string(o.Key)]:
				d.said[ch] = true
				later(func() {
					d.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameData, []byte(`{"eph":"x","t":"welcome"}`)))
				})
			case o.T == "code":
				later(func() { d.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameData, []byte(`{"t":"code"}`))) })
			case o.T == "proof":
				later(func() { d.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameData, []byte(`{"t":"link"}`))) })
			default:
				delete(d.open, ch)
				later(func() {
					d.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameData, []byte(`{"t":"error","error":"not paired"}`)))
					d.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameClose, nil))
				})
			}
		}
		d.mu.Unlock()
	}
}

func (d *doorMac) channels() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.open)
}

func deviceKey() []byte { k := make([]byte, 32); rand.Read(k); return k }

func helloOf(key []byte) []byte {
	b, _ := json.Marshal(map[string]any{"t": "hello", "key": key, "eph": key})
	return b
}

func newDoor(t *testing.T, ctx context.Context, delay time.Duration) (*relay, *doorMac, string) {
	srv, ws := newTestRelay(t)
	rl := relayOf(srv)
	d := &doorMac{testMac: connect(t, ws, newKey()), ours: map[string]bool{}, open: map[uint32]bool{}, said: map[uint32]bool{}, delay: delay}
	go d.serve(ctx)
	return rl, d, ws
}

// from dials as somebody at this address.
func (d *doorMac) from(ctx context.Context, ws, address string) (*websocket.Conn, error) {
	c, _, err := websocket.Dial(ctx, ws+"/v1/phone?id="+d.id, &websocket.DialOptions{HTTPHeader: http.Header{"X-Forwarded-For": {address}}})
	return c, err
}

// enters: a device with this key gets its welcome, and a long message through after it.
func (d *doorMac) enters(ctx context.Context, ws, address string, key []byte) (*websocket.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	c, err := d.from(ctx, ws, address)
	if err != nil {
		return nil, err
	}
	c.SetReadLimit(maxFrame)
	c.Write(ctx, websocket.MessageBinary, helloOf(key))
	_, data, err := c.Read(ctx)
	if err != nil {
		return nil, err
	}
	if readOpening(data).T != "welcome" {
		return nil, fmt.Errorf("answered %q", data)
	}
	c.Write(ctx, websocket.MessageBinary, make([]byte, 100<<10))
	if _, data, err = c.Read(ctx); err != nil || len(data) != 100<<10 {
		return nil, fmt.Errorf("after the welcome: %d bytes, %v", len(data), err)
	}
	return c, nil
}

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal(what)
		}
	}
}

// Connections that say nothing take no place; those who weren't welcomed in time are gone, at the computer too.
func TestSilentStrangers(t *testing.T) {
	was := introduction
	introduction = time.Second
	defer func() { introduction = was }()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, d, ws := newDoor(t, ctx, 0)
	key := deviceKey()
	d.ours[string(key)] = true
	var silent []*websocket.Conn
	for range 2 * (maxPhonesPerMac + maxStrangers) {
		c, err := d.from(ctx, ws, "198.51.100.7")
		if err != nil {
			t.Fatal(err)
		}
		silent = append(silent, c)
	}
	if n := d.channels(); n != 0 {
		t.Fatalf("the computer heard of %d", n)
	}
	mine, err := d.enters(ctx, ws, "203.0.113.5", key)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range silent {
		if _, _, err := c.Read(ctx); err == nil || ctx.Err() != nil {
			t.Fatal("still here: ", err)
		}
	}
	// One that speaks, and then waits.
	c, _ := d.from(ctx, ws, "198.51.100.7")
	c.Write(ctx, websocket.MessageBinary, []byte(`{"t":"code","room":"123"}`))
	if _, data, err := c.Read(ctx); readOpening(data).T != "code" {
		t.Fatal(string(data), err)
	}
	if _, _, err := c.Read(ctx); err == nil || ctx.Err() != nil {
		t.Fatal("still here: ", err)
	}
	until(t, "the computer still has a channel for it", func() bool { return d.channels() == 1 })
	// The welcomed one stays.
	mine.Write(ctx, websocket.MessageBinary, []byte("still here"))
	if _, data, err := mine.Read(ctx); string(data) != "still here" {
		t.Fatal(string(data), err)
	}
}

// Strangers come again and again, from many networks, and the computer is slow to answer: devices get in all the same, one that was here
// before, a new one, and one with digits.
func TestStrangersKeepComing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	rl, d, ws := newDoor(t, ctx, 150*time.Millisecond)
	before := deviceKey()
	d.ours[string(before)] = true
	c, err := d.enters(ctx, ws, "203.0.113.5", before)
	if err != nil {
		t.Fatal(err)
	}
	c.CloseNow()
	var fresh [][]byte
	d.mu.Lock()
	for range 10 {
		k := deviceKey()
		d.ours[string(k)], fresh = true, append(fresh, k)
	}
	d.mu.Unlock()

	fctx, stop := context.WithCancel(ctx)
	defer stop()
	var tries atomic.Int64
	for i := range 40 {
		go func() {
			for n := 0; fctx.Err() == nil; n++ {
				c, err := d.from(fctx, ws, fmt.Sprintf("2001:db8:%x:%x::1", i%5, i*1000+n/200))
				if err != nil {
					time.Sleep(10 * time.Millisecond)
					continue
				}
				tries.Add(1)
				c.Write(fctx, websocket.MessageBinary, []byte(`{"t":"code","room":"123"}`)) // answered, and holds on
				go func() { c.Read(fctx); c.Read(fctx); c.CloseNow() }()
				time.Sleep(50 * time.Millisecond)
			}
		}()
	}
	until(t, "no crowd", func() bool { return d.channels() >= maxStrangers })
	for i, k := range fresh {
		if _, err := d.enters(ctx, ws, "203.0.113.5", before); err != nil {
			t.Fatalf("known, try %d: %v", i, err)
		}
		if _, err := d.enters(ctx, ws, fmt.Sprintf("203.0.113.%d", 10+i), k); err != nil {
			t.Fatalf("new, try %d: %v", i, err)
		}
		c, err := d.from(ctx, ws, "203.0.113.200")
		if err != nil {
			t.Fatal(err)
		}
		for _, step := range [][2]string{{"code", "code"}, {"proof", "link"}} {
			c.Write(ctx, websocket.MessageBinary, []byte(`{"t":"`+step[0]+`"}`))
			if _, data, err := c.Read(ctx); readOpening(data).T != step[1] {
				t.Fatalf("digits, try %d: %q %v", i, data, err)
			}
		}
		c.CloseNow()
	}
	d.mu.Lock()
	t.Logf("%d strangers came, at most %d channels at the computer", tries.Load(), d.most)
	d.mu.Unlock()
	stop()
	until(t, "strangers' channels stay at the computer", func() bool { return d.channels() == 20 })
	if n := rl.phoneCount.Load(); n != 20 {
		t.Fatalf("%d devices here", n)
	}
}

// The devices' own places are as many as before; a device refused by the computer is a stranger again.
func TestDevicesPlaces(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rl, d, ws := newDoor(t, ctx, 0)
	var all []*websocket.Conn
	keys := [][]byte{}
	for range maxPhonesPerMac + 1 {
		k := deviceKey()
		keys = append(keys, k)
		d.mu.Lock()
		d.ours[string(k)] = true
		d.mu.Unlock()
	}
	for _, k := range keys[:maxPhonesPerMac] {
		c, err := d.enters(ctx, ws, "203.0.113.5", k)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, c)
	}
	for _, k := range [][]byte{keys[0], keys[maxPhonesPerMac]} { // one known, one not
		if _, err := d.enters(ctx, ws, "203.0.113.5", k); websocket.CloseStatus(err) != codeTooMany {
			t.Fatal(err)
		}
	}
	all[0].Close(websocket.StatusNormalClosure, "")
	until(t, "its place isn't free", func() bool { return rl.phoneCount.Load() == maxPhonesPerMac-1 })
	c, err := d.enters(ctx, ws, "203.0.113.5", keys[maxPhonesPerMac])
	if err != nil {
		t.Fatal(err)
	}
	c.CloseNow()
	until(t, "its place isn't free", func() bool { return rl.phoneCount.Load() == maxPhonesPerMac-1 })

	mark := deviceMark(keys[1])
	if !rl.isDevice(d.id, mark) {
		t.Fatal("a welcomed key isn't known")
	}
	d.mu.Lock()
	delete(d.ours, string(keys[1]))
	d.mu.Unlock()
	if _, err := d.enters(ctx, ws, "203.0.113.5", keys[1]); err == nil {
		t.Fatal("let in")
	}
	until(t, "a refused key stays known", func() bool { return !rl.isDevice(d.id, mark) })
	if g := rl.guests[d.id]; len(g.devices) > maxKnown || slices.Contains(g.devices, 0) {
		t.Fatal(g.devices)
	}
}

func TestStrangersMuch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, d, ws := newDoor(t, ctx, 0)
	d.mute.Store(true)
	c, _ := d.from(ctx, ws, "198.51.100.7")
	c.Write(ctx, websocket.MessageBinary, make([]byte, strangerSays+1))
	if _, _, err := c.Read(ctx); websocket.CloseStatus(err) != websocket.StatusMessageTooBig {
		t.Fatal(err)
	}
	c, _ = d.from(ctx, ws, "198.51.100.7")
	for range strangerMsgs + 1 {
		c.Write(ctx, websocket.MessageBinary, []byte("{}"))
	}
	if _, _, err := c.Read(ctx); websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
		t.Fatal(err)
	}
}
