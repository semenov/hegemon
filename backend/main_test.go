package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// Tests never write to the real server's state folder: they share one of their own, and a test that
// needs it empty calls emptyState. Don't set stateDir in a test: a chat saves itself a second after
// a change, so late saves went to the real folder, put back by then, and test chats showed in the
// user's list (Dec 22). With LUNOKOD_STATE (TestDictation, TestSend) that folder is used.
func TestMain(m *testing.M) {
	if os.Getenv("HEAR_FAKE") != "" { // hearing_test.go: the program that recognizes speech is this one
		fakeHear()
		return
	}
	if os.Getenv("HELP_MAIN") != "" { // help_test.go: the whole program
		main()
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "runner" { // long_test.go: the runner is this program
		go endWithTests(os.Getppid())
		if cmdRunner(os.Args[2:]) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	// tools/test.sh itself runs in one. An older program's has only its old name, which ours would take over: on Jan 1, 2027 the trial of a
	// machine that never fits made a real one.
	unsetEnv(heavyEnv)
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "HEGEMON_") || strings.HasPrefix(k, "TOWER_") {
			os.Unsetenv(k)
		}
	}
	ownCache()
	if os.Getenv("LUNOKOD_STATE") != "" {
		os.Exit(m.Run())
	}
	dropLeft()
	// All that the tests make, t.TempDir's too, lies in one folder that has our number in its name.
	top, err := os.MkdirTemp("", fmt.Sprintf("%s%d-", testsTop, os.Getpid()))
	if err != nil {
		log.Fatal(err)
	}
	os.Setenv("TMPDIR", top)
	dir := filepath.Join(top, "state")
	os.Mkdir(dir, 0o700)
	// Tests don't wait for room on this computer, nor hold tasks because of it: load_test.go says how it stands.
	os.Setenv(machineEnv, filepath.Join(top, "machine.json"))
	os.WriteFile(os.Getenv(machineEnv), mustJSON(idle), 0o600)
	realStateDir, stateDir = stateDir, dir
	agLimitsAfter = time.Hour
	checkBriefs = false // brief_test.go tries it; the others ask in a word
	softGateJudge = nil // gate_test.go tries it; the others don't call a live model
	goAfter = time.Hour // its timer outlives its test, and asks an OpenCode that has no login
	syncWrites, ownsState = false, true
	tailsReady.Store(true)
	pagesReady.Store(true)
	chatMade = madeChats.add
	checkKept, checkSaved = keptIsChat, diskIsKept // every save in every test (saving_test.go)
	code := m.Run()
	endLeft()
	os.RemoveAll(scratchRoot())
	removeAll(top)
	os.Exit(code)
}

const testsTop = "lunokod-tests-"

// dropLeft removes what tests left that were killed or ran out of time, once their process is gone: some 350 such folders lay there by Dec 28.
func dropLeft() {
	left, _ := filepath.Glob(filepath.Join(os.TempDir(), testsTop+"*"))
	for _, d := range left {
		pid, _, _ := strings.Cut(strings.TrimPrefix(filepath.Base(d), testsTop), "-")
		if n, err := strconv.Atoi(pid); err == nil && n > 0 && syscall.Kill(n, 0) == syscall.ESRCH {
			os.RemoveAll(scratchRootOf(filepath.Join(d, "state")))
			removeAll(d)
		}
	}
}

// endLeft ends whatever the tests started and didn't wait for, once for all of them. A runner looks for its "stop" once a second, and its
// folder was emptied before that: it stayed for hours, one for two days (hgm-ncnspj). A stand-in for Claude that macOS holds at its
// start is killed by the server only ten seconds later (claudeProc.end), when the tests are over.
func endLeft() {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		left := slices.DeleteFunc(under(os.Getpid(), 0, processes()), func(p process) bool { return strings.HasPrefix(p.cmd, "/bin/ps -axww ") }) // that looks for them
		if len(left) == 0 {
			return
		}
		for _, p := range left {
			syscall.Kill(-p.pid, syscall.SIGKILL) // if it has a group of its own: what it left behind there too
			syscall.Kill(p.pid, syscall.SIGKILL)
		}
	}
	log.Print("the tests left processes that don't end: pgrep -fl test")
}

// endWithTests ends a runner whose tests are gone without endLeft: a panic, a timeout, Ctrl-C.
func endWithTests(parent int) {
	for os.Getppid() == parent {
		time.Sleep(200 * time.Millisecond)
	}
	syscall.Kill(os.Getpid(), syscall.SIGTERM)
}

// The program itself, built once for a whole run: each linking is more than a second of a processor, and macOS looks each new program over.
var builtServer = sync.OnceValues(func() (string, error) {
	dir, err := os.MkdirTemp("", "lunokod-built") // TestMain's folder, which goes at the end
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "lunokod")
	if out, err := exec.Command("go", "build", "-o", path, ".").CombinedOutput(); err != nil {
		return "", fmt.Errorf("%v %s", err, out)
	}
	return path, nil
})

// buildServer puts it at path.
func buildServer(path string) error {
	built, err := builtServer()
	if err != nil {
		return err
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	if os.Link(built, path) == nil {
		return nil
	}
	data, err := os.ReadFile(built) // another disk
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o755)
}

// ownCache gives the servers that tests build the cache of tools/go.sh, which is kept under a limit, and turns away an agent that
// ran plain `go test`: that fills the cache all projects share (docs/testing.md, Build caches).
func ownCache() {
	if os.Getenv("GOCACHE") != "" || os.Getenv("CI") != "" {
		return
	}
	if os.Getenv("LUNOKOD_CHAT") != "" && slices.ContainsFunc(os.Args, func(a string) bool { return strings.HasPrefix(a, "-test.paniconexit0") }) {
		log.Fatal("Run ../tools/go.sh test instead of go test, with the same arguments, and the same for go build and go vet: docs/testing.md, Build caches.")
	}
	if dir, err := os.UserCacheDir(); err == nil {
		os.Setenv("GOCACHE", filepath.Join(dir, "lunokod-go-build"))
	}
}

// madeChats is every chat made since the folder was last emptied, also those no longer in the lists.
var madeChats chatsMade

type chatsMade struct {
	sync.Mutex
	all    []*Chat
	owners map[string]*Chat // who saves in a file
}

func (m *chatsMade) add(c *Chat) {
	m.Lock()
	defer m.Unlock()
	m.all = append(m.all, c)
}

// end: none of them saves any more, and a save under way is over. A chat saves itself a second after a change; one that a test had
// taken out of the lists, or put another with its ID in the place of (several rigs in one test), did so during the next test, and
// where that had a chat with the same ID, two wrote one file at once (hgm-hd93nd). The timers aren't stopped: a synctest's can't be from here.
func (m *chatsMade) end() {
	m.Lock()
	all := m.all
	m.all, m.owners = nil, nil
	m.Unlock()
	for _, c := range all {
		endChat(c)
	}
}

// endChat: it saves nothing from now on, as when its server is gone.
func endChat(c *Chat) {
	for end := time.Now().Add(5 * time.Second); !c.mu.TryLock(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) { // a test that broke off holding it: the cleanup would wait for ever, and nobody would see why it broke
			log.Printf("chat %s: its lock was never given back", c.meta.ID)
			return
		}
	}
	defer c.mu.Unlock()
	c.down = true
	c.file.flush()
}

// oneOwner: a file is saved by one chat, the server has no other lock against two. Caller holds c.mu.
func (m *chatsMade) oneOwner(c *Chat) {
	path := filepath.Join(c.savedIn(), c.meta.ID+".json")
	m.Lock()
	was := m.owners[path]
	if m.owners == nil {
		m.owners = map[string]*Chat{}
	}
	m.owners[path] = c
	m.Unlock()
	if was == nil || was == c || !was.mu.TryLock() { // held: it may wait for c
		return
	}
	defer was.mu.Unlock()
	if was.saves() && was.savedIn() == c.savedIn() {
		panic(path + ": two chats save in it")
	}
}

// emptyState gives the test an empty state folder, and empties it after.
func emptyState(t *testing.T) {
	sent.Lock()
	sent.path = ""
	sent.Unlock()
	os.Remove(filepath.Join(stateDir, "sent.json"))
	os.Remove(schedulesPath())
	scheduleStore.Lock()
	scheduleStore.dir = ""
	scheduleStore.Unlock()
	if realStateDir == "" {
		t.Skip("empties the state folder: run it without LUNOKOD_STATE")
	}
	clean := func() {
		madeChats.end()
		files, _ := os.ReadDir(stateDir)
		for _, f := range files {
			os.RemoveAll(filepath.Join(stateDir, f.Name()))
		}
		settingsMu.Lock()
		settingsNow = nil
		settingsMu.Unlock()
		paceMu.Lock()
		paceNow, paceMissed, paceWaits = nil, map[string]int{}, map[string]map[string]time.Time{}
		paceMu.Unlock()
		switchedMu.Lock()
		switchedNow = nil
		switchedMu.Unlock()
		taskStore.Lock()
		taskStore.byID = nil
		taskStore.Unlock()
		late.Lock()
		if late.timer != nil {
			late.timer.Stop()
		}
		late.files, late.timer, late.told = nil, nil, nil
		late.Unlock()
		linkStore.Lock()
		linkStore.byID = nil
		linkStore.Unlock()
		placesMu.Lock()
		places = nil
		placesMu.Unlock()
	}
	clean()
	t.Cleanup(clean)
}

var realStateDir string // to copy a real chat from (copyChat)

// copyChat brings a chat of the real server's into the test's state. Loading it there would write there: loading puts right what's saved.
func copyChat(t *testing.T, id string) {
	os.MkdirAll(chatsDir(), 0o755)
	from := filepath.Join(realStateDir, "chats", id)
	for _, end := range []string{".json", ".tail"} {
		if data, err := os.ReadFile(from + end); err == nil {
			err = os.WriteFile(filepath.Join(chatsDir(), id+end), data, 0o600)
			if err != nil {
				t.Fatal(err)
			}
		} else if end == ".json" || !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	if isDir(from) {
		if err := os.CopyFS(filepath.Join(chatsDir(), id), os.DirFS(from)); err != nil {
			t.Fatal(err)
		}
	}
}

// mailFor answers the agents' letters until the test ends. A loop left over from a test before read the state folder in the
// moment another test had put the real server's in its place, and could take and answer the letters there (Dec 26).
func mailFor(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		serveMail(ctx)
		close(done)
	}()
	t.Cleanup(func() {
		stop()
		<-done
	})
}

var setsState = regexp.MustCompile(`(?m)^[^"/\n]*\bstateDir(, *[\w.]+)* *=[^=].*$`)

// The state folder is one for all tests, and what they leave behind (a chat's save a second later, the queue's step) goes
// by it: none may put another in its place, the real server's least of all. Give the function the folder instead.
func TestStateStays(t *testing.T) {
	for line, want := range map[string]bool{"\tstateDir = x": true, "\ta, stateDir = b, c": true, "\tstateDir, a = b, c": true, "\tdefer func() { stateDir = was }()": true,
		"\twas := stateDir": false, "\tif stateDir == x {": false, "\tp := filepath.Join(stateDir, x)": false, "\tos.Remove(filepath.Join(stateDir, x)); a = b": false} {
		if setsState.MatchString(line) != want {
			t.Errorf("%q: %v", line, !want)
		}
	}
	files, _ := filepath.Glob("*_test.go")
	for _, f := range files {
		if f == "main_test.go" { // TestMain, before any test
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range setsState.FindAllString(string(data), -1) {
			t.Errorf("%s: %s", f, strings.TrimSpace(line))
		}
	}
}

// testChat is a chat outside the list, with no save left waiting when the test ends.
func testChat(t *testing.T, id string) *Chat {
	c := newChat(ChatMeta{ID: id, Project: "p"})
	t.Cleanup(func() { endChat(c) })
	return c
}

// writeTask puts a task into the store as it is. Caller holds taskStore.
func writeTask(s *storedTask, now int64) {
	if w, changed := storeTask(&s.Todo, s.Project, s.Status, s.Order, now); changed {
		w.do()
	}
}
