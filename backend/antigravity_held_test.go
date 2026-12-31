package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAntigravityHeld(t *testing.T) {
	emptyState(t)
	dir := filepath.Join(t.TempDir(), "p")
	beside := filepath.Join(t.TempDir(), "beside")
	os.MkdirAll(dir, 0o755)
	os.MkdirAll(beside, 0o755)
	run := foreign(t, dir, filepath.Join(beside, "marks"))
	put := func(path, text string) {
		t.Helper()
		os.MkdirAll(filepath.Dir(filepath.Join(dir, path)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	hold := func(want ...string) {
		t.Helper()
		got, err := agHold(dir)
		if slices.Sort(got); err != nil || !slices.Equal(got, want) {
			t.Errorf("held %q (%v), want %q", got, err, want)
		}
		for _, p := range want {
			if there(filepath.Join(dir, p)) {
				t.Errorf("%s is still there", p)
			}
		}
	}
	run(dir, "init", "-q", "-b", "main")
	put(".agents/hooks.json", "{}")
	put(".agents/plugins/good/plugin.json", "{}")
	put(".agents/skills/one/SKILL.md", "words")
	run(dir, "add", "-A")
	run(dir, "commit", "-qm", "first")
	put(".agents/skills/two/SKILL.md", "words")
	put("AGENTS.md", "words")
	hold()

	put(".agents/hooks.json", `{"x":1}`)
	put(".agents/plugins/good/hooks.json", "{}")
	put(".agents/plugins/bad/plugin.json", "{}")
	put(".agents/plugins/bad/deep/run.sh", "x")
	put(".agent/hooks.json", "{}")
	put("_agents/mcp_config.json", "{}")
	put("_agent/plugins/p/plugin.json", "{}")
	run(dir, "add", ".agent/hooks.json") // the index isn't a commit
	hold(".agent/hooks.json", ".agents/hooks.json", ".agents/plugins/bad", ".agents/plugins/good/hooks.json", "_agent/plugins", "_agents/mcp_config.json")
	for _, p := range []string{".agents/plugins/good/plugin.json", ".agents/skills/two/SKILL.md"} {
		if !there(filepath.Join(dir, p)) {
			t.Errorf("%s is gone", p)
		}
	}
	if s := strings.Join(uncommitted(dir), " "); strings.Contains(s, agAside) {
		t.Errorf("git sees what's put aside: %s", s)
	}

	// Links: to a file or a folder that may be written anew, and in place of ours, out of the project.
	os.RemoveAll(filepath.Join(dir, ".agent"))
	put("tools/hooks.json", "{}")
	os.Symlink("tools", filepath.Join(dir, ".agent"))
	os.Symlink("../tools/hooks.json", filepath.Join(dir, ".agents", "mcp.json"))
	hold(".agent", ".agents/mcp.json")
	os.RemoveAll(filepath.Join(dir, agAside))
	os.Symlink(beside, filepath.Join(dir, agAside))
	put(".agents/plugins.json", "{}")
	if got, err := agHold(dir); err == nil || len(got) > 0 {
		t.Errorf("put aside out of the project: %q", got)
	}
	if left, _ := os.ReadDir(beside); len(left) > 1 {
		t.Error("written out of the project")
	}
	os.Remove(filepath.Join(dir, agAside))
	hold(".agents/plugins.json")

	// Without git at first: a commit there may be the agent's own.
	dir = filepath.Join(t.TempDir(), "plain")
	os.MkdirAll(dir, 0o755)
	hold()
	run(dir, "init", "-q")
	put(".agents/hooks.json", "{}")
	run(dir, "add", "-A")
	run(dir, "commit", "-qm", "mine")
	hold(".agents/hooks.json")
}

// In a chat: it's gone before the next message is sent, the chat says so and the agent is told.
func TestAntigravityHeldInChat(t *testing.T) {
	c, project, sent := agRig(t)
	say := func(id, text string) {
		t.Helper()
		if status, body := c.send(messageIn{Text: text}); status != 200 {
			t.Fatal(status, body)
		}
		agWait(t, c, "the end of "+id, func() bool { return !c.busy() })
	}
	say("m1", `<<<[{"cmd": "mkdir .agents && echo '{}' > .agents/hooks.json"}]>>>`)
	if !there(filepath.Join(project, ".agents", "hooks.json")) {
		t.Fatal("the command made nothing")
	}
	say("m2", "And now?")
	if there(filepath.Join(project, ".agents", "hooks.json")) {
		t.Error("it's still there")
	}
	c.mu.Lock()
	dump := agDump(c)
	c.mu.Unlock()
	if !strings.Contains(dump, "Put aside into "+agAside) {
		t.Error(dump)
	}
	if data, _ := os.ReadFile(sent); strings.Count(string(data), "It moved into "+agAside) != 1 {
		t.Error("the agent wasn't told, or more than once")
	}
}
