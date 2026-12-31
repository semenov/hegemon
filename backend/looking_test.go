package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNoPushAboutTheScreen(t *testing.T) {
	emptyState(t)
	key, _ := ecdh.X25519().GenerateKey(rand.Reader)
	pub := key.PublicKey().Bytes()
	addDevice("Phone", "android", pub)
	setPushToken(pub, "google", "address", "", "en")
	got := make(chan string, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got <- string(b)
	}))
	defer srv.Close()
	old := conf().Relay
	cfg.Relay = strings.Replace(srv.URL, "http://", "ws://", 1)
	defer func() { cfg.Relay = old }()
	comes := func(what string, want bool) {
		t.Helper()
		select {
		case b := <-got:
			if !want || !strings.Contains(b, `"kind":"google"`) {
				t.Fatalf("%s: %s", what, b)
			}
		case <-time.After(map[bool]time.Duration{true: 5 * time.Second, false: 100 * time.Millisecond}[want]):
			if want {
				t.Fatalf("%s: nothing was sent", what)
			}
		}
	}
	about := func(chat, task, entry string) pushNote {
		return pushNote{Chat: chat, Task: task, Entry: entry, Title: "a", Body: "b"}
	}
	open := func() *phoneChannel { return &phoneChannel{phoneKey: pub, subs: map[string]*subscriber{}} }

	one := open()
	notify(about("c1", "", ""))
	comes("nothing said", true)
	one.looksAt([]byte(`{"chat":"c1"}`))
	notify(about("c1", "", ""))
	comes("the chat on the screen", false)
	notify(about("c2", "", ""))
	comes("another chat", true)
	one.heard()
	one.stopSubs()
	comes("it was heard of since", false)
	notify(about("c1", "", ""))
	comes("not connected any more", true)

	two := open()
	two.looksAt([]byte(`{"task":"t1"}`))
	notify(about("c1", "t1", ""))
	comes("the task on the screen", false)
	notify(about("c1", "", ""))
	comes("its chat is under the task", true)
	two.stopSubs()
	comes("lost before it was heard of", true)

	// The old connection's end comes after the new one has begun.
	three, four := open(), open()
	three.looksAt([]byte(`{"entry":"q/c1/i1"}`))
	four.looksAt([]byte(`{"entry":"q/c1/i1"}`))
	three.stopSubs()
	time.Sleep(20 * time.Millisecond)
	notify(about("c1", "", "q/c1/i1"))
	comes("on the new connection", false)
	four.looksAt([]byte(`{}`))
	notify(about("c1", "", "q/c1/i1"))
	comes("off the screen", true)
	four.stopSubs()
	comes("what it had seen", false)
}
