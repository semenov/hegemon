package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

const hitLimit = "You've hit your session limit · resets 3pm"

func (r *newsRig) says1(s string) {
	r.lineIn(r.c, `{"type":"assistant","message":{"id":"m-`+newUUID()+`","content":[{"type":"text","text":"`+s+`"}]}}`)
}

func (r *newsRig) hits() {
	r.says1(hitLimit) // Claude Code says it as an answer too
	r.lineIn(r.c, `{"type":"result","subtype":"success","is_error":true,"result":"`+hitLimit+`"}`)
}

// limitTill: Claude's limit is used up till then.
func limitTill(t time.Time) {
	limitsMu.Lock()
	defer limitsMu.Unlock()
	limits = mustJSON(map[string]any{"status": "rejected", "resetsAt": t.Unix()})
}

// limitBack: it has reset, and the wait is over.
func (r *newsRig) limitBack() {
	limitTill(time.Now().Add(-2 * time.Minute))
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if i := r.c.waitingAt(); i >= 0 {
		r.c.setWait(i, time.Now().Add(-2*time.Minute).Unix(), time.Now().Add(-time.Minute).Unix())
	}
}

func newLimitRig(t *testing.T) *newsRig {
	r := newNewsRig(t)
	was := askLimitsOf
	askLimitsOf = func(string) error { return errors.New("not in this test") }
	t.Cleanup(func() { askLimitsOf = was })
	limitTill(time.Now().Add(time.Hour))
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for len(r.c.items) > 0 { // the rig's own talk
		r.c.del(r.c.items[0].ID)
	}
	return r
}

func (r *newsRig) kinds() string {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	var l []string
	for _, it := range r.c.items {
		l = append(l, it.Kind)
	}
	return strings.Join(l, " ")
}

// Nothing was done about the message: it's sent again, once, and stands there once.
func TestLimitSendsAgain(t *testing.T) {
	r := newLimitRig(t)
	r.sayTo(r.c, "paint it", "a")
	r.hits()
	turn := lastOf(r.c, "turn")
	if d := time.Until(time.Unix(turn.GoesOn, 0)); !turn.Limit || d < 60*time.Minute || d > 62*time.Minute {
		t.Fatalf("%+v", turn)
	}
	if !strings.Contains(r.pushed(), "It goes on by itself") {
		t.Error(r.pushed())
	}
	goOnAfterLimits()
	if got := users(r.c); got != "paint it:sent" {
		t.Fatal("before its time: ", got)
	}
	r.limitBack()
	goOnAfterLimits()
	goOnAfterLimits()
	waitFor(t, "it's sent again", func() bool { return strings.Count(r.sentText(), "paint it") == 2 })
	if got := users(r.c); got != "paint it:queued" || r.kinds() != "user" {
		t.Fatal(got, r.kinds())
	}
	// Used up still: it waits on, and the user isn't told again.
	was := r.pushed()
	limitTill(time.Now().Add(-time.Hour))
	r.hits()
	if it := lastOf(r.c, "turn"); it.GoesOn == 0 || it.Until != 0 || r.pushed() != was {
		t.Fatalf("%+v %s", it, r.pushed())
	}
}

// Cut off in its work: "Go on.", and tries in vain leave nothing behind.
func TestLimitGoesOn(t *testing.T) {
	r := newLimitRig(t)
	r.sayTo(r.c, "paint it", "a")
	r.says1("Half of it is there")
	r.hits()
	for range 3 {
		r.limitBack()
		goOnAfterLimits()
		if it := lastOf(r.c, "user"); it.From != fromLimit || it.Text != "Go on." || users(r.c) != "paint it:sent|Go on.:queued" {
			t.Fatal(users(r.c))
		}
		if lastOf(r.c, "turn").GoesOn != 0 {
			t.Fatal("it waits still")
		}
		r.hits()
	}
	r.got("ran out in the middle of your work")
	r.limitBack()
	goOnAfterLimits()
	r.says1("All of it")
	r.lineIn(r.c, turnDone)
	r.limitBack()
	goOnAfterLimits()
	if got := users(r.c); got != "paint it:sent|Go on.:sent" {
		t.Fatal(got)
	}
	if russian(fromLimit) == fromLimit || roleOf(&Item{Kind: "user", From: fromLimit}) != roleNudge {
		t.Error("the word for it")
	}
}

// What ends the wait, and what doesn't.
func TestLimitWaitEnds(t *testing.T) {
	for name, k := range map[string]struct {
		do    func(r *newsRig)
		stays bool
	}{
		"nothing": {func(r *newsRig) {}, true},
		"a letter": {func(r *newsRig) {
			r.c.send(messageIn{Text: "x", ClientID: replyItem + "x-0", From: "Done in two", byAgent: true})
			r.lineIn(r.c, turnDone)
		}, true},
		"don't":           {func(r *newsRig) { r.call("POST", "dontgoon", nil) }, false},
		"stop":            {func(r *newsRig) { r.call("POST", "interrupt", nil) }, false},
		"a new message":   {func(r *newsRig) { r.sayTo(r.c, "never mind", "b"); r.lineIn(r.c, turnDone) }, false},
		"another agent":   {func(r *newsRig) { patchChat(r.c.meta.ID, mustJSON(map[string]any{"model": "cx:gpt-5.6-sol"})) }, false},
		"a fresh start":   {func(r *newsRig) { r.call("POST", "reset", nil) }, false},
		"the archive":     {func(r *newsRig) { r.c.mu.Lock(); r.c.meta.Archived = true; r.c.mu.Unlock() }, false},
		"it's deleted":    {func(r *newsRig) { r.c.mu.Lock(); r.c.deleted = true; r.c.mu.Unlock() }, false},
		"another restart": {func(r *newsRig) { r.c.mu.Lock(); r.c.noteCut(); r.c.mu.Unlock() }, true},
	} {
		t.Run(name, func(t *testing.T) {
			r := newLimitRig(t)
			r.sayTo(r.c, "paint it", "a")
			r.hits()
			r.limitBack()
			k.do(r)
			goOnAfterLimits()
			if went := strings.HasSuffix(users(r.c), "paint it:queued"); went != k.stays {
				t.Errorf("went on: %v; %s; %s", went, users(r.c), r.kinds())
			}
		})
	}
}

// The next server finds the wait on the disk, and goes on with it.
func TestLimitWaitOverRestart(t *testing.T) {
	r := newLimitRig(t)
	r.sayTo(r.c, "paint it", "a")
	r.hits()
	r.c.mu.Lock()
	r.c.noteCut()
	r.c.writeLocked()
	r.c.mu.Unlock()
	n := onDisk(t, r.c)
	if i := n.waitingAt(); i < 0 || n.items[i].GoesOn != lastOf(r.c, "turn").GoesOn || n.meta.Cut != nil {
		t.Fatalf("%+v", n.items)
	}
}

// The reset isn't known: the agent is asked first, and goes on only if it has something left.
func TestLimitUnknown(t *testing.T) {
	r := newLimitRig(t)
	limitTill(time.Now().Add(-time.Hour))
	r.sayTo(r.c, "paint it", "a")
	r.hits()
	if it := lastOf(r.c, "turn"); it.Until != 0 || time.Until(time.Unix(it.GoesOn, 0)) > limitLook {
		t.Fatalf("%+v", it)
	}
	due := func() {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		r.c.setWait(r.c.waitingAt(), 0, time.Now().Add(-time.Second).Unix())
	}
	due()
	t.Setenv("TOWER_AGENTS", "")
	askLimitsOf = func(string) error { limitTill(time.Now().Add(2 * time.Hour)); return nil }
	goOnAfterLimits()
	if it := lastOf(r.c, "turn"); it.Until == 0 || time.Until(time.Unix(it.GoesOn, 0)) < 2*time.Hour || users(r.c) != "paint it:sent" {
		t.Fatalf("%+v", it)
	}
	askLimitsOf = func(string) error { limitTill(time.Now().Add(-time.Hour)); return nil }
	due()
	limitTill(time.Now().Add(-time.Hour))
	goOnAfterLimits()
	waitFor(t, "it's sent again", func() bool { return strings.Count(r.sentText(), "paint it") == 2 })
}

// Several chats of one limit begin one after another; news of the tasks wait for what broke off.
func TestLimitOneByOne(t *testing.T) {
	r := newLimitRig(t)
	two := addChat("bbbbbbbb-2222-4333-8444-555555555555", "two")
	for _, c := range []*Chat{r.c, two} {
		c.mu.Lock()
		c.put(&Item{ID: "u-1", Kind: "user", Text: "paint it", State: "sent"})
		c.put(&Item{ID: "t-1", Kind: "turn", Error: hitLimit, Limit: true})
		c.setWait(1, 0, time.Now().Add(-time.Minute).Unix())
		c.mu.Unlock()
	}
	limitTill(time.Now().Add(-time.Hour))
	r.c.mu.Lock()
	r.c.meta.News = []TaskNews{{At: 1, What: newsDone}}
	if why := r.c.newsWait(); !strings.Contains(why, "limit") {
		t.Error(why)
	}
	r.c.mu.Unlock()
	busy := func() (n int) {
		for _, c := range []*Chat{r.c, two} {
			c.mu.Lock()
			if c.busy() {
				n++
			}
			c.mu.Unlock()
		}
		return n
	}
	for want := 1; want <= 2; want++ {
		if goOnAfterLimits(); busy() != want {
			t.Fatal(busy(), want)
		}
	}
}

// Every agent's own end of an answer begins the wait; a model that takes money, a task's session and another task's question don't.
func TestLimitEveryAgent(t *testing.T) {
	r := newLimitRig(t)
	defer setGo(currentGo())
	for name, k := range map[string]struct {
		model, engine string
		end           func(c *Chat)
	}{
		"Codex": {"cx:gpt-5.6-sol", engineCodex, func(c *Chat) {
			var p cxParams
			json.Unmarshal([]byte(`{"turn":{"id":"1","status":"failed","error":{"message":"You're out of it","codexErrorInfo":"usageLimitExceeded"}}}`), &p)
			c.cxTurnEnded(&p)
		}},
		"OpenCode": {"go:glm-5.3", engineOpenCode, func(c *Chat) {
			var d ocData
			json.Unmarshal([]byte(`{"error":{"type":"provider.go-limit","retryAfterMs":3600000}}`), &d)
			c.ocTurnEnded("session.execution.failed", &d)
		}},
		"Antigravity": {"ag:gemini-helium-high", engineAntigravity, func(c *Chat) { c.agOver(agLimitText, false) }},
	} {
		c := r.c
		c.mu.Lock()
		c.meta.Model, c.meta.Engine = k.model, k.engine
		c.put(&Item{ID: c.newID("u"), Kind: "user", Text: "paint it", State: "sent"})
		k.end(c)
		if c.waitingAt() != len(c.items)-1 {
			t.Errorf("%s: %+v", name, lastItem(c))
		}
		c.mu.Unlock()
	}
	c := r.c
	c.mu.Lock()
	defer c.mu.Unlock()
	c.meta.Model = "or:x/y"
	c.put(&Item{ID: "u-9", Kind: "user", Text: "paint it", State: "sent"})
	c.put(&Item{ID: "t-9", Kind: "turn", Error: hitLimit, Limit: true})
	if c.waitsForLimit() {
		t.Error("it would take money by itself")
	}
}

// With a stand-in for the agent, all the way.
func TestLimitAntigravity(t *testing.T) {
	c, _, _ := agRig(t)
	was := askLimitsOf
	askLimitsOf = func(string) error { return nil }
	defer func() { askLimitsOf = was }()
	c.send(messageIn{Text: `Paint <<<[{"error":"You have exhausted your quota"}]>>>`})
	agWait(t, c, "the wait", func() bool { return !c.busy() && c.waitsForLimit() })
	c.mu.Lock()
	id := lastOfKind(c, "user").ID
	i := c.waitingAt()
	c.setWait(i, 0, 1)
	c.mu.Unlock()
	goOnAfterLimits()
	agWait(t, c, "the second try", func() bool { return !c.busy() && c.waitsForLimit() && c.items[c.waitingAt()].GoesOn > 1 })
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := lastOfKind(c, "user"); n.ID != id || len(c.items) != 2 {
		t.Error(agDump(c))
	}
}

// lastOfKind: caller holds c.mu.
func lastOfKind(c *Chat, kind string) *Item {
	for it := range c.backward() {
		if it.Kind == kind {
			return it
		}
	}
	return &Item{}
}
