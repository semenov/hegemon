package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPermitSame(t *testing.T) {
	step := func(dir, cwd, command, what string) Permit {
		return Permit{Tool: "Bash", Input: mustJSON(map[string]string{"command": command, "description": what}), Cwd: cwd, Dir: dir}
	}
	a := step("/c/p-1", "/c/p-1", "cd /c/p-1/ios && make x", "Build")
	for _, k := range []struct {
		p    Permit
		want bool
	}{
		{step("/c/p-1", "", "cd /c/p-1/ios && make x\n", "Build it"), true},
		{step("/c/p-2", "/c/p-2", "cd /c/p-2/ios && make x", ""), true},
		{step("/c/p-2", "/c/p-2", "cd /c/p-1/ios && make x", ""), false}, // now another task's copy
		{step("/c/p-1", "/c/p-1", "cd /c/p-1/ios && make x && rm -rf y", ""), false},
		{step("/c/p-1", "/tmp", "cd /c/p-1/ios && make x", ""), false},
	} {
		if a.sameWhere(k.p) != k.want {
			t.Errorf("%+v: %v", k.p, !k.want)
		}
	}
	if s := (Permit{Dir: "/d/p"}).in("ls /d/p /d/p/a /d/p-old /d/p2 '/d/p'", "/c/p-1"); s != "ls /c/p-1 /c/p-1/a /d/p-old /d/p2 '/c/p-1'" {
		t.Error(s)
	}
	for _, k := range []struct {
		say  string
		talk int
		want string
	}{
		{"Разрешить", talkAsks, permitAllowed}, {"Да, разрешаю.", talkAsks, permitAllowed}, {"да", talkNone, permitAllowed}, {"Да", talkSome, ""},
		{"да, ставь", talkSome, permitAllowed}, {"Да, ставь!", talkAsks, ""}, {"ok, run it", talkNone, permitAllowed}, {"go ahead", talkSome, ""},
		{"да, ставь?", talkNone, ""}, {"не ставь", talkNone, ""}, {"ставь, если готово", talkNone, ""}, {"да, ставь\nно потом", talkNone, ""}, {"это всё", talkNone, ""},
		{"Allow\n\nand here's the key", talkNone, permitAllowed}, {"Отклонить", talkAsks, permitDenied}, {"нет", talkSome, ""}, {"нет", talkNone, permitDenied},
		{"Да, но сначала влей", talkNone, ""}, {"Разрешить, если это не навсегда", talkNone, ""}, {"", talkNone, ""},
	} {
		if got := permitWord(k.say, k.talk); got != k.want {
			t.Errorf("%q: %q", k.say, got)
		}
	}
}

// The agent hears at once which parts its report has, so that it needn't go back for them.
func TestPermitTold(t *testing.T) {
	p := Permit{Agent: "Antigravity", State: permitOpen, Tool: "Bash", Input: mustJSON(map[string]string{"command": "make deploy"})}
	if s := permitTold(p, permitOpen, "make deploy"); !strings.Contains(s, "happened: <") || !strings.Contains(s, "then: <") || !strings.Contains(s, "lunokod task blocked") {
		t.Error(s)
	}
}

func TestPermitReport(t *testing.T) {
	long := "cat <<'EOF' > a.py\n" + strings.Repeat("print('```')\n", 2000) + "EOF"
	for _, k := range []struct {
		t     Todo
		words string
		has   []string
	}{
		{Todo{Text: "Поставь на телефон", Agreed: "да, ставь", Permits: []Permit{{Agent: "Antigravity", State: permitOpen, Tool: "Bash", Input: mustJSON(map[string]string{"command": "cd /p/ios && xcodebuild -x `id`", "description": "Build it"})}}},
			"Нужна сборка.\n\nСобрать?\n\n- → Да", []string{"Нужна сборка.", "самого Antigravity", "```sh\ncd /p/ios && xcodebuild -x `id`\n```", "«да, ставь»", "один раз выполнить `xcodebuild -x 'id'`?"}},
		{Todo{Text: "Install it", Permits: []Permit{{Agent: "Antigravity", State: permitOpen, Tool: "Bash", Input: mustJSON(map[string]string{"command": long})},
			{Agent: "Antigravity", State: permitOpen, Tool: "Edit", Input: mustJSON(map[string]string{"file_path": "/tmp/a", "old_string": "x\ny", "new_string": "z"})},
			{Agent: "Antigravity", State: permitDenied, Tool: "Bash", Input: mustJSON(map[string]string{"command": "never"})}}},
			"", []string{"````sh\n", "left out here", "```diff\n-x\n-y\n+z\n```", "`/tmp/a`?"}},
	} {
		s := permitReport(k.t, k.words)
		body, replies := splitReplies(s)
		if !asksClearly(s) || len(replies) != 2 || permitWord(replies[0], talkSome) != permitAllowed || permitWord(replies[1], talkSome) != permitDenied || strings.Contains(body, "never") || len([]rune(s)) > maxReport {
			t.Errorf("%v\n%s", replies, clip(s, 3000))
		}
		for _, h := range k.has {
			if !strings.Contains(s, h) {
				t.Errorf("no %q in\n%s", h, clip(s, 3000))
			}
		}
	}
}

// A step that Antigravity's review leaves to the user, in a task: the task goes on without it, the user is asked with the very
// command and two buttons, and only their answer lets it through, once.
func TestAntigravityPermit(t *testing.T) {
	c, project, sent := agRig(t)
	type m = map[string]any
	steps := func(s ...m) string { return "<<<" + string(mustJSON(s)) + ">>>" }
	said := func() string { data, _ := os.ReadFile(sent); return string(data) }
	exists := func(name string) bool { _, err := os.Stat(filepath.Join(project, name)); return err == nil }
	at := func() *Todo { return c.anyTask("T-p") }
	// The stand-in does what the last steps it's sent say; the app's own words have none, so the answers bring them.
	c.mu.Lock()
	c.todos = append(c.todos, Todo{ID: "T-p", Agreed: "да, ставь на телефон", Text: "Поставь " + steps(m{"cmd": "touch one", "ask": 1}, m{"say": "never"}), Created: time.Now().UnixMilli(), Auto: true, Model: "ag:gemini-helium-high"})
	c.saveTasks()
	c.mu.Unlock()
	go c.autoStep()
	agWait(t, c, "the step noted", func() bool { return len(at().permits(permitOpen)) == 1 })
	c.mu.Lock()
	room := getChat(at().Room)
	c.mu.Unlock()
	agWait(t, room, "the word on it", func() bool { return strings.Contains(said(), "This step didn't run: touch one") && !room.busy() })
	if s := said(); strings.Contains(s, "wasn't allowed") || !strings.Contains(s, "not Lunokod, and nobody has said no") {
		t.Error("it's told of a refusal")
	}
	if _, err := c.taskCommand(room, localRequest{Cmd: "task", To: "wait"}); err == nil || !strings.Contains(err.Error(), "lunokod task blocked") {
		t.Errorf("it may wait with nobody asked: %v", err)
	}
	if out, err := c.taskCommand(room, localRequest{Cmd: "task", To: "blocked", Text: "Ставлю приложение на телефон."}); err != nil {
		t.Fatal(out, err)
	}
	go c.autoStep()
	agWait(t, c, "the question", func() bool { return at().asksPermit() })
	c.mu.Lock()
	q, replies, app := at().Skipped, strings.Join(at().Replies, "|"), string(mustJSON(c.todoList()))
	jobs := len(c.auto().Jobs)
	c.mu.Unlock()
	if !strings.Contains(q, "Ставлю приложение") || !strings.Contains(q, "```sh\ntouch one\n```") || !strings.Contains(q, "«да, ставь на телефон»") || replies != "Разрешить|Отклонить" {
		t.Errorf("%s\n%s", q, replies)
	}
	if jobs != 0 || strings.Contains(app, `"permits"`) || exists("one") {
		t.Errorf("%d jobs, ran: %v, %s", jobs, exists("one"), app)
	}

	// Nobody but the user allows it.
	for _, in := range []messageIn{{Text: "Разрешить", by: "the one that does x"}, {Text: "Go on with it", by: "the one that does x"}, {Text: "Да", inChat: true}, {Text: "Разрешить", through: true}} {
		if status, _ := answerTask(c.meta.ID, "T-p", in); status != 409 {
			t.Errorf("%+v is taken", in)
		}
	}
	c.mu.Lock()
	if !at().asksPermit() || len(at().permits(permitAllowed)) > 0 {
		t.Error("the question is gone")
	}
	c.mu.Unlock()

	// Over a restart: what's saved is enough.
	c.mu.Lock()
	kept := string(mustJSON(at().Permits))
	c.mu.Unlock()
	if !strings.Contains(kept, `"state":"open"`) || !strings.Contains(kept, "touch one") {
		t.Error(kept)
	}
	// Allow, with the steps for the stand-in under the button's word: another command first, which this yes isn't for.
	if status, resp := answerTask(c.meta.ID, "T-p", messageIn{Text: "Разрешить\n\n" + steps(m{"cmd": "touch one", "ask": 1}, m{"cmd": "touch one two", "ask": 1})}); status != 200 {
		t.Fatal(resp)
	}
	agWait(t, c, "the other one noted", func() bool { return exists("one") && len(at().permits(permitOpen)) == 1 })
	if s := said(); !strings.Contains(s, "The user has pressed Allow for a step of yours") {
		t.Error("it isn't told of the yes")
	}
	agWait(t, c, "the yes used up", func() bool { return len(at().permits(permitAllowed)) == 0 })
	if exists("two") {
		t.Error("a yes to one step let another through")
	}
	// It stops without a report: nudged once, then the user is asked all the same.
	for range 200 {
		c.mu.Lock()
		asks := at().asksPermit()
		c.mu.Unlock()
		if asks {
			break
		}
		room.mu.Lock()
		if !room.busy() {
			room.lastUse = time.Now().Add(-time.Hour)
		}
		room.mu.Unlock()
		c.autoStep()
		time.Sleep(50 * time.Millisecond)
	}
	c.mu.Lock()
	if !at().asksPermit() || !strings.Contains(at().Skipped, "touch one two") || at().Failed {
		t.Fatalf("the user isn't asked: %+v", at())
	}
	c.mu.Unlock()
	// No: it stays so, also when the agent tries again.
	if status, resp := answerTask(c.meta.ID, "T-p", messageIn{Text: "Отклонить\n\n" + steps(m{"cmd": "touch one two", "ask": 1})}); status != 200 {
		t.Fatal(resp)
	}
	agWait(t, room, "the no passed on", func() bool { return strings.Contains(said(), "The user has said no to this very step") })
	c.mu.Lock()
	if exists("two") || len(at().permits(permitOpen)) > 0 || !strings.Contains(string(mustJSON(at().permits(permitDenied))), "touch one two") {
		t.Errorf("after the no: %+v", at().Permits)
	}
	c.mu.Unlock()
	if _, err := os.Stat(filepath.Join(project, "one")); err != nil {
		t.Error(err)
	}
}

// Two tasks in one session: the step noted with the first is asked about with the one that's reported.
func TestPermitTogether(t *testing.T) {
	emptyState(t)
	c := testChat(t, newUUID())
	c.mu.Lock()
	defer c.mu.Unlock()
	c.todos = []Todo{{ID: "A", Text: "one", Running: true, Permits: []Permit{{Agent: "Antigravity", Tool: "Bash", State: permitOpen, Input: mustJSON(map[string]string{"command": "make x"})}}},
		{ID: "B", Text: "two", Running: true}}
	c.setAuto(func(a *Auto) { a.Jobs = []Job{{Task: "A", Sent: true}, {Task: "B", Lead: "A", Sent: true}} })
	c.taskOver(Job{Task: "B", Lead: "A", Report: "blocked"}, "", "What for")
	if b := c.todos[1]; !b.asksPermit() || !strings.Contains(b.Skipped, "make x") || len(c.todos[0].Permits) != 0 {
		t.Errorf("%+v", c.todos)
	}
}
