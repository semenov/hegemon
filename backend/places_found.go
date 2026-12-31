package main

// Where the person has worked with an agent already, from the agents' own records: what the app offers to connect at the first
// launch. Nothing is searched for on the disk. Claude Code: ~/.claude.json has every folder it was started in. Codex: the
// folders it trusts (config.toml) and the first line of its newest sessions. OpenCode: its database, asked by the system's
// sqlite3. Antigravity: nothing, its terms allow only its own interfaces, which don't tell (docs/antigravity.md).

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type foundFolder struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	Agents  []string  `json:"agents"`
	Last    time.Time `json:"last,omitzero"`
	Git     bool      `json:"git,omitempty"`
	Guarded bool      `json:"guarded,omitempty"` // connecting it brings macOS's question: not looked at yet
}

const (
	foundMost     = 40
	codexSessions = 300 // of the newest
)

type workedIn struct {
	dir, agent string
	last       time.Time
}

func claudeFolders() (out []workedIn) {
	var d struct {
		Projects map[string]json.RawMessage `json:"projects"`
	}
	data, err := os.ReadFile(filepath.Join(homeDir, ".claude.json"))
	if err != nil || json.Unmarshal(data, &d) != nil {
		return nil
	}
	for dir := range d.Projects {
		w := workedIn{dir: dir, agent: agentClaude}
		// Its transcripts' folder, by the path as written: resolving it might open a guarded one.
		if fi, err := os.Stat(filepath.Join(homeDir, ".claude", "projects", claudeEncoded(dir))); err == nil {
			w.last = fi.ModTime()
		}
		out = append(out, w)
	}
	return out
}

var codexTrusted = regexp.MustCompile(`(?m)^\[projects\.("(?:[^"\\]|\\.)*"|'[^']*')\]`)

func codexFolders() (out []workedIn) {
	data, _ := os.ReadFile(filepath.Join(codexHome(), "config.toml"))
	for _, m := range codexTrusted.FindAllStringSubmatch(string(data), -1) {
		dir := strings.Trim(m[1], "'")
		if m[1][0] == '"' {
			var err error
			if dir, err = strconv.Unquote(m[1]); err != nil {
				continue
			}
		}
		out = append(out, workedIn{dir: dir, agent: engineCodex})
	}
	files, _ := filepath.Glob(filepath.Join(codexHome(), "sessions", "*", "*", "*", "rollout-*.jsonl"))
	slices.Sort(files) // by the day in the path, then the time in the name
	for _, f := range files[max(0, len(files)-codexSessions):] {
		fi, err := os.Stat(f)
		if err != nil {
			continue
		}
		if dir := codexFolder(f); dir != "" {
			out = append(out, workedIn{dir, engineCodex, fi.ModTime()})
		}
	}
	return out
}

func codexFolder(file string) string {
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	r := bufio.NewReader(f)
	line, err := r.ReadBytes('\n')
	if err != nil {
		return ""
	}
	var d struct {
		Payload struct {
			Cwd string `json:"cwd"`
		} `json:"payload"`
	}
	json.Unmarshal(line, &d)
	return d.Payload.Cwd
}

func opencodeFolders() (out []workedIn) {
	db := filepath.Join(envOr("XDG_DATA_HOME", filepath.Join(homeDir, ".local", "share")), "opencode", "opencode.db")
	bin, err := exec.LookPath("sqlite3")
	if err != nil || !isFile(db) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, bin, "-readonly", "-json", db,
		"select directory as dir, max(time_updated) as last from session group by directory").Output()
	if err != nil {
		return nil
	}
	var rows []struct {
		Dir  string
		Last int64
	}
	json.Unmarshal(data, &rows)
	for _, r := range rows {
		out = append(out, workedIn{r.Dir, engineOpenCode, time.UnixMilli(r.Last)})
	}
	return out
}

// foundFolders are those of them that could be projects and aren't yet, the latest first.
func foundFolders() []foundFolder {
	all := slices.Concat(claudeFolders(), codexFolders(), opencodeFolders())
	var have []string
	for _, p := range allProjects() {
		have = append(have, realOf(p.Dir))
	}
	by := map[string]*foundFolder{}
	for _, w := range all {
		dir := filepath.Clean(w.dir)
		if !worthOffering(dir) {
			continue
		}
		guarded := guardedFolder(dir)
		if !guarded {
			dir = realPath(dir)
			if !isDir(dir) || !worthOffering(dir) {
				continue
			}
			if top := repoAbove(dir); top != "" { // begun in src/ of a repository: the project is the whole
				dir = top
			}
		}
		if notProject(dir) != "" || slices.ContainsFunc(have, func(p string) bool { return inFolder(dir, p) }) {
			continue
		}
		f := by[dir]
		if f == nil {
			f = &foundFolder{Name: filepath.Base(dir), Path: tildePath(dir), Guarded: guarded}
			if !guarded {
				_, err := os.Lstat(filepath.Join(dir, ".git"))
				f.Git = err == nil
			}
			by[dir] = f
		}
		if !slices.Contains(f.Agents, w.agent) {
			f.Agents = append(f.Agents, w.agent)
		}
		if w.last.After(f.Last) {
			f.Last = w.last
		}
	}
	out := []foundFolder{}
	for _, f := range by {
		out = append(out, *f)
	}
	slices.SortFunc(out, func(a, b foundFolder) int {
		return cmp.Or(b.Last.Compare(a.Last), strings.Compare(a.Path, b.Path))
	})
	return out[:min(len(out), foundMost)]
}

// worthOffering: not a temporary folder, a hidden one, nor one of a program's own.
func worthOffering(dir string) bool {
	if !filepath.IsAbs(dir) {
		return false
	}
	for _, home := range []string{homeDir, realPath(homeDir)} {
		if rest, in := strings.CutPrefix(dir, home+"/"); in {
			return !strings.Contains("/"+rest, "/.") && (rest != homeOfPrograms && !strings.HasPrefix(rest, homeOfPrograms+"/") || guardedFolder(dir))
		}
	}
	return !strings.Contains(dir, "/.") && !slices.ContainsFunc(append([]string{"/tmp", "/var", "/usr", "/opt", "/etc"}, foldersOfSystem...),
		func(t string) bool { return inFolder(dir, t) })
}

// repoAbove is the folder of the git repository dir is in, below the home folder; "" if it's the repository's own or in none.
func repoAbove(dir string) string {
	home := realPath(homeDir)
	for up := dir; up != "/" && up != "." && !inFolder(home, up); up = filepath.Dir(up) {
		if _, err := os.Lstat(filepath.Join(up, ".git")); err == nil {
			return up
		}
	}
	return ""
}

// ---- going through the computer's folders from the phone: only folders, never what's in the files ----

type folderEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Git     bool   `json:"git,omitempty"`
	Project string `json:"project,omitempty"` // it's that project already
	Guarded bool   `json:"guarded,omitempty"` // macOS asks before it's opened
	Root    bool   `json:"root,omitempty"`    // the folder for new projects: all in it are on the list
}

type folderList struct {
	Path    string        `json:"path"`
	Up      string        `json:"up,omitempty"`
	Why     string        `json:"why,omitempty"` // it can't be a project itself
	Project string        `json:"project,omitempty"`
	Inside  string        `json:"inside,omitempty"`  // it's in that project's folder
	Holds   []string      `json:"holds,omitempty"`   // those projects are in it
	Guarded bool          `json:"guarded,omitempty"` // not opened: only with open=1, once the person has agreed
	Asking  bool          `json:"asking,omitempty"`  // macOS's question is on the screen
	Folders []folderEntry `json:"folders"`
	More    int           `json:"more,omitempty"` // not shown
}

const foldersMost = 500

// listFolders is GET /api/folders?path=&open=. A guarded folder is opened only with open.
func listFolders(path string, open bool) (int, any) {
	dir := wholePath(cmp.Or(path, "~"))
	if !filepath.IsAbs(dir) {
		return 400, errBody("The path has to begin with / or ~")
	}
	projects := map[string]string{}
	out := folderList{Path: tildePath(dir), Why: notProject(dir), Folders: []folderEntry{}}
	around := ""
	for _, p := range allProjects() {
		of := realOf(p.Dir)
		projects[of] = p.Name
		if of == dir {
			out.Project = p.Name
		} else if inFolder(dir, of) && len(of) > len(around) { // the innermost
			out.Inside, around = p.Name, of
		} else if out.Why == "" && inFolder(of, dir) {
			out.Holds = append(out.Holds, p.Name)
		}
	}
	if up := filepath.Dir(dir); up != dir {
		out.Up = tildePath(up)
	}
	if guardedFolder(dir) && !open {
		looks.Lock()
		l, known := looks.last[dir]
		looks.Unlock()
		if !known || l.State != lookThere {
			out.Guarded = true
			return 200, out
		}
	}
	switch look(dir, 2*time.Second).State {
	case lookGone:
		return 404, errBody("There's no folder " + tildePath(dir))
	case lookClosed:
		return 409, errBody(closedWord(dir))
	case lookAsking:
		out.Guarded, out.Asking = true, true
		return 200, out
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 409, errBody(closedWord(dir))
	}
	root := realPath(conf().ProjectsDir)
	inside := guardedFolder(dir) // let in here, so in what's below too
	for _, e := range entries {
		n, at := e.Name(), filepath.Join(dir, e.Name())
		if strings.HasPrefix(n, ".") || dir == realPath(homeDir) && n == homeOfPrograms {
			continue
		}
		f := folderEntry{Name: n, Path: tildePath(at), Guarded: guardedFolder(at) && !inside, Project: projects[at], Root: at == root}
		if e.Type()&os.ModeSymlink != 0 {
			to, err := os.Readlink(at)
			if err != nil || guardedFolder(absIn(to, dir)) || !isDir(at) {
				continue // a link into Documents would be opened by looking at it
			}
			f.Project = projects[realPath(at)]
		} else if !e.IsDir() {
			continue
		}
		if !f.Guarded {
			_, err := os.Lstat(filepath.Join(at, ".git"))
			f.Git = err == nil
		}
		out.Folders = append(out.Folders, f)
	}
	slices.SortFunc(out.Folders, func(a, b folderEntry) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.Name, b.Name))
	})
	if n := len(out.Folders) - foldersMost; n > 0 {
		out.Folders, out.More = out.Folders[:foldersMost], n
	}
	return 200, out
}
