package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const minute = int64(60_000)

// at is minutes after 12:00 UTC on Dec 24.
func at(m int64) int64 {
	return time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC).UnixMilli() + m*minute
}

func putTasks(ts ...*storedTask) {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	for i, t := range ts {
		if t.ID == "" {
			t.ID = fmt.Sprint("st-", len(taskStore.byID), "-", i)
		}
		if t.Status == "" {
			t.Status = stDone
		}
		taskStore.byID[t.ID] = t
	}
	taskStore.usual = nil
}

func TestTaskTimes(t *testing.T) {
	ev := func(kind string, m int64) TaskEvent { return TaskEvent{Kind: kind, At: at(m)} }
	run := func(from, to int64, how string, ps ...Pause) TaskRun {
		return TaskRun{Started: at(from), Ended: at(to), How: how, Pauses: ps}
	}
	for name, x := range map[string]struct {
		t     Todo
		want  taskTime // in minutes
		known bool
	}{
		"plain": {Todo{Auto: true, Runs: []TaskRun{run(5, 15, "done")}}, taskTime{Queue: 5, Work: 10}, true},
		"started by hand, let go at 50": {Todo{Queued: at(50), Runs: []TaskRun{run(52, 60, "done")}},
			taskTime{Queue: 2, Work: 8}, true},
		"by hand, from before that was noted": {Todo{Runs: []TaskRun{run(52, 60, "done")}}, taskTime{Work: 8}, false},
		"continues another":                   {Todo{Auto: true, Follows: true, Runs: []TaskRun{run(52, 60, "done")}}, taskTime{Work: 8}, false},
		"asked, answered, waited its turn": {Todo{Auto: true, Runs: []TaskRun{run(0, 10, "blocked"), run(45, 50, "done")},
			Events: []TaskEvent{ev(evAsked, 10), ev(evAnswered, 40)}}, taskTime{Queue: 5, Work: 15, You: 30}, true},
		"broke, tried again by hand": {Todo{Auto: true, Runs: []TaskRun{run(0, 10, "failed"), run(45, 50, "done")}},
			taskTime{Work: 15, You: 35}, true},
		"cut off": {Todo{Auto: true, Runs: []TaskRun{run(0, 10, "stopped"), run(12, 20, "done")}}, taskTime{Queue: 2, Work: 18}, true},
		"waited for another project": {Todo{Auto: true, Runs: []TaskRun{run(0, 10, "waiting"), run(45, 50, "done")},
			Events: []TaskEvent{ev(evWaits, 10), ev(evHeard, 44)}}, taskTime{Queue: 1, Work: 15, Other: 34}, true},
		"reopened the next day": {Todo{Auto: true, Runs: []TaskRun{run(1, 10, "done"), run(1003, 1010, "done")},
			Events: []TaskEvent{ev(evDone, 10), ev(evReopened, 1000)}}, taskTime{Queue: 4, Work: 16}, true},
		"merge and limit": {Todo{Auto: true, Runs: []TaskRun{run(0, 60, "done", Pause{pauseMerge, at(10), at(15)}, Pause{pauseLimit, at(20), at(50)})}},
			taskTime{Work: 25, Merge: 5, Other: 30}, true},
	} {
		x.t.Created = at(0)
		got, ok := x.t.times(at(5000))
		for _, p := range []*int64{&x.want.Queue, &x.want.Work, &x.want.Merge, &x.want.You, &x.want.Other} {
			*p *= minute
		}
		x.want.known = x.known
		if !ok || got != x.want {
			t.Errorf("%s: %+v %v, want %+v", name, got, ok, x.want)
		}
	}
	old := Todo{Runs: []TaskRun{{Started: 1, Ended: 5}}} // from before there were runs
	if _, ok := old.times(9); ok {
		t.Error("made-up times count")
	}
}

func TestTaskStats(t *testing.T) {
	emptyState(t)
	now := time.UnixMilli(at(600)) // 22:00
	one := func(project, room string, done, work int64, more func(*storedTask)) *storedTask {
		s := &storedTask{Project: project, Todo: Todo{Auto: true, Room: room, Created: at(done - work - 2), Done: at(done),
			Runs: []TaskRun{{Started: at(done - work), Ended: at(done), How: "done", Session: fmt.Sprint(done, project)}}}}
		if more != nil {
			more(s)
		}
		return s
	}
	os.MkdirAll(roomsDir(), 0o700)
	os.WriteFile(filepath.Join(roomsDir(), "r1.json"), []byte(`{"items":[{"text":"`+strings.Repeat("x", 20000)+`"}],"meta":{"id":"r1","model_id":"claude-opus-5-6"}}`), 0o600)
	for i := range int64(10) {
		putTasks(one("bakery", "r1", 20*(i+1), 5+i, nil)) // work of 5 to 14 minutes, one after another
	}
	putTasks(
		one("weather", "", 100, 90, func(s *storedTask) { s.Ran = "claude-sonnet-5-6"; s.Events = []TaskEvent{{Kind: evAsked, At: at(50)}} }),
		// The same session did both: one agent, and nobody's usual time.
		one("weather", "", 200, 30, func(s *storedTask) { s.Runs[0].With, s.Runs[0].Session = []string{"b"}, "two" }),
		one("weather", "", 200, 30, func(s *storedTask) { s.Runs[0].With, s.Runs[0].Session = []string{"a"}, "two" }),
		one("trash/x@1", "", 300, 100, nil),
		one("weather", "", -30*1440, 400, nil), // a month ago
	)
	a := taskStats("UTC", 7, 1, now)
	if a.Done != 13 || a.Asked != 1 || a.Since != "2026-11-24" || a.MergeSince != pausesSince {
		t.Errorf("%+v", a)
	}
	// Work: 5..14 and 90; the median of 11 is 10. All waited 2 minutes.
	if a.Work != 10*minute || a.Queue != 2*minute || a.Longest.N != 90*minute || a.Longest.Day != "2026-12-24" {
		t.Errorf("work %d, queue %d, longest %+v", a.Work/minute, a.Queue/minute, a.Longest)
	}
	if want := (95 + 90 + 30) * minute; a.Agents != want || a.Most != 2 || a.BestHours.N != want || a.BestDone.N != 13 {
		t.Errorf("agents %d min, most %d, %+v %+v", a.Agents/minute, a.Most, a.BestHours, a.BestDone)
	}
	if a.Clock >= a.Agents || a.Clock < 90*minute {
		t.Errorf("clock %d", a.Clock/minute)
	}
	rows := func(rs []statRow) (out []string) {
		for _, r := range rs {
			out = append(out, fmt.Sprint(r.Name, " ", r.N, " ", r.Work/minute))
		}
		return out
	}
	if got := rows(a.Projects); !reflect.DeepEqual(got, []string{"bakery 10 9", "weather 3 0"}) {
		t.Error(got)
	}
	if got := rows(a.Models); !reflect.DeepEqual(got, []string{"Opus 5.6 10 9", "Claude 2 0", "Sonnet 5.6 1 0"}) {
		t.Error(got)
	}
	// Weeks of all the time, those between too; too few in the first.
	if n := len(a.Weeks); n != 5 || a.Weeks[0].Week != "2026-11-23" || a.Weeks[0].Total != 0 || a.Weeks[4].N != 13 || a.Weeks[4].Total == 0 {
		t.Errorf("%+v", a.Weeks)
	}
	if all := taskStats("UTC", 0, 1, now); all.Done != 14 || all.Longest.N != 400*minute {
		t.Errorf("all: %d %+v", all.Done, all.Longest)
	}
	// At 4 in the morning it's still that day; an hour later the next.
	for h, want := range map[int64]int{16: 13, 17: 0} {
		if n := taskStats("UTC", 1, 1, time.UnixMilli(at(h*60))).Done; n != want {
			t.Errorf("after %d hours: %d", h, n)
		}
	}
	// Few: numbers of tasks, and nothing about what's usual.
	emptyState(t)
	putTasks(one("bakery", "", 20, 5, nil))
	if a := taskStats("UTC", 7, 1, now); a.Done != 1 || a.Work+a.Total+a.Queue+a.Low != 0 || a.Parts != nil || a.Weeks[0].Total != 0 {
		t.Errorf("few: %+v", a)
	}
}

func TestUsual(t *testing.T) {
	emptyState(t)
	c := testChat(t, "us-chat")
	project := c.folderKey()
	put := func(i int64) {
		putTasks(&storedTask{Project: project, Todo: Todo{Auto: true, Done: at(100 * i), Runs: []TaskRun{{Started: at(100*i - 2*i - 2), Ended: at(100 * i), How: "done"}}}})
	}
	for i := range int64(9) {
		put(i)
	}
	run := Todo{ID: "R", Running: true, Runs: []TaskRun{
		{Started: at(0), Ended: at(3), How: "blocked"},
		{Started: at(10), Pauses: []Pause{{pauseMerge, at(12), at(16)}}}}}
	if got := c.withDoer(run); got.Usual != nil || got.Began != at(10-3+4) {
		t.Errorf("after 9: %v", got.Usual)
	}
	put(9) // 2, 4 … 20 minutes
	got := c.withDoer(run)
	if !reflect.DeepEqual(got.Usual, []int{6, 15}) || got.Began != at(10-3+4) {
		t.Errorf("%v, began %d", got.Usual, (got.Began-at(0))/minute)
	}
	run.Runs[1].With = []string{"other"}
	if got := c.withDoer(run); got.Usual != nil || got.Began != at(10-3+4) {
		t.Error("said of one of two in a session")
	}
	for ms, want := range map[int64]int{1000: 1, 4 * minute: 4, 18 * minute: 20, 52 * minute: 50, 100 * minute: 90} {
		if n := roundMinutes(ms); n != want {
			t.Errorf("%d is %d", ms/minute, n)
		}
	}
}

func TestClaudeName(t *testing.T) {
	for id, want := range map[string]string{"claude-opus-5-6": "Opus 5.6", "claude-haiku-4-5-20251001": "Haiku 4.5", "claude-opus-5-6[1m]": "Opus 5.6", "": "Claude", "claude-fable-5": "Fable 5"} {
		if n := claudeName(id); n != want {
			t.Errorf("%s: %q", id, n)
		}
	}
}

func TestStatsFast(t *testing.T) {
	emptyState(t)
	now := time.Now().UnixMilli()
	var all []*storedTask
	for i := range int64(10000) {
		done := now - i*20*minute
		runs := []TaskRun{{Started: done - 60*minute, Ended: done - 30*minute, How: "blocked", Session: fmt.Sprint(i)}, {Started: done - 15*minute, Ended: done, How: "done", Session: fmt.Sprint(i)}}
		all = append(all, &storedTask{Project: "p", Todo: Todo{ID: fmt.Sprint("f", i), Auto: true, Ran: "claude-opus-5-6", Created: done - 70*minute, Done: done, Runs: runs,
			Events: []TaskEvent{{Kind: evAnswered, At: done - 20*minute}}}})
	}
	putTasks(all...)
	start := time.Now()
	status, body := callAPI(rpcRequest{Method: "GET", Path: "/api/tasks/stats?tz=Europe%2FMoscow&days=0&week=1"})
	took := time.Since(start)
	if a, ok := body.(statsAnswer); status != 200 || !ok || a.Done != 10000 {
		t.Fatalf("%d %v", status, body)
	}
	start = time.Now()
	usualOf("p")
	t.Logf("statistics %v, usual %v", took, time.Since(start))
	if took > time.Second {
		t.Errorf("took %v", took)
	}
}
