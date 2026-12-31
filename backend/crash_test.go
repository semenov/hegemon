package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

// crashSaved: the server is gone with what it had saved a moment ago, and nothing noted.
func (r *autoRig) crashSaved() {
	r.c.mu.Lock()
	if r.c.saveTimer != nil {
		r.c.saveTimer.Stop()
		r.c.saveTimer = nil
	}
	r.c.writeLocked()
	r.c.down = true
	p := r.c.proc
	if p != nil {
		p.stop()
	}
	id := r.c.meta.ID
	r.c.mu.Unlock()
	if p != nil {
		<-p.done
	}
	loadAgain()
	r.c = getChat(id)
	goOnAfterRestart()
}

func (r *autoRig) turns() (n, cut int) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, it := range r.c.items {
		if it.Kind == "turn" {
			n++
			if it.Cut {
				cut++
			}
		}
	}
	return n, cut
}

// An answer cut off by a crash says so and stands still; a tap has it go on, once.
func TestCrashShown(t *testing.T) {
	r := newAutoRig(t)
	r.sayTo(r.c, "tell me", "a")
	r.lineIn(r.c, cutText)
	r.crashSaved()
	it := lastOf(r.c, "turn")
	if it.Error != serverCut || !it.Cut || !it.wire("").Cut || r.busy() || users(r.c) != "tell me:sent" {
		t.Fatalf("%+v %s", it, users(r.c))
	}
	r.crashSaved() // nothing was under way this time
	if n, cut := r.turns(); n != 1 || cut != 1 {
		t.Fatal("said twice: ", n, cut)
	}
	r.call("POST", "goon", nil)
	r.call("POST", "goon", nil)
	r.got("cut you off in the middle")
	if got := users(r.c); got != "tell me:sent|Go on.:queued" {
		t.Fatal(got)
	}
	if _, cut := r.turns(); cut != 0 {
		t.Fatal("the button stays")
	}
	r.lineIn(r.c, turnDone)
	r.crashSaved()
	if n, cut := r.turns(); n != 2 || cut != 0 {
		t.Fatal("the answer had ended: ", n, cut)
	}
	for _, s := range []string{serverCut, "Error: " + serverCut} {
		if russian(s) == s {
			t.Error("no Russian: ", s)
		}
	}
}

// Nothing was done about the message yet: it's sent again whole. Those that waited behind it say for themselves that they weren't answered.
func TestCrashEarly(t *testing.T) {
	r := newAutoRig(t)
	r.sayTo(r.c, "tell me", "a")
	r.c.mu.Lock()
	r.c.markSent(1)
	r.c.mu.Unlock()
	r.sayTo(r.c, "and this", "b")
	if got := users(r.c); got != "tell me:sent|and this:queued" {
		t.Fatal(got)
	}
	r.c.mu.Lock()
	going := r.c.answering()
	r.c.mu.Unlock()
	r.crashSaved()
	if _, cut := r.turns(); !going || cut != 1 || users(r.c) != "tell me:sent|and this:failed" {
		t.Fatal(going, cut, users(r.c))
	}
	r.call("POST", "goon", nil)
	waitFor(t, "sent again", func() bool { return strings.Count(r.sentText(), `"tell me"`) == 2 })
	if got := users(r.c); got != "and this:failed|tell me:queued" {
		t.Fatal(got)
	}
}

// After Stop, and before the agent has taken the message, there's no answer to break off.
func TestCrashNoAnswer(t *testing.T) {
	r := newAutoRig(t)
	r.sayTo(r.c, "one", "a")
	r.crashSaved()
	if n, _ := r.turns(); n != 0 || users(r.c) != "one:failed" {
		t.Fatal(n, users(r.c))
	}
	r.sayTo(r.c, "two", "b")
	r.lineIn(r.c, cutText)
	r.call("POST", "interrupt", nil)
	r.crashSaved()
	if _, cut := r.turns(); cut != 0 {
		t.Fatal("the user had stopped it")
	}
}

// The server comes back after hours, or no agent can begin: that's said too, with the way to go on.
func TestCrashLateOrRefused(t *testing.T) {
	r := newAutoRig(t)
	r.sayTo(r.c, "tell me", "a")
	r.lineIn(r.c, cutText)
	r.c.mu.Lock()
	r.c.setStatus("idle", "")
	r.c.queued = nil
	r.c.meta.Cut = &Cut{At: time.Now().Add(-2 * cutFresh).UnixMilli(), Turn: true}
	r.c.mu.Unlock()
	r.c.goOn()
	if it := lastOf(r.c, "turn"); !it.Cut || it.Error != serverCut || r.busy() {
		t.Fatalf("%+v", it)
	}
	r.c.mu.Lock()
	p := r.c.proc
	p.stop()
	r.c.mu.Unlock()
	<-p.done
	os.RemoveAll(r.c.projectDir())
	r.call("POST", "goon", nil)
	waitFor(t, "why it can't", func() bool { it := lastOf(r.c, "turn"); return it.Cut && it.Error != serverCut })
	if n, _ := r.turns(); n != 1 {
		t.Fatal(n)
	}
}
