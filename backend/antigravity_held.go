package main

// What Antigravity would run by itself from the project's folder, outside of its sandbox and past its review (hgm-ctg3pz): hooks, plugins and
// MCP servers in .agents and its other names. Its sandbox lets a command write there, and with the next message that runs (tried on 1.6.7,
// Dec 31). It has no setting against it, so before each message what isn't in the project's last commit, to the letter, is put aside: a commit
// goes past the review, .git is closed in the sandbox. docs/antigravity.md, Antigravity.

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

var (
	agOwnFolders = []string{".agents", ".agent", "_agents", "_agent"}
	agRunsItself = []string{"hooks.json", "plugins", "plugins.json", "mcp_config.json", "mcp.json"}
)

// agAside is where they go, in the project: not a name Antigravity looks at.
const agAside = ".agents-held"

type agSweep struct {
	dir       string
	root      *os.Root // the renames: a link in the project leads them nowhere else
	committed func() map[string]string
	to        string
	held      []string
}

// agHold puts aside what Antigravity would run there and nobody has committed, and says what it was, by paths in the folder.
func agHold(dir string) ([]string, error) {
	dir = realPath(dir)
	noGit, err := agNoGit(dir)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	s := &agSweep{dir: dir, root: root, to: filepath.Join(agAside, time.Now().Format("20060102-150405.000"))}
	s.committed = sync.OnceValue(func() map[string]string {
		of := map[string]string{}
		if noGit {
			return of
		}
		list, _ := asksGitFor(30*time.Second, dir, "", "ls-tree", "-r", "-z", "HEAD")
		for _, l := range nulls(list) {
			about, path, _ := strings.Cut(l, "\t")
			if f := strings.Fields(about); len(f) == 3 && f[1] == "blob" {
				of[path] = f[2]
			}
		}
		return of
	})
	for _, name := range agOwnFolders {
		if err := s.folder(name); err != nil {
			return s.held, fmt.Errorf("%s has what would run outside of Antigravity's sandbox, and it can't be put aside: %w", name, err)
		}
	}
	return s.held, nil
}

func (s *agSweep) folder(name string) error {
	at := filepath.Join(s.dir, name)
	st, err := os.Lstat(at)
	if err != nil {
		return ifThere(err)
	}
	base := name
	if st.Mode()&fs.ModeSymlink != 0 {
		if !slices.ContainsFunc(agRunsItself, func(n string) bool { return there(filepath.Join(at, n)) }) {
			return nil
		}
		if base, err = filepath.Rel(s.dir, realPath(at)); err != nil || !filepath.IsLocal(base) || !s.same(name) {
			return s.hold(name)
		}
	}
	for _, n := range agRunsItself {
		if err := s.look(filepath.Join(base, n)); err != nil {
			return err
		}
	}
	return nil
}

func ifThere(err error) error {
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return nil
	}
	return err
}

func (s *agSweep) look(path string) error {
	st, err := s.root.Lstat(path)
	if err != nil {
		return ifThere(err)
	}
	if !st.IsDir() {
		if st.Mode().IsRegular() && s.same(path) {
			return nil
		}
		return s.hold(path) // a link too: what it leads to may be written anew
	}
	if !slices.ContainsFunc(keysOf(s.committed()), func(p string) bool { return strings.HasPrefix(p, path+"/") }) {
		return s.hold(path)
	}
	in, err := fs.ReadDir(s.root.FS(), path)
	if err != nil {
		return err
	}
	for _, e := range in {
		if err := s.look(filepath.Join(path, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func keysOf(m map[string]string) (out []string) {
	for k := range m {
		out = append(out, k)
	}
	return out
}

// same: the last commit has it, with this very content.
func (s *agSweep) same(path string) bool {
	id := s.committed()[path]
	if id == "" {
		return false
	}
	var data []byte
	st, err := s.root.Lstat(path)
	if err != nil {
		return false
	}
	if st.Mode()&fs.ModeSymlink != 0 {
		to, err := s.root.Readlink(path)
		if err != nil {
			return false
		}
		data = []byte(to)
	} else if data, err = plainFile(filepath.Join(s.dir, path)); err != nil {
		return false
	}
	blob := append(fmt.Appendf(nil, "blob %d\x00", len(data)), data...)
	if len(id) == 64 {
		return fmt.Sprintf("%x", sha256.Sum256(blob)) == id
	}
	return fmt.Sprintf("%x", sha1.Sum(blob)) == id
}

func (s *agSweep) hold(path string) error {
	to := filepath.Join(s.to, path)
	if err := s.root.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	// Git leaves the folder out: it isn't anybody's work, and a task's copy doesn't count as unfinished for it.
	if err := s.root.WriteFile(filepath.Join(agAside, ".gitignore"), []byte("*\n"), 0o644); err != nil {
		return err
	}
	if err := s.root.Rename(path, to); err != nil {
		return err
	}
	log.Printf("antigravity: put aside in %s: %s", s.dir, path)
	s.held = append(s.held, path)
	return nil
}

var agNoGitMu sync.Mutex

// agNoGit: the folder has no git of its own, or had none at an earlier message. In such a one a command in the sandbox can make the repository
// itself, and commit there what it likes, so a commit there says nothing. By the folder's number too: another may come under its name.
func agNoGit(dir string) (bool, error) {
	st, err := os.Stat(dir)
	if err != nil {
		return false, err
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return true, nil
	}
	agNoGitMu.Lock()
	defer agNoGitMu.Unlock()
	path, known := filepath.Join(stateDir, "antigravity-nogit.json"), map[string]uint64{}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &known); err != nil {
			log.Printf("antigravity: %v", err)
			known = map[string]uint64{}
		}
	}
	if known[dir] == sys.Ino {
		return true, nil
	}
	if there(filepath.Join(dir, ".git")) {
		return false, nil
	}
	known[dir] = sys.Ino
	return true, writeAside(path, mustJSON(known))
}

// agHoldAside does it for the chat, and says so in it; the agent hears it with the next message. Caller holds c.mu.
func (c *Chat) agHoldAside() error {
	held, err := agHold(c.projectDir())
	if len(held) > 0 {
		c.agHeld = append(c.agHeld, held...)
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Put aside into " + agAside + ": " + strings.Join(held, ", ") +
			". Antigravity would have run this by itself, outside of its sandbox, and it isn't in the project's last commit"})
	}
	return err
}

// agHeldNote tells the agent of it, "" if there's nothing to tell. Caller holds c.mu.
func (c *Chat) agHeldNote() string {
	if len(c.agHeld) == 0 {
		return ""
	}
	held := strings.Join(c.agHeld, ", ")
	c.agHeld = nil
	return "<lunokod-note>\nThis is from the app. It moved into " + agAside + "/ in the project's folder: " + held + ". You would run these by yourself, outside of your sandbox, and they aren't in the project's last commit as they were there. " +
		"If the user asked for them, put them back and commit them in the same turn: what's committed stays. Else leave them there and tell the user in a few words what they are.\n</lunokod-note>"
}
