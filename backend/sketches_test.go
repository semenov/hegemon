package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The old sketches become projects at a start: folders, Claude's files, tasks and conversations go
// along, nothing is overwritten, and a second start finds nothing to do.
func TestMoveSketches(t *testing.T) {
	sent := focusSetup(t)
	oldHome := homeDir
	homeDir = realPath(t.TempDir())
	defer func() { homeDir = oldHome }()
	cfg.ProjectsDir, cfg.SketchesDir = filepath.Join(homeDir, "Dev"), filepath.Join(homeDir, "Sketches")
	write := func(path, text string) {
		t.Helper()
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string { b, _ := os.ReadFile(path); return string(b) }
	sk := func(p ...string) string { return filepath.Join(append([]string{cfg.SketchesDir}, p...)...) }
	dev := func(p ...string) string { return filepath.Join(append([]string{cfg.ProjectsDir}, p...)...) }

	write(sk("CLAUDE.md"), "# Sketches")
	for _, n := range []string{"plain", "taken", "served", "cut", "routed", "busy", "no-chat"} {
		write(sk(n, "NOTES.md"), n)
	}
	write(dev("taken", "mine.txt"), "the user's")
	write(filepath.Join(homeDir, "Library", "LaunchAgents", "x.plist"), "<string>"+sk("served", "server")+"</string>")
	add := func(id, name string) *Chat {
		c := addChat(id, name)
		c.mu.Lock() // a save begun by the first of these runs beside the second
		c.meta.Idea, c.meta.Title = true, name
		c.put(&Item{ID: "u1", Kind: "user", Text: "remember walnut"})
		c.put(&Item{ID: "a1", Kind: "text", State: "done", Text: "[notes](" + sk(name, "NOTES.md") + ")"})
		c.mu.Unlock()
		write(filepath.Join(claudeProjectDir(sk(name)), id+".jsonl"), "transcript")
		return c
	}
	plain := add("aaaaaaaa-1111-4222-8333-000000000001", "plain")
	taken := add("aaaaaaaa-1111-4222-8333-000000000002", "taken")
	served := add("aaaaaaaa-1111-4222-8333-000000000003", "served")
	cut := add("aaaaaaaa-1111-4222-8333-000000000004", "cut")
	routed := add("aaaaaaaa-1111-4222-8333-000000000005", "routed")
	gone := add("aaaaaaaa-1111-4222-8333-000000000006", "gone")
	routed.meta.Engine, routed.meta.Session = "opencode", "ses_1"
	// The last start was cut off right after the folder's move.
	cut.meta.MovingTo = "cut"
	os.MkdirAll(cfg.ProjectsDir, 0o755)
	os.Rename(sk("cut"), dev("cut"))
	taskStore.Lock()
	loadTasks()
	writeTask(&storedTask{Todo: Todo{ID: "T", Key: "hgm-tttttt", Text: "later"}, Project: "idea/plain", Status: stNew}, time.Now().UnixMilli())
	taskStore.Unlock()

	moveSketches()

	for name, c := range map[string]*Chat{"plain": plain, "taken-2": taken, "served": served, "cut": cut, "routed": routed, "gone": gone} {
		if c.meta.Idea || c.meta.Project != name || c.meta.MovingTo != "" || c.projectDir() != dev(name) {
			t.Errorf("%s: %+v", name, c.meta)
		}
		if read(filepath.Join(claudeProjectDir(dev(name)), c.meta.ID+".jsonl")) != "transcript" {
			t.Errorf("%s: Claude's files didn't come along", name)
		}
		if name != "gone" && read(dev(name, "NOTES.md")) == "" {
			t.Errorf("%s: its files", name)
		}
	}
	if read(dev("taken", "mine.txt")) != "the user's" || isFile(dev("taken", "NOTES.md")) {
		t.Error("the user's own folder was touched")
	}
	if read(dev("no-chat", "NOTES.md")) == "" || read(dev("busy", "NOTES.md")) == "" {
		t.Error("folders with no chat stayed")
	}
	if to, _ := os.Readlink(sk("served")); runtime.GOOS == "darwin" && (to != dev("served") || read(sk("served", "NOTES.md")) != "served") {
		t.Error("nothing at the place launchd knows")
	}
	if left := foldersIn(cfg.SketchesDir); len(left) != 0 || isFile(sk("CLAUDE.md")) {
		t.Error("left:", left)
	}
	if found := findTask("hgm-tttttt"); len(found) != 1 || found[0].Project != "plain" || found[0].Chat != plain.meta.ID {
		t.Errorf("its task: %+v", found)
	}
	if routed.meta.Session != "" || !strings.Contains(routed.meta.Handoff, "remember walnut") || !strings.Contains(routed.meta.Handoff, "it was "+sk("routed")) {
		t.Errorf("opencode: %+v", routed.meta)
	}
	backups, _ := filepath.Glob(filepath.Join(stateDir, "before-projects-*"))
	if len(backups) != 1 || !isFile(filepath.Join(backups[0], "Sketches-CLAUDE.md")) {
		t.Error("the copy from before:", backups)
	}
	// What an old answer links opens still, under the new name too.
	if p := nowAt(sk("taken", "NOTES.md")); p != dev("taken-2", "NOTES.md") {
		t.Error("an old link:", p)
	}

	n := len(plain.items)
	moveSketches()
	if again, _ := filepath.Glob(filepath.Join(stateDir, "before-projects-*")); len(again) != 1 || len(plain.items) != n {
		t.Error("a second start did something")
	}

	// It hears of it all with the next message.
	if status, resp := plain.send(messageIn{Text: "go on"}); status != 200 {
		t.Fatal(status, resp)
	}
	waitFor(t, "the message", func() bool { return strings.Contains(read(sent), "go on") })
	s := read(sent)
	for _, want := range []string{"it was " + sk("plain") + ", now it's " + dev("plain"), "ordinary project now", "The work itself is done as tasks", "There are no sketches any more, only projects"} {
		if strings.Count(s, want) != 1 {
			t.Errorf("%d times: %s", strings.Count(s, want), want)
		}
	}
}

// A chat whose Claude outlived the last server stays where it is, and works on.
func TestSketchStillRunning(t *testing.T) {
	focusSetup(t)
	c := addChat(newUUID(), "busy") // its own: these tests may run in two copies of the project at once, and it looks at all processes
	c.meta.Idea, c.meta.Title = true, "busy"
	os.MkdirAll(filepath.Join(cfg.SketchesDir, "busy"), 0o755)
	p := startSleeper(t, c.meta.ID)
	waitFor(t, "the process", func() bool { return chatsRunning()[c.meta.ID] })
	moveSketches()
	if !c.meta.Idea || !isFolder(c.projectDir()) || !c.workIsTasks() {
		t.Fatalf("moved from under it: %+v", c.meta)
	}
	p()
	waitFor(t, "its end", func() bool { return !chatsRunning()[c.meta.ID] })
	moveSketches()
	if c.meta.Idea || !isFolder(filepath.Join(cfg.ProjectsDir, "busy")) {
		t.Fatalf("still there: %+v", c.meta)
	}
}

// Starts within one second each make a copy of their own.
func TestSketchBackupTwice(t *testing.T) {
	focusSetup(t)
	seen := map[string]bool{}
	for range 3 {
		dir, err := backupState()
		if err != nil || seen[dir] || !isFolder(dir) {
			t.Fatal(dir, err, seen)
		}
		seen[dir] = true
	}
}

// New: a project at once, named after the message, with a word on what it is.
func TestNewNamed(t *testing.T) {
	sent := focusSetup(t)
	status, resp := createChat(mustJSON(map[string]any{"idea": true, "client_id": "n1"}))
	if status != 400 {
		t.Fatal(status, resp)
	}
	if err := newProjectFolder("one-more"); err != nil {
		t.Fatal(err)
	}
	status, resp = startNew("one-more", true, messageIn{Text: "what loads the CPU?"}, "", "")
	s, ok := resp.(Summary)
	if !ok || s.Idea || s.Project != "one-more" {
		t.Fatalf("%d %+v", status, resp)
	}
	waitFor(t, "the note", func() bool {
		b, _ := os.ReadFile(sent)
		return strings.Contains(string(b), "This is a new project") && strings.Contains(string(b), "NOTES.md")
	})
	if nameFree("one") || runtime.GOOS == "darwin" && nameFree("ONE") || nameFree("one-more") || freeName("two") != "two-2" {
		t.Fatal("a taken name is given")
	}
}

// startSleeper runs something as a chat's Claude does, with the chat in its environment.
func startSleeper(t *testing.T, chat string) (stop func()) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestSleeper$") // ps shows no environment of /bin/sleep's
	cmd.Env = append(os.Environ(), "HEGEMON_CHAT="+chat, "HEGEMON_SLEEPER=1", "TOWER_STATE="+t.TempDir())
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stop = func() { cmd.Process.Kill(); cmd.Wait() }
	t.Cleanup(stop)
	return stop
}

func TestSleeper(t *testing.T) {
	if os.Getenv("HEGEMON_SLEEPER") == "" {
		t.Skip("only for TestSketchStillRunning")
	}
	time.Sleep(time.Minute)
}
