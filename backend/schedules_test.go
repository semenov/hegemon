package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func clockAt(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestScheduleTimes(t *testing.T) {
	now := clockAt("2026-12-31 12:00") // a Thursday
	for _, x := range []struct{ at, on, next string }{
		{"09:00", "", "2027-01-01 09:00"},
		{"9:00,18:30", "", "2026-12-31 18:30"},
		{"12:00", "", "2027-01-01 12:00"}, // this very minute isn't later
		{"09:00", "mon", "2027-01-04 09:00"},
		{"09:00", "monday,thursday", "2027-01-04 09:00"},
		{"13:00", "weekdays", "2026-12-31 13:00"},
		{"13:00", "weekend", "2027-01-02 13:00"},
		{"08:00", "1,15", "2027-01-01 08:00"},
		{"08:00", "31", "2027-01-31 08:00"},
		{"2027-01-01 03:00", "", "2027-01-01 03:00"},
	} {
		a := scheduleAsk{At: x.at, HasAt: true, On: x.on, HasOn: x.on != ""}
		times, days, dates, once, err := a.timeOf(nil)
		var s Schedule
		if err == nil {
			err = s.setTime(times, days, dates, once, now)
		}
		if got := time.UnixMilli(s.Next).Format("2006-01-02 15:04"); err != nil || got != x.next {
			t.Errorf("%s %s: %s %v, want %s", x.at, x.on, got, err, x.next)
		}
	}
	s := Schedule{At: []string{"08:00"}, Dates: []int{31}} // a month without one: its last day
	if got := time.UnixMilli(s.after(clockAt("2027-02-01 00:00"))); !got.Equal(clockAt("2027-02-28 08:00")) {
		t.Error(got)
	}
	for _, a := range []scheduleAsk{{}, {At: "25:00", HasAt: true}, {At: "soon", HasAt: true}, {At: "9:00", HasAt: true, On: "mon,3", HasOn: true},
		{At: "9:00", HasAt: true, On: "32", HasOn: true}, {At: "9:00", HasAt: true, On: "someday", HasOn: true}, {At: "2026-12-31 11:00", HasAt: true},
		{At: "2027-12-31 11:00", HasAt: true, On: "mon", HasOn: true}} {
		times, days, dates, once, err := a.timeOf(nil)
		if err == nil {
			err = new(Schedule).setTime(times, days, dates, once, now)
		}
		if err == nil {
			t.Errorf("%+v was taken", a)
		}
	}
}

func (r *planningRig) schedule(chat *Chat, do, key, text string, a scheduleAsk) (string, error) {
	a.Do = do
	a.HasAt, a.HasOn, a.NewTxt = a.At != "", a.On != "", do == "edit" && text != ""
	out, err := handleLocal(localRequest{Cmd: "task", To: "schedule", Chat: chat.meta.ID, Key: key, Title: "Check the backup", Text: text, Schedule: &a})
	r.t.Log(do, out, err)
	return out, err
}

func TestScheduleRuns(t *testing.T) {
	r := newPlanningRig(t)
	c := r.site
	c.mu.Lock()
	c.put(&Item{ID: c.newID("u"), Kind: "user", Text: "every morning", State: "sent"})
	c.setAuto(func(a *Auto) { a.Paused = true }) // the tasks stay where they're put
	c.mu.Unlock()
	if _, err := r.schedule(c, "add", "", "Look whether it's there.", scheduleAsk{At: "09:00"}); err != nil {
		t.Fatal(err)
	}
	s := schedulesOf("*")[0]
	count := func() (n int) {
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, x := range c.todos {
			n += btoi(x.By == bySchedule)
		}
		return
	}
	stepSchedules(time.UnixMilli(s.Next - 1))
	if count() != 0 {
		t.Fatal("it began too early")
	}
	// Three days off: once, not three times.
	late := time.UnixMilli(s.Next).Add(3*24*time.Hour + time.Hour)
	stepSchedules(late)
	stepSchedules(late.Add(time.Minute))
	s = schedulesOf("*")[0]
	if count() != 1 || len(s.Runs) != 1 || s.Runs[0].Key == "" || !time.UnixMilli(s.Next).After(late) {
		t.Fatalf("%d tasks, %+v", count(), s)
	}
	// The server died before it noted the run: the same one isn't begun again.
	first := s.Runs[0]
	editSchedule(s.ID, func(s *Schedule) { s.Runs, s.Next = nil, first.Due })
	stepSchedules(late)
	s = schedulesOf("*")[0]
	if count() != 1 || len(s.Runs) != 1 || s.Runs[0].Key != first.Key {
		t.Fatalf("%d tasks, %+v", count(), s)
	}
	// It isn't over: the next one is passed over. Failed, it holds nothing up.
	stepSchedules(time.UnixMilli(s.Next))
	s = schedulesOf("*")[0]
	if count() != 1 || s.Runs[0].Over != first.Key {
		t.Fatalf("%d tasks, %+v", count(), s.Runs)
	}
	if _, err := runNow(s.ID); err != errStillRuns {
		t.Error(err)
	}
	c.mu.Lock()
	c.blockTask(c.todoAt(first.Task), "no network", true)
	note := scheduleNote(c.todos[c.todoAt(first.Task)])
	c.mu.Unlock()
	if !strings.Contains(note, "every day at 09:00") {
		t.Error(note)
	}
	stepSchedules(time.UnixMilli(s.Next))
	if count() != 2 {
		t.Fatal("a failed one held it up")
	}
	// What the app gets.
	w := wireSchedules()
	if len(w) != 1 || w[0].Chat != c.meta.ID || len(w[0].Runs) != 3 || w[0].Runs[0].Stage != stageNew || w[0].Runs[2].Stage != stageNeedsYou {
		t.Errorf("%+v", w)
	}
	// Paused, nothing comes, and what would have been isn't made up for.
	if code, resp := patchSchedule(s.ID, json.RawMessage(`{"paused":true}`)); code != 200 {
		t.Fatal(resp)
	}
	stepSchedules(late.Add(60 * 24 * time.Hour))
	if count() != 2 || schedulesOf("*")[0].Next != 0 {
		t.Error("it went on though paused")
	}
	if code, resp := patchSchedule(s.ID, json.RawMessage(`{"paused":false,"at":["10:00"],"days":[1],"title":"Mondays"}`)); code != 200 {
		t.Fatal(resp)
	}
	// As the next server reads it.
	scheduleStore.Lock()
	scheduleStore.dir = ""
	scheduleStore.Unlock()
	s = schedulesOf("*")[0]
	if s.when() != "mon at 10:00" || s.Title != "Mondays" || !time.UnixMilli(s.Next).After(time.Now()) || len(s.Runs) != 3 {
		t.Errorf("%+v", s)
	}
	if code, _ := patchSchedule(s.ID, json.RawMessage(`{"at":["10:00"],"days":[9],"title":"No"}`)); code != 409 || schedulesOf("*")[0].Title != "Mondays" {
		t.Error("half a change was made")
	}
	// It goes with its project.
	moveTasks(s.Project, "market")
	if len(schedulesOf("market")) != 1 {
		t.Error("not renamed")
	}
	moveTasks("market", "")
	if len(wireSchedules()) != 0 {
		t.Error("a deleted project's is shown")
	}
	stepSchedules(late.Add(90 * 24 * time.Hour))
	if count() != 2 {
		t.Error("a deleted project's went on")
	}
}

func TestScheduleOnce(t *testing.T) {
	r := newPlanningRig(t)
	c := r.site
	c.mu.Lock()
	c.put(&Item{ID: c.newID("u"), Kind: "user", Text: "tomorrow night", State: "sent"})
	c.setAuto(func(a *Auto) { a.Paused = true })
	c.mu.Unlock()
	when := time.Now().Add(20 * time.Hour)
	if _, err := r.schedule(c, "add", "", "Do it.", scheduleAsk{At: when.Format("2006-01-02 15:04")}); err != nil {
		t.Fatal(err)
	}
	stepSchedules(when.Add(48 * time.Hour))
	c.mu.Lock()
	n := len(c.todos)
	c.mu.Unlock()
	if len(schedulesOf("*")) != 0 || n != 1 {
		t.Errorf("%d tasks, left %+v", n, schedulesOf("*"))
	}
}

// In the chat over all the projects it's a message, which the agent answers.
func TestScheduleHQ(t *testing.T) {
	r := newPlanningRig(t)
	if _, err := r.schedule(r.hq, "add", "", "What was done and what waits for me?", scheduleAsk{At: "09:00", On: "weekdays"}); err != nil {
		t.Fatal(err)
	}
	s := schedulesOf("")[0]
	stepSchedules(time.UnixMilli(s.Next))
	r.hq.mu.Lock()
	var sent *Item
	for _, it := range r.hq.items {
		if it.From == fromSchedule {
			sent = it
		}
	}
	busy, by := r.hq.busy(), r.hq.turnBy(nil)
	r.hq.mu.Unlock()
	now := schedulesOf("")[0]
	if sent == nil || sent.Text != s.Text || roleOf(sent) != roleLetter || by != "" || len(now.Runs) != 1 {
		t.Fatalf("%+v, by %q, %+v", sent, by, now)
	}
	if !busy {
		t.Fatal("nobody answers it")
	}
	stepSchedules(time.UnixMilli(now.Next)) // still answering: later, not lost
	if x := schedulesOf("")[0]; len(x.Runs) != 1 || x.Next != now.Next {
		t.Errorf("%+v", x)
	}
	if note := s.messageNote(); !strings.Contains(note, "mon, tue, wed, thu, fri at 09:00") {
		t.Error(note)
	}
}

func TestScheduleWhoMay(t *testing.T) {
	r := newPlanningRig(t)
	c := r.site
	c.mu.Lock()
	c.put(&Item{ID: "u-" + newsPrefix + "1", Kind: "user", Text: "news", State: "sent"})
	c.mu.Unlock()
	if _, err := r.schedule(c, "add", "", "Do it.", scheduleAsk{At: "09:00"}); err == nil {
		t.Error("an agent set one up by itself")
	}
	if _, err := r.schedule(c, "list", "", "", scheduleAsk{}); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(schedulesPath()); err == nil {
		t.Error("something was saved")
	}
}
