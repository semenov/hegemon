package main

import (
	"testing"
	"time"
)

// What a task being done waits for is noted with its run: the turn to merge, a limit, and then it's at work again.
func TestPauses(t *testing.T) {
	c := testChat(t, "pa-chat")
	c.todos = []Todo{{ID: "T-1", Running: true, Runs: []TaskRun{{Started: 1}}}, {ID: "T-2", Running: true, Runs: []TaskRun{{Started: 1}}}}
	c.setAuto(func(a *Auto) { a.Jobs = []Job{{Task: "T-1"}, {Task: "T-2", Lead: "T-1"}} })
	old := c.todos[0].Runs
	last := func(i int) (string, bool, int) {
		p := c.todos[i].Runs[0].Pauses
		if len(p) == 0 {
			return "", false, 0
		}
		return p[len(p)-1].For, p[len(p)-1].To > 0, len(p)
	}
	back := func() { // as if it had begun a while ago
		for i := range c.todos {
			p := c.todos[i].Runs[0].Pauses
			p[len(p)-1].From -= 5000
		}
	}
	c.setJob("T-1", func(j *Job) { j.Merge = mergeWaits })
	if f, over, n := last(1); f != pauseMerge || over || n != 1 { // done in the same session: it waits as well
		t.Fatalf("waits to merge: %q %v %d", f, over, n)
	}
	if old[0].Pauses != nil {
		t.Error("changed in place")
	}
	back()
	c.setJob("T-1", func(j *Job) { j.Until, j.Err = time.Now().Add(time.Hour).UnixMilli(), "You've hit your session limit" })
	if f, over, n := last(0); f != pauseLimit || over || n != 2 {
		t.Errorf("at a limit: %q %v %d", f, over, n)
	}
	back()
	c.setJob("T-1", func(j *Job) { j.Until, j.Err, j.Merge = 0, "", mergeNow })
	if _, over, n := last(0); !over || n != 2 {
		t.Errorf("at work again: %v %d", over, n)
	}
	// Free at once: no pause.
	c.setJob("T-1", func(j *Job) { j.Merge = mergeWaits })
	c.setJob("T-1", func(j *Job) { j.Merge = mergeNow })
	if _, _, n := last(0); n != 2 {
		t.Errorf("a moment is noted: %d", n)
	}
	c.setJob("T-1", func(j *Job) { j.Merge = mergeWaits })
	back()
	c.todos[0].runEnd("", "stopped", "")
	if _, over, n := last(0); !over || n != 3 {
		t.Errorf("the run's end: %v %d", over, n)
	}
}
