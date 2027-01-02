package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// A project's permanent ID (docs/hosts.md): random, the same after a rename and a move, never given to another project. The name stays what
// everything here goes by; the ID is beside it, for other computers, where the folder may be called otherwise.
//
// It's kept here alone, by the same key as the tasks, and goes where they go (moveTasks): to the new name, aside with a deleted project, back with
// it. Nothing is written into the project's folder: a copy or a clone of it would bring the ID along, and it would be two projects' at once.

const projectIDPrefix = "p-"

var projectIDRe = regexp.MustCompile(`^p-[` + keyChars + `]{16}$`)

var projectIDs struct {
	sync.Mutex                   // no other lock is taken in it
	dir        string            // the folder it was read from: tests change stateDir
	byKey      map[string]string // folderKey → ID
	lost       bool              // the file is there and can't be read: nothing is given out, nor written over it
	unsaved    bool              // the disk didn't take the last change
}

func projectIDsPath() string { return filepath.Join(stateDir, "project_ids.json") }

// randomID is prefix and 16 characters, 79 bits.
func randomID(prefix string) string {
	b := []byte(prefix)
	for range 16 {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(keyChars))))
		b = append(b, keyChars[n.Int64()])
	}
	return string(b)
}

// readProjectIDs (projectIDs held).
func readProjectIDs() {
	if projectIDs.dir == stateDir && projectIDs.byKey != nil {
		return
	}
	projectIDs.dir, projectIDs.byKey, projectIDs.lost, projectIDs.unsaved = stateDir, map[string]string{}, false, false
	good := func(b []byte) bool {
		var m map[string]string
		if json.Unmarshal(b, &m) != nil || m == nil {
			return false
		}
		projectIDs.byKey = m
		return true
	}
	data, err := os.ReadFile(projectIDsPath())
	if err == nil && good(data) {
		return
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		projectIDs.lost = true
		log.Printf("projects' IDs: %v", err)
		return
	}
	// Damaged, or gone: both from the latest copy. What came after that one gets another ID. With no copy, either, all do.
	if old, _ := mend(projectIDsPath(), good); old != nil {
		good(old)
	}
}

// writeProjectIDs (projectIDs held): whether the disk has them.
func writeProjectIDs() bool {
	if projectIDs.lost || !ownsState {
		return false
	}
	data, _ := json.MarshalIndent(projectIDs.byKey, "", "  ")
	err := writeAside(projectIDsPath(), data)
	if err != nil {
		log.Printf("projects' IDs: NOT SAVED: %v", err)
	}
	projectIDs.unsaved = err != nil
	return err == nil
}

// hasProjectID: the chat over all projects and the topics are no projects.
func hasProjectID(key string) bool { return key != "" && !strings.HasPrefix(key, topicMark) }

// giveProjectIDs gives each of these one, if it has none, with a single write: a server that ends in the middle has given all or none.
func giveProjectIDs(keys ...string) {
	projectIDs.Lock()
	defer projectIDs.Unlock()
	readProjectIDs()
	if projectIDs.lost || !ownsState {
		return
	}
	was := maps.Clone(projectIDs.byKey)
	for _, k := range keys {
		if hasProjectID(k) && !projectIDRe.MatchString(projectIDs.byKey[k]) {
			projectIDs.byKey[k] = randomID(projectIDPrefix)
		}
	}
	if (projectIDs.unsaved || !maps.Equal(was, projectIDs.byKey)) && !writeProjectIDs() {
		projectIDs.byKey, projectIDs.unsaved = was, true // one that isn't on the disk isn't told to anybody
	}
}

// projectID is the project's under this folderKey, made now if it has none; "" when it can't be told. Safe with a chat's lock held.
func projectID(key string) string {
	if !hasProjectID(key) {
		return ""
	}
	projectIDs.Lock()
	readProjectIDs()
	id := projectIDs.byKey[key]
	projectIDs.Unlock()
	if projectIDRe.MatchString(id) {
		return id
	}
	giveProjectIDs(key)
	projectIDs.Lock()
	defer projectIDs.Unlock()
	return projectIDs.byKey[key]
}

// moveProjectID goes with the tasks. What to has got in the meantime, from a list asked for between the folder's move and this, gives way.
func moveProjectID(from, to string) {
	projectIDs.Lock()
	defer projectIDs.Unlock()
	readProjectIDs()
	id, ok := projectIDs.byKey[from]
	if !ok || from == to {
		return
	}
	delete(projectIDs.byKey, from)
	if hasProjectID(to) {
		projectIDs.byKey[to] = id
	}
	writeProjectIDs()
}

// dropProjectID: the project's tasks go to another one, which has its own.
func dropProjectID(key string) { moveProjectID(key, "") }

// giveAllProjectIDs, at the server's start: to the projects there are, and to those only chats and tasks are left of, the deleted ones too.
func giveAllProjectIDs() {
	var keys []string
	for _, p := range allProjects() {
		keys = append(keys, p.Name)
	}
	for _, c := range allChats() {
		c.mu.Lock()
		if c.meta.Deleted == nil {
			keys = append(keys, c.folderKey())
		}
		c.mu.Unlock()
	}
	for _, t := range storedTasks() {
		keys = append(keys, t.Project)
	}
	giveProjectIDs(keys...)
}
