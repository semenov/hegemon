package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// crash: the server dies now; only what's on the disk is left.
func (r *autoRig) crash() {
	r.t.Helper()
	id := r.c.meta.ID
	for _, c := range append(allChats(), openRooms()...) {
		c.mu.Lock()
		c.down = true
		if c.saveTimer != nil {
			c.saveTimer.Stop()
		}
		if c.proc != nil {
			c.proc.stop()
		}
		c.mu.Unlock()
	}
	fromDisk()
	loadAgain()
	if r.c = getChat(id); r.c == nil {
		r.t.Fatal("not saved")
	}
}

func (r *autoRig) saveAll() {
	os.MkdirAll(chatsDir(), 0o755)
	for _, c := range append(allChats(), openRooms()...) {
		c.mu.Lock()
		c.meta.Started = true
		c.writeLocked()
		c.mu.Unlock()
	}
}

func crashAfter(t *testing.T, how string) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	waitFor(t, "sent", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.job("A").Sent })
	time.Sleep(1200 * time.Millisecond)
	r.saveAll()
	r.report(how, map[string]string{"done": "THE REPORT", "blocked": goodBrief}[how])
	waitFor(t, "over", func() bool {
		r.c.autoStep()
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		x := r.c.anyTask("A")
		return x.Done > 0 || x.Skipped != ""
	})
	r.crash()
	r.c.mu.Lock()
	x := *r.c.anyTask("A")
	t.Logf("from disk: done %v skipped %q jobs %+v news %+v", x.Done > 0, x.Skipped, r.c.auto().Jobs, r.c.meta.News)
	r.c.mu.Unlock()
	r.c.autoStep()
	time.Sleep(200 * time.Millisecond)
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	x = *r.c.anyTask("A")
	t.Logf("later: done %v skipped %q running %v jobs %+v news %+v telling %+v unsorted %+v", x.Done > 0, x.Skipped, x.Running, r.c.auto().Jobs, r.c.meta.News, r.c.meta.Telling, r.c.meta.Unsorted)
	heard := len(r.c.meta.Unsorted) > 0
	for _, n := range append(append([]TaskNews{}, r.c.meta.News...), r.c.meta.Telling...) {
		heard = heard || n.What == newsDone || n.What == newsAsks
	}
	if !heard {
		t.Error("the project's chat never hears of the report")
	}
	if how == "blocked" && x.Skipped == "" {
		t.Error("the question is gone")
	}
}

func TestSeamCrashAfterDone(t *testing.T) { crashAfter(t, "done") }

// A sign-in lost at the last sentence, after the report.
func TestSeamDoneThenSignedOut(t *testing.T) {
	for _, why := range []string{"Invalid API key · Please run /login"} {
		r := newAutoRig(t)
		claudeNoLogin.Store(false)
		t.Cleanup(func() { claudeNoLogin.Store(false) })
		r.add("A")
		r.want("A|A|true")
		c := r.at()
		readsAll(c)
		if _, err := handleLocal(localRequest{Cmd: "task", Chat: c.meta.ID, To: "done", Text: "THE REPORT"}); err != nil {
			t.Fatal(err)
		}
		r.lineIn(c, `{"type":"result","subtype":"error","is_error":true,"result":"`+why+`"}`)
		waitFor(t, "over", func() bool {
			r.c.mu.Lock()
			defer r.c.mu.Unlock()
			x := r.c.anyTask("A")
			return x.Done > 0 || x.Skipped != ""
		})
		r.c.mu.Lock()
		x := *r.c.anyTask("A")
		r.c.mu.Unlock()
		if x.Done == 0 || x.Result != "THE REPORT" {
			t.Errorf("%q: done %v failed %v skipped %q result %q", why, x.Done > 0, x.Failed, x.Skipped, x.Result)
		}
	}
}

// What came due and wasn't told yet, in a chat deleted and restored beside a new one.
func TestSeamDueBesideNew(t *testing.T) {
	topicRig(t)
	c := toDelete(t, "due-3")
	c.mu.Lock()
	c.meta.Later[0].At = time.Now().UnixMilli() - 1
	c.stepLedger()
	if len(c.meta.News) != 1 {
		t.Fatalf("%+v", c.meta.News)
	}
	c.mu.Unlock()
	deleteChat("due-3", true)
	s, err := readChat(filepath.Join(deletedDir(), "due-3.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := takeFromTrash(s.Meta.Deleted.folder(s.Meta.Deleted.Dir).To, filepath.Join(cfg.ProjectsDir, "renamed")); err != nil {
		t.Fatal(err)
	}
	fresh, err := openProject("renamed")
	if err != nil {
		t.Fatal(err)
	}
	restored(t, "due-3")
	fresh.mu.Lock()
	defer fresh.mu.Unlock()
	fresh.stepLedger()
	t.Logf("%+v", fresh.meta.Later)
	if len(fresh.meta.News) == 0 && len(fresh.meta.Telling) == 0 {
		t.Error("the promise that came due is never told")
	}
}

// A report sorted by the command, and the server restarts before the turn is over.
func TestSeamSortedRestart(t *testing.T) {
	r := newNewsRig(t)
	r.held("Z")
	r.done("A is built", "A")
	r.lineIn(r.c, `{"type":"assistant","message":{"id":"m","content":[{"type":"tool_use","id":"t","name":"Bash","input":{"command":"ls"}}]}}`)
	r.must(localRequest{To: "sorted", Key: r.key("A"), Text: "told"})
	r.c.mu.Lock()
	var s savedChat
	json.Unmarshal(savedJSON(r.c.meta), &s.Meta)
	for _, it := range r.c.items {
		s.Items = append(s.Items, &Item{})
		json.Unmarshal(mustJSON(it), s.Items[len(s.Items)-1])
	}
	t.Logf("telling %+v unsorted %+v", s.Meta.Telling, s.Meta.Unsorted)
	r.c.mu.Unlock()
	n := newChat(s.Meta)
	n.restore(s.Items)
	if len(n.meta.Unsorted) != 0 {
		t.Errorf("sorted already, and open again: %+v", n.meta.Unsorted)
	}
}

// A one-off time that passed while the project was archived.
func TestSeamOnceArchived(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "auto", map[string]any{"paused": true})
	due := time.Now().Add(-90 * 24 * time.Hour)
	s, err := addSchedule(Schedule{Project: "one", Title: "x", Text: "send the letter", Once: due.UnixMilli(), Next: due.UnixMilli(), Created: 1})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dropSchedule(s.ID) })
	r.c.mu.Lock()
	r.c.meta.Archived = true
	r.c.mu.Unlock()
	stepSchedules(due.Add(time.Minute))
	r.c.mu.Lock()
	r.c.meta.Archived = false
	r.c.mu.Unlock()
	stepSchedules(time.Now())
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, x := range r.c.todos {
		if x.By == bySchedule {
			t.Errorf("a time of three months ago has begun %q (auto %v)", x.Text, x.Auto)
		}
	}
}

// The task that another continues is deleted.
func TestSeamDeleteContinued(t *testing.T) {
	r := newAutoRig(t)
	r.call("POST", "auto", map[string]any{"paused": true})
	r.add("U", "T", "F")
	r.call("PATCH", "todos", map[string]any{"id": "F", "follows": true})
	on := func() string {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		if x := r.c.continues("F"); x != nil {
			return x.ID
		}
		return ""
	}
	if on() != "T" {
		t.Fatal(on())
	}
	r.call("DELETE", "todos?todo=T", nil)
	r.c.mu.Lock()
	gone := r.c.todoAt("T") < 0
	r.c.mu.Unlock()
	if !gone {
		t.Fatal("not deleted")
	}
	if on() != "" {
		t.Errorf("F now continues %s, which it has nothing to do with", on())
	}
}
