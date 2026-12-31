package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type newsRig struct {
	*autoRig
	mu     sync.Mutex
	pushes []string
}

func newNewsRig(t *testing.T) *newsRig {
	r := &newsRig{autoRig: newAutoRig(t)}
	settle, stuck := newsSettle, newsStuck
	newsSettle, newsStuck = 60*time.Millisecond, 50*time.Millisecond
	userAt.Store(0)
	onNotify.Store(new(func(n pushNote) {
		r.mu.Lock()
		r.pushes = append(r.pushes, n.Title+": "+n.Body)
		r.mu.Unlock()
	}))
	t.Cleanup(func() {
		serving.Lock() // a step under way reads them
		newsSettle, newsStuck = settle, stuck
		onNotify.Store(nil)
		serving.Unlock()
	})
	r.c.mu.Lock()
	r.c.meta.Updated = time.Now().Add(-time.Hour)
	r.c.put(&Item{ID: "u-1", Kind: "user", Text: "when both are done, ask me about the release", State: "sent"})
	r.c.put(&Item{ID: "x-1", Kind: "text", Text: "I will.", State: "done"})
	r.c.put(&Item{ID: "turn-1", Kind: "turn"})
	r.c.meta.ReadAt = time.Now().UnixMilli()
	r.c.mu.Unlock()
	return r
}

func (r *newsRig) pushed() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.pushes, "|")
}

// told waits for the news to come to the chat, and gives the message.
func (r *newsRig) told() Item {
	r.t.Helper()
	var it Item
	waitFor(r.t, "the chat is told", func() bool {
		r.c.tellNews()
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		p := r.c.item(r.c.meta.TellingID)
		if p == nil || r.c.saying {
			return false
		}
		it = *p
		return true
	})
	return it
}

// slowly: the news settle only when toldOf says so, however slow the machine is.
func (r *newsRig) slowly() {
	serving.Lock() // newNewsRig puts it back
	newsSettle = time.Minute
	serving.Unlock()
}

// toldOf, after slowly: these news have gathered, in this order ("done A"), nobody is told before they settle, and
// then of all of them in one message.
func (r *newsRig) toldOf(want ...string) Item {
	r.t.Helper()
	var got []string
	waitFor(r.t, fmt.Sprint("the news ", want), func() bool {
		r.c.tellNews()
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		if len(r.c.meta.Telling) > 0 {
			r.t.Fatalf("told before they settled, having waited for %q: %+v", want, r.c.meta.Telling)
		}
		got = nil
		for _, n := range r.c.meta.News {
			got = append(got, n.What+" "+n.ID)
		}
		return len(got) >= len(want)
	})
	if !slices.Equal(got, want) {
		r.t.Fatalf("%q, not %q", got, want)
	}
	r.c.mu.Lock()
	r.c.meta.News = slices.Clone(r.c.meta.News)
	for i := range r.c.meta.News {
		r.c.meta.News[i].At -= newsSettle.Milliseconds()
	}
	r.c.mu.Unlock()
	return r.told()
}

// says: the agent's whole answer in the chat, streamed.
func (r *newsRig) says(parts ...string) {
	id := newUUID()
	r.lineIn(r.c, fmt.Sprintf(`{"type":"stream_event","event":{"type":"message_start","message":{"id":%q}}}`, id))
	r.lineIn(r.c, `{"type":"stream_event","event":{"type":"content_block_start","index":0,"content_block":{"type":"thinking"}}}`)
	r.lineIn(r.c, `{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"Hm."}}}`)
	r.lineIn(r.c, `{"type":"stream_event","event":{"type":"content_block_stop","index":0}}`)
	r.lineIn(r.c, `{"type":"stream_event","event":{"type":"content_block_start","index":1,"content_block":{"type":"text"}}}`)
	for _, p := range parts {
		r.lineIn(r.c, fmt.Sprintf(`{"type":"stream_event","event":{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":%s}}}`, mustJSON(p)))
	}
	r.lineIn(r.c, `{"type":"stream_event","event":{"type":"content_block_stop","index":1}}`)
	r.lineIn(r.c, turnDone)
}

// seen is what the apps got since: the kinds and texts of the items put, in order.
func (r *newsRig) seen(from int64) string {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	var out []string
	for _, e := range r.c.ring {
		if e.Seq <= from || e.Op != "put" && e.Op != "append" {
			continue
		}
		if e.Op == "append" {
			out = append(out, "+"+e.S)
		} else if e.Item.Kind != "task" {
			out = append(out, e.Item.Kind+":"+e.Item.Text)
		}
	}
	return strings.Join(out, "|")
}

func (r *newsRig) seq() int64 {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.c.seq
}

func (r *newsRig) summary() Summary {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.c.summary()
}

func TestNewsSilent(t *testing.T) {
	r := newNewsRig(t)
	was, from := r.summary(), r.seq()
	r.add("A")
	it := r.told()
	if !it.Veiled || it.From != "A task has started" {
		t.Fatalf("%+v", it)
	}
	r.got("has started. Done by ")
	r.c.mu.Lock()
	snap, n := string(r.c.snapshot()), len(r.c.items)
	r.c.mu.Unlock()
	if strings.Contains(snap, newsPrefix) || r.summary().Preview != was.Preview {
		t.Fatal("the apps see it")
	}
	r.says("SIL", "ENT")
	if s := r.seen(from); strings.Trim(s, "|") != "turn:" {
		t.Fatalf("the apps saw %q", s)
	}
	r.c.mu.Lock()
	left := len(r.c.items)
	last := *r.c.items[left-1]
	r.c.mu.Unlock()
	if left != n || last.State != "quiet" { // the message has made way for the turn
		t.Fatalf("%d items, %d before: %+v", left, n, last)
	}
	r.c.mu.Lock()
	began, own := r.c.todos[0].moved(), r.c.meta.Updated
	r.c.mu.Unlock()
	// The task's beginning has moved the project, not the turn that heard of it.
	if now := r.summary(); now.Unread || !own.Equal(was.Updated) || began == 0 || now.Updated.UnixMilli() != began || r.pushed() != "" {
		t.Fatalf("%+v %s", now, r.pushed())
	}
	time.Sleep(3 * newsSettle)
	r.c.tellNews()
	if r.c.busy() {
		t.Fatal("told twice")
	}
}

func TestNewsAnswer(t *testing.T) {
	r := newNewsRig(t)
	r.slowly()
	r.add("A", "B")
	r.doing("A") // it's told of before its Claude is there
	r.toldOf("started A")
	r.says("SILENT")
	r.report("done", "A is built")
	r.doing("B")
	it := r.toldOf("done A", "started B")
	if !it.Veiled || it.From != "Tasks" || !strings.Contains(it.Text, "do A") || !strings.Contains(it.Text, "do B") {
		t.Fatalf("%+v", it)
	}
	r.got("A is built")
	r.says("All as agreed.\n\n<hegemon-silent sorted=\"" + r.key("A") + "\"/>") // as the small ones write
	if x := lastOf(r.c, "text"); x.Text != "I will." {
		t.Fatalf("%+v", x)
	}
	r.report("done", "B is built")
	r.toldOf("done B")
	markRead(r.c.meta.ID)
	time.Sleep(2 * time.Millisecond)
	from, before := r.seq(), r.pushed()
	r.says("Both are done. ", "Shall I start the release?\n\n- → Yes\n- → No")
	s := r.seen(from)
	if a, b := strings.Index(s, "user:"), strings.Index(s, "text:Both"); a < 0 || b < a || strings.Contains(s, "|text:|") {
		t.Fatalf("%q", s)
	}
	if p := strings.TrimPrefix(r.pushed(), before); !strings.Contains(p, "Shall I start") || !r.summary().Unread {
		t.Fatalf("%q", p)
	}
	if strings.Count(r.pushed(), "one: Claude has finished") != 2 {
		t.Fatal(r.pushed())
	}

	// Something to say, but nothing to ask: no second notification of the same.
	r.add("C")
	r.toldOf("started C")
	before = r.pushed()
	r.says("I put the release after it, as agreed.")
	if r.pushed() != before || lastOf(r.c, "text").Text != "I put the release after it, as agreed." {
		t.Fatal(r.pushed())
	}
	r.c.mu.Lock()
	r.c.restore(nil)
	snap := string(r.c.snapshot())
	r.c.mu.Unlock()
	if !strings.Contains(snap, "u-"+newsPrefix) {
		t.Fatal("what it answers isn't there")
	}
}

func TestNewsKinds(t *testing.T) {
	r := newNewsRig(t)
	notes := func() string {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		_, _, s := wordsOf(r.c.meta.News)
		r.c.meta.News = nil
		return s
	}
	r.c.mu.Lock()
	r.c.newsNext = time.Now().Add(time.Hour) // only noted
	r.c.mu.Unlock()
	want := func(words ...string) {
		t.Helper()
		s := notes()
		for _, w := range words {
			if !strings.Contains(s, w) {
				t.Fatalf("no %q in %s", w, s)
			}
		}
	}
	r.add("A", "B")
	r.want("A|A,B|true")
	want("\"do A\" has started. Done by ")
	r.report("blocked", "Half is there.\n\nBlue or red?")
	r.want("B|A!,B|true")
	want("needs the user", "Blue or red?", "\"do B\" has started")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "blue"})
	r.c.mu.Lock()
	r.c.taskTurnEnded("B", "", true)
	r.c.mu.Unlock()
	r.c.autoStep()
	r.want("A|B,A|true")
	want("\"do B\" was stopped by the user", "\"do A\" goes on", "It had asked: Blue or red?", "Their words: blue")
	r.c.mu.Lock()
	j, _ := r.c.auto().job("A")
	r.c.taskOver(j, "failed", "it broke")
	r.c.mu.Unlock()
	want("has failed", "it broke")
	r.call("POST", "auto", map[string]any{"on": false})
	want("The user has put the project's tasks on hold")
	r.call("POST", "auto", map[string]any{"on": false})
	if s := notes(); strings.Contains(s, "on hold") {
		t.Fatal(s)
	}
	r.c.mu.Lock()
	list := r.c.tasksText(5)
	r.c.autoStop("nothing can go on")
	r.c.mu.Unlock()
	if !strings.Contains(list, "on hold, by the user") {
		t.Fatal(list)
	}
	want("have stopped by themselves", "nothing can go on")
}

// Not now: busy, the limit is used up, nobody has talked here, archived, from before the update.
func TestNewsWait(t *testing.T) {
	r := newNewsRig(t)
	r.c.mu.Lock()
	r.c.doneTodos = append(r.c.doneTodos, Todo{ID: "old", Key: "hgm-aaaaaa", Text: "old", Done: 1})
	why := r.c.newsWait()
	r.c.mu.Unlock()
	if why == "" {
		t.Fatal("told of an old one")
	}
	wait := func() string {
		time.Sleep(2 * newsSettle)
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return r.c.newsWait()
	}
	setLimits(json.RawMessage(fmt.Sprintf(`{"status":"rejected","resetsAt":%d}`, time.Now().Add(time.Hour).Unix())))
	r.c.mu.Lock()
	r.c.tell(newsStarted, Todo{ID: "A", Key: "hgm-bbbbbb", Text: "a"}, "")
	r.c.mu.Unlock()
	if w := wait(); w != "the limit is used up" {
		t.Fatal(w)
	}
	setLimits(json.RawMessage(`{"status":"allowed"}`))
	r.told()

	// An error before anything was done: told again, and the user sees none of it.
	from := r.seq()
	r.lineIn(r.c, `{"type":"result","subtype":"success","is_error":true,"result":"API Error: 529"}`)
	r.c.mu.Lock()
	n, next := len(r.c.meta.News), r.c.newsNext
	r.c.newsNext = time.Time{}
	r.c.mu.Unlock()
	if n != 1 || !next.After(time.Now()) || r.pushed() != "" || strings.Contains(r.seen(from), "529") {
		t.Fatal(n, next, r.pushed(), r.seen(from))
	}
	r.told()

	// The agent dies over them.
	r.c.mu.Lock()
	p := r.c.proc
	r.c.lastUse = time.Now().Add(-time.Minute)
	r.c.mu.Unlock()
	p.stopped = true
	r.c.procExited(p, nil)
	r.c.mu.Lock()
	r.c.lastUse = time.Now().Add(-time.Minute)
	r.c.mu.Unlock()
	r.c.tellNews()
	r.c.mu.Lock()
	n, r.c.newsNext = len(r.c.meta.News), time.Time{}
	r.c.meta.Archived = true
	r.c.mu.Unlock()
	if n != 1 {
		t.Fatal(n)
	}
	r.c.tellNews()
	if r.c.busy() || len(r.c.meta.News) != 0 {
		t.Fatal("an archived chat is woken")
	}
	two := addChat("bbbbbbbb-2222-4333-8444-555555555555", "two")
	two.mu.Lock()
	two.tell(newsHeld, Todo{}, "")
	two.mu.Unlock()
	time.Sleep(3 * newsSettle)
	if two.tellNews(); two.busy() {
		t.Fatal("nobody has talked there")
	}
}

func TestNewsRestart(t *testing.T) {
	r := newNewsRig(t)
	r.add("A")
	r.told()
	again := func() *Chat {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		r.c.noteCut()
		if cut := r.c.meta.Cut; cut != nil && r.c.newsVeiled() {
			t.Fatalf("%+v", cut)
		}
		var s savedChat
		json.Unmarshal(savedJSON(r.c.meta), &s.Meta)
		for _, it := range r.c.items {
			s.Items = append(s.Items, &Item{})
			json.Unmarshal(mustJSON(it), s.Items[len(s.Items)-1])
		}
		n := newChat(s.Meta)
		n.restore(s.Items)
		return n
	}
	n := again() // queued
	if len(n.meta.News) != 1 || len(n.meta.Telling) != 0 || lastOf(n, "user").ID != "u-1" {
		t.Fatalf("%+v", n.meta)
	}
	r.c.mu.Lock()
	r.c.markSent(len(r.c.queued))
	r.c.mu.Unlock()
	if n = again(); len(n.meta.News) != 1 || lastOf(n, "user").ID != "u-1" {
		t.Fatalf("%+v", n.meta)
	}
	r.lineIn(r.c, `{"type":"assistant","message":{"id":"m","content":[{"type":"tool_use","id":"t","name":"Bash","input":{"command":"ls"}}]}}`)
	n = again() // it has begun: goes on as any answer
	if len(n.meta.News) != 0 || n.meta.Cut == nil || !n.meta.Cut.Turn || n.meta.Cut.Early {
		t.Fatalf("%+v %+v", n.meta.News, n.meta.Cut)
	}
}

// The user writes while the agent thinks of the news: their message and its answer are as always.
func TestNewsUserWrites(t *testing.T) {
	r := newNewsRig(t)
	r.add("A")
	r.told()
	r.c.mu.Lock()
	r.c.markSent(1)
	r.c.mu.Unlock()
	r.c.send(messageIn{Text: "how is it going?", ClientID: "me"})
	r.c.mu.Lock()
	r.c.queued = nil // folded into the turn
	r.c.item("u-me").State = "sent"
	r.c.mu.Unlock()
	from := r.seq()
	r.says("Well.")
	if s := r.seen(from); !strings.Contains(s, "text:Well.") || strings.Contains(s, "do A") || !strings.Contains(r.pushed(), "Well.") {
		t.Fatal(s, r.pushed())
	}
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if len(r.c.meta.Telling)+len(shownItems(r.c.items))-len(r.c.items) != 0 {
		t.Fatal("something of the news is left")
	}
}

// What the chat sets going by itself ends somewhere; and the news aren't the user's consent.
func TestNewsByItself(t *testing.T) {
	r := newNewsRig(t)
	do := func(req localRequest) error {
		req.Cmd, req.Chat = "task", r.c.meta.ID
		_, err := handleLocal(req)
		return err
	}
	r.add("A")
	r.told()
	r.c.mu.Lock()
	r.c.markSent(1)
	r.c.mu.Unlock()
	if err := do(localRequest{To: "add", Title: "x", Text: "x", Agreed: "all"}); err == nil {
		t.Fatal("agreed by nobody")
	}
	if _, err := handleLocal(localRequest{Cmd: "handoff", Chat: r.c.meta.ID, To: "two", Text: "x"}); err == nil {
		t.Fatal("moved work by itself")
	}
	for i := range maxByItself {
		if err := do(localRequest{To: "add", Title: fmt.Sprint("n", i), Text: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := do(localRequest{To: "add", Title: "over", Text: "x"}); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatal(err)
	}
	if err := do(localRequest{To: "list"}); err != nil {
		t.Fatal(err)
	}
	r.says("Added.")
	r.c.send(messageIn{Text: "go on", ClientID: "me"})
	r.c.mu.Lock()
	r.c.markSent(1)
	r.c.mu.Unlock()
	if err := do(localRequest{To: "add", Title: "more", Text: "x"}); err != nil {
		t.Fatal(err)
	}
}

func TestManagerTold(t *testing.T) {
	newNewsRig(t)
	for _, engine := range []string{"", engineCodex, engineOpenCode, engineAntigravity} {
		c := newChat(ChatMeta{Project: "one", Engine: engine, Started: true, PromptRev: managerRev - 1})
		if !strings.Contains(c.ownPrompt(), "You are the manager of this project") {
			t.Error(engine, "isn't told what it is")
		}
		if !c.needsNote() || strings.Count(c.promptNote(), "You are the manager of this project") != 1 {
			t.Error(engine, "going already, isn't told")
		}
		c.meta.PromptRev = 2
		if n := strings.Count(c.promptNote(), "You are the manager of this project"); n != 1 {
			t.Error(engine, "an old one is told", n, "times")
		}
	}
	for _, c := range []*Chat{newChat(ChatMeta{Of: "x"}), newChat(ChatMeta{})} {
		if strings.Contains(c.ownPrompt(), "You are the manager of this project") || c.tellManager() {
			t.Error("a task, or the chat over all projects, is no project's manager")
		}
	}
	if !strings.Contains(managerPrompt, fmt.Sprintf("at most %d tasks", maxByItself)) {
		t.Error("another limit is said")
	}
}

func TestNewsRussian(t *testing.T) {
	for _, what := range []string{newsAdded, newsStarted, newsGoesOn, newsAnswered, newsJoined, newsLeft, newsDone, newsAsks, newsFailed, newsStopped, newsQuiet, newsHolds, newsCancelled, newsRestored, newsUndone, newsReturned, newsReview, newsWaits, newsOthers, newsHeld, newsLetGo, newsHalted, newsLimit, newsSaid, newsRefused} {
		for _, s := range []string{TaskNews{What: what, By: "Xx7"}.label(), TaskNews{What: what}.listWord(), "Messages from programs", "Tasks and messages", "Too many messages: not all are taken"} {
			if russian(s) == s {
				t.Errorf("no Russian for %q", s)
			}
		}
	}
}
