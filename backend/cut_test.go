package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// loadAgain reads the saved chats as the next server does. That one has nothing else running yet, so loadChats
// takes no locks; here the queue's steps and keepAwake, left over from before, are waited for and kept out.
// The old chats are to be down by now: else their Claudes' ends and their saves come in between.
func loadAgain() {
	serving.Lock()
	defer serving.Unlock()
	awakeMu.Lock()
	defer awakeMu.Unlock()
	chatsMu.Lock()
	chats, rooms = map[string]*Chat{}, map[string]*Chat{}
	chatsMu.Unlock()
	loadChats()
}

// restart is a stop and a start, without the end of the process: what's saved is all the next server has.
func (r *autoRig) restart() {
	r.t.Helper()
	id := r.c.meta.ID
	os.MkdirAll(chatsDir(), 0o755)
	var ags []*agProc
	for _, c := range append(allChats(), openRooms()...) {
		c.mu.Lock()
		if c.saveTimer != nil {
			c.saveTimer.Stop()
			c.saveTimer = nil
		}
		c.noteCut()
		c.writeLocked()
		c.down = true
		p := c.proc
		if p != nil {
			p.stop()
		}
		if c.ag.p != nil {
			c.ag.p.stop()
			ags = append(ags, c.ag.p)
		}
		c.mu.Unlock()
		if p != nil {
			<-p.done
		}
	}
	if s := cxRunning(); s != nil {
		s.stop()
		<-s.gone
	}
	for _, p := range ags {
		<-p.gone
	}
	if s := ocRunning(); s != nil {
		s.stop()
		<-s.gone
	}
	loadAgain()
	if r.c = getChat(id); r.c == nil {
		r.t.Fatal("not saved")
	}
	goOnAfterRestart()
}

func (r *autoRig) sayTo(c *Chat, text, id string) {
	r.t.Helper()
	if status, resp := c.send(messageIn{Text: text, ClientID: id}); status != 200 {
		r.t.Fatal(status, resp)
	}
}

func (r *autoRig) sentText() string { data, _ := os.ReadFile(r.sent); return string(data) }

const cutText = `{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"half an answer"}]}}`

func users(c *Chat) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var l []string
	for _, it := range c.items {
		if it.Kind == "user" {
			l = append(l, it.Text+":"+it.State)
		}
	}
	return strings.Join(l, "|")
}

func TestCutChat(t *testing.T) {
	r := newAutoRig(t)
	// an answer cut off in the middle
	r.sayTo(r.c, "tell me", "a")
	r.lineIn(r.c, cutText)
	r.restart()
	r.got("cut you off in the middle")
	if got := users(r.c); got != "tell me:sent|Go on.:queued" || lastOf(r.c, "user").From != fromRestart || lastOf(r.c, "text").Text != "half an answer" {
		t.Fatal(got)
	}
	// and again, before Claude has even taken that
	r.restart()
	if got := users(r.c); got != "tell me:sent|Go on.:queued" {
		t.Fatal("twice: ", got)
	}
	r.lineIn(r.c, turnDone)

	// over: nothing to go on with
	r.restart()
	if got := users(r.c); got != "tell me:sent|Go on.:sent" || r.busy() {
		t.Fatal("finished: ", got)
	}

	// taken, and cut off before anything was done: no talk of work under way, a second time neither
	r.sayTo(r.c, "make it", "m")
	r.c.mu.Lock()
	r.c.queued = nil
	r.c.item("u-m").State = "sent"
	r.c.noteCut()
	early := *r.c.meta.Cut
	r.c.meta.Cut = nil
	r.c.put(&Item{ID: "go-on", Kind: "user", Text: "Go on.", From: fromRestart, State: "sent"})
	r.c.noteCut()
	again := *r.c.meta.Cut
	r.c.put(&Item{ID: "read", Kind: "tool", Tool: "Read", State: "done"})
	r.c.noteCut()
	begun := *r.c.meta.Cut
	r.c.meta.Cut = nil
	r.c.items = r.c.items[:len(r.c.items)-2]
	r.c.mu.Unlock()
	if !early.Turn || !early.Early || !again.Turn || !again.Early || !begun.Turn || begun.Early ||
		!strings.Contains(early.note(false), "as if it had just come") || strings.Contains(early.note(true), "as if it had just come") {
		t.Fatalf("%+v %+v %+v", early, again, begun)
	}
	r.lineIn(r.c, turnDone)

	// a message not taken: sent again whole, and nothing said of a cut
	was := len(r.sentText())
	pic := "data-of-the-picture"
	if status, resp := r.c.send(messageIn{Text: "look", ClientID: "b", Images: []imageIn{{Data: "ZGF0YS1vZi10aGUtcGljdHVyZQ==", Thumb: "th"}},
		Files: []fileIn{{Name: "x.txt", Size: 3}}, paths: []string{filepath.Join(filesDir(r.c.meta.ID), "u-b", "x.txt")}}); status != 200 {
		t.Fatal(status, resp)
	}
	r.restart()
	if got := users(r.c); got != "tell me:sent|Go on.:sent|make it:sent|look:queued" {
		t.Fatal(got)
	}
	waitFor(t, "sent twice", func() bool { return strings.Count(r.sentText()[was:], `"look"`) == 2 })
	if s := r.sentText()[was:]; strings.Count(s, "ZGF0YS1vZi10aGUtcGljdHVyZQ==") != 2 || strings.Count(s, "u-b/x.txt") != 2 || strings.Contains(s, "cut you off") {
		t.Fatal(pic, s)
	}
	if it := lastOf(r.c, "user"); it.ID != "u-b" || len(it.Images) != 1 || len(it.Files) != 1 || it.Error != "" {
		t.Fatalf("%+v", it)
	}

	// a message written into an answer under way: one turn with both
	was = len(r.sentText())
	r.lineIn(r.c, strings.Replace(cutText, `"m1"`, `"m2"`, 1))
	r.sayTo(r.c, "and this", "c")
	r.restart()
	waitFor(t, "sent twice", func() bool { return strings.Count(r.sentText()[was:], `"and this"`) == 2 })
	if got := users(r.c); !strings.HasSuffix(got, "|look:sent|and this:queued") || strings.Count(r.sentText()[was:], "cut you off") != 1 {
		t.Fatal(got)
	}

	// Stop was pressed: it isn't begun again
	r.lineIn(r.c, cutText)
	r.c.mu.Lock()
	r.c.setStatus("working", "Stopping…")
	r.c.mu.Unlock()
	r.restart()
	if r.busy() {
		t.Fatal("goes on after Stop")
	}

	// the server was away for long: it stays, and says so
	r.sayTo(r.c, "late", "d")
	r.c.mu.Lock()
	r.c.noteCut()
	r.c.meta.Cut.At -= 2 * cutFresh.Milliseconds()
	saved := *r.c.meta.Cut
	r.c.mu.Unlock()
	r.c.goOn()
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if len(saved.Queued) != 1 || r.c.meta.Cut != nil || len(r.c.queued) != 1 {
		t.Fatalf("%+v %v", saved, r.c.queued)
	}
}

// Claude's turn is over, and it waits for a command in the background: it's told that it's gone.
func TestCutBackground(t *testing.T) {
	r := newAutoRig(t)
	r.sayTo(r.c, "build it", "a")
	r.lineIn(r.c, turnDone)
	r.c.mu.Lock()
	r.c.state.Background = []BgTask{{Task: "b1", Type: "bash", Description: "the long build"}}
	r.c.mu.Unlock()
	r.restart()
	r.got("the long build")
	if got := users(r.c); got != "build it:sent|Go on.:queued" || strings.Contains(r.sentText(), "cut you off") {
		t.Fatal(got)
	}
}

// A task goes on by the queue, once; what the user wrote to it and Claude hadn't taken isn't lost.
func TestCutTask(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	waitFor(t, "sent", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.job("A").Sent })
	room := r.at()
	room.mu.Lock()
	room.meta.Started = true
	room.mu.Unlock()
	r.lineIn(room, cutText)
	r.restart()
	if r.busy() {
		t.Fatal("a task is the queue's to go on with")
	}
	r.quiet()
	waitFor(t, "a nudge", func() bool { return r.last("user").Text == "Go on with the task." && r.busy() })
	r.lineIn(r.at(), cutText)
	r.sayTo(r.at(), "mind the edges", "m")
	r.restart()
	waitFor(t, "the user's words", func() bool { return strings.Count(r.sentText(), `"mind the edges"`) == 2 })
	r.quiet()
	if u := r.last("user"); u.Text != "mind the edges" || u.State != "queued" {
		t.Fatalf("%+v", u)
	}
	r.report("done", "did A")
	r.want("||true")
}

// quickCut: the minute in which the server cuts in takes three seconds.
func quickCut(t *testing.T) {
	was := []time.Duration{restartWait, restartLull, restartQuiet}
	restartWait, restartLull, restartQuiet = 3*time.Second, time.Second, 300*time.Millisecond
	t.Cleanup(func() {
		restartWait, restartLull, restartQuiet = was[0], was[1], was[2]
		restarting.Store(false)
	})
}

// A question waits for the user as the server stops: the old card is closed, and Claude is told to ask again.
func TestCutQuestion(t *testing.T) {
	r := newAutoRig(t)
	r.sayTo(r.c, "make it", "a")
	r.lineIn(r.c, cutText)
	r.lineIn(r.c, `{"type":"control_request","request_id":"q1","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","input":{"questions":[{"question":"Which?"}]}}}`)
	waitFor(t, "the question", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.c.state.Status == "waiting" })
	r.restart()
	r.got("If you were asking the user something, ask again")
	if it := lastOf(r.c, "ask"); it.State != "cancelled" {
		t.Fatalf("%+v", it)
	}
	r.lineIn(r.c, `{"type":"control_request","request_id":"q2","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","input":{"questions":[{"question":"Which?"}]}}}`)
	waitFor(t, "the question again", func() bool { return lastOf(r.c, "ask").State == "pending" })
}

// The turn to merge and the line for it are kept, and the one that waits gets its turn after the restart.
func TestCutMerging(t *testing.T) {
	r, _ := twoRig(t)
	r.add("A", "B")
	r.doing("A", "B")
	for _, id := range []string{"A", "B"} {
		commit(t, r.room(id).projectDir(), id+".txt", id+"\n", "from "+id+"\n\nTask: "+r.todo(id).Key)
		room := r.room(id)
		room.mu.Lock()
		room.meta.Started = true
		room.mu.Unlock()
	}
	r.mustSay("A", "merge", "", "your turn")
	r.mustSay("B", "merge", "", "in line")
	r.idle("B")
	r.restart()
	if a, b := r.stage("A"), r.stage("B"); a != mergeNow || b != mergeWaits {
		t.Fatalf("A %q, B %q", a, b)
	}
	r.c.autoStep()
	if r.room("B").busy() {
		t.Fatal("B is woken out of turn")
	}
	r.mustSay("A", "land", "", "Merged into main: 1 commit")
	r.reportIn("A", "done", "did A")
	waitFor(t, "B's turn", func() bool { r.c.autoStep(); return r.stage("B") == mergeNow })
	r.got("It's your turn to merge")
}

// An agent on a stand-in (steps in <<<...>>>, all it hears in the file sent) is cut off by a restart: in an answer, over a
// question, in a task. For Claude the tests above, for Codex TestCodexRestarts.
func (r *autoRig) agentRestarts(sent, model string, asks bool) {
	t := r.t
	t.Helper()
	wait := func(what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(30 * time.Second); !ok(); time.Sleep(50 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%s never came: %s, last %+v, %+v", what, users(r.at()), r.last("user"), r.last("turn"))
			}
		}
	}
	since := func(from int) string { return readAll(sent)[from:] }
	says := func(c *Chat, s string) bool { return strings.Contains(lastOf(c, "text").Text, s) }

	r.sayTo(r.c, `<<<[{"say":"At it."},{"sleep":60}]>>>`, "a")
	wait("the answer", func() bool { return r.busy() && says(r.c, "At it.") })
	was := len(readAll(sent))
	r.restart()
	wait("going on", func() bool { return strings.Contains(since(was), "cut you off in the middle") })
	if it := lastOf(r.c, "user"); it.Text != "Go on." || it.From != fromRestart {
		t.Fatalf("%+v", it)
	}
	wait("its end", func() bool { return !r.busy() })

	if asks {
		r.sayTo(r.c, `<<<[{"say":"One thing."},{"question":"Which?","options":["red","green"]}]>>>`, "q")
		wait("the question", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.c.state.Status == "waiting" })
		was = len(readAll(sent))
		r.restart()
		wait("asking again", func() bool { return strings.Contains(since(was), "asking the user something, ask again") })
		if it := lastOf(r.c, "ask"); it.State != "cancelled" {
			t.Fatalf("%+v", it)
		}
		wait("its end", func() bool { return !r.busy() })
	}

	r.c.mu.Lock()
	r.c.todos = append(r.c.todos, Todo{ID: "T", Text: `<<<[{"say":"Task begun."},{"sleep":60}]>>>`, Created: time.Now().UnixMilli(), Auto: true, Model: model})
	r.c.saveTasks()
	r.c.mu.Unlock()
	go r.c.autoStep()
	wait("the task", func() bool {
		x := r.at()
		x.mu.Lock()
		started := x.meta.Started
		x.mu.Unlock()
		return x != r.c && started && r.busy() && says(x, "Task begun.")
	})
	was = len(readAll(sent))
	r.restart()
	r.quiet()
	wait("the task going on", func() bool { return strings.Contains(since(was), "Go on with the task.") })
	r.c.mu.Lock()
	j := r.job("T")
	r.c.mu.Unlock()
	if s := since(was); !strings.Contains(s, "cut you off in the middle") || j.Task == "" || j.Nudges != 0 {
		t.Fatalf("%+v %s", j, clip(s, 2000))
	}
}

func TestWaitIdle(t *testing.T) {
	r := newAutoRig(t)
	quickCut(t)
	took := func(what string, from, to time.Duration) {
		t.Helper()
		start := time.Now()
		waitIdle()
		if d := time.Since(start); d < from || d > to {
			t.Errorf("%s: %s", what, d)
		}
	}
	took("idle", 300*time.Millisecond, 900*time.Millisecond)
	r.sayTo(r.c, "work", "a")
	r.lineIn(r.c, cutText)
	set := func(status string, f func()) {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		r.c.setStatus(status, "")
		if f != nil {
			f()
		}
	}
	set("thinking", nil)
	took("between two commands", time.Second, 1900*time.Millisecond)
	set("writing", nil)
	took("an answer being written", 3*time.Second, 4*time.Second)
	tool := func(state string) func() {
		return func() { r.c.put(&Item{ID: "t1", Kind: "tool", Tool: "Bash", State: state}) }
	}
	set("working", tool("running"))
	took("a command that doesn't end", 3*time.Second, 4*time.Second)
	time.AfterFunc(1500*time.Millisecond, func() { set("thinking", tool("done")) })
	took("a command that ends in time", 1400*time.Millisecond, 2300*time.Millisecond)
	set("working", tool("running"))
	time.AfterFunc(500*time.Millisecond, func() { r.lineIn(r.c, turnDone) })
	took("a turn that ends in time", 700*time.Millisecond, 1500*time.Millisecond)
}

// After a start the count of new items begins anew: one that comes to a number given before the restart, in the
// same millisecond, isn't laid over the old item.
func TestNewIDAfterRestart(t *testing.T) {
	c := newChat(ChatMeta{ID: "aaaaaaaa-2222-4333-8444-555555555555"})
	var old []*Item
	from := time.Now().UnixMilli()
	for ms := range int64(5000) { // whichever millisecond it is asked in
		old = append(old, &Item{ID: fmt.Sprintf("u-%d-1", from+ms), Kind: "user", Text: "old", State: "sent"})
	}
	c.restore(old) // not put: that saves the chat a second later, into the state of the test that runs then
	if id := c.newID("u"); c.item(id) != nil || !strings.HasSuffix(id, "-2") {
		t.Fatal("given before: ", id)
	}
}

// Restarts in the middle of a task aren't its silence (Dec 24: the third one failed a task that waited in the
// background for its time). Codex's tasks go by the same queue: TestCodexRestarts.
func TestCutTaskManyTimes(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	waitFor(t, "sent", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.job("A").Sent })
	nudged := func() {
		t.Helper()
		r.quiet()
		waitFor(t, "a nudge", func() bool { return r.last("user").Text == "Go on with the task." && r.busy() })
	}
	count := func(nudges, asks int) {
		t.Helper()
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		if j := r.job("A"); j.Nudges != nudges || j.Asks != asks {
			t.Fatalf("%+v, want %d in a row, %d in all", j, nudges, asks)
		}
	}
	// four in the middle of a turn, with nothing done in between
	r.line(cutText)
	r.line(turnDone)
	for range 4 {
		r.sayTo(r.at(), "more", "")
		r.line(cutText)
		r.restart()
		nudged()
		count(0, 0)
	}
	r.got("cut you off in the middle")
	if strings.Contains(r.sentText(), "If you were asking the user") {
		t.Fatal("nobody is there to ask")
	}
	// four over a turn that ended while its command runs
	for range 4 {
		r.line(startsNow())
		r.line(turnDone)
		r.quiet()
		r.want0("A|A|true")
		r.restart()
		was := len(r.sentText())
		nudged()
		count(0, 0)
		waitFor(t, "told of the command", func() bool {
			return strings.Contains(r.sentText()[was:], "ended with it; you won't be told of its end. This ran in the background and was ended: Build the app")
		})
	}
	// twice before the queue came to it: still told
	r.line(cutText)
	r.restart()
	r.restart()
	was := len(r.sentText())
	nudged()
	waitFor(t, "told after two", func() bool { return strings.Contains(r.sentText()[was:], "cut you off in the middle") })

	// Silence counts; work in between begins the count anew, and a restart doesn't hide what was counted.
	silent := func() { t.Helper(); r.line(turnDone); nudged() }
	silent()
	silent()
	count(2, 2)
	r.restart()
	nudged()
	count(2, 2)
	r.line(`{"type":"assistant","message":{"id":"m9","content":[{"type":"tool_use","id":"t9","name":"Bash","input":{"command":"ls"}}]}}`)
	silent()
	count(1, 3)
	silent()
	silent()
	count(3, 5)
	r.line(turnDone)
	r.quiet()
	r.want("|A!|true")
	r.c.mu.Lock()
	x := r.c.todos[0]
	r.c.mu.Unlock()
	if !x.Failed || !strings.Contains(x.Skipped, "tap Continue") || !strings.Contains(russian(x.Skipped), "нажмите в задаче «Продолжить»") {
		t.Fatalf("%+v", x)
	}
	// and Continue: one call, the same session
	room := x.Room
	r.call("POST", "starttodo", map[string]any{"id": "A"})
	r.want("A|A|true")
	if r.at().meta.ID != room {
		t.Fatal("another session")
	}
	count(0, 0)
}

// A task that does a little in every turn and never reports isn't asked forever.
func TestNudgesEnd(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	waitFor(t, "sent", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.job("A").Sent })
	for i := range autoAsks + 1 {
		id := string(rune('a' + i))
		r.line(`{"type":"assistant","message":{"id":"m` + id + `","content":[{"type":"tool_use","id":"t` + id + `","name":"Bash","input":{"command":"date"}}]}}`)
		r.line(turnDone)
		r.quiet()
		if i < autoAsks {
			waitFor(t, "a nudge", func() bool { return r.busy() })
		}
	}
	r.want("|A!|true")
}
