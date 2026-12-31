package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// A landing cut off halfway (the server killed, the computer off) while what isn't committed in the project's folder was put
// aside for it (merging.go, move): what was to be done is noted beforehand, and finished, or undone if main hadn't moved yet,
// at the next start and before the next landing.

// cutFile is beside the files as they were, only while they're being moved.
const cutFile = ".landing.json"

// folderMu: one at a time changes a project's folder so.
var folderMu sync.Mutex

type cutLanding struct {
	Main, Base, From, Head string
	Files                  []overlap
}

// stayMost is how long who wants the project's folder moved or gone waits for a merge, or the undoing of a task.
const stayMost = time.Minute

// noLanding keeps merges and undoings off the project's folder till over is called: one in the middle would go on at the folder's old path,
// and make it anew there with what isn't committed. False: one is under way, and git takes long. No lock held but oneChatMu.
func (c *Chat) noLanding() (over func(), ok bool) {
	for end := time.Now().Add(stayMost); !c.landMu.TryLock(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			return nil, false
		}
	}
	return c.landMu.Unlock, true
}

// noteCut keeps the files as they are and what's to be done with them, before any is touched.
func noteCut(w workplace, l landing, over []overlap) error {
	for _, o := range over {
		if err := o.keep(w.Main, l.Was); err != nil {
			return err
		}
	}
	b, err := json.Marshal(cutLanding{w.Main, w.Base, l.From, l.Head, over})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(l.Was, 0o755); err != nil {
		return err
	}
	return writeAside(filepath.Join(l.Was, cutFile), b)
}

// pickUpAll is for the start.
func pickUpAll() {
	notes, _ := filepath.Glob(filepath.Join(copiesRoot(), ".kept", "*", "was", "*", cutFile))
	inside, _ := filepath.Glob(filepath.Join(copiesRoot(), ".kept", "*", reposFolder, "*", "was", "*", cutFile))
	notes = append(notes, inside...)
	for _, n := range notes {
		var c cutLanding
		if b, err := os.ReadFile(n); err != nil || json.Unmarshal(b, &c) != nil || !there(c.Main) {
			continue
		}
		folderMu.Lock()
		if there(n) { // a landing that began meanwhile has done it, or it was that one's
			if left, err := c.pickUp(filepath.Dir(n), c.Main); err != nil {
				log.Printf("a landing cut off in %s waits: %v", c.Main, err)
			} else if len(left) > 0 { // stays, for the task's session to be told
				log.Printf("a landing cut off in %s: %s", c.Main, leftText(left))
			} else {
				os.Remove(n)
			}
		}
		folderMu.Unlock()
	}
}

// pickUp does it for one project, and says what it had to leave. Caller holds folderMu.
func pickUp(main string) (left []string, err error) {
	notes, _ := filepath.Glob(filepath.Join(keptDir(main), "was", "*", cutFile))
	for _, n := range notes {
		b, err := os.ReadFile(n)
		if err != nil {
			return left, err
		}
		var c cutLanding
		if err := json.Unmarshal(b, &c); err != nil {
			return left, fmt.Errorf("%s: %w", n, err)
		}
		more, err := c.pickUp(filepath.Dir(n), main)
		if left = append(left, more...); err != nil {
			return left, err
		}
		os.Remove(n)
	}
	return left, nil
}

func leftText(left []string) string {
	return fmt.Sprintf("An earlier merge here was cut off, and these files with changes that weren't committed have been changed since, so they're left as they are now: %s. As they were is in the folder named with each: look whether anything of it is missing in the project's folder, and name them in the report.", strings.Join(left, ", "))
}

// pickUp goes over the files: one that's as the landing left it gets what it was to have, one that has that already is right,
// any other has been changed since and is left alone.
func (c cutLanding) pickUp(was, main string) (left []string, err error) {
	if op := underWay(main); op != "" {
		return nil, fmt.Errorf("a %s is under way in the project's folder", op)
	}
	if on, err := branchOf(main); err != nil {
		return nil, err
	} else if on != c.Base { // the user has gone on elsewhere: nothing there is touched
		for _, o := range c.Files {
			left = append(left, fmt.Sprintf("%s (%s)", o.File, was))
		}
		return left, nil
	}
	landed, err := gitIs(main, "merge-base", "--is-ancestor", c.Head, "HEAD")
	if err != nil {
		return nil, err
	}
	at := c.From
	if landed {
		at = c.Head
	}
	for _, o := range c.Files {
		ok, err := o.pickUp(main, was, at, landed)
		if err != nil {
			return left, err
		}
		if !ok {
			left = append(left, fmt.Sprintf("%s (%s)", o.File, was))
		}
	}
	log.Printf("a landing cut off in %s: %s, %d files left", main, map[bool]string{true: "finished", false: "undone"}[landed], len(left))
	return left, nil
}

func (o overlap) pickUp(main, was, at string, landed bool) (bool, error) {
	head, err := treeEntry(main, "HEAD", o.File)
	if err != nil {
		return false, err
	}
	left, err := treeEntry(main, at, o.File)
	if err != nil {
		return false, err
	}
	asLeft := head == left // nobody has committed anything to it since
	path := filepath.Join(main, o.File)
	inHead, has, err := blob(main, "HEAD", o.File)
	if err != nil {
		return false, err
	}
	want, wanted := o.Then, o.ThenAt
	switch {
	case !landed:
		want, wanted = o.Mine, o.At
	case o.Same:
		want, wanted = inHead, has
	}
	is := func(b []byte, there bool) bool {
		st, err := os.Lstat(path)
		if err != nil || !there {
			return os.IsNotExist(err) && !there
		}
		if st.Mode()&os.ModeSymlink != 0 {
			to, _ := os.Readlink(path)
			if kept, err := os.Readlink(filepath.Join(was, o.File)); !landed && err == nil && o.Mode&os.ModeSymlink != 0 && kept == to {
				return true
			}
			return to == string(b)
		}
		now, err := os.ReadFile(path)
		return err == nil && bytes.Equal(now, b) && (landed || o.Mode&os.ModeSymlink == 0)
	}
	ok := true
	switch {
	case asLeft && is(inHead, has):
		if landed {
			err = o.onTop(main)
		} else {
			err = put(filepath.Join(was, o.File), path)
		}
		if err != nil {
			return false, err
		}
	case !is(want, wanted):
		ok = false
	}
	index, err := indexEntry(main, o.File)
	if err != nil {
		return false, err
	}
	stays, then := o.Staged, o.Index
	if landed {
		stays, then = o.Stay, o.ThenIndex
	}
	switch {
	case !stays || index == then:
	case asLeft && index == head:
		err = setIndex(main, o.File, then)
	default:
		ok = false
	}
	return ok, err
}
