package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func (r *newsRig) key(id string) string { return r.any(id).Key }

// any is the task, open or done.
func (r *newsRig) any(id string) Todo {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return *r.c.anyTask(id)
}

func (r *newsRig) unsorted() (unsorted, later string) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, u := range r.c.meta.Unsorted {
		unsorted += r.c.findTask(u.Key).ID
	}
	for _, l := range r.c.meta.Later {
		later += l.key()
	}
	return
}

func (r *newsRig) opens(unsorted, later string) {
	r.t.Helper()
	if u, l := r.unsorted(); u != unsorted || l != later {
		r.t.Fatalf("open: %q %q, not %q %q", u, l, unsorted, later)
	}
}

// how is what the task's history says came of its report.
func (r *newsRig) how(id string) string {
	t := r.any(id)
	for _, e := range slices.Backward(t.Events) {
		if e.Kind == evSorted {
			return strings.TrimSpace(e.Who + " " + e.Text)
		}
	}
	return ""
}

// done stages finished tasks, and what's told of them at once.
func (r *newsRig) done(text string, ids ...string) string {
	r.t.Helper()
	r.c.mu.Lock()
	for _, id := range ids {
		t := Todo{ID: id, Text: "do " + id, Title: "The task called " + id, Created: 1, Done: time.Now().UnixMilli(), Result: text}
		if i := slices.IndexFunc(r.c.doneTodos, func(t Todo) bool { return t.ID == id }); i < 0 {
			r.c.doneTodos = append([]Todo{t}, r.c.doneTodos...)
			r.c.saveTasks()
		}
		r.c.tell(newsDone, *r.c.anyTask(id), text)
	}
	r.c.mu.Unlock()
	r.told()
	return r.note()
}

// note is the last message the agent got; the news in it are taken as read.
func (r *newsRig) note() string {
	all := ""
	waitFor(r.t, "the message", func() bool {
		all = r.sentText()
		return strings.Contains(all, "hegemon-note")
	})
	time.Sleep(20 * time.Millisecond)
	all = strings.TrimSpace(r.sentText())
	r.c.mu.Lock()
	r.c.markSent(1)
	r.c.mu.Unlock()
	return all[strings.LastIndex(all, "\n")+1:]
}

func (r *newsRig) tag(ids ...string) string {
	return `<hegemon-silent sorted="` + strings.Join(ids, " ") + `"/>`
}

func (r *newsRig) must(req localRequest) string {
	r.t.Helper()
	out, err := r.taskCmd(req)
	if err != nil {
		r.t.Fatal(err)
	}
	return out
}

func TestTagSorted(t *testing.T) {
	for s, want := range map[string]string{
		silentTag: "", `<hegemon-silent sorted="hgm-abc123 p4"/>`: "hgm-abc123 p4", `<Hegemon_Silent sorted=HGM-ABC123>`: "hgm-abc123",
		"&lt;hegemon-silent sorted='hgm-abc123,hgm-def456' /&gt;": "hgm-abc123 hgm-def456", "hgm-abc123 is sorted": "",
		`<hegemon-silent sorted="` + strings.Repeat("hgm-abc123 ", 30) + `"/>`: strings.TrimSpace(strings.Repeat("hgm-abc123 ", 30)),
	} {
		if got := strings.Join(tagSorted(s), " "); got != want {
			t.Errorf("%s: %q", s, got)
		}
		if strings.Contains(s, "ilent") {
			if !mute(s, false, false) || !mute(s, true, true) {
				t.Errorf("%s: seen", s)
			}
			for i := range s { // and none of it while it's written
				if x := shownText(s[:i], true); strings.TrimSpace(x) != "" && x != "<" && x != "&" {
					t.Fatalf("%s: %q is seen", s, x)
				}
			}
		}
	}
}

// What came of a report is known from the tag, from what was done or said in the turn, or by the command; else it's asked for.
func TestReportsSorted(t *testing.T) {
	r := newNewsRig(t)
	r.held("Z")
	from := r.seq()
	if s := r.done("A is built", "A"); !strings.Contains(s, `sorted=\"`+r.key("A")) {
		t.Fatal(s)
	}
	r.says("<hegemon-silent sor", "ted=\""+r.key("A"), "\"/>")
	r.opens("", "")
	if r.how("A") != "nothing" || strings.Contains(r.seen(from), "silent") || strings.Contains(r.seen(from), "sorted") || r.last("turn").State != "quiet" {
		t.Fatalf("%q %q", r.how("A"), r.seen(from))
	}

	// The bare tag may be a report passed over. Two at once: what's done counts for the one it names.
	r.done("B is built; C may be worth doing", "B", "D")
	added := r.must(localRequest{To: "add", Title: "C", Text: "Found by " + r.key("B")})
	r.says(silentTag)
	r.opens("D", "")
	if h := r.how("B"); h == "" || !strings.HasPrefix(h, "added hgm-") || !strings.Contains(added, strings.Fields(h)[1]) {
		t.Fatal(h)
	}
	if s := r.done("E is built", "E"); !strings.Contains(s, "what came of it isn't noted") || !strings.Contains(s, r.key("D")) {
		t.Fatal(s)
	}
	r.says("As for " + r.key("E") + ": the roof leaks, look at it.")
	r.opens("D", "")
	if r.how("E") != "told" {
		t.Fatal(r.how("E"))
	}

	// Told of alone, any word or deed is about it; an error isn't.
	r.must(localRequest{To: "sorted", Key: r.key("D"), Text: "in the plan already"})
	if r.opens("", ""); r.how("D") != "said in the plan already" {
		t.Fatal(r.how("D"))
	}
	r.done("F is built", "F")
	r.must(localRequest{To: "later", Text: "paint it"})
	r.says(silentTag)
	if r.opens("", "p1"); r.how("F") != "later paint it" {
		t.Fatal(r.how("F"))
	}
	r.done("G is built", "G")
	r.must(localRequest{To: "sorted", Key: r.key("G")})
	r.says(silentTag)
	r.opens("", "p1")
	if _, err := r.taskCmd(localRequest{To: "sorted", Key: r.key("G")}); err == nil {
		t.Fatal("sorted twice")
	}
}

// It comes by itself once, and then only with others; one whose task goes on is no more.
func TestReportReminded(t *testing.T) {
	r := newNewsRig(t)
	was := remindAfter
	defer func() { serving.Lock(); remindAfter = was; serving.Unlock() }()
	r.done("A is built", "A")
	r.says(silentTag)
	time.Sleep(3 * newsSettle)
	if r.c.tellNews(); r.c.busy() {
		t.Fatal("too early")
	}
	serving.Lock()
	remindAfter = 0
	serving.Unlock()
	it := r.told()
	if s := r.note(); !strings.Contains(s, "what came of it isn't noted") || !it.Veiled {
		t.Fatal(s)
	}
	r.says(silentTag)
	time.Sleep(3 * newsSettle)
	for range 3 {
		if r.c.tellNews(); r.c.busy() {
			t.Fatal("told again by itself")
		}
	}
	r.opens("A", "")
	r.c.mu.Lock()
	r.c.meta.TasksTold = "" // as after a compact
	note, _ := r.c.tasksNote()
	r.c.doneTodos[0].Done, r.c.todos, r.c.doneTodos = 0, r.c.doneTodos, nil
	r.c.stepLedger()
	left := len(r.c.meta.Unsorted)
	r.c.mu.Unlock()
	if !strings.Contains(note, "nothing noted of what came of them") || left != 0 {
		t.Fatal(left, note)
	}
}

func TestLater(t *testing.T) {
	r := newNewsRig(t)
	r.held("A", "B")
	if _, err := r.taskCmd(localRequest{To: "later", Text: "x", When: "hgm-222222"}); err == nil {
		t.Fatal("waits for nothing")
	}
	out := r.must(localRequest{To: "later", Text: "ask about the release", When: r.key("A") + "," + r.key("B")})
	r.must(localRequest{To: "later", Text: "look at the log", At: "+1h"})
	r.must(localRequest{To: "later", Text: "someday"})
	if !strings.Contains(out, "Noted as p1") || !strings.Contains(r.must(localRequest{To: "later"}), "p2, at ") {
		t.Fatal(out)
	}
	r.c.mu.Lock()
	r.c.finishTask("A", "ok")
	r.c.stepLedger()
	early := slices.ContainsFunc(r.c.meta.News, func(n TaskNews) bool { return n.What == newsDue })
	r.c.finishTask("B", "ok")
	r.c.meta.Later[1].At = time.Now().UnixMilli() - 1
	r.c.mu.Unlock()
	if early {
		t.Fatal("only one of them is over")
	}
	r.told()
	if s := r.note(); !strings.Contains(s, "ask about the release") || !strings.Contains(s, "look at the log") || strings.Contains(s, "someday\\n  Do it") {
		t.Fatal(s)
	}
	r.says(r.tag("p1"))
	r.opens("", "p2p3")

	// The agent has lost the conversation: with the next message, once.
	for i, want := range []bool{false, true, false} {
		r.c.mu.Lock()
		if want {
			r.c.meta.TasksTold = ""
		}
		note, text := r.c.tasksNote()
		r.c.meta.TasksTold = text
		r.c.mu.Unlock()
		if i > 0 && (strings.Contains(note, "p2, can be done now: look at the log") && strings.Contains(note, "p3: someday")) != want {
			t.Fatalf("%d: %s", i, note)
		}
	}
	r.c.mu.Lock()
	m := r.c.metaForApp()
	r.c.mu.Unlock()
	if len(m.Later)+len(m.Unsorted) > 0 {
		t.Fatal("the apps get it")
	}
	r.must(localRequest{To: "sorted", Key: "p2 p3", Text: "done"})
	r.opens("", "")
}

func TestLaterAt(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.Local)
	for s, want := range map[string]string{"13:30": "12-31 13:30", "09:00": "01-01 09:00", "+2h": "12-31 14:00", "2027-01-31 09:00": "01-31 09:00", "2026-01-31 09:00": "", "soon": "", "-2h": ""} {
		at, err := laterAt(s, now)
		if got := at.Format("01-02 15:04"); err == nil && got != want || (err != nil) != (want == "") {
			t.Errorf("%s: %s %v", s, got, err)
		}
	}
	var q localRequest
	if err := q.laterArgs([]string{"--when", "hgm-abc123", "--when=hgm-def456", "--at", "09:00", "do", "it"}); err != nil || q.When != "hgm-abc123 hgm-def456" || q.At != "09:00" || q.Text != "do it" {
		t.Fatalf("%+v %v", q, err)
	}
	if err := q.sortedArgs([]string{"hgm-abc123", "P3", "all", "p3 is fine"}); err != nil || q.Key != "hgm-abc123 p3" || q.Text != "all p3 is fine" {
		t.Fatalf("%+v %v", q, err)
	}
}

// The end of a task isn't dropped, whatever happens; a shortened report says so, and is kept whole.
func TestReportsKept(t *testing.T) {
	r := newNewsRig(t)
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	r.c.newsNext = time.Now().Add(time.Hour)
	long := strings.Repeat("я", 9000) + "\n\nThe end."
	r.c.tell(newsDone, Todo{ID: "first", Key: "hgm-aaaaaa", Text: "x"}, long)
	for i := range newsKept + 20 {
		r.c.tell(newsStarted, Todo{ID: fmt.Sprint(i), Key: "hgm-bbbbbb", Text: "x"}, "")
	}
	if n := r.c.meta.News; len(n) != newsKept || n[0].ID != "first" || n[0].Whole != 9010 {
		t.Fatal(len(n), n[0].ID, n[0].Whole)
	}
	for range newsTries + 2 {
		r.c.meta.Telling, r.c.meta.News = r.c.meta.News, nil
		r.c.untold("a test")
	}
	n := r.c.meta.News
	if len(n) != 1 || n[0].What != newsDone {
		t.Fatalf("%d", len(n))
	}
	if _, _, s := wordsOf(n); !strings.Contains(s, "SHORTENED") || !strings.Contains(s, "of 9010 characters") || !strings.Contains(s, cutHere) || !strings.Contains(s, "The end.") || !strings.Contains(s, "hegemon task show hgm-aaaaaa") {
		t.Fatal(s)
	}
	if _, _, s := wordsOf([]TaskNews{{What: newsDone, ID: "x", Key: "hgm-aaaaaa", Text: strings.Repeat("a", 3000)}}); strings.Contains(s, "SHORTENED") {
		t.Fatal(s)
	}
	for i := range newsKept + 20 {
		r.c.tell(newsDone, Todo{ID: fmt.Sprint(i), Key: "hgm-bbbbbb", Text: "x"}, "ok")
	}
	if len(r.c.meta.News) != newsKept+21 {
		t.Fatal("a report was dropped")
	}
}
