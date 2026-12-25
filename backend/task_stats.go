package main

import (
	"cmp"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// The statistics of tasks (hgm-559yuf): how long they take and where the time goes, the agents' hours, who did how
// many. From the tasks' records alone: their conversations are never loaded for it. Medians, as a task or two that
// stood for a night would make any mean.

// enough is how many tasks there have to be before anything is said about what's usual.
const enough = 10

// pausesSince is when the waits for a turn to merge began to be noted (task_pauses.go); before, they're in the work.
const pausesSince = "2026-12-25"

// taskTime is where a task's time went, in ms. Until it could start by itself it doesn't count, nor does the time
// between done and reopened.
type taskTime struct {
	Queue int64 `json:"queue"`
	Work  int64 `json:"work"`
	Merge int64 `json:"merge"`
	You   int64 `json:"you"`
	Other int64 `json:"other"` // a limit, the next try after an error, another project's work
	known bool  // since when it could start; else Queue is short of the first wait
}

func (a taskTime) total() int64 { return a.Queue + a.Work + a.Merge + a.You + a.Other }

func (r TaskRun) timed() bool { return r.Ended == 0 || r.How != "" } // one from before runs were kept has made-up times

// worked is the run's time without its pauses, piece by piece.
func (r TaskRun) worked(now int64) (out [][2]int64) {
	at, end := r.Started, cmp.Or(r.Ended, now)
	for _, p := range r.Pauses {
		if p.From > at {
			out = append(out, [2]int64{at, p.From})
		}
		at = max(at, cmp.Or(p.To, end))
	}
	if end > at {
		out = append(out, [2]int64{at, end})
	}
	return out
}

// times is false for a task that nothing is known about.
func (t *Todo) times(now int64) (a taskTime, ok bool) {
	if len(t.Runs) == 0 || slices.ContainsFunc(t.Runs, func(r TaskRun) bool { return !r.timed() }) {
		return a, false
	}
	a.known = t.Queued > 0 || t.Auto && !t.Follows
	at := t.Created
	for i, r := range t.Runs {
		// The last such event in the gap before the run; with none, the whole gap.
		until := func(kinds ...string) int64 {
			for _, e := range slices.Backward(t.Events) {
				if e.At > at && e.At <= r.Started && slices.Contains(kinds, e.Kind) {
					return e.At
				}
			}
			if t.Queued > at && t.Queued <= r.Started {
				return t.Queued
			}
			return max(at, r.Started)
		}
		if i == 0 {
			if !a.known {
				at = r.Started
			}
		} else {
			switch from := at; t.Runs[i-1].How {
			case "blocked", "failed":
				at = until(evAnswered, evPassed)
				a.You += at - from
			case putAsideToMerge:
				at = until()
				a.Merge += at - from
			case "waiting":
				at = until(evHeard)
				a.Other += at - from
			case "done":
				at = until(evReopened)
			case "cancelled":
				at = until(evRestored)
			}
		}
		if t.Queued > at && t.Queued <= r.Started {
			at = t.Queued
		}
		a.Queue += max(0, r.Started-at)
		for _, w := range r.worked(now) {
			a.Work += w[1] - w[0]
		}
		end := cmp.Or(r.Ended, now)
		for _, p := range r.Pauses {
			if d := cmp.Or(p.To, end) - p.From; p.For == pauseMerge {
				a.Merge += d
			} else {
				a.Other += d
			}
		}
		at = end
	}
	return a, true
}

// alone: no other was done in its session, so the work on it is its own.
func (t *Todo) alone() bool {
	return !slices.ContainsFunc(t.Runs, func(r TaskRun) bool { return len(r.With) > 0 })
}

func (t *Todo) had(how, event string) bool {
	return slices.ContainsFunc(t.Runs, func(r TaskRun) bool { return how != "" && r.How == how }) ||
		slices.ContainsFunc(t.Events, func(e TaskEvent) bool { return e.Kind == event })
}

// part is the value below which that part of them is, 0 with too few to tell.
func part(ms []int64, of float64) int64 {
	if len(ms) < enough {
		return 0
	}
	s := slices.Sorted(slices.Values(ms))
	at := of * float64(len(s)-1)
	i := int(at)
	if i+1 == len(s) {
		return s[i]
	}
	return s[i] + int64((at-float64(i))*float64(s[i+1]-s[i]))
}

// ---- the statistics ----

type statWeek struct {
	Week  string `json:"week"` // its first day
	N     int    `json:"n"`
	Total int64  `json:"total"` // the median, 0 with too few
}

// statRow is a project or a model.
type statRow struct {
	Name string `json:"name"`
	N    int    `json:"n"`
	Work int64  `json:"work"`
	work []int64
}

type statBest struct {
	N   int64  `json:"n"` // tasks, or ms
	Day string `json:"day"`
}

type statsAnswer struct {
	Since string `json:"since"` // the first day with a finished task, whatever is asked for
	Done  int    `json:"done"`
	// Medians; 0 with too few.
	Total int64 `json:"total"`
	Queue int64 `json:"queue"`
	Work  int64 `json:"work"`
	// Half the tasks are between them.
	Low        int64      `json:"low"`
	High       int64      `json:"high"`
	Weeks      []statWeek `json:"weeks"` // to now, of all the time
	Parts      *taskTime  `json:"parts,omitempty"`
	MergeSince string     `json:"merge_since,omitempty"` // some are from before that was noted
	// The agents' hours: all together, with at least one at work, and how many at once. Of tasks not done yet too.
	Agents    int64     `json:"agents"`
	Clock     int64     `json:"clock"`
	Most      int       `json:"most"`
	BestDone  *statBest `json:"best_done,omitempty"`
	BestHours *statBest `json:"best_hours,omitempty"`
	Longest   *statBest `json:"longest,omitempty"`
	Asked     int       `json:"asked"`
	Broke     int       `json:"broke"`
	Reopened  int       `json:"reopened"`
	Projects  []statRow `json:"projects"`
	Models    []statRow `json:"models"`
}

// dayStart is when the day a moment belongs to began.
func dayStart(ms int64, loc *time.Location) time.Time {
	d, _ := time.ParseInLocation(time.DateOnly, dayOf(ms, loc), loc)
	return time.Date(d.Year(), d.Month(), d.Day(), dayHour, 0, 0, 0, loc)
}

// taskStats: GET /api/tasks/stats?tz=&days=7&week=1: of the tasks finished in the last days, today's one too; 0 is all.
// week is the day a week begins with, 0 for Sunday.
func taskStats(tz string, days, week int, now time.Time) statsAnswer {
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		loc = time.Local
	}
	ms, from := now.UnixMilli(), int64(0)
	if days > 0 {
		from = dayStart(ms, loc).AddDate(0, 0, 1-days).UnixMilli()
	}
	a := statsAnswer{Weeks: []statWeek{}}
	var total, queue, work []int64
	var parts taskTime
	weeks, byDay := map[string][]int64{}, map[string]int64{}
	projects, models, names := map[string]*statRow{}, map[string]*statRow{}, map[string]string{}
	add := func(rows map[string]*statRow, name string, own int64) {
		r := rows[name]
		if r == nil {
			r = &statRow{Name: name}
			rows[name] = r
		}
		r.N++
		if own > 0 {
			r.work = append(r.work, own)
		}
	}
	weekOf := func(ms int64) time.Time {
		d := dayStart(ms, loc)
		return d.AddDate(0, 0, -((int(d.Weekday()) - week + 7) % 7))
	}
	first := int64(0)
	for _, t := range doneTasks("") {
		if t.Cancelled {
			continue
		}
		if first == 0 || t.Done < first {
			first = t.Done
		}
		tt, ok := t.times(ms)
		if ok && tt.known {
			w := weekOf(t.Done).Format(time.DateOnly)
			weeks[w] = append(weeks[w], tt.total())
		}
		if t.Done < from {
			continue
		}
		a.Done++
		byDay[dayOf(t.Done, loc)]++
		if t.had("blocked", evAsked) {
			a.Asked++
		}
		if t.had("failed", evFailed) {
			a.Broke++
		}
		if t.Reopened || t.had("", evReopened) {
			a.Reopened++
		}
		own := int64(0)
		if ok {
			if t.alone() {
				own = tt.Work
				work = append(work, own)
				if a.Longest == nil || own > a.Longest.N {
					a.Longest = &statBest{own, dayOf(t.Done, loc)}
				}
			}
			if tt.known {
				total, queue = append(total, tt.total()), append(queue, tt.Queue)
				parts.Queue += tt.Queue
				parts.Work += tt.Work
				parts.Merge += tt.Merge
				parts.You += tt.You
				parts.Other += tt.Other
			}
			if dayOf(t.Runs[0].Started, loc) < pausesSince {
				a.MergeSince = pausesSince
			}
		}
		add(projects, t.name, own)
		add(models, t.ranName(names), own)
	}
	if first > 0 {
		a.Since = dayOf(first, loc)
		for w, last := weekOf(first), weekOf(ms); !w.After(last); w = w.AddDate(0, 0, 7) {
			d := w.Format(time.DateOnly)
			a.Weeks = append(a.Weeks, statWeek{d, len(weeks[d]), part(weeks[d], 0.5)})
		}
	}
	a.Total, a.Queue, a.Work = part(total, 0.5), part(queue, 0.5), part(work, 0.5)
	a.Low, a.High = part(work, 0.25), part(work, 0.75)
	if len(total) >= enough {
		a.Parts = &parts
	}
	a.BestDone = best(byDay)
	a.Projects, a.Models = statRows(projects), statRows(models)
	a.hours(from, ms, loc)
	return a
}

func best(byDay map[string]int64) (b *statBest) {
	for d, n := range byDay {
		if b == nil || n > b.N || n == b.N && d > b.Day {
			b = &statBest{n, d}
		}
	}
	return b
}

func statRows(rows map[string]*statRow) []statRow {
	out := []statRow{}
	for _, r := range rows {
		r.Work = part(r.work, 0.5)
		out = append(out, *r)
	}
	slices.SortFunc(out, func(a, b statRow) int { return cmp.Or(cmp.Compare(b.N, a.N), strings.Compare(a.Name, b.Name)) })
	return out
}

// hours counts when agents were at work: a session that did several tasks at once is one agent.
func (a *statsAnswer) hours(from, now int64, loc *time.Location) {
	type span struct {
		who      string
		from, to int64
	}
	var spans []span
	taskStore.Lock()
	loadTasks()
	for _, t := range taskStore.byID {
		if strings.HasPrefix(t.Project, "trash/") {
			continue
		}
		for _, r := range t.Runs {
			if !r.timed() || r.Ended == 0 && !t.Running {
				continue
			}
			who := r.Session
			if who == "" && t.Session != nil {
				who = t.Session.ID
			}
			for _, w := range r.worked(now) {
				if w[1] > from {
					spans = append(spans, span{cmp.Or(who, t.ID), max(w[0], from), w[1]})
				}
			}
		}
	}
	taskStore.Unlock()
	join := func(all []span) (out []span) { // those of one agent that touch
		for _, s := range all {
			if n := len(out); n > 0 && out[n-1].who == s.who && s.from <= out[n-1].to {
				out[n-1].to = max(out[n-1].to, s.to)
				continue
			}
			out = append(out, s)
		}
		return out
	}
	byTime := func(x, y span) int { return cmp.Compare(x.from, y.from) }
	slices.SortFunc(spans, func(x, y span) int { return cmp.Or(strings.Compare(x.who, y.who), byTime(x, y)) })
	spans = join(spans)
	byDay := map[string]int64{}
	type edge struct {
		at int64
		by int
	}
	var edges []edge
	for i, s := range spans {
		a.Agents += s.to - s.from
		edges = append(edges, edge{s.from, 1}, edge{s.to, -1})
		for at := s.from; at < s.to; {
			day := dayStart(at, loc)
			end := min(s.to, day.AddDate(0, 0, 1).UnixMilli())
			byDay[day.Format(time.DateOnly)] += end - at
			at = end
		}
		spans[i].who = "" // now all as one, for the clock
	}
	a.BestHours = best(byDay)
	slices.SortFunc(spans, byTime)
	for _, s := range join(spans) {
		a.Clock += s.to - s.from
	}
	slices.SortFunc(edges, func(x, y edge) int { return cmp.Or(cmp.Compare(x.at, y.at), cmp.Compare(x.by, y.by)) })
	n := 0
	for _, e := range edges {
		n += e.by
		a.Most = max(a.Most, n)
	}
}

// ---- which model did it ----

// roomModel is the model that a task's conversation, which is in memory, last heard from.
func roomModel(id string) string {
	r := getChat(id)
	if r == nil {
		return ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.meta.ModelID
}

// oldModels is that of tasks finished before Dec 25, when it wasn't noted, by their conversation: from the end of its
// file, where the chat's own facts are. The conversation itself isn't read.
var oldModels struct {
	sync.Mutex
	of map[string]string
}

var modelIDRe = regexp.MustCompile(`"model_id":\s*"([^"]+)"`)

func oldModel(room string) string {
	if room == "" || safeName(room) != room {
		return ""
	}
	oldModels.Lock()
	defer oldModels.Unlock()
	if m, ok := oldModels.of[room]; ok {
		return m
	}
	model := ""
	if f, err := os.Open(filepath.Join(roomsDir(), room+".json")); err == nil {
		defer f.Close()
		if st, err := f.Stat(); err == nil {
			f.Seek(max(0, st.Size()-8<<10), io.SeekStart)
			data, _ := io.ReadAll(f)
			if m := modelIDRe.FindAllSubmatch(data, -1); len(m) > 0 {
				model = string(m[len(m)-1][1])
			}
		}
	}
	if oldModels.of == nil {
		oldModels.of = map[string]string{}
	}
	oldModels.of[room] = model
	return model
}

// ranName is the model that did a finished task, as the menu has it. names keeps those found.
func (t *Todo) ranName(names map[string]string) string {
	id := t.Model
	if id == "" || id == claudeNamed {
		if id = t.Ran; id == "" {
			id = oldModel(t.Room)
		}
		return claudeName(id)
	}
	if names[id] == "" {
		names[id] = modelLabel(id, engineOf(id))
	}
	return names[id]
}

// claudeName: "claude-opus-5-6" is "Opus 5.6", "claude-haiku-4-5-20251001" "Haiku 4.5".
func claudeName(id string) string {
	id, _, _ = strings.Cut(id, "[") // [1m]
	rest, ok := strings.CutPrefix(id, "claude-")
	if !ok {
		return cmp.Or(id, "Claude")
	}
	name, version := "", []string{}
	for _, p := range strings.Split(rest, "-") {
		switch {
		case p == "" || len(p) >= 6 && p[0] >= '0' && p[0] <= '9': // a date
		case p[0] >= '0' && p[0] <= '9':
			version = append(version, p)
		default:
			name += " " + strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.TrimSpace(name + " " + strings.Join(version, "."))
}

// ---- what's usual, on a running task's card ----

// usualOf is for how long most tasks of a project are worked on, in minutes: six of ten are in it. None while
// too few are done: it would look like a promise. Of the latest ones, as projects change.
func usualOf(project string) []int {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	if u, ok := taskStore.usual[project]; ok {
		return u
	}
	var done []*storedTask
	for _, t := range taskStore.byID {
		if t.Project == project && t.Status == stDone && !t.Cancelled && t.alone() {
			done = append(done, t)
		}
	}
	slices.SortFunc(done, func(a, b *storedTask) int { return cmp.Compare(b.Done, a.Done) })
	var work []int64
	for _, t := range done {
		if a, ok := t.times(t.Done); ok && len(work) < 200 {
			work = append(work, a.Work)
		}
	}
	var u []int
	if len(work) >= enough {
		low := roundMinutes(part(work, 0.2))
		u = []int{low, max(low+1, roundMinutes(part(work, 0.8)))}
	}
	if taskStore.usual == nil {
		taskStore.usual = map[string][]int{}
	}
	taskStore.usual[project] = u
	return u
}

// roundMinutes: no finer than it's known.
func roundMinutes(ms int64) int {
	m := float64(ms) / 60000
	step := 1.0
	switch {
	case m >= 90:
		step = 30
	case m >= 7.5:
		step = 5
	}
	return max(1, int(m/step+0.5)*int(step))
}

// foreseen gives a running task what its card says of the time: Began, so that what has passed since is the work done
// on it, and Usual. Without Usual too: one of several in a session (its work isn't its own), or too few done. Caller holds c.mu.
func (c *Chat) foreseen(t Todo) Todo {
	n := len(t.Runs)
	if !t.Running || n == 0 || t.Runs[n-1].Ended > 0 {
		return t
	}
	if t.alone() {
		t.Usual = usualOf(c.folderKey())
	}
	t.Began = t.Runs[n-1].Started
	for _, r := range t.Runs[:n-1] {
		if !r.timed() {
			continue
		}
		for _, w := range r.worked(r.Ended) {
			t.Began -= w[1] - w[0]
		}
	}
	for _, p := range t.Runs[n-1].Pauses {
		if p.To > 0 {
			t.Began += p.To - p.From
		}
	}
	return t
}
