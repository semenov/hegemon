package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// A computer's clock may be wrong for a while, far ahead most often: after an empty battery, or set by hand. What is thrown away for its age
// would go too early then, and what waits till a time noted meanwhile would wait for months once the clock is right (hgm-b4g82g; docs/storage.md).

const (
	clockLeap  = 48 * time.Hour  // so long without the server, or a leap of the clock: it can't tell which
	clockDoubt = 24 * time.Hour  // then nothing is thrown away for its age for so long: a wrong clock is put right by then
	clockSlack = 2 * time.Minute // a small correction, no wrong clock
)

type clockSeen struct {
	At    int64 `json:"at"`              // unix ms: the last time that was believed
	Doubt int64 `json:"doubt,omitempty"` // since when it isn't
}

var clockMu sync.Mutex

// clockSure: the time is believed, so what's old by it may go. Asked once an hour or more often by whoever clears up.
func clockSure(now time.Time) bool {
	clockMu.Lock()
	defer clockMu.Unlock()
	path := filepath.Join(stateDir, "clock.json")
	var was clockSeen
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(data, &was)
	}
	is, ms := was, now.UnixMilli()
	switch {
	case was.At == 0, ms-was.At <= clockLeap.Milliseconds(): // also back again
		is = clockSeen{At: ms}
	case was.Doubt == 0 || ms < was.Doubt:
		is.Doubt = ms
		log.Printf("the clock is %s ahead of the last look at it: nothing is cleared away for its age for a day", now.Sub(time.UnixMilli(was.At)).Round(time.Hour))
	case ms-was.Doubt >= clockDoubt.Milliseconds():
		is = clockSeen{At: ms}
	}
	if is != was {
		if err := writeAside(path, mustJSON(is)); err != nil {
			log.Printf("%v", err)
			return false
		}
	}
	return is.Doubt == 0
}

// byLaterClock: it was noted at a time that hasn't come yet.
func byLaterClock(noted int64, now time.Time) bool { return noted > now.Add(clockSlack).UnixMilli() }

// clockRight lets go of the waits that were reckoned from a clock far ahead. Caller holds c.mu.
func (c *Chat) clockRight(now time.Time) {
	for _, j := range c.auto().Jobs {
		if j.Until > 0 && byLaterClock(j.From, now) {
			log.Printf("chat %s: a task waited by a clock that was ahead: not any more", c.meta.ID[:8])
			c.setJob(j.Task, func(j *Job) { j.Until = 0 })
			c.emitTodos()
		}
	}
	if i := c.waitingAt(); i >= 0 && byLaterClock(c.items[i].TS.UnixMilli(), now) && c.items[i].GoesOn > now.Add(limitLook).Unix() {
		c.setWait(i, 0, now.Add(limitAfter).Unix())
	}
}
