package main

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// talkIn is the task's conversation, wherever the queue is.
func (r *autoRig) talkIn(id string) *Chat {
	r.t.Helper()
	room := getChat(r.todo(id).Room)
	if room == nil {
		r.t.Fatal("no conversation of", id)
	}
	return room
}

func (r *autoRig) ask(id, words, client string) {
	r.t.Helper()
	if s := r.call("POST", "saytodo", map[string]any{"id": id, "text": words, "client_id": client}); s != 200 {
		r.t.Fatal(s)
	}
	room := r.talkIn(id)
	waitFor(r.t, "the agent has "+words, func() bool {
		room.mu.Lock()
		defer room.mu.Unlock()
		return room.item("u-"+client) != nil && room.busy()
	})
}

// answers: the agent says it in the task's conversation, and its turn ends.
func (r *autoRig) answers(id, text string) {
	room := r.talkIn(id)
	r.lineIn(room, `{"type":"assistant","message":{"id":"m`+newUUID()+`","content":[{"type":"text","text":"`+text+`"}]}}`)
	r.lineIn(room, turnDone)
}

func (r *autoRig) commandIn(id, how, key, text string) (string, error) {
	return handleLocal(localRequest{Cmd: "task", Chat: r.talkIn(id).meta.ID, To: how, Key: key, Text: text})
}

func (r *autoRig) kinds(id string) string {
	var out []string
	for _, e := range r.todo(id).Events {
		out = append(out, e.Kind)
	}
	return strings.Join(out, " ")
}

// What the user writes on the page of a task that asks them something is a talk: it's answered while another task is
// being done, the task still waits, and only the agent's `go` takes it up.
func TestTalk(t *testing.T) {
	r := newAutoRig(t)
	var pushMu sync.Mutex
	var pushes []string
	onNotify.Store(new(func(n pushNote) {
		pushMu.Lock()
		pushes = append(pushes, n.Title)
		pushMu.Unlock()
	}))
	t.Cleanup(func() { onNotify.Store(nil) })
	r.held("A", "B")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B|true")
	r.report("blocked", "It's about the icon.\n\nBlue or red?\n\n- → Blue\n- → Red")
	r.want("B|A!,B|true")
	pushMu.Lock()
	pushes = nil
	pushMu.Unlock()

	r.ask("A", "What's the difference?", "t1")
	room := r.talkIn("A")
	if canGuard() && !room.meta.ReadOnly {
		t.Error("the agent can write to the project while they only talk")
	}
	r.got("This is a talk before anything is decided")
	if s := r.state(); s != "B|A!,B|true" {
		t.Fatal(s)
	}
	if a := r.todo("A"); a.Talking == nil || len(a.Replies) != 2 {
		t.Fatalf("%+v", a)
	}
	for _, how := range []string{"done", "step", "merge"} {
		if _, err := r.commandIn("A", how, "", "x"); err == nil {
			t.Error(how, "was taken in a talk")
		}
	}
	r.answers("A", "Red is louder. I'd take blue.")
	waitFor(t, "the answer", func() bool { return r.todo("A").Talking == nil })
	a := r.todo("A")
	if a.Skipped == "" || a.Answer != "" || r.kinds("A") != "added started asked said replied" {
		t.Fatalf("%s %+v", r.kinds("A"), a)
	}
	th := a.forApp()
	if len(th.Thread) != 3 || th.Thread[0].Kind != evAsked || th.Thread[0].Text != "" || th.Thread[2].Text != "Red is louder. I'd take blue." || len(th.Events) != 3 {
		t.Fatalf("%+v\n%+v", th.Thread, th.Events)
	}
	pushMu.Lock()
	if s := strings.Join(pushes, "|"); s != "one: Claude answers" {
		t.Error("the notifications of a talk:", s)
	}
	pushMu.Unlock()
	r.c.mu.Lock()
	for _, n := range r.c.meta.News {
		if n.What == newsAnswered {
			t.Error("the project's chat takes a talk for the answer")
		}
	}
	r.c.mu.Unlock()

	// The question is another one after it.
	r.ask("A", "I like neither", "t2")
	if _, err := r.commandIn("A", "blocked", "", "No question"); err == nil {
		t.Error("a report without a question")
	}
	if _, err := r.commandIn("A", "blocked", "", "Then green.\n\nLight or dark green?\n\n- → Light\n- → Dark"); err != nil {
		t.Fatal(err)
	}
	r.answers("A", "I've looked for others.")
	waitFor(t, "another question", func() bool { return strings.HasPrefix(r.todo("A").Skipped, "Then green.") })
	th = r.todo("A").forApp()
	if k := th.Thread; len(k) != 6 || !strings.Contains(k[0].Text, "Blue or red?") || k[5].Kind != evAsked || k[5].Text != "" || th.Replies[0] != "Light" {
		t.Fatalf("%+v", k)
	}

	// The decision, in words: it goes on in its session, next, with the user's words once in the history.
	r.ask("A", "Then the light one, go", "t3")
	if _, err := r.commandIn("A", "go", "", ""); err != nil {
		t.Fatal(err)
	}
	r.answers("A", "I'll make it light green.")
	waitFor(t, "answered", func() bool { a := r.todo("A"); return a.Skipped == "" && a.Answer == "Then the light one, go" })
	r.want("B|B,A|true")
	if n := strings.Count(r.kinds("A"), evAnswered); n != 1 || strings.Count(r.kinds("A"), evSaid) != 2 {
		t.Fatal(r.kinds("A"))
	}
	r.c.mu.Lock()
	said := string(mustJSON(r.c.taskComments(r.c.anyTask("A"))))
	r.c.mu.Unlock()
	if !strings.Contains(said, `"by":{"kind":"user"},"kind":"say","text":"Then the light one, go","decided":true`) || strings.Contains(said, auUnknown) {
		t.Fatal("the decision isn't signed as the user's: ", said)
	}
	r.report("done", "did B")
	r.want("A|A|true")
	if r.at() != room || room.meta.ReadOnly {
		t.Fatal("not its session, or it can't write")
	}
	r.got("they have decided")
	r.report("done", "did A")
	waitFor(t, "done", func() bool { return r.todo("A").Done > 0 })
	if a := r.todo("A"); a.Talked || a.Talking != nil {
		t.Fatalf("%+v", a)
	}
}

// About a finished task, a question leaves it done; more work takes it up again.
func TestTalkDone(t *testing.T) {
	r := newAutoRig(t)
	r.held("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")
	r.report("done", "did A")
	r.want("||true")
	r.ask("A", "Where is it?", "t1")
	if _, err := r.commandIn("A", "blocked", "", "What?"); err == nil {
		t.Error("a finished task asks")
	}
	r.answers("A", "In the menu.")
	waitFor(t, "the answer", func() bool { return r.todo("A").Talking == nil })
	if a := r.todo("A"); a.Done == 0 || a.Result != "did A" {
		t.Fatalf("%+v", a)
	}
	r.ask("A", "Make it blue", "t2")
	r.commandIn("A", "go", "", "")
	r.answers("A", "Yes.")
	r.want("A|A|true")
	r.got("They want more done")
}

// A ready answer tapped while the agent still answers a question: the task waits for the end of that, then goes on.
func TestTalkAndAnswer(t *testing.T) {
	r := newAutoRig(t)
	r.held("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")
	r.report("blocked", "Blue or red?")
	r.want("|A!|true")
	r.ask("A", "Why?", "t1")
	r.call("POST", "answertodo", map[string]any{"id": "A", "text": "Blue"})
	r.c.autoStep()
	if s := r.state(); s != "|A|true" {
		t.Fatal(s)
	}
	r.answers("A", "Because.")
	r.want("A|A|true")
	if k := r.kinds("A"); k != "added started asked said answered replied started" {
		t.Fatal(k)
	}
}

// What it says next to a word during the work is its answer on the page.
func TestReplyAtWork(t *testing.T) {
	r := newAutoRig(t)
	r.held("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")
	r.call("POST", "saytodo", map[string]any{"id": "A", "text": "How long?", "client_id": "w1"})
	for _, s := range []string{"An hour.", "Now the tests."} {
		r.line(`{"type":"assistant","message":{"id":"m` + newUUID() + `","content":[{"type":"text","text":"` + s + `"}]}}`)
	}
	waitFor(t, "the answer", func() bool { return strings.HasSuffix(r.kinds("A"), "answered replied") })
	if th := r.todo("A").forApp().Thread; len(th) != 2 || th[1].Text != "An hour." {
		t.Fatalf("%+v", th)
	}
}

// The agent breaks off: said on the page, and the task waits as before. A restart in the middle asks again.
func TestTalkLost(t *testing.T) {
	r := newAutoRig(t)
	r.held("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")
	r.report("blocked", "Blue or red?")
	r.want("|A!|true")
	r.ask("A", "Why?", "t1")
	r.lineIn(r.talkIn("A"), `{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["It broke"]}`)
	waitFor(t, "no answer", func() bool { return r.todo("A").Talking == nil })
	if a := r.todo("A"); a.Skipped == "" || !strings.HasSuffix(r.kinds("A"), "said silent") {
		t.Fatal(r.kinds("A"))
	}
	r.ask("A", "And now?", "t2")
	room := r.talkIn("A")
	room.mu.Lock()
	room.proc.stop() // the server's end
	room.proc = nil
	room.queued = nil
	room.setStatus("idle", "")
	room.mu.Unlock()
	was, _ := os.ReadFile(r.sent)
	resumeTalks()
	waitFor(t, "asked again", func() bool {
		data, _ := os.ReadFile(r.sent)
		return strings.Count(string(data), "And now?") > strings.Count(string(was), "And now?")
	})
	r.answers("A", "Now too.")
	waitFor(t, "the answer", func() bool { return strings.HasSuffix(r.kinds("A"), "said replied") })
	time.Sleep(20 * time.Millisecond)
	if s := r.state(); s != "|A!|true" {
		t.Fatal(s)
	}
}
