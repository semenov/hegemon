package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Ideas: chats that have no project yet (the user asked for them: an idea to research before
// it has a name, or a task on the Mac that belongs to no project). Each gets its own folder
// under IdeasDir (~/Ideas), named by the date and a few English words Haiku picks from the
// first message, so the folder says what it was about: ~/Ideas/2026-12-05-local-code-model.
// The chat's title comes from the same call. When an idea grows into a project, promote moves
// the folder to ~/Dev/<name>, with Claude's transcript, so the conversation goes on there.

const ideasNote = `# Ideas

Each folder here is one chat from Tower (the user's phone app for Claude Code) that has no
project yet: an idea to research or try before it has a name, or a task on this Mac that belongs
to no project.

- Research first: what exists, what it would take, whether it's worth doing. Keep the findings
  in NOTES.md in this folder, so they outlive the chat.
- Prototypes, downloads and scratch files go in this folder.
- Tasks on the Mac itself (what's loading the CPU, installing a tool) are fine; ask before
  deleting files, killing processes, or anything that costs money.
- If the idea becomes a project, the user moves it to ~/Dev from Tower; this folder goes with it.
`

func createIdea(in messageIn, model string) (int, any) {
	if in.empty() {
		return 400, errBody("Empty message")
	}
	if s, ok := chatMadeBy(in.ClientID); ok {
		return 200, s
	}
	root := conf().IdeasDir
	if err := os.MkdirAll(root, 0o755); err != nil {
		return 500, errBody(err.Error())
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); os.IsNotExist(err) {
		os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte(ideasNote), 0o644)
	}
	title, slug := nameIdea(in.Text)
	base := time.Now().Format("2006-01-02") + "-" + slug
	folder := base
	for n := 2; ; n++ {
		if _, err := os.Stat(filepath.Join(root, folder)); os.IsNotExist(err) {
			break
		}
		folder = fmt.Sprintf("%s-%d", base, n)
	}
	if err := os.Mkdir(filepath.Join(root, folder), 0o755); err != nil {
		return 500, errBody(err.Error())
	}
	return startChat(ChatMeta{Project: folder, Idea: true, Title: title, Titled: true}, in, model)
}

var slugJunk = regexp.MustCompile(`[^a-z0-9]+`)

// nameIdea asks Haiku for a title (in the message's language) and a folder slug (English).
// It takes about 2 s; without an answer the title is the message's start and the slug "idea".
func nameIdea(text string) (title, slug string) {
	title, slug = clip(oneLine(text), 60), "idea"
	if title == "" {
		title = "Picture"
	}
	if strings.TrimSpace(text) == "" {
		return
	}
	prompt := "Name a research chat that starts with the message below. Answer exactly two lines: " +
		"a short title in the message's language (at most 5 words, no quotes), then an English " +
		"folder slug (2-4 lowercase words joined by hyphens) saying what it is about.\n\nMessage: " + clip(text, 2000)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, claudeBin(), "-p", "--model", "haiku", "--no-session-persistence",
		"--tools", "", "--setting-sources", "", prompt)
	cmd.Dir = os.TempDir()
	cmd.Env = cleanEnv()
	out, err := cmd.Output()
	if err != nil {
		log.Printf("idea name: %v", err)
		return
	}
	var lines []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) < 2 {
		log.Printf("idea name: odd answer %q", out)
		return
	}
	t := strings.Trim(lines[len(lines)-2], "\"'«»*# ")
	s := strings.Trim(slugJunk.ReplaceAllString(strings.ToLower(lines[len(lines)-1]), "-"), "-")
	if len(s) > 40 {
		s = strings.TrimRight(s[:40], "-")
		if i := strings.LastIndex(s, "-"); i > 10 {
			s = s[:i]
		}
	}
	if t != "" {
		title = clip(t, 60)
	}
	if s != "" {
		slug = s
	}
	return
}

// claudeProjectDir is where Claude keeps transcripts and memory for a working folder: the
// path with everything but letters and digits turned into "-".
func claudeProjectDir(dir string) string {
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real // Claude goes by the real path (/tmp is /private/tmp)
	}
	enc := regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(dir, "-")
	return filepath.Join(homeDir, ".claude", "projects", enc)
}

// promoteIdea makes an idea a project: its folder moves to ~/Dev/<name>, Claude's files for it
// move along (so --resume finds the conversation), and the chat becomes that project's chat.
func promoteIdea(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &in); err != nil || !nameRe.MatchString(in.Name) {
		return 400, errBody("A project name is letters, digits, '.', '_' and '-'.")
	}
	for _, s := range summaries() { // one chat per project
		if s.ID != id && !s.Idea && s.Project == in.Name {
			return 409, errBody("There's a chat for " + in.Name + " already")
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.meta.Idea {
		return 400, errBody("This chat is a project already")
	}
	if c.busy() {
		return 409, errBody("Claude is working: stop it first")
	}
	to := filepath.Join(conf().ProjectsDir, in.Name)
	if _, err := os.Stat(to); err == nil {
		return 409, errBody("There's a project " + in.Name + " already")
	}
	if c.proc != nil {
		c.proc.stop()
		c.proc = nil // it is idle; its exit has nothing to finish
	}
	from := c.projectDir()
	claudeFrom := claudeProjectDir(from) // while it's there to resolve
	if err := os.Rename(from, to); err != nil {
		return 500, errBody(err.Error())
	}
	moveClaudeFiles(claudeFrom, claudeProjectDir(to))
	log.Printf("chat %s: idea %s is now the project %s", id[:8], from, to)
	c.meta.Idea = false
	c.meta.Project = in.Name
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Now the project " + in.Name + ", in " + strings.Replace(to, homeDir, "~", 1)})
	c.emitMeta()
	c.scheduleSave()
	listChanged()
	return 200, c.summary()
}

// moveClaudeFiles moves everything from one of Claude's project folders to another, keeping
// what's there already.
func moveClaudeFiles(from, to string) {
	entries, err := os.ReadDir(from)
	if err != nil {
		return
	}
	if err := os.MkdirAll(to, 0o755); err != nil {
		log.Printf("promote: %v", err)
		return
	}
	for _, e := range entries {
		dst := filepath.Join(to, e.Name())
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		if err := os.Rename(filepath.Join(from, e.Name()), dst); err != nil {
			log.Printf("promote: %v", err)
		}
	}
	os.Remove(from) // only if it's empty now
}
