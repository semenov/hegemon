package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

// Folders come, go and are renamed past Hegemon too: in a terminal, by git clone (the user asked, Dec 26). The list of chats has a
// mark of the projects' folders (projectsRev, as modelsRev), and the app asks for the projects anew when it's another one.
//
// Looked at once a second, and only while an app has the list open. The system's own watching (kqueue, inotify) would be two
// programs for one, with network disks and folders moved away as special cases, to save a listing and a stat per project.

const (
	projectsEvery = time.Second
	projectsPause = 3 * time.Second  // between two marks: a script making folders by the hundred is no reason to send the list each second
	guardedEvery  = 30 * time.Second // a folder macOS guards is opened no oftener for this
)

var projectsMark atomic.Value // string

// projectsRev is "" until the first look.
func projectsRev() string {
	s, _ := projectsMark.Load().(string)
	return s
}

func watchProjects() {
	w := foldersSeen{}
	projectsMark.Store(w.rev())
	var told time.Time
	for range time.Tick(projectsEvery) {
		if listWatched() && time.Since(told) >= projectsPause && w.changed() {
			told = time.Now()
		}
	}
}

// changed looks at the folders, and tells the apps if they aren't what they were.
func (w foldersSeen) changed() bool {
	now := w.rev()
	if projectsMark.Swap(now) == now {
		return false
	}
	listChanged()
	return true
}

func listWatched() bool {
	listMu.Lock()
	defer listMu.Unlock()
	return len(listSubs) > 0
}

// foldersSeen is what was in each folder, by its path: looked into again only when something was put right in it or taken out.
type foldersSeen map[string]looked

// rev is the mark of what the list shows of the folders. Not when they were changed: that's all the time where there's work.
func (w foldersSeen) rev() string {
	nameDoubles()
	h := sha256.New()
	now := foldersSeen{}
	for _, p := range allProjects() {
		l := w.look(p.Dir)
		now[p.Dir] = l
		if l.State == lookGone && !p.Connected {
			continue
		}
		path := ""
		if p.Connected {
			path = p.Dir
		}
		fmt.Fprintf(h, "%q %q %q %t %t\n", p.Name, path, l.State, l.Git, l.Empty)
	}
	clear(w)
	for dir, l := range now {
		w[dir] = l
	}
	return fmt.Sprintf("%x", h.Sum(nil)[:6])
}

func (w foldersSeen) look(dir string) looked {
	if guardedFolder(dir) {
		return seenGuarded(dir)
	}
	was, known := w[dir]
	fi, err := os.Stat(dir)
	if known && was.State == lookThere && err == nil && fi.ModTime().Equal(was.Modified) && time.Since(was.Modified) > 2*time.Second {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); (err == nil) == was.Git {
			return was
		}
	}
	return lookInto(dir)
}

// seenGuarded is what was seen last in a folder macOS guards. It's opened again now and then if we've been let in, or it was gone;
// never for the first time, or after a no: the question on the screen is for whoever asks for the project.
func seenGuarded(dir string) looked {
	looks.Lock()
	l, known := looks.last[dir]
	at := looks.at[dir]
	looks.Unlock()
	if !known {
		return looked{State: lookAsking}
	}
	if (l.State == lookThere || l.State == lookGone) && time.Since(at) > guardedEvery {
		return look(dir, 0)
	}
	return l
}
