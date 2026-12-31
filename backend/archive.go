package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Archive and delete (the user asked: projects that are done or dead shouldn't stay
// in the list). Archiving only hides the chat, under "Archived" at the end of the list, and
// writing to it brings it back. Deleting moves the folder to the Mac's Trash (recoverable with
// Put Back until it's emptied; Linux: docs/linux.md) and the chat to chats/deleted/.

func archiveChat(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	var in struct {
		Archived bool `json:"archived"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		return 400, errBody("bad request")
	}
	c.mu.Lock()
	key := c.folderKey()
	c.mu.Unlock()
	setFolder(key, func(s *folderState) {
		s.Archived = in.Archived
		if in.Archived {
			s.Pinned = false // out of Recent too (the user asked)
		}
	})
	return 200, map[string]bool{"ok": true}
}

// unarchive: writing to an archived chat brings it back. Not with the chat's lock held.
func (c *Chat) unarchive() {
	c.mu.Lock()
	archived, key := c.meta.Archived, c.folderKey()
	c.mu.Unlock()
	if archived {
		setFolder(key, func(s *folderState) { s.Archived = false })
	}
}

// trashable is whether a chat's folder may go to the Trash: only a folder of its own, right
// under the projects' folder the topics' or the old sketches', never one of those themselves.
func trashable(dir string) error {
	dir = filepath.Clean(dir)
	for _, root := range []string{conf().ProjectsDir, conf().SketchesDir, topicsRoot()} {
		if filepath.Dir(dir) == filepath.Clean(root) && filepath.Base(dir) != "." {
			return nil
		}
	}
	return fmt.Errorf("%s isn't a project's own folder", tildePath(dir))
}

// trashFolder says what went where (deleted.go).
func trashFolder(dir string) ([]movedAway, error) {
	if err := trashable(dir); err != nil {
		return nil, err
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, nil // gone already: only the chat is left to delete
	}
	to, err := moveToTrash(dir)
	if err != nil {
		return nil, fmt.Errorf("couldn't move %s to the Trash: %w", tildePath(dir), err)
	}
	return []movedAway{{dir, to}}, nil
}

// folderInfo is what the delete confirmation shows: what goes to the Trash, and what would be
// lost with it (changes git hasn't committed or pushed anywhere).
type folderInfo struct {
	Path      string `json:"path"`
	Trash     string `json:"trash,omitempty"` // where it goes, if not to the system's Trash (a Linux without a desktop)
	Exists    bool   `json:"exists"`
	Deletable bool   `json:"deletable"`
	Bytes     int64  `json:"bytes"`
	Git       bool   `json:"git"`
	Changed   int    `json:"changed"`             // files with uncommitted changes
	Unpushed  int    `json:"unpushed"`            // commits not on any remote
	NoRemote  bool   `json:"no_remote,omitempty"` // a git repo with no remote at all
	Connected bool   `json:"connected,omitempty"` // from elsewhere: removing the project leaves the folder
	Closed    string `json:"closed,omitempty"`    // why it can't be opened

	Repos []repoState `json:"repos,omitempty"` // the repositories inside it (around.go)
}

// projectInfo asks nothing of a folder the system keeps closed.
func projectInfo(name, dir string) folderInfo {
	info := folderInfo{Path: tildePath(dir)}
	switch l := look(dir, 2*time.Second); l.State {
	case lookClosed:
		info.Closed, info.Exists = closedWord(dir), true
	case lookAsking:
		info.Closed, info.Exists = askingWord(dir), true
	default:
		info = dirInfo(dir)
	}
	if isConnected(name) {
		info.Connected, info.Deletable = true, false
	}
	return info
}

func chatFolder(id string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	dir, name := c.projectDir(), c.meta.Project
	c.mu.Unlock()
	return 200, projectInfo(name, dir)
}

func dirInfo(dir string) folderInfo {
	info := folderInfo{Path: tildePath(dir), Trash: trashPlace(), Deletable: trashable(dir) == nil}
	if _, err := os.Stat(dir); err != nil {
		return info
	}
	info.Exists = true
	info.Bytes = folderSize(dir)
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		info.Git = true
		info.Changed = len(uncommitted(dir))
		if out, _ := run(dir, "git", "remote"); len(lines(out)) == 0 {
			info.NoRemote = true
		} else if out, err := run(dir, "git", "rev-list", "--count", "HEAD", "--not", "--remotes"); err == nil {
			info.Unpushed, _ = strconv.Atoi(strings.TrimSpace(out))
		}
	}
	for _, name := range reposIn(dir) { // of a project around repositories, or not one yet: they'd go too
		at := repoAt(dir, name)
		r := repoState{Name: name, Changed: len(uncommitted(at))}
		if out, err := git(at, "rev-list", "--count", "HEAD", "--branches", "--not", "--remotes"); err == nil {
			r.Unpushed, _ = strconv.Atoi(out)
		}
		info.Repos = append(info.Repos, r)
	}
	return info
}

// repoState is what would be lost with a repository inside the project: also the commits of its other branches, the tasks'.
type repoState struct {
	Name     string `json:"name"`
	Changed  int    `json:"changed,omitempty"`
	Unpushed int    `json:"unpushed,omitempty"`
}

var duTime = 5 * time.Second

// folderSize is du's answer, or 0 if it takes too long (a big tree with node_modules).
func folderSize(dir string) int64 {
	ctx, cancel := context.WithTimeout(context.Background(), duTime)
	defer cancel()
	cmd := exec.CommandContext(ctx, "du", "-sk", dir)
	cmd.WaitDelay = time.Second
	out, _ := cmd.Output() // it complains of what it may not read, and counts the rest
	if f := strings.Fields(string(out)); len(f) > 0 && ctx.Err() == nil {
		kb, _ := strconv.ParseInt(f[0], 10, 64)
		return kb * 1024
	}
	return 0
}

func run(dir string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return string(out), err
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

// tildePath writes a path under the home folder as ~/...
func tildePath(p string) string {
	if rel, err := filepath.Rel(homeDir, p); err == nil && !strings.HasPrefix(rel, "..") {
		return "~/" + rel
	}
	if home := realPath(homeDir); home != homeDir && strings.HasPrefix(p, home+"/") {
		return "~" + p[len(home):]
	}
	return p
}
