package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
)

// Answers from notifications: a button counts once and only while the question is open, words always arrive, also when the answer to the first try was lost.
func TestNoteAnswer(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	id := r.c.meta.ID
	var notes []pushNote
	catch := func(n pushNote) { notes = append(notes, n) }
	onNotify.Store(&catch)
	defer onNotify.Store(nil)
	last := func() pushNote { t.Helper(); return notes[len(notes)-1] }
	send := func(m map[string]any, want int) {
		t.Helper()
		if st, resp := answerFromNote(mustJSON(m)); st != want {
			t.Fatalf("%v: %d %v", m, st, resp)
		}
	}
	mine := func() (n int) {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		for _, it := range r.c.items {
			if it.Kind == "user" {
				n++
			}
		}
		return
	}

	// A chat's question.
	r.userAsks("paint it", "me")
	r.says("Which colour shall the shed have?\n\n- → Blue\n- → Red")
	n := last()
	if n.Do != doPick || !slices.Equal(n.Picks, []string{"Blue", "Red"}) || n.To != n.Entry || !strings.HasPrefix(n.To, "q/") {
		t.Fatalf("%+v", n)
	}
	was := mine()
	send(map[string]any{"to": n.To, "client_id": "n1", "pick": 1, "text": "Blue"}, 409) // the words of another button
	red := map[string]any{"to": n.To, "client_id": "n1", "pick": 1, "text": "Red"}
	send(red, 200)
	r.got("Red")
	send(red, 200) // its answer was lost
	inbox.mu.Lock()
	inbox.Taken = nil // and the server's memory of it
	inbox.mu.Unlock()
	send(red, 200)
	if mine() != was+1 {
		t.Fatal("it came twice")
	}
	send(map[string]any{"to": n.To, "client_id": "n2", "pick": 0, "text": "Blue"}, 409) // over
	r.taken()
	r.says("Red it is.")
	if n = last(); n.Do != doSay || n.To != "c/"+id {
		t.Fatalf("%+v", n)
	}
	send(map[string]any{"to": n.To, "client_id": "n3", "text": "And the door?"}, 200)
	r.got("And the door?")
	r.taken()

	// A permission.
	ask := func(id string) {
		r.lineIn(r.c, `{"type":"control_request","request_id":"`+id+`","request":{"subtype":"can_use_tool","tool_name":"Bash","input":{"command":"make deploy"}}}`)
	}
	ask("p1")
	if n = last(); n.Do != doAllow || !strings.HasPrefix(n.To, "a/") {
		t.Fatalf("%+v", n)
	}
	yes := map[string]any{"to": n.To, "client_id": "n4", "allow": true}
	send(yes, 200)
	inbox.mu.Lock()
	inbox.Taken = nil
	inbox.mu.Unlock()
	send(yes, 200)
	send(map[string]any{"to": n.To, "client_id": "n5", "allow": false}, 409)

	// The agent's own card.
	r.lineIn(r.c, `{"type":"control_request","request_id":"p2","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","input":{"questions":[{"question":"Which size?","options":[{"label":"Small"},{"label":"Large"}]}]}}}`)
	if n = last(); n.Do != doPick || !slices.Equal(n.Picks, []string{"Small", "Large"}) || n.Body != "Which size?" {
		t.Fatalf("%+v", n)
	}
	send(map[string]any{"to": n.To, "client_id": "n6", "pick": 1, "text": "Large"}, 200)
	r.c.mu.Lock()
	it := r.c.find(strings.Split(n.To, "/")[2])
	if it.State != "answered" || it.Answer != "Large" {
		t.Errorf("%s %q", it.State, it.Answer)
	}
	// A task that asks.
	r.c.todos = append(r.c.todos, Todo{ID: "t1", Key: "hgm-aaaaaa", Text: "Fence", Skipped: "Shall the fence be green?", Replies: []string{"Yes, green", "No, white"},
		Events: []TaskEvent{{At: time.Now().UnixMilli(), Kind: evAsked, Text: "Shall the fence be green?"}}})
	r.c.notifyTask("blocked", r.c.todos[len(r.c.todos)-1], "Shall the fence be green?", "Shall the fence be green?")
	r.c.mu.Unlock()
	if n = last(); n.Do != doPick || n.Task != "t1" || !strings.HasPrefix(n.To, "t/") {
		t.Fatalf("%+v", n)
	}
	green := map[string]any{"to": n.To, "client_id": "n7", "pick": 0, "text": "Yes, green"}
	send(green, 200)
	send(green, 200)
	r.c.mu.Lock()
	if a := r.c.anyTask("t1").Answer; a != "Yes, green" {
		t.Errorf("%q", a)
	}
	r.c.mu.Unlock()
	send(map[string]any{"to": "c/nobody", "client_id": "n8", "text": "x"}, 404)
	send(map[string]any{"to": n.To, "text": "x"}, 400)
}

// What a phone gets on its lock screen as the work goes: when it begins, what changes, when it ends, and nothing in between.
func TestLiveDue(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	g := Glance{Since: now.Unix() - 60, Working: 1, Tasks: []glanceTask{{Task: "a", Step: "one"}}}
	step, asks := g, g
	step.Tasks = []glanceTask{{Task: "a", Step: "two"}}
	asks.Waiting, asks.Asks = 1, []glanceAsk{{Entry: "q"}}
	young, over := g, Glance{}
	young.Since = now.Unix() - 5
	on := live{Start: "s", ID: "i", To: "t", At: now.Unix() - 60, For: g.Since}
	sent := func(ago time.Duration) liveSent { return liveSent{of: "i", g: g, at: now.Add(-ago)} }
	for name, c := range map[string]struct {
		l    live
		g    Glance
		last liveSent
		kind string
		high bool
	}{
		"nothing there, no address": {live{}, g, liveSent{}, "", false},
		"work began":                {live{Start: "s"}, g, liveSent{}, "start", true},
		"just now":                  {live{Start: "s"}, young, liveSent{}, "", false},
		"wiped away":                {live{Start: "s", For: g.Since}, g, liveSent{}, "", false},
		"the next stretch":          {live{Start: "s", For: 5}, g, liveSent{}, "start", true},
		"no work":                   {live{Start: "s"}, over, liveSent{}, "", false},
		"a new one":                 {on, g, liveSent{}, "live", false},
		"the same":                  {on, g, sent(time.Minute), "", false},
		"a sign of life":            {on, g, sent(16 * time.Minute), "live", false},
		"a step, soon after":        {on, step, sent(12 * time.Second), "", false},
		"a step":                    {on, step, sent(31 * time.Second), "live", false},
		"a question":                {on, asks, sent(10 * time.Second), "live", true},
		"it's over":                 {on, over, sent(time.Second), "end", true},
		"eight hours":               {live{ID: "i", To: "t", At: now.Unix() - 8*3600 - 1}, g, sent(time.Second), "end", true},
	} {
		if kind, high := liveDue(c.l, c.g, c.last, now); kind != c.kind || high != c.high {
			t.Errorf("%s: %q %v", name, kind, high)
		}
	}
}

func TestLiveThroughRelay(t *testing.T) {
	r := newNewsRig(t)
	id, _ := loadIdentity()
	key := make([]byte, 32)
	key[0] = 9
	addDevice("Phone", "iphone", key)
	setPushToken(key, "apple", strings.Repeat("aa", 32), "sandbox", "ru")
	noteDevice(key, mustJSON(map[string]any{"kind": "iphone", "can": []string{canGlance}}))
	type sent struct {
		Type, To, Env string
		Box           []byte
		Keep          int
	}
	var got []sent
	status := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var m sent
		json.Unmarshal(body, &m)
		got = append(got, m)
		w.WriteHeader(status)
		io.WriteString(w, "{}")
	}))
	defer srv.Close()
	old := conf().Relay
	cfg.Relay = strings.Replace(srv.URL, "http://", "ws://", 1)
	defer func() { cfg.Relay = old }()
	relayAbout.Store(&relayInfo{API: 1, Can: []string{"apple_live"}})
	defer relayAbout.Store(nil)
	liveNow.Lock()
	liveNow.read, liveNow.since, liveNow.sent, liveNow.told = false, 0, map[string]liveSent{}, map[string]liveSent{}
	liveNow.Unlock()
	live := func(m map[string]any) {
		t.Helper()
		if st, _ := noteLive(key, mustJSON(m)); st != 200 {
			t.Fatal(st)
		}
	}
	live(map[string]any{"start": "ab"})
	now := time.Now()
	step := func(after time.Duration, want ...string) {
		t.Helper()
		got = nil
		now = now.Add(after)
		liveStep(now)
		var kinds []string
		for _, m := range got {
			kinds = append(kinds, m.Type+" "+m.To[:2])
		}
		if !slices.Equal(kinds, want) {
			t.Fatalf("%v, not %v", kinds, want)
		}
	}
	step(0)
	r.c.mu.Lock()
	r.c.todos = append(r.c.todos, Todo{ID: "t1", Key: "hgm-aaaaaa", Title: "Забор", Running: true, Events: []TaskEvent{{Kind: evStep, Text: "Крашу калитку"}}})
	r.c.mu.Unlock()
	step(time.Second)
	step(30*time.Second, "start ab")
	k, _ := pushKey(id, key)
	if g := openGlance(t, k, id.macID(), got[0].Box); g.Working != 1 || len(g.Tasks) != 1 || g.Tasks[0].Step != "Крашу калитку" || g.Tasks[0].Title != "Забор" {
		t.Fatalf("%+v", g)
	}
	step(time.Minute)
	live(map[string]any{"id": "i1", "to": "cdcd"})
	step(10*time.Second, "live cd")
	step(10 * time.Second)
	r.c.mu.Lock()
	r.c.todos[len(r.c.todos)-1].Running = false
	r.c.mu.Unlock()
	step(10*time.Second, "live cd") // nothing is being done, for now
	step(liveRest, "end cd")
	if got[0].Keep != liveKeep {
		t.Error(got[0].Keep)
	}
	step(10 * time.Second)
	step(widgetEvery, "quiet aa") // no work: what it showed before this server began isn't known
	r.c.mu.Lock()
	r.c.todos[len(r.c.todos)-1].Running = true
	r.c.mu.Unlock()
	step(widgetEvery, "quiet aa")
	step(10 * time.Second)
	step(10*time.Second, "start ab")
	// An address Apple calls dead isn't used again.
	live(map[string]any{"id": "i2", "to": "efef"})
	status = 410
	step(time.Second, "live ef")
	if l := findDevice(key).Live; l.To != "" {
		t.Errorf("%+v", l)
	}
}

func openGlance(t *testing.T, key []byte, mac string, box []byte) (g Glance) {
	t.Helper()
	aead, _ := chacha20poly1305.New(key)
	plain, err := aead.Open(nil, box[:12], box[12:], []byte(mac))
	if err != nil {
		t.Fatal(err)
	}
	json.Unmarshal(plain, &g)
	return g
}
