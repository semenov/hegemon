package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// What agents leave behind (the user, Dec 28, after 76 simulators and 27 GB of temporary files were found on the Mac: "write it into the
// rules for the agents that they clean up after themselves when tasks are over, because this is just too much").
// They're told (cleanPrompt), and since what's told is forgotten, each task's session has a temporary folder of its own, $LUNOKOD_TMP, that
// goes by itself once the task is over. docs/instructions.md, Cleaning up.
//
// A variable of ours and not TMPDIR: macOS's `mktemp -d` doesn't look at that, and Antigravity's sandbox opens what TMPDIR names, where our mail is.

const cleanPrompt = `Clean up after yourself. When a piece of work is finished, remove what you made along the way and nobody needs any more: temporary files and folders, test servers and other programs you started, ` + madeThings + `. Rather than making another of these, use one that's there for it. Remove only what you know you made yourself for this work, by its exact name or ID, never everything of a kind. Leave anybody else's things, the user's data and whatever you aren't sure of; if that takes much room, say so in your answer. What also stays: files your answer points to, what the project uses all the time (a shared cache, its own test device), and what work that isn't finished yet still needs.`

// cleanTask is that for a task, in the three rules.
const cleanTask = cleanPrompt + ` Do this before you report a task as done; one that's blocked or waits goes on later, so then only stop what runs. What a task that goes on from this one needs (--after) stays for that one to remove. Your own temporary files go into $LUNOKOD_TMP, a folder of this session's, not right into /tmp: mktemp -d "$LUNOKOD_TMP/x.XXXXXX". The app removes that folder a day after the task is over, so what the user is to keep doesn't belong there.` + madePrompt + "\n- " + loadPrompt + "\n- " + sitePrompt

// cleanRev brought cleanPrompt to chats of every kind; a task's rules come with it (rulesFor).
const cleanRev = listsRev + 1

// tellClean: one older than inboxRev gets it with askingRules.
func (c *Chat) tellClean() bool {
	return !c.isRoom() && c.meta.PromptRev >= inboxRev && c.meta.PromptRev < cleanRev
}

const (
	scratchIdle = 24 * time.Hour     // after the session's last task was over: the user may have more to say
	scratchLong = 7 * 24 * time.Hour // where a report names it, so they may want to look; and one of no known task, after its last change
)

// scratchRoot is under /tmp, which every agent's sandbox leaves open, and its name is this server's: another one's tasks aren't known here.
func scratchRoot() string { return scratchRootOf(stateDir) }

func scratchRootOf(state string) string {
	sum := sha256.Sum256([]byte(state))
	return fmt.Sprintf("/tmp/lunokod-tasks-%x", sum[:4])
}

func scratchOf(room string) string { return filepath.Join(scratchRoot(), room) }

// scratchDir is the session's folder, made if it isn't there. Caller holds c.mu.
func (c *Chat) scratchDir() string {
	dir := scratchOf(c.meta.ID)
	for _, d := range []string{scratchRoot(), dir} {
		if err := ownFolder(d); err != nil {
			log.Printf("chat %s: no temporary folder of its own: %v", c.meta.ID[:8], err)
			return strings.TrimSuffix(os.TempDir(), "/")
		}
	}
	return dir
}

// inScratch: the file, there or not yet, lies in the session's own folder, also when links are followed.
func (c *Chat) inScratch(path string) bool {
	if !c.isRoom() || !filepath.IsAbs(path) {
		return false
	}
	if st, err := os.Lstat(path); err == nil && !st.Mode().IsRegular() {
		return false
	}
	at := filepath.Dir(filepath.Clean(path))
	for !there(at) { // folders the tool is about to make
		at = filepath.Dir(at)
	}
	real, err := filepath.EvalSymlinks(at)
	return err == nil && within(real, realPath(scratchOf(c.meta.ID))) && within(filepath.Clean(path), filepath.Clean(at))
}

// scratchUse is what the tasks say of a session's folder.
type scratchUse struct {
	needed bool
	named  bool  // in a report
	over   int64 // when the last of them was, unix ms
}

// scratchUses adds the project's. Caller holds c.mu.
func (c *Chat) scratchUses(uses map[string]scratchUse) {
	roomOf := map[string]string{}
	for _, t := range c.doneTodos {
		if t.Room == "" {
			continue
		}
		roomOf[t.ID] = t.Room
		u := uses[t.Room]
		u.over = max(u.over, t.Done)
		u.named = u.named || strings.Contains(t.Result, "-tasks-") && strings.Contains(t.Result, "/"+t.Room)
		uses[t.Room] = u
	}
	for _, t := range c.todos {
		rooms := []string{t.Room, roomOf[t.After]}
		if t.Continues != nil {
			rooms = append(rooms, roomOf[t.Continues.ID])
		}
		for _, r := range rooms {
			if r != "" {
				uses[r] = scratchUse{needed: true}
			}
		}
	}
}

// dropScratch removes the folders of sessions whose tasks are all over. No lock held.
func dropScratch(now time.Time) {
	if ownFolderThere(scratchRoot()) != nil {
		return
	}
	in, err := os.ReadDir(scratchRoot())
	if err != nil || len(in) == 0 {
		return
	}
	uses := map[string]scratchUse{}
	for _, c := range allChats() {
		c.mu.Lock()
		c.scratchUses(uses)
		c.mu.Unlock()
	}
	for _, t := range storedTasks() { // of a deleted project: it may come back
		if at := t.Project[strings.LastIndex(t.Project, "@")+1:]; strings.HasPrefix(t.Project, "trash/") && t.Room != "" && t.Done == 0 && t.Status != stDone {
			if gone, err := time.ParseInLocation("20060102-150405", at, time.Local); err == nil {
				uses[t.Room] = scratchUse{over: gone.UnixMilli(), named: true}
			}
		}
	}
	open := openRooms()
	programsNow := sync.OnceValues(programs) // looked at only if one is due
	for _, e := range in {
		dir := filepath.Join(scratchRoot(), e.Name())
		if strings.HasPrefix(e.Name(), goneScratch) { // the server stopped in the middle
			removeAll(dir)
			continue
		}
		st, err := e.Info()
		if err != nil || !e.IsDir() {
			continue
		}
		u, known := uses[e.Name()]
		since, idle := st.ModTime(), scratchLong
		if known {
			since = time.UnixMilli(u.over)
			if !u.named {
				idle = scratchIdle
			}
		}
		if u.needed || now.Sub(since) < idle {
			continue
		}
		if why := copyNeeded(dir, programsNow); why != "" {
			if was, _ := copiesSaid.Swap(dir, why); was != why {
				log.Printf("temporary folder %s stays: %s", dir, why)
			}
			continue
		}
		copiesSaid.Delete(dir)
		gone := filepath.Join(scratchRoot(), goneScratch+e.Name())
		if at := slices.IndexFunc(open, func(r *Chat) bool { return r.meta.ID == e.Name() }); at >= 0 {
			r := open[at]
			r.mu.Lock() // so it doesn't start meanwhile
			if r.busy() || r.proc != nil || len(r.state.Background) > 0 || now.Sub(r.lastUse) < scratchIdle {
				r.mu.Unlock()
				continue
			}
			err = os.Rename(dir, gone)
			r.mu.Unlock()
		} else {
			err = os.Rename(dir, gone)
		}
		if err != nil {
			log.Printf("temporary folder %s: %v", dir, err)
			continue
		}
		size := ownSize(gone)
		if err := removeAll(gone); err != nil {
			log.Printf("temporary folder %s: %v", dir, err)
			continue
		}
		log.Printf("temporary folder %s removed, %d MB: its tasks are over", dir, size>>20)
	}
}

const goneScratch = "gone-"
