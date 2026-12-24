package main

import (
	"testing"
	"time"
)

func TestTaskDays(t *testing.T) {
	emptyState(t)
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	put := func(id, project, status string, at time.Time) {
		taskStore.Lock()
		defer taskStore.Unlock()
		loadTasks()
		s := &storedTask{Todo: Todo{ID: id, Key: newKey(), Text: id, Done: at.UnixMilli()}, Project: project, Status: status}
		writeTask(s, 1)
	}
	at := func(d, h, m int) time.Time { return time.Date(2026, 12, d, h, m, 0, 0, loc) }
	put("a", "hegemon", stDone, at(23, 5, 0))
	put("b", "idea/watch", stDone, at(23, 23, 50))
	put("c", "hegemon", stDone, at(24, 4, 59)) // still the 23rd
	put("d", "hegemon", stDone, at(24, 5, 0))
	put("e", "trash/old@20261224-120000", stDone, at(24, 12, 0))
	put("f", "hegemon", stNew, at(24, 12, 0))
	put("g", "hegemon", stDone, time.Date(2027, 1, 1, 0, 6, 0, 0, loc)) // the old year's last day

	_, body := callAPI(rpcRequest{Method: "GET", Path: "/api/tasks/days?tz=Europe/Moscow"})
	days := body.(map[string]any)["days"].([]taskDay)
	if len(days) != 3 || days[0].Day != "2026-12-23" || days[1].Day != "2026-12-24" || days[2].Day != "2026-12-31" {
		t.Fatalf("days: %+v", days)
	}
	if d := days[0]; d.N != 3 || d.Projects["hegemon"] != 2 || d.Projects["watch"] != 1 {
		t.Errorf("the 23rd: %+v", d)
	}
	if days[1].N != 1 {
		t.Errorf("the 24th: %+v", days[1])
	}
	// Another zone, other days: 5:00 in Moscow on the 23rd is 2:00 in London, the 22nd's.
	_, body = callAPI(rpcRequest{Method: "GET", Path: "/api/tasks/days?tz=Europe/London"})
	if days := body.(map[string]any)["days"].([]taskDay); days[0].Day != "2026-12-22" {
		t.Errorf("London: %+v", days)
	}
}
