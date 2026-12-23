package main

import (
	"os"
	"strings"
	"testing"
)

func TestCleanTodoTitle(t *testing.T) {
	for in, want := range map[string]string{
		"Export a chat as PDF":        "Export a chat as PDF",
		" «Клавиатура на iPad».\nпот": "Клавиатура на iPad",
		"\"Fix the README.\"":         "Fix the README",
		strings.Repeat("a", 81):       "",
	} {
		if got := cleanTodoTitle(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestTodoTitles(t *testing.T) {
	focusSetup(t)
	was := askTodoTitle
	defer func() { askTodoTitle = was }()
	asked := make(chan string, 10)
	answer := make(chan string)
	askTodoTitle = func(text string) (string, float64, error) {
		asked <- text
		return <-answer, 0, nil
	}
	c := addChat("aaaaaaaa-2222-4333-8444-555555555555", "one")
	title := func() string {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.todos[len(c.todos)-1].Title
	}
	long, other := strings.Repeat("long ", 20)+"one", strings.Repeat("other ", 20)+"one"
	addTodo(c.meta.ID, mustJSON(map[string]string{"text": "short", "client_id": "S"}))
	addTodo(c.meta.ID, mustJSON(map[string]string{"text": long, "client_id": "L"}))
	if got := <-asked; got != long {
		t.Fatalf("asked about %q", got)
	}
	// Changed before its title came: that one is for the old text.
	editTodo(c.meta.ID, mustJSON(map[string]string{"id": "L", "text": other}))
	<-asked
	answer <- "A title"
	answer <- "A title"
	waitFor(t, "the title", func() bool { return title() == "A title" })
	// A short text needs none.
	editTodo(c.meta.ID, mustJSON(map[string]string{"id": "L", "text": "short too"}))
	if title() != "" || len(asked) != 0 {
		t.Fatalf("%q", title())
	}
}

// TOWER_NAME_LIVE=1 go test -run TestTodoTitleLive -v asks DeepSeek for a few titles.
func TestTodoTitleLive(t *testing.T) {
	if os.Getenv("TOWER_NAME_LIVE") == "" {
		t.Skip("TOWER_NAME_LIVE=1")
	}
	for _, m := range []string{
		"Ещё мысль, может, таскам надо давать тайтлы и показывать их в списках, типа просто через дипси как делать, их делать через дипсик.",
		"Слушай, а почему когда я открываю поиск и потом возвращаюсь назад, список прыгает куда-то вверх, посмотри пожалуйста, это раздражает",
		"Look into why the push notifications come twice sometimes when both the phone and the iPad are on, I think it began last week",
		"Какая вообще сейчас погода в Берлине и можешь ли ты мне ответить на этот вопрос прямо сейчас, пожалуйста?",
	} {
		answer, cost, err := askTodoTitle(m)
		t.Logf("%q ($%.6f, %v) ← %s", cleanTodoTitle(answer), cost, err, clip(m, 60))
	}
}
