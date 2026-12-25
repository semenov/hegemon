package main

import (
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Tests never write to the real server's state folder: they share one of their own, and a test that
// needs it empty calls emptyState. Don't set stateDir in a test: a chat saves itself a second after
// a change, so late saves went to the real folder, put back by then, and test chats showed in the
// user's list (Dec 22). With TOWER_STATE (TestDictation, TestSend) that folder is used.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "runner" { // long_test.go: the runner is this program
		if cmdRunner(os.Args[2:]) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	if os.Getenv("TOWER_STATE") != "" {
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "hegemon-test")
	if err != nil {
		log.Fatal(err)
	}
	realStateDir, stateDir = stateDir, dir
	agLimitsAfter = time.Hour
	balanceAfter = time.Hour // its timer outlived its test, read what the next one was replacing (homeDir), and asked the real OpenRouter
	syncWrites, ownsState = false, true
	tailsReady.Store(true)
	pagesReady.Store(true)
	checkKept, checkSaved = keptIsChat, diskIsKept // every save in every test (saving_test.go)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// emptyState gives the test an empty state folder, and empties it after.
func emptyState(t *testing.T) {
	sent.Lock()
	sent.path = ""
	sent.Unlock()
	os.Remove(filepath.Join(stateDir, "sent.json"))
	if realStateDir == "" {
		t.Skip("empties the state folder: run it without TOWER_STATE")
	}
	clean := func() {
		files, _ := os.ReadDir(stateDir)
		for _, f := range files {
			os.RemoveAll(filepath.Join(stateDir, f.Name()))
		}
		settingsMu.Lock()
		settingsNow = nil
		settingsMu.Unlock()
		taskStore.Lock()
		taskStore.byID = nil
		taskStore.Unlock()
		linkStore.Lock()
		linkStore.byID = nil
		linkStore.Unlock()
		placesMu.Lock()
		places = nil
		placesMu.Unlock()
	}
	clean()
	t.Cleanup(clean)
}

var realStateDir string // to read a real chat (TestDictation)

// testChat is a chat outside the list, with no save left waiting when the test ends.
func testChat(t *testing.T, id string) *Chat {
	c := newChat(ChatMeta{ID: id, Project: "p"})
	t.Cleanup(func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.saveTimer != nil {
			c.saveTimer.Stop()
		}
		c.file.flush() // one under way ends before the folder is emptied
	})
	return c
}
