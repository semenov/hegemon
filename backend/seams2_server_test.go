package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A landing cut off in one project, and a merge into a repository of the same name inside another.
func TestSeam2SrvCutOfNamesake(t *testing.T) {
	os.RemoveAll(copiesRoot()) // of other tests
	main := aroundRig(t)
	other := filepath.Join(conf().ProjectsDir, "backend")
	makeRepo(t, other)
	gitRun(t, other, "branch", "-m", "main", "trunk")
	o := workIn(t, other, 1, "hgm-bbbbbb")
	commit(t, o.Dir, "a.txt", "one\ntask\n", "task")
	write(t, filepath.Join(other, "a.txt"), "zero\none\n")
	l := landing{From: gitHead(other), Head: gitHead(o.Dir)}
	over, err := o.joinOver(&l)
	if err != nil || len(over) != 1 {
		t.Fatal(over, err)
	}
	l.Was = wasDir(other)
	if err := noteCut(o, l, over); err != nil {
		t.Fatal(err)
	}
	if err := over[0].aside(other, l.Was); err != nil { // the server ends here
		t.Fatal(err)
	}
	w := openAll(t, main, 1, "hgm-aaaaaa")
	commit(t, w.Inner[0].Dir, "b.txt", "b\n", "B")
	if got, err := land(w.Inner[0]); err != nil || len(got.Left) > 0 {
		t.Errorf("another project's cut landing is in the way: %v %v", got.Left, err)
	}
	if _, err := land(o); err != nil {
		t.Error(err)
	}
	if s := read(filepath.Join(other, "a.txt")); s != "zero\none\ntask\n" {
		t.Errorf("the user's change is gone from the other project: %q", s)
	}
}

// A landing cut off in a repository inside a project is taken up at the start, and goes along when the project is renamed.
func TestSeam2SrvCutInside(t *testing.T) {
	for _, how := range []string{"start", "renamed"} {
		os.RemoveAll(copiesRoot())
		main := aroundRig(t)
		w := openAll(t, main, 1, "hgm-aaaaaa")
		b := w.Inner[0]
		commit(t, b.Dir, "a.txt", "one\ntask\n", "task")
		write(t, filepath.Join(b.Main, "a.txt"), "zero\none\n")
		l := landing{From: gitHead(b.Main), Head: gitHead(b.Dir)}
		over, err := b.joinOver(&l)
		if err != nil {
			t.Fatal(err)
		}
		l.Was = wasDir(b.Main)
		if err := noteCut(b, l, over); err != nil {
			t.Fatal(err)
		}
		if err := over[0].aside(b.Main, l.Was); err != nil {
			t.Fatal(err)
		}
		if how == "start" {
			pickUpAll()
		} else {
			to := filepath.Join(filepath.Dir(main), "moved")
			if err := moveFolder(main, to); err != nil {
				t.Fatal(err)
			}
			main = to
			if _, err := land(openAll(t, main, 1, "hgm-aaaaaa").Inner[0]); err != nil {
				t.Fatal(err)
			}
		}
		if s := read(filepath.Join(repoAt(main, "backend"), "a.txt")); s != map[string]string{"start": "zero\none\n", "renamed": "zero\none\ntask\n"}[how] {
			t.Errorf("%s: %q", how, s)
		}
	}
}

// The project is deleted, or renamed, just as a task of it lands, or as a task's changes are taken out.
func TestSeam2SrvGoesWhileLanding(t *testing.T) {
	for _, how := range []string{"land", "undo", "rename"} {
		topicRig(t)
		os.RemoveAll(copiesRoot())
		one := filepath.Join(conf().ProjectsDir, "one")
		os.RemoveAll(one)
		makeRepo(t, one)
		id := "land-del-" + how
		c := addChat(id, "one")
		c.mu.Lock()
		c.put(&Item{ID: "u1", Kind: "user", Text: "hi"})
		c.mu.Unlock()
		w := workIn(t, one, 1, "hgm-aaaaaa")
		commit(t, w.Dir, "a.txt", "one\ntask\n", "task\n\nTask: hgm-aaaaaa")
		run := TaskRun{Started: 1, Repos: []RepoMark{{Path: ".", Copy: 1, Branch: "main", Head: gitHead(one)}}}
		if how == "undo" {
			l, err := land(w)
			if err != nil {
				t.Fatal(err)
			}
			run.Ended, run.How, run.Repos[0].Commits = 2, "done", l.Commits
			c.mu.Lock()
			c.doneTodos = []Todo{{ID: "A", Key: "hgm-aaaaaa", Text: "x", Created: 1, Done: 2, Runs: []TaskRun{run}}}
			c.saveTasks()
			c.mu.Unlock()
		} else {
			c.mu.Lock()
			c.todos = []Todo{{ID: "A", Key: "hgm-aaaaaa", Text: "x", Created: 1, Running: true, Runs: []TaskRun{run}}}
			c.setAuto(func(a *Auto) { a.Jobs = []Job{{Task: "A", Copy: 1, Base: "main", Merge: mergeNow}} })
			c.saveTasks()
			c.mu.Unlock()
		}
		write(t, filepath.Join(one, "a.txt"), "zero\n"+read(filepath.Join(one, "a.txt"))) // not committed
		began := filepath.Join(t.TempDir(), "began")
		hook := filepath.Join(one, ".git", "hooks", "post-merge")
		write(t, hook, "#!/bin/sh\ntouch '"+began+"'\nsleep 2\n")
		os.Chmod(hook, 0o755)
		over := make(chan struct{})
		go func() {
			defer close(over)
			if how == "undo" {
				undoTodo(id, mustJSON(map[string]any{"id": "A"}))
			} else {
				c.landTask("A", false)
			}
		}()
		waitFor(t, "the merge", func() bool { return there(began) })
		if how == "rename" {
			c.mu.Lock()
			c.setAuto(func(a *Auto) { a.Jobs = nil }) // stopped by the user this moment
			c.mu.Unlock()
			if status, resp := renameChat(id, mustJSON(map[string]any{"name": "moved"})); status != 200 {
				t.Error(resp)
			}
			<-over
			if there(one) || read(filepath.Join(conf().ProjectsDir, "moved", "a.txt")) != "zero\none\ntask\n" {
				t.Errorf("rename: a folder of the old name: %v; the file is %q", there(one), read(filepath.Join(conf().ProjectsDir, "moved", "a.txt")))
			}
			continue
		}
		status, resp := deleteChat(id, true)
		<-over
		if status != 200 {
			t.Fatal(status, resp)
		}
		s, err := readChat(filepath.Join(deletedDir(), id+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if there(one) {
			t.Errorf("%s: the deleted project's folder is there again: %q", how, read(filepath.Join(one, "a.txt")))
		}
		r := restored(t, id)
		t.Cleanup(func() {
			for i, m := range s.Meta.Deleted.Moved {
				if m.inTrash() {
					takeFromTrash(m.To, filepath.Join(t.TempDir(), "gone", string(rune('a'+i))))
				}
			}
		})
		want := map[string]string{"land": "zero\none\ntask\n", "undo": "zero\none\n"}[how]
		if r.projectDir() != one || read(filepath.Join(r.projectDir(), "a.txt")) != want {
			t.Errorf("%s: back in %s with %q", how, r.projectDir(), read(filepath.Join(r.projectDir(), "a.txt")))
		}
		x := *r.anyTask("A")
		if how == "land" && !x.hasLanded() {
			t.Error("the task doesn't know that it's merged")
		}
		if how == "undo" && !x.undone() {
			t.Error("the task doesn't know that its changes are out")
		}
		dropChat(id, false) // the next one is called so too
	}
}

// The computer's clock was far ahead for a while, or it's in another time zone now.
func TestSeam2SrvClockBack(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "auto", map[string]any{"paused": true})
	now := time.Now()
	s := Schedule{Project: "one", Title: "x", Text: "every hour", Created: 1}
	for h := range 24 {
		s.At = append(s.At, time.Date(2026, 1, 1, h, 0, 0, 0, time.UTC).Format("15:04"))
	}
	s.Next = s.after(now.AddDate(2, 0, 0))
	s, err := addSchedule(s)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dropSchedule(s.ID) })
	runs := func() (n int) {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		for _, x := range r.c.todos {
			n += btoi(x.By == bySchedule)
		}
		return n
	}
	stepSchedules(now)
	stepSchedules(now.Add(61 * time.Minute))
	if runs() != 1 {
		t.Errorf("begun %d times in the hour after the clock was put right", runs())
	}
	// Put back by a minute right after a run: not the same one again.
	s, _ = scheduleByID(s.ID)
	if len(s.Runs) == 0 {
		return
	}
	due := time.UnixMilli(s.Runs[0].Due)
	stepSchedules(due.Add(-time.Second))
	if x, _ := scheduleByID(s.ID); x.Next <= s.Runs[0].Due {
		t.Error("the same time comes again")
	}
	stepSchedules(due.Add(time.Second))
	if x, _ := scheduleByID(s.ID); len(x.Runs) != 1 {
		t.Errorf("%+v", x.Runs)
	}
}

// The computer has flown to another time zone since the server started: nine in the morning is nine there.
func TestSeam2SrvZone(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "auto", map[string]any{"paused": true})
	t.Setenv("TZ", "") // put back after the test
	os.Unsetenv("TZ")
	file, is := zoneFile, zoneIs
	t.Cleanup(func() { zoneFile, zoneIs = file, is; zoneNow.Store(nil) })
	zoneFile, zoneIs = filepath.Join(t.TempDir(), "localtime"), nil
	in := func(zone string) *time.Location {
		data, err := os.ReadFile("/usr/share/zoneinfo/" + zone)
		if err != nil {
			t.Skip(err)
		}
		write(t, zoneFile, string(data))
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Skip(err)
		}
		return loc
	}
	belgrade := in("Europe/Belgrade")
	zoneNow.Store(belgrade)
	noon := time.Date(2027, 1, 11, 12, 0, 0, 0, belgrade)
	s := Schedule{Project: "one", Title: "x", Text: "every morning", At: []string{"09:00"}, Created: 1}
	s.Next = s.after(noon)
	s, err := addSchedule(s)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dropSchedule(s.ID) })
	stepSchedules(noon)
	next := func() time.Time { x, _ := scheduleByID(s.ID); return time.UnixMilli(x.Next) }
	if !next().Equal(time.Date(2027, 1, 12, 9, 0, 0, 0, belgrade)) {
		t.Fatal(next())
	}
	tokyo := in("Asia/Tokyo")
	stepSchedules(noon.Add(time.Hour))
	if want := time.Date(2027, 1, 12, 9, 0, 0, 0, tokyo); !next().Equal(want) {
		t.Errorf("next at %s, not %s", next().In(tokyo), want)
	}
}

// A project around repositories, deleted with unfinished work in one of them, comes back: as it was, or beside a new one of that name.
func TestSeam2SrvAroundBack(t *testing.T) {
	for _, how := range []string{"same", "beside"} {
		topicRig(t)
		os.RemoveAll(copiesRoot())
		one := filepath.Join(conf().ProjectsDir, "one")
		os.RemoveAll(one)
		makeRepo(t, one)
		makeRepo(t, repoAt(one, "backend"))
		noteRepos(one)
		id := "around-" + how
		c := addChat(id, "one")
		c.mu.Lock()
		c.put(&Item{ID: "u1", Kind: "user", Text: "hi"})
		c.mu.Unlock()
		w := openAll(t, one, 1, "hgm-aaaaaa")
		commit(t, w.Inner[0].Dir, "b.txt", "b\n", "B")
		write(t, filepath.Join(w.Inner[0].Dir, "half.txt"), "half\n")
		if status, resp := deleteChat(id, true); status != 200 {
			t.Fatal(resp)
		}
		s, _ := readChat(filepath.Join(deletedDir(), id+".json"))
		if how == "beside" {
			makeRepo(t, one)
			makeRepo(t, repoAt(one, "backend"))
			noteRepos(one)
			if _, err := openProject("one"); err != nil {
				t.Fatal(err)
			}
			openAll(t, one, 1, "hgm-bbbbbb")
		}
		back := restored(t, id).projectDir()
		if (back == one) != (how == "same") {
			t.Fatal(how, back)
		}
		o := openAll(t, back, pickCopy(back, "hgm-aaaaaa", 1, nil), "hgm-aaaaaa")
		if len(o.Inner) != 1 || read(filepath.Join(o.Inner[0].Dir, "half.txt")) != "half\n" || len(o.Inner[0].kept()) != 1 {
			t.Errorf("%s: the work in the repository isn't back: %+v", how, o.Inner)
		}
		if how == "beside" && !sameRepo(repoAt(one, "backend"), repoAt(copyDir(one, 1), "backend")) {
			t.Error("the new project's copy was taken over")
		}
		for _, m := range s.Meta.Deleted.Moved {
			if m.inTrash() {
				takeFromTrash(m.To, filepath.Join(t.TempDir(), "gone", "x"))
			}
		}
		for _, x := range allChats() {
			dropChat(x.meta.ID, false)
		}
	}
}
