package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Projects as the list's rows (the user asked, Dec 8): the main list is every folder, with a
// chat or not, so a project can be pinned (it stays in Recent), archived (out of Recent and All
// projects, under Archived), renamed or moved to the Trash before it ever had a chat. What the
// user decided per folder is kept here, folders.json in the state folder, by the folder's key:
// the project's name, or "idea/<name>" for an idea (a name has no '/'). The chats of a folder
// carry a copy in their meta (Pinned, Archived) for the chat's own screen.

type folderState struct {
	Pinned   bool `json:"pinned,omitempty"`
	Archived bool `json:"archived,omitempty"`
	Opened   bool `json:"opened,omitempty"` // looked into in the app, chat or not: it gets a description (describe.go)
}

var (
	foldersMu sync.Mutex
	folders   map[string]folderState // nil until read
)

func foldersPath() string { return filepath.Join(stateDir, "folders.json") }

func folderKey(idea bool, name string) string {
	if idea {
		return "idea/" + name
	}
	return name
}

func (c *Chat) folderKey() string { return folderKey(c.meta.Idea, c.meta.Project) }

// readFolders (foldersMu held).
func readFolders() map[string]folderState {
	if folders == nil {
		folders = map[string]folderState{}
		if data, err := os.ReadFile(foldersPath()); err == nil {
			json.Unmarshal(data, &folders)
		}
	}
	return folders
}

func writeFolders() {
	data, _ := json.MarshalIndent(folders, "", "  ")
	if err := writeWhole(foldersPath(), data, 0o644); err != nil {
		log.Printf("folders: %v", err)
	}
}

func getFolder(key string) folderState {
	foldersMu.Lock()
	defer foldersMu.Unlock()
	return readFolders()[key]
}

// setFolder changes a folder's state, and its chats' copies. Not with a chat's lock held.
func setFolder(key string, change func(*folderState)) folderState {
	foldersMu.Lock()
	m := readFolders()
	st := m[key]
	change(&st)
	if st == (folderState{}) {
		delete(m, key)
	} else {
		m[key] = st
	}
	writeFolders()
	foldersMu.Unlock()
	for _, c := range allChats() {
		c.mu.Lock()
		if c.folderKey() == key && (c.meta.Pinned != st.Pinned || c.meta.Archived != st.Archived) {
			c.meta.Pinned, c.meta.Archived = st.Pinned, st.Archived
			c.emitMeta()
			c.scheduleSave()
		}
		c.mu.Unlock()
	}
	listChanged()
	return st
}

// noteOpened: the app asked for what it shows only of a project that's open.
func noteOpened(name string) {
	if getFolder(name).Opened {
		return
	}
	if _, err := projectDir(name); err != nil {
		return
	}
	foldersMu.Lock()
	defer foldersMu.Unlock()
	m := readFolders()
	st := m[name]
	st.Opened = true
	m[name] = st
	writeFolders()
}

// moveFolderState follows a rename (safe with a chat's lock held: it touches no chat).
func moveFolderState(from, to string) {
	moveTasks(from, to)
	foldersMu.Lock()
	defer foldersMu.Unlock()
	m := readFolders()
	if st, ok := m[from]; ok {
		delete(m, from)
		m[to] = st
		writeFolders()
	}
}

// dropFolderState says what the tasks are kept under now.
func dropFolderState(key string) string {
	tasks := moveTasks(key, "") // kept apart: a new folder of that name doesn't get them
	foldersMu.Lock()
	defer foldersMu.Unlock()
	if _, ok := readFolders()[key]; ok {
		delete(folders, key)
		writeFolders()
	}
	return tasks
}

// migrateFolderState: chats archived before folders.json had it in their meta only.
func migrateFolderState() {
	foldersMu.Lock()
	defer foldersMu.Unlock()
	m := readFolders()
	changed := false
	for _, c := range chats {
		k := c.folderKey()
		st, ok := m[k]
		if !ok && (c.meta.Archived || c.meta.Pinned) {
			m[k] = folderState{Pinned: c.meta.Pinned, Archived: c.meta.Archived}
			changed = true
			continue
		}
		if c.meta.Archived != st.Archived || c.meta.Pinned != st.Pinned {
			c.meta.Archived, c.meta.Pinned = st.Archived, st.Pinned
		}
	}
	if changed {
		writeFolders()
	}
}

// chatOf is the chat of a project (not an idea), if it has one; oneChat makes it if not.
func chatOf(project string) *Chat {
	for _, c := range allChats() {
		c.mu.Lock()
		ok := !c.meta.Idea && c.meta.Project == project
		c.mu.Unlock()
		if ok {
			return c
		}
	}
	return nil
}

func projectDir(name string) (string, error) {
	if p, ok := placeOf(name); ok { // on the list whether its folder is there or not
		return p.Path, nil
	}
	dir := filepath.Join(conf().ProjectsDir, name)
	if !goodName(name) || !isDir(dir) {
		return "", fmt.Errorf("No project %s", name)
	}
	return dir, nil
}

// ---- the calls ----

func flagBody(body json.RawMessage, key string) (bool, bool) {
	var in map[string]bool
	if err := json.Unmarshal(body, &in); err != nil {
		return false, false
	}
	v, ok := in[key]
	return v, ok
}

func pinChat(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	v, ok := flagBody(body, "pinned")
	if !ok {
		return 400, errBody("bad request")
	}
	c.mu.Lock()
	key := c.folderKey()
	c.mu.Unlock()
	setFolder(key, func(s *folderState) {
		s.Pinned = v
		if v {
			s.Archived = false
		}
	})
	return 200, map[string]bool{"ok": true}
}

func pinProject(name string, body json.RawMessage) (int, any) {
	if _, err := projectDir(name); err != nil {
		return 404, errBody(err.Error())
	}
	v, ok := flagBody(body, "pinned")
	if !ok {
		return 400, errBody("bad request")
	}
	setFolder(folderKey(false, name), func(s *folderState) {
		s.Pinned = v
		if v {
			s.Archived = false
		}
	})
	return 200, map[string]bool{"ok": true}
}

func archiveProject(name string, body json.RawMessage) (int, any) {
	if _, err := projectDir(name); err != nil {
		return 404, errBody(err.Error())
	}
	v, ok := flagBody(body, "archived")
	if !ok {
		return 400, errBody("bad request")
	}
	setFolder(folderKey(false, name), func(s *folderState) {
		s.Archived = v
		if v {
			s.Pinned = false // archived drops out of Recent too (the user asked)
		}
	})
	return 200, map[string]bool{"ok": true}
}

func projectFolder(name string) (int, any) {
	dir, err := projectDir(name)
	if err != nil {
		return 404, errBody(err.Error())
	}
	return 200, projectInfo(name, dir)
}

// renameProject renames a project's folder; one with a chat is renamed as the chat is.
func renameProject(name string, body json.RawMessage) (int, any) {
	oneChatMu.Lock()
	defer oneChatMu.Unlock()
	if c := chatOf(name); c != nil {
		return nameChat(c.meta.ID, body)
	}
	from, err := projectDir(name)
	if err != nil {
		return 404, errBody(err.Error())
	}
	var in struct {
		Name string `json:"name"`
	}
	_, placed := placeOf(name)
	if err := json.Unmarshal(body, &in); err != nil || !nameRe.MatchString(in.Name) && !(placed && goodName(in.Name)) {
		return 400, errBody("A name is letters, digits, '.', '_' and '-'.")
	}
	if in.Name == name {
		return 200, map[string]bool{"ok": true}
	}
	if !strings.EqualFold(name, in.Name) && !nameFree(in.Name) {
		return 409, errBody("There's a project " + in.Name + " already")
	}
	to := filepath.Join(conf().ProjectsDir, in.Name)
	if placed {
		err = renamePlace(name, in.Name)
	} else if _, err := os.Stat(to); err == nil && !strings.EqualFold(name, in.Name) {
		return 409, errBody("There's a folder " + in.Name + " already")
	}
	if !placed {
		err = moveFolder(from, to)
	}
	if err != nil {
		return 500, errBody(err.Error())
	}
	log.Printf("project %s renamed to %s", name, in.Name)
	if d, ok := loadDescriptions()[name]; ok {
		setDescription(in.Name, d)
	}
	moveFolderState(folderKey(false, name), folderKey(false, in.Name))
	listChanged()
	return 200, map[string]bool{"ok": true}
}

// removeProject: a project of the projects' folder goes to the Trash with its copies, a connected one is only forgotten.
// What has moved is told with an error too.
func removeProject(name, dir string) ([]movedAway, error) {
	if isConnected(name) {
		return forgetPlace(name)
	}
	copies, err := trashCopies(dir)
	if err != nil {
		return copies, err
	}
	itself, err := trashFolder(dir)
	if err != nil {
		return copies, err
	}
	log.Printf("project %s moved to the Trash", dir)
	return append(copies, itself...), changeIfPlaced(name)
}

// deleteProject removes a project; with a chat, the chat goes too.
func deleteProject(name string) (int, any) {
	oneChatMu.Lock()
	defer oneChatMu.Unlock()
	if c := chatOf(name); c != nil {
		return dropChat(c.meta.ID, true)
	}
	dir, err := projectDir(name)
	if err != nil {
		return 200, map[string]bool{"ok": true} // gone already
	}
	if _, err := removeProject(name, dir); err != nil {
		return 500, errBody(err.Error())
	}
	dropFolderState(folderKey(false, name))
	listChanged()
	return 200, map[string]bool{"ok": true}
}

// describeProject describes a project again now (a small model; ~10 s).
func describeProject(name string) (int, any) {
	dir, err := projectDir(name)
	if err != nil {
		return 404, errBody(err.Error())
	}
	text, err := generateDescription(name, dir)
	if err == errEmpty {
		return 200, map[string]string{"description": "Empty project"}
	}
	if err != nil {
		log.Printf("describe %s: %v", name, err)
		return 502, errBody("Couldn't describe it: " + clip(err.Error(), 200))
	}
	setDescription(name, description{Text: text, Source: "auto", UpdatedAt: time.Now()})
	return 200, map[string]string{"description": text}
}
