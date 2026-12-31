package main

import (
	"bufio"
	"bytes"
	"cmp"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// What builds leave in the copies no task is in goes some hours after the last one; the copy stays (the user, Dec 27, after the
// disk had filled up twice in a day with mimic's: 42 GB in six copies). dropOldCopies takes a whole copy only after a week.
//
// Only what its tool surely makes anew, by the tool's own names: agents keep logs, measurements and a virtual machine's scripts in
// target/ too, and those stay. docs/task-copies.md, In copies.

const (
	buildIdle  = 3 * time.Hour
	buildShort = 30 * time.Minute // with less than buildRoom free
	// Well before diskLeft, where tasks begin to wait for room: on Dec 27 an evening's builds took 20 GB.
	buildRoom  = 60 << 30
	buildsLook = 10 * time.Minute
)

// build is what one tool made in one place.
type build struct {
	Root  string   // the folder; a program at work in it keeps all of it
	Parts []string // what goes
}

var (
	cargoFolders = []string{".fingerprint", "build", "deps", "examples", "incremental"}
	cargoLocks   = []string{".cargo-lock", ".cargo-build-lock", ".cargo-artifact-lock"}
	// Not Logs and TestResults, where the results of tests are.
	xcodeParts = []string{"Build", "CompilationCache.noindex", "Index.noindex", "ModuleCache.noindex", "SDKExplicitPrecompiledModules", "SDKStatCaches.noindex", "SourcePackages"}
	swiftParts = regexp.MustCompile(`^(artifacts|checkouts|repositories|registry|index-build|plugins|debug|release|out|[a-z0-9_]+-(apple|unknown)-[a-z0-9.-]+|workspace-state\.json|manifest\.pif|build\.db|(debug|release|plugin-tools)\.yaml|\.buildSystem_\w+|\.lock)$`)
	nodeLocks  = []string{"package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml", "bun.lock", "bun.lockb"}
)

const cacheTag = "Signature: 8a477f597d28d172789f06886806bc55" // of CACHEDIR.TAG, the same for every tool

// xcodeDeep is how far under an ignored folder Xcode's is looked for: ios/build/sim, where git ignores ios/build.
const xcodeDeep = 2

// buildsIn is all there is of that in a copy. Whatever is in doubt isn't named.
func buildsIn(dir string) (out []build) {
	list, err := git(dir, "ls-files", "-o", "-i", "--exclude-standard", "--directory", "-z")
	if err != nil {
		return nil
	}
	tracked := func(p string) bool {
		s, err := git(dir, "ls-files", "-z", "--", p)
		return err == nil && s != ""
	}
	for _, f := range nulls(list) {
		if !strings.HasSuffix(f, "/") {
			continue
		}
		top := filepath.Join(dir, f)
		var got []build
		switch filepath.Base(top) {
		case "target":
			got = cargoBuilds(top)
		case "node_modules":
			if tracked(filepath.Join(filepath.Dir(top), "package.json")) && nodeLocked(dir, filepath.Dir(top), tracked) {
				got = []build{{top, []string{top}}}
			}
		case ".build":
			if tracked(filepath.Join(filepath.Dir(top), "Package.swift")) {
				if parts := entries(top, func(e fs.DirEntry) bool { return swiftParts.MatchString(e.Name()) }); len(parts) > 0 {
					got = []build{{top, parts}}
				}
			}
		default:
			got = xcodeBuilds(top, xcodeDeep)
		}
		if len(got) > 0 && gitOK(dir, "check-ignore", "-q", "--", top) && !tracked(top) {
			out = append(out, got...)
		}
	}
	return out
}

func entries(dir string, is func(fs.DirEntry) bool) (out []string) {
	in, _ := os.ReadDir(dir)
	for _, e := range in {
		if is(e) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

func subfolders(dir string) []string { return entries(dir, fs.DirEntry.IsDir) }

// cargoBuilds: target/debug, target/<platform>/release and the like, known by cargo's .fingerprint.
func cargoBuilds(target string) (out []build) {
	if !strings.HasPrefix(headOf(filepath.Join(target, "CACHEDIR.TAG")), cacheTag) {
		return nil
	}
	add := func(dir string) bool {
		if !isDir(filepath.Join(dir, ".fingerprint")) {
			return false
		}
		out = append(out, build{dir, entries(dir, func(e fs.DirEntry) bool {
			name := e.Name()
			if slices.Contains(cargoFolders, name) {
				return e.IsDir()
			}
			if e.IsDir() && filepath.Ext(name) != ".dSYM" {
				return false
			}
			// A program or library has its list of sources beside it: mimic-client and mimic-client.d.
			return slices.Contains(cargoLocks, name) || isFile(filepath.Join(dir, strings.TrimSuffix(name, filepath.Ext(name))+".d"))
		})})
		return true
	}
	for _, d := range subfolders(target) {
		if !add(d) {
			for _, deeper := range subfolders(d) {
				add(deeper)
			}
		}
	}
	return out
}

// headOf is the beginning of a small file.
func headOf(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	b := make([]byte, 4<<10)
	n, _ := f.Read(b)
	return string(b[:n])
}

// xcodeBuilds: what xcodebuild was given as -derivedDataPath.
func xcodeBuilds(dir string, deep int) (out []build) {
	if isDir(filepath.Join(dir, "Build")) && byXcode(dir) {
		return []build{{dir, entries(dir, func(e fs.DirEntry) bool { return e.IsDir() && slices.Contains(xcodeParts, e.Name()) })}}
	}
	if deep > 0 {
		for _, d := range subfolders(dir) {
			out = append(out, xcodeBuilds(d, deep-1)...)
		}
	}
	return out
}

// nodeLocked: git has the exact versions, here or further up in the copy.
func nodeLocked(copy, dir string, tracked func(string) bool) bool {
	for {
		if slices.ContainsFunc(nodeLocks, func(l string) bool { return tracked(filepath.Join(dir, l)) }) {
			return true
		}
		if dir == copy || len(dir) <= len(copy) {
			return false
		}
		dir = filepath.Dir(dir)
	}
}

// ---- programs at work there ----

// procFiles is what a running program has to do with folders.
type procFiles struct {
	Pid   int
	Name  string
	Cwd   string
	Files []string // its own program, libraries and all it holds open
	Args  string
}

// Docker's virtual machine holds open files of nearly every build there is, by its shared folders, long after anybody needed them.
// Its whole name is com.apple.Virtualization.VirtualMachine, of which lsof tells 31 letters.
const sharesAll = "com.apple.Virtualization."

// Xcode's service for devices stays for days, in the folder xcodebuild was called from.
const xcodeService = "DTServiceHub"

func within(path, dir string) bool { return path == dir || strings.HasPrefix(path, dir+"/") }

// worksIn: the program needs the build at root, in the copy dir. One that was started in a folder above it, as a dev server is beside
// its node_modules, may open it at any time.
func (p procFiles) worksIn(dir, root string) bool {
	if !strings.HasPrefix(p.Name, xcodeService) && (within(p.Cwd, root) || within(p.Cwd, dir) && within(root, p.Cwd)) {
		return true
	}
	if strings.HasPrefix(p.Name, sharesAll) {
		return false
	}
	return strings.Contains(p.Args, root+"/") || slices.ContainsFunc(p.Files, func(f string) bool { return within(f, root) })
}

// worksInCopy: the program needs something of the copy, whatever it is.
func (p procFiles) worksInCopy(dir string) bool {
	return p.worksIn(dir, dir) || strings.Contains(p.Args+" ", " "+dir+" ") // worksIn looks for what's under it
}

// readLsof takes `lsof -F pcfn`.
func readLsof(out []byte) (ps []procFiles) {
	kind := ""
	lines := bufio.NewScanner(bytes.NewReader(out))
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		l := lines.Text()
		if l == "" {
			continue
		}
		v := l[1:]
		if l[0] == 'p' {
			pid, _ := strconv.Atoi(v)
			ps = append(ps, procFiles{Pid: pid})
		}
		if len(ps) == 0 {
			continue
		}
		p := &ps[len(ps)-1]
		switch l[0] {
		case 'c':
			p.Name = v
		case 'f':
			kind = v
		case 'n':
			if !strings.HasPrefix(v, "/") {
			} else if kind == "cwd" {
				p.Cwd = v
			} else {
				p.Files = append(p.Files, v)
			}
		}
	}
	return ps
}

// ---- taking them away ----

var (
	buildsMu   sync.Mutex
	buildsGone = map[string]time.Time{} // the copies where nothing is left to take, by when they were last used
	buildsSaid = map[string]string{}    // what the log says of a copy whose build stays
)

// goneDir is where they're moved to at once, and deleted from without anybody waiting for that.
func goneDir(main string) string { return filepath.Join(keptDir(main), "gone") }

// dropBuilds clears the project's copies that no task is in. No lock held.
func (c *Chat) dropBuilds(now time.Time) {
	buildsMu.Lock()
	defer buildsMu.Unlock()
	main, taken := c.takeBuilds(now)
	if main == "" {
		return
	}
	for _, t := range taken {
		size := int64(0)
		for _, p := range t.at {
			size += ownSize(p)
		}
		log.Printf("copy %s: builds removed, %d MB, not used for %v: %s", t.dir, size>>20, t.idle.Round(time.Minute), strings.Join(t.names, ", "))
	}
	if gone := goneDir(main); there(gone) { // also what a stop of the server left there
		if err := removeAll(gone); err != nil {
			log.Printf("copy %s: %v", gone, err)
		}
	}
}

type takenBuilds struct {
	dir       string
	idle      time.Duration
	names, at []string // where they were in the copy, and are now
}

// idleNow is how long nobody has been in a copy before what tools made for it goes.
func idleNow() time.Duration {
	if diskFree(homeDir) < buildRoom {
		return buildShort
	}
	return buildIdle
}

type freeCopy struct {
	n    int
	dir  string
	used time.Time // last
}

// freeCopies is those that no task is in or waits to go on in, for as long as idleNow; main is "" if there's nothing to look at.
// Caller holds c.autoMu, so no task gets one meanwhile, and not c.mu.
func (c *Chat) freeCopies(now time.Time) (main string, free []freeCopy) {
	main, used, ok := c.copiesInUse()
	if !ok {
		return "", nil
	}
	c.mu.Lock()
	var waiting []string // the branches of tasks not done yet: one that waits for an answer goes on in its copy
	for _, t := range c.todos {
		waiting = append(waiting, t.branch())
	}
	c.mu.Unlock()
	idle := idleNow()
	for _, n := range copiesOf(main) {
		dir := copyDir(main, n)
		if slices.Contains(used, n) {
			touchCopy(dir) // so the time counts from the task's end, however it ends
			continue
		}
		p := copyUsed(dir)
		st, err := os.Stat(p)
		if p == "" || err != nil || now.Sub(st.ModTime()) < idle {
			continue
		}
		if b := gitBranch(dir); b != "" && slices.Contains(waiting, b) {
			continue
		}
		free = append(free, freeCopy{n, dir, st.ModTime()})
	}
	return main, free
}

// freeCopiesNow is the same for who holds no lock: by the time it's used a task may be in one.
func (c *Chat) freeCopiesNow(now time.Time) (string, []freeCopy) {
	if !serving.TryRLock() {
		return "", nil
	}
	defer serving.RUnlock()
	c.autoMu.Lock()
	defer c.autoMu.Unlock()
	return c.freeCopies(now)
}

// takeBuilds moves them out of the copies. While it does, no task gets one.
func (c *Chat) takeBuilds(now time.Time) (main string, taken []takenBuilds) {
	if !serving.TryRLock() {
		return "", nil
	}
	defer serving.RUnlock()
	c.autoMu.Lock()
	defer c.autoMu.Unlock()
	main, free := c.freeCopies(now)
	type due struct {
		freeCopy
		builds []build
	}
	var dues []due
	for _, f := range free {
		if buildsGone[f.dir].Equal(f.used) {
			continue
		}
		if builds := append(buildsIn(f.dir), innerBuilds(f.dir)...); len(builds) > 0 {
			dues = append(dues, due{f, builds})
		} else {
			buildsGone[f.dir] = f.used
		}
	}
	if len(dues) == 0 {
		return main, nil
	}
	procs, err := programs()
	if err != nil {
		log.Printf("copies: builds stay, the running programs can't be seen: %v", err)
		return main, nil
	}
	for i, d := range dues {
		t, stays := takenBuilds{dir: d.dir, idle: now.Sub(d.used)}, ""
		real, err := filepath.EvalSymlinks(d.dir) // as the system names it
		if err != nil {
			continue
		}
		for _, b := range d.builds {
			rel, _ := filepath.Rel(d.dir, b.Root)
			if at := slices.IndexFunc(procs, func(p procFiles) bool { return p.worksIn(real, filepath.Join(real, rel)) }); at >= 0 {
				stays = cmp.Or(stays, "program "+strconv.Itoa(procs[at].Pid)+" "+procs[at].Name+" works in "+rel)
				continue
			}
			for _, from := range b.Parts {
				to := filepath.Join(goneDir(main), strconv.FormatInt(time.Now().UnixNano(), 36), strconv.Itoa(i)+"-"+strconv.Itoa(len(t.at)))
				err := os.MkdirAll(filepath.Dir(to), 0o755)
				if err == nil {
					err = os.Rename(from, to)
				}
				if err != nil {
					log.Printf("copy %s: %v", d.dir, err)
					stays = cmp.Or(stays, rel+" can't be moved")
					continue
				}
				t.at = append(t.at, to)
				if !slices.Contains(t.names, rel) {
					t.names = append(t.names, rel)
				}
			}
		}
		if len(t.at) > 0 {
			taken = append(taken, t)
		}
		if stays == "" {
			buildsGone[d.dir] = d.used
		} else if buildsSaid[d.dir] != stays {
			log.Printf("copy %s: a build stays: %s", d.dir, stays)
		}
		buildsSaid[d.dir] = stays
	}
	return main, taken
}

// ownSize is what the files take, each counted once; those shared with another folder as APFS clones count too.
func ownSize(path string) (size int64) {
	seen := map[uint64]bool{}
	filepath.WalkDir(path, func(_ string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if in, err := e.Info(); err == nil {
			if st, ok := in.Sys().(*syscall.Stat_t); ok && !seen[st.Ino] {
				if st.Nlink > 1 {
					seen[st.Ino] = true
				}
				size += st.Blocks * 512
			}
		}
		return nil
	})
	return size
}

// removeAll also takes folders nobody may write in, as some tools leave them.
func removeAll(dir string) error {
	if os.RemoveAll(dir) == nil {
		return nil
	}
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if e != nil && e.IsDir() {
			os.Chmod(p, 0o700)
		}
		return nil
	})
	return os.RemoveAll(dir)
}
