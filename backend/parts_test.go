package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// joined is the next message, put together of its parts, and how many frames it took.
func (r *frameRig) joined() (msg []byte, frames int) {
	r.t.Helper()
	for {
		_, f, err := r.conn.Read(r.ctx)
		if err != nil {
			r.t.Fatal("the connection ended: ", err)
		}
		plain, err := r.theirs.open(f[5:])
		if err != nil {
			r.t.Fatal(err)
		}
		if frames++; plain[0] != flagPart && plain[0] != flagLast {
			msg = plain
		} else if msg = append(msg, plain[1:]...); plain[0] == flagPart {
			continue
		}
		out, err := unpackMessage(msg)
		if err != nil {
			r.t.Fatal(err)
		}
		return out, frames
	}
}

func TestPartsToDevice(t *testing.T) {
	r := newFrameRig(t, true)
	r.pc.parts = true
	b := make([]byte, 300<<10)
	rand.Read(b)
	long := mustJSON(map[string]string{"t": "long", "x": base64.StdEncoding.EncodeToString(b)})
	go func() {
		r.m.send(1, r.pc, "other", long)
		r.m.send(1, r.pc, "other", []byte(`{"t":"short"}`))
	}()
	got, n := r.joined()
	if !bytes.Equal(got, long) || n < 300/32 {
		t.Fatalf("%d bytes in %d frames", len(got), n)
	}
	if got, n = r.joined(); string(got) != `{"t":"short"}` || n != 1 {
		t.Fatalf("%s in %d frames", got, n)
	}
}

func TestPartsFromDevice(t *testing.T) {
	r := newFrameRig(t, true)
	r.pc.parts = true
	b := make([]byte, 100<<10)
	rand.Read(b)
	ask := func(id int, x string) []byte {
		return append([]byte{0}, mustJSON(map[string]any{"id": id, "method": "GET", "path": "/api/nothing-there", "body": map[string]string{"x": x}})...)
	}
	give := func(plain []byte) { r.m.handle(1, frameData, r.theirs.seal(plain)) }
	parts := inParts(ask(1, base64.StdEncoding.EncodeToString(b)))
	acks, answers := 0, []float64{}
	hear := func() {
		plain, _ := r.joined()
		var m map[string]any
		json.Unmarshal(plain, &m)
		if m["t"] == "got" {
			acks++
		} else if id, ok := m["id"].(float64); ok {
			answers = append(answers, id)
		}
	}
	for i, p := range parts {
		if i == 2 { // a short one between them is answered before the long one has come
			give(ask(2, ""))
			for len(answers) == 0 {
				hear()
			}
		}
		give(p)
	}
	for len(answers) < 2 || acks < len(parts) {
		hear()
	}
	if len(parts) < 4 || answers[0] != 2 || answers[1] != 1 || r.pc.coming != nil {
		t.Fatal(len(parts), answers)
	}
}

// Without the agreement flags 2 and 3 mean nothing, and nobody fills the memory with parts.
func TestPartsRefused(t *testing.T) {
	pc := &phoneChannel{}
	if msg, got, err := pc.whole([]byte{flagPart, 1}); len(msg) != 2 || got || err != nil {
		t.Fatal(msg, got, err)
	}
	pc.parts, pc.coming = true, make([]byte, partsWhole)
	if _, _, err := pc.whole([]byte{flagPart, 1}); err != errPart {
		t.Fatal(err)
	}
}

func TestSlept(t *testing.T) {
	at := time.Now()
	if slept(at, at.Add(4*time.Second), directEvery) || !slept(at, at.Add(time.Minute), directEvery) {
		t.Fatal("a minute that nobody lived through is a sleep, a second's delay isn't")
	}
}

// Another network: a server that waits for its next try doesn't wait any more, and a connection that says nothing is given up soon.
func TestStirred(t *testing.T) {
	began := time.Now()
	time.AfterFunc(50*time.Millisecond, stir)
	waitForRelay(20 * time.Second)
	if time.Since(began) > 5*time.Second {
		t.Fatal("it went on waiting")
	}

	was := pingHurried
	pingHurried = 100 * time.Millisecond
	defer func() { pingHurried = was }()
	mute := make(chan struct{})
	defer close(mute)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if c, err := websocket.Accept(w, q, nil); err == nil {
			defer c.CloseNow()
			<-mute // it reads nothing, so it answers no ping
		}
	}))
	defer srv.CloseClientConnections()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	go keepAlive(context.Background(), conn)
	time.Sleep(50 * time.Millisecond)
	began = time.Now()
	stir()
	if _, _, err := conn.Read(context.Background()); err == nil || time.Since(began) > 5*time.Second {
		t.Fatal(err, time.Since(began))
	}
}
