package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// A phone that takes nothing (no network, the connection not yet known to be dead) holds up neither the Mac nor its other
// phones; too far behind, it's disconnected, and the Mac hears of it.
func TestSlowPhone(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	srv, ws := newTestRelay(t)
	key := newKey()
	m, _ := signIn(t, ctx, ws, key, key)
	channel := func() (*websocket.Conn, uint32) {
		p, _, err := websocket.Dial(ctx, ws+"/v1/phone?id="+m.id, nil)
		if err != nil {
			t.Fatal(err)
		}
		p.Write(ctx, websocket.MessageBinary, []byte("hello"))
		_, f, err := m.conn.Read(ctx)
		if err != nil || f[4] != frameOpen {
			t.Fatal(f, err)
		}
		m.conn.Read(ctx) // the hello
		return p, binary.BigEndian.Uint32(f)
	}
	_, slowCh := channel()
	fast, fastCh := channel()
	big := make([]byte, 1<<20)
	rand.Read(big)
	idle := relayOf(srv).memory.size()
	for i := range 40 {
		if err := m.conn.Write(ctx, websocket.MessageBinary, frame(slowCh, frameData, big)); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		m.conn.Write(ctx, websocket.MessageBinary, frame(fastCh, frameData, []byte{byte(i)}))
		rctx, stop := context.WithTimeout(ctx, 3*time.Second)
		_, data, err := fast.Read(rctx)
		stop()
		if err != nil || !bytes.Equal(data, []byte{byte(i)}) {
			t.Fatalf("after %d MB for the slow one, the other waits: %v %v", i+1, data, err)
		}
		if d := time.Since(start); d > time.Second {
			t.Fatalf("after %d MB for the slow one, the other got its frame in %s", i+1, d)
		}
	}
	if _, f, err := m.conn.Read(ctx); err != nil || binary.BigEndian.Uint32(f) != slowCh || f[4] != frameClose {
		t.Fatalf("the slow one stays: %v %v", f, err)
	}
	for end := time.Now().Add(3 * time.Second); relayOf(srv).memory.size() > idle; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%d bytes are still kept for it", relayOf(srv).memory.size()-idle)
		}
	}
}

// What the Mac says before it closes arrives, all of it and in its order, however slowly it's read.
func TestLastWords(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, ws := newTestRelay(t)
	key := newKey()
	m, _ := signIn(t, ctx, ws, key, key)
	p, _, err := websocket.Dial(ctx, ws+"/v1/phone?id="+m.id, nil)
	if err != nil {
		t.Fatal(err)
	}
	p.SetReadLimit(maxFrame)
	p.Write(ctx, websocket.MessageBinary, []byte("hello"))
	_, f, _ := m.conn.Read(ctx)
	m.conn.Read(ctx) // the hello
	ch := binary.BigEndian.Uint32(f)
	big := make([]byte, 1<<20)
	for i := range 12 {
		big[0] = byte(i)
		m.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameData, big))
	}
	m.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameData, []byte("not paired")))
	m.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameClose, nil))
	time.Sleep(200 * time.Millisecond)
	for i := range 12 {
		if _, data, err := p.Read(ctx); err != nil || len(data) != len(big) || data[0] != byte(i) {
			t.Fatalf("frame %d: %d bytes, %v", i, len(data), err)
		}
	}
	if _, data, err := p.Read(ctx); string(data) != "not paired" {
		t.Fatalf("%q %v", data, err)
	}
	if _, _, err := p.Read(ctx); websocket.CloseStatus(err) != websocket.StatusNormalClosure {
		t.Fatal(err)
	}
}

// With all the queues together past the limit, only those far behind go.
func TestAllBehind(t *testing.T) {
	was := roomForAll
	roomForAll = 6 << 20
	defer func() { roomForAll = was }()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, ws := newTestRelay(t)
	key := newKey()
	m, _ := signIn(t, ctx, ws, key, key)
	var chans []uint32
	var phones []*websocket.Conn
	for range 2 {
		p, _, err := websocket.Dial(ctx, ws+"/v1/phone?id="+m.id, nil)
		if err != nil {
			t.Fatal(err)
		}
		p.Write(ctx, websocket.MessageBinary, []byte("hello"))
		_, f, _ := m.conn.Read(ctx)
		m.conn.Read(ctx) // the hello
		phones, chans = append(phones, p), append(chans, binary.BigEndian.Uint32(f))
	}
	big := make([]byte, 1<<20)
	for range 30 {
		m.conn.Write(ctx, websocket.MessageBinary, frame(chans[0], frameData, big))
	}
	m.conn.Write(ctx, websocket.MessageBinary, frame(chans[1], frameData, []byte("a"))) // nothing read here either, but it's little
	m.conn.Write(ctx, websocket.MessageBinary, frame(chans[1], frameData, []byte("b")))
	if _, f, err := m.conn.Read(ctx); err != nil || binary.BigEndian.Uint32(f) != chans[0] || f[4] != frameClose {
		t.Fatalf("%v %v", f, err)
	}
	for _, want := range []string{"a", "b"} {
		if _, data, err := phones[1].Read(ctx); string(data) != want {
			t.Fatalf("%q %v", data, err)
		}
	}
}
