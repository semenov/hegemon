package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// One-line project descriptions for the project picker, Tower's own (the user asked to drop the
// dependency on hangar, which made them before): descriptions.json in the state folder, written
// by `claude -p --model haiku` from each project's README and file list. The server describes
// projects that have none an hour after it starts and every 6 hours after, but only those the user
// has opened in the app or that have a chat or a task: the rest of the folder would be described on
// their limits, unasked. The first start
// takes hangar's file as it is, so the 135 there aren't made again. Ported from hangar's
// describe.go.

type description struct {
	Text      string    `json:"text"`
	Source    string    `json:"source"` // auto | manual (hangar's), kept as they were
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	descMu     sync.Mutex
	descFailed = map[string]time.Time{} // when describing a project last failed: not again for a day
)

func descPath() string { return filepath.Join(stateDir, "descriptions.json") }

func hangarDescPath() string {
	return filepath.Join(stateHome(), "claude-manager", "descriptions.json")
}

func loadDescriptions() map[string]description {
	descMu.Lock()
	defer descMu.Unlock()
	return readDescriptions()
}

func setDescription(name string, d description) error {
	descMu.Lock()
	defer descMu.Unlock()
	m := readDescriptions()
	m[name] = d
	data, _ := json.MarshalIndent(m, "", "  ")
	tmp := descPath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, descPath())
}

func dropDescription(name string) {
	descMu.Lock()
	defer descMu.Unlock()
	m := readDescriptions()
	if _, ok := m[name]; ok {
		delete(m, name)
		data, _ := json.MarshalIndent(m, "", "  ")
		writeWhole(descPath(), data, 0o644)
	}
}

// readDescriptions reads the file (descMu held); the first time, it starts from hangar's.
func readDescriptions() map[string]description {
	m := map[string]description{}
	data, err := os.ReadFile(descPath())
	if os.IsNotExist(err) {
		if data, err = os.ReadFile(hangarDescPath()); err == nil {
			os.MkdirAll(stateDir, 0o755)
			os.WriteFile(descPath(), data, 0o644)
			log.Printf("descriptions: took the older program's")
		}
	}
	if err == nil {
		json.Unmarshal(data, &m)
	}
	return m
}

// projectDescription is what the picker shows; empty projects say so, checked live.
func projectDescription(name string, empty bool, descs map[string]description) string {
	if d, ok := descs[name]; ok && d.Source == "manual" {
		return d.Text
	}
	if empty {
		return "Empty project"
	}
	return descs[name].Text
}

// describeLoop describes the projects that have no description, now and then.
func describeLoop() {
	time.Sleep(time.Hour) // not while the Mac is busy starting up and chats resume
	for {
		if anyTalk() {
			describeMissing(false)
		}
		time.Sleep(6 * time.Hour)
	}
}

// anyTalk: somebody has written to an agent from here. Before that nothing of the projects goes to anybody's model: the app asks for the
// consent with the first words, and says there that projects are described (ios/Hegemon/Model/Consent.swift).
func anyTalk() bool { return len(allChats()) > 0 || len(allTopics()) > 0 || len(storedTasks()) > 0 }

// usedProjects are those the user has to do with: opened in the app, or with a chat or a task.
func usedProjects() map[string]bool {
	used := map[string]bool{}
	foldersMu.Lock()
	for name, st := range readFolders() {
		if st.Opened {
			used[name] = true
		}
	}
	foldersMu.Unlock()
	for _, c := range allChats() {
		if !c.lockSoon() {
			continue
		}
		if !c.meta.Idea {
			used[c.meta.Project] = true
		}
		c.mu.Unlock()
	}
	for _, t := range storedTasks() {
		used[t.Project] = true
	}
	return used
}

// undescribed are the projects with no description; without all, only the used ones.
func undescribed(all bool) []projectAt {
	descs := loadDescriptions()
	var used map[string]bool
	if !all {
		used = usedProjects()
	}
	var out []projectAt
	for _, p := range allProjects() {
		if descs[p.Name].Text == "" && (all || used[p.Name]) {
			out = append(out, p)
		}
	}
	return out
}

func describeMissing(all bool) {
	for _, p := range undescribed(all) {
		name, dir := p.Name, p.Dir
		if t, ok := descFailed[name]; ok && time.Since(t) < 24*time.Hour {
			continue
		}
		if l := look(dir, 0); l.State != lookThere || l.Empty {
			continue
		}
		text, err := generateDescription(name, dir)
		if err != nil && err != errEmpty { // models misfire now and then; one retry
			text, err = generateDescription(name, dir)
		}
		if err != nil {
			descFailed[name] = time.Now()
			log.Printf("describe %s: %v", name, err)
			continue
		}
		setDescription(name, description{Text: text, Source: "auto", UpdatedAt: time.Now()})
		log.Printf("describe %s: %s", name, text)
	}
}

const describePrompt = `You have no tools; answer from the text below only, even if it is thin. Write a one-line description (max 90 characters, English, no trailing period, don't start with the project's name) of this project, for a list of projects. Say what it is or does, concretely. Reply with the description only.`

var errEmpty = fmt.Errorf("empty project")

// isEmptyProject: nothing in the folder but dotfiles (a fresh `git init` counts as empty).
func isEmptyProject(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".") || e.Name() == ".mcp.json" {
			return false
		}
	}
	return true
}

// projectContext is what Claude sees: the file list and the start of the docs and manifests.
func projectContext(dir string) (string, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	var names []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") && e.Name() != ".mcp.json" {
			continue
		}
		n := e.Name()
		if e.IsDir() {
			n += "/"
			// One level down, so folders of folders still say something.
			if sub, err := os.ReadDir(filepath.Join(dir, e.Name())); err == nil && e.Name() != "node_modules" {
				var inner []string
				for _, se := range sub {
					if !strings.HasPrefix(se.Name(), ".") {
						inner = append(inner, se.Name())
					}
				}
				if len(inner) > 0 {
					n += "{" + strings.Join(firstN(inner, 8), ", ") + "}"
				}
			}
		}
		names = append(names, n)
	}
	if len(names) == 0 {
		return "", false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Project folder: %s\nFiles: %s\n", filepath.Base(dir), strings.Join(firstN(names, 40), " "))
	budget := 6000
	add := func(file string, limit int) {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || budget <= 0 {
			return
		}
		data = bytes.ToValidUTF8(data[:min(len(data), limit, budget)], nil)
		fmt.Fprintf(&b, "\n--- %s ---\n%s\n", file, data)
		budget -= len(data)
	}
	for _, f := range []string{"README.md", "README", "readme.md", "CLAUDE.md", "NOTES.md", "package.json", "go.mod", "Cargo.toml", "pyproject.toml"} {
		add(f, 3000)
	}
	if budget == 6000 { // no docs or manifests: show some source
		for _, n := range names {
			switch filepath.Ext(n) {
			case ".go", ".py", ".ts", ".js", ".swift", ".html", ".rs", ".md", ".txt":
				add(n, 1500)
			}
		}
	}
	return b.String(), true
}

func firstN(s []string, n int) []string {
	if len(s) > n {
		return append(s[:n:n], fmt.Sprintf("… (%d more)", len(s)-n))
	}
	return s
}

// generateDescription asks Claude (a small model, no tools, nothing saved) to describe a project.
func generateDescription(name, dir string) (string, error) {
	ctxText, ok := projectContext(dir)
	if !ok {
		return "", errEmpty
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, claudeBin(), "-p", "--model", "haiku", "--tools", "",
		"--no-session-persistence", "--strict-mcp-config", "--setting-sources", "user", "--output-format", "json")
	cmd.Dir = os.TempDir() // not the project: its CLAUDE.md, hooks and MCP servers stay out of it
	cmd.Env = cleanEnv()
	cmd.Stdin = strings.NewReader(describePrompt + "\n\n" + ctxText)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("claude -p: %v %s", err, strings.TrimSpace(errb.String()))
	}
	text := strings.TrimSpace(allocation{Purpose: "description", Project: name}.haikuResult(out.String()))
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = text[:i]
	}
	text = strings.TrimSuffix(strings.Trim(text, `"' `), ".")
	if !plausible(text) {
		return "", fmt.Errorf("unusable answer: %q", clip(text, 80))
	}
	return text, nil
}

// plausible rejects answers that aren't a description: attempted tool calls, questions back.
func plausible(text string) bool {
	low := strings.ToLower(text)
	return text != "" && len(text) < 200 && !strings.ContainsAny(text, "<>") && !strings.HasSuffix(text, "?") &&
		!strings.HasPrefix(low, "i ") && !strings.HasPrefix(low, "i'") && !strings.Contains(low, "can't tell")
}

// cmdDescribe: `tower describe [project...]` describes those projects now (all without a
// description when none are named), replacing what they had.
func cmdDescribe(names []string) error {
	meter.dir, meter.standalone = filepath.Join(stateDir, "usage"), true
	if err := os.MkdirAll(meter.dir, 0700); err != nil {
		return err
	}
	if len(names) == 0 {
		describeMissing(true) // asked for by hand
		return nil
	}
	for _, n := range names {
		text, err := generateDescription(n, dirOf(n))
		if err != nil {
			fmt.Printf("%s: %v\n", n, err)
			continue
		}
		setDescription(n, description{Text: text, Source: "auto", UpdatedAt: time.Now()})
		fmt.Printf("✓ %s: %s\n", n, text)
	}
	return nil
}
