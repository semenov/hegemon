package main

import (
	"bytes"
	"encoding/base64"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// soon fails if f takes longer than most.
func soon(t *testing.T, what string, most time.Duration, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(most):
		t.Fatalf("%s: not done in %s", what, most)
	}
}

// setFor sets a variable for the test.
func setFor[T any](t *testing.T, v *T, to T) {
	was := *v
	*v = to
	t.Cleanup(func() { *v = was })
}

// logged is what the log says during the test.
func logged(t *testing.T) func() string {
	var mu sync.Mutex
	var b bytes.Buffer
	log.SetOutput(writerFunc(func(p []byte) (int, error) { mu.Lock(); defer mu.Unlock(); return b.Write(p) }))
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return func() string { mu.Lock(); defer mu.Unlock(); return b.String() }
}

// A Claude that reads nothing, and a message larger than the pipe: the chat isn't held, the message fails when its time is over, and
// the next Claude gets it, with what was to go with it.
func TestClaudeReadsNothing(t *testing.T) {
	r := newAutoRig(t)
	setFor(t, &writeMost, 1500*time.Millisecond)
	bin, _ := os.ReadFile(claudeBin())
	os.WriteFile(claudeBin(), []byte("#!/bin/sh\nexec sleep 60\n"), 0o755)
	r.c.mu.Lock()
	r.c.meta.Handoff = "what was said before"
	r.c.mu.Unlock()
	picture := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("picture"), 100_000))
	soon(t, "sending", time.Second, func() {
		if got := r.call("POST", "messages", map[string]any{"text": "look", "client_id": "a", "images": []map[string]any{{"data": picture, "media_type": "image/jpeg", "thumb": "dGh1bWI="}}}); got != 200 {
			t.Error(got)
		}
	})
	soon(t, "one more, and the list", time.Second, func() { r.sayTo(r.c, "and this", "b"); summaries() })
	waitFor(t, "it's given up", func() bool { return users(r.c) == "look:failed|and this:failed" && !r.busy() })
	if n := r.last("notice"); !strings.Contains(n.Text, "didn't answer") {
		t.Errorf("%+v", n)
	}
	r.c.mu.Lock()
	handoff := r.c.meta.Handoff
	r.c.mu.Unlock()
	if handoff == "" {
		t.Error("the conversation before is lost")
	}
	os.WriteFile(claudeBin(), bin, 0o755)
	writeMost = time.Minute // this one reads, but a busy computer takes its time over the picture
	if got := r.call("POST", "messages", map[string]any{"text": "look", "client_id": "a"}); got != 200 {
		t.Fatal(got)
	}
	r.got(picture)
	r.got("what was said before")
}

// What's written goes in the order it was given, also past a reader that's slow.
func TestInputOrder(t *testing.T) {
	setFor(t, &writeGrace, time.Millisecond)
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	var in agentInput
	var want strings.Builder
	for i := range 50 {
		line := strings.Repeat(string(rune('a'+i%26)), 9000) + "\n"
		want.WriteString(line)
		if err := in.put(pw, []byte(line), nil); err != nil {
			t.Fatal(err)
		}
	}
	in.close(pw)
	if err := in.put(pw, []byte("late"), nil); err == nil {
		t.Error("written after the end")
	}
	var got bytes.Buffer
	got.ReadFrom(pr)
	if got.String() != want.String() {
		t.Error("another order, or something is missing: ", got.Len(), want.Len())
	}
}

// One chat's lock is held for good: the list, the version, the update's questions and the queue of the others go on without it; the log says
// once where all stand, with nothing of what's in the chats; and the server's stop saves the others in time.
func TestOneChatHangs(t *testing.T) {
	r := newAutoRig(t)
	setFor(t, &heldMost, 200*time.Millisecond)
	setFor(t, &saveWait, 500*time.Millisecond)
	said := logged(t)
	other := addChat("bbbbbbbb-2222-4333-8444-555555555555", "two")
	r.sayTo(r.c, "a word nobody else may read", "a")
	r.sayTo(other, "hello", "b")
	rows := len(summaries())
	r.c.mu.Lock()
	free := sync.OnceFunc(r.c.mu.Unlock)
	defer free()
	for _, x := range []struct {
		what string
		f    func()
	}{
		{"the list", func() {
			if got := len(summaries()); got != rows {
				t.Errorf("%d rows of %d", got, rows)
			}
		}},
		{"all of the list", func() { listNow() }},
		{"the version", func() { versionNow(nil) }},
		{"what's at work", func() { atWork(); losing(); lullNow() }},
		{"the computer kept awake", func() { keepAwake() }},
	} {
		soon(t, x.what, 2*time.Second, x.f)
	}
	waitFor(t, "the log", func() bool {
		return strings.Contains(said(), "where all goroutines stand") && strings.Contains(said(), "TestOneChatHangs")
	})
	other.mu.Lock()
	other.put(&Item{ID: "n-last", Kind: "notice", Text: "the last word"})
	other.mu.Unlock()
	soon(t, "the last save", 2*time.Second, func() { saveAll() })
	t.Cleanup(func() {
		other.mu.Lock()
		other.down = false
		other.mu.Unlock()
	})
	data, _ := os.ReadFile(filepath.Join(chatsDir(), other.meta.ID+".json"))
	if !strings.Contains(string(data), "the last word") {
		t.Error("the other chat isn't saved")
	}
	free()
	waitFor(t, "it's free", func() bool { return strings.Contains(said(), "its lock is free again") })
	if s := said(); strings.Count(s, "where all goroutines stand") != 1 || !strings.Contains(s, "chat aaaaaaaa hangs, going without it") || strings.Contains(s, "nobody else may read") {
		t.Error(s)
	}
}

// Steps of a queue that's held don't pile up: one is under way, one waits, and that one sees all that has changed.
func TestStepsDontPileUp(t *testing.T) {
	r := newAutoRig(t)
	r.c.autoMu.Lock()
	for range 50 {
		r.c.stepSoon()
	}
	time.Sleep(50 * time.Millisecond)
	n := strings.Count(whereAllStand(), ").autoStep")
	r.c.autoMu.Unlock()
	if n != 1 {
		t.Error(n, " wait")
	}
	r.add("A")
	r.want("A|A|true")
	var busy atomic.Bool
	hold, runs := make(chan struct{}), atomic.Int32{}
	for range 5 {
		besides(&busy, func() { runs.Add(1); <-hold })
	}
	close(hold)
	waitFor(t, "over", func() bool { return !busy.Load() })
	if runs.Load() != 1 {
		t.Error(runs.Load())
	}
}
