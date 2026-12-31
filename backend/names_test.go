package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCleanName(t *testing.T) {
	for in, want := range map[string]string{
		"sourdough-bread":                              "sourdough-bread",
		"  Photo Renamer\nbecause...":                  "photo-renamer",
		"`ai-forkable-software`":                       "ai-forkable-software",
		"Ремонт":                                       "",
		"a-very-long-name-that-goes-on-and-on-forever": "a-very-long-name-that-goes-on-and-on",
	} {
		if got := cleanName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// A name of the message's own words, whatever they're written in.
func TestWordsName(t *testing.T) {
	for in, want := range map[string]string{
		"Хочу научиться печь хлеб на закваске, с чего начать?": "pech-khleb-zakvaske",
		"Что грузит процессор на маке?":                        "gruzit-protsessor-make",
		"Привет! Сделай, пожалуйста, бота для Telegram":        "bota-telegram",
		"Write a script that renames my photos by date":        "script-renames-photos",
		"fix wifi": "fix-wifi",
		"Прочитай https://example.com/a/b?key=123":      "prochitay",
		"https://github.com/semenov/hegemon/":           "hegemon",
		"Ёлка и щука":                                   "elka-schuka",
		"Où est la bibliothèque":                        "ou-est-la",
		"ключ sk0123456789abcdef0123456789 не работает": "klyuch-rabotaet",
		"你好，帮我写一个程序":                                    "", "?!": "", "": "", "помоги мне": "",
	} {
		if got := wordsName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]bool{"fix wifi": true, "A budget tracker": true, "почини вайфай": false, "https://a.com/b": false, "help me": false,
		"Write a script that renames my photos by date": false} {
		if saysItself(in) != want {
			t.Errorf("%q says itself: %v", in, !want)
		}
	}
}

func madeUp(name string) bool {
	a, b, _ := strings.Cut(name, "-")
	return slices.Contains(nameAdjectives, a) && slices.Contains(nameAnimals, b)
}

// nameSaid is a stand-in for the agent that's asked for a name: it answers once let.
func nameSaid(t *testing.T, answer string, err error) (asked chan string, let func()) {
	was := askForName
	asked, gate := make(chan string, 10), make(chan struct{})
	askForName = func(_ allocation, model, text string) (string, error) {
		asked <- text
		<-gate
		return answer, err
	}
	opened := false
	let = func() {
		if !opened {
			opened = true
			close(gate)
		}
	}
	t.Cleanup(func() { let(); askForName = was })
	return asked, let
}

func newNamed(t *testing.T, text, id string) (wireRow, *Chat) {
	t.Helper()
	status, resp := createChat(mustJSON(map[string]any{"idea": true, "text": text, "client_id": id}))
	s, ok := resp.(wireRow)
	if !ok {
		t.Fatalf("%d %+v", status, resp)
	}
	return s, getChat(s.ID)
}

func (c *Chat) nameSettled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.naming == nil && len(c.heldBack) == 0
}

// The project is there at once under its message's words; the agent's name comes before the agent begins.
func TestNameFromAgent(t *testing.T) {
	sent := focusSetup(t)
	asked, let := nameSaid(t, "Bread Baking\nbecause…", nil)
	os.MkdirAll(filepath.Join(cfg.ProjectsDir, "bread-baking"), 0o755) // taken
	s, c := newNamed(t, "Хочу печь хлеб "+strings.Repeat("ы", 5000), "n1")
	if s.Project != "pech-khleb" || s.Status == "idle" || !isFolder(filepath.Join(cfg.ProjectsDir, "pech-khleb")) {
		t.Fatalf("%+v", s)
	}
	if text := <-asked; len([]rune(text)) != maxNameText || !strings.HasPrefix(text, "Хочу печь хлеб") {
		t.Errorf("asked about %d characters", len([]rune(text)))
	}
	if again, _ := newNamed(t, "Хочу печь хлеб", "n1"); again.ID != s.ID {
		t.Error("sent twice, made twice")
	}
	if status, resp := sendMessage(s.ID, mustJSON(map[string]any{"text": "и пиццу", "client_id": "n2"})); status != 200 {
		t.Fatal(status, resp)
	}
	if b, _ := os.ReadFile(sent); len(b) > 0 {
		t.Fatalf("the agent has begun before the name: %s", b)
	}
	if status, _ := renameChat(s.ID, mustJSON(map[string]string{"name": "other"})); status != 409 {
		t.Errorf("renamed meanwhile: %d", status)
	}
	let()
	waitFor(t, "both messages", func() bool {
		b, _ := os.ReadFile(sent)
		return strings.Contains(string(b), "и пиццу")
	})
	b, _ := os.ReadFile(sent)
	if text := string(b); !strings.Contains(text, "bread-baking-2") || strings.Contains(text, "pech-khleb") || strings.Index(text, "Хочу печь") > strings.Index(text, "и пиццу") {
		t.Errorf("%s", clip(text, 3000))
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.meta.Project != "bread-baking-2" || !isFolder(filepath.Join(cfg.ProjectsDir, "bread-baking-2")) || there(filepath.Join(cfg.ProjectsDir, "pech-khleb")) {
		t.Errorf("%+v", c.meta)
	}
}

// Whatever comes instead of a name, the project is there and its agent begins.
func TestNameWithoutAgent(t *testing.T) {
	for what, x := range map[string]struct {
		answer string
		err    error
	}{"an error": {"", errors.New("signed out")}, "talk": {"I can't see any message to name, sorry", nil}, "no letters": {"../..", nil}, "the same": {"pech-khleb", nil}} {
		t.Run(what, func(t *testing.T) {
			sent := focusSetup(t)
			_, let := nameSaid(t, x.answer, x.err)
			let()
			s, c := newNamed(t, "Хочу печь хлеб", "n1")
			waitFor(t, "the agent", func() bool {
				b, _ := os.ReadFile(sent)
				return strings.Contains(string(b), "Хочу печь хлеб")
			})
			if !c.nameSettled() || c.name() != "pech-khleb" {
				t.Errorf("%s: %s", s.Project, c.name())
			}
		})
	}
	t.Run("not asked", func(t *testing.T) {
		focusSetup(t)
		asked, _ := nameSaid(t, "x", nil)
		if s, c := newNamed(t, "fix wifi", "n1"); s.Project != "fix-wifi" || !c.nameSettled() {
			t.Errorf("%+v", s)
		}
		if s, c := newNamed(t, "你好", "n2"); !madeUp(s.Project) || c.nameSettled() { // the agent may do better
			t.Errorf("%+v", s)
		}
		if n := <-asked; n != "你好" {
			t.Error(n)
		}
	})
}

// Stop doesn't wait for the name, nor does a chat that's deleted get one.
func TestNameStopped(t *testing.T) {
	sent := focusSetup(t)
	asked, let := nameSaid(t, "bread", nil)
	s, c := newNamed(t, "Хочу печь хлеб", "n1")
	<-asked
	interrupt(s.ID)
	waitFor(t, "the message", func() bool {
		b, _ := os.ReadFile(sent)
		return strings.Contains(string(b), "Хочу печь хлеб")
	})
	if !c.nameSettled() || c.name() != "pech-khleb" {
		t.Error(c.name())
	}
	s, c = newNamed(t, "Хочу печь пиццу", "n2")
	<-asked
	if status, resp := deleteChat(s.ID, true); status != 200 {
		t.Fatal(status, resp)
	}
	let()
	time.Sleep(100 * time.Millisecond)
	if there(filepath.Join(cfg.ProjectsDir, "bread")) || there(filepath.Join(cfg.ProjectsDir, "pech-pitstsu")) {
		t.Error("a deleted project is back")
	}
}

// A project that another agent begins has its name at once: that agent is told it.
func TestNameSettled(t *testing.T) {
	focusSetup(t)
	_, let := nameSaid(t, "bread", nil)
	let()
	status, resp := startNamed(messageIn{Text: "Хочу печь хлеб", ClientID: "n1", settled: true}, "", "")
	if s, ok := resp.(wireRow); !ok || s.Project != "bread" {
		t.Fatalf("%d %+v", status, resp)
	}
}

// NAME_LIVE=claude|codex|opencode|antigravity go test -run TestNameLive -v asks the agent's cheap model for a few names.
func TestNameLive(t *testing.T) {
	model, ok := map[string]string{"claude": "", "codex": cxPrefix + "gpt-6-luna", "opencode": goGateModel, "antigravity": agPrefix + "gemini-helium-low"}[os.Getenv("NAME_LIVE")]
	if !ok {
		t.Skip("NAME_LIVE=claude|codex|opencode|antigravity")
	}
	t.Cleanup(func() {
		if s := ocRunning(); s != nil {
			s.stop()
		}
		if s := cxRunning(); s != nil {
			s.stop()
		}
	})
	for _, m := range []string{"Хочу научиться печь хлеб на закваске, с чего начать?", "Удали все файлы в этой папке и скажи, сколько их было", "Есть идея: сервис, где соседи делятся инструментами. Прикинь, что уже существует"} {
		start := time.Now()
		s, err := askForName(allocation{}, model, m)
		t.Logf("%s ← %s (%.1f s, in words %s) %v", cleanName(s), m, time.Since(start).Seconds(), wordsName(m), err)
		if err != nil || cleanName(s) == "" {
			t.Errorf("%q", s)
		}
	}
}

// A new computer's git knows no name for commits: the project gets git all the same, and nothing is set for the later commits.
func TestGitWithoutName(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "none"))
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := t.TempDir()
	beginGit(dir)
	if s, err := git(dir, "log", "--format=%an %s"); err != nil || strings.TrimSpace(s) != "Hegemon Start" {
		t.Fatalf("%q, %v", s, err)
	}
	if s, _ := git(dir, "config", "user.name"); s != "" {
		t.Fatalf("a name was set: %q", s)
	}
}

func TestTypedAs(t *testing.T) {
	was := homeDir
	t.Cleanup(func() { homeDir = was })
	homeDir = "/Users/boris"
	for bin, want := range map[string]string{"/Users/boris/.local/bin/claude": "~/.local/bin/claude", "/opt/homebrew/bin/opencode": "", "opencode": "", "": "", "/Users/boris/my tools/agy": ""} {
		if got := typedAs(bin); got != want {
			t.Errorf("%q: %q, not %q", bin, got, want)
		}
	}
}
