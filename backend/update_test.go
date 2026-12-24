package main

import (
	"errors"
	"os"
	"path/filepath"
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

// A request that never ends must not hold the queue for good.
func TestUpdateHangs(t *testing.T) {
	newAutoRig(t)
	u, install := testUpdater(t)
	install("good")
	u.look()
	u.look()
	serving.RLock()
	defer serving.RUnlock()
	for range idleHangs + 1 {
		if u.ready() {
			t.Fatal("ready")
		}
	}
	if updateSince.Load() != 0 || holdTasks() != nil {
		t.Fatal("still waiting")
	}
	u.look()
	u.look()
	if updateSince.Load() != 0 {
		t.Fatal("tried again at once")
	}
	u.failed = time.Now().Add(-2 * updateRetry)
	u.look()
	if updateSince.Load() == 0 {
		t.Fatal("not tried again")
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

// before: the tasks were added before the new version came.
func (r *autoRig) before(ids ...string) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, id := range ids {
		r.c.todos[r.c.todoAt(id)].Created = time.Now().Add(-24 * time.Hour).UnixMilli()
	}
}

// With tasks beside each other one is nearly always running: after a while no more are started, for a while.
func TestUpdateDrain(t *testing.T) {
	needSandbox(t)
	r := newAutoRig(t)
	r.look("L", "M")
	r.add("A")
	r.doing("L", "M", "A")
	newVersion(t, time.Now())
	r.look("N")
	r.before("N")
	r.reportIn("L", "done", "saw L")
	r.doing("M", "A", "N") // others still run: it goes on as ever
	since := func(ago time.Duration) {
		r.between(func() { updateSince.Store(time.Now().Add(-ago).UnixNano()) })
		r.c.autoStep()
	}
	since(updateDrain + time.Minute)
	r.look("O")
	r.before("O")
	r.reportIn("M", "done", "saw M")
	r.doing("A", "N")
	r.c.autoStep()
	r.doing("A", "N")
	h := r.hold()
	if h == nil || len(h.For) != 2 {
		t.Fatalf("the app isn't told: %+v", h)
	}
	if left := time.Until(time.UnixMilli(h.Until)); left < 8*time.Minute || left > drainHold {
		t.Fatal("held for another", left)
	}
	// Not for longer than that.
	since(updateDrain + drainHold + time.Second)
	r.doing("A", "N", "O")
	if h := r.hold(); h != nil {
		t.Fatalf("still held: %+v", h)
	}
	// An hour on, once more.
	r.look("P")
	r.before("P")
	since(updateDrain + drainEvery + time.Minute)
	r.reportIn("O", "done", "saw O")
	r.c.autoStep()
	r.doing("A", "N")
	// A chat's own turn may take any time, and more come: tasks don't wait for those.
	r.c.mu.Lock()
	r.c.state.Status = "working"
	r.c.mu.Unlock()
	r.c.autoStep()
	r.doing("A", "N", "P")
}

// Dec 24: a task ran in the background for hours, waiting for one that was held.
func TestUpdateNoCircle(t *testing.T) {
	needSandbox(t)
	r := newAutoRig(t)
	r.look("L")
	r.doing("L")
	newVersion(t, time.Now().Add(-updateDrain-time.Minute))
	r.look("new") // what L may have asked for
	r.doing("L", "new")
	r.reportIn("new", "done", "did it")
	r.doing("L")

	updateSince.Store(0)
	r.c.mu.Lock()
	r.c.setAuto(func(a *Auto) { a.Paused = true })
	r.c.mu.Unlock()
	r.look("old")
	r.before("old")
	room := r.room("L")
	background := func(ago time.Duration) {
		room.mu.Lock()
		room.state.Status, room.queued = "idle", nil
		room.state.Background = []BgTask{{Task: "b", Start: time.Now().Add(-ago).UnixMilli()}}
		room.mu.Unlock()
	}
	r.between(func() {
		background(time.Minute)
		updateSince.Store(time.Now().Add(-updateDrain - time.Minute).UnixNano())
		r.c.mu.Lock()
		r.c.setAuto(func(a *Auto) { a.Paused = false })
		r.c.mu.Unlock()
	})
	r.c.autoStep()
	if r.hold() == nil {
		t.Fatal("not held")
	}
	background(drainHold + time.Minute)
	r.c.autoStep()
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if r.c.auto().at("old") < 0 {
		t.Fatal("the task it may be waiting for is held")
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
	if w := atWork(); len(w) != 1 || w[0].kind != workTask { // about to be told to go on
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
