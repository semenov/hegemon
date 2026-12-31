package main

import (
	"errors"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// What the disk didn't take of the tasks, the links and the inbox (hgm-we57au, Dec 31): as with the chats (saveTrouble), it's
// remembered as it is now and written again by itself, the user hears of it, and a restart waits for it. Before, only the log had it:
// after a restart a new task was gone, a finished one was done again. docs/storage.md, When the disk doesn't take it.

// lateFile is one that isn't on the disk as it should be.
type lateFile struct {
	sync.Mutex // whoever writes it; nothing else is locked in it
	path       string
	data       []byte // nil: it's to be removed
	err        error
	what       string       // for the log
	about      string       // what the user is told isn't saved: lateTasks, lateInbox
	chat       func() *Chat // where they are told; asked with no lock held
}

const (
	lateTasks = "This project's tasks"
	lateInbox = "The inbox"
)

// lateTold is a chat, and what it was told of.
type lateTold struct{ chat, about string }

// late: its lock is held for moments only, never while the disk is written to.
var late struct {
	sync.Mutex
	files map[string]*lateFile // by path
	timer *time.Timer
	since time.Time
	tries int
	told  map[lateTold]bool
}

var lateRetry = saveRetry // shorter in tests

// keepFile writes a file of ours, or removes it (data nil). What the disk doesn't take now it takes later: the error is only to tell of.
// Two at once for one file are kept apart by the caller's lock.
func keepFile(path string, data []byte, what, about string, chat func() *Chat) error {
	late.Lock()
	f := late.files[path]
	late.Unlock()
	if f == nil { // as nearly always
		err := putFile(path, data)
		if err == nil {
			return nil
		}
		log.Printf("%s: NOT SAVED: %v", what, err)
		late.Lock()
		defer late.Unlock()
		if late.files == nil {
			late.files, late.told = map[string]*lateFile{}, map[lateTold]bool{}
		}
		if len(late.files) == 0 {
			late.since, late.tries = time.Now(), 0
		}
		late.files[path] = &lateFile{path: path, data: data, err: err, what: what, about: about, chat: chat}
		lateLater()
		return err
	}
	f.Lock() // one write of the retry's at most
	defer f.Unlock()
	f.data = data
	late.Lock()
	if late.files[path] == nil { // the retry has just done it
		late.files[path] = f
		lateLater()
	}
	late.Unlock()
	return f.again()
}

// lateLater: caller holds late.
func lateLater() {
	if late.timer == nil {
		wait := lateRetry
		if late.tries >= 5 {
			wait = saveSlow
		}
		late.timer = time.AfterFunc(wait, func() { saveLate() })
	}
}

func putFile(path string, data []byte) error {
	if data == nil {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	os.MkdirAll(filepath.Dir(path), 0o700)
	return writeAside(path, data)
}

// again: caller holds f.
func (f *lateFile) again() error {
	if f.err = putFile(f.path, f.data); f.err == nil {
		late.Lock()
		delete(late.files, f.path)
		late.Unlock()
	}
	return f.err
}

// lateError is why a file isn't on the disk, nil if it is.
func lateError(path string) error {
	late.Lock()
	f := late.files[path]
	late.Unlock()
	if f == nil {
		return nil
	}
	f.Lock()
	defer f.Unlock()
	return f.err
}

// unsavedFiles is what a restart would lose, "" if nothing.
func unsavedFiles() string {
	late.Lock()
	defer late.Unlock()
	first := ""
	for _, f := range late.files {
		if first == "" || f.what < first {
			first = f.what
		}
	}
	return first
}

// writeLate tries all of them once more, and gives those that still fail.
func writeLate() []*lateFile {
	late.Lock()
	files := slices.Collect(maps.Values(late.files))
	late.Unlock()
	return slices.DeleteFunc(files, func(f *lateFile) bool {
		f.Lock()
		defer f.Unlock()
		late.Lock()
		gone := late.files[f.path] != f // written meanwhile
		late.Unlock()
		return gone || f.again() == nil
	})
}

// saveLate tries again; the user hears of it once it has failed again, and when it's over. With no lock held.
func saveLate() {
	left := writeLate()
	news := map[lateTold]error{}
	for _, f := range left {
		at := lateTold{about: f.about}
		if c := f.chat(); c != nil {
			at.chat = c.meta.ID
		}
		f.Lock()
		if f.err != nil {
			news[at] = f.err
		}
		f.Unlock()
	}
	late.Lock()
	if late.timer != nil {
		late.timer.Stop()
		late.timer = nil
	}
	late.tries++
	tries, since := late.tries, late.since
	var over []lateTold
	for at := range news {
		if late.told[at] {
			delete(news, at)
		} else {
			late.told[at] = true
		}
	}
	if len(late.files) > 0 {
		lateLater()
	} else {
		for at := range late.told {
			over = append(over, at)
		}
		late.told = map[lateTold]bool{}
	}
	late.Unlock()
	if len(left) > 0 && (tries <= 3 || tries%60 == 0) {
		log.Printf("%s: NOT SAVED: %v (%d files)", left[0].what, lateError(left[0].path), len(left))
	} else if len(left) == 0 {
		log.Printf("tasks, links, inbox: saved again, after %s", time.Since(since).Round(time.Second))
	}
	for at, err := range news {
		text := lateWords(at.about, diskTrouble(err))
		at.say(text, "error")
		tellTrouble(at.chat, text)
	}
	for _, at := range over {
		at.say(map[string]string{lateTasks: "This project's tasks are saved again", lateInbox: "The inbox is saved again"}[at.about], "")
	}
}

func lateWords(about, why string) string {
	if about == lateInbox {
		return "The inbox isn't being saved: " + why + ". It goes on being tried; until it works, a restart would lose what is new there"
	}
	return "This project's tasks aren't being saved: " + why + ". It goes on being tried; until it works, a restart would lose what has changed in them"
}

func (at lateTold) say(text, state string) {
	if at.chat == "" {
		return
	}
	c := getChat(at.chat)
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: text, State: state})
}
