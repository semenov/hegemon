package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// limit changes the limits of this relay.
func (r *memory) limit(change func(*memoryLimits)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	change(&r.most)
}

func ends(t *testing.T, what string, c *websocket.Conn) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		if _, _, err := c.Read(ctx); err != nil {
			if ctx.Err() != nil {
				t.Fatal("still here: ", what)
			}
			return
		}
	}
}

// begun sends a message of this many bytes and doesn't end it.
func begun(ctx context.Context, c *websocket.Conn, n int) error {
	w, err := c.Writer(ctx, websocket.MessageBinary)
	if err == nil {
		_, err = w.Write(make([]byte, n))
	}
	return err
}

// Before it has signed, a computer has a few KB.
func TestUnsignedSaysLittle(t *testing.T) {
	ctx := t.Context()
	srv, ws := newTestRelay(t)
	c, _, err := websocket.Dial(ctx, ws+"/v1/mac?id="+strings.Repeat("a", 32), nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Read(ctx) // the challenge
	begun(ctx, c, 100<<10)
	ends(t, "an unsigned one with 100 KB", c)
	until(t, "its memory is still counted", func() bool { return relayOf(srv).memory.size() == 0 })
}

// Messages that never end, from computers with keys of their own: they push out one another, not somebody else's, and
// the count never passes the limit.
func TestUnfinishedMessages(t *testing.T) {
	ctx := t.Context()
	srv, ws := newTestRelay(t)
	mem := relayOf(srv).memory
	mem.limit(func(l *memoryLimits) { l.forAll, l.forNet = 12<<20, 8<<20 })
	mine := connect(t, ws, newKey()) // from 127.0.0.1
	for i := range 20 {
		key := newKey()
		m := signInFrom(t, ctx, ws, key, fmt.Sprintf("198.51.%d.7", i%4))
		go begun(ctx, m.conn, maxFrame-1000)
		time.Sleep(20 * time.Millisecond)
		if n := mem.size(); n > 12<<20 {
			t.Fatalf("%d bytes are held", n)
		}
	}
	// And a long message of ours gets through, though no network holds as much as it takes.
	time.Sleep(time.Second) // theirs have been held for longer than ours will be, on a slow machine too
	p, _, err := websocket.Dial(ctx, ws+"/v1/phone?id="+mine.id, nil)
	if err != nil {
		t.Fatal(err)
	}
	p.SetReadLimit(maxFrame)
	p.Write(ctx, websocket.MessageBinary, []byte("hello"))
	_, f, err := mine.conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mine.conn.Read(ctx) // the hello
	mine.conn.Write(ctx, websocket.MessageBinary, frame(binary.BigEndian.Uint32(f), frameData, make([]byte, 3<<20)))
	if _, data, err := p.Read(ctx); err != nil || len(data) != 3<<20 {
		t.Fatalf("%d bytes, %v", len(data), err)
	}
	if err := mine.conn.Ping(readingToo(ctx, mine.conn)); err != nil {
		t.Fatal("ours is gone: ", err)
	}
}

func readingToo(ctx context.Context, c *websocket.Conn) context.Context { c.CloseRead(ctx); return ctx }

// One that has begun a message has a time to end it; one that says nothing has not.
func TestMessageInTime(t *testing.T) {
	ctx := t.Context()
	srv, ws := newTestRelay(t)
	relayOf(srv).memory.limit(func(l *memoryLimits) { l.message = 300 * time.Millisecond })
	quiet, slow := connect(t, ws, newKey()), connect(t, ws, newKey())
	begun(ctx, slow.conn, 100<<10)
	ends(t, "a message that has stopped", slow.conn)
	if err := quiet.conn.Ping(readingToo(ctx, quiet.conn)); err != nil {
		t.Fatal(err)
	}
}

// The same from devices of one's own, welcomed ones, which may send long messages.
func TestUnfinishedFromDevices(t *testing.T) {
	ctx := t.Context()
	rl, d, ws := newDoor(t, ctx, 0)
	mem := rl.memory
	mem.limit(func(l *memoryLimits) { l.forNet = 8 << 20 })
	for range 12 {
		key := deviceKey()
		d.mu.Lock()
		d.ours[string(key)] = true
		d.mu.Unlock()
		c, err := d.enters(ctx, ws, "198.51.100.7", key)
		if err != nil {
			t.Fatal(err)
		}
		go begun(ctx, c, maxFrame-1000)
		time.Sleep(20 * time.Millisecond)
		if n := mem.size(); n > 9<<20 {
			t.Fatalf("%d bytes are held", n)
		}
	}
	// Somebody on another network still gets in, and through with a long message.
	key := deviceKey()
	d.mu.Lock()
	d.ours[string(key)] = true
	d.mu.Unlock()
	if _, err := d.enters(ctx, ws, "203.0.113.5", key); err != nil {
		t.Fatal(err)
	}
}

// One long frame for each of many devices that read nothing.
func TestOneFrameEach(t *testing.T) {
	ctx := t.Context()
	srv, ws := newTestRelay(t)
	mem := relayOf(srv).memory
	mem.limit(func(l *memoryLimits) { l.forNet = 16 << 20 })
	big := make([]byte, maxFrame)
	for range 3 {
		m := connect(t, ws, newKey())
		for range 8 {
			p, _, err := websocket.Dial(ctx, ws+"/v1/phone?id="+m.id, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer p.CloseNow()
			p.Write(ctx, websocket.MessageBinary, []byte("hello"))
			var ch uint32
			for {
				_, f, err := m.conn.Read(ctx)
				if err != nil {
					return // the computer itself was the one with the most: as good
				}
				if ch = binary.BigEndian.Uint32(f); f[4] == frameData {
					break
				}
			}
			m.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameData, big))
			if n := mem.size(); n > 16<<20 {
				t.Fatalf("%d bytes are held", n)
			}
		}
	}
}

// A small request whose body doesn't come is ended, and counted meanwhile, also one that nobody asks for a body.
func TestBodyInTime(t *testing.T) {
	srv, _ := newTestRelay(t)
	rl := relayOf(srv)
	rl.memory.limit(func(l *memoryLimits) { l.body = 500 * time.Millisecond })
	for _, path := range []string{"/v1/push", "/v1/computer/account", "/v1/computer/name", "/v1/signin/look", "/nowhere"} {
		c, err := net.Dial("tcp", srv.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		fmt.Fprintf(c, "POST %s HTTP/1.1\r\nHost: x\r\nContent-Length: 1000\r\n\r\n{", path)
		if path != "/nowhere" { // that one's handler is over at once
			until(t, path+" isn't counted", func() bool { return rl.memory.size() > 0 })
		}
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, err := io.Copy(io.Discard, c); err != nil {
			t.Fatalf("%s: still open: %v", path, err)
		}
		until(t, path+" is still counted", func() bool { return rl.memory.size() == 0 })
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if len(rl.open) != 0 {
		t.Fatal(rl.open)
	}
}

// The time is for the body only: the answer may take longer, and so may the next request on the same connection.
func TestLongAnswer(t *testing.T) {
	rl := &relay{open: map[string]int{}, memory: newMemory()}
	rl.memory.limit(func(l *memoryLimits) { l.body = 200 * time.Millisecond })
	srv := httptest.NewServer(rl.countIn(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.ReadAll(r.Body)
		select {
		case <-r.Context().Done():
			w.WriteHeader(500)
		case <-time.After(600 * time.Millisecond):
		}
	})))
	defer srv.Close()
	c, _ := net.Dial("tcp", srv.Listener.Addr().String())
	defer c.Close()
	from := bufio.NewReader(c)
	for range 2 {
		fmt.Fprint(c, "POST / HTTP/1.1\r\nHost: x\r\nContent-Length: 2\r\n\r\n{}")
		resp, err := http.ReadResponse(from, nil)
		if err != nil || resp.StatusCode != 200 {
			t.Fatal(resp, err)
		}
		time.Sleep(300 * time.Millisecond)
	}
}
