package main

// Projects from anywhere on the computer (the user, Dec 25: not everybody has them side by side in one folder, somebody works
// on just one, and it lies somewhere else). What's in the projects' folder is a project by itself, as ever; any other folder is
// connected (`hegemon add`, the app) and stays where it is. places.json in the state folder says where each lies, by the project's
// name; chats, tasks and all else go by the name only. A server from before doesn't know the file: such a project's folder is
// gone for it, and nothing is lost. docs/places.md.

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
)

type place struct {
	Path string `json:"path"` // the real one, links followed
	// What its copies are called (copies.go): a name fit for any build, no other folder's, and the same after a rename.
	Copies string `json:"copies"`
	File   uint64 `json:"file,omitempty"` // the folder's number on its disk: known again after a move
	Added  int64  `json:"added"`
}

var (
	placesMu   sync.Mutex       // no other lock is taken in it
	places     map[string]place // nil until read
	placesLost bool             // the file is there and can't be read: it isn't written over
)

func placesPath() string { return filepath.Join(stateDir, "places.json") }

// readPlaces (placesMu held).
func readPlaces() map[string]place {
	if places != nil {
		return places
	}
	places, placesLost = map[string]place{}, false
	parse := func(data []byte) bool {
		m := map[string]place{}
		if json.Unmarshal(data, &m) != nil {
			return false
		}
		places = m
		return true
	}
	data, err := os.ReadFile(placesPath())
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		placesLost = true
		log.Printf("places: %v", err)
	case !parse(data):
		if old, _ := mend(placesPath(), func(b []byte) bool { return json.Unmarshal(b, &map[string]place{}) == nil }); old == nil || !parse(old) {
			placesLost = true
		}
	}
	return places
}

// changePlaces saves the change, or changes nothing.
func changePlaces(change func(map[string]place)) error {
	placesMu.Lock()
	defer placesMu.Unlock()
	now := maps.Clone(readPlaces())
	if placesLost {
		return errors.New("the list of connected folders can't be read: see hegemon's log")
	}
	change(now)
	data, _ := json.MarshalIndent(now, "", "  ")
	if err := writeAside(placesPath(), data); err != nil {
		return err
	}
	places = now
	return nil
}

func placeOf(name string) (place, bool) {
	placesMu.Lock()
	defer placesMu.Unlock()
	p, ok := readPlaces()[name]
	return p, ok
}

func allPlaces() map[string]place {
	placesMu.Lock()
	defer placesMu.Unlock()
	return maps.Clone(readPlaces())
}

// dirOf is where a project lies, there or not.
func dirOf(name string) string {
	if p, ok := placeOf(name); ok {
		return p.Path
	}
	return filepath.Join(conf().ProjectsDir, name)
}

// projectAt is a project of the list.
type projectAt struct {
	Name, Dir string
	Connected bool // from elsewhere: removing it leaves the folder
}

// allProjects is what's in the projects' folder and what's connected.
func allProjects() []projectAt {
	var out []projectAt
	root := conf().ProjectsDir
	connected := allPlaces()
	byPath, names := map[string]bool{}, map[string]bool{}
	for n, p := range connected {
		byPath[p.Path], names[strings.ToLower(n)] = true, true
		out = append(out, projectAt{n, p.Path, !inRoot(p.Path)})
	}
	entries, _ := os.ReadDir(root)
	real := realPath(root)
	for _, e := range entries {
		n := e.Name()
		if !e.IsDir() || strings.HasPrefix(n, ".") || byPath[filepath.Join(real, n)] {
			continue
		}
		if !names[strings.ToLower(n)] { // else nameDoubles gives it another
			out = append(out, projectAt{n, filepath.Join(root, n), false})
		}
	}
	slices.SortFunc(out, func(a, b projectAt) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// nameDoubles: a folder made in the projects' folder after another of that name was connected gets a name of its own; the
// connected one's chat is under this one. Not with a chat's lock held.
func nameDoubles() {
	connected := allPlaces()
	if len(connected) == 0 {
		return
	}
	root := conf().ProjectsDir
	for n := range connected {
		for _, e := range foldersIn(root) {
			dir := filepath.Join(realPath(root), e)
			if strings.EqualFold(e, n) && !slices.ContainsFunc(slices.Collect(maps.Values(connected)), func(p place) bool { return p.Path == dir }) {
				if _, err := connect(dir, ""); err != nil {
					log.Printf("places: %s: %v", dir, err)
				}
			}
		}
	}
}

// inRoot: the folder lies right in the projects' folder.
func inRoot(dir string) bool {
	return filepath.Dir(dir) == realPath(conf().ProjectsDir) || filepath.Dir(dir) == filepath.Clean(conf().ProjectsDir)
}

// isConnected: the project is from elsewhere, so its folder isn't ours to rename or delete.
func isConnected(name string) bool {
	p, ok := placeOf(name)
	return ok && !inRoot(p.Path)
}

// projectNamed is the project as it's called: "Homebase" finds homebase.
func projectNamed(name string) (string, error) {
	all := allProjects()
	for _, same := range []func(string) bool{func(s string) bool { return s == name }, func(s string) bool { return strings.EqualFold(s, name) }} {
		for _, p := range all {
			if same(p.Name) {
				return p.Name, nil
			}
		}
	}
	return "", fmt.Errorf("no project %q (hegemon projects lists them)", name)
}

// goodName: a folder may be called anything; what we make ourselves keeps to nameRe.
func goodName(s string) bool {
	return s != "" && len(s) <= 200 && utf8.ValidString(s) && !strings.ContainsAny(s[:1], ".-*~ ") && !strings.HasSuffix(s, " ") &&
		!strings.ContainsFunc(s, func(r rune) bool { return r == '/' || unicode.IsControl(r) })
}

func nameFrom(dir string) string {
	s := strings.Map(func(r rune) rune {
		if r == '/' || r == utf8.RuneError || unicode.IsControl(r) {
			return '-'
		}
		return r
	}, filepath.Base(dir))
	if s = strings.TrimRight(strings.TrimLeft(s, ".-*~ "), " "); len(s) > 200 {
		s = strings.TrimSpace(strings.ToValidUTF8(s[:200], ""))
	}
	return cmp.Or(s, "project")
}

// placeName is a free name for a folder: its own, or with the folder it's in before it: client-api.
func placeName(dir string) string {
	name := nameFrom(dir)
	if nameFree(name) {
		return name
	}
	if up := filepath.Dir(dir); up != "/" && up != homeDir {
		name = nameFrom(up) + "-" + name
	}
	return freeName(name)
}

func fileNumber(dir string) uint64 {
	if fi, err := os.Stat(dir); err == nil {
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			return uint64(st.Ino)
		}
	}
	return 0
}

// connect puts the folder on the list, by a name of its own if that's free. The path is the real one, and has been looked at.
func connect(dir, name string) (string, error) {
	if name = cmp.Or(name, placeName(dir)); !nameFree(name) {
		return "", fmt.Errorf("there's a project %s already", name)
	}
	p := place{Path: dir, Copies: codeName(filepath.Base(dir), dir), File: fileNumber(dir), Added: time.Now().UnixMilli()}
	err := changePlaces(func(m map[string]place) {
		for n, q := range m { // twice at once
			if q.Path == dir {
				name, p = n, q
			}
			if q.Copies == p.Copies && q.Path != dir {
				p.Copies = codeName(filepath.Base(dir), dir+time.Now().String())
			}
		}
		m[name] = p
	})
	return name, err
}

// codeName is a name any build can take, and no other folder's.
func codeName(base, of string) string {
	sum := sha256.Sum256([]byte(of))
	return fmt.Sprintf("%s-%x", cmp.Or(cleanName(base), "project"), sum[:3])
}

// copiesName is what the copies of the project in that folder are called.
func copiesName(main string) string {
	base, taken := filepath.Base(main), false
	for _, p := range allPlaces() {
		if p.Path == main {
			return p.Copies
		}
		taken = taken || p.Copies == base // one of the folder new projects went to before (moveRoot)
	}
	if taken || !nameRe.MatchString(base) { // some builds can't take a space in the path
		return codeName(base, main)
	}
	return base
}

// folderOfCopies is the other way round.
func folderOfCopies(name string) string {
	for _, p := range allPlaces() {
		if p.Copies == name {
			return p.Path
		}
	}
	if dir := filepath.Join(conf().ProjectsDir, name); isDir(dir) {
		return dir
	}
	for _, p := range allProjects() {
		if copiesName(p.Dir) == name {
			return p.Dir
		}
	}
	return filepath.Join(conf().ProjectsDir, name)
}

// ---- whether a folder is there. In one the system guards (Documents) the first look puts a question on the computer's screen
// and hangs until it's answered, so that's done apart, and nobody waits for it but whoever asked for the folder. ----

const (
	lookThere  = ""
	lookGone   = "gone"
	lookClosed = "closed" // the system, or the folder's rights, don't let us in
	lookAsking = "asking" // the question is on the screen
)

type looked struct {
	State    string
	Git      bool
	Empty    bool
	Modified time.Time
}

var looks = struct {
	sync.Mutex
	last map[string]looked
	at   map[string]time.Time
	now  map[string]chan struct{}
}{last: map[string]looked{}, at: map[string]time.Time{}, now: map[string]chan struct{}{}}

func lookInto(dir string) (l looked) {
	fi, err := os.Stat(dir)
	if err == nil && fi.IsDir() {
		l.Modified = fi.ModTime()
		var f *os.File
		if f, err = os.Open(dir); err == nil {
			_, err = f.Readdirnames(1)
			f.Close()
			if err != nil && !errors.Is(err, os.ErrPermission) {
				err = nil // empty
			}
		}
	}
	switch {
	case errors.Is(err, os.ErrPermission):
		l.State = lookClosed
	case err != nil || !fi.IsDir():
		l.State = lookGone
	default:
		_, err := os.Lstat(filepath.Join(dir, ".git"))
		l.Git, l.Empty = err == nil, isEmptyProject(dir)
	}
	return l
}

// lookInside is lookInto, tests put a slow one in its place.
var lookInside = lookInto

// look says what's known of the folder. In a guarded one it waits that long at most, and what was seen last stands meanwhile.
func look(dir string, wait time.Duration) looked {
	if !guardedFolder(dir) {
		return lookInto(dir)
	}
	looks.Lock()
	last, known := looks.last[dir]
	if known && time.Since(looks.at[dir]) < 10*time.Second && last.State == lookThere {
		looks.Unlock()
		return last
	}
	done := looks.now[dir]
	if done == nil {
		done = make(chan struct{})
		looks.now[dir] = done
		go func() {
			l := lookInside(dir)
			looks.Lock()
			was, had := looks.last[dir]
			looks.last[dir], looks.at[dir] = l, time.Now()
			delete(looks.now, dir)
			looks.Unlock()
			close(done)
			if !had || was.State != l.State {
				listChanged()
			}
		}()
	}
	looks.Unlock()
	select {
	case <-done:
		looks.Lock()
		defer looks.Unlock()
		return looks.last[dir]
	case <-time.After(wait):
	}
	if known {
		return last
	}
	return looked{State: lookAsking}
}

// folderReady is why an agent can't start in the folder. Only the project's own place is asked about when it's a guarded one:
// a copy is ours.
func folderReady(dir string) error {
	switch look(dir, 5*time.Second).State {
	case lookGone:
		return fmt.Errorf("the project folder %s is gone", dir)
	case lookClosed:
		return errors.New(closedWord(dir))
	case lookAsking:
		return errors.New(askingWord(dir))
	}
	return nil
}

func closedWord(dir string) string {
	if guardedFolder(dir) {
		return "macOS doesn't let Hegemon into " + tildePath(dir) + ": allow it in System Settings, Privacy & Security, Files and Folders, hegemon"
	}
	return "Hegemon may not open " + tildePath(dir) + ": see the folder's permissions"
}

func askingWord(dir string) string {
	return "macOS is asking on the computer's screen whether hegemon may open " + tildePath(dir) + ": allow it there, then try again"
}

// ---- connecting ----

// errAsking: the system's question is on the screen, ask again in a moment.
var errAsking = errors.New("asking")

// wholePath is the path as it really is; a guarded one is taken as it was given, links in it included.
func wholePath(path string) string {
	path = filepath.Clean(expandHome(strings.TrimSpace(path)))
	if guardedFolder(path) {
		return path
	}
	return realPath(path)
}

// notProject is why the folder can't be a project.
func notProject(dir string) string {
	home, root := realPath(homeDir), realPath(conf().ProjectsDir)
	switch {
	case !filepath.IsAbs(dir):
		return "The path has to begin with / or ~"
	case dir == "/" || inFolder(home, dir):
		return tildePath(dir) + " is too much for a project: pick a folder in it"
	case inFolder(root, dir):
		return "The projects' folder is there: what's in it is on the list by itself"
	case inFolder(dir, realPath(stateDir)), inFolder(dir, realPath(copiesRoot())):
		return "That's Hegemon's own folder"
	case slices.Contains(guardedFolders, tildePath(dir)) || filepath.Dir(dir) == "/Volumes":
		return tildePath(dir) + " is too much for a project: pick a folder in it"
	}
	return ""
}

type connected struct {
	Name    string   `json:"name"`
	Path    string   `json:"path"`
	Already bool     `json:"already,omitempty"` // it was a project before
	Moved   string   `json:"moved,omitempty"`   // the same project, it lay there
	Inside  string   `json:"inside,omitempty"`  // it's in that project's folder
	Holds   []string `json:"holds,omitempty"`   // those projects are in it
	Repo    string   `json:"repo,omitempty"`    // it's in a git repository, whose folder is that
}

// addPlace makes the folder a project. errAsking while the system's question isn't answered.
func addPlace(path, name string, wait time.Duration) (connected, error) {
	dir := wholePath(path)
	if why := notProject(dir); why != "" {
		return connected{}, errors.New(why)
	}
	if name != "" && !goodName(name) {
		return connected{}, errors.New("A project can't be called that")
	}
	switch look(dir, wait).State {
	case lookGone:
		return connected{}, errors.New("There's no folder " + tildePath(dir))
	case lookClosed:
		return connected{}, errors.New(closedWord(dir))
	case lookAsking:
		return connected{}, errAsking
	}
	dir = realPath(dir) // open now
	if why := notProject(dir); why != "" {
		return connected{}, errors.New(why)
	}
	c := connected{Path: tildePath(dir)}
	number, around := fileNumber(dir), ""
	for _, p := range allProjects() {
		if realOf(p.Dir) == dir {
			setFolder(p.Name, func(s *folderState) { s.Archived = false }) // whoever connects it wants to see it
			c.Name, c.Already = p.Name, true
			return c, nil
		}
		if of := realOf(p.Dir); inFolder(dir, of) && len(of) > len(around) { // the innermost
			c.Inside, around = p.Name, of
		} else if inFolder(of, dir) {
			c.Holds = append(c.Holds, p.Name)
		}
	}
	for n, p := range allPlaces() { // moved in the Finder: the number stays; a number is given out again, hence the name too
		if name == "" && number != 0 && p.File == number && filepath.Base(p.Path) == filepath.Base(dir) && look(p.Path, 0).State == lookGone {
			if err := movePlace(n, dir); err != nil {
				return c, err
			}
			c.Name, c.Moved = n, tildePath(p.Path)
			return c, nil
		}
	}
	if top, err := git(dir, "rev-parse", "--show-toplevel"); err == nil && realPath(top) != dir {
		c.Repo = tildePath(realPath(top))
	}
	var err error
	if c.Name, err = connect(dir, name); err != nil {
		return c, err
	}
	log.Printf("project %s connected: %s", c.Name, dir)
	listChanged()
	return c, nil
}

// realOf is realPath that doesn't touch a guarded folder: a connected one's path is real already.
func realOf(dir string) string {
	if guardedFolder(dir) {
		return dir
	}
	return realPath(dir)
}

// movePlace: the project's folder lies elsewhere now, moved by the user; the conversation, secrets and copies follow.
// (No chat's lock is held.)
func movePlace(name, to string) error {
	p, ok := placeOf(name)
	if !ok {
		return errors.New("No project " + name)
	}
	if p.Path == to {
		return nil
	}
	c := chatOf(name)
	if c != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.busy() {
			return errors.New("It's working: stop it first")
		}
		if len(c.auto().Jobs) > 0 {
			return errors.New("A task is being done there: stop it first")
		}
		if c.proc != nil {
			c.proc.stop()
			c.proc = nil
			c.endBackground()
		}
		c.letGo()
	}
	from := p.Path
	if err := changePlaces(func(m map[string]place) {
		p.Path, p.File = to, fileNumber(to)
		m[name] = p
	}); err != nil {
		return err
	}
	moveClaudeFiles(claudeProjectDir(from), claudeProjectDir(to))
	moveSecrets(from, to)
	for n := 1; n <= maxTurns; n++ {
		if copy := copyDir(to, n); isDir(copy) {
			for _, r := range projectRepos(to) {
				if _, err := git(filepath.Join(to, r), "worktree", "repair", filepath.Join(copy, r)); err != nil {
					log.Printf("copy %s: %v", copy, err)
				}
			}
		}
	}
	log.Printf("project %s: its folder was %s, now %s", name, from, to)
	if c != nil {
		c.movedFrom(from)
		c.moveRoomsFrom(from)
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Its folder is now " + tildePath(to)})
		c.emitMeta()
		c.scheduleSave()
	}
	listChanged()
	return nil
}

// movePlacesIn: a project's folder was renamed, and there are connected ones in it.
func movePlacesIn(from, to string) {
	in := map[string]string{} // old path: new
	for _, p := range allPlaces() {
		if rest, ok := strings.CutPrefix(p.Path, from+"/"); ok {
			in[p.Path] = filepath.Join(to, rest)
		}
	}
	if len(in) == 0 {
		return
	}
	if err := changePlaces(func(m map[string]place) {
		for n, p := range m {
			if now, ok := in[p.Path]; ok {
				p.Path = now
				m[n] = p
			}
		}
	}); err != nil {
		log.Printf("places: %v", err)
	}
	for old, now := range in {
		moveClaudeFiles(claudeProjectDir(old), claudeProjectDir(now))
	}
}

// renamePlace: only the name in Hegemon, the folder stays as the user has it. Safe with the chat's lock held.
func renamePlace(old, name string) error {
	return changePlaces(func(m map[string]place) {
		if p, ok := m[old]; ok {
			delete(m, old)
			m[name] = p
		}
	})
}

// forgetPlace takes the project off the list. Its folder stays, with everything in it; our copies of it go, what's unfinished
// in them committed to the tasks' branches (trashCopies). Safe with the chat's lock held.
func forgetPlace(name string) error {
	p, ok := placeOf(name)
	if !ok {
		return nil
	}
	if look(p.Path, 5*time.Second).State != lookThere {
		for n := 1; n <= maxTurns; n++ {
			if dir := copyDir(p.Path, n); isDir(dir) {
				if err := moveToTrash(dir); err != nil {
					return err
				}
			}
		}
	} else {
		copies := copiesOf(p.Path)
		repos := projectRepos(p.Path)
		if err := trashCopies(p.Path); err != nil {
			return err
		}
		for _, n := range copies { // or git would go on listing them in the user's repository
			for _, r := range repos {
				at := filepath.Join(copyDir(p.Path, n), r)
				if _, err := os.Stat(at); errors.Is(err, os.ErrNotExist) {
					git(filepath.Join(p.Path, r), "worktree", "remove", "--force", at)
				}
			}
		}
	}
	if err := changePlaces(func(m map[string]place) { delete(m, name) }); err != nil {
		return err
	}
	dropDescription(name) // another folder may come by that name
	log.Printf("project %s forgotten, its folder stays: %s", name, p.Path)
	return nil
}

// changeIfPlaced: a folder of the projects' folder with a name of its own (nameDoubles) has gone to the Trash.
func changeIfPlaced(name string) error {
	if _, ok := placeOf(name); !ok {
		return nil
	}
	return changePlaces(func(m map[string]place) { delete(m, name) })
}

// ---- the calls ----

func placeAnswer(c connected, err error) (int, any) {
	switch {
	case errors.Is(err, errAsking):
		return 200, map[string]bool{"asking": true} // the app asks again until it's answered
	case err != nil:
		return 409, errBody(err.Error())
	}
	return 200, c
}

// addProject is POST /api/places: {"path", "name"}.
func addProject(body json.RawMessage) (int, any) {
	var in struct{ Path, Name string }
	if json.Unmarshal(body, &in) != nil || in.Path == "" {
		return 400, errBody("bad request")
	}
	return placeAnswer(addPlace(in.Path, in.Name, 2*time.Second))
}

// placeProject is POST /api/projects/:name/place: where a project that was moved lies now.
func placeProject(name string, body json.RawMessage) (int, any) {
	var in struct{ Path string }
	if json.Unmarshal(body, &in) != nil || in.Path == "" {
		return 400, errBody("bad request")
	}
	return placeAnswer(putPlace(name, in.Path, 2*time.Second))
}

func putPlace(name, path string, wait time.Duration) (connected, error) {
	if _, ok := placeOf(name); !ok {
		return connected{}, errors.New("No project " + name)
	}
	dir := wholePath(path)
	if why := notProject(dir); why != "" {
		return connected{}, errors.New(why)
	}
	switch look(dir, wait).State {
	case lookGone:
		return connected{}, errors.New("There's no folder " + tildePath(dir))
	case lookClosed:
		return connected{}, errors.New(closedWord(dir))
	case lookAsking:
		return connected{}, errAsking
	}
	dir = realPath(dir)
	for _, p := range allProjects() {
		if realOf(p.Dir) == dir && p.Name != name {
			return connected{}, errors.New("That folder is the project " + p.Name + " already")
		}
	}
	return connected{Name: name, Path: tildePath(dir)}, movePlace(name, dir)
}
