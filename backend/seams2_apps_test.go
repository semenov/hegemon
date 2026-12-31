package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type lockPush struct {
	Type, To string
	Box      []byte
	Keep     int
}

// lockRig: a phone with an activity's address and a widget, behind a relay that notes what it's given and answers as told.
type lockRig struct {
	*newsRig
	t      *testing.T
	key    []byte
	now    time.Time
	mu     sync.Mutex
	got    []lockPush
	status int
}

func newLockRig(t *testing.T) *lockRig {
	r := &lockRig{newsRig: newNewsRig(t), t: t, key: make([]byte, 32), now: time.Now(), status: 200}
	r.key[0] = 9
	addDevice("Phone", "iphone", r.key)
	setPushToken(r.key, "apple", strings.Repeat("aa", 32), "sandbox", "en")
	noteDevice(r.key, mustJSON(map[string]any{"kind": "iphone", "can": []string{canGlance}}))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		body, _ := io.ReadAll(q.Body)
		var m lockPush
		json.Unmarshal(body, &m)
		r.mu.Lock()
		defer r.mu.Unlock()
		r.got = append(r.got, m)
		w.WriteHeader(r.status)
		io.WriteString(w, "{}")
	}))
	old := conf().Relay
	cfg.Relay = strings.Replace(srv.URL, "http://", "ws://", 1)
	relayAbout.Store(&relayInfo{API: 1, Can: []string{"apple_live"}})
	t.Cleanup(func() { relayAbout.Store(nil); cfg.Relay = old; srv.Close() })
	r.restart()
	return r
}

// restart: what a new server has forgotten.
func (r *lockRig) restart() {
	liveNow.Lock()
	defer liveNow.Unlock()
	liveNow.read, liveNow.since, liveNow.sent, liveNow.told = false, 0, map[string]liveSent{}, map[string]liveSent{}
}

func (r *lockRig) relay(status int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status = status
}

func (r *lockRig) taken() (kinds []string, all []lockPush) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, m := range r.got {
		kinds = append(kinds, m.Type+" "+m.To[:2])
	}
	all, r.got = r.got, nil
	return kinds, all
}

func (r *lockRig) step(after time.Duration, want ...string) []lockPush {
	r.t.Helper()
	r.now = r.now.Add(after)
	liveStep(r.now)
	kinds, all := r.taken()
	liveNow.Lock()
	for id, l := range liveNow.told { // widgetTold goes by the real clock
		if l.at.Before(r.now) && slices.Contains(want, "quiet aa") {
			l.at = r.now
			liveNow.told[id] = l
		}
	}
	liveNow.Unlock()
	if !slices.Equal(kinds, want) {
		r.t.Fatalf("%v, not %v", kinds, want)
	}
	return all
}

func (r *lockRig) work(on bool) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if len(r.c.todos) == 0 {
		r.c.todos = append(r.c.todos, Todo{ID: "t1", Key: "hgm-aaaaaa", Title: "Fence"})
	}
	r.c.todos[len(r.c.todos)-1].Running = on
}

// The relay is away just as the work ends: "at work" mustn't stay on the lock screen for hours.
func TestSeams2AppsEndIsRepeated(t *testing.T) {
	r := newLockRig(t)
	r.work(true)
	r.step(0)
	noteLive(r.key, mustJSON(map[string]any{"id": "i1", "to": "cdcd"}))
	r.step(10*time.Second, "live cd")
	r.work(false)
	r.relay(503)
	r.step(10*time.Second, "live cd")
	r.step(liveRest, "end cd")
	if l := findDevice(r.key).Live; l.To != "cdcd" {
		t.Fatalf("its address is forgotten: %+v", l)
	}
	r.step(10 * time.Second) // not every time
	r.relay(200)
	r.step(liveRest, "end cd")
	if l := findDevice(r.key).Live; l.To != "" {
		t.Errorf("%+v", l)
	}
	r.step(2 * liveRest)
}

// What didn't get through is sent again without waiting for the next change: an answered question would stand there.
func TestSeams2AppsLiveIsRepeated(t *testing.T) {
	r := newLockRig(t)
	r.work(true)
	noteLive(r.key, mustJSON(map[string]any{"id": "i1", "to": "cdcd"}))
	r.relay(503)
	r.step(0, "live cd")
	r.step(10 * time.Second)
	r.relay(200)
	r.step(liveRest, "live cd")
	r.step(liveRest)
}

// The server restarts when the work is over, before the widget was told so: it's told later.
func TestSeams2AppsWidgetAfterRestart(t *testing.T) {
	r := newLockRig(t)
	r.step(0)
	r.work(true)
	r.step(widgetEvery, "quiet aa")
	r.work(false)
	r.step(10 * time.Second) // too soon after the last one
	r.restart()
	r.step(10 * time.Second)
	m := r.step(widgetEvery, "quiet aa")
	id, _ := loadIdentity()
	k, _ := pushKey(id, r.key)
	if g := openGlance(t, k, id.macID(), m[0].Box); g.Working != 0 {
		t.Errorf("%+v", g)
	}
	r.step(widgetEvery) // once
}

// A device taken off the list on the computer: nothing of its work stays on the lock screen or in the widget there.
func TestSeams2AppsRemovedDevice(t *testing.T) {
	r := newLockRig(t)
	r.work(true)
	r.step(0)
	noteLive(r.key, mustJSON(map[string]any{"id": "i1", "to": "cdcd"}))
	r.step(10*time.Second, "live cd")
	if st, _ := removeDevice(findDevice(r.key).ID); st != 200 {
		t.Fatal(st)
	}
	var kinds []string
	var all []lockPush
	for end := time.Now().Add(3 * time.Second); len(kinds) < 2 && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		k, a := r.taken()
		kinds, all = append(kinds, k...), append(all, a...)
	}
	if !slices.Equal(kinds, []string{"end cd", "quiet aa"}) {
		t.Fatal(kinds)
	}
	id, _ := loadIdentity()
	k, _ := pushKey(id, r.key)
	for _, m := range all {
		if g := openGlance(t, k, id.macID(), m.Box); g.Working != 0 || len(g.Tasks) != 0 || g.At == 0 || m.Keep != 0 {
			t.Errorf("%+v %+v", m, g)
		}
	}
}
