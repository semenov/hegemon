package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func chatsOf(project string) (out []*Chat) {
	for _, c := range allChats() {
		c.mu.Lock()
		if c.meta.Project == project {
			out = append(out, c)
		}
		c.mu.Unlock()
	}
	return out
}

// Whoever is first, and by whatever way: one chat, with all that was said and asked for in it.
func TestOneChatOfMany(t *testing.T) {
	topicRig(t)
	a := addChat("aaaaaaaa-2222-4333-8444-555555555501", "one")
	topic := newTopic(t, map[string]any{"text": "talk", "client_id": "t1"})
	ways := []func(string) error{
		func(n string) error { // twice the same request: the answer was lost
			body, _ := json.Marshal(map[string]any{"project": "two", "text": "said " + n, "client_id": "p" + n[:len(n)-1]})
			if status, resp := createChat(body); status != 200 {
				return fmt.Errorf("%d %v", status, resp)
			}
			return nil
		},
		func(n string) error {
			_, err := handoffTask(a, localRequest{To: "two", Text: "said " + n})
			return err
		},
		func(n string) error {
			_, err := topic.passOn(localRequest{To: "two", Text: "said " + n})
			return err
		},
		func(n string) error {
			_, err := a.giveTask(localRequest{Project: "two", Title: "task " + n, Text: "said " + n, above: &fromPlanning{}})
			return err
		},
		func(n string) error {
			_, err := sendCommand(localRequest{To: "two", From: "way " + n, Text: "said " + n, ID: n})
			return err
		},
		func(n string) error {
			_, err := openProject("two")
			return err
		},
	}
	var all sync.WaitGroup
	begin := make(chan struct{})
	for w, way := range ways {
		for i := range 4 {
			all.Go(func() {
				<-begin
				if err := way(fmt.Sprintf("%d%d", w, i)); err != nil {
					t.Errorf("way %d: %v", w, err)
				}
			})
		}
	}
	close(begin)
	all.Wait()
	list := chatsOf("two")
	if len(list) != 1 {
		t.Fatalf("%d chats", len(list))
	}
	c := list[0]
	c.mu.Lock()
	defer c.mu.Unlock()
	said := map[string]int{}
	for it := range c.backward() {
		if it.Kind == "user" {
			said[it.ID]++
		}
	}
	// 1 of the app's, sent 4 times; 4 handed over, 4 from the topic, 4 of programs.
	if said["u-p0"] != 1 || len(said) < 9 || len(c.todos) < 4 {
		t.Fatalf("%d messages, %d tasks: %v", len(said), len(c.todos), said)
	}
}

func TestChatThatIsThere(t *testing.T) {
	focusSetup(t)
	c := addChat("aaaaaaaa-2222-4333-8444-555555555502", "one")
	c.meta.Model, c.meta.Effort = "sonnet", "low"
	setFolder("one", func(s *folderState) { s.Archived = true })
	status, resp := createChat([]byte(`{"project":"one","text":"hi","client_id":"x1","model":"opus","effort":"high"}`))
	if s, ok := resp.(wireRow); status != 200 || !ok || s.ID != c.meta.ID {
		t.Fatal(status, resp)
	}
	c.mu.Lock()
	if c.meta.Model != "sonnet" || c.meta.Effort != "low" || c.meta.Archived || c.find("u-x1") == nil {
		t.Fatal(c.meta.Model, c.meta.Effort, c.meta.Archived)
	}
	c.mu.Unlock()
	if _, err := os.Stat(filepath.Join(cfg.ProjectsDir, "TWO")); err == nil { // a disk that takes them for the same
		if x, err := openProject("TWO"); err != nil || x.meta.Project != "two" {
			t.Fatal("a project by its name in capitals", err)
		}
	}
}

// Renamed or deleted at that very moment: no chat is left behind for a folder that's gone, and none has two.
func TestOneChatWhileItMoves(t *testing.T) {
	focusSetup(t)
	for i := range 12 {
		name := fmt.Sprintf("p%d", i)
		os.MkdirAll(filepath.Join(cfg.ProjectsDir, name), 0o755)
		var all sync.WaitGroup
		all.Go(func() { openProject(name) })
		all.Go(func() { openProject(name) })
		all.Go(func() { renameProject(name, []byte(`{"name":"`+name+`-new"}`)) })
		all.Wait()
		if n := len(chatsOf(name)) + len(chatsOf(name+"-new")); n > 1 || len(chatsOf(name)) > 0 && !isDir(filepath.Join(cfg.ProjectsDir, name)) {
			t.Fatalf("%s: %d chats", name, n)
		}
	}
	c, err := openProject("one")
	if err != nil {
		t.Fatal(err)
	}
	if status, resp := deleteChat(c.meta.ID, false); status != 200 {
		t.Fatal(resp)
	}
	if status, _ := c.send(messageIn{Text: "late"}); status != 404 {
		t.Fatal("a deleted chat took a message:", status)
	}
	if d, err := openProject("one"); err != nil || d == c {
		t.Fatal("no new chat after it", err)
	}
}

// Two on the disk from before: the later one has the tasks, the other can be read among the topics, after another start too.
func TestTwoChatsAtStart(t *testing.T) {
	topicRig(t)
	now := time.Now()
	old := makeChat(ChatMeta{Project: "one", Title: "First"}, "sonnet")
	late := makeChat(ChatMeta{Project: "one", Title: "Second"}, "sonnet")
	room := newUUID()
	old.mu.Lock()
	old.put(&Item{ID: "u-1", Kind: "user", Text: "said in the first", State: "sent"})
	old.todos = []Todo{{ID: "t1", Text: "a", Title: "a", Room: room, Created: 1}, {ID: "t2", Text: "b", Title: "b", Created: 2}}
	old.saveTasks()
	old.setAuto(func(a *Auto) { a.Jobs = []Job{{Task: "t1", Copy: 3, Sent: true}} })
	old.meta.News = []TaskNews{{}}
	old.meta.TaskRules = "careful"
	old.meta.Updated = now.Add(-time.Hour)
	old.writeLocked()
	old.mu.Unlock()
	late.mu.Lock()
	late.put(&Item{ID: "u-2", Kind: "user", Text: "said in the second", State: "sent"})
	late.meta.Updated = now
	late.writeLocked()
	late.mu.Unlock()
	r := newChat(ChatMeta{ID: room, Of: old.meta.ID, Task: "t1", Project: "one"})
	r.mu.Lock()
	r.writeLocked()
	r.mu.Unlock()
	endChat(r)
	addLink(Link{ID: "l1", Kind: linkAsk, Sent: true, Created: now.UnixMilli(), From: LinkSide{Chat: "elsewhere", Task: "z"}, To: LinkSide{Chat: old.meta.ID, Project: "one"}})

	start := func() (*Chat, *Chat) {
		t.Helper()
		for _, c := range everyChat() {
			endChat(c)
		}
		chatsMu.Lock()
		chats, rooms, topics, topicRows = map[string]*Chat{}, map[string]*Chat{}, map[string]*Chat{}, map[string]topicRow{}
		chatsMu.Unlock()
		was := ownsState
		ownsState = true
		defer func() { ownsState = was }()
		loadChats()
		list := chatsOf("one")
		if len(list) != 1 || list[0].meta.ID != late.meta.ID {
			t.Fatalf("%d chats", len(list))
		}
		x := getChat(old.meta.ID)
		if x == nil || !x.isTopic() || x.find("u-1") == nil || len(x.todos)+len(x.auto().Jobs) > 0 || x.meta.Title != "one: First" || !isDir(x.projectDir()) {
			t.Fatalf("the other one: %+v", x)
		}
		if isFile(filepath.Join(chatsDir(), old.meta.ID+".json")) || !isFile(filepath.Join(topicsDir(), old.meta.ID+".json")) {
			t.Fatal("it lies elsewhere")
		}
		return list[0], x
	}
	before, _ := os.ReadFile(filepath.Join(chatsDir(), old.meta.ID+".json"))
	c, _ := start()
	if len(c.todos) != 2 || c.todos[0].Holds != 3 || c.meta.TaskRules != "careful" || len(c.meta.News) != 1 || getChat(room).meta.Of != c.meta.ID {
		t.Fatalf("what it took over: %+v", c.meta)
	}
	if l := linksWhere(func(*Link) bool { return true })[0]; l.To.Chat != c.meta.ID || l.Sent {
		t.Fatalf("the question to it: %+v", l)
	}
	notices := func(c *Chat) int {
		return len(slices.Collect(func(yield func(*Item) bool) {
			for _, it := range c.items {
				if it.Kind == "notice" && strings.Contains(it.Text, "second chat") && !yield(it) {
					return
				}
			}
		}))
	}
	c, x := start()
	if notices(c) != 1 || notices(x) != 1 {
		t.Fatal("told", notices(c), notices(x))
	}
	// The server ended between saving it as a topic and removing the old file.
	os.WriteFile(filepath.Join(chatsDir(), old.meta.ID+".json"), before, 0o600)
	c, _ = start()
	if notices(c) != 1 {
		t.Fatal("set apart once more")
	}
}

// A long chat's old part goes along to the topics.
func TestSecondChatWithPages(t *testing.T) {
	topicRig(t)
	x := longChat(t, 3000, ChatMeta{ID: "aaaaaaaa-2222-4333-8444-555555555503", Project: "one", TurnCosts: true})
	inList(t, x)
	if makePages(t, x) == 0 {
		t.Fatal("no pages")
	}
	first := x.find("i00008")
	c := addChat("aaaaaaaa-2222-4333-8444-555555555504", "one")
	if err := c.setApart(x); err != nil {
		t.Fatal(err)
	}
	if there(filepath.Join(chatsDir(), x.meta.ID)) {
		t.Fatal("its pages lie in the old place too")
	}
	d := readAgain(t, topicsDir(), x.meta.ID)
	if it := d.find("i00008"); first == nil || it == nil || it.Text != first.Text || itemsText(d) != itemsText(x) {
		t.Fatal("the old part is lost")
	}
}
