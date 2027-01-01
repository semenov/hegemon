package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// A network that forgot its connections: what was open before never says a word again, what's new is fine.
type forgetful struct {
	net.Listener
	mu   sync.Mutex
	open []*muted
}

type muted struct {
	net.Conn
	dead chan struct{}
}

func (l *forgetful) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	m := &muted{c, make(chan struct{})}
	l.mu.Lock()
	l.open = append(l.open, m)
	l.mu.Unlock()
	return m, nil
}

func (l *forgetful) forget() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, m := range l.open {
		close(m.dead)
	}
	l.open = nil
}

func (m *muted) Write(b []byte) (int, error) {
	select {
	case <-m.dead:
		return len(b), nil // gone nowhere
	default:
		return m.Conn.Write(b)
	}
}

// The computer's network changed after something was asked of the relay: a file the phone sends next is fetched all the same, and doesn't hold
// the chat for five minutes on the connection that's left from before (docs/bad-network.md).
func TestFileAfterNetworkDied(t *testing.T) {
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "sealed") }))
	l := &forgetful{Listener: s.Listener}
	s.Listener = l
	s.Start()
	t.Cleanup(func() { go s.Close() })
	id, err := loadIdentity()
	if err != nil {
		t.Fatal(err)
	}
	blob := strings.Repeat("a", 32)
	get := func(what string) {
		t.Helper()
		done := make(chan error, 1)
		go func() {
			b, err := fetchSealed(id, s.URL+"/v1/blobs/"+blob, blob)
			if err == nil && string(b) != "sealed" {
				err = io.ErrUnexpectedEOF
			}
			done <- err
		}()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("%s: %v", what, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: still waiting", what)
		}
	}
	get("at first")
	resp, err := http.Get(s.URL + "/v1/about") // another request leaves its connection open
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	l.forget()
	get("after the network died")
}
