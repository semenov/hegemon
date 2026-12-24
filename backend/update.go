package main

import (
	"context"
	"crypto/sha256"
	"debug/macho"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// The server goes over to a new version by itself once nothing is at work (the user agreed, Dec 24;
// before, only when asked). `make install` needs to tell nobody: the server looks at the file it was
// started from. A new one is first tried on a copy of the chats (tryNew), so a broken build is never
// restarted onto. Then it waits, as long as it takes, for a moment when no chat and no task is busy,
// nothing runs in the background, and the user isn't writing or dictating.
//
// The queue would leave no such moment, so while a new version waits (holdTasks):
//   - where a task has ended and nothing else is at work, the next one isn't started: the restart comes
//     first, in seconds (holdMoment at most);
//   - after updateDrain also where other tasks still run (two at once, read-only ones), or one of them
//     would always be running: for drainHold at the start of every drainEvery, and not when one of them is
//     at something long. What the user started or answered isn't held, nor what was added meanwhile.
//
// Always for a limited time: on Dec 24 one task's hours in the background held every project's queue, and
// that task waited for another one, which was held.
//
// Only the server launchd runs does this; a scratch one with TOWER_SELF_RESTART=1 (its starting again is
// up to whoever set that).

const (
	updateDrain = 30 * time.Minute
	drainHold   = 10 * time.Minute
	drainEvery  = time.Hour
	holdMoment  = time.Minute      // over the 20-30 s that atWork's "soon" takes
	updateRetry = 10 * time.Minute // a version that didn't pass is tried again, the Mac may have been busy
	userQuiet   = 30 * time.Second // after anything the user did in the app
	idleQuiet   = 5                // seconds in a row with nothing at work
	idleHangs   = 120              // seconds idle, and still some request isn't over
)

// updateSince: when a checked new version was first waiting to be restarted onto (unix ns); 0: none is.
var updateSince atomic.Int64

// quietSince: since when nothing is at work but what's over in seconds (unix ns); 0: something is.
var quietSince atomic.Int64

// serving is held for reading while a request is answered or the queue takes a step, and for writing,
// for good, once the server is to stop: what comes then waits, unanswered, and the app sends it again
// to the new server. Only ever TryLock: a waiting Lock would block requests within requests.
var serving sync.RWMutex

// userAt: when the user last did something in the app (unix ns).
var userAt atomic.Int64

// noteUser: reading, and what the app does by itself, isn't the user's doing.
func noteUser(req rpcRequest) {
	switch {
	case req.Method == "GET", req.Method == "SUB", req.Method == "UNSUB", req.Path == "/api/push", strings.HasSuffix(req.Path, "/read"):
	default:
		userAt.Store(time.Now().UnixNano())
	}
}

// ---- what's at work ----

type workKind int

const (
	workSoon workKind = iota // over in seconds
	workTask                 // a task: it ends, in its time
	workChat                 // a chat's turn, a question to the user, a server left running: who knows
)

type work struct {
	what string
	kind workKind
	name string // the task's or the chat's, for the app
	long bool   // something in its background has run for longer than the queue is ever held
}

// atWork is all that a restart would cut off. With no lock held.
func atWork() []work {
	var out []work
	add := func(kind workKind, format string, args ...any) {
		out = append(out, work{what: fmt.Sprintf(format, args...), kind: kind})
	}
	now := time.Now()
	if now.Sub(time.Unix(0, userAt.Load())) < userQuiet {
		add(workSoon, "the user has just written")
	}
	dictMu.Lock()
	var ds []*dictation
	for _, d := range dictations {
		ds = append(ds, d)
	}
	dictMu.Unlock()
	for _, d := range ds { // not under dictMu (startDictation)
		if !d.expired() {
			add(workSoon, "a dictation")
		}
	}
	idle := map[string]bool{} // tasks' conversations where nothing goes on
	for _, c := range append(openRooms(), allChats()...) {
		c.mu.Lock()
		name, kind := "the chat of "+c.name(), workChat
		if c.isRoom() {
			name, kind = "the task "+c.meta.Title, workTask
		}
		n := len(out)
		switch {
		case c.busy() || len(c.queued) > 0 || c.freshTask != "":
			add(kind, "%s", name)
		case c.busyInBackground():
			add(kind, "%s, in the background: %s", name, c.state.Background[0].name())
		case c.proc != nil && now.Sub(c.lastUse) < autoQuiet:
			add(workSoon, "%s, just now", name) // it may go on by itself
		default:
			idle[c.meta.ID] = c.isRoom()
		}
		if len(out) > n {
			w := &out[n]
			w.name = map[bool]string{true: c.meta.Title, false: c.name()}[c.isRoom()]
			w.long = slices.ContainsFunc(c.state.Background, func(b BgTask) bool {
				return b.Start > 0 && now.Sub(time.UnixMilli(b.Start)) > drainHold
			})
		}
		if !c.isRoom() {
			for _, j := range c.auto().Jobs {
				i := c.todoAt(j.Task)
				// Waiting out a limit, or for its turn to merge, it isn't at work: it goes on after a
				// restart just the same. Else it's between two turns.
				if i < 0 || j.Lead != "" || j.Until > now.UnixMilli() || j.Merge == mergeWaits || c.todos[i].Room != "" && !idle[c.todos[i].Room] && getChat(c.todos[i].Room) != nil {
					continue
				}
				add(workTask, "the task %s", c.todos[i].name())
				out[len(out)-1].name = c.todos[i].name()
			}
		}
		c.mu.Unlock()
	}
	return out
}

// Hold is why the queue waits for the restart, for the app. In the chat's meta (Auto), but it means
// nothing to the next server (newChat).
type Hold struct {
	For   []string `json:"for"`   // the tasks being done that the restart waits for; none: it comes in a moment
	Until int64    `json:"until"` // not held longer than this (unix ms)
}

func (h *Hold) same(o *Hold) bool {
	return h == o || h != nil && o != nil && h.Until == o.Until && slices.Equal(h.For, o.For)
}

// noteQuiet keeps quietSince, given what's at work now, and returns it (0: something is at work).
func noteQuiet(ws []work) int64 {
	if slices.ContainsFunc(ws, func(w work) bool { return w.kind != workSoon }) {
		quietSince.Store(0)
		return 0
	}
	quietSince.CompareAndSwap(0, time.Now().UnixNano())
	return quietSince.Load()
}

// holdTasks: a new version waits, and the queue is to leave it a moment; nil if not. With no lock held.
func holdTasks() *Hold {
	since := updateSince.Load()
	if since == 0 {
		return nil
	}
	ws := atWork()
	if q := noteQuiet(ws); q != 0 {
		// Something keeps the restart from coming (the user goes on in the app): the tasks go first then.
		until := time.Unix(0, q).Add(holdMoment)
		if time.Now().After(until) {
			return nil
		}
		return &Hold{For: []string{}, Until: until.UnixMilli()}
	}
	waited := time.Since(time.Unix(0, since)) - updateDrain
	if waited < 0 || waited%drainEvery >= drainHold {
		return nil
	}
	h := &Hold{For: []string{}, Until: time.Unix(0, since).Add(updateDrain + waited.Truncate(drainEvery) + drainHold).UnixMilli()}
	for _, w := range ws {
		switch {
		case w.kind == workChat || w.long: // no telling when it's over, and it may wait for a held task itself
			return nil
		case w.kind == workTask && !slices.Contains(h.For, w.name):
			h.For = append(h.For, w.name)
		}
	}
	slices.Sort(h.For) // the conversations come in any order, and each change goes to the app
	return h
}

// holds: whether this task is held too. While others run, one added since the new version came isn't: it may
// be a server's breakdown, or what a running task waits for.
func (h *Hold) holds(t Todo) bool {
	return h != nil && !t.asked() && (len(h.For) == 0 || t.Created < updateSince.Load()/int64(time.Millisecond))
}

// ---- the new version ----

// fileStamp tells whether the file was changed, without reading it.
type fileStamp struct {
	inode uint64
	size  int64
	mtime time.Time
}

func stampOf(path string) (fileStamp, error) {
	st, err := os.Stat(path)
	if err != nil {
		return fileStamp{}, err
	}
	s := fileStamp{size: st.Size(), mtime: st.ModTime()}
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		s.inode = sys.Ino
	}
	return s, nil
}

// codePrint is the program's own, without its signature, which has the time in it: the same code
// installed again is no new version.
func codePrint(path string) (string, error) {
	h := sha256.New()
	if f, err := macho.Open(path); err == nil {
		defer f.Close()
		for _, s := range f.Sections {
			if s.Offset == 0 { // takes no place in the file
				continue
			}
			if _, err := io.Copy(h, s.Open()); err != nil {
				return "", err
			}
		}
		return fmt.Sprintf("%x", h.Sum(nil)), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

type updater struct {
	path    string
	running string                  // codePrint of this server
	try     func(path string) error // whether it works
	seen    fileStamp               // looked at already
	last    fileStamp               // as of the last look: a file still being written changes
	failed  time.Time               // when it didn't pass, or the restart didn't come off
	quiet   int                     // seconds with nothing at work
	told    time.Time               // when the log last said what's waited for
}

// look finds out about a new version.
func (u *updater) look() {
	st, err := stampOf(u.path)
	if err != nil {
		updateSince.Store(0) // nothing to start again from
		u.seen = fileStamp{}
		return
	}
	settled := st == u.last
	u.last = st
	if !settled || st == u.seen && (u.failed.IsZero() || time.Since(u.failed) < updateRetry) {
		return
	}
	p, err := codePrint(u.path)
	if err == nil && p == u.running {
		u.seen, u.failed = st, time.Time{}
		updateSince.Store(0)
		return
	}
	if err == nil {
		err = u.try(u.path)
	}
	if now, serr := stampOf(u.path); serr != nil || now != st {
		return // changed meanwhile: look again
	}
	again := st == u.seen
	u.seen = st
	if err != nil {
		u.failed = time.Now()
		updateSince.Store(0)
		if !again {
			log.Printf("update: the new version doesn't work, staying on this one: %v", err)
		}
		return
	}
	u.failed = time.Time{}
	if updateSince.CompareAndSwap(0, time.Now().UnixNano()) {
		log.Printf("update: a new version is installed and works; restarting once nothing is at work")
	}
}

// ready, asked every second: true when the server may stop now. Then nothing more is answered or
// started (serving).
func (u *updater) ready() bool {
	if updateSince.Load() == 0 || restarting.Load() { // or the script asked for it already
		u.quiet = 0
		quietSince.Store(0)
		return false
	}
	w := atWork()
	noteQuiet(w)
	if len(w) > 0 {
		u.quiet = 0
		if time.Since(u.told) > 10*time.Minute {
			u.told = time.Now()
			log.Printf("update: waiting for %s (%d at work)", w[0].what, len(w))
		}
		return false
	}
	if u.quiet++; u.quiet < idleQuiet {
		return false
	}
	if !serving.TryLock() {
		if u.quiet > idleHangs { // or the queue would be held for good
			log.Printf("update: some request doesn't end; trying again later")
			u.quiet, u.failed = 0, time.Now()
			updateSince.Store(0)
		}
		return false
	}
	restarting.Store(true)
	if st, err := stampOf(u.path); err == nil && st == u.seen && len(atWork()) == 0 {
		return true
	}
	restarting.Store(false)
	serving.Unlock()
	u.quiet = 0
	return false
}

func updateLoop() {
	forced := os.Getenv("TOWER_SELF_RESTART") != ""
	if os.Getenv("TOWER_STATE") != "" && !forced {
		return
	}
	label := launchdLabel()
	if label == "" && !forced {
		log.Printf("update: not started by launchd, so it won't restart by itself")
		return
	}
	u, err := newUpdater()
	if err != nil {
		log.Printf("update: %v; it won't restart by itself", err)
		return
	}
	for i := 0; ; i++ {
		time.Sleep(time.Second)
		if i%3 == 0 {
			u.look()
		}
		if u.ready() {
			if label != "" {
				startReviver(u.path, label)
			}
			shutdown("update")
		}
	}
}

func newUpdater() (*updater, error) {
	path, err := os.Executable()
	if err != nil {
		return nil, err
	}
	u := &updater{path: path, try: tryNew}
	if u.seen, err = stampOf(path); err != nil {
		return nil, err
	}
	u.running, err = codePrint(path)
	return u, err
}

// ---- trying it ----

// trialFiles is what the new version is tried on, of the state folder. No keys, no secrets.
var trialFiles = []string{"chats", "rooms", "tasks", "folders.json", "settings.json", "limits.json", "models.json", "codex-models.json", "codex-limits.json", "antigravity-models.json", "antigravity-limits.json", "descriptions.json"}

var trialOK = regexp.MustCompile(`(?m)^trial ok: (\d+) chats$`)

// tryNew runs `hegemon trial` of the new file on a copy of the chats: whether macOS lets it run, and
// it reads what's there. An older version doesn't know the command, and doesn't pass.
func tryNew(path string) error {
	dir, err := os.MkdirTemp("", "hegemon-trial")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	state := filepath.Join(dir, "state")
	if err := os.Mkdir(state, 0o700); err != nil {
		return err
	}
	for _, f := range trialFiles {
		from := filepath.Join(stateDir, f)
		if _, err := os.Stat(from); err != nil {
			continue
		}
		if exec.Command("/bin/cp", "-cR", from, state).Run() != nil { // a clone takes no time and no space
			if out, err := exec.Command("/bin/cp", "-R", from, state).CombinedOutput(); err != nil {
				return fmt.Errorf("copying %s to try it on: %s", f, lastLines(string(out), 2))
			}
		}
	}
	want := 0
	for _, c := range allChats() {
		if _, err := os.Stat(filepath.Join(state, "chats", c.meta.ID+".json")); err == nil {
			want++
		}
	}
	cf := conf()
	cf.ProjectsDir, cf.SketchesDir, cf.CopiesDir = filepath.Join(dir, "projects"), filepath.Join(dir, "sketches"), filepath.Join(dir, "copies")
	data, _ := json.Marshal(cf)
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0o600); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "trial")
	cmd.Dir = dir
	cmd.Env = append(cleanEnv(), "TOWER_STATE="+state, "TOWER_CONFIG="+filepath.Join(dir, "config.json"))
	cmd.WaitDelay = 5 * time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return errors.New("its trial took over a minute")
	}
	if err != nil {
		return fmt.Errorf("its trial failed: %v: %s", err, clip(lastLines(strings.TrimSpace(string(out)), 6), 600))
	}
	m := trialOK.FindSubmatch(out)
	if m == nil {
		return fmt.Errorf("its trial said nothing of use: %s", clip(oneLine(string(out)), 200))
	}
	if n, _ := strconv.Atoi(string(m[1])); n < want {
		return fmt.Errorf("it reads only %d of %d chats", n, want)
	}
	return nil
}

// cmdTrial is the new version's part: all that a start does with what's saved, short of moving folders
// about (loadChats), connecting and starting Claude.
func cmdTrial() error {
	if os.Getenv("TOWER_STATE") == "" || os.Getenv("TOWER_CONFIG") == "" {
		return errors.New("trial is what the server runs to try a new version, on a copy of its state")
	}
	conf()
	if _, err := loadIdentity(); err != nil {
		return err
	}
	readChats()
	rooms, _ := filepath.Glob(filepath.Join(roomsDir(), "*.json"))
	for _, f := range rooms {
		getChat(strings.TrimSuffix(filepath.Base(f), ".json"))
	}
	for _, c := range append(allChats(), openRooms()...) {
		c.mu.Lock()
		c.snapshot()
		c.mu.Unlock()
	}
	for _, path := range []string{"/api/chats", "/api/tasks", "/api/tasks/days", "/api/tasks/history", "/api/projects"} {
		if status, resp := callAPI(rpcRequest{Method: "GET", Path: path}); status != 200 {
			return fmt.Errorf("%s: %d %v", path, status, resp)
		}
	}
	fmt.Printf("trial ok: %d chats\n", len(allChats()))
	return nil
}

// ---- launchd ----

func launchdDomain() string { return "gui/" + strconv.Itoa(os.Getuid()) }

// launchdJob is what launchd says of a job: its process (0: none now) and its plist.
func launchdJob(label string) (pid int, plist string) {
	out, _ := exec.Command("launchctl", "print", launchdDomain()+"/"+label).Output()
	return parseJob(string(out))
}

func parseJob(out string) (pid int, plist string) {
	for _, l := range strings.Split(out, "\n") {
		if !strings.HasPrefix(l, "\t") || strings.HasPrefix(l, "\t\t") { // of the job itself
			continue
		}
		switch k, v, _ := strings.Cut(strings.TrimSpace(l), " = "); k {
		case "pid":
			pid, _ = strconv.Atoi(v)
		case "path":
			plist = v
		}
	}
	return pid, plist
}

// launchdLabel is the job this process is, "" if launchd doesn't run it: children inherit the variable.
func launchdLabel() string {
	label := os.Getenv("XPC_SERVICE_NAME")
	if label == "" || label == "0" {
		return ""
	}
	if pid, _ := launchdJob(label); pid != os.Getpid() {
		return ""
	}
	return label
}

// startReviver leaves behind a process that sees to it that launchd starts the new version: on Dec 23
// it refused one, 70 times, until the job was registered again (tools/restart-serve.sh does the same).
func startReviver(path, label string) {
	cmd := exec.Command(path, "revive", strconv.Itoa(os.Getpid()), label)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // launchd ends the job's own group with it
	if err := cmd.Start(); err != nil {
		log.Printf("update: %v", err)
	}
}

func cmdRevive(args []string) error {
	if len(args) != 2 {
		return errors.New("revive is what the server runs as it restarts by itself")
	}
	old, err := strconv.Atoi(args[0])
	if err != nil {
		return err
	}
	label := args[1]
	_, plist := launchdJob(label)
	return revive(old, 30*time.Second, func() int { pid, _ := launchdJob(label); return pid }, func() error {
		if plist == "" {
			return errors.New("its plist isn't known")
		}
		return register(label, plist)
	})
}

// revive waits for the old server to go and a new one to come, and registers the job again if none does.
func revive(old int, wait time.Duration, running func() int, again func() error) error {
	for end := time.Now().Add(time.Minute); syscall.Kill(old, 0) == nil && time.Now().Before(end); {
		time.Sleep(200 * time.Millisecond)
	}
	for end := time.Now().Add(wait); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
		if pid := running(); pid != 0 && pid != old {
			return nil
		}
	}
	log.Printf("update: launchd didn't start the new version; registering it again")
	return again()
}

// register gives launchd the job anew, in place of what it has under that name.
func register(label, plist string) error {
	exec.Command("launchctl", "bootout", launchdDomain()+"/"+label).Run()
	var err error
	for range 5 { // right after the bootout it may refuse
		var out []byte
		if out, err = exec.Command("launchctl", "bootstrap", launchdDomain(), plist).CombinedOutput(); err == nil {
			return nil
		}
		err = fmt.Errorf("launchctl: %v %s", err, out)
		time.Sleep(time.Second)
	}
	return err
}
