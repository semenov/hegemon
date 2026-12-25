package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"
)

func putDone(id, key, project, title, text, result string, done int64) {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	writeTask(&storedTask{Todo: Todo{ID: id, Key: key, Title: title, Text: text, Result: result, Done: done}, Project: project, Status: stDone}, 1)
}

type historyAnswer struct {
	Tasks []struct {
		Key, Project, Found string
	}
	Next string
	Open []struct {
		Key, Project, Found, Text string
	}
}

func askHistory(t *testing.T, args ...string) historyAnswer {
	t.Helper()
	v := url.Values{}
	for i := 0; i < len(args); i += 2 {
		v.Set(args[i], args[i+1])
	}
	status, body := callAPI(rpcRequest{Method: "GET", Path: "/api/tasks/history?" + v.Encode()})
	if status != 200 {
		t.Fatalf("%v: %d %v", args, status, body)
	}
	var a historyAnswer
	data, _ := json.Marshal(body)
	if err := json.Unmarshal(data, &a); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestHistoryPages(t *testing.T) {
	emptyState(t)
	for i := range 100 { // in pairs done in the same millisecond
		project := "hegemon"
		if i%4 == 0 {
			project = "idea/watch"
		}
		putDone(fmt.Sprint("t", i), fmt.Sprintf("hgm-aaa%03d", i), project, "", "a task", "", int64(1000+i/2))
	}
	putDone("gone", "hgm-gone22", "trash/old@1", "", "a task", "", 5000)
	seen, pages, next := map[string]bool{}, 0, ""
	for {
		a := askHistory(t, "after", next)
		for _, x := range a.Tasks {
			if seen[x.Key] {
				t.Errorf("%s twice", x.Key)
			}
			seen[x.Key] = true
		}
		pages++
		if next = a.Next; next == "" {
			break
		}
	}
	if len(seen) != 100 || pages != 3 || seen["hgm-gone22"] {
		t.Errorf("%d tasks in %d pages", len(seen), pages)
	}
	if a := askHistory(t, "before", "1010"); a.Tasks[0].Key != "hgm-aaa018" {
		t.Errorf("before: %+v", a.Tasks[0])
	}
	if a := askHistory(t, "project", "watch"); len(a.Tasks) != 25 || a.Tasks[0].Project != "watch" {
		t.Errorf("project: %d", len(a.Tasks))
	}
}

func TestHistorySearch(t *testing.T) {
	emptyState(t)
	long := strings.Repeat("слово ", 60)
	putDone("a", "hgm-k7f3xq", "hegemon", "Чёрный экран", "Экран гаснет", long+"Починил Приёмник целиком. "+long, 3)
	putDone("b", "hgm-m2xf7c", "hegemon", "Search in chats", "Look in old ones", "Done", 2)
	putDone("c", "hgm-r4wq8n", "hegemon", "", "Напоминания\nна часах", "", 1)
	for q, want := range map[string]string{
		"черный": "a", "ЧЁРНЫЙ экран": "a", "приемник": "a", "экран search": "", "hgm-m2xf7c": "b", "HGM\u2011M2X": "b", "m2xf": "b",
		"old": "b", "часах напом": "c", "  ": "abc", "nothing": "",
	} {
		a, got := askHistory(t, "q", q), ""
		for _, x := range a.Tasks {
			got += map[string]string{"hgm-k7f3xq": "a", "hgm-m2xf7c": "b", "hgm-r4wq8n": "c"}[x.Key]
		}
		if got != want {
			t.Errorf("%q: %q, want %q", q, got, want)
		}
	}
	// Found deep in the report: the piece with it is shown, as it was written.
	if f := askHistory(t, "q", "приемник").Tasks[0].Found; !strings.Contains(f, "Починил Приёмник целиком") || !strings.HasPrefix(f, "…") || len([]rune(f)) > 160 {
		t.Errorf("found: %q", f)
	}
	if f := askHistory(t, "q", "черный").Tasks[0].Found; f != "" {
		t.Errorf("found in the title: %q", f)
	}
	// A task changed since is searched as it is now; the days count the same ones.
	putDone("b", "hgm-m2xf7c", "hegemon", "Search in chats", "Look in old ones", "Reworked", 2)
	if a := askHistory(t, "q", "reworked"); len(a.Tasks) != 1 {
		t.Error("the new report isn't found")
	}
	_, body := callAPI(rpcRequest{Method: "GET", Path: "/api/tasks/days?tz=UTC&q=reworked"})
	if d := body.(map[string]any)["days"].([]taskDay); len(d) != 1 || d[0].N != 1 {
		t.Errorf("days: %+v", d)
	}
}

// The search over all the tasks has those not done yet as well, once, with the first page.
func TestSearchOpen(t *testing.T) {
	emptyState(t)
	c := testChat(t, "se-chat")
	long := strings.Repeat("word ", 100)
	c.todos = []Todo{{ID: "T-1", Key: "p-aaa222", Title: "The menu", Text: "Prices"}, {ID: "T-2", Key: "p-bbb222", Text: long + "the Menu, deep in the text"},
		{ID: "T-3", Key: "p-ccc222", Title: "Logo", Skipped: "On the menu too?"}, {ID: "T-4", Key: "p-ddd222", Title: "Other"}}
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	t.Cleanup(func() { chatsMu.Lock(); delete(chats, c.meta.ID); chatsMu.Unlock() })
	for i := range historyPage + 5 {
		putDone(fmt.Sprint("t", i), fmt.Sprintf("p-eee%03d", i), "p", "Old menu", "", "", int64(1000+i))
	}
	a := askHistory(t, "q", "MENU", "open", "1")
	if len(a.Open) != 3 || a.Open[0].Key != "p-aaa222" || len(a.Tasks) != historyPage {
		t.Fatalf("%d done, open: %+v", len(a.Tasks), a.Open)
	}
	if x := a.Open[1]; !strings.Contains(x.Found, "deep in the text") || len(x.Text) > 310 {
		t.Errorf("found in the text: %+v", x)
	}
	if x := a.Open[2]; x.Found != "On the menu too?" {
		t.Errorf("found in the question: %+v", x)
	}
	if b := askHistory(t, "q", "menu", "open", "1", "after", a.Next); b.Open != nil || len(b.Tasks) != 5 {
		t.Errorf("second page: %d done, %d open", len(b.Tasks), len(b.Open))
	}
	if b := askHistory(t, "q", "menu"); b.Open != nil { // the history's own
		t.Errorf("not asked for: %+v", b.Open)
	}
}

// Thousands of tasks with long reports: a search has to keep up with typing.
func TestHistoryFast(t *testing.T) {
	emptyState(t)
	report := strings.Repeat("Проверил на телефоне, всё работает. ", 60)
	taskStore.Lock()
	loadTasks()
	for i := range 10000 { // not through files: that's the disk's time
		id := fmt.Sprint("t", i)
		taskStore.byID[id] = &storedTask{Todo: Todo{ID: id, Key: fmt.Sprintf("hgm-%06d", i), Title: "A task", Text: "text", Result: report, Done: int64(i + 1)}, Project: "hegemon", Status: stDone}
	}
	taskStore.Unlock()
	start := time.Now()
	askHistory(t, "q", "first one") // makes the texts
	first := time.Since(start)
	start = time.Now()
	if a := askHistory(t, "q", "телефоне работает"); len(a.Tasks) != historyPage {
		t.Error("not found")
	}
	again := time.Since(start)
	t.Logf("first %v, then %v", first, again)
	if again > time.Second {
		t.Errorf("a search took %v", again)
	}
}
