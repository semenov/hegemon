package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// frameRig is a relay that takes no longer frames than the real one, and a device on the computer's connection.
type frameRig struct {
	*muxRig
	pc     *phoneChannel
	theirs secureChannel
}

func newFrameRig(t *testing.T, packs bool) *frameRig {
	r := &frameRig{muxRig: newMuxRig(t)}
	r.conn.SetReadLimit(4<<20 + 5)
	static, _ := newEphemeral()
	eph, _ := newEphemeral()
	phone, _ := newEphemeral()
	sc, err := deriveChannel(static, eph, phone.PublicKey().Bytes(), phone.PublicKey().Bytes())
	if err != nil {
		t.Fatal(err)
	}
	r.theirs = *sc
	r.theirs.send, r.theirs.recv = sc.recv, sc.send
	if _, err := addDevice("phone", "iphone", phone.PublicKey().Bytes()); err != nil {
		t.Fatal(err)
	}
	r.m.handle(1, frameOpen, nil)
	r.pc = r.m.chans[1]
	r.pc.sc, r.pc.phoneKey, r.pc.deflate = sc, phone.PublicKey().Bytes(), packs
	return r
}

func (r *frameRig) ask(method, path string, body any) {
	go r.m.serveRequest(1, r.pc, mustJSON(rpcRequest{ID: 7, Method: method, Path: path, Body: mustJSON(body)}))
}

// next is the next message as the device reads it.
func (r *frameRig) next(into any) {
	r.t.Helper()
	_, f, err := r.conn.Read(r.ctx)
	if err != nil {
		r.t.Fatal("the connection ended: ", err)
	}
	plain, err := r.theirs.open(f[5:])
	if err == nil && r.pc.deflate {
		plain, err = unpackMessage(plain)
	}
	if err != nil {
		r.t.Fatal(err)
	}
	if err := json.Unmarshal(plain, into); err != nil {
		r.t.Fatal(err)
	}
}

func withPictures(from, n, bytes int) (items []*Item) {
	for i := range n {
		it := &Item{ID: fmt.Sprintf("m%d", from+i), Kind: "user", Text: "look"}
		for range 4 {
			b := make([]byte, bytes)
			rand.Read(b)
			it.Images = append(it.Images, base64.StdEncoding.EncodeToString(b))
		}
		items = append(items, it)
	}
	return items
}

func frameChat(id string, items []*Item) *Chat {
	c := newChat(ChatMeta{ID: id, Project: "p"})
	for _, it := range items {
		c.index[it.ID] = len(c.items)
		c.items = append(c.items, it)
	}
	chatsMu.Lock()
	chats[id] = c
	chatsMu.Unlock()
	return c
}

type itemsIn struct {
	T       string `json:"t"`
	Items   []Item `json:"items"`
	Earlier int    `json:"earlier"`
}

// A chat with many pictures is opened and read back to its beginning, each part in a frame the relay takes.
func TestBigChatFitsFrame(t *testing.T) {
	for _, x := range []struct {
		name  string
		packs bool
		items func() []*Item
	}{
		{"pictures", true, func() []*Item { return withPictures(0, 100, 15<<10) }},
		{"pictures, not packed", false, func() []*Item { return withPictures(0, 100, 15<<10) }},
		{"few, but big", true, func() []*Item { return withPictures(0, 10, 200<<10) }},
		{"text, not packed", false, func() (items []*Item) {
			for i := range 100 {
				items = append(items, &Item{ID: fmt.Sprintf("m%d", i), Kind: "text", Text: strings.Repeat("words ", 9000)})
			}
			return items
		}},
	} {
		t.Run(x.name, func(t *testing.T) {
			r := newFrameRig(t, x.packs)
			items := x.items()
			frameChat("big", items)
			r.ask("SUB", "/chats/big", map[string]any{})
			var ok rpcResponse
			r.next(&ok)
			var got itemsIn
			r.next(&got)
			have := got.Items
			for got.Earlier > 0 {
				if len(got.Items) == 0 {
					t.Fatal("no way further back")
				}
				if got.Earlier != len(items)-len(have) {
					t.Fatalf("%d shown, %d earlier of %d", len(have), got.Earlier, len(items))
				}
				r.ask("GET", "/api/chats/big/earlier?before="+have[0].ID, nil)
				var resp rpcResponse
				r.next(&resp)
				got = itemsIn{}
				json.Unmarshal(resp.Body, &got)
				have = append(got.Items, have...)
			}
			if len(have) != len(items) || have[0].ID != "m0" {
				t.Fatal(len(have), "of", len(items))
			}
		})
	}
}

// What was missed is more than a frame: the chat comes whole instead, cut to fit, and goes on after it.
func TestBigCatchUp(t *testing.T) {
	r := newFrameRig(t, true)
	c := frameChat("big", nil)
	c.mu.Lock()
	c.put(&Item{ID: "first", Kind: "user", Text: "hi"})
	after := c.seq
	for _, it := range withPictures(0, 100, 15<<10) {
		c.put(it)
	}
	c.mu.Unlock()
	r.ask("SUB", "/chats/big", map[string]any{"after": after})
	var ok rpcResponse
	r.next(&ok)
	var got itemsIn
	r.next(&got)
	if got.T != "snap" || len(got.Items) == 0 || got.Items[len(got.Items)-1].ID != "m99" {
		t.Fatal(got.T, len(got.Items))
	}
	c.mu.Lock()
	c.put(&Item{ID: "last", Kind: "user", Text: "bye"})
	c.mu.Unlock()
	var evs struct{ Events []Event }
	r.next(&evs)
	if len(evs.Events) != 1 || evs.Events[0].Item.ID != "last" {
		t.Fatal(evs)
	}
}

// A message over the relay's limit isn't sent, and what comes after it still opens.
func TestTooBigIsNotSent(t *testing.T) {
	r := newFrameRig(t, false)
	if err := r.m.write(1, frameData, make([]byte, frameMost+1)); err != errBigFrame {
		t.Fatal(err)
	}
	if err := r.m.send(1, r.pc, "other", make([]byte, frameMost-sealAdds+1)); err != errBigFrame {
		t.Fatal(err)
	}
	// One message alone is over it: the app is told, and doesn't wait.
	frameChat("huge", append(withPictures(0, 1, 1<<20), &Item{ID: "end", Kind: "user"}))
	r.ask("GET", "/api/chats/huge/earlier?before=end", nil)
	var resp rpcResponse
	r.next(&resp)
	if resp.ID != 7 || resp.Status != 413 {
		t.Fatal(resp.ID, resp.Status, string(resp.Body))
	}
	full := mustJSON(strings.Repeat("x", frameMost-sealAdds-2)) // the longest there may be
	go r.m.send(1, r.pc, "other", full)
	var s string
	if r.next(&s); len(s) != len(full)-2 {
		t.Fatal(len(s))
	}
}

// The inbox's history by pages, while new ones push out the oldest: it ends, and doesn't begin again.
func TestInboxHistoryEnds(t *testing.T) {
	emptyState(t)
	inbox.mu.Lock()
	was := inbox.History
	inbox.History = nil
	for i := range inboxAtOnce + 5 {
		inbox.History = append(inbox.History, Entry{ID: fmt.Sprintf("e%d", i), Closed: time.Now().Unix() - int64(i)})
	}
	inbox.mu.Unlock()
	t.Cleanup(func() { inbox.mu.Lock(); inbox.History = was; inbox.mu.Unlock() })
	page := func(before string) (int, bool) {
		p := inboxPage(before).(map[string]any)
		return len(p["rows"].([]Entry)), p["more"].(bool)
	}
	for _, x := range []struct {
		before string
		rows   int
		more   bool
	}{{"", inboxAtOnce, true}, {fmt.Sprintf("e%d", inboxAtOnce-1), 5, false}, {"gone", 0, false}} {
		if n, more := page(x.before); n != x.rows || more != x.more {
			t.Errorf("before %q: %d rows, more %v", x.before, n, more)
		}
	}
}
