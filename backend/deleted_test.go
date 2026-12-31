package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func deletedRows(t *testing.T) []deletedRow {
	t.Helper()
	status, resp := callAPI(rpcRequest{Method: "GET", Path: "/api/deleted"})
	rows, ok := resp.([]deletedRow)
	if status != 200 || !ok {
		t.Fatal(status, resp)
	}
	return rows
}

func restored(t *testing.T, id string) *Chat {
	t.Helper()
	if status, resp := callAPI(rpcRequest{Method: "POST", Path: "/api/deleted/" + id + "/restore"}); status != 200 {
		t.Fatal(status, resp)
	}
	c := getChat(id)
	if c == nil {
		t.Fatal("not on the list")
	}
	if there(filepath.Join(deletedDir(), id+".json")) || there(filepath.Join(deletedDir(), id)) {
		t.Fatal("it's still among the deleted ones")
	}
	return c
}

// outOfTrash empties the Trash of that chat's folder. The system deletes nothing for us in there, so it's moved out first.
func outOfTrash(t *testing.T, s *savedChat) {
	t.Helper()
	if err := takeFromTrash(s.Meta.Deleted.folder(s.Meta.Deleted.Dir).To, filepath.Join(t.TempDir(), "gone")); err != nil {
		t.Fatal(err)
	}
}

func saysNotice(c *Chat, part string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.ContainsFunc(c.items, func(it *Item) bool { return it.Kind == "notice" && strings.Contains(it.Text, part) })
}

// toDelete is the project "one" with a chat long enough for pages, a task to do, one done, a schedule and a file.
func toDelete(t *testing.T, id string) *Chat {
	t.Helper()
	os.WriteFile(filepath.Join(cfg.ProjectsDir, "one", "work.txt"), []byte("mine"), 0o644)
	c := longChat(t, 3000, ChatMeta{ID: id, Project: "one", Title: "Old one", Pinned: true})
	makePages(t, c)
	inList(t, c)
	c.mu.Lock()
	c.todos = []Todo{{ID: "t-open-" + id, Text: "to do", Auto: true, Created: 1}}
	c.doneTodos = []Todo{{ID: "t-done-" + id, Text: "done", Done: 5, Created: 1}}
	c.meta.Later, c.meta.LaterN = []Later{{N: 1, Text: "promised"}}, 1
	c.saveTasks()
	c.mu.Unlock()
	scheduleStore.Lock()
	loadSchedules()
	scheduleStore.list = append(scheduleStore.list, Schedule{ID: "s-" + id, Project: "one", Text: "daily", At: []string{"09:00"}, Next: 1000})
	saveSchedules()
	scheduleStore.Unlock()
	return c
}

func TestRestoreProject(t *testing.T) {
	topicRig(t)
	c := toDelete(t, "back-1")
	before := itemsText(c)
	seq := c.seq
	if status, resp := deleteChat("back-1", true); status != 200 {
		t.Fatal(resp)
	}
	if isDir(filepath.Join(cfg.ProjectsDir, "one")) {
		t.Fatal("the folder is still there")
	}
	rows := deletedRows(t)
	if len(rows) != 1 || rows[0].Name != "one" || rows[0].Tasks != 2 || rows[0].Folder != "trash" || rows[0].At < time.Now().Add(-time.Minute).UnixMilli() {
		t.Fatalf("%+v", rows)
	}
	c = restored(t, "back-1")
	if data, _ := os.ReadFile(filepath.Join(cfg.ProjectsDir, "one", "work.txt")); string(data) != "mine" {
		t.Fatal("the folder didn't come back")
	}
	if !strings.HasPrefix(itemsText(c), strings.TrimRight(before, "]\n")) || !saysNotice(c, isBack) {
		t.Fatal("the history isn't whole")
	}
	if len(c.todos) != 1 || len(c.doneTodos) != 1 || !c.auto().Paused || c.meta.Deleted != nil || c.meta.MovedFrom != "" || c.seq < seq {
		t.Fatalf("%+v %+v %+v", c.todos, c.doneTodos, c.meta)
	}
	if len(c.meta.Later) != 1 {
		t.Fatal("what it promised is lost")
	}
	if s := schedulesOf("one"); len(s) != 1 || s[0].Next < time.Now().UnixMilli() {
		t.Fatal("the schedule didn't come back, or would run at once", s)
	}
	if !getFolder("one").Pinned || len(deletedRows(t)) != 0 {
		t.Fatal("not as it was")
	}
	restored(t, "back-1") // asked twice
	if got := readAgain(t, chatsDir(), "back-1"); itemsText(got) != itemsText(c) {
		t.Fatal("on the disk it's another")
	}
	// And once more there and back.
	deleteChat("back-1", true)
	if c = restored(t, "back-1"); len(c.todos) != 1 || !isFile(filepath.Join(cfg.ProjectsDir, "one", "work.txt")) {
		t.Fatal("the second time")
	}
}

// A new project of that name with its own chat stays as it is.
func TestRestoreBesideNamesake(t *testing.T) {
	topicRig(t)
	toDelete(t, "back-2")
	deleteChat("back-2", true)
	os.Mkdir(filepath.Join(cfg.ProjectsDir, "one"), 0o755)
	fresh, err := openProject("one")
	if err != nil {
		t.Fatal(err)
	}
	fresh.mu.Lock()
	fresh.todos = []Todo{{ID: "t-new", Text: "new work", Created: 2}}
	fresh.saveTasks()
	fresh.mu.Unlock()
	c := restored(t, "back-2")
	if c.meta.Project != "one-2" || !isFile(filepath.Join(cfg.ProjectsDir, "one-2", "work.txt")) || there(filepath.Join(cfg.ProjectsDir, "one", "work.txt")) {
		t.Fatal(c.meta.Project)
	}
	if chatOf("one") != fresh || len(fresh.todos) != 1 || fresh.todos[0].ID != "t-new" || len(c.todos) != 1 || c.todos[0].Text != "to do" {
		t.Fatal("the tasks got mixed")
	}
	if len(schedulesOf("one-2")) != 1 || !saysNotice(c, "called one-2") {
		t.Fatal("no word of the name, or no schedule")
	}
}

// Put back by hand, and a chat begun there since: that one keeps the project and gets the tasks.
func TestRestoreBesideNewChat(t *testing.T) {
	topicRig(t)
	toDelete(t, "back-3")
	deleteChat("back-3", true)
	s, err := readChat(filepath.Join(deletedDir(), "back-3.json"))
	if err != nil || s.Meta.Deleted == nil {
		t.Fatal(err)
	}
	if err := takeFromTrash(s.Meta.Deleted.folder(s.Meta.Deleted.Dir).To, filepath.Join(cfg.ProjectsDir, "renamed")); err != nil {
		t.Fatal(err)
	}
	if rows := deletedRows(t); len(rows) != 1 || rows[0].Folder != "there" {
		t.Fatalf("%+v", rows)
	}
	fresh, err := openProject("renamed")
	if err != nil {
		t.Fatal(err)
	}
	c := restored(t, "back-3")
	if !c.isTopic() || chatOf("renamed") != fresh || c.meta.TopicOf != "renamed" || !there(filepath.Join(topicsDir(), "back-3.json")) {
		t.Fatalf("%+v", c.meta)
	}
	fresh.mu.Lock()
	defer fresh.mu.Unlock()
	if len(fresh.meta.Later) != 1 || len(c.meta.Later) != 0 || len(fresh.todos) != 1 || fresh.todos[0].Auto || len(fresh.doneTodos) != 1 || len(schedulesOf("renamed")) != 1 {
		t.Fatalf("%+v %+v", fresh.todos, fresh.doneTodos)
	}
}

// The Trash was emptied, or it was deleted before Dec 31, when nothing was written down.
func TestRestoreWithoutFolder(t *testing.T) {
	topicRig(t)
	toDelete(t, "back-4")
	deleteChat("back-4", true)
	path := filepath.Join(deletedDir(), "back-4.json")
	s, _ := readChat(path)
	outOfTrash(t, s)
	if rows := deletedRows(t); len(rows) != 1 || rows[0].Folder != "gone" {
		t.Fatalf("%+v", rows)
	}
	c := restored(t, "back-4")
	if len(c.todos) != 1 || !there(filepath.Join(cfg.ProjectsDir, "one", ".git")) || !saysNotice(c, "empty one") {
		t.Fatal("not with an empty folder")
	}
	old, _ := json.Marshal(savedChat{Meta: ChatMeta{ID: "old-1", Project: "sunny", Idea: true}, Items: []*Item{{ID: "u1", Kind: "user", Text: "hi"}}})
	os.WriteFile(filepath.Join(deletedDir(), "old-1.json"), old, 0o600)
	os.WriteFile(filepath.Join(deletedDir(), "old-2.json"), []byte(`{"meta":{"id":"old-2","project":"p"},"items":[]}`), 0o600)
	if rows := deletedRows(t); len(rows) != 1 || rows[0].Name != "sunny" || rows[0].At == 0 {
		t.Fatalf("%+v", rows)
	}
	if c := restored(t, "old-1"); c.meta.Idea || c.meta.Project != "sunny" || !isDir(filepath.Join(cfg.ProjectsDir, "sunny")) {
		t.Fatalf("%+v", c.meta)
	}
	if status, _ := callAPI(rpcRequest{Method: "POST", Path: "/api/deleted/nope/restore"}); status != 404 {
		t.Fatal(status)
	}
}

func TestRestoreConnected(t *testing.T) {
	topicRig(t)
	dir := realPath(t.TempDir())
	name, err := connect(dir, "far")
	if err != nil {
		t.Fatal(err)
	}
	c := addChat("far-1", name)
	c.mu.Lock()
	c.put(&Item{ID: "u1", Kind: "user", Text: "hi"})
	c.mu.Unlock()
	if status, resp := deleteChat("far-1", true); status != 200 || isConnected("far") || !isDir(dir) {
		t.Fatal(resp)
	}
	if c = restored(t, "far-1"); c.projectDir() != dir || !isConnected("far") || c.meta.MovedFrom != "" {
		t.Fatal(c.projectDir())
	}
}

func TestRestoreTopic(t *testing.T) {
	topicRig(t)
	c := newTopic(t, map[string]any{"text": "talk", "client_id": "t1"})
	id, dir := c.meta.ID, c.projectDir()
	os.WriteFile(filepath.Join(dir, "note.txt"), []byte("x"), 0o644)
	c.mu.Lock()
	c.meta.Updated = time.Now().Add(-topicShown - time.Hour)
	c.mu.Unlock()
	deleteChat(id, false)
	if rows := deletedRows(t); len(rows) != 1 || !rows[0].Topic || rows[0].Name != "Talk" {
		t.Fatalf("%+v", rows)
	}
	c = restored(t, id)
	if rows, _ := topicList(); len(rows) != 1 || !isFile(filepath.Join(dir, "note.txt")) || c.item("u-t1") == nil {
		t.Fatal("not back whole")
	}
	deleteChat(id, false)
	if s, _ := readChat(filepath.Join(deletedDir(), id+".json")); s != nil {
		outOfTrash(t, s) // nothing of the test's stays there
	}
}
