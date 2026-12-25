package main

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// The history of finished tasks (the user, Dec 24: how to show them when there are hundreds and thousands):
// all of them by day, the older ones as the app scrolls to them, with a search. The app's list has only the latest.

// historyPage is how many tasks go at once; the app asks for more on its way down.
const historyPage = 40

// doneTask is a finished task with its project as the app shows it.
type doneTask struct {
	*storedTask
	name string
	chat string // the project's; none if that's deleted
}

// doneTasks is the finished tasks that match a search, all if it's empty, in no order. Not those of a project
// in the Trash: the main screen has none of them. The tasks are only to read: the store puts
// a new one in place of one that changed (writeTask).
func doneTasks(q string) []doneTask {
	type project struct{ name, chat string }
	projects := map[string]project{}
	for _, c := range allChats() {
		c.mu.Lock()
		if !c.isRoom() {
			projects[c.folderKey()] = project{c.name(), c.meta.ID}
		}
		c.mu.Unlock()
	}
	var out []doneTask
	taskStore.Lock()
	loadTasks()
	for _, t := range taskStore.byID {
		if t.Status != stDone || t.Done == 0 || strings.HasPrefix(t.Project, "trash/") {
			continue
		}
		p, ok := projects[t.Project]
		if !ok { // its chat was deleted
			p.name = path.Base(t.Project)
			if t.Project == "" {
				p.name = planningName
			}
		}
		out = append(out, doneTask{t, p.name, p.chat})
	}
	taskStore.Unlock()
	if words := searchWords(q); len(words) > 0 {
		out = findTasks(out, words)
	}
	return out
}

// plainText is a text as the search compares it.
func plainText(s string) string { return strings.ReplaceAll(strings.ToLower(s), "ё", "е") }

func searchWords(q string) []string {
	return strings.Fields(strings.ReplaceAll(plainText(q), "\u2011", "-")) // a key is shown with that hyphen
}

// searchTexts keeps what's searched in each task: making it for thousands took most of a search.
var searchTexts struct {
	sync.Mutex
	of map[*storedTask]string
}

// findTasks is those that have every word in the title, text, report or key.
func findTasks(tasks []doneTask, words []string) []doneTask {
	searchTexts.Lock()
	defer searchTexts.Unlock()
	if len(searchTexts.of) > 2*len(tasks)+100 { // of tasks since changed or deleted
		searchTexts.of = nil
	}
	if searchTexts.of == nil {
		searchTexts.of = make(map[*storedTask]string, len(tasks))
	}
	out := []doneTask{}
	for _, t := range tasks {
		text, ok := searchTexts.of[t.storedTask]
		if !ok {
			text = plainText(t.Key + "\n" + t.Title + "\n" + t.Text + "\n" + t.Result)
			searchTexts.of[t.storedTask] = text
		}
		if hasWords(text, words) {
			out = append(out, t)
		}
	}
	return out
}

func hasWords(text string, words []string) bool {
	return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(text, w) })
}

// foundOpen is the tasks not done yet that a search finds, in allTasks' order: for the search on the screen of
// all the tasks. By the whole texts, which the app has only clipped.
func foundOpen(q, project string) []historyRow {
	words, out := searchWords(q), []historyRow{}
	if len(words) == 0 {
		return out
	}
	for _, c := range allChats() {
		c.mu.Lock()
		name := c.name()
		if project == "" || name == project {
			for _, t := range c.todoList() {
				if hasWords(plainText(t.Key+"\n"+t.Title+"\n"+t.Text+"\n"+t.Skipped), words) {
					out = append(out, historyRow{TaskRow{Todo: c.withDoer(t).short(), Chat: c.meta.ID, Project: name}, foundIn(t, words)})
				}
			}
		}
		c.mu.Unlock()
	}
	slices.SortStableFunc(out, func(a, b historyRow) int { return byProject(a.TaskRow, b.TaskRow) })
	return out
}

// historyRow is a task in the history.
type historyRow struct {
	TaskRow
	Found string `json:"found,omitempty"` // where a search found it, if not in what its card shows first
}

// taskHistory: GET /api/tasks/history?q=&project=&before=&after=&open=1: finished tasks, the latest first, a page of
// them. project is the shown name; before (unix ms) leaves out the later ones; after is the last page's "next".
// open: the first page of a search has those not done yet too, all of them, apart.
func taskHistory(q, project, before, after string, open bool) (int, any) {
	order := func(a, b doneTask) int { return cmp.Or(cmp.Compare(b.Done, a.Done), strings.Compare(a.Key, b.Key)) }
	from, _ := strconv.ParseInt(before, 10, 64)
	var last *doneTask
	if at, key, ok := strings.Cut(after, "."); ok {
		ms, err := strconv.ParseInt(at, 10, 64)
		if err != nil {
			return 400, errBody("bad path")
		}
		last = &doneTask{storedTask: &storedTask{Todo: Todo{Done: ms, Key: key}}}
	}
	var tasks []doneTask
	for _, t := range doneTasks(q) {
		if project != "" && t.name != project || from > 0 && t.Done >= from || last != nil && order(t, *last) <= 0 {
			continue
		}
		tasks = append(tasks, t)
	}
	slices.SortFunc(tasks, order)
	words, rows, next := searchWords(q), []historyRow{}, ""
	for i, t := range tasks {
		if i == historyPage {
			next = fmt.Sprintf("%d.%s", tasks[i-1].Done, tasks[i-1].Key)
			break
		}
		rows = append(rows, historyRow{TaskRow{Todo: t.short(), Chat: t.chat, Project: t.name}, foundIn(t.Todo, words)})
	}
	out := map[string]any{"tasks": rows, "next": next}
	if open && after == "" {
		out["open"] = foundOpen(q, project)
	}
	return 200, out
}

// foundIn is a piece of the task's text or report around what was searched for, "" if the title or key has it all.
func foundIn(t Todo, words []string) string {
	head := plainText(t.Key + "\n" + t.Title)
	if t.Title == "" {
		head += "\n" + plainText(clip(t.Text, 120)) // the card shows its beginning as the title
	}
	for _, w := range words {
		if strings.Contains(head, w) {
			continue
		}
		for _, s := range []string{t.Result, t.Skipped, t.Text} {
			if p := around(s, w); p != "" {
				return p
			}
		}
	}
	return ""
}

// around is a line's worth of s around the word, which is as searchWords has it.
func around(s, word string) string {
	// By characters, not bytes: lowercase may take another number of them.
	r := []rune(s)
	low := make([]rune, len(r))
	for i, c := range r {
		if low[i] = unicode.ToLower(c); low[i] == 'ё' {
			low[i] = 'е'
		}
	}
	text := string(low)
	b := strings.Index(text, word)
	if b < 0 {
		return ""
	}
	at := utf8.RuneCountInString(text[:b])
	from, to := max(0, at-30), min(len(r), at+110)
	for from > 0 && from < at && !unicode.IsSpace(r[from-1]) { // whole words
		from++
	}
	out := strings.Join(strings.Fields(string(r[from:to])), " ")
	if from > 0 {
		out = "…" + out
	}
	if to < len(r) {
		out += "…"
	}
	return out
}
