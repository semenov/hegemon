package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// The line for a thing there's only one of (`hegemon use`, use.go; hgm-mwyvn4, the user, Dec 26: "make it honest, and let the project's
// manager change the priority"): who came first goes first, unless a manager has moved somebody (line_move.go).
//
// It's all in files beside the locks, so it needs no server, and one that's restarting holds nobody up. Each `hegemon use` has a ticket
// there, held by a lock as long as it lives: whoever died, however, is out of the line at once. The tickets only say whose turn it is.
// That two never have the same thing at once is, as before, the lock on the thing itself: so a `hegemon use` from before Dec 26, which
// knows no tickets, gets on with the others, only that its turn comes by chance.

const (
	ticketPrefix = "w-"
	newTicket    = ".new-" // not whole yet
	usingEnv     = "HEGEMON_USING"
	runEnv       = "HEGEMON_RUN" // the long command it's in: its link (long_runner.go)
)

var (
	linePoll  = 500 * time.Millisecond
	lineBeat  = 2 * time.Second  // one that waits says so this often
	lineStale = 15 * time.Second // one that hasn't is asleep (a stopped process): the others don't wait for it
)

func lineDir() string { return filepath.Join(locksDir(), ".line") }

// movesFile has the places that aren't by the time of coming. Only the server writes it.
func movesFile() string { return filepath.Join(lineDir(), "moves.json") }

// ticket is one `hegemon use`, waiting or at work.
type ticket struct {
	ID     string   `json:"id"`
	Names  []string `json:"names"`
	At     int64    `json:"at"`   // when it came, in ns: its place in the line
	Held   int64    `json:"held"` // since when it has them all, unix ms; 0: it waits
	Pid    int      `json:"pid"`
	Pids   string   `json:"pids,omitempty"`   // whose process numbers (ownPids)
	Chat   string   `json:"chat,omitempty"`   // the session it was started in
	Run    string   `json:"run,omitempty"`    // that one's long command
	Within string   `json:"within,omitempty"` // it was started by a command that holds something itself
	Dir    string   `json:"dir"`
	Cmd    string   `json:"cmd"`
	Need   *need    `json:"need,omitempty"`  // for room on the computer (load.go): how much
	Lacks  *lacks   `json:"lacks,omitempty"` // and what there isn't enough of yet

	// Its task has the turn to merge, or it installs what's finished, and no other can until it's done (goesFirst): nothing smaller goes past it while it waits for room.
	Merging bool `json:"merging,omitempty"`

	stale bool
	move  lineMove
}

// lineMove is a place given by a manager. One whom another was put before has only another Key.
type lineMove struct {
	Key  int64  `json:"key"` // in place of At
	By   string `json:"by,omitempty"`
	Why  string `json:"why,omitempty"`
	When int64  `json:"when,omitempty"` // unix ms
}

func (t ticket) key() int64 {
	if t.move.Key != 0 {
		return t.move.Key
	}
	return t.At
}

func (t ticket) shares(o ticket) bool {
	return slices.ContainsFunc(t.Names, func(n string) bool { return slices.Contains(o.Names, n) })
}

func byPlace(a, b ticket) int {
	switch {
	case a.key() < b.key():
		return -1
	case a.key() > b.key():
		return 1
	}
	return strings.Compare(a.ID, b.ID)
}

// readTicket reads one; ok is false if its process is gone.
func readTicket(path string) (t ticket, ok bool) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return t, false
	}
	defer f.Close()
	if syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB) == nil {
		os.Remove(path) // its number isn't given again
		return t, false
	}
	st, err := f.Stat()
	if err != nil {
		return t, false
	}
	data, _ := io.ReadAll(io.LimitReader(f, 64<<10))
	if json.Unmarshal(data, &t) != nil || t.ID != filepath.Base(path) {
		return t, false
	}
	t.stale = t.Held == 0 && time.Since(st.ModTime()) > lineStale
	return t, true
}

// readLine is all that wait or hold something, in their order.
func readLine() []ticket {
	entries, err := os.ReadDir(lineDir())
	if err != nil {
		return nil
	}
	var list []ticket
	for _, e := range entries {
		path := filepath.Join(lineDir(), e.Name())
		if strings.HasPrefix(e.Name(), newTicket) { // of one that died just then
			if st, err := e.Info(); err == nil && time.Since(st.ModTime()) > time.Minute {
				os.Remove(path)
			}
		} else if strings.HasPrefix(e.Name(), ticketPrefix) {
			if t, ok := readTicket(path); ok {
				list = append(list, t)
			}
		}
	}
	if len(list) > 0 {
		moves := readMoves()
		for i := range list {
			list[i].move = moves[list[i].ID]
		}
	}
	slices.SortFunc(list, byPlace)
	return list
}

func readMoves() map[string]lineMove {
	moves := map[string]lineMove{}
	f, err := os.OpenFile(movesFile(), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return moves
	}
	defer f.Close()
	data, _ := io.ReadAll(io.LimitReader(f, 1<<20))
	if json.Unmarshal(data, &moves) != nil {
		return map[string]lineMove{}
	}
	return moves
}

// ahead is who goes before it. Not those that can't go until it has gone itself: it was started by a command that holds what they
// want, or by one that something of such a kind waits for. Else all of them would wait for ever.
func (t ticket) ahead(list []ticket) (out []ticket) {
	has := func(t ticket) (names []string) { // what the commands around it hold
		for range 20 {
			i := slices.IndexFunc(list, func(o ticket) bool { return t.Within != "" && o.ID == t.Within && o.Held > 0 })
			if i < 0 {
				break
			}
			t = list[i]
			names = append(names, t.Names...)
		}
		return names
	}
	held := has(t)
	waitsForIt := func(o ticket) bool {
		return o.Held == 0 && slices.ContainsFunc(o.Names, func(n string) bool { return slices.Contains(held, n) })
	}
	for grew := len(held) > 0; grew; {
		grew = false
		for _, o := range list {
			if o.ID == t.ID || !waitsForIt(o) {
				continue
			}
			for _, n := range has(o) {
				if !slices.Contains(held, n) {
					held, grew = append(held, n), true
				}
			}
		}
	}
	for _, o := range list {
		if o.ID != t.ID && o.Held == 0 && !o.stale && o.shares(t) && byPlace(o, t) < 0 && !waitsForIt(o) {
			out = append(out, o)
		}
	}
	return out
}

// who names it to somebody else in the line.
func (t ticket) who() string { return fmt.Sprintf("%s (%s: %s)", t.ID, t.Dir, clip(t.Cmd, 80)) }

// ownTicket is this process's.
type ownTicket struct {
	ticket
	file   *os.File
	beat   time.Time
	stays  bool             // grant.Stays
	waited map[string]int64 // seconds, by what was missing (heavyRun.For)
}

func enterLine(t ticket) (*ownTicket, error) {
	if err := ownFolder(lineDir()); err != nil {
		return nil, err
	}
	b := make([]byte, 4)
	rand.Read(b)
	t.ID = ticketPrefix
	for _, x := range b {
		t.ID += string(keyChars[int(x)%len(keyChars)])
	}
	path := filepath.Join(lineDir(), t.ID)
	if _, err := os.Lstat(path); err == nil {
		return enterLine(t)
	}
	aside := filepath.Join(lineDir(), newTicket+t.ID)
	f, err := os.OpenFile(aside, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	me := &ownTicket{ticket: t, file: f, beat: time.Now().Round(0)}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err == nil {
		if err = me.write(); err == nil {
			err = os.Rename(aside, path) // whoever sees it sees it whole and locked
		}
	}
	if err != nil {
		os.Remove(aside)
		f.Close()
		return nil, err
	}
	return me, nil
}

// write puts it down in one go, no shorter than before: it's read meanwhile.
func (t *ownTicket) write() error {
	data := mustJSON(t.ticket)
	if n := 4096 - len(data); n > 0 {
		data = append(data, strings.Repeat(" ", n)...)
	}
	_, err := t.file.WriteAt(data, 0)
	return err
}

func (t *ownTicket) leave() {
	os.Remove(filepath.Join(lineDir(), t.ID))
	t.file.Close()
}

// alive says that it still waits; false if it had been asleep, and the others have to be given time to say the same.
func (t *ownTicket) alive() bool {
	now := time.Now().Round(0) // by the clock on the wall: the other stands still while the computer sleeps
	gone := now.Sub(t.beat)
	if gone >= 0 && gone < lineBeat {
		return true
	}
	if err := os.Chtimes(filepath.Join(lineDir(), t.ID), now, now); errors.Is(err, os.ErrNotExist) { // somebody has cleaned up there
		if again, err := enterLine(t.ticket); err == nil {
			t.file.Close()
			again.stays = t.stays
			*t = *again
		}
	}
	t.beat = now
	return gone >= 0 && gone < lineStale/2
}

// wait returns once it's this one's turn and it has all the things: all at once or none, so that nobody holds one while waiting for another.
func (t *ownTicket) wait(things []*os.File) error {
	said, saidAt := "", time.Time{}
	for ; ; time.Sleep(linePoll) {
		if !t.alive() {
			continue
		}
		list := readLine()
		for _, o := range list {
			if o.ID == t.ID {
				t.move = o.move
			}
		}
		before := t.ahead(list)
		busy := ""
		if len(before) == 0 {
			var err error
			if busy, err = takeAll(things); err != nil {
				return err
			}
			if busy == "" {
				t.Held = time.Now().UnixMilli()
				t.write()
				return nil
			}
		}
		if s := t.stands(list, before, busy); s != said || time.Since(saidAt) > 30*time.Second {
			fmt.Fprintln(os.Stderr, s)
			said, saidAt = s, time.Now()
		}
	}
}

// takeAll locks them; busy is the first that somebody else has, and then none is locked.
func takeAll(things []*os.File) (busy string, err error) {
	for i, f := range things {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			continue
		}
		for _, had := range things[:i] {
			syscall.Flock(int(had.Fd()), syscall.LOCK_UN)
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EINTR {
			return "", err
		}
		return filepath.Base(f.Name()), nil
	}
	return "", nil
}

// stands is what it waits for, for its output.
func (t *ownTicket) stands(list, before []ticket, busy string) string {
	s := "waiting for " + strings.Join(t.Names, " and ")
	if busy != "" {
		by, _ := os.ReadFile(filepath.Join(locksDir(), busy))
		s = "waiting for " + busy + ", used by " + clip(strings.TrimSpace(string(by)), 400)
	} else {
		for _, o := range list {
			if o.Held > 0 && o.shares(t.ticket) {
				s += ", used by " + o.who()
			}
		}
	}
	if n := len(before); n > 0 {
		s += fmt.Sprintf("; %d before this one in line, the next is %s", n, before[0].who())
	}
	if t.move.By != "" {
		s += "; moved by " + mover(t.move.By) + ": " + t.move.Why
	}
	return s
}

func mover(by string) string {
	switch by {
	case byPlanning:
		return "the chat over all projects"
	case byMerge, byDeploy:
		return "the app"
	}
	return "the project's chat"
}
