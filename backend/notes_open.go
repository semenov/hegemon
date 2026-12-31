package main

import (
	"cmp"
	"encoding/json"
	"slices"
	"sync"
	"time"
)

// Notifications for an app that stays connected: the window for Linux (docs/linux-app.md, Notifications). No company brings anything there, so they
// come over the connection itself: SUB /notes {"after", "lang"}. What is told of, and in which words, is decided where the phones' is (push.go).
//
// Nothing is held back here for what's on the screen (looking.go): nobody counts what such an app doesn't show, so it leaves that out itself. What came while
// it wasn't connected (the computer slept, the server went over to a new version) it gets once it's back, by the number of the last one it has.

const (
	maxNoted   = 100 // how many are remembered, in memory only
	maxMissed  = 10  // of those missed so many are told of, the last ones
	notedLasts = 24 * time.Hour
)

type notedOne struct {
	at int64 // unix ms, each later than the one before: it goes on past a restart of the server
	n  pushNote
}

var noted struct {
	sync.Mutex
	last int64
	all  []notedOne
}

// about: a later note of the same replaces the last one.
func (n pushNote) about() string { return cmp.Or(n.Task, n.Chat) }

// keepNoted remembers a note and wakes who listens. A chat's lock may be held.
func keepNoted(n pushNote) {
	n.Shots, n.pic = nil, nil
	noted.Lock()
	noted.last = max(time.Now().UnixMilli(), noted.last+1)
	noted.all = append(noted.all, notedOne{noted.last, n})
	noted.all = noted.all[max(0, len(noted.all)-maxNoted):]
	noted.Unlock()
	listMu.Lock()
	defer listMu.Unlock()
	for s := range listSubs {
		if s.notes != nil {
			s.lookAgain()
		}
	}
}

// notedSince are those after that one, of each matter the last.
func notedSince(after int64) (out []notedOne, last int64) {
	noted.Lock()
	defer noted.Unlock()
	from := max(after, time.Now().Add(-notedLasts).UnixMilli())
	is := map[string]bool{}
	for _, o := range slices.Backward(noted.all) {
		if o.at <= from || len(out) == maxMissed {
			break
		}
		if a := o.n.about(); a == "" || !is[a] {
			is[a] = true
			out = append(out, o)
		}
	}
	slices.Reverse(out)
	return out, max(after, noted.last)
}

// noteFeed is what one such app has.
type noteFeed struct {
	after int64
	lang  string
	waits []string // the inbox's open entries, as last told; nil: not yet
	asks  int
	late  bool // the first message: what was missed, of which some may be over
}

func subscribeNotes(after int64, lang string, send func([]byte) error) *subscriber {
	s := newSubscriber("", send)
	s.notes = &noteFeed{after: after, lang: lang, late: true}
	listMu.Lock()
	listSubs[s] = struct{}{}
	listMu.Unlock()
	if after == 0 { // the first time there's nothing it has missed
		noted.Lock()
		s.notes.after = max(noted.last, time.Now().UnixMilli())
		noted.last = s.notes.after
		noted.Unlock()
	}
	s.first = s.notes.news()
	return s
}

// news is what this app doesn't have yet; nil: it has all of it. No lock held.
func (f *noteFeed) news() []byte {
	var open struct {
		Open []struct{ ID, Need string } `json:"open"`
	}
	json.Unmarshal([]byte(listForAll().rest["inbox"]), &open)
	waits, asks := []string{}, 0
	for _, e := range open.Open {
		waits = append(waits, e.ID)
		if e.Need != needKnow {
			asks++
		}
	}
	slices.Sort(waits)
	notes := []map[string]any{}
	came, last := notedSince(f.after)
	for _, o := range came {
		if f.late && o.n.Entry != "" && !o.n.Quiet && !slices.Contains(waits, o.n.Entry) {
			continue // answered meanwhile
		}
		m := o.n.in(f.lang).fields()
		m["at"] = o.at
		if o.n.Quiet {
			m["quiet"] = "1"
		}
		notes = append(notes, m)
	}
	if !f.late && len(notes) == 0 && asks == f.asks && slices.Equal(waits, f.waits) {
		return nil
	}
	f.after, f.waits, f.asks, f.late = last, waits, asks, false
	return mustJSON(map[string]any{"t": "notes", "at": last, "notes": notes, "waits": waits, "asks": asks})
}
