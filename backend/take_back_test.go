package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// answersCancel says for Claude what became of the message, once it's asked.
func answersCancel(t *testing.T, r *autoRig, item string, cancelled bool) {
	t.Helper()
	waitFor(t, "the request", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return r.c.loose[item] != nil && r.c.loose[item].asked != ""
	})
	r.c.mu.Lock()
	l, p := r.c.loose[item], r.c.proc
	r.c.mu.Unlock()
	r.c.handleLine(p, fmt.Appendf(nil, `{"type":"control_response","response":{"subtype":"success","request_id":%q,"response":{"cancelled":%v}}}`, l.asked, cancelled))
}

func TestTakeBack(t *testing.T) {
	r := newAutoRig(t)
	back := func(item string) chan int {
		got := make(chan int, 1)
		go func() { got <- r.call("POST", "takeback", map[string]any{"item": item}) }()
		return got
	}
	say := func(text, id string, more map[string]any) {
		body := map[string]any{"text": text, "client_id": id}
		for k, v := range more {
			body[k] = v
		}
		if got := r.call("POST", "messages", body); got != 200 {
			t.Fatal(got)
		}
	}
	say("first", "a", nil)
	if lastOf(r.c, "user").Takeable {
		t.Error("the one the answer begins with can be taken back")
	}
	say("second", "b", map[string]any{"secrets": []string{"s3cret-value"}})
	say("third", "c", nil)
	if it := lastOf(r.c, "user"); !it.Takeable || !it.wire("").Takeable {
		t.Fatalf("%+v", it)
	}

	got := back("u-b")
	answersCancel(t, r, "u-b", true)
	if s := <-got; s != 200 || users(r.c) != "first:queued|third:queued" || len(allSecrets()) != 0 {
		t.Fatal(s, users(r.c), allSecrets())
	}
	if s := <-back("u-b"); s != 200 { // the answer was lost, and it's asked again
		t.Fatal(s)
	}

	// It's been read: nothing changes, and it isn't offered any more.
	got = back("u-c")
	answersCancel(t, r, "u-c", false)
	if s := <-got; s != 409 || users(r.c) != "first:queued|third:queued" || lastOf(r.c, "user").Takeable {
		t.Fatal(s, users(r.c))
	}

	// By its name, though the words are the same as another's; then it's too late.
	say("same", "d", nil)
	say("same", "e", nil)
	r.c.mu.Lock()
	name, p := r.c.loose["u-e"].uuid, r.c.proc
	r.c.mu.Unlock()
	r.c.handleLine(p, fmt.Appendf(nil, `{"type":"user","isReplay":true,"uuid":%q,"message":{"role":"user","content":[{"type":"text","text":"same"}]}}`, name))
	if users(r.c) != "first:sent|third:sent|same:sent|same:sent" {
		t.Fatal(users(r.c))
	}
	if s := <-back("u-e"); s != 409 {
		t.Fatal(s)
	}

	// The answer comes when nobody waits for it: the words stay.
	was := takeBackWait
	takeBackWait = 30 * time.Millisecond
	defer func() { takeBackWait = was }()
	say("late", "f", nil)
	if s := <-back("u-f"); s != 504 {
		t.Fatal(s)
	}
	answersCancel(t, r, "u-f", true)
	if !strings.HasSuffix(users(r.c), "|late:failed") {
		t.Fatal(users(r.c))
	}
}

// Held while the conversation is compacted: with any agent, and it never gets there.
func TestTakeBackHeld(t *testing.T) {
	r := newAutoRig(t)
	r.c.mu.Lock()
	r.c.meta.Engine = engineCodex
	r.c.compacting = &compaction{}
	r.c.mu.Unlock()
	defer func() { r.c.mu.Lock(); r.c.compacting = nil; r.c.mu.Unlock() }()
	r.call("POST", "messages", map[string]any{"text": "wait", "client_id": "a"})
	it := lastOf(r.c, "user")
	if !it.Takeable {
		t.Fatalf("%+v", it)
	}
	if got := r.call("POST", "takeback", map[string]any{"item": "u-a"}); got != 200 || users(r.c) != "" || len(r.c.heldBack) != 0 {
		t.Fatal(got, users(r.c))
	}
}

func TestTakeBackOpenCode(t *testing.T) {
	r := newAutoRig(t)
	asked := make(chan string, 1)
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		asked <- q.Method + " " + q.URL.Path
		w.WriteHeader(204)
	}))
	defer web.Close()
	s := &ocServer{base: web.URL, chats: map[string]*Chat{"ses_1": r.c}}
	r.c.mu.Lock()
	r.c.meta.Engine, r.c.meta.Session = engineOpenCode, "ses_1"
	r.c.oc = ocOwn{srv: s, cmds: map[string]json.RawMessage{}, asks: map[string]string{}, shells: map[string]ocShell{}}
	r.c.startTurnIfIdle()
	r.c.setStatus("thinking", "")
	in := messageIn{takeable: true}
	l := r.c.loosen("u-a", &in)
	l.inbox = "msg_1"
	r.c.ocInbox["msg_1"] = "u-a"
	r.c.queued = []string{"u-a"}
	r.c.put(&Item{ID: "u-a", Kind: "user", Text: "x", State: "queued", Takeable: true})
	r.c.mu.Unlock()
	go func() {
		if q := <-asked; q != "DELETE /api/session/ses_1/inbox/msg_1" {
			t.Error(q)
		}
		s.dispatch([]byte(`{"type":"session.inbox.cancelled","data":{"sessionID":"ses_1","inboxID":"msg_1"}}`))
	}()
	if got := r.call("POST", "takeback", map[string]any{"item": "u-a"}); got != 200 || users(r.c) != "" {
		t.Fatal(got, users(r.c))
	}
	r.c.mu.Lock()
	r.c.oc = ocOwn{}
	r.c.mu.Unlock()
}

// A message's own file comes back with it, and no other by that way.
func TestSentFile(t *testing.T) {
	r := newAutoRig(t)
	dir := filepath.Join(filesDir(r.c.meta.ID), "u-a")
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "plan.txt"), []byte("x"), 0o600)
	it := &Item{ID: "u-a", Kind: "user", Files: []FileRef{{Name: "plan.txt", Size: 1}}}
	if got := r.c.sentFile(it, "plan.txt"); got != filepath.Join(dir, "plan.txt") {
		t.Error(got)
	}
	if got := r.c.sentFile(it, "../plan.txt"); got != "" {
		t.Error(got)
	}
}
