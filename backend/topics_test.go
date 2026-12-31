package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// topicRig: as focusSetup, with no topics but the test's own, and no real model asked for a title.
func topicRig(t *testing.T) (sent string) {
	sent = focusSetup(t)
	was := askTopicTitle
	askTopicTitle = func(string, string) (string, error) { return "Named by a model", nil }
	t.Cleanup(func() {
		for _, c := range allTopics() {
			c.mu.Lock()
			c.deleted, c.down = true, true
			if c.proc != nil {
				c.proc.stop()
			}
			if c.saveTimer != nil {
				c.saveTimer.Stop()
			}
			c.file.flush()
			c.mu.Unlock()
		}
		chatsMu.Lock()
		topics, topicRows = map[string]*Chat{}, map[string]topicRow{}
		chatsMu.Unlock()
		askTopicTitle = was
	})
	return sent
}

func newTopic(t *testing.T, body map[string]any) *Chat {
	t.Helper()
	status, resp := callAPI(rpcRequest{Method: "POST", Path: "/api/topics", Body: mustJSON(body)})
	s, ok := resp.(wireRow)
	if status != 200 || !ok {
		t.Fatalf("%d %v", status, resp)
	}
	return getChat(s.ID)
}

// rest ends the turn the stand-in never answers.
func (c *Chat) rest() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.queued = nil
	c.setStatus("idle", "")
	c.meta.Started = true
}

func toldIn(t *testing.T, sent, what string) {
	t.Helper()
	waitFor(t, "told: "+what, func() bool {
		data, _ := os.ReadFile(sent)
		return strings.Contains(string(data), what)
	})
}

func TestTopic(t *testing.T) {
	sent := topicRig(t)
	addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	c := newTopic(t, map[string]any{"text": "what is BBR", "client_id": "k1"})
	if !c.isTopic() || c.name() != "What is BBR" || !isDir(c.projectDir()) || inFolder(c.projectDir(), conf().ProjectsDir) {
		t.Fatalf("%q in %s", c.name(), c.projectDir())
	}
	toldIn(t, sent, "what is BBR")
	if again := newTopic(t, map[string]any{"text": "what is BBR", "client_id": "k1"}); again != c {
		t.Fatal("the same request made another topic")
	}
	// Nothing that goes over the projects sees it, an older app neither.
	if len(allChats()) != 1 || len(summaries()) != 1 || len(listProjects()) != 2 || chatOf(c.meta.Project) != nil {
		t.Fatal("it's among the projects")
	}
	l := listNow()
	var whole struct{ Chats, Topics []Summary }
	json.Unmarshal(l.whole(), &whole)
	if len(whole.Chats) != 1 || len(whole.Topics) != 1 || whole.Topics[0].Title != "What is BBR" {
		t.Fatalf("%+v", whole)
	}
	c.mu.Lock()
	rules, note, needs := c.ownPrompt(), func() string { n, _ := c.tasksNote(); return n }(), c.needsNote()
	c.meta.PromptRev = 1 // whatever comes later about tasks isn't for it
	needs = needs || c.needsNote() && strings.Contains(c.promptNote(), "hegemon task")
	c.meta.PromptRev = promptRev
	c.mu.Unlock()
	if strings.Contains(rules, "hegemon task") || !strings.Contains(rules, "This is a topic") || !strings.Contains(rules, "hegemon handoff") || note != "" || needs {
		t.Fatalf("%s\n%q %v", rules, note, needs)
	}
	for _, r := range []localRequest{{Cmd: "task", To: "add", Text: "x"}, {Cmd: "task", To: "list"}, {Cmd: "handoff", New: true, Text: "x"}, {Cmd: "parallel"}, {Cmd: "topic", To: "one", Text: "project"}, {Cmd: "topic", To: "../x", Text: "project"}} {
		r.Chat = c.meta.ID
		if out, err := handleLocal(r); err == nil {
			t.Errorf("%+v: %s", r, out)
		}
	}
	for _, what := range []string{"todos", "auto", "archive", "pin", "rename"} {
		if status, _ := callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + c.meta.ID + "/" + what, Body: json.RawMessage(`{}`)}); status != 409 {
			t.Errorf("%s: %d", what, status)
		}
	}
	if status, _ := callAPI(rpcRequest{Method: "PATCH", Path: "/api/chats/" + c.meta.ID, Body: json.RawMessage(`{"title":"Congestion"}`)}); status != 200 || c.name() != "Congestion" {
		t.Fatal("not renamed")
	}
	if c.idleAfter(idleFor) != topicIdle || getChat("aaaaaaaa-2222-4333-8444-555555555555").idleAfter(idleFor) != idleFor {
		t.Fatal("when its agent is stopped")
	}
}

func TestTopicTitle(t *testing.T) {
	for text, want := range map[string]string{
		"что такое BBR?":        "Что такое BBR?",
		"  first line.\nsecond": "First line",
		"":                      "New topic",
		"Почему у меня на роутере пропадает интернет каждый вечер после восьми": "Почему у меня на роутере пропадает интернет…",
	} {
		if got := topicTitle(text); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
	for s, want := range map[string]string{"\"Роутер и вечер.\"\n": "Роутер и вечер", "x": "", strings.Repeat("слово ", 20): ""} {
		if got, _ := goodTopicTitle(s); got != want {
			t.Errorf("%q: %q", s, got)
		}
	}
	topicRig(t)
	havingAgents(t, agentClaude)
	c := newTopic(t, map[string]any{"text": "a long question that goes on and on and doesn't fit into a row of a list"})
	waitFor(t, "a title of the model's", func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.meta.Title == "Named by a model" })
}

// Begun from a message: it has the message and what was around it; the chat it's from hears nothing.
func TestTopicFromMessage(t *testing.T) {
	sent := topicRig(t)
	a := addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	a.mu.Lock()
	for _, it := range []*Item{{ID: "u-1", Kind: "user", Text: "speed it up"}, {ID: "t-0", Kind: "tool", Tool: "Bash"}, {ID: "t-1", Kind: "text", State: "done", Text: "I turned on BBR on the server."},
		{ID: "u-2", Kind: "user", Text: "and the disk?"}, {ID: "t-2", Kind: "text", State: "done", Text: "The disk is fine."}} {
		a.put(it)
	}
	n := len(a.items)
	a.mu.Unlock()
	c := newTopic(t, map[string]any{"text": "what is it?", "about": map[string]string{"chat": a.meta.ID, "item": "t-1"}})
	toldIn(t, sent, "what is it?")
	data, _ := os.ReadFile(sent)
	got := string(data)
	at := -1
	for _, w := range []string{"the project one", "I turned on BBR", "said there before it", "speed it up", "And after it", "and the disk?", "The disk is fine", "what is it?"} {
		i := strings.Index(got, w)
		if i < at || i < 0 {
			t.Fatalf("%q isn't in its place in %s", w, got)
		}
		at = i
	}
	if len(a.items) != n || a.busy() || c.meta.TopicOf != "one" || c.items[0].Chat != a.meta.ID || c.items[0].Summary != "I turned on BBR on the server." {
		t.Fatalf("%+v", c.items[0])
	}
	p := newTopic(t, map[string]any{"text": "why that?", "about": map[string]string{"chat": a.meta.ID, "item": "t-1", "part": "turned on BBR"}})
	if toldIn(t, sent, "marked this part"); p.items[0].Summary != "turned on BBR" {
		t.Fatalf("%+v", p.items[0])
	}
	for _, about := range []topicAbout{{Chat: "nope", Item: "t-1"}, {Chat: a.meta.ID, Item: "nope"}, {Chat: c.meta.ID, Item: c.items[1].ID}} {
		if status, _ := createTopic(mustJSON(map[string]any{"text": "x", "about": about})); status != 404 {
			t.Errorf("%+v: %d", about, status)
		}
	}
}

func TestTopicPassedOn(t *testing.T) {
	sent := topicRig(t)
	c := newTopic(t, map[string]any{"text": "the site is slow"})
	c.rest()
	if _, err := handleLocal(localRequest{Cmd: "handoff", Chat: c.meta.ID, To: "nope", Text: "x"}); err == nil {
		t.Fatal("no such project, and it went")
	}
	for range 2 { // "two" has no chat yet
		if _, err := handleLocal(localRequest{Cmd: "handoff", Chat: c.meta.ID, To: "two", Text: "turn on compression"}); err != nil {
			t.Fatal(err)
		}
	}
	b := chatOf("two")
	if b == nil || b.items[0].Text != "turn on compression" || b.items[0].From != "From the topic The site is slow" || russian(b.items[0].From) != "Из темы «The site is slow»" {
		t.Fatalf("%+v", b)
	}
	if it := c.items[len(c.items)-1]; it.Chat != b.meta.ID || it.Text != "Passed on to two" {
		t.Fatalf("%+v", it)
	}
	if len(linksWhere(func(*Link) bool { return true })) != 0 {
		t.Fatal("it waits for what comes of it")
	}
	toldIn(t, sent, "asked to pass it on here")
}

// A topic becomes a project as the turn ends, and stays one after a restart.
func TestTopicBecomesProject(t *testing.T) {
	topicRig(t)
	c := newTopic(t, map[string]any{"text": "track my books"})
	id, from := c.meta.ID, c.projectDir()
	write(t, filepath.Join(from, "NOTES.md"), "found out")
	c.mu.Lock()
	c.writeLocked()
	c.mu.Unlock()
	if _, err := handleLocal(localRequest{Cmd: "topic", Chat: id, To: "books", Text: "project"}); err != nil {
		t.Fatal(err)
	}
	c.becomeProject()
	if !c.isTopic() || !isDir(from) {
		t.Fatal("moved under an agent at work")
	}
	c.rest()
	c.becomeProject()
	to := filepath.Join(conf().ProjectsDir, "books")
	if c.isTopic() || chatOf("books") != c || getChat(id) != c || len(allTopics()) != 0 || there(from) || !isFile(filepath.Join(to, "NOTES.md")) {
		t.Fatalf("%+v", c.items[len(c.items)-1])
	}
	if gitThere() && !there(filepath.Join(to, ".git")) {
		if s, _ := git(to, "config", "user.email"); s != "" {
			t.Fatal("no git")
		}
	}
	if there(filepath.Join(topicsDir(), id+".json")) || !isFile(filepath.Join(chatsDir(), id+".json")) {
		t.Fatal("saved in the wrong place")
	}
	c.mu.Lock()
	note := c.promptNote()
	moved := c.movedWord()
	c.mu.Unlock()
	if !strings.Contains(note, "hegemon task add") || !strings.Contains(note, "belongs to one project") || !strings.Contains(moved, "has become a project") {
		t.Fatalf("%s\n%s", note, moved)
	}
	// A name taken meanwhile: it stays a topic, and says so.
	d := newTopic(t, map[string]any{"text": "another"})
	d.rest()
	d.mu.Lock()
	d.meta.Becomes = "books"
	d.mu.Unlock()
	d.becomeProject()
	if it := d.items[len(d.items)-1]; !d.isTopic() || it.State != "error" || d.meta.Becomes != "" || !isDir(d.projectDir()) {
		t.Fatalf("%+v", it)
	}
}

func TestTopicDeleted(t *testing.T) {
	topicRig(t)
	c := newTopic(t, map[string]any{"text": "one thing"})
	c.rest()
	c.mu.Lock()
	c.writeLocked()
	dir := c.projectDir()
	c.mu.Unlock()
	if status, resp := callAPI(rpcRequest{Method: "DELETE", Path: "/api/chats/" + c.meta.ID}); status != 200 {
		t.Fatal(resp)
	}
	if there(dir) || getChat(c.meta.ID) != nil || there(filepath.Join(topicsDir(), c.meta.ID+".json")) || !isFile(filepath.Join(deletedDir(), c.meta.ID+".json")) {
		t.Fatal("something of it is left, or its conversation is gone")
	}
	if err := trashable(topicsRoot()); err == nil {
		t.Fatal("all topics can go to the Trash at once")
	}
}

// Old topics leave the list and the memory; search finds them, by what was said too, and one opened is there whole.
func TestOldTopics(t *testing.T) {
	topicRig(t)
	c := newTopic(t, map[string]any{"text": "How does congestion control work"})
	young := newTopic(t, map[string]any{"text": "Borscht recipe"})
	c.rest()
	c.mu.Lock()
	c.proc.stop()
	c.proc = nil
	c.put(&Item{ID: "t-1", Kind: "text", State: "done", Text: "Google's BBR measures the bandwidth."})
	c.meta.Updated = time.Now().Add(-topicShown - time.Hour)
	c.lastUse = time.Now().Add(-time.Hour)
	c.meta.ReadAt = time.Now().UnixMilli()
	c.mu.Unlock()
	c.asked = time.Time{}
	if rows, older := topicList(); len(rows) != 1 || older != 1 || rows[0].ID != young.meta.ID {
		t.Fatalf("%d rows, %d older", len(rows), older)
	}
	if !restRoom(c) || restRoom(young) || len(allTopics()) != 1 {
		t.Fatal("what leaves the memory")
	}
	check := func() {
		t.Helper()
		if rows, older := topicList(); len(rows) != 1 || older != 1 {
			t.Fatalf("%d rows, %d older", len(rows), older)
		}
		for q, n := range map[string]int{"bbr": 1, "congest": 1, "gestion": 0, "recipe": 1, "control bbr": 1, "bbr recipe": 0, " ": 0} {
			if got := findTopics(q); len(got) != n {
				t.Errorf("%q: %d", q, len(got))
			}
		}
	}
	check()
	young.mu.Lock()
	young.writeLocked()
	young.mu.Unlock()
	chatsMu.Lock()
	topics, topicRows = map[string]*Chat{}, map[string]topicRow{}
	chatsMu.Unlock()
	readTopics() // a restart
	check()
	if back := getChat(c.meta.ID); back == nil || back.item("t-1") == nil {
		t.Fatal("not read again")
	}
	if len(topicRows) != 0 {
		t.Fatal("twice")
	}
	check()
}
