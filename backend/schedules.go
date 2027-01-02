package main

import (
	"cmp"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Tasks by the clock (hgm-kwjt8q, Dec 31): once or again and again, "every morning at 9", "on Mondays", "tomorrow night". A schedule belongs to a
// project, as its tasks do, and when its time comes it puts an ordinary task on the project's list: the queue, the limits, the reports are the
// tasks' own. In the chat over all the projects, which has no tasks, it's a message to that chat: so comes a morning's summary of everything.
//
// Next is kept, so what was missed while the computer slept or was off is seen as soon as the server looks again, and is done once, however many
// times it was. A run whose last one is still on the list is passed over, and noted. The schedules' own text is schedules_say.go.

// Schedule is one of them. Its times are the computer's own local ones.
type Schedule struct {
	ID       string   `json:"id"`
	Project  string   `json:"project"` // folderKey; "" for the chat over all projects
	Title    string   `json:"title"`
	Text     string   `json:"text"`
	At       []string `json:"at,omitempty"`    // "09:00", in order
	Days     []int    `json:"days,omitempty"`  // 1 is Monday, 7 Sunday; neither these nor Dates: every day
	Dates    []int    `json:"dates,omitempty"` // of the month; one it doesn't have is its last day
	Once     int64    `json:"once,omitempty"`  // unix ms, instead of the three
	Next     int64    `json:"next,omitempty"`  // unix ms; 0 while it's paused
	Paused   bool     `json:"paused,omitempty"`
	ReadOnly bool     `json:"readonly,omitempty"`
	Alone    bool     `json:"alone,omitempty"`
	Model    string   `json:"model,omitempty"` // as Todo.Model
	Effort   string   `json:"effort,omitempty"`
	Agreed   string   `json:"agreed,omitempty"` // what the user said yes to, for each run
	Created  int64    `json:"created"`
	Member   string   `json:"member,omitempty"` // who set it (members.go); its tasks are theirs

	Runs []ScheduleRun `json:"runs,omitempty"` // the latest first
}

// ScheduleRun is a time that came.
type ScheduleRun struct {
	Due  int64  `json:"due"` // unix ms: when it was to be
	At   int64  `json:"at"`  // when it was
	Task string `json:"task,omitempty"`
	Key  string `json:"key,omitempty"`
	Over string `json:"over,omitempty"` // passed over: the key of the run before, still on the list
}

const (
	schedulePrefix = "sch-"
	bySchedule     = "schedule"    // Todo.By, and evAdded's Text
	fromSchedule   = "On schedule" // messageIn.From, in the chat over all projects
	maxSchedules   = 30            // of a project
	maxTimes       = 24            // a day
	keepRuns       = 60
	shownRuns      = 20 // to the app
	lateAfter      = 5 * time.Minute
)

var scheduleStore struct {
	sync.Mutex // after a chat's lock, before taskStore's
	dir        string
	list       []Schedule
}

// scheduleStep is held for a round, so two never do the same run.
var scheduleStep sync.Mutex

func schedulesPath() string { return filepath.Join(stateDir, "schedules.json") }

// loadSchedules: caller holds scheduleStore.
func loadSchedules() {
	if scheduleStore.dir == stateDir {
		return
	}
	scheduleStore.dir, scheduleStore.list = stateDir, nil
	data, err := os.ReadFile(schedulesPath())
	if err != nil {
		return
	}
	var list []Schedule
	good := func(b []byte) bool { list = nil; return json.Unmarshal(b, &list) == nil }
	if !good(data) { // the damaged one is kept apart by mend
		if data, _ = mend(schedulesPath(), good); data == nil {
			list = nil
			log.Print("schedules.json can't be read")
		}
	}
	for i := range list {
		leaveRouter(&list[i].Model, &list[i].Effort)
	}
	scheduleStore.list = list
}

func saveSchedules() error {
	data, _ := json.MarshalIndent(scheduleStore.list, "", " ")
	err := writeAside(schedulesPath(), data)
	if err != nil {
		log.Printf("schedules: NOT SAVED: %v", err)
	}
	return err
}

// schedulesOf is copies of a project's, or of all with "*".
func schedulesOf(project string) []Schedule {
	scheduleStore.Lock()
	defer scheduleStore.Unlock()
	loadSchedules()
	var out []Schedule
	for _, s := range scheduleStore.list {
		if s.Project == project || project == "*" {
			s.Runs = slices.Clone(s.Runs)
			out = append(out, s)
		}
	}
	return out
}

func scheduleByID(id string) (Schedule, bool) {
	for _, s := range schedulesOf("*") {
		if strings.EqualFold(s.ID, strings.TrimSpace(id)) {
			return s, true
		}
	}
	return Schedule{}, false
}

// editSchedule changes one and saves; false if it's gone.
func editSchedule(id string, f func(*Schedule)) (Schedule, bool, error) {
	scheduleStore.Lock()
	defer scheduleStore.Unlock()
	loadSchedules()
	i := slices.IndexFunc(scheduleStore.list, func(s Schedule) bool { return s.ID == id })
	if i < 0 {
		return Schedule{}, false, nil
	}
	was := scheduleStore.list[i]
	s := was
	s.Runs = slices.Clone(s.Runs)
	f(&s)
	scheduleStore.list[i] = s
	err := saveSchedules()
	if err != nil {
		scheduleStore.list[i] = was
	}
	listChanged()
	return s, true, err
}

func addSchedule(s Schedule) (Schedule, error) {
	scheduleStore.Lock()
	defer scheduleStore.Unlock()
	loadSchedules()
	n := 0
	for _, o := range scheduleStore.list {
		n += btoi(o.Project == s.Project)
	}
	if n >= maxSchedules {
		return s, fmt.Errorf("there are %d schedules here already, which is the most", n)
	}
	for s.ID == "" || slices.ContainsFunc(scheduleStore.list, func(o Schedule) bool { return o.ID == s.ID }) {
		b := []byte(schedulePrefix)
		for range 5 {
			n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(keyChars))))
			b = append(b, keyChars[n.Int64()])
		}
		s.ID = string(b)
	}
	scheduleStore.list = append(scheduleStore.list, s)
	if err := saveSchedules(); err != nil {
		scheduleStore.list = scheduleStore.list[:len(scheduleStore.list)-1]
		return s, err
	}
	listChanged()
	return s, nil
}

func dropSchedule(id string) error {
	scheduleStore.Lock()
	defer scheduleStore.Unlock()
	loadSchedules()
	was := scheduleStore.list
	scheduleStore.list = slices.DeleteFunc(slices.Clone(was), func(s Schedule) bool { return s.ID == id })
	if err := saveSchedules(); err != nil {
		scheduleStore.list = was
		return err
	}
	listChanged()
	return nil
}

// moveSchedules goes with moveTasks: to is where those have gone, "trash/…" for a deleted project's, and nothing of that ever starts.
func moveSchedules(from, to string) {
	scheduleStore.Lock()
	defer scheduleStore.Unlock()
	loadSchedules()
	moved := false
	for i := range scheduleStore.list {
		if s := &scheduleStore.list[i]; s.Project == from {
			s.Project, moved = to, true
		}
	}
	if moved {
		saveSchedules()
	}
}

// ---- the time ----

// after is when it's next to be, later than t: 0 for never.
func (s *Schedule) after(t time.Time) int64 {
	if s.Once > 0 {
		if s.Once > t.UnixMilli() {
			return s.Once
		}
		return 0
	}
	for d := range 40 {
		day := time.Date(t.Year(), t.Month(), t.Day()+d, 12, 0, 0, 0, t.Location())
		if !s.on(day) {
			continue
		}
		for _, at := range s.At {
			c, err := time.Parse("15:04", at)
			if err != nil {
				continue
			}
			if x := time.Date(day.Year(), day.Month(), day.Day(), c.Hour(), c.Minute(), 0, 0, t.Location()); x.After(t) {
				return x.UnixMilli()
			}
		}
	}
	return 0
}

// anew is its next time by the clock as it is now: what was worked out while that was far ahead, or in another time zone, isn't waited for.
// One that has come stays, to be done, and one that was done already doesn't come again.
func (s *Schedule) anew(now time.Time) int64 {
	if s.Paused || s.Once > 0 || s.Next <= now.UnixMilli() {
		return s.Next
	}
	next := s.after(now)
	for next > 0 && next < s.Next && slices.ContainsFunc(s.Runs, func(r ScheduleRun) bool { return r.Due == next }) {
		next = s.after(time.UnixMilli(next).In(now.Location()))
	}
	return next
}

func (s *Schedule) on(day time.Time) bool {
	switch {
	case len(s.Days) > 0:
		return slices.Contains(s.Days, (int(day.Weekday())+6)%7+1)
	case len(s.Dates) > 0:
		last := day.AddDate(0, 0, 1).Month() != day.Month()
		return slices.ContainsFunc(s.Dates, func(d int) bool { return d == day.Day() || last && d > day.Day() })
	}
	return true
}

// setTime takes the four that say when, checks them, and works out the next one.
func (s *Schedule) setTime(at []string, days, dates []int, once int64, now time.Time) error {
	if once > 0 {
		if once <= now.UnixMilli() {
			return errPastTime
		}
		s.At, s.Days, s.Dates, s.Once = nil, nil, nil, once
	} else {
		times := []string{}
		for _, x := range at {
			t, err := time.Parse("15:04", strings.TrimSpace(x))
			if err != nil {
				return errors.New("a time is written like 09:00")
			}
			times = append(times, t.Format("15:04"))
		}
		slices.Sort(times)
		times = slices.Compact(times)
		if len(times) == 0 || len(times) > maxTimes {
			return fmt.Errorf("it takes from one to %d times of the day", maxTimes)
		}
		if len(days) > 0 && len(dates) > 0 {
			return errors.New("days of the week or of the month, not both")
		}
		sorted := func(l []int, most int) ([]int, bool) {
			l = slices.Clone(l)
			slices.Sort(l)
			l = slices.Compact(l)
			return l, len(l) == 0 || l[0] >= 1 && l[len(l)-1] <= most
		}
		days, ok := sorted(days, 7)
		dates, ok2 := sorted(dates, 31)
		if !ok || !ok2 {
			return errors.New("no such day")
		}
		if len(days) == 7 {
			days = nil
		}
		s.At, s.Days, s.Dates, s.Once = times, days, dates, 0
	}
	s.Next = s.after(now)
	if s.Paused {
		s.Next = 0
	}
	return nil
}

var errPastTime = errors.New("that time has passed already: set a later one")

// hold pauses it, or lets it go on: what would have been meanwhile isn't made up for.
func (s *Schedule) hold(on bool, now time.Time) error {
	if on {
		s.Paused, s.Next = true, 0
		return nil
	}
	if s.Paused {
		next := s.after(now)
		if next == 0 {
			return errPastTime
		}
		s.Paused, s.Next = false, next
	}
	return nil
}

// ---- the runs ----

// stepSchedules starts what's due. No lock held.
func stepSchedules(now time.Time) {
	if !serving.TryRLock() { // the server is stopping: after the start
		return
	}
	defer serving.RUnlock()
	if !scheduleStep.TryLock() {
		return
	}
	defer scheduleStep.Unlock()
	followZone()
	now = now.In(here())
	for _, s := range schedulesOf("*") {
		if next := s.anew(now); next != s.Next {
			if x, ok, err := editSchedule(s.ID, func(s *Schedule) { s.Next = s.anew(now) }); ok && err == nil {
				s.Next = x.Next
			}
		}
		if s.Paused || s.Next == 0 || s.Next > now.UnixMilli() || strings.HasPrefix(s.Project, "trash/") {
			continue
		}
		c := chatOf(s.Project)
		if c == nil {
			continue
		}
		c.mu.Lock()
		archived := c.meta.Archived
		c.mu.Unlock()
		if archived { // nobody works there now
			editSchedule(s.ID, func(s *Schedule) {
				if s.Once > 0 { // it stays on the list, for the user to see and set anew
					s.Paused, s.Next = true, 0
				} else {
					s.Next = s.after(now)
				}
			})
			continue
		}
		run, ok, err := c.runSchedule(s, s.Next, now)
		if err != nil {
			log.Printf("schedule %s: %v", s.ID, err)
		}
		if ok {
			s.ran(run, now)
		}
	}
}

// ran notes the run and when the next one is. One that was for once has done its work: its task is in the history.
func (s Schedule) ran(run ScheduleRun, now time.Time) {
	log.Printf("schedule %s: due %s, task %q, passed over for %q", s.ID, time.UnixMilli(run.Due).In(here()).Format("Jan 2 15:04"), run.Key, run.Over)
	if s.Once > 0 {
		dropSchedule(s.ID)
		return
	}
	editSchedule(s.ID, func(s *Schedule) {
		s.Runs = append([]ScheduleRun{run}, s.Runs[:min(len(s.Runs), keepRuns-1)]...)
		if !s.Paused {
			s.Next = s.after(now)
		}
	})
}

// runSchedule does one run; false: not now, it's tried again. The ID it gives the task or the message says which run it is, so one that was
// begun as the server died isn't begun again. No chat's lock held.
func (c *Chat) runSchedule(s Schedule, due int64, now time.Time) (ScheduleRun, bool, error) {
	run := ScheduleRun{Due: due, At: now.UnixMilli()}
	id := fmt.Sprintf("%s-%d", s.ID, due/1000)
	c.mu.Lock()
	planning := c.isPlanning()
	c.mu.Unlock()
	if planning {
		return run, c.saySchedule(s, id), nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.deleted {
		return run, false, nil
	}
	if t := c.anyTask(id); t != nil {
		run.Task, run.Key = t.ID, t.Key
		return run, true, nil
	}
	if last := c.stillRuns(s); last != nil {
		if s.Once > 0 { // it has no other time
			return run, false, nil
		}
		run.Over = last.Key
		return run, true, nil
	}
	t := Todo{ID: id, Text: s.Text, Title: s.Title, Created: now.UnixMilli(), By: bySchedule, Auto: true, ReadOnly: s.ReadOnly, Alone: s.Alone && !s.ReadOnly,
		Model: s.Model, Effort: s.Effort, Agreed: s.Agreed, Member: s.Member}
	t.event(evAdded, bySchedule)
	if t.Agreed != "" {
		t.event(evAgreed, t.Agreed)
	}
	c.todos = append(c.todos, t)
	c.todosChanged() // saves it, and gives it its key
	run.Task, run.Key = id, c.todos[c.todoAt(id)].Key
	c.stepSoon()
	return run, true, nil
}

// stillRuns is the task of an earlier run that isn't over: waiting, being done, or asking the user. One that failed is no reason to wait, or a
// night without a network would end all that come after it. Caller holds c.mu.
func (c *Chat) stillRuns(s Schedule) *Todo {
	for _, r := range s.Runs {
		if i := c.todoAt(r.Task); r.Task != "" && i >= 0 && !c.todos[i].Failed {
			return &c.todos[i]
		}
	}
	return nil
}

// saySchedule writes to the chat over all the projects, once it's free and its agent can work.
func (c *Chat) saySchedule(s Schedule, id string) bool {
	c.mu.Lock()
	_, hit := limitOf(c.meta.Model)
	why, _ := agentFit(c.meta.Model)
	wait := c.deleted || c.busy() || len(c.queued)+len(c.heldBack) > 0 || c.compacting != nil || hit || why != "" || c.waitsForLimit()
	c.mu.Unlock()
	if wait {
		return false
	}
	status, resp := c.send(messageIn{Text: s.Text, ClientID: id, From: fromSchedule, note: s.messageNote(), byAgent: true})
	if status != 200 {
		log.Printf("schedule %s: the message wasn't taken: %v", s.ID, resp)
	}
	return status == 200
}

// runNow is one out of turn; its next time stays.
func runNow(id string) (ScheduleRun, error) {
	scheduleStep.Lock()
	defer scheduleStep.Unlock()
	s, ok := scheduleByID(id)
	if !ok {
		return ScheduleRun{}, errNoSchedule
	}
	c := chatOf(s.Project)
	if c == nil {
		return ScheduleRun{}, errNoSchedule
	}
	c.mu.Lock()
	last := c.stillRuns(s)
	c.mu.Unlock()
	if last != nil {
		return ScheduleRun{}, errStillRuns
	}
	now := time.Now()
	run, ok, err := c.runSchedule(s, now.UnixMilli(), now)
	if err != nil {
		return run, err
	}
	if !ok {
		return run, errChatBusy
	}
	s.ran(run, now)
	return run, nil
}

var (
	errNoSchedule = errors.New("No such schedule")
	errStillRuns  = errors.New("Its last run isn't over yet")
	errChatBusy   = errors.New("The chat's agent is busy or can't work now")
)

// scheduleOf is the schedule a task is a run of.
func scheduleOf(t Todo) (Schedule, bool) {
	if t.By != bySchedule {
		return Schedule{}, false
	}
	return scheduleByID(t.ID[:max(0, strings.LastIndex(t.ID, "-"))])
}

// ---- the app ----

type wireSchedule struct {
	ID       string            `json:"id"`
	Chat     string            `json:"chat"`
	Project  string            `json:"project"` // as a task's: the chat's name
	Title    string            `json:"title"`
	Text     string            `json:"text"`
	At       []string          `json:"at,omitempty"`
	Days     []int             `json:"days,omitempty"`
	Dates    []int             `json:"dates,omitempty"`
	Once     int64             `json:"once,omitempty"`
	Next     int64             `json:"next,omitempty"`
	Paused   bool              `json:"paused,omitempty"`
	ReadOnly bool              `json:"readonly,omitempty"`
	Runs     []wireScheduleRun `json:"runs"`
}

type wireScheduleRun struct {
	Due   int64  `json:"due"`
	At    int64  `json:"at"`
	Task  string `json:"task,omitempty"`
	Key   string `json:"key,omitempty"`
	Stage string `json:"stage,omitempty"` // of its task, as it stands now; none if that's deleted
	Over  string `json:"over,omitempty"`
}

// wireSchedules is all of them, by project and then by their next time.
func wireSchedules() []wireSchedule {
	out := []wireSchedule{}
	all := schedulesOf("*")
	if len(all) == 0 {
		return out
	}
	of := map[string]*Chat{}
	for _, c := range allChats() {
		if !c.lockSoon() {
			continue
		}
		if !c.meta.Idea && !c.deleted {
			of[c.meta.Project] = c
		}
		c.mu.Unlock()
	}
	for _, s := range all {
		c := of[s.Project]
		if c == nil {
			continue
		}
		w := wireSchedule{ID: s.ID, Title: s.Title, Text: s.Text, At: s.At, Days: s.Days, Dates: s.Dates, Once: s.Once, Next: s.Next, Paused: s.Paused,
			ReadOnly: s.ReadOnly, Runs: []wireScheduleRun{}}
		c.mu.Lock()
		w.Chat, w.Project = c.meta.ID, s.Project // none: the chat over all projects, which the app names itself
		for _, r := range s.Runs[:min(len(s.Runs), shownRuns)] {
			x := wireScheduleRun{Due: r.Due, At: r.At, Task: r.Task, Key: r.Key, Over: r.Over}
			if t := c.anyTask(r.Task); r.Task != "" && t != nil {
				x.Stage = t.stage()
			}
			w.Runs = append(w.Runs, x)
		}
		c.mu.Unlock()
		out = append(out, w)
	}
	slices.SortStableFunc(out, func(a, b wireSchedule) int {
		last := func(w wireSchedule) int { return btoi(w.Next == 0) } // the paused ones
		return cmp.Or(strings.Compare(strings.ToLower(a.Project), strings.ToLower(b.Project)), last(a)-last(b), cmp.Compare(a.Next, b.Next))
	})
	return out
}

// patchSchedule: PATCH /api/schedules/:id {title?, text?, paused?} and, together, {at, days, dates, once}.
func patchSchedule(id string, body json.RawMessage) (int, any) {
	var in struct {
		Title  *string  `json:"title"`
		Text   *string  `json:"text"`
		Paused *bool    `json:"paused"`
		At     []string `json:"at"`
		Days   []int    `json:"days"`
		Dates  []int    `json:"dates"`
		Once   int64    `json:"once"`
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	if in.Text != nil && (strings.TrimSpace(*in.Text) == "" || len(*in.Text) > maxTask) {
		return 400, errBody("Empty task")
	}
	return changeSchedule(id, func(s *Schedule, now time.Time) error {
		if in.Title != nil && taskTitle(*in.Title) != "" {
			s.Title = taskTitle(*in.Title)
		}
		if in.Text != nil {
			s.Text = strings.TrimSpace(*in.Text)
		}
		if len(in.At) > 0 || in.Once > 0 {
			if err := s.setTime(in.At, in.Days, in.Dates, in.Once, now); err != nil {
				return err
			}
		}
		if in.Paused != nil {
			return s.hold(*in.Paused, now)
		}
		return nil
	})
}

// tryChange makes a change to a schedule, all of it or none.
func tryChange(id string, f func(*Schedule, time.Time) error) (Schedule, error) {
	var bad error
	s, ok, err := editSchedule(id, func(s *Schedule) {
		x := *s
		if bad = f(&x, time.Now().In(here())); bad == nil {
			*s = x
		}
	})
	if !ok {
		return s, errNoSchedule
	}
	return s, cmp.Or(bad, err)
}

func changeSchedule(id string, f func(*Schedule, time.Time) error) (int, any) {
	switch _, err := tryChange(id, f); {
	case err == errNoSchedule:
		return 404, errBody(err.Error())
	case err != nil:
		return 409, errBody(err.Error())
	}
	return 200, map[string]bool{"ok": true}
}

func deleteSchedule(id string) (int, any) {
	if err := dropSchedule(id); err != nil {
		return 500, errBody(err.Error())
	}
	return 200, map[string]bool{"ok": true}
}

func startSchedule(id string) (int, any) {
	run, err := runNow(id)
	switch {
	case err == errNoSchedule:
		return 404, errBody(err.Error())
	case err != nil:
		return 409, errBody(err.Error())
	}
	return 200, map[string]any{"ok": true, "task": run.Task}
}
