package main

import (
	"bytes"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// newVersion: one waits since then, for this test.
func newVersion(t *testing.T, since time.Time) {
	updateSince.Store(since.UnixNano())
	userAt.Store(0)
	quietSince.Store(0)
	t.Cleanup(func() { updateSince.Store(0); userAt.Store(0); quietSince.Store(0) })
}

// testUpdater looks at a file of its own, whose new contents pass if they say "good".
func testUpdater(t *testing.T) (u *updater, install func(string)) {
	path := filepath.Join(t.TempDir(), "hegemon")
	install = func(s string) { // as make install does
		if err := os.WriteFile(path+".new", []byte(s), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(path+".new", path); err != nil {
			t.Fatal(err)
		}
	}
	install("running")
	u = &updater{path: path, try: func(p string) error {
		if b, _ := os.ReadFile(p); !strings.HasPrefix(string(b), "good") {
			return errors.New("broken")
		}
		return nil
	}}
	u.seen, _ = stampOf(path)
	u.running, _ = codePrint(path)
	newVersion(t, time.Now())
	updateSince.Store(0)
	return u, install
}

func TestUpdateLook(t *testing.T) {
	u, install := testUpdater(t)
	look := func(want bool, what string) {
		t.Helper()
		u.look()
		u.look() // the first may be in the middle of a write
		if got := updateSince.Load() != 0; got != want {
			t.Fatalf("%s: waiting %v", what, got)
		}
	}
	look(false, "nothing new")
	install("broken")
	look(false, "broken")
	install("good one")
	u.look()
	if updateSince.Load() != 0 {
		t.Fatal("taken on the first look")
	}
	look(true, "good")
	first := updateSince.Load()
	install("good two")
	look(true, "a newer one")
	if updateSince.Load() != first {
		t.Fatal("the wait began again")
	}
	install("broken")
	look(false, "broken after a good one")
	install("running")
	look(false, "the same as runs")
	install("good")
	look(true, "good again")
	os.Remove(u.path)
	look(false, "gone")
}

// ready runs its seconds at once.
func (u *updater) idle() bool {
	for range idleQuiet + 1 {
		if u.ready() {
			restarting.Store(false)
			serving.Unlock()
			return true
		}
	}
	return false
}

func TestUpdateWaits(t *testing.T) {
	r := newAutoRig(t)
	u, install := testUpdater(t)
	install("good")
	if u.idle() {
		t.Fatal("before it was looked at")
	}
	u.look()
	u.look()
	c := r.c
	old := time.Now().Add(-time.Hour)
	set := func(f func()) { c.mu.Lock(); defer c.mu.Unlock(); f() }
	set(func() { c.lastUse = old })
	want := func(ok bool, what string) {
		t.Helper()
		if got := u.idle(); got != ok {
			t.Fatalf("%s: ready %v, at work %v", what, got, atWork())
		}
	}
	want(true, "idle")

	set(func() { c.state.Status = "working" })
	want(false, "a turn")
	set(func() { c.state.Status = "waiting" })
	want(false, "a question")
	set(func() { c.state.Status = "idle"; c.queued = []string{"u"} })
	want(false, "a message in the queue")
	set(func() { c.queued = nil; c.state.Background = []BgTask{{Task: "b", Start: old.UnixMilli()}} })
	want(false, "background work")
	set(func() { c.state.Background = nil })

	for _, req := range []rpcRequest{{Method: "GET", Path: "/api/chats"}, {Method: "POST", Path: "/api/chats/x/read"}, {Method: "POST", Path: "/api/push"}} {
		noteUser(req)
	}
	want(true, "the app reads")
	noteUser(rpcRequest{Method: "POST", Path: "/api/chats/x/messages"})
	want(false, "the user wrote")
	userAt.Store(old.UnixNano())

	dictMu.Lock()
	d := &dictation{id: "d", lastUse: time.Now()}
	dictations["d"] = d
	dictMu.Unlock()
	want(false, "a dictation")
	d.mu.Lock()
	d.lastUse = old
	d.mu.Unlock()
	want(true, "a dictation left behind")
	dictMu.Lock()
	delete(dictations, "d")
	dictMu.Unlock()

	serving.RLock()
	want(false, "a request under way")
	serving.RUnlock()

	install("good, but newer") // not looked at yet
	want(false, "another file")
	u.look()
	u.look()
	want(true, "and now")

	restarting.Store(true)
	ready := u.ready()
	restarting.Store(false)
	if ready {
		t.Fatal("the script's restart is under way")
	}
}

// A request that never ends holds neither the queue nor, when the time is up, the restart.
func TestUpdateHangs(t *testing.T) {
	newAutoRig(t)
	u, install := testUpdater(t)
	install("good")
	u.look()
	u.look()
	serving.RLock()
	defer serving.RUnlock()
	for range 3 * idleQuiet {
		if u.ready() {
			t.Fatal("ready")
		}
	}
	if holdTasks() == nil {
		t.Fatal("no moment for it")
	}
	quietSince.Store(time.Now().Add(-holdMoment - time.Second).UnixNano())
	if holdTasks() != nil {
		t.Fatal("the queue is held for longer than a moment")
	}
	u.upSince(updateCut)
	if !u.due() {
		t.Fatal("it waits for good")
	}
}

// upSince: the version has waited so long.
func (u *updater) upSince(ago time.Duration) {
	u.since = time.Now().Add(-ago)
	updateSince.Store(u.since.UnixNano())
}

// Dec 25: a new version waited for hours, since some task always worked. Work is no reason to wait past the time.
func TestUpdateDue(t *testing.T) {
	r := newAutoRig(t)
	u, install := testUpdater(t)
	quickCut(t)
	if u.due() {
		t.Fatal("nothing new")
	}
	install("good")
	u.look()
	u.look()
	r.sayTo(r.c, "work", "a")
	r.lineIn(r.c, cutText)
	r.c.mu.Lock()
	r.c.state.Background = []BgTask{{Task: "b", Start: 1}}
	r.c.mu.Unlock()
	if u.due() || u.idle() {
		t.Fatal("at once")
	}
	u.upSince(updateCut - 5*time.Second)
	if u.due() {
		t.Fatal("too early")
	}
	// Newer ones come meanwhile, one of them broken: the time doesn't begin anew.
	for _, s := range []string{"good two", "broken", "good three"} {
		install(s)
		u.look()
		u.look()
	}
	if left := time.Until(time.Unix(0, updateSince.Load()).Add(updateCut)); left > 6*time.Second {
		t.Fatal("the wait began again: ", left)
	}
	u.upSince(updateCut)
	noteUser(rpcRequest{Method: "POST", Path: "/api/chats/x/messages"})
	if !u.due() {
		t.Fatal("not due")
	}

	// Only what would be lost puts it off, and not for long.
	dictMu.Lock()
	dictations["d"] = &dictation{id: "d", lastUse: time.Now()}
	dictMu.Unlock()
	t.Cleanup(func() { dictMu.Lock(); delete(dictations, "d"); dictMu.Unlock() })
	if u.due() {
		t.Fatal("into a dictation")
	}
	u.upSince(updateCut + updateLate)
	if !u.due() {
		t.Fatal("a dictation holds it for good")
	}
	dictMu.Lock()
	delete(dictations, "d")
	dictMu.Unlock()
	u.upSince(updateCut)
	unsaved := func(f *saveTrouble) { r.c.mu.Lock(); r.c.saveFails = f; r.c.mu.Unlock() }
	unsaved(&saveTrouble{since: time.Now()})
	if u.due() {
		t.Fatal("a chat isn't saved")
	}
	u.upSince(updateCut + updateLate)
	if !u.due() {
		t.Fatal("a chat that can't be saved holds it for good")
	}
	unsaved(nil)

	// A file that came in the last minute isn't tried yet: not onto that one.
	u.upSince(updateCut)
	install("good four")
	if u.cutIn() || restarting.Load() {
		t.Fatal("onto a version that wasn't tried")
	}
	u.look()
	u.look()
	if !u.due() || !u.cutIn() {
		t.Fatal("it doesn't cut in")
	}
	defer serving.Unlock()
	if !restarting.Load() || serving.TryRLock() || u.due() {
		t.Fatal("something may still begin")
	}
}

// Dec 31: a version installed in the very minute of cutting in made the server cut in again and again, up to seven times.
func TestUpdateCutsInOnce(t *testing.T) {
	r := newAutoRig(t)
	u, install := testUpdater(t)
	quickCut(t)
	var tried []string
	try := u.try
	u.try = func(p string) error {
		b, _ := os.ReadFile(p)
		tried = append(tried, string(b))
		return try(p)
	}
	install("good")
	u.look()
	u.look()
	r.sayTo(r.c, "work", "a") // busy, so cutting in takes its whole time
	r.c.mu.Lock()
	r.c.state.Background = []BgTask{{Task: "b", Start: 1}}
	r.c.mu.Unlock()
	u.upSince(updateCut)
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	go func() {
		for !restarting.Load() {
			time.Sleep(time.Millisecond)
		}
		install("good two")
	}()
	over := make(chan bool)
	go func() { u.wait(20 * time.Millisecond); close(over) }()
	select {
	case <-over:
	case <-time.After(30 * time.Second):
		t.Fatal("it never cuts in")
	}
	defer serving.Unlock()
	log.SetOutput(os.Stderr)                                                 // others may still write there
	if n := strings.Count(said.String(), "cutting in; it goes on"); n != 2 { // the one refused, and the one after it
		t.Errorf("cut in %d times:\n%s", n, said.String())
	}
	if !slices.Equal(tried, []string{"good", "good two"}) || u.untried() {
		t.Error("tried", tried)
	}
}

// Between two tasks the restart gets its moment; the next one starts after it.
func TestUpdateBetweenTasks(t *testing.T) {
	r := newAutoRig(t)
	r.add("A", "B")
	r.want("A|A,B|true")
	newVersion(t, time.Now())
	if len(atWork()) == 0 {
		t.Fatal("nothing at work")
	}
	r.report("done", "did A")
	r.want("|B|true")
	r.c.autoStep()
	r.want("|B|true")
	if w := atWork(); len(w) > 0 {
		t.Fatal(w)
	}
	updateSince.Store(0) // the new server
	r.c.autoStep()
	r.want("B|B|true")
}

// What the user starts isn't held.
func TestUpdateStart(t *testing.T) {
	r := newAutoRig(t)
	newVersion(t, time.Now().Add(-time.Hour))
	r.add("A")
	r.c.autoStep()
	r.want("|A|true")
	r.call("POST", "starttodo", map[string]any{"id": "A"})
	r.want("A|A|true")
}

// hold is what the app is told of the queue's wait.
func (r *autoRig) hold() *Hold {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.c.auto().Hold
}

// between changes something with no step of the queue halfway through: a step asks once whether tasks are held,
// and one left over from before would start a task on the old answer.
func (r *autoRig) between(f func()) {
	r.c.autoMu.Lock()
	defer r.c.autoMu.Unlock()
	f()
}

// While others run there's no moment to keep: the queue goes on as ever, however long the version has waited (nights
// of Dec 24 and 25, when it stood).
func TestUpdateQueueGoesOn(t *testing.T) {
	needSandbox(t)
	r := newAutoRig(t)
	r.look("L", "M")
	r.add("A")
	r.doing("L", "M", "A")
	newVersion(t, time.Now())
	r.look("N")
	r.reportIn("L", "done", "saw L")
	r.doing("M", "A", "N")
	r.between(func() { updateSince.Store(time.Now().Add(-updateCut).UnixNano()) })
	r.look("O")
	r.reportIn("M", "done", "saw M")
	r.doing("A", "N", "O")
	if h := r.hold(); h != nil {
		t.Fatalf("held: %+v", h)
	}
}

// The moment between two tasks is a moment, also when the user goes on in the app all the while.
func TestUpdateMomentEnds(t *testing.T) {
	r := newAutoRig(t)
	newVersion(t, time.Now())
	r.add("A")
	userAt.Store(time.Now().UnixNano())
	r.c.autoStep()
	r.want("|A|true")
	if h := r.hold(); h == nil || len(h.For) != 0 {
		t.Fatalf("the app isn't told: %+v", h)
	}
	quietSince.Store(time.Now().Add(-holdMoment - time.Second).UnixNano())
	r.c.autoStep()
	r.want("A|A|true")
	if h := r.hold(); h != nil {
		t.Fatalf("still held: %+v", h)
	}
}

// A task waiting out a limit, or for its turn to merge, goes on after a restart: no need to wait for it.
func TestUpdateWaitingTask(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	room := r.at()
	room.mu.Lock()
	room.queued, room.state.Status, room.lastUse = nil, "idle", time.Now().Add(-time.Hour)
	room.mu.Unlock()
	if w := atWork(); len(w) != 1 || w[0].soon { // about to be told to go on
		t.Fatal(w)
	}
	r.c.mu.Lock()
	r.c.setJob("A", func(j *Job) { j.Until = time.Now().Add(time.Hour).UnixMilli() })
	r.c.mu.Unlock()
	userAt.Store(0)
	if w := atWork(); len(w) != 0 {
		t.Fatal(w)
	}
}

func TestTryNew(t *testing.T) {
	newAutoRig(t)
	os.MkdirAll(chatsDir(), 0o755)
	for _, c := range allChats() {
		c.mu.Lock()
		c.writeLocked()
		c.mu.Unlock()
	}
	for script, ok := range map[string]bool{
		"echo 'trial ok: 1 chats'":                                       true,
		`[ -f "$TOWER_STATE"/chats/*.json ] && echo "trial ok: 1 chats"`: true,
		"echo 'trial ok: 0 chats'":                                       false, // lost one
		"echo 'hegemon: chat with Claude Code'":                          false, // an older version
		"echo 'panic: oh' >&2; exit 2":                                   false,
	} {
		path := filepath.Join(t.TempDir(), "hegemon")
		os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755)
		if err := tryNew(path); (err == nil) != ok {
			t.Errorf("%s: %v", script, err)
		}
	}
	cut := filepath.Join(t.TempDir(), "hegemon")
	self, _ := os.Executable()
	data, _ := os.ReadFile(self)
	os.WriteFile(cut, data[:len(data)/2], 0o755)
	if err := tryNew(cut); err == nil {
		t.Error("half a program works")
	}
}

func TestRevive(t *testing.T) {
	const gone = 1 << 30 // no such process
	again := 0
	register := func() error { again++; return nil }
	pid := 0
	revive(gone, 600*time.Millisecond, func() int { pid++; return pid / 2 }, register)
	if again != 0 {
		t.Fatal("registered again, though it came")
	}
	revive(gone, 600*time.Millisecond, func() int { return 0 }, register)
	if again != 1 {
		t.Fatal("not registered again")
	}
}
