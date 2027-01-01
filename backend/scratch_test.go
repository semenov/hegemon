package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A session's temporary folder goes a day after its tasks are over, and not while anything still needs it.
func TestScratch(t *testing.T) {
	r := newAutoRig(t)
	t.Cleanup(func() { os.RemoveAll(scratchRoot()) })
	later := func(d time.Duration) { dropScratch(time.Now().Add(d)) }
	mark := func(room string) string {
		c := newChat(ChatMeta{ID: room, Of: r.c.meta.ID})
		if env := c.localEnv(); !slices.Contains(env, "LUNOKOD_TMP="+scratchOf(room)) {
			t.Fatal(env)
		}
		write(t, filepath.Join(scratchOf(room), "x.txt"), "x")
		return scratchOf(room)
	}
	if env := strings.Join(r.c.localEnv(), " "); strings.Contains(env, "LUNOKOD_TMP") {
		t.Fatal("a chat has one too: ", env)
	}
	now := time.Now().UnixMilli()
	over, open, named, next, lost := mark("r-over"), mark("r-open"), mark("r-named"), mark("r-next"), mark("r-lost")
	r.c.mu.Lock()
	todos, done := r.c.todos, r.c.doneTodos
	r.c.doneTodos = []Todo{
		{ID: "a", Room: "r-over", Done: now, Result: "done"},
		{ID: "b", Room: "r-open", Done: now},
		{ID: "c", Room: "r-named", Done: now, Result: "The table: " + named + "/x.txt"},
		{ID: "d", Room: "r-next", Done: now},
	}
	r.c.todos = []Todo{{ID: "e", Room: "r-open", Skipped: "which?"}, {ID: "f", Follows: true, Continues: &Continued{ID: "d"}}}
	r.c.mu.Unlock()
	defer func() {
		r.c.mu.Lock()
		r.c.todos, r.c.doneTodos = todos, done
		r.c.mu.Unlock()
	}()
	later(scratchIdle - time.Hour)
	if !there(over) {
		t.Fatal("too early")
	}
	// A program that was started from there and still runs.
	cmd := exec.Command("/bin/sleep", "60")
	cmd.Dir = over
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	later(scratchIdle + time.Hour)
	if !there(over) {
		t.Fatal("gone from under a program")
	}
	cmd.Process.Kill()
	cmd.Wait()
	later(scratchIdle + time.Hour)
	if there(over) {
		t.Fatal("it stays")
	}
	for _, d := range []string{open, named, next, lost} {
		if !there(filepath.Join(d, "x.txt")) {
			t.Error("gone, though it's needed: ", d)
		}
	}
	later(scratchLong + time.Hour)
	if there(lost) || there(named) || !there(open) || !there(next) {
		t.Error("after a week: the one nobody knows of and the one a report names go, the needed ones stay")
	}
}

// Nobody else's folder is taken for ours, nor what a link leads to.
func TestScratchForeign(t *testing.T) {
	emptyState(t)
	far := t.TempDir()
	write(t, filepath.Join(far, "r", "x.txt"), "x")
	os.RemoveAll(scratchRoot())
	os.Symlink(far, scratchRoot())
	defer os.Remove(scratchRoot())
	c := newChat(ChatMeta{ID: "r-0000000", Of: "x"})
	if d := c.scratchDir(); strings.HasPrefix(d, scratchRoot()) {
		t.Error(d)
	}
	dropScratch(time.Now().Add(100 * scratchLong))
	if !there(filepath.Join(far, "r", "x.txt")) {
		t.Error("removed through a link")
	}
}

// Only what really lies there is written without a question.
func TestInScratch(t *testing.T) {
	emptyState(t)
	t.Cleanup(func() { os.RemoveAll(scratchRoot()) })
	c := newChat(ChatMeta{ID: "r-0000001", Of: "x"})
	dir, far := c.scratchDir(), t.TempDir()
	os.Symlink(far, filepath.Join(dir, "link"))
	write(t, filepath.Join(far, "x.txt"), "x")
	os.Symlink(filepath.Join(far, "x.txt"), filepath.Join(dir, "file"))
	for path, want := range map[string]bool{
		dir + "/a.py": true, dir + "/new/deep/a.py": true, realPath(dir) + "/a.py": true,
		dir + "/link/x.txt": false, dir + "/link/new/x.txt": false, dir + "/file": false, dir + "/../other/a": false, far + "/x.txt": false, "a.py": false, "": false, dir: false,
	} {
		if c.inScratch(path) != want {
			t.Error(path, !want)
		}
	}
	if newChat(ChatMeta{ID: "r-0000001"}).inScratch(dir + "/a.py") {
		t.Error("a chat has none")
	}
}

// Once in every chat's instructions and in every task's rules, by a note once in chats that go on.
func TestCleanTold(t *testing.T) {
	newNewsRig(t)
	for _, project := range []string{"one", ""} {
		for _, rev := range []int{cleanRev - 1, inboxRev, inboxRev - 1} {
			c := newChat(ChatMeta{Project: project, Started: true, PromptRev: rev})
			if note := c.promptNote(); !c.needsNote() || strings.Count(note, cleanPrompt) != 1 {
				t.Errorf("%q, %d: %s", project, rev, note)
			}
			if c.meta.PromptRev = promptRev; c.needsNote() {
				t.Errorf("%q: told again", project)
			}
			for engine, text := range map[string]string{"claude": c.claudeInstructions(), "codex": c.cxInstructions(), "opencode": c.ocInstructions(), "antigravity": c.agInstructions()} {
				if strings.Count(text, cleanPrompt) != 1 {
					t.Errorf("%s, %q: there %d times", engine, project, strings.Count(text, cleanPrompt))
				}
			}
		}
	}
	for name, rules := range map[string]string{"autoRules": autoRules, "readRules": readRules, "copyRules": copyRulesText} {
		if strings.Count(rules, cleanTask) != 1 {
			t.Error(name)
		}
	}
}
