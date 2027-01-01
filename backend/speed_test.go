package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"
)

// TestWatch is an app that looks at the list and one chat and does nothing else, for what the server takes meanwhile (tools/speed-server.py,
// docs/speed.md): LUNOKOD_E2E_LINK, LUNOKOD_WATCH_CHAT, LUNOKOD_WATCH_FOR=<seconds>. First says how soon the list, the chat, its older part and a search come.
func TestWatch(t *testing.T) {
	link, chat := os.Getenv("LUNOKOD_E2E_LINK"), os.Getenv("LUNOKOD_WATCH_CHAT")
	if link == "" || chat == "" {
		t.Skip("not set")
	}
	u, _ := url.Parse(link)
	q := u.Query()
	macKey, _ := base64.RawURLEncoding.DecodeString(q.Get("key"))
	secret, _ := base64.RawURLEncoding.DecodeString(q.Get("secret"))
	phone, _ := ecdh.X25519().GenerateKey(rand.Reader)
	p := dialPhone(t, q.Get("relay"), q.Get("mac"), macKey, phone, secret)
	timed := func(what string, f func()) {
		at := time.Now()
		f()
		fmt.Printf("%s %.0f ms\n", what, float64(time.Since(at).Microseconds())/1000)
	}
	is := func(kind string) func(map[string]any) bool {
		return func(m map[string]any) bool { return m["t"] == kind }
	}
	var first string
	timed("list", func() { p.call(t, "SUB", "/chats", map[string]any{"changes": true}); p.next(t, is("list")) })
	timed("chat", func() {
		p.call(t, "SUB", "/chats/"+chat, map[string]any{"after": 0, "changes": true})
		first = p.next(t, is("snap"))["items"].([]any)[0].(map[string]any)["id"].(string)
	})
	timed("earlier", func() { p.call(t, "GET", "/api/chats/"+chat+"/earlier?before="+first, nil) })
	timed("search", func() {
		p.call(t, "GET", "/api/chats/"+chat+"/search?q="+url.QueryEscape("прокрутка замер"), nil)
	})
	secs, _ := strconv.Atoi(os.Getenv("LUNOKOD_WATCH_FOR"))
	var mu sync.Mutex
	n := map[any]int{}
	go func() {
		for {
			m := p.read(t)
			mu.Lock()
			n[m["t"]]++
			mu.Unlock()
		}
	}()
	time.Sleep(time.Duration(secs) * time.Second)
	mu.Lock()
	fmt.Println("messages", n)
}
