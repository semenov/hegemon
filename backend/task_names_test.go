package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tasks with the numbers from before are read, found and written as they are, beside those with new ones.
func TestOldKeys(t *testing.T) {
	emptyState(t)
	c := testChat(t, "one")
	c.todos = []Todo{{ID: "old", Key: "hgm-k7f3xq", Title: "The old one", Created: 1}, {ID: "new", Title: "The new one", Created: 2}}
	c.saveTasks()
	key := c.todos[1].Key
	if !isKey(key) || !strings.HasPrefix(key, "t-") || c.todos[0].Key != "hgm-k7f3xq" {
		t.Fatal(c.todos[0].Key, key)
	}
	taskStore.Lock()
	taskStore.byID = nil // as after a restart
	for range 3000 {
		if k := newKey(); !isKey(k) || !strings.ContainsAny(k, "23456789") {
			t.Fatal(k)
		}
		if taskStore.byID == nil {
			taskStore.byID = map[string]*storedTask{}
		}
	}
	taskStore.byID = nil
	taskStore.Unlock()
	for _, k := range []string{"hgm-k7f3xq", "HGM-K7F3XQ", key} {
		if f := findTask(k); len(f) != 1 || !strings.EqualFold(f[0].Key, k) {
			t.Fatal(k, f)
		}
	}
	for _, k := range []string{"hgm-k7f3xq", key} {
		if _, err := os.Stat(filepath.Join(tasksDir(), k+".json")); err != nil {
			t.Error(err)
		}
		if !taskBranch.MatchString(k) || !taskBranch.MatchString(k+"-together") || taskTrailer.FindStringSubmatch("x\n\nTask: " + k)[1] != k || !namesUs("see "+k) || !keyOnly.MatchString(k) {
			t.Error(k)
		}
	}
	if taskBranch.MatchString("t-shirts") || namesUs("a t-shirts shop") {
		t.Error("a word is taken for a key")
	}
}

func TestTaskNames(t *testing.T) {
	emptyState(t)
	c := testChat(t, "one")
	c.todos = []Todo{{ID: "a", Key: "hgm-aaaaaa", Title: "Paint the gate"}, {ID: "b", Key: "t-bbbbb2", Text: strings.Repeat("long ", 50)}}
	c.saveTasks()
	ask := func(since int64) (map[string]string, int64) {
		_, r := taskNames(since)
		m := r.(map[string]any)
		return m["names"].(map[string]string), m["at"].(int64)
	}
	names, at := ask(0)
	if len(names) != 2 || names["hgm-aaaaaa"] != "Paint the gate" || len([]rune(names["t-bbbbb2"])) > nameRoom || at == 0 {
		t.Fatal(names, at)
	}
	if names, _ := ask(at + 1); len(names) != 0 {
		t.Fatal(names)
	}
	if s := keysOnce("hgm-aaaaaa Paint the gate; t-bbbbb2 and more; hgm-aaaaaa Paint the gatepost; hgm-zzzzzz Paint the gate"); s != "hgm-aaaaaa; t-bbbbb2 and more; hgm-aaaaaa Paint the gatepost; hgm-zzzzzz Paint the gate" {
		t.Fatal(s)
	}
	if s := keysNamed("Done: HGM-aaaaaa, hgm-zzzzzz and a/hgm-aaaaaa"); s != "Done: ◆ Paint the gate, hgm-zzzzzz and a/hgm-aaaaaa" {
		t.Fatal(s)
	}
}

// It's told once: in the instructions, and by a note in the chats that go on.
func TestKeysTold(t *testing.T) {
	emptyState(t)
	for _, project := range []string{"one", ""} {
		for _, engine := range []string{"", engineCodex} {
			for _, rev := range []int{commandRev, planningRev} {
				c := newChat(ChatMeta{Project: project, Engine: engine, Started: true, PromptRev: rev})
				if n := strings.Count(strings.Join(c.taskNotes(), "\n"), keyNamed); n != 1 || !c.needsNote() {
					t.Errorf("%q, %q, %d: told %d times", project, engine, rev, n)
				}
			}
			c := newChat(ChatMeta{Project: project, Engine: engine, Started: true, PromptRev: promptRev})
			if n := strings.Count(c.ownPrompt(), keyNamed); c.needsNote() || n != 1 {
				t.Errorf("%q, %q: told again, or %d times in the instructions", project, engine, n)
			}
		}
	}
	if newChat(ChatMeta{Project: "topic/1a2b3c4d", Started: true, PromptRev: commandRev}).tellKeys() {
		t.Error("a topic is told")
	}
	if n := strings.Count(rulesFor(Todo{}, nil, projectRules{}), keyNamed); n != 1 {
		t.Errorf("a task's rules: %d times", n)
	}
}
