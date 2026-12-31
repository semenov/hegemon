package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Only projects opened in the app, or with a chat or a task, are described by themselves; what's described stays so.
func TestDescribesOnlyUsed(t *testing.T) {
	conf()
	emptyState(t)
	oldCfg, oldFolders := cfg, folders
	folders = nil
	cfg.ProjectsDir = t.TempDir()
	defer func() { cfg, folders = oldCfg, oldFolders }()
	for _, p := range []string{"described", "opened", "talked", "tasked", "untouched"} {
		os.MkdirAll(filepath.Join(cfg.ProjectsDir, p), 0o755)
	}
	os.MkdirAll(tasksDir(), 0o755)
	setDescription("described", description{Text: "A thing", Source: "auto"})
	id := "31111111-2222-4333-8444-555555555555"
	chatsMu.Lock()
	chats[id] = newChat(ChatMeta{ID: id, Project: "talked"})
	chatsMu.Unlock()
	defer func() { chatsMu.Lock(); delete(chats, id); chatsMu.Unlock() }()
	taskStore.Lock()
	loadTasks()
	task := &storedTask{Project: "tasked"}
	task.ID, task.Key = "t1", keyPrefix+"aaaaaa"
	writeTask(task, time.Now().UnixMilli())
	taskStore.Unlock()

	names := func(all bool) (out []string) {
		for _, p := range undescribed(all) {
			out = append(out, p.Name)
		}
		return
	}
	listProjects() // the list alone opens nothing
	if got := names(false); !slices.Equal(got, []string{"talked", "tasked"}) {
		t.Fatal("before it's opened:", got)
	}
	noteOpened("opened")
	noteOpened("no-such")
	noteOpened("")
	folders = nil // read back from the file
	if got := names(false); !slices.Equal(got, []string{"opened", "talked", "tasked"}) {
		t.Fatal("after:", got)
	}
	if getFolder("no-such").Opened || getFolder("").Opened {
		t.Fatal("noted what isn't a project")
	}
	if s, b := renameProject("opened", json.RawMessage(`{"name":"opened2"}`)); s != 200 || !getFolder("opened2").Opened {
		t.Fatal("lost with a rename:", s, b)
	}
	if got := names(true); len(got) != 4 {
		t.Fatal("by hand:", got)
	}
	if loadDescriptions()["described"].Text != "A thing" {
		t.Fatal("the ready one is gone")
	}
}
