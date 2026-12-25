package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"
)

func putEvents(id, project string, change func(*storedTask), events ...TaskEvent) *storedTask {
	t := &storedTask{Todo: Todo{ID: id, Key: "hgm-" + id, Title: "Task " + id, Text: "text", Events: events}, Project: project, Status: stNew}
	if change != nil {
		change(t)
	}
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	writeTask(t, 1)
	return t
}

func askFeed(t *testing.T, after string) (rows []feedRow, next string) {
	t.Helper()
	status, body := callAPI(rpcRequest{Method: "GET", Path: "/api/tasks/feed?after=" + url.QueryEscape(after)})
	if status != 200 {
		t.Fatalf("%d %v", status, body)
	}
	var a struct {
		Rows []feedRow
		Next string
	}
	data, _ := json.Marshal(body)
	if err := json.Unmarshal(data, &a); err != nil {
		t.Fatal(err)
	}
	return a.Rows, a.Next
}

// feedSaid is the rows in short, the earliest first.
func feedSaid(rows []feedRow) string {
	var out []string
	for _, r := range rows {
		s := r.Kind
		if r.Began {
			s += "+began"
		}
		if r.Again {
			s += "+again"
		}
		out = append([]string{s}, out...)
	}
	return strings.Join(out, " ")
}

// What of a timeline is news.
func TestFeedOf(t *testing.T) {
	emptyState(t)
	ev := func(min int64, kind string) TaskEvent { return TaskEvent{At: min * minute, Kind: kind, Text: "x"} }
	for i, c := range []struct {
		want   string
		change func(*storedTask)
		events []TaskEvent
	}{
		{"added+began done", nil, []TaskEvent{ev(1, evAdded), ev(1, evStarted), ev(2, evStep), ev(3, evMerged), ev(4, evDone)}},
		{"added started done", nil, []TaskEvent{ev(1, evAdded), ev(9, evStarted), ev(10, evDone)}},
		{"added+began asked answered done", nil, []TaskEvent{ev(1, evAdded), ev(1, evStarted), ev(3, evAsked), ev(9, evAnswered), ev(9, evStarted), ev(12, evDone)}},
		// Its turn came later; a word to it at work, and to it before that.
		{"added+began failed answered started+again done", nil, []TaskEvent{ev(1, evAdded), ev(1, evStarted), ev(2, evAnswered), ev(3, evFailed), ev(4, evAnswered), ev(5, evAnswered), ev(30, evStarted), ev(31, evDone)}},
		{"added+began done reopened done", nil, []TaskEvent{ev(1, evAdded), ev(1, evStarted), ev(3, evDone), ev(9, evReopened), ev(9, evAnswered), ev(9, evStarted), ev(12, evDone)}},
		// Asked another agent, not the user.
		{"added+began done", nil, []TaskEvent{ev(1, evAdded), ev(1, evStarted), ev(3, evAsked), ev(4, evPassed), ev(4, evDone)}},
		{"added+began asked", nil, []TaskEvent{ev(1, evAdded), ev(1, evStarted), ev(3, evAsked), ev(5, evAsked)}},
		{"added+began", func(t *storedTask) { t.Relay = "l" }, []TaskEvent{ev(1, evAdded), ev(1, evStarted), ev(3, evAsked)}},
		// Put aside for another project's task.
		{"added+began started+again done", nil, []TaskEvent{ev(1, evAdded), ev(1, evStarted), ev(3, evWaits), ev(50, evStarted), ev(51, evHeard), ev(60, evDone)}},
	} {
		s := putEvents(fmt.Sprintf("aaaaa%d", i+2), "x", c.change, c.events...)
		rows := feedOf(s, shownProject{name: "x"})
		for l, r := 0, len(rows)-1; l < r; l, r = l+1, r-1 {
			rows[l], rows[r] = rows[r], rows[l]
		}
		if got := feedSaid(rows); got != c.want {
			t.Errorf("%d: %s, want %s", i, got, c.want)
		}
	}
}

func TestFeedPages(t *testing.T) {
	emptyState(t)
	for i := range 80 { // in pairs at the same moment
		putEvents(fmt.Sprintf("bbb%03d", i), "steno", nil, TaskEvent{At: int64(i/2) * 10 * minute, Kind: evAdded}, TaskEvent{At: int64(i/2)*10*minute + 5*minute, Kind: evDone, Text: "**First.**\n\nThe rest"})
	}
	putEvents("gone22", "trash/old@1", nil, TaskEvent{At: 9000 * minute, Kind: evAdded})
	putEvents("chat22", "steno", func(t *storedTask) { t.Status = stChat }, TaskEvent{At: 9000 * minute, Kind: evAdded})
	seen, pages, next, last := map[string]bool{}, 0, "", int64(1<<62)
	for {
		rows, n := askFeed(t, next)
		for _, r := range rows {
			if seen[r.ID] || r.At > last {
				t.Errorf("%s twice or out of its place", r.ID)
			}
			seen[r.ID], last = true, r.At
			if r.Project != "steno" || r.Kind == evDone && r.Text != "**First.**" {
				t.Errorf("%+v", r)
			}
		}
		pages++
		if next = n; next == "" {
			break
		}
	}
	if len(seen) != 160 || pages != 4 {
		t.Errorf("%d rows in %d pages", len(seen), pages)
	}
	first, _ := askFeed(t, "")
	if l := feedLatest(); l == nil || l.ID != first[0].ID || l.Text != "" {
		t.Errorf("the latest is %+v, the first %+v", l, first[0])
	}
	if status, _ := feed("nonsense"); status != 400 {
		t.Error("a bad place is taken")
	}
}

// The projects are in it, Planning isn't.
func TestFeedProjects(t *testing.T) {
	emptyState(t)
	if l := feedLatest(); l != nil {
		t.Fatalf("%+v", l)
	}
	c := testChat(t, "feed-project")
	c.meta.Created = time.UnixMilli(5 * minute)
	plans := testChat(t, "feed-planning")
	plans.meta.Project = ""
	chatsMu.Lock()
	chats[c.meta.ID], chats[plans.meta.ID] = c, plans
	chatsMu.Unlock()
	t.Cleanup(func() {
		chatsMu.Lock()
		defer chatsMu.Unlock()
		delete(chats, c.meta.ID)
		delete(chats, plans.meta.ID)
	})
	rows, _ := askFeed(t, "")
	if len(rows) != 1 || rows[0].Kind != "project" || rows[0].Chat != c.meta.ID {
		t.Fatalf("%+v", rows)
	}
}
