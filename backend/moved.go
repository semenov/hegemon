package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// A chat's folder moves when it's renamed (the old sketches' moved too, sketches.go). Claude
// Code itself tells the resumed session of its new working directory ("Primary working directory: X
// (was Y)", seen in transcripts, Dec 24), but not that the old folder is gone and that files may
// still have its path in them (a script in one project did; the user had to say that the project
// had moved). So Claude is told once, with the next message (the user asked, Dec 23).

// movedFrom notes that the folder was at from until now. Several moves in a row are one, from where
// Claude last knew it. A session not started yet has nothing to unlearn. Caller holds c.mu.
func (c *Chat) movedFrom(from string) {
	now := c.projectDir()
	c.meta.Was = slices.DeleteFunc(c.meta.Was, func(d string) bool { return d == from || d == now })
	if from != now {
		c.meta.Was = append(c.meta.Was, from)
	}
	if !c.meta.Started && c.meta.Handoff == "" {
		return
	}
	if c.meta.MovedFrom == "" {
		c.meta.MovedFrom = from
	}
	if c.meta.MovedFrom == c.projectDir() {
		c.meta.MovedFrom = "" // back where it was
	}
}

func folderMovedNote(from, to string) string {
	if to == conf().ProjectsDir { // Planning: the folder is another one, and nothing was moved
		return fmt.Sprintf(`<hegemon-note>
The user picked another folder for new projects: it was %s, now it's %s, and this chat is in the new one. Nothing was moved: the projects from before stay where they were and on the list (hegemon projects says where), and so do files of this chat's own, IDEAS.md for one: if there is one in the old folder, go on with it in the new one, copying it over the first time you need it. Don't bring up this note.
</hegemon-note>`, from, to)
	}
	who, gone := "The user moved this chat's folder in the app", "The old path is gone: paths"
	if inFolder(from, conf().SketchesDir) {
		who = "There are no sketches in Lunokod any more: this one is an ordinary project now, and what the CLAUDE.md above the sketches said no longer holds. This chat's folder moved"
	}
	if inFolder(from, topicsRoot()) {
		who = grownWord
	}
	if fi, err := os.Lstat(from); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		gone = "At the old path there's only a link to the new one, for what launchd runs from there (look for the job that names it): don't remove it while something uses it. Paths"
	}
	return fmt.Sprintf(`<hegemon-note>
%s: it was %s, now it's %s, with everything in it. %s from earlier in this conversation now start with the new one. Files may still have the old path in them (scripts, configs, notes, virtual environments), and so may things set up outside the folder (launchd jobs, symlinks). Keep that in mind: before you run or rely on something that could have it, search for the old path and correct it. Don't bring up this note unless something is broken by the move.
</hegemon-note>`, who, from, to, gone)
}

// nowAt is where a file is now that a text from before names by a folder's old path: an answer's link
// to a report in a sketch, or in a project since renamed. Not with a chat's lock held.
func nowAt(path string) string {
	if _, err := os.Stat(path); err == nil {
		return path
	}
	for _, c := range append(allChats(), allTopics()...) {
		c.mu.Lock()
		was, dir := slices.Clone(c.meta.Was), c.mainDir()
		c.mu.Unlock()
		for _, w := range was {
			if rel, in := strings.CutPrefix(path, w+"/"); in {
				if p := filepath.Join(dir, rel); isFile(p) {
					return p
				}
			}
		}
	}
	return path
}

func isFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

// claudeProjectDir is where Claude keeps transcripts and memory for a working folder: the
// path with everything but letters and digits turned into "-".
func claudeProjectDir(dir string) string {
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real // Claude goes by the real path (/tmp is /private/tmp)
	}
	return filepath.Join(homeDir, ".claude", "projects", claudeEncoded(dir))
}

func claudeEncoded(dir string) string {
	return regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(dir, "-")
}

// moveFolder moves a chat's folder and Claude's files for it (transcripts, memory), so
// --resume finds the conversation in the new place.
func moveFolder(from, to string) error {
	real := realPath(from)
	claudeFrom := claudeProjectDir(from) // while it's there to resolve
	copies := copiesOf(from)
	if err := os.Rename(from, to); err != nil {
		return err
	}
	moveClaudeFiles(claudeFrom, claudeProjectDir(to))
	moveSecrets(real, realPath(to))
	moveCopies(from, to, copies)
	movePlacesIn(real, realPath(to))
	return nil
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

// renameChat renames a chat's folder (the user asked): ~/Dev/<name>. Claude's files
// for it move along, so --resume goes on with the conversation; the paths it remembers are the old ones, so it's told (moved.go).
func renameChat(id string, body json.RawMessage) (int, any) {
	oneChatMu.Lock()
	defer oneChatMu.Unlock()
	return nameChat(id, body)
}

// nameChat: caller holds oneChatMu.
func nameChat(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	var in struct {
		Name string `json:"name"`
	}
	c.mu.Lock()
	old := c.meta.Project
	c.mu.Unlock()
	_, placed := placeOf(old)
	if err := json.Unmarshal(body, &in); err != nil || !nameRe.MatchString(in.Name) && !(placed && goodName(in.Name)) {
		return 400, errBody("A name is letters, digits, '.', '_' and '-'.")
	}
	if placed && !strings.EqualFold(old, in.Name) && !nameFree(in.Name) {
		return 409, errBody("There's a project " + in.Name + " already")
	}
	for _, s := range summaries() { // one chat per folder
		if s.ID != id && s.Project == in.Name {
			return 409, errBody("There's a chat for " + in.Name + " already")
		}
	}
	landed, ok := c.noLanding()
	if !ok {
		return 409, coded(whyBusy, errBody("It's working: stop it first"))
	}
	defer landed()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.meta.Project != old {
		return 409, errBody("It has just been renamed")
	}
	if old == "" {
		return 400, errBody("This chat has no folder of its own")
	}
	if old == in.Name {
		return 200, c.summary().wire()
	}
	if c.busy() {
		return 409, coded(whyBusy, errBody("It's working: stop it first"))
	}
	if len(c.auto().Jobs) > 0 || c.runsLong() {
		return 409, coded(whyBusy, errBody("A task is being done there: stop it first"))
	}
	from := c.projectDir()
	if placed { // the folder is as the user has it: only the name in Lunokod
		if err := renamePlace(old, in.Name); err != nil {
			return 500, errBody(err.Error())
		}
		c.renamed(old, in.Name)
		c.moveRooms()
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Renamed to " + in.Name})
		c.emitMeta()
		c.scheduleSave()
		listChanged()
		return 200, c.summary().wire()
	}
	to := filepath.Join(filepath.Dir(from), in.Name)
	// The Mac's disk ignores case: tower → Tower is the same folder, renamed in place.
	if _, err := os.Stat(to); err == nil && !strings.EqualFold(old, in.Name) {
		return 409, errBody("There's a folder " + in.Name + " already")
	}
	if c.proc != nil {
		c.proc.stop()
		c.proc = nil // it is idle; its exit has nothing to finish
		c.endBackground()
	}
	c.letGo() // its session goes on in the new folder
	if err := moveFolder(from, to); err != nil {
		return 500, errBody(err.Error())
	}
	log.Printf("chat %s: %s renamed to %s", id[:8], from, to)
	c.renamed(old, in.Name)
	c.movedFrom(from)
	c.moveRooms()
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Renamed to " + in.Name + ", in " + strings.Replace(to, homeDir, "~", 1)})
	c.emitMeta()
	c.scheduleSave()
	listChanged()
	return 200, c.summary().wire()
}

// renamed has what goes by the project's name follow. Caller holds c.mu.
func (c *Chat) renamed(old, name string) {
	moveFolderState(c.folderKey(), folderKey(c.meta.Idea, name))
	c.meta.Project = name
	if d, ok := loadDescriptions()[old]; ok {
		setDescription(name, d)
	}
}
