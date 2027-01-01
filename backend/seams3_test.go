package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// The third part of the seams (hgm-b4g82g): what only reading the code had made doubtful.

// A task's error came while the clock was a year ahead: it doesn't wait for that year once the clock is right.
func TestSeam3WaitClockBack(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.doing("A")
	r.c.mu.Lock()
	for i := range r.c.meta.Auto.Jobs {
		j := &r.c.meta.Auto.Jobs[i]
		j.Err, j.Tries, j.Until, j.From = "boom", 1, time.Now().AddDate(1, 0, 0).Add(autoRetry).UnixMilli(), time.Now().AddDate(1, 0, 0).UnixMilli()
	}
	r.c.clockRight(time.Now())
	defer r.c.mu.Unlock()
	if j, _ := r.c.auto().lead("A"); j.Until > time.Now().Add(time.Hour).UnixMilli() {
		t.Error("it waits for", time.UnixMilli(j.Until))
	}
}

// Only what was noted by a clock ahead of this one: a real limit's end days away stays.
func TestSeam3WaitStays(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.doing("A")
	until := time.Now().Add(6 * 24 * time.Hour).UnixMilli()
	r.c.mu.Lock()
	r.c.setJob("A", func(j *Job) { j.Err, j.Until = "limit", until })
	r.c.clockRight(time.Now())
	defer r.c.mu.Unlock()
	if j, _ := r.c.auto().lead("A"); j.Until != until || j.From == 0 {
		t.Errorf("%+v", j)
	}
}

// The same for a chat that waits for its limit.
func TestSeam3ChatClockBack(t *testing.T) {
	r := newAutoRig(t)
	ahead := time.Now().AddDate(1, 0, 0)
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	r.c.items = append(r.c.items, &Item{ID: "t1", Kind: "turn", TS: ahead, Error: "limit", Limit: true, GoesOn: ahead.Add(limitLook).Unix()})
	r.c.clockRight(time.Now())
	if at := time.Unix(r.c.items[len(r.c.items)-1].GoesOn, 0); time.Until(at) > time.Hour || time.Until(at) < 0 {
		t.Error("it goes on", at)
	}
}

// The clock leaps a year ahead: nothing is thrown away for its age till a day has gone by so; put right, all is as before.
func TestSeam3ClockAhead(t *testing.T) {
	emptyState(t)
	now := time.Now()
	if !clockSure(now) || !clockSure(now.Add(time.Hour)) || !clockSure(now.Add(20*time.Hour)) {
		t.Fatal("a usual day")
	}
	year := now.AddDate(1, 0, 0)
	if clockSure(year) || clockSure(year.Add(3*time.Hour)) {
		t.Error("a year in a moment, and it's believed")
	}
	if !clockSure(now.Add(24 * time.Hour)) {
		t.Error("put right, and still in doubt")
	}
	// The computer was really off for a month.
	month := now.AddDate(0, 1, 0)
	if clockSure(month) || !clockSure(month.Add(25*time.Hour)) || !clockSure(month.Add(26*time.Hour)) {
		t.Error("a month off")
	}
}

// A copy of the chats made while the clock was ahead isn't "the newest" for all that year.
func TestSeam3BackupAhead(t *testing.T) {
	emptyState(t)
	now := time.Now()
	for _, at := range []time.Time{now.AddDate(1, 0, 0), now.AddDate(0, 0, -1), now} {
		dir := filepath.Join(backupsDir(), at.Format("2006-01-02"))
		os.MkdirAll(dir, 0o700)
		os.WriteFile(filepath.Join(dir, backupList), mustJSON(backup{At: at}), 0o600)
	}
	var names []string
	for _, b := range backups() {
		names = append(names, b.name)
	}
	if len(names) != 3 || names[0] != now.Format("2006-01-02") {
		t.Error(names)
	}
}

// Asked to undo a task while another one was merging, then the project was deleted: restored, it doesn't take changes out by itself.
func TestSeam3UndoAfterRestore(t *testing.T) {
	r := undoRig(t)
	main := r.c.projectDir()
	r.put("a.txt", "a\n")
	r.commit()
	r.put("a.txt", "b\n")
	r.task(r.own(r.commit()))
	r.c.mu.Lock()
	r.c.doneTodos[0].Undoing = &Undoing{At: 1}
	r.c.todosChanged()
	r.c.mu.Unlock()
	id := r.c.meta.ID
	if status, resp := deleteChat(id, true); status != 200 {
		t.Fatal(resp)
	}
	c := restored(t, id)
	c.stepUndos()
	if read(filepath.Join(main, "a.txt")) != "b\n" {
		t.Error("its changes were taken out after the project came back")
	}
	if c.doneTodos[0].Undoing != nil {
		t.Error("it still waits")
	}
}

// The branch a task began from in an inner repository is renamed or deleted while it works: its commits are still told of.
func TestSeam3InnerBaseGone(t *testing.T) {
	for _, how := range []string{"renamed", "gone"} {
		t.Run(how, func(t *testing.T) {
			r, main := twoRig(t)
			back := repoAt(main, "backend")
			makeRepo(t, back)
			noteRepos(main)
			r.add("A")
			r.doing("A")
			key := r.todo("A").Key
			at := repoAt(copyDir(main, 1), "backend")
			named(t, at)
			commit(t, at, "b.txt", "b\n", "B")
			if how == "renamed" {
				gitRun(t, back, "branch", "-m", "main", "trunk")
			} else {
				gitRun(t, back, "switch", "-q", "--detach")
				gitRun(t, back, "branch", "-D", "main")
			}
			if _, err := r.say("A", "done", "Done"); err == nil && how == "renamed" {
				t.Error("the report says nothing of the branch, and passes")
			}
			if how == "renamed" {
				r.mustSay("A", "done", "Done: in backend, the branch "+key, "Noted")
			}
			r.idle("A")
			r.c.gitOver()
			run := r.doneTodo("A").Runs[0]
			i := slices.IndexFunc(run.Repos, func(p RepoMark) bool { return p.Path == "repos/backend" })
			if i < 0 || len(run.Repos[i].Unfinished) != 1 || len(run.Repos[i].Unfinished[0].Commits) != 1 {
				t.Errorf("%+v", run.Repos)
			}
			if !hasBranch(back, key) {
				t.Error("the branch is gone")
			}
		})
	}
}

// `lunokod devices revoke` in a terminal: another process takes the device off, and its lock screen and widget are cleared all the same.
func TestSeam3RevokedInTerminal(t *testing.T) {
	r := newLockRig(t)
	r.work(true)
	r.step(0)
	noteLive(r.key, mustJSON(map[string]any{"id": "i1", "to": "cdcd"}))
	r.step(10*time.Second, "live cd")
	was := loadDevices()
	takenOff.Clear()                         // other tests' devices have the same IDs
	if err := saveDevices(nil); err != nil { // as that process does
		t.Fatal(err)
	}
	clearRevoked(was, loadDevices())
	if kinds, _ := r.taken(); !slices.Equal(kinds, []string{"end cd", "quiet aa"}) {
		t.Fatal(kinds)
	}
	// Taken off by the app, it has been cleared already; one that left by itself knows.
	saveDevices(was)
	if _, err := takeOff(was[0].ID, false); err != nil {
		t.Fatal(err)
	}
	clearRevoked(was, loadDevices())
	if kinds, _ := r.taken(); len(kinds) > 0 {
		t.Fatal(kinds)
	}
}
