package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// The rules go once; a compact, a new session or other rules bring them whole again.
func TestRulesOnce(t *testing.T) {
	focusSetup(t)
	c := addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	c.mu.Lock()
	defer c.mu.Unlock()
	rules := "- all the rules\n- of a task"
	n := 0
	send := func(rules string) string {
		n++
		in := messageIn{note: "Go on.\n\n" + rules + "\n\nthe end", rules: rules}
		c.withRules(&in)
		id := fmt.Sprintf("u-%d", n)
		c.put(&Item{ID: id, Kind: "user", State: "sent"})
		c.gaveRules(in, id)
		return in.note
	}
	works := func() { c.put(&Item{ID: fmt.Sprintf("t-%d", n), Kind: "tool"}) }
	whole := func(what, note string, want bool) {
		t.Helper()
		if strings.Contains(note, rules) != want || strings.Contains(note, sameRules) == want || !strings.HasPrefix(note, "Go on.") || !strings.HasSuffix(note, "the end") {
			t.Fatalf("%s: %q", what, note)
		}
	}
	whole("the first", send(rules), true)
	whole("cut off before it did anything", send(rules), true)
	works()
	whole("the second", send(rules), false)
	whole("the third", send(rules), false)
	works()
	c.forgets()
	whole("after a compact", send(rules), true)
	works()
	if s := send("others"); !strings.Contains(s, "others") {
		t.Fatal(s)
	}
	works()
	whole("the first ones after others", send(rules), true)
	works()
	c.gaveRules(messageIn{}, c.meta.RulesIn)
	whole("the message was sent again without them", send(rules), true)
}

// In the queue: asked to go on, the task's session gets a line; after Claude's own compact the rules whole.
func TestNudgeWithoutRules(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	r.got("do A")
	const rule = "Log the main steps as you take them"
	count := func() (rules, same int) {
		return strings.Count(r.sentText(), rule), strings.Count(r.sentText(), "word for word, and all of them hold")
	}
	if n, _ := count(); n != 1 {
		t.Fatal("begun with the rules", n)
	}
	nudge := func(rules, same int) {
		t.Helper()
		r.line(cutText)
		r.line(turnDone)
		r.quiet()
		waitFor(t, "a nudge", func() bool { a, b := count(); return a+b == rules+same })
		if a, b := count(); a != rules || b != same {
			t.Fatalf("whole %d, a line %d; want %d, %d", a, b, rules, same)
		}
		waitFor(t, "it to be at work", r.busy)
	}
	nudge(1, 1)
	r.line(boundary)
	nudge(2, 1)
}

func TestReminderSplit(t *testing.T) {
	for _, s := range []string{"", "short", strings.Repeat("строка правил\n", 1900), strings.Repeat("я", 20_000), strings.Repeat("a line of the text\n", 6000) + "THE END"} {
		parts := reminderSplit(s)
		if len(parts) > reminderParts || len(parts) == 0 && s != "" {
			t.Fatal(len(parts))
		}
		for _, p := range parts {
			if utf8.RuneCountInString(p) > reminderPart-200 {
				t.Fatal("too long for a hook")
			}
		}
		bare := func(s string) string { return strings.ReplaceAll(s, "\n", "") }
		if all := bare(strings.Join(parts, "")); utf8.RuneCountInString(s) < 30_000 && all != bare(s) || strings.HasSuffix(s, "THE END") != strings.HasSuffix(all, "THE END") {
			t.Fatal("lost some")
		}
	}
}

// What a hook asks for after a compact: the task and its rules, while it's being done.
func TestReminderForClaude(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	room := r.at()
	all := ""
	for n := range reminderParts {
		out, err := handleLocal(localRequest{Cmd: "rules", Chat: room.meta.ID, Key: fmt.Sprint(n + 1)})
		if err != nil {
			t.Fatal(err)
		}
		all += out
	}
	if !strings.Contains(all, "do A") || !strings.Contains(all, "hegemon task blocked") || !strings.Contains(all, "part 1 of ") {
		t.Fatal(all)
	}
	if out, _ := handleLocal(localRequest{Cmd: "rules", Chat: r.c.meta.ID, Key: "1"}); out != "" {
		t.Fatal("the project's chat has no task", out)
	}
}

func TestRoomSettings(t *testing.T) {
	was := testCommand
	testCommand = "/tmp/hegemon"
	defer func() { testCommand = was }()
	for _, task := range []bool{true, false} {
		var s struct {
			Window     int   `json:"autoCompactWindow"`
			Skills     *bool `json:"syncClaudeAiSkills"`
			Connectors bool  `json:"disableClaudeAiConnectors"`
			Hooks      map[string][]struct {
				Matcher string           `json:"matcher"`
				Hooks   []map[string]any `json:"hooks"`
			} `json:"hooks"`
		}
		if err := json.Unmarshal([]byte(claudeSettings("Russian", task)), &s); err != nil {
			t.Fatal(err)
		}
		start := s.Hooks["SessionStart"]
		if task && (s.Window != 283_000 || s.Skills == nil || *s.Skills || !s.Connectors || len(start) != 1 || start[0].Matcher != "compact" || len(start[0].Hooks) != reminderParts) ||
			!task && (s.Window != 0 || s.Skills != nil || s.Connectors || len(start) != 0) {
			t.Fatalf("%v: %+v", task, s)
		}
	}
}

// applyChanges makes the list anew the way its reader would: the tasks not finished, in order.
func applyChanges(was []listLine, changes string) []string {
	text := map[string]string{}
	var order []string
	for _, l := range was {
		if l.inOrder() || l.key == moreKey {
			order, text[l.key] = append(order, l.key), l.text
		}
	}
	drop := func(k string) { order = slices.DeleteFunc(order, func(o string) bool { return o == k }) }
	for _, l := range strings.Split(changes, "\n") {
		switch gone, isGone := strings.CutPrefix(l, goneWord); {
		case isGone:
			for _, k := range strings.Split(gone, ", ") {
				drop(k)
			}
		case strings.HasPrefix(l, orderWord):
			more := slices.Contains(order, moreKey)
			if order = strings.Split(strings.TrimPrefix(l, orderWord), ", "); more {
				order = append(order, moreKey)
			}
		case l == noMore:
			drop(moreKey)
		case keyOf(l) != "":
			x := listLine{keyOf(l), l}
			if x.over() {
				drop(x.key)
				continue
			}
			if text[x.key] = l; !slices.Contains(order, x.key) {
				order = append(order, x.key)
			}
		}
	}
	var out []string
	more := ""
	for _, k := range order {
		if k == moreKey {
			more = text[k]
			continue
		}
		out = append(out, text[k])
	}
	if more != "" {
		out = append(out, more)
	}
	return out
}

// Whatever happens to a list, the changes lead from the one told before to the one of now.
func TestListChanges(t *testing.T) {
	rnd := rand.New(rand.NewSource(7))
	states := []string{"next", "being done now (merging)", "needs the user", "next (moved by you: first)", "waits for shop"}
	n, short := 0, 0
	task := func() string {
		n++
		return fmt.Sprintf("- %s: hgm-%06d \"Task: %d\"", states[rnd.Intn(len(states))], n, n)
	}
	for range 3000 {
		var was []string
		for range 1 + rnd.Intn(12) {
			was = append(was, task())
		}
		now, done := slices.Clone(was), []string{}
		for range 1 + rnd.Intn(4) {
			switch i := rnd.Intn(max(1, len(now))); {
			case len(now) == 0 || rnd.Intn(5) == 0:
				now = slices.Insert(now, i, task())
			case rnd.Intn(4) == 0:
				_, rest, _ := strings.Cut(now[i], ": ")
				done = append(done, "- "+[]string{"done", "cancelled"}[rnd.Intn(2)]+": "+rest+": what came of it")
				now = slices.Delete(now, i, i+1)
			case rnd.Intn(3) == 0:
				l := now[i]
				now = slices.Delete(now, i, i+1)
				now = slices.Insert(now, rnd.Intn(len(now)+1), l)
			default:
				_, rest, _ := strings.Cut(now[i], ": ")
				now[i] = "- " + states[rnd.Intn(len(states))] + ": " + rest
			}
		}
		for _, l := range []*[]string{&was, &now} {
			if rnd.Intn(2) == 0 {
				*l = append(*l, fmt.Sprintf("- and %d more waiting", 1+rnd.Intn(3)))
			}
		}
		was = append(was, `- done: hgm-aaaaaa "Old": long ago`)
		news := rnd.Intn(2) == 0
		changes := listSince(strings.Join(was, "\n"), strings.Join(append(slices.Clone(now), done...), "\n"), news)
		if changes == "" {
			continue
		}
		short++
		old, _ := readList(strings.Join(was, "\n"))
		if got := applyChanges(old, changes); !slices.Equal(got, now) {
			t.Fatalf("was\n%s\n\nnow\n%s\n\nchanges\n%s\n\ngot\n%s", strings.Join(was, "\n"), strings.Join(now, "\n"), changes, strings.Join(got, "\n"))
		}
		for _, l := range done {
			if !strings.Contains(changes, l) && !(news && strings.HasPrefix(l, "- done")) {
				t.Fatal("not told of", l)
			}
		}
	}
	if short < 1000 {
		t.Fatal("the whole list nearly always", short)
	}
}

// The chat: the whole list first, then the changes, and all of it again after a compact or once it's on hold.
func TestTasksNoteChanges(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "auto", map[string]any{"on": false})
	r.add("A", "B", "C", "D")
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	r.c.setAuto(func(a *Auto) { a.Paused, a.On = false, true })
	note := func() string {
		n, text := r.c.tasksNote()
		r.c.meta.TasksTold = text
		return n
	}
	if s := note(); strings.Count(s, "- next") != 4 {
		t.Fatal(s)
	}
	r.c.todos[1].Failed = true
	s := note()
	if !strings.Contains(s, "What has changed") || strings.Count(s, ` "do `) != 1 || !strings.Contains(s, "- failed, waits to be started again: "+r.c.todos[1].Key) {
		t.Fatal(s)
	}
	if s := note(); s != "" {
		t.Fatal("nothing new", s)
	}
	r.c.forgets()
	if s := note(); !strings.Contains(s, "The project's tasks now") || strings.Count(s, ` "do `) != 4 {
		t.Fatal(s)
	}
	r.c.meta.TaskRules = "careful"
	if s := note(); !strings.Contains(s, "careful") || strings.Count(s, ` "do `) != 4 {
		t.Fatal(s)
	}
	r.c.todos[1].Failed = false
	if s := note(); strings.Contains(s, "careful") || strings.Count(s, ` "do `) != 1 {
		t.Fatal(s)
	}
	r.c.setAuto(func(a *Auto) { a.Paused = true })
	if s := note(); !strings.Contains(s, "on hold") || strings.Count(s, ` "do `) != 4 {
		t.Fatal(s)
	}
}
