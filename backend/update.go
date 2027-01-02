package main

import (
	"context"
	"crypto/sha256"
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

// The server goes over to a new version by itself, within ten minutes of its being installed (updateMost; the
// user, Dec 25, after a night when one waited for hours and the queue with it: "if it waits 10 minutes, all right.
// If it's going to wait for hours again, that's not"). `make install` needs to tell nobody: the server looks at the
// file it was started from. A new one is first tried on a copy of the chats (tryNew), so a broken build is never
// restarted onto.
//
//   - First it waits for a moment when nothing would be cut off: no chat and no task is busy, nothing runs in the
//     background, the user isn't writing or dictating (atWork, ready).
//   - If none comes, it cuts in (due, cutIn) as tools/restart-serve.sh does: between two commands if it can, and
//     what's cut off goes on by itself after the start (cut.go, auto.go). That somebody works is no reason to wait
//     longer, only what a restart would lose is (losing), and that for updateLate at most.
//   - A newer version installed meanwhile goes along, and the time doesn't begin anew: so however many are installed,
//     work is cut off once in about ten minutes at most.
//
// The queue goes on meanwhile. Only where a task has ended and nothing else is at work, the next one isn't started: the
// restart comes first, in seconds (holdTasks, holdMoment at most). A task that's just begun when the server cuts in goes on too.
//
// Only the server launchd runs does this; a scratch one with LUNOKOD_SELF_RESTART=1 (its starting again is
// up to whoever set that).

const (
	updateMost  = 10 * time.Minute
	updateCut   = updateMost - 70*time.Second // cutting in takes a minute (shutdown.go), finding the new file some seconds
	updateLate  = 5 * time.Minute             // longer than updateCut, for what would be lost
	holdMoment  = time.Minute                 // over the 20-30 s that atWork's "soon" takes
	updateRetry = 10 * time.Minute            // a version that didn't pass is tried again, the Mac may have been busy
	userQuiet   = 30 * time.Second            // after anything the user did in the app
	idleQuiet   = 5                           // seconds in a row with nothing at work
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
	case req.Method == "GET", req.Method == "SUB", req.Method == "UNSUB", req.Path == "/api/push", req.Path == "/api/device", req.Path == "/api/screen", strings.HasSuffix(req.Path, "/read"):
	default:
		userAt.Store(time.Now().UnixNano())
	}
}

// ---- what's at work ----

type work struct {
	what string
	soon bool // over in seconds
}

// atWork is all that a restart now would cut off. With no lock held.
func atWork() []work {
	var out []work
	add := func(soon bool, format string, args ...any) {
		out = append(out, work{what: fmt.Sprintf(format, args...), soon: soon})
	}
	now := time.Now()
	if now.Sub(time.Unix(0, userAt.Load())) < userQuiet {
		add(true, "the user has just written")
	}
	if dictating() {
		add(true, "a dictation")
	}
	if settingUp() {
		add(false, "an agent is being installed or signed in to")
	}
	if what := unsavedFiles(); what != "" {
		add(true, "%s: it isn't saved yet", what)
	}
	idle := map[string]bool{} // tasks' conversations where nothing goes on
	for _, c := range append(openRooms(), append(allTopics(), allChats()...)...) {
		if !c.lockSoon() {
			add(false, "a chat that doesn't answer")
			continue
		}
		name := "the chat of " + c.name()
		if c.isRoom() {
			name = "the task " + c.meta.Title
		}
		switch {
		case c.busy() || len(c.queued) > 0:
			add(false, "%s", name)
		case c.busyInBackground():
			add(false, "%s, in the background: %s", name, c.state.Background[0].name())
		case c.saveFails != nil:
			add(true, "%s: it isn't saved yet", name) // a restart would lose it
		case c.proc != nil && now.Sub(c.lastUse) < autoQuiet:
			add(true, "%s, just now", name) // it may go on by itself
		default:
			idle[c.meta.ID] = c.isRoom()
		}
		if !c.isRoom() {
			for _, j := range c.auto().Jobs {
				i := c.todoAt(j.Task)
				// Waiting out a limit, for its turn to merge or for a long command, it isn't at work: it goes on after a
				// restart just the same. Else it's between two turns.
				if i < 0 || j.Lead != "" || j.Until > now.UnixMilli() || j.Merge == mergeWaits || j.Waits != "" || c.todos[i].Room != "" && !idle[c.todos[i].Room] && getChat(c.todos[i].Room) != nil {
					continue
				}
				add(false, "the task %s", c.todos[i].name())
			}
		}
		c.mu.Unlock()
	}
	return out
}

// losing is what a restart would lose for good, "" if nothing: all else goes on after it. With no lock held.
func losing() string {
	if dictating() {
		return "a dictation"
	}
	for _, c := range append(openRooms(), append(allTopics(), allChats()...)...) {
		if !c.lockSoon() { // there's no use in waiting for it
			continue
		}
		fails, name := c.saveFails != nil, c.name()
		c.mu.Unlock()
		if fails {
			return "a chat of " + name + " that isn't saved yet"
		}
	}
	if what := unsavedFiles(); what != "" {
		return what + ", not saved yet"
	}
	return ""
}

// Hold is why the queue waits for the restart, for the app. In the chat's meta (Auto), but it means
// nothing to the next server (newChat).
type Hold struct {
	For   []string `json:"for"`   // always empty: until Dec 25 the queue also waited for tasks at work, named here. The app wants the field
	Until int64    `json:"until"` // not held longer than this (unix ms)
}

func (h *Hold) same(o *Hold) bool {
	return h == o || h != nil && o != nil && h.Until == o.Until
}

// noteQuiet keeps quietSince, given what's at work now, and returns it (0: something is at work).
func noteQuiet(ws []work) int64 {
	if slices.ContainsFunc(ws, func(w work) bool { return !w.soon }) {
		quietSince.Store(0)
		return 0
	}
	quietSince.CompareAndSwap(0, time.Now().UnixNano())
	return quietSince.Load()
}

// holdTasks: a new version waits, and nothing is at work: the queue leaves it that moment; nil if not. What the user
// started or answered isn't held (startNext). With no lock held.
func holdTasks() *Hold {
	if updateSince.Load() == 0 {
		return nil
	}
	q := noteQuiet(atWork())
	if q == 0 {
		return nil
	}
	until := time.Unix(0, q).Add(holdMoment)
	if time.Now().After(until) { // something keeps the restart from coming (the user goes on in the app): the tasks go first then
		return nil
	}
	return &Hold{For: []string{}, Until: until.UnixMilli()}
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

// fileHash is of the whole file; what tells one version from another is codePrint (platform_*.go).
func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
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
	since   time.Time               // when the version that waits, or one it has replaced, was found
	quiet   int                     // seconds with nothing at work
	told    time.Time               // when the log last said what's waited for
	kept    string                  // what the log last said would be lost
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
	found := time.Now()
	p, err := codePrint(u.path)
	if err == nil && p == u.running {
		u.seen, u.failed, u.since = st, time.Time{}, time.Time{}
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
	if updateSince.Load() != 0 {
		log.Printf("update: a newer version is installed and works; it goes along")
		return
	}
	if time.Since(u.since) > updateMost { // else a broken one came in between
		u.since = found
	}
	updateSince.Store(u.since.UnixNano())
	u.told, u.kept = time.Time{}, ""
	log.Printf("update: a new version is installed and works; restarting once nothing is at work, by %s in any case", u.since.Add(updateMost).Format("15:04:05"))
}

// ready, asked every second: true when the server may stop now with nothing cut off. Then nothing more is answered or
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
		if time.Since(u.told) > 3*time.Minute {
			u.told = time.Now()
			log.Printf("update: waiting for %s (%d at work)", w[0].what, len(w))
		}
		return false
	}
	if u.quiet++; u.quiet < idleQuiet {
		return false
	}
	if !serving.TryLock() { // a request under way; one that never ends is cut off when the time is up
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

// due: no such moment came in time, so the server cuts in.
func (u *updater) due() bool {
	since := updateSince.Load()
	if since == 0 || restarting.Load() {
		return false
	}
	late := time.Since(time.Unix(0, since)) - updateCut
	return late >= 0 && !u.keeps(late)
}

// keeps: something would be lost, and there's still time to wait for it.
func (u *updater) keeps(late time.Duration) bool {
	what := losing()
	if what == "" {
		return false
	}
	if late >= updateLate {
		log.Printf("update: not waiting any longer for %s", what)
		return false
	}
	if what != u.kept {
		u.kept = what
		log.Printf("update: the time is up, but a restart would lose %s: waiting for it, %s more at most", what, (updateLate - late).Round(time.Second))
	}
	return true
}

// cutIn stops what's at work, as the restart by hand does; true when the server may stop now.
func (u *updater) cutIn() bool {
	var ws []string
	for _, w := range atWork() {
		ws = append(ws, w.what)
	}
	log.Printf("update: the time is up, cutting in; it goes on after the start: %s", strings.Join(ws, "; "))
	waitIdle()
	// Another file came in that minute, and it isn't tried yet; or the user has begun to dictate.
	if u.untried() || u.keeps(time.Since(time.Unix(0, updateSince.Load()))-updateCut) {
		restarting.Store(false)
		return false
	}
	stopServing(5 * time.Second)
	return true
}

func updateLoop() {
	forced := os.Getenv("LUNOKOD_SELF_RESTART") != ""
	if os.Getenv("LUNOKOD_STATE") != "" && !forced {
		return
	}
	label := ownService()
	if label == "" && !forced {
		log.Printf("update: not started by %s, so it won't restart by itself", serviceManager)
		return
	}
	u, err := newUpdater()
	if err != nil {
		log.Printf("update: %v; it won't restart by itself", err)
		return
	}
	u.wait(time.Second)
	if label != "" {
		startReviver(u.path, label)
	}
	shutdown("update")
}

// wait returns once the server may stop for the new version.
func (u *updater) wait(second time.Duration) {
	for i := 0; ; i++ {
		time.Sleep(second)
		// The time is up, but the file is one that wasn't tried: that comes first, at every step, and only then does it cut in. On Dec 31 it
		// cut in again and again instead, 50 s each, in which no task was begun: five and seven times in a row.
		untried := u.due() && u.untried()
		if i%3 == 0 || untried {
			u.look()
		}
		if u.ready() || u.due() && !u.untried() && u.cutIn() {
			return
		}
	}
}

// untried: the file isn't the one that was looked at last.
func (u *updater) untried() bool {
	st, err := stampOf(u.path)
	return err != nil || st != u.seen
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
var trialFiles = []string{"chats", "rooms", "topics", "tasks", "folders.json", "places.json", "project_ids.json", "members.json", "settings.json", "limits.json", "models.json", "codex-models.json", "codex-limits.json", "antigravity-models.json", "antigravity-limits.json", "descriptions.json"}

var trialOK = regexp.MustCompile(`(?m)^trial ok: (\d+) chats$`)

// tryNew runs `lunokod trial` of the new file on a copy of the chats: whether macOS lets it run, and
// it reads what's there. An older version doesn't know the command, and doesn't pass.
func tryNew(path string) error {
	dir, err := os.MkdirTemp("", "lunokod-trial")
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
		if err := copyTree(from, state); err != nil {
			return fmt.Errorf("copying %s to try it on: %w", f, err)
		}
	}
	want := 0
	for _, c := range allChats() {
		if _, err := os.Stat(filepath.Join(state, "chats", c.meta.ID+".json")); err == nil {
			want++
		}
	}
	cf := conf()
	cf.ProjectsDir, cf.SketchesDir, cf.CopiesDir, cf.TopicsDir = filepath.Join(dir, "projects"), filepath.Join(dir, "sketches"), filepath.Join(dir, "copies"), filepath.Join(dir, "topics")
	data, _ := json.Marshal(cf)
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0o600); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "trial")
	cmd.Dir = dir
	cmd.Env = append(cleanEnv(), "LUNOKOD_STATE="+state, "LUNOKOD_CONFIG="+filepath.Join(dir, "config.json"),
		"TOWER_STATE="+state, "TOWER_CONFIG="+filepath.Join(dir, "config.json")) // what a version from before Jan 1, 2027 reads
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
	if os.Getenv("LUNOKOD_STATE") == "" || os.Getenv("LUNOKOD_CONFIG") == "" {
		return errors.New("trial is what the server runs to try a new version, on a copy of its state")
	}
	conf()
	if _, err := loadIdentity(); err != nil {
		return err
	}
	readChats()
	files, _ := filepath.Glob(filepath.Join(roomsDir(), "*.json"))
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".json")
		if err := tryChat(getChat(id)); err != nil {
			return err
		}
		chatsMu.Lock()
		delete(rooms, id) // one at a time in memory
		chatsMu.Unlock()
	}
	for _, c := range append(allChats(), allTopics()...) {
		if err := tryChat(c); err != nil {
			return err
		}
	}
	for _, path := range []string{"/api/chats", "/api/topics", "/api/tasks", "/api/tasks/days", "/api/tasks/history", "/api/tasks/feed", "/api/projects"} {
		if status, resp := callAPI(rpcRequest{Method: "GET", Path: path}); status != 200 {
			return fmt.Errorf("%s: %d %v", path, status, resp)
		}
	}
	fmt.Printf("trial ok: %d chats\n", len(allChats()))
	return nil
}

// tryChat: the chat can be shown, and its latest page read.
func tryChat(c *Chat) error {
	if c == nil {
		return nil // it couldn't be read, and that's in the log
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.snapshot()
	if n := len(c.pages); n > 0 && !c.pages[n-1].lost {
		if data, err := os.ReadFile(c.pages[n-1].path); err != nil {
			return err
		} else if _, err := parsePage(data); err != nil {
			return fmt.Errorf("%s: %w", c.pages[n-1].path, err)
		}
	}
	return nil
}

// ---- being started again ----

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
	_, file := jobNow(label)
	err = revive(old, 30*time.Second, func() int { pid, _ := jobNow(label); return pid }, func() error {
		if file == "" {
			return errors.New("the service's file isn't known")
		}
		return registerService(label, file)
	})
	if path, perr := os.Executable(); perr == nil && watchNew(path, 20*time.Second, 2*time.Minute, func() (int, string) { return jobNow(label) }) {
		if _, now := jobNow(label); now != file { // it has gone over to the new name
			label, file = serviceLabel, now
		}
		return registerService(label, file)
	}
	return err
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
	log.Printf("update: %s didn't start the new version; registering it again", serviceManager)
	return again()
}
