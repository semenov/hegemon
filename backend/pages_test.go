package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// longChat is a saved chat of n items, days old: every tenth is a message, then an answer, commands and a turn that cost 1.
func longChat(t *testing.T, n int, meta ChatMeta) *Chat {
	t.Helper()
	was := pageSize
	pageSize = 1 << 17
	t.Cleanup(func() { pageSize = was })
	c := newChat(meta)
	at := time.Now().Add(-48 * time.Hour).Truncate(time.Millisecond)
	for i := range n {
		it := &Item{ID: fmt.Sprintf("i%05d", i), TS: at.Add(time.Duration(i) * time.Second)}
		switch i % 10 {
		case 0:
			it.Kind, it.State, it.Text = "user", "sent", fmt.Sprint("message ", i)
		case 8:
			it.Kind, it.Text = "text", fmt.Sprintf("answer %d, see [a file](notes-%d.md)", i, i)
		case 9:
			it.Kind, it.CostUSD = "turn", 1
		default:
			it.Kind, it.Tool, it.State, it.Input = "tool", "Bash", "done", json.RawMessage(fmt.Sprintf(`{"command":"run <%d> & more"}`, i))
			it.Result = strings.Repeat(fmt.Sprintf("line %d of the output\u2028\n", i), 25)
		}
		c.items = append(c.items, it)
		c.index[it.ID] = len(c.items) - 1
	}
	c.tallySession()
	c.lastUse = at
	t.Cleanup(func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.saveTimer != nil {
			c.saveTimer.Stop()
		}
	})
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.writeLocked(); err != nil {
		t.Fatal(err)
	}
	return c
}

func makePages(t *testing.T, c *Chat) (n int) {
	t.Helper()
	for {
		made, err := c.makePage()
		if err != nil {
			t.Fatal(err)
		}
		if !made {
			return n
		}
		n++
	}
}

func itemsText(c *Chat) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return string(mustJSON(c.whole()))
}

// readAgain is the chat as the next start reads it.
func readAgain(t *testing.T, dir, id string) *Chat {
	t.Helper()
	s, err := readChat(filepath.Join(dir, id+".json"))
	if err != nil {
		t.Fatal(err)
	}
	c := newChat(s.Meta)
	c.restore(c.takePages(dir, s.Items))
	return c
}

func inList(t *testing.T, c *Chat) {
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	t.Cleanup(func() {
		chatsMu.Lock()
		delete(chats, c.meta.ID)
		chatsMu.Unlock()
	})
}

func TestPages(t *testing.T) {
	emptyState(t)
	c := longChat(t, 3000, ChatMeta{ID: "long-1", Project: "p", TurnCosts: true})
	before, cost, turns, since := itemsText(c), c.meta.SessionCost, c.meta.SessionTurns, c.meta.SessionSince
	if n := makePages(t, c); n < 3 || len(c.items) > 1000 || len(c.items) < keepItems {
		t.Fatalf("%d pages, %d items left", n, len(c.items))
	}
	if itemsText(c) != before {
		t.Fatal("the chat isn't the same")
	}
	d := readAgain(t, chatsDir(), "long-1")
	if itemsText(d) != before || len(d.items) != len(c.items) {
		t.Fatal("read again, the chat isn't the same")
	}
	for _, x := range []*Chat{c, d} {
		x.tallySession()
		if x.meta.SessionCost != cost || x.meta.SessionTurns != turns || x.meta.SessionSince != since {
			t.Fatalf("the session's cost: %v %v %v, was %v %v %v", x.meta.SessionCost, x.meta.SessionTurns, x.meta.SessionSince, cost, turns, since)
		}
	}
	if it := d.find("i00008"); it == nil || !strings.HasPrefix(it.Text, "answer 8") || d.item("i00008") != nil || d.find("nothing") != nil {
		t.Fatal("find")
	}
	// What's in a page doesn't come in twice.
	d.mu.Lock()
	n := len(d.items)
	d.put(&Item{ID: "i00008", Kind: "text", Text: "again"})
	d.mu.Unlock()
	if len(d.items) != n {
		t.Fatal("an item from a page was put at the end")
	}

	// The app gets all of it, piece by piece, as if there were no pages.
	inList(t, d)
	var snap struct {
		Items   []*wireItem
		Earlier int
	}
	d.mu.Lock()
	json.Unmarshal(d.snapshot(), &snap)
	d.mu.Unlock()
	got, left := snap.Items, snap.Earlier
	for calls := 0; left > 0; calls++ {
		status, resp := earlierItems("long-1", got[0].ID, true)
		m, _ := resp.(map[string]any)
		if status != 200 || calls > 20 {
			t.Fatal(status, resp)
		}
		more := m["items"].([]*wireItem)
		if len(more) == 0 {
			t.Fatal("nothing came, and there's more")
		}
		got, left = append(slices.Clone(more), got...), m["earlier"].(int)
		had := 0
		for _, it := range got {
			if it.Parent == "" && (it.Kind == "user" || it.Kind == "text") {
				had++
			}
		}
		if want := 600 - had; left != want {
			t.Fatalf("%d messages left, not %d", left, want)
		}
	}
	c.mu.Lock()
	whole := c.whole()
	c.mu.Unlock()
	if string(mustJSON(got)) != string(wireJSON(whole)) {
		t.Fatal("the app has something else")
	}
	if _, resp := sendFile("long-1", "i00018", "elsewhere.md"); !strings.Contains(string(mustJSON(resp)), "isn't linked") {
		t.Fatal(resp)
	}
}

// The parts that need the whole conversation get it.
func TestPagesWholeConversation(t *testing.T) {
	emptyState(t)
	c := longChat(t, 3000, ChatMeta{ID: "long-2", Project: "p"})
	c.mu.Lock()
	want := c.conversation("")
	data, _ := os.ReadFile(filepath.Join(filesDir("long-2"), "conversation.md"))
	c.mu.Unlock()
	makePages(t, c)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conversation("") != want {
		t.Fatal("the handoff differs")
	}
	if now, _ := os.ReadFile(filepath.Join(filesDir("long-2"), "conversation.md")); len(data) == 0 || string(now) != string(data) {
		t.Fatal("the conversation's file differs")
	}
	if items, active := c.sessionItems([]string{"long-2"}); len(items) != 3000 || !active {
		t.Fatal(len(items), active)
	}
	c.items, c.index = nil, map[string]int{} // nothing at the end
	if c.lastRequest() == "" || c.lastMessage() == nil || !c.talkedIn() {
		t.Fatal("the last message is in a page")
	}
}

// What may still change stays in memory, and so does what's new.
func TestPagesLeaveWhatGoesOn(t *testing.T) {
	emptyState(t)
	c := longChat(t, 3000, ChatMeta{ID: "long-3", Project: "p"})
	c.items[5].State = "running"
	if c.toPage() != 0 {
		t.Fatal("a running command would go into a page")
	}
	c.items[5].State = "done"
	c.setStatus("working", "")
	if made, _ := c.makePage(); made {
		t.Fatal("a page while it works")
	}
	c.setStatus("idle", "")
	for _, it := range c.items {
		it.TS = time.Now()
	}
	if c.toPage() != 0 {
		t.Fatal("what's new would go into a page")
	}
}

// Ended at any point, or put back from an old copy, the chat has all its items, once.
func TestPagesCrash(t *testing.T) {
	emptyState(t)
	c := longChat(t, 3000, ChatMeta{ID: "long-4", Project: "p"})
	path := filepath.Join(chatsDir(), "long-4.json")
	old, _ := os.ReadFile(path)
	before := itemsText(c)
	for range 3 {
		was, _ := os.ReadFile(path)
		if made, err := c.makePage(); !made || err != nil {
			t.Fatal(made, err)
		}
		now, _ := os.ReadFile(path)
		os.WriteFile(path, was, 0o600) // the page is there, and the .json is from before it
		if itemsText(readAgain(t, chatsDir(), "long-4")) != before {
			t.Fatal("ended after the page was written: not the same")
		}
		os.WriteFile(path, now, 0o600)
	}
	os.WriteFile(pagePath(chatsDir(), "long-4", 4)+".new", []byte("half"), 0o600)
	if itemsText(readAgain(t, chatsDir(), "long-4")) != before {
		t.Fatal("half a page counts")
	}
	os.WriteFile(path, old, 0o600)
	os.Remove(tailPath(path))
	if itemsText(readAgain(t, chatsDir(), "long-4")) != before {
		t.Fatal("with the .json of an old copy: not the same")
	}
}

// A page that's damaged or gone comes back from the copy; with none, its place says so, and the rest is there.
func TestPagesDamaged(t *testing.T) {
	emptyState(t)
	c := longChat(t, 3000, ChatMeta{ID: "long-5", Project: "p"})
	before := itemsText(c)
	makePages(t, c)
	if err := c.foldTail(); err != nil {
		t.Fatal(err)
	}
	b, err := makeBackup("2026-12-24")
	if err != nil {
		t.Fatal(err)
	}
	path := pagePath(chatsDir(), "long-5", 2)
	good, _ := os.ReadFile(path)
	bad := slices.Clone(good)
	bad[len(bad)/2] ^= 0xff
	for _, spoil := range []func(){func() { os.Remove(path) }, func() { os.WriteFile(path, bad, 0o600) }, func() { os.WriteFile(path, good[:40], 0o600) }} {
		spoil()
		if itemsText(readAgain(t, chatsDir(), "long-5")) != before {
			t.Fatal("not back from the copy")
		}
	}
	// The last one gone: the chat knows how many there were.
	last := pagePath(chatsDir(), "long-5", len(c.pages))
	os.Remove(last)
	if itemsText(readAgain(t, chatsDir(), "long-5")) != before {
		t.Fatal("the last page isn't back")
	}
	os.RemoveAll(b.dir)
	os.WriteFile(path, bad, 0o600)
	d := readAgain(t, chatsDir(), "long-5")
	d.mu.Lock()
	all := d.whole()
	d.mu.Unlock()
	if i := slices.IndexFunc(all, func(it *Item) bool { return it.ID == "n-page-2" }); i < 1 || len(all) != 3000-c.pages[1].Count+1 {
		t.Fatal("the lost page's place: ", i, len(all))
	}
	inList(t, d)
	if status, resp := earlierItems("long-5", "n-page-2", true); status != 200 || len(resp.(map[string]any)["items"].([]*wireItem)) != c.pages[0].Count {
		t.Fatal("what's before the lost page can't be had", status)
	}
	if now, _ := os.ReadFile(path); string(now) != string(bad) {
		t.Fatal("the damaged file isn't left as it is")
	}
}

// The copy links pages it has, and everything comes back from it. An older server's way back is whole.
func TestPagesCopyAndWayBack(t *testing.T) {
	emptyState(t)
	c := longChat(t, 3000, ChatMeta{ID: "long-6", Project: "p"})
	before := itemsText(c)
	makePages(t, c)
	c.foldTail()
	one, err := makeBackup("2026-12-23")
	if err != nil {
		t.Fatal(err)
	}
	two, err := makeBackup("2026-12-24")
	if err != nil {
		t.Fatal(err)
	}
	rel := filepath.Join("chats", "long-6", "0001.page")
	a, _ := os.Stat(filepath.Join(one.dir, rel))
	b, _ := os.Stat(filepath.Join(two.dir, rel))
	if a == nil || b == nil || !os.SameFile(a, b) {
		t.Fatal("a page is copied anew")
	}
	os.RemoveAll(chatsDir())
	for _, what := range []string{"chats", "long-6"} {
		files, err := two.pick(what)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := two.restore(files); err != nil {
			t.Fatal(err)
		}
		if itemsText(readAgain(t, chatsDir(), "long-6")) != before {
			t.Fatal("restored, it's not the same")
		}
		os.RemoveAll(filepath.Join(stateDir, "chats"))
		time.Sleep(1100 * time.Millisecond) // what was there goes to a folder named after the second
	}
	files, _ := two.pick("chats")
	two.restore(files)
	aside := filepath.Join(stateDir, "pages-aside")
	if n, err := unpageAll(aside); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	s, err := readChatFile(filepath.Join(chatsDir(), "long-6.json"))
	if err != nil || string(mustJSON(s.Items)) != before || s.Meta.Pages != 0 {
		t.Fatal("the .json isn't whole", err)
	}
	if isDir(filepath.Join(chatsDir(), "long-6")) || !isFile(filepath.Join(aside, rel)) {
		t.Fatal("the pages aren't kept aside")
	}
	if itemsText(readAgain(t, chatsDir(), "long-6")) != before {
		t.Fatal("whole again, it's not the same")
	}
}

func TestPagesOfDeletedChat(t *testing.T) {
	emptyState(t)
	c := longChat(t, 3000, ChatMeta{ID: "long-7", Project: "p"})
	before := itemsText(c)
	makePages(t, c)
	inList(t, c)
	if status, resp := deleteChat("long-7", false); status != 200 {
		t.Fatal(resp)
	}
	if isDir(filepath.Join(chatsDir(), "long-7")) || isFile(filepath.Join(chatsDir(), "long-7.json")) || itemsText(c) != before {
		t.Fatal("not moved")
	}
	if itemsText(readAgain(t, deletedDir(), "long-7")) != before {
		t.Fatal("deleted, it isn't whole")
	}
	// The server ended between moving the pages and removing the chat.
	data, _ := os.ReadFile(filepath.Join(deletedDir(), "long-7.json"))
	os.WriteFile(filepath.Join(chatsDir(), "long-7.json"), data, 0o600)
	if itemsText(readAgain(t, chatsDir(), "long-7")) != before {
		t.Fatal("half deleted, it isn't whole")
	}
}

func TestRoomLeavesMemory(t *testing.T) {
	emptyState(t)
	r := longChat(t, 3000, ChatMeta{ID: "room-1", Of: "chat-1", Project: "p"})
	before := itemsText(r)
	chatsMu.Lock()
	rooms["room-1"] = r
	chatsMu.Unlock()
	t.Cleanup(func() {
		chatsMu.Lock()
		delete(rooms, "room-1")
		chatsMu.Unlock()
	})
	r.seq = 70
	here := func() bool { chatsMu.Lock(); defer chatsMu.Unlock(); return rooms["room-1"] != nil }
	sub, err := subscribeChat("room-1", 0, false, true, func([]byte) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	r.lastUse, r.asked = old, old
	if restRoom(r) || !here() {
		t.Fatal("somebody looks at it")
	}
	sub.stop()
	if r.asked = time.Now(); restRoom(r) {
		t.Fatal("somebody has just got it")
	}
	r.asked = old
	if r.setStatus("working", ""); restRoom(r) {
		t.Fatal("it works")
	}
	r.setStatus("idle", "")
	restOnce()
	if here() || !r.released {
		t.Fatal("it's still there")
	}
	seq := r.seq
	again := getChat("room-1")
	if again == r || again.seq != seq || itemsText(again) != before || len(again.pages) == 0 {
		t.Fatal("it isn't back as it was")
	}
	// Something that held on to the old one: what it says isn't lost.
	r.mu.Lock()
	r.put(&Item{ID: "late", Kind: "text", Text: "late"})
	r.mu.Unlock()
	for range 100 {
		again.mu.Lock()
		ok := again.item("late") != nil
		again.mu.Unlock()
		if ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	again.mu.Lock()
	if again.item("late") == nil || len(again.items) != len(r.items) {
		t.Fatal("a late word is lost")
	}
	again.lastUse, again.asked = old, old
	again.mu.Unlock()
	if !restRoom(again) {
		t.Fatal("it stays")
	}
	again.mu.Lock()
	again.put(&Item{ID: "later", Kind: "text", Text: "later"})
	again.mu.Unlock()
	if !here() || again.released {
		t.Fatal("changed after it left, it isn't back")
	}
	again.mu.Lock()
	again.writeLocked()
	again.mu.Unlock()
	if s, _ := readChat(filepath.Join(roomsDir(), "room-1.json")); s.Items[len(s.Items)-1].ID != "later" {
		t.Fatal("not saved")
	}
}

// Whoever comes back gets the tasks as they are, though the events don't keep the lists.
func TestTodosAfterReturn(t *testing.T) {
	c := testChat(t, "todos-back")
	inList(t, c)
	c.mu.Lock()
	c.put(&Item{ID: "a", Kind: "text", Text: "a"})
	c.todos = []Todo{{ID: "t1", Text: "one"}}
	c.emitTodos()
	c.todos = append(c.todos, Todo{ID: "t2", Text: "two"})
	c.emitTodos()
	if ev := c.ring[len(c.ring)-1]; ev.Todos != nil {
		t.Fatal("the event keeps the lists")
	}
	c.mu.Unlock()
	s, err := subscribeChat("todos-back", firstSeq+1, false, true, func([]byte) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	defer s.stop()
	n := 0
	for _, ev := range s.pending {
		if ev.Op == "todos" {
			if n++; ev.Todos == nil || len(*ev.Todos) != 2 {
				t.Fatal("not the tasks as they are")
			}
		}
	}
	if n != 1 {
		t.Fatal(n, "events of the tasks")
	}
}
