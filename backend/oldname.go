package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Until Jan 1, 2027 Lunokod was Hegemon inside: the command, the folders, the service, the variables (docs/renaming.md). Here is all that
// the old name still does:
//
//   - the command: `hegemon` is a link to `lunokod`, and the agents' commands are known by either (ours);
//   - the variables: what's given as HEGEMON_X or TOWER_X is taken for LUNOKOD_X (adoptEnv), and what we give has both names (bothNames);
//   - the folders: the server moves them as it starts, and leaves a link at each old path, which chats, Claude's transcripts, git and
//     scripts go on naming (moveFolders). Until it has, everybody uses the old ones (placeNow);
//   - the service: a server started under the old name hands over to one under the new (takeName).

const (
	nowWord = "lunokod"
	oldWord = "hegemon"
)

// ours: the word is our command, by either name. `tower` was it until Dec 8.
func ours(word string) bool { return word == nowWord || word == oldWord }

// placeNow is a folder or a file of ours: where it lies now, or under the old name as long as that hasn't been moved.
func placeNow(now, old string) string {
	if moved(old) {
		return now
	}
	return old
}

// moved: at the old path is nothing, or only the link.
func moved(old string) bool {
	fi, err := os.Lstat(old)
	return err != nil || fi.Mode()&os.ModeSymlink != 0
}

// ourHome is ~/.lunokod, for what has to lie at a path without spaces: copies, topics, locks.
func ourHome(in ...string) string {
	return filepath.Join(append([]string{placeNow(filepath.Join(homeDir, "."+nowWord), filepath.Join(homeDir, "."+oldWord))}, in...)...)
}

func ownConfig() string {
	return placeNow(filepath.Join(homeDir, ".config", nowWord), filepath.Join(homeDir, ".config", oldWord))
}

// ownState is the state folder of the real server.
func ownState() string {
	return placeNow(filepath.Join(stateHome(), nowWord), filepath.Join(stateHome(), oldWord))
}

// isOwn: the folder is the real server's state, whatever it's called by.
func isOwn(state string) bool {
	for _, name := range []string{nowWord, oldWord} {
		if state == filepath.Join(stateHome(), name) {
			return true
		}
	}
	return realPath(state) == realPath(ownState())
}

// ---- the variables ----

// envAdopted comes before every variable of the package that reads the environment: envOr names it.
var envAdopted = adoptEnv()

func adoptEnv() bool {
	both := os.Getenv(bothEnv) != ""
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		for _, old := range []string{"HEGEMON_", "TOWER_"} {
			if name, ok := strings.CutPrefix(k, old); ok && name != "" {
				if both && slices.Contains(givenBoth, name) {
					continue // we gave it as LUNOKOD_X too, and who has taken that away means it: a test server of a script, say
				}
				if _, set := os.LookupEnv("LUNOKOD_" + name); !set {
					os.Setenv("LUNOKOD_"+name, v)
				}
			}
		}
	}
	return true
}

// bothEnv says that what sessions are given came under both names.
const bothEnv = "LUNOKOD_BOTH"

var givenBoth = []string{"CHAT", "SOCKET", "COPY", "TMP", "MAIL", "OUTSIDE"}

func unsetEnv(names ...string) {
	for _, n := range names {
		for _, p := range []string{"LUNOKOD_", "HEGEMON_", "TOWER_"} {
			os.Unsetenv(p + strings.TrimPrefix(n, "LUNOKOD_"))
		}
	}
}

// bothNames adds to each LUNOKOD_X its HEGEMON_X: scripts in the user's projects read those.
func bothNames(env []string) []string {
	var out []string
	for _, kv := range env {
		out = append(out, kv)
		if rest, ok := strings.CutPrefix(kv, "LUNOKOD_"); ok {
			out = append(out, "HEGEMON_"+rest)
		}
	}
	return append(out, bothEnv+"=1")
}

// ---- the folders ----

// moveWhole gives a folder or a file its new path and leaves a link at the old one, in a single step, so that there's never a moment, nor a
// crash, with neither: a link to the new path is made at the new path itself, and the two change places. Done already, or nothing there: false.
func moveWhole(old, now string) (bool, error) {
	if moved(old) {
		return false, nil
	}
	if fi, err := os.Lstat(now); err == nil {
		to, _ := os.Readlink(now)
		switch {
		case fi.Mode()&os.ModeSymlink != 0 && to == now: // a start before this one ended here
		case fi.IsDir() && os.Remove(now) == nil: // empty
		default:
			return false, fmt.Errorf("%s stays: there's %s already", old, now)
		}
		os.Remove(now)
	}
	if err := os.Symlink(now, now); err != nil {
		return false, err
	}
	if err := swapPaths(old, now); err != nil {
		os.Remove(now)
		return false, err
	}
	return true, nil
}

// moveFolders has what the real server keeps go over to the new name. The caller holds the state's lock, by the old path; true: the paths
// this process knows are the old ones, and it has to begin anew.
func moveFolders() bool {
	any := false
	for _, m := range [][2]string{
		{filepath.Join(homeDir, ".config", oldWord), filepath.Join(homeDir, ".config", nowWord)},
		{filepath.Join(homeDir, "."+oldWord), filepath.Join(homeDir, "."+nowWord)},
		{filepath.Join(logsDir(), oldWord+".log"), filepath.Join(logsDir(), nowWord+".log")},
		{filepath.Join(stateHome(), oldWord), filepath.Join(stateHome(), nowWord)}, // the last: it says that all is done
	} {
		did, err := moveWhole(m[0], m[1])
		if err != nil {
			log.Printf("the new name: %v", err)
		}
		if did {
			log.Printf("the new name: %s is %s now, with a link at the old path", m[0], m[1])
		}
		any = any || did
	}
	return any
}

// settleFolders is what names the moved folders from outside of them; at every start, since one that was cut off is gone over again.
func settleFolders() {
	for _, in := range []string{filepath.Join(homeDir, "."+nowWord), filepath.Join(stateHome(), nowWord)} {
		old := filepath.Join(filepath.Dir(in), strings.Replace(filepath.Base(in), nowWord, oldWord, 1))
		if fi, err := os.Lstat(old); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			continue // never was there
		}
		moveClaudeUnder(old, in)
	}
	for _, pattern := range []string{"*", filepath.Join("*", reposFolder, "*"), filepath.Join("..", "deliver", "*")} {
		dirs, _ := filepath.Glob(filepath.Join(homeDir, "."+nowWord, "copies", pattern))
		for _, d := range dirs {
			settleCopy(d)
		}
	}
	oldTemp := strings.Replace(scratchRootOf(filepath.Join(stateHome(), oldWord)), nowWord, oldWord, 1)
	if ownFolderThere(oldTemp) == nil { // reports and open sessions name files in it
		if _, err := moveWhole(oldTemp, scratchRoot()); err != nil {
			log.Printf("the new name: %v", err)
		}
	}
}

// moveClaudeUnder: Claude keeps a conversation by the real path of its folder, and looks for it there when it's resumed.
func moveClaudeUnder(old, now string) {
	all := filepath.Join(homeDir, ".claude", "projects")
	in, _ := os.ReadDir(all)
	for _, e := range in {
		if rest, ok := strings.CutPrefix(e.Name(), claudeEncoded(old)+"-"); ok && e.IsDir() {
			moveClaudeFiles(filepath.Join(all, e.Name()), filepath.Join(all, claudeEncoded(now)+"-"+rest))
		}
	}
}

// settleCopy: git knows each of its worktrees by the path, and we keep two files of ours in git's folder for it.
func settleCopy(dir string) {
	data, err := os.ReadFile(filepath.Join(dir, ".git"))
	gd, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: ")
	if err != nil || !ok {
		return
	}
	if !filepath.IsAbs(gd) {
		gd = filepath.Join(dir, gd)
	}
	back := filepath.Join(gd, "gitdir")
	if data, err := os.ReadFile(back); err == nil {
		if rest, ok := strings.CutPrefix(string(data), filepath.Join(homeDir, "."+oldWord)+"/"); ok {
			if err := writeAside(back, []byte(filepath.Join(homeDir, "."+nowWord)+"/"+rest)); err != nil {
				log.Printf("the new name: %v", err)
			}
		}
	}
	for _, f := range []string{"-used", "-brought.json"} {
		if was := filepath.Join(gd, oldWord+f); isFile(was) && !there(filepath.Join(gd, nowWord+f)) {
			os.Rename(was, filepath.Join(gd, nowWord+f))
		}
	}
}

// beginAnew is this same process with the program from its first line, for the paths it holds.
func beginAnew() {
	self, err := os.Executable()
	if err == nil {
		err = syscall.Exec(self, os.Args, os.Environ())
	}
	log.Fatalf("the new name: starting again: %v", err)
}

// ---- the program and the service ----

// renameProgram gives the program its new name, and the old one to a link beside it; path is where it is now.
func renameProgram(path string) (string, error) {
	dir, base := filepath.Split(path)
	if base != oldWord {
		return path, nil
	}
	now := filepath.Join(dir, nowWord)
	if moved(path) { // `make install` has done it
		if real, err := filepath.EvalSymlinks(path); err == nil && real == realPath(now) {
			return now, nil
		}
		return path, nil
	}
	if err := freeCommand(now); err != nil {
		return path, err
	}
	link := filepath.Join(dir, "."+oldWord+"-link")
	os.Remove(link)
	os.Remove(now)
	if err := os.Link(path, now); err != nil {
		return path, err
	}
	if err := errors.Join(os.Symlink(nowWord, link), os.Rename(link, path)); err != nil {
		return path, err
	}
	if was := oldProgram(path); isFile(was) { // the version before, to go back to (watchNew)
		os.Rename(was, oldProgram(now))
	}
	return now, nil
}

// freeCommand: on Linux the window's command was `lunokod` while the server's was `hegemon`; it's `lunokod-window` now (docs/linux-app.md).
func freeCommand(path string) error {
	to, err := os.Readlink(path)
	if err != nil || !strings.Contains(to, "/"+nowWord+"/current/") {
		return nil
	}
	return os.Rename(path, path+"-window")
}

// oldService is the service's name before; another one for a trial.
var oldService = envOr("LUNOKOD_OLD_SERVICE", oldServiceName)

const handoverWait = time.Minute

// takeName is a server's first step under the old service, before it touches anything: it has the program and the service go over to the
// new name. The new one ends this one (dropOldService); if it doesn't come, this one goes on as it was, and tries at its next start.
func takeName() {
	if ownService() != oldService || serviceLabel == oldService {
		return
	}
	err := handService()
	if err == nil {
		time.Sleep(handoverWait)
		err = errors.New("nobody came")
	}
	dropService(serviceLabel)
	log.Printf("the new name: the service stays %s for now: %v", oldService, err)
}

func handService() error {
	was := programOf(oldService)
	if was == "" {
		return errors.New("its file can't be read")
	}
	now, err := renameProgram(was)
	if err != nil {
		return err
	}
	oldLog, newLog := filepath.Join(logsDir(), oldWord+".log"), filepath.Join(logsDir(), nowWord+".log")
	if os.Getenv("LUNOKOD_STATE") == "" {
		if _, err := moveWhole(oldLog, newLog); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(serviceFile(oldService))
	if err != nil {
		return err
	}
	text := strings.NewReplacer(">"+was+"<", ">"+now+"<", `"`+was+`"`, `"`+now+`"`, oldLog, newLog, ">"+oldService+"<", ">"+serviceLabel+"<",
		`"hegemon install"`, `"lunokod install"`).Replace(string(data))
	if err := os.WriteFile(serviceFile(serviceLabel), []byte(text), 0o644); err != nil {
		return err
	}
	log.Printf("the new name: the service goes over from %s to %s", oldService, serviceLabel)
	return registerService(serviceLabel, serviceFile(serviceLabel))
}

// dropOldService is the new one's part, its first step too.
func dropOldService() {
	if ownService() != serviceLabel {
		return
	}
	if _, file := serviceJob(oldService); file != "" || isFile(serviceFile(oldService)) {
		if err := dropService(oldService); err != nil {
			log.Printf("the new name: %s: %v", oldService, err)
			return
		}
		log.Printf("the new name: the service is %s now, %s is gone", serviceLabel, oldService)
	}
	if self, err := os.Executable(); err == nil { // it may have been installed beside the old one
		old := filepath.Join(filepath.Dir(self), oldWord)
		if filepath.Base(self) == nowWord && !moved(old) && programVersion(old) != "" {
			link := filepath.Join(filepath.Dir(self), "."+oldWord+"-link")
			os.Remove(link)
			if errors.Join(os.Symlink(nowWord, link), os.Rename(link, old)) == nil {
				os.Remove(oldProgram(old))
			}
		}
	}
}

// dropOldLinks takes away the links at the old paths, after an uninstall, where they lead to nothing any more.
func dropOldLinks(bin string) {
	for _, p := range []string{filepath.Join(bin, "tower"), filepath.Join(bin, oldWord), filepath.Join(homeDir, ".config", oldWord), filepath.Join(homeDir, "."+oldWord),
		filepath.Join(logsDir(), oldWord+".log"), filepath.Join(stateHome(), oldWord)} {
		fi, err := os.Lstat(p)
		if _, to := os.Stat(p); err == nil && fi.Mode()&os.ModeSymlink != 0 && errors.Is(to, os.ErrNotExist) {
			os.Remove(p)
		}
	}
}

// serviceName is what we're known by to whoever starts us: under the old name as long as it's only that one.
func serviceName() string {
	if !isFile(serviceFile(serviceLabel)) && isFile(serviceFile(oldService)) {
		return oldService
	}
	return serviceLabel
}

func serviceProgram() string { return programOf(serviceName()) }

// jobNow is serviceJob, also when the service has gone over to the new name meanwhile.
func jobNow(label string) (pid int, file string) {
	if pid, file = serviceJob(label); file == "" && label == oldService {
		return serviceJob(serviceLabel)
	}
	return pid, file
}

// calledByOldName: a version from before asks a new one what it is, and knows only its own word (programVersion).
func calledByOldName() bool {
	base := filepath.Base(os.Args[0])
	return strings.HasPrefix(strings.TrimPrefix(base, "."), oldWord)
}

// oursRe is ours in a pattern.
const oursRe = `(?:` + nowWord + `|` + oldWord + `)`
