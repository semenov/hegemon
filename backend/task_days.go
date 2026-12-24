package main

import (
	"path"
	"slices"
	"strings"
	"time"
)

// The chart of finished tasks (the user, Dec 24: "how many were done today, yesterday and so on"). The
// app's list has only the latest ones, so the days are counted here, over the whole store.

// dayHour is when a day starts (the user, Dec 24: the evening's work is still today's after midnight).
// The same rule as the app's TaskRow.dayStart: today's bar has to be the main screen's Done.
const dayHour = 5

// dayOf is the day a moment belongs to, "2026-12-24".
func dayOf(ms int64, loc *time.Location) string {
	t := time.UnixMilli(ms).In(loc)
	if t.Hour() < dayHour {
		t = t.AddDate(0, 0, -1)
	}
	return t.Format(time.DateOnly)
}

// taskDay is a day on which tasks were finished, and how many in each project, by its shown name.
type taskDay struct {
	Day      string         `json:"day"`
	N        int            `json:"n"`
	Projects map[string]int `json:"projects"`
}

// taskDays: GET /api/tasks/days?tz=Europe/Moscow: the days with finished tasks, the earliest first, in
// the device's time zone. Tasks of a project in the Trash don't count: the main screen has none of them.
func taskDays(tz string) (int, any) {
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		loc = time.Local
	}
	names := map[string]string{}
	for _, c := range allChats() {
		c.mu.Lock()
		if !c.isRoom() {
			names[c.folderKey()] = c.name()
		}
		c.mu.Unlock()
	}
	byDay := map[string]*taskDay{}
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	for _, t := range taskStore.byID {
		if t.Status != stDone || t.Done == 0 || strings.HasPrefix(t.Project, "trash/") {
			continue
		}
		day := dayOf(t.Done, loc)
		d := byDay[day]
		if d == nil {
			d = &taskDay{Day: day, Projects: map[string]int{}}
			byDay[day] = d
		}
		name := names[t.Project]
		if name == "" { // its chat was deleted
			name = path.Base(t.Project)
			if t.Project == "" {
				name = planningName
			}
		}
		d.N++
		d.Projects[name]++
	}
	out := make([]taskDay, 0, len(byDay))
	for _, d := range byDay {
		out = append(out, *d)
	}
	slices.SortFunc(out, func(a, b taskDay) int { return strings.Compare(a.Day, b.Day) })
	return 200, map[string]any{"days": out}
}
