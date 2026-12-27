package main

import "time"

// When a task being done stood still: for how long tasks take (hgm-559yuf). Before Dec 25 this wasn't noted, and
// such waits are in the runs' time.

// Pause is a stretch of a run in which nothing was done.
type Pause struct {
	For  string `json:"for"`
	From int64  `json:"from"` // unix ms
	To   int64  `json:"to,omitempty"`
}

// What a Pause is for.
const (
	pauseMerge = "merge" // its turn to merge
	pauseLimit = "limit" // the agent's limit
	pauseError = "error" // the next try after an error
)

// pauseFor is what a task being done waits for, "" if it doesn't.
func pauseFor(j Job, now time.Time) string {
	switch {
	case j.Until > now.UnixMilli() && (isLimit(j.Err) || j.Spare):
		return pauseLimit
	case j.Until > now.UnixMilli() && j.Err != "":
		return pauseError
	case j.Merge == mergeWaits:
		return pauseMerge
	}
	return ""
}

// notePauses: the state of the tasks being done has changed. Caller holds c.mu.
func (c *Chat) notePauses() {
	a, now, changed := c.auto(), time.Now(), false
	for _, j := range a.Jobs {
		i := c.todoAt(j.Task)
		if i < 0 || !c.todos[i].Running {
			continue
		}
		state, _ := a.lead(j.Task)
		changed = c.todos[i].pause(pauseFor(state, now), now) || changed
	}
	if changed {
		c.saveTasks()
	}
}

// pause: from now on the open run waits for this, "" and it's at work. The run is changed in a copy: others may
// be reading the last one.
func (t *Todo) pause(what string, now time.Time) bool {
	n := len(t.Runs)
	if n == 0 || t.Runs[n-1].Ended > 0 {
		return false
	}
	was, ps := "", t.Runs[n-1].Pauses
	if len(ps) > 0 && ps[len(ps)-1].To == 0 {
		was = ps[len(ps)-1].For
	}
	if was == what {
		return false
	}
	ps = append([]Pause{}, ps...)
	if was != "" {
		if last := &ps[len(ps)-1]; now.UnixMilli()-last.From < 1000 { // a turn that was free at once
			ps = ps[:len(ps)-1]
		} else {
			last.To = now.UnixMilli()
		}
	}
	if what != "" {
		ps = append(ps, Pause{For: what, From: now.UnixMilli()})
	}
	t.Runs = append([]TaskRun{}, t.Runs...)
	t.Runs[n-1].Pauses = ps
	return true
}

// queuedNow: from now on it can start by itself; the time before isn't the queue's.
func (t *Todo) queuedNow() { t.Queued = time.Now().UnixMilli() }
