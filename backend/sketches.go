package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Sketches were chats with no project yet, each in its own folder in ~/Sketches, with rules of their
// own: work was done right in the chat, not as tasks. The user (Dec 24) didn't like that they behave
// differently from projects and wanted them gone, the old ones moved to ~/Dev. So a start moves what
// is left of them; New makes a project now (names.go). A chat that couldn't be moved (meta.Idea still
// set) works on from its old folder, by a project's rules, until the next start.

// moveSketches makes every sketch a project: its folder goes to ~/Dev, with Claude's files, tasks,
// secrets, and the chat goes on there. Folders in ~/Sketches without a chat go too. It runs at
// startup, while nothing of ours does. Nothing is overwritten: a taken name gets -2.
func moveSketches() {
	root := conf().SketchesDir
	var old []*Chat
	for _, c := range chats {
		if c.meta.Idea {
			old = append(old, c)
		}
	}
	entries, _ := os.ReadDir(root)
	left := len(old)
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			left++
		}
	}
	if left == 0 {
		return
	}
	if filepath.Clean(root) == filepath.Clean(conf().ProjectsDir) {
		log.Printf("sketches: %s is the projects' folder too, they stay as they are", root)
		return
	}
	backup, err := backupState()
	if err != nil {
		log.Printf("sketches: they stay, no copy of the chats could be made: %v", err)
		return
	}
	os.MkdirAll(conf().ProjectsDir, 0o755)
	sort.Slice(old, func(i, j int) bool { return old[i].meta.Created.Before(old[j].meta.Created) })
	mine := map[string]bool{}
	for _, c := range old {
		mine[c.meta.Project] = true
	}
	running := chatsRunning()
	for _, c := range old {
		if running[c.meta.ID] || slices.ContainsFunc(c.todos, func(t Todo) bool { return t.Room != "" && running[t.Room] }) {
			log.Printf("sketch %s stays for now: something its Claude started still runs", c.meta.Project)
			continue
		}
		if err := moveSketch(c); err != nil {
			log.Printf("sketch %s stays: %v", c.meta.Project, err)
		}
	}
	for _, e := range entries {
		if n := e.Name(); e.IsDir() && !strings.HasPrefix(n, ".") && !mine[n] {
			from, name := filepath.Join(root, n), freeName(n)
			to := filepath.Join(conf().ProjectsDir, name)
			if err := moveSketchFolder(from, to); err != nil {
				log.Printf("sketch %s stays: %v", n, err)
				continue
			}
			moveFolderState(folderKey(true, n), folderKey(false, name))
			log.Printf("sketch %s, with no chat, is now %s", n, tildePath(to))
		}
	}
	// Ours, on what a sketch is: every folder there read it.
	if note := filepath.Join(root, "CLAUDE.md"); len(foldersIn(root)) == 0 {
		if err := os.Rename(note, filepath.Join(backup, "Sketches-CLAUDE.md")); err == nil {
			log.Printf("sketches: %s is in %s now", tildePath(note), backup)
		}
	}
	if os.Remove(root) == nil { // only when it's empty
		log.Printf("sketches: %s is gone, nothing was left in it", tildePath(root))
	}
}

func foldersIn(dir string) (names []string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	return names
}

// moveSketch makes one a project. The name it's getting is saved first: cut off in the middle, the
// next start goes on from there.
func moveSketch(c *Chat) error {
	old, name := c.meta.Project, c.meta.MovingTo
	from := c.mainDir()
	there := isFolder(from)
	begun := !there && name != "" && isFolder(filepath.Join(conf().ProjectsDir, name))
	if !begun {
		name = freeName(old)
	}
	to := filepath.Join(conf().ProjectsDir, name)
	c.mu.Lock()
	c.meta.MovingTo = name
	c.writeLocked()
	c.mu.Unlock()
	if there {
		if err := moveSketchFolder(from, to); err != nil {
			return err
		}
	} else {
		if !begun { // the folder was deleted by hand; the conversation is still there
			if err := os.Mkdir(to, 0o755); err != nil {
				return err
			}
		}
		moveClaudeFiles(claudeProjectDir(from), claudeProjectDir(to))
		moveSecrets(from, realPath(to))
		leaveLink(from, to)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	moveFolderState(folderKey(true, old), folderKey(false, name))
	c.meta.Idea, c.meta.MovingTo = false, ""
	c.meta.Project = name
	c.movedFrom(from)
	// Its session knows a sketch's rules, whatever their number: a project's come with the next message.
	c.meta.PromptRev, c.meta.ThreadRev = min(c.meta.PromptRev, sketchRev), min(c.meta.ThreadRev, sketchRev)
	c.moveRooms()
	text := "Now the project " + name + ", in " + tildePath(to)
	if c.meta.Engine == "opencode" && c.meta.Session != "" {
		c.newOpencodeSession(from)
		text += ". A new session: it gets this conversation with your next message"
	}
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: text})
	c.writeLocked()
	log.Printf("chat %s: the sketch %s is now %s", c.meta.ID[:8], tildePath(from), tildePath(to))
	return nil
}

// isFolder: a folder itself, not a link to one.
func isFolder(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.IsDir()
}

// newOpencodeSession: opencode's session belongs to the folder it began in and can't follow it. A new
// one gets the conversation, as after a switch of engines (handoff.go). Caller holds c.mu.
func (c *Chat) newOpencodeSession(from string) {
	if conv := c.handoffText(); c.meta.Handoff == "" && strings.TrimSpace(conv) != "" {
		c.meta.Handoff = handoffNote("an earlier OpenCode session", conv)
	}
	if c.meta.Handoff != "" {
		c.meta.Handoff += "\n\n" + folderMovedNote(from, c.projectDir())
	}
	c.meta.Session, c.meta.Started, c.meta.MovedFrom = "", false, ""
	c.meta.ContextTokens = 0
}

func moveSketchFolder(from, to string) error {
	if err := moveFolder(from, to); err != nil {
		return err
	}
	leaveLink(from, to)
	return nil
}

// leaveLink: if launchd runs something in the folder (homebase's dev servers do), a link stays in its
// old place, or such a job would find nothing at its next start.
func leaveLink(from, to string) {
	job := launchdUses(from)
	if job == "" {
		return
	}
	if err := os.Symlink(to, from); err != nil {
		log.Printf("sketches: no link at %s: %v", from, err)
		return
	}
	log.Printf("sketches: a link stays at %s, %s runs there", tildePath(from), job)
}

// launchdUses is the user's launchd job that names this folder or something in it, "" if none does.
func launchdUses(dir string) string {
	names := regexp.MustCompile(regexp.QuoteMeta(xmlEscape(dir)) + `(/|<|\s|"|')`)
	jobs, _ := filepath.Glob(filepath.Join(homeDir, "Library", "LaunchAgents", "*.plist"))
	for _, j := range jobs {
		if data, err := os.ReadFile(j); err == nil && names.Match(data) {
			return strings.TrimSuffix(filepath.Base(j), ".plist")
		}
	}
	return ""
}

var chatOfProcess = regexp.MustCompile(`\bHEGEMON_CHAT=([0-9a-f-]{36})\b`)

// chatsRunning is the chats whose Claude, or something it started, outlived the last server: every
// process of theirs has the chat in its environment (localEnv).
func chatsRunning() map[string]bool {
	out, err := exec.Command("/bin/ps", "-Eww", "-axo", "command=").Output()
	if err != nil {
		log.Printf("sketches: ps: %v", err)
	}
	ids := map[string]bool{}
	for _, m := range chatOfProcess.FindAllStringSubmatch(string(out), -1) {
		ids[m[1]] = true
	}
	return ids
}

// backupState copies what the move changes, chats and tasks, as it was: before-projects-<time> in the
// state folder, with -2 after it when two starts fall in one second. An APFS clone takes no room.
func backupState() (string, error) {
	base := filepath.Join(stateDir, "before-projects-"+time.Now().Format("20060102-150405"))
	dir := base
	err := os.Mkdir(dir, 0o700)
	for n := 2; os.IsExist(err); n++ {
		dir = fmt.Sprintf("%s-%d", base, n)
		err = os.Mkdir(dir, 0o700)
	}
	if err != nil {
		return "", err
	}
	for _, f := range []string{"chats", "rooms", "tasks", "secrets", "folders.json", "descriptions.json"} {
		from := filepath.Join(stateDir, f)
		if _, err := os.Stat(from); err != nil {
			continue
		}
		if exec.Command("/bin/cp", "-cRp", from, dir).Run() == nil {
			continue
		}
		if out, err := exec.Command("/bin/cp", "-Rp", from, dir).CombinedOutput(); err != nil {
			return "", fmt.Errorf("%s: %s", f, lastLines(string(out), 2))
		}
	}
	return dir, nil
}
