package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestAtOnceBefore(t *testing.T) {
	for in, want := range map[string]int{`{"two":true,"jobs":[]}`: 2, `{"two":false}`: 1, `{}`: 1, `{"at_once":3,"two":true}`: 3, `{"at_once":99}`: maxTurns, `{"at_once":1,"two":true}`: 1} {
		var a Auto
		if err := json.Unmarshal([]byte(in), &a); err != nil || a.AtOnce != want {
			t.Errorf("%s: %d, %v", in, a.AtOnce, err)
		}
	}
}

func (r *autoRig) atOnce() (int, bool) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.c.auto().AtOnce, r.c.auto().Two
}

func TestThreeAtOnce(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	for _, n := range []int{0, maxTurns + 1} {
		if r.call("POST", "auto", map[string]any{"at_once": n}) == 200 {
			t.Fatal(n, "was taken")
		}
	}
	if r.call("POST", "auto", map[string]any{"at_once": 3}) != 200 {
		t.Fatal("not set")
	}
	r.add("A", "B", "C", "D")
	r.doing("A", "B", "C")
	r.got("Up to 3 are done at once")
	dirs := []string{r.room("A").projectDir(), r.room("B").projectDir(), r.room("C").projectDir()}
	slices.Sort(dirs)
	if len(slices.Compact(slices.Clone(dirs))) != 3 {
		t.Fatal(dirs)
	}
	// They get the turn in the order they asked.
	r.mustSay("B", "merge", "", "your turn")
	r.mustSay("C", "merge", "", "in line")
	r.mustSay("A", "merge", "", "in line")
	r.idle("C")
	r.idle("A")
	// An older app's switch: on leaves the number as it is.
	r.call("POST", "auto", map[string]any{"two": true})
	if n, two := r.atOnce(); n != 3 || !two {
		t.Fatal(n, two)
	}
	r.call("POST", "auto", map[string]any{"at_once": 2})
	r.reportIn("B", "done", "nothing to change")
	waitFor(t, "C's turn", func() bool { return r.stage("C") == mergeNow })
	if r.stage("A") != mergeWaits {
		t.Fatal("A overtook C")
	}
	r.c.mu.Lock()
	if n := r.c.doing(false); n != 2 {
		t.Fatal("D didn't wait:", n)
	}
	r.c.mu.Unlock()
	r.got("It's your turn to merge.") // else it would report before it has heard
	r.reportIn("C", "done", "nothing to change")
	r.doing("A", "D") // A has its turn
}

func parallel(chat, number, how, text string) (string, error) {
	return handleLocal(localRequest{Cmd: "parallel", Chat: chat, Key: number, To: how, Text: text})
}

func TestParallelCommand(t *testing.T) {
	r := newAutoRig(t)
	main, id := r.c.projectDir(), r.c.meta.ID
	if out, err := parallel(id, "", "", ""); err != nil || !strings.Contains(out, "one at a time") || !strings.Contains(out, "no git in the project's own folder") {
		t.Fatal(out, err)
	}
	if _, err := parallel(id, "2", "rules", "- a"); err == nil || r.c.meta.TaskRules != "" {
		t.Fatal("set without git", err)
	}
	makeRepo(t, main)
	if out, err := parallel(id, "2", "rules", "- the db: lunokod use one-db -- <command>"); err != nil || !strings.Contains(out, "Up to 2") || !strings.Contains(out, "one-db") {
		t.Fatal(out, err)
	}
	r.c.mu.Lock()
	note, _ := r.c.tasksNote()
	r.c.mu.Unlock()
	if !strings.Contains(note, "one-db") || !strings.Contains(note, "Up to 2 of them") {
		t.Fatal(note)
	}
	r.add("A")
	r.doing("A")
	r.got("one-db")
	room := r.room("A").meta.ID
	if out, err := parallel(room, "", "", ""); err != nil || !strings.Contains(out, "one-db") {
		t.Fatal("a task can't see them", err)
	}
	if _, err := parallel(room, "3", "", ""); err == nil {
		t.Fatal("a task changed the number")
	}
	if _, err := parallel(id, "1", "", ""); err != nil || r.c.meta.TaskRules == "" {
		t.Fatal("the rules went with the number", err)
	}
	if out, err := parallel(id, "", "no-rules", ""); err != nil || r.c.meta.TaskRules != "" || !strings.Contains(out, "go on as they began") {
		t.Fatal(out, err)
	}
	if _, err := parallel(id, "", "rules", strings.Repeat("x", maxRules+1)); err == nil {
		t.Fatal("rules of any length")
	}
}

// Twelve really go beside each other, each in its copy, those with two digits in their number too.
func TestTwelveAtOnce(t *testing.T) {
	r := newAutoRig(t)
	makeRepo(t, r.c.projectDir())
	if !isNumber("12") {
		t.Fatal("lunokod parallel 12 isn't taken")
	}
	if s, err := parallel(r.c.meta.ID, "12", "", ""); err != nil || !strings.Contains(s, "Up to 12 tasks") {
		t.Fatal(s, err)
	}
	ids := strings.Split("ABCDEFGHIJKLM", "")
	r.add(ids...)
	r.doing(ids[:12]...)
	used := map[string]bool{}
	for _, id := range ids[:12] {
		used[r.room(id).projectDir()] = true
	}
	if len(used) != 12 {
		t.Fatal(used)
	}
}
