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

// What moves a project up the list, and what doesn't.
func TestPlaceInList(t *testing.T) {
	emptyState(t)
	c := testChat(t, "place")
	base := time.UnixMilli(100 * minute)
	ev := func(min int64, kind string) TaskEvent { return TaskEvent{At: min * minute, Kind: kind, Text: "x"} }
	for i, x := range []struct {
		want   int64 // minutes
		change func(*Todo)
		events []TaskEvent
	}{
		{100, nil, nil},
		{100, nil, []TaskEvent{ev(50, evStarted), ev(60, evDone)}}, // the chat spoke later
		{200, nil, []TaskEvent{ev(200, evAdded)}},                  // it only waits in the list
		{200, nil, []TaskEvent{ev(200, evAdded), ev(210, evEdited), ev(220, evMoved)}},
		{201, nil, []TaskEvent{ev(200, evAdded), ev(201, evStarted), ev(210, evStep), ev(220, evHeard), ev(230, evWaits)}},
		{230, nil, []TaskEvent{ev(201, evStarted), ev(230, evAsked), ev(240, evSaid)}},
		{230, nil, []TaskEvent{ev(201, evStarted), ev(230, evFailed)}},
		{230, nil, []TaskEvent{ev(201, evStarted), ev(220, evMerged), ev(230, evDone)}},
		{201, nil, []TaskEvent{ev(201, evStarted), ev(230, evAsked), ev(240, evPassed)}}, // an agent was asked
		{201, func(t *Todo) { t.Relay = "l" }, []TaskEvent{ev(201, evStarted), ev(230, evAsked)}},
	} {
		todo := Todo{ID: "T-place", Key: "hgm-place2", Events: x.events}
		if x.change != nil {
			x.change(&todo)
		}
		for _, done := range []bool{false, true} {
			c.mu.Lock()
			c.meta.Updated, c.meta.ReadAt, c.meta.AnsweredAt = base, 2, 1
			c.todos, c.doneTodos = []Todo{todo}, nil
			if done {
				c.todos, c.doneTodos = nil, []Todo{todo}
			}
			s := c.summary()
			if got := s.Updated.UnixMilli() / minute; got != x.want || s.Unread || !c.meta.Updated.Equal(base) {
				t.Errorf("%d: %d, want %d; unread %v", i, got, x.want, s.Unread)
			}
			c.mu.Unlock()
		}
	}
	// The turn that hears of the tasks: the place is what it was, till the turn has ended with a word.
	c.mu.Lock()
	defer c.mu.Unlock()
	c.todos, c.doneTodos = nil, nil
	c.newsUpdated, c.meta.Updated, c.saying = base, base.Add(time.Hour), true
	if got := c.summary().Updated; !got.Equal(base) {
		t.Errorf("moved while the chat was told: %v", got)
	}
	c.saying = false
	c.keepsPlace(&Item{Kind: "turn", State: "done"})
	if got := c.summary().Updated; !got.Equal(base.Add(time.Hour)) {
		t.Errorf("it spoke: %v", got)
	}
}

// A task that only waits moves its project up at once, whoever it's from; the user's own also brings the project back from the archive.
func TestNewTaskMovesUp(t *testing.T) {
	emptyState(t)
	old := time.Now().Add(-48 * time.Hour)
	for name, add := range map[string]func(c *Chat) error{
		"the user": func(c *Chat) error {
			if st, resp := addTodo(c.meta.ID, json.RawMessage(`{"text":"do it","auto":false}`)); st != 200 {
				return fmt.Errorf("%d %v", st, resp)
			}
			return nil
		},
		"the chat": func(c *Chat) error {
			c.mu.Lock()
			defer c.mu.Unlock()
			_, err := c.claudeAdds(localRequest{Text: "do it", Title: "Do it", Hold: true}, "chat")
			return err
		},
		"another project's task": func(c *Chat) error {
			c.mu.Lock()
			defer c.mu.Unlock()
			_, err := c.claudeAdds(localRequest{Text: "do it", Title: "Do it", Hold: true, need: "l-x", needBy: "one"}, "claude")
			return err
		},
		"a program": func(c *Chat) error {
			c.mu.Lock()
			defer c.mu.Unlock()
			_, err := c.claudeAdds(localRequest{Text: "do it", Title: "Do it", Hold: true, sender: "Backup"}, "script")
			return err
		},
	} {
		c := testChat(t, newUUID())
		chatsMu.Lock()
		chats[c.meta.ID] = c
		chatsMu.Unlock()
		t.Cleanup(func() {
			chatsMu.Lock()
			delete(chats, c.meta.ID)
			chatsMu.Unlock()
		})
		c.mu.Lock()
		c.meta.Updated = old
		c.meta.Project = "up-" + c.meta.ID[:8]
		key := c.folderKey()
		c.mu.Unlock()
		if name == "the user" {
			setFolder(key, func(s *folderState) { s.Archived = true })
		}
		if err := add(c); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		c.mu.Lock()
		if s := c.summary(); time.Since(s.Updated) > time.Minute || s.Unread || s.Archived || len(c.todos) != 1 || c.todos[0].Running {
			t.Errorf("%s: %v, unread %v, archived %v, %+v", name, s.Updated, s.Unread, s.Archived, c.todos)
		}
		c.mu.Unlock()
	}
}
