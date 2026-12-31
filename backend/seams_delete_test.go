package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A deleted project with work on a task's branch in copy 1; a new project of that name with a copy 1 of its own; the old one restored.
func twoOnes(t *testing.T) (one, back string, id string) {
	topicRig(t)
	one = filepath.Join(conf().ProjectsDir, "one")
	os.RemoveAll(one)
	makeRepo(t, one)
	c := addChat("wt-1", "one")
	c.mu.Lock()
	c.put(&Item{ID: "u1", Kind: "user", Text: "hi"})
	c.todos = []Todo{{ID: "t-wt", Key: "one-task1", Text: "to do", Auto: true, Created: 1}}
	c.saveTasks()
	c.mu.Unlock()
	w := workIn(t, one, 1, "one-task1")
	commit(t, w.Dir, "work.txt", "half\n", "half of it")
	write(t, filepath.Join(w.Dir, "more.txt"), "unfinished\n")
	if status, resp := deleteChat("wt-1", true); status != 200 {
		t.Fatal(resp)
	}
	if s, err := readChat(filepath.Join(deletedDir(), "wt-1.json")); err != nil {
		t.Fatal(err)
	} else {
		t.Cleanup(func() { // nothing of the test's stays in the Trash
			for i, m := range s.Meta.Deleted.Moved {
				if m.inTrash() {
					takeFromTrash(m.To, filepath.Join(t.TempDir(), "gone", strconv.Itoa(i)))
				}
			}
		})
	}
	makeRepo(t, one)
	if _, err := openProject("one"); err != nil {
		t.Fatal(err)
	}
	workIn(t, one, 1, "new-task1")
	r := restored(t, "wt-1")
	return one, r.projectDir(), r.meta.Project
}

func TestSeamRestoredBranchOpens(t *testing.T) {
	one, back, _ := twoOnes(t)
	t.Log(one, back, "\n"+gitRun(t, back, "worktree", "list"))
	n := pickCopy(back, "one-task1", 1, nil)
	w, err := openCopy(back, n, "one-task1", "")
	if err != nil {
		t.Fatalf("the restored task can't go on in a copy: %v", err)
	}
	if read(filepath.Join(w.Dir, "more.txt")) != "unfinished\n" {
		t.Fatal("its work isn't there")
	}
}

func TestSeamRenameRestored(t *testing.T) {
	one, back, _ := twoOnes(t)
	w := workIn(t, back, 1, "other-task") // a task without earlier work gets a copy
	t.Log(w.Dir)
	was := read(filepath.Join(copyDir(one, 1), ".git"))
	if err := moveFolder(back, filepath.Join(conf().ProjectsDir, "renamed")); err != nil {
		t.Fatal(err)
	}
	now := read(filepath.Join(copyDir(one, 1), ".git"))
	if was != now {
		t.Errorf("the other project's copy was taken over:\n%s%s", was, now)
	}
	if !sameRepo(one, copyDir(one, 1)) {
		t.Errorf("copy 1 of the new project one is no longer its own; copies: %v; status there: %s", copiesOf(one), strings.ReplaceAll(gitRun(t, copyDir(one, 1), "status", "--short", "--branch"), "\n", " | "))
	}
}

// The disk is full: the folder is in the Trash by the time the chat can't be written. Deleted again, then restored.
func TestSeamDeleteAgain(t *testing.T) {
	topicRig(t)
	toDelete(t, "again-1")
	before := fileNumber(filepath.Join(cfg.ProjectsDir, "one"))
	os.MkdirAll(chatsDir(), 0o700)
	write(t, deletedDir(), "in the way") // nothing can be written there
	status, resp := deleteChat("again-1", true)
	t.Log(status, resp, "folder there:", isDir(filepath.Join(cfg.ProjectsDir, "one")), "tasks of one in the store:", len(schedulesOf("one")))
	if status == 200 {
		t.Fatal("expected a failure")
	}
	os.Remove(deletedDir())
	if status, resp := deleteChat("again-1", true); status != 200 {
		t.Fatal(resp)
	}
	s, _ := readChat(filepath.Join(deletedDir(), "again-1.json"))
	t.Logf("%+v rows %+v", s.Meta.Deleted, deletedRows(t))
	c := restored(t, "again-1")
	if !isFile(filepath.Join(c.projectDir(), "work.txt")) || fileNumber(c.projectDir()) != before {
		t.Errorf("the folder didn't come back; says it's gone from the Trash: %v", saysNotice(c, "no longer in the Trash"))
	}
	if len(c.todos) != 1 || len(schedulesOf("one")) != 1 {
		t.Errorf("tasks %d, schedules %d", len(c.todos), len(schedulesOf("one")))
	}
}

// A connected project whose folder can't be reached just now is removed, and brought back when it's there again.
func TestSeamConnectedAway(t *testing.T) {
	topicRig(t)
	dir := filepath.Join(realPath(t.TempDir()), "far")
	makeRepo(t, dir)
	name, err := connect(dir, "far")
	if err != nil {
		t.Fatal(err)
	}
	c := addChat("away-1", name)
	c.mu.Lock()
	c.put(&Item{ID: "u1", Kind: "user", Text: "hi"})
	c.todos = []Todo{{ID: "t-away", Key: "far-task1", Text: "to do", Auto: true, Created: 1}}
	c.saveTasks()
	c.mu.Unlock()
	w := workIn(t, dir, 1, "far-task1")
	write(t, filepath.Join(w.Dir, "more.txt"), "unfinished\n")
	os.Rename(dir, dir+"-off")
	if status, resp := deleteChat("away-1", true); status != 200 {
		t.Fatal(resp)
	}
	s, _ := readChat(filepath.Join(deletedDir(), "away-1.json"))
	t.Logf("noted: %+v, copy there: %v", s.Meta.Deleted.Moved, there(w.Dir))
	os.Rename(dir+"-off", dir)
	restored(t, "away-1")
	now, err := openCopy(dir, 1, "far-task1", "")
	if err != nil {
		t.Fatal(err)
	}
	if read(filepath.Join(now.Dir, "more.txt")) != "unfinished\n" {
		t.Error("the unfinished work isn't back, and nothing says where it is")
	}
}

func TestSeamScratchOfDeleted(t *testing.T) {
	topicRig(t)
	t.Cleanup(func() { os.RemoveAll(scratchRoot()) })
	toDelete(t, "scr-1")
	c := getChat("scr-1")
	r := newChat(ChatMeta{ID: "room-scr-1", Of: "scr-1", Project: "one"})
	c.mu.Lock()
	c.todos[0].Room = "room-scr-1"
	c.saveTasks()
	c.mu.Unlock()
	dir := r.scratchDir()
	write(t, filepath.Join(dir, "data", "x"), "needed by unfinished work")
	old := time.Now().Add(-8 * 24 * time.Hour) // begun 8 days ago, nothing new right in it since
	os.Chtimes(dir, old, old)
	dropScratch(time.Now())
	if !there(dir) {
		t.Fatal("gone while the task is open")
	}
	deleteChat("scr-1", true)
	dropScratch(time.Now().Add(time.Hour))
	c = restored(t, "scr-1")
	if !there(dir) {
		t.Errorf("an hour after the deletion the temporary folder of the open task %q is gone", c.todos[0].Text)
	}
}

// The same, a second or more later: are the tasks and schedules back?
func TestSeamDeleteAgainTasks(t *testing.T) {
	topicRig(t)
	toDelete(t, "again-2")
	write(t, deletedDir(), "in the way")
	if status, _ := deleteChat("again-2", true); status == 200 {
		t.Fatal("expected a failure")
	}
	os.Remove(deletedDir())
	time.Sleep(1100 * time.Millisecond)
	if status, resp := deleteChat("again-2", true); status != 200 {
		t.Fatal(resp)
	}
	s, _ := readChat(filepath.Join(deletedDir(), "again-2.json"))
	c := restored(t, "again-2")
	if len(c.todos) != 1 || len(c.doneTodos) != 1 || len(schedulesOf("one")) != 1 {
		t.Errorf("noted %s; back: open %d, done %d, schedules %d", s.Meta.Deleted.Tasks, len(c.todos), len(c.doneTodos), len(schedulesOf("one")))
	}
	for _, x := range storedTasks() {
		t.Log("in the store:", x.ID, "under", x.Project)
	}
}

// A connected project is forgotten already, and the chat couldn't be written: deleted again and restored, it's connected as before.
func TestSeamDeleteConnectedAgain(t *testing.T) {
	topicRig(t)
	dir := filepath.Join(realPath(t.TempDir()), "far")
	makeRepo(t, dir)
	name, err := connect(dir, "far")
	if err != nil {
		t.Fatal(err)
	}
	c := addChat("again-3", name)
	c.mu.Lock()
	c.put(&Item{ID: "u1", Kind: "user", Text: "hi"})
	c.todos = []Todo{{ID: "t-again-3", Key: "far-task1", Text: "to do", Auto: true, Created: 1}}
	c.saveTasks()
	c.mu.Unlock()
	os.MkdirAll(chatsDir(), 0o700)
	write(t, deletedDir(), "in the way")
	if status, _ := deleteChat("again-3", true); status == 200 {
		t.Fatal("expected a failure")
	}
	os.Remove(deletedDir())
	if status, resp := deleteChat("again-3", true); status != 200 {
		t.Fatal(resp)
	}
	c = restored(t, "again-3")
	if c.projectDir() != dir || len(c.todos) != 1 {
		t.Errorf("it's in %s now, not %s; tasks %d", c.projectDir(), dir, len(c.todos))
	}
}
