package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
)

// The examples in protocol/ (its README): what this server sends, for the tests of every app. All in them is invented. The tests here hold them to
// what the code makes now; after a change on purpose: WRITE_EXAMPLES=1 ../tools/go.sh test -count=1 -run TestExample . and a look at the diff.

const examplesDir = "../protocol/"

// example compares one with its file, or writes that.
func example(t *testing.T, name string, v any) {
	t.Helper()
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	var same any // in one order, the keys of raw parts too
	json.Unmarshal(mustJSON(v), &same)
	if err := e.Encode(same); err != nil {
		t.Fatal(err)
	}
	path := examplesDir + name + ".json"
	if os.Getenv("WRITE_EXAMPLES") != "" {
		if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	was, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(was, b.Bytes()) {
		a, now := strings.Split(string(was), "\n"), strings.Split(b.String(), "\n")
		for i := range min(len(a), len(now)) {
			if a[i] != now[i] {
				t.Fatalf("%s, line %d: now %s\nwas %s\nOn purpose? Then WRITE_EXAMPLES=1", path, i+1, now[i], a[i])
			}
		}
		t.Fatalf("%s has another length. On purpose? Then WRITE_EXAMPLES=1", path)
	}
}

const exampleMac = "0123456789abcdef0123456789abcdef"

func bytes32(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func TestExampleCrypto(t *testing.T) {
	priv := func(b byte) *ecdh.PrivateKey {
		k, err := ecdh.X25519().NewPrivateKey(bytes32(b))
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	h := hex.EncodeToString
	mac, macEph, device, deviceEph := priv(1), priv(2), priv(3), priv(4)
	key, eph := device.PublicKey().Bytes(), deviceEph.PublicKey().Bytes()
	c, err := deriveChannel(mac, macEph, key, eph)
	if err != nil {
		t.Fatal(err)
	}
	proof := hmac.New(sha256.New, bytes32(5))
	proof.Write([]byte("hangar-pair-v1"))
	proof.Write(key)
	proof.Write(eph)

	// The device's own first message, and two of the computer's: a short one, as it is, and a long one, packed.
	nonce := make([]byte, 12)
	asks := `{"id":1,"method":"GET","path":"/api/version"}`
	binary.BigEndian.PutUint64(nonce[4:], 0)
	fromDevice := c.recv.Seal(bytes.Clone(nonce), nonce, append([]byte{0}, asks...), nil)
	if plain, err := c.open(fromDevice); err != nil || string(plain[1:]) != asks {
		t.Fatal(string(plain), err)
	}
	short := `{"id":1,"status":200,"body":{"ok":true}}`
	long := `{"id":2,"status":200,"body":{"text":"` + strings.Repeat("Привет, мир 👋🏽. ", 60) + `"}}`
	// Packed bytes may differ with another version of Go, so they're kept, and only have to open.
	var had struct {
		Messages []struct{ Plain string }
	}
	if b, err := os.ReadFile(examplesDir + "crypto.json"); err == nil {
		json.Unmarshal(b, &had)
	}
	packed := packMessage([]byte(long))
	if os.Getenv("WRITE_EXAMPLES") == "" && len(had.Messages) == 3 {
		packed, _ = hex.DecodeString(had.Messages[2].Plain)
	}
	if text, err := unpackMessage(packed); packed[0] != 1 || err != nil || string(text) != long {
		t.Fatal("the packed message says something else:", err)
	}
	plain := append([]byte{0}, short...)
	message := func(from string, n int, plain, sealed []byte, text string) any {
		return map[string]any{"from": from, "number": n, "plain": h(plain), "sealed": h(sealed), "text": text}
	}
	messages := []any{message("device", 0, append([]byte{0}, asks...), fromDevice, asks), message("computer", 0, plain, c.seal(plain), short), message("computer", 1, packed, c.seal(packed), long)}

	// A notification; its nonce is random in life.
	mk, err := pushKey(&identity{DHKey: bytes32(1)}, key)
	if err != nil {
		t.Fatal(err)
	}
	note := `{"body":"Готово: сайт открывается","chat":"chat-1","entry":"q-1","task":"","title":"Garden"}`
	aead, _ := chacha20poly1305.New(mk)
	copy(nonce, bytes32(6))
	box := aead.Seal(bytes.Clone(nonce), nonce, []byte(note), []byte(exampleMac))
	made, err := pushBox(mk, exampleMac, pushNote{Title: "Garden", Body: "Готово: сайт открывается", Chat: "chat-1", Entry: "q-1"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := aead.Open(nil, made[:12], made[12:], []byte(exampleMac)); err != nil || string(got) != note {
		t.Fatalf("a notification says %s, %v", got, err)
	}

	// The digits.
	share := deviceShare("052937", "481", exampleMac, scalar(7))
	macShare, run, err := beginCode(pendingPairing{Room: "481", Digits: "052937"}, exampleMac, share, scalar(9))
	if err != nil {
		t.Fatal(err)
	}
	example(t, "crypto", map[string]any{
		"about": "All bytes in hex. Private keys are made up; the public ones follow from them.",
		"handshake": map[string]any{
			"device_private": h(device.Bytes()), "device_key": h(key), "device_eph_private": h(deviceEph.Bytes()), "device_eph": h(eph),
			"computer_key": h(mac.PublicKey().Bytes()), "computer_eph": h(macEph.PublicKey().Bytes()),
			"pair_secret": h(bytes32(5)), "pair_proof": h(proof.Sum(nil)),
		},
		"messages":     messages,
		"notification": map[string]any{"computer_id": exampleMac, "key": h(mk), "box": base64.StdEncoding.EncodeToString(box), "text": note},
		"digits": map[string]any{"typed": "481 052 937", "computer_id": exampleMac, "device_private": h(bytes32(7)), "device_share": h(share),
			"computer_share": h(macShare), "device_proof": h(run.keys.deviceProof()), "link_key": h(run.keys.box)},
	})
}

// ---- messages ----

var exampleTime = time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)

func exampleItems() []*Item {
	n := 0
	it := func(x Item) *Item {
		n++
		x.TS = exampleTime.Add(time.Duration(n) * time.Minute)
		return &x
	}
	raw := func(s string) json.RawMessage { return json.RawMessage(s) }
	ask := "u-" + askItem + "1"
	return []*Item{
		it(Item{ID: "u-1", Kind: "user", State: "sent", Text: "Почини калитку, вот фото", Files: []FileRef{{"plan.txt", 1200}}, Images: []string{"/9j/4AAQ"}}),
		it(Item{ID: "h-1", Kind: "thinking", State: "done", Text: "The hinge first.", DurationMS: 1200}),
		it(Item{ID: "c-1", Kind: "tool", State: "done", Tool: "Bash", ToolID: "tool-1", Input: raw(`{"command":"ls garden","description":"Look at the garden"}`), Result: "gate.txt"}),
		it(Item{ID: "c-2", Kind: "tool", State: "running", Tool: "Task", ToolID: "tool-2", Input: raw(`{"description":"Look for hinges","prompt":"Find one"}`), Bg: &Background{Task: "bg-1", Type: "agent", Status: "running"}}),
		it(Item{ID: "c-3", Kind: "tool", State: "done", Tool: "Read", ToolID: "tool-3", Parent: "tool-2", Input: raw(`{"file_path":"hinges.txt"}`), Result: "one"}),
		it(Item{ID: "t-1", Kind: "text", State: "done", Text: "## Калитка\n\nОна **закрывается**.\n\nПокрасить её сегодня?\n\n- → Да, сегодня\n- → Нет, потом"}),
		it(Item{ID: "end-1", Kind: "turn", DurationMS: 65000, CostUSD: 0.12}),
		it(Item{ID: "f-1", Kind: "fresh", Session: "session-2", Turns: 1, CostUSD: 0.12}),
		it(Item{ID: ask, Kind: "user", State: "sent", From: askedFrom + "hgm-aaaaaa of Shed", Text: "Is the ladder free?", By: &Author{Kind: "task", Name: "Shed", Key: "hgm-aaaaaa"}}),
		it(Item{ID: "c-4", Kind: "tool", State: "done", Tool: "Bash", ToolID: "tool-4", Input: raw(`{"command":"cat ladder.txt"}`), Result: "free"}),
		it(Item{ID: "t-2", Kind: "text", State: "done", Text: "It is."}),
		it(Item{ID: "end-2", Kind: "turn", DurationMS: 3000, About: ask}),
		it(Item{ID: "u-" + newsPrefix + "1", Kind: "user", State: "sent", From: "News of the tasks", Text: "The task is done.", News: []NewsLine{{What: "done", Key: "hgm-bbbbbb", Title: "Water the beds"}}}),
		it(Item{ID: "c-5", Kind: "tool", State: "done", Tool: "Bash", ToolID: "tool-5", Input: raw(`{"command":"date"}`), Result: "Sunday"}),
		it(Item{ID: "end-3", Kind: "turn", DurationMS: 2000}),
		it(Item{ID: "u-2", Kind: "user", State: "sent", From: "Moved from Shed", Text: "Oil the hinge.", By: &Author{Kind: "project", Name: "Shed"}}),
		it(Item{ID: "k-1", Kind: "task", Todo: &Todo{ID: "todo-new", Key: "hgm-cccccc", Text: "Oil the hinge", Created: 1772355000000, Auto: true, Model: "haiku"}}),
		it(Item{ID: "n-1", Kind: "notice", State: "important", Text: "The computer has little room on its disk."}),
		it(Item{ID: "x-1", Kind: "compact", Auto: true, Summary: "The gate closes."}),
		it(Item{ID: "end-4", Kind: "turn", Error: "You've hit your limit. Buy more at https://shop.example/limits", Limit: true, Until: 1772370000, GoesOn: 1772370060}),
		it(Item{ID: "u-3", Kind: "user", State: "sent", From: fromRestart, Text: "Go on."}),
		it(Item{ID: "a-1", Kind: "ask", State: "answered", Tool: "AskUserQuestion", ToolID: "tool-6", RequestID: "request-1", Answer: "Green",
			Input: raw(`{"questions":[{"question":"Which paint?","header":"Paint","multiSelect":false,"options":[{"label":"Green","description":"As the fence"},{"label":"White"}]}]}`)}),
		it(Item{ID: "a-2", Kind: "ask", State: "pending", Tool: "Bash", ToolID: "tool-7", RequestID: "request-2", Input: raw(`{"command":"rm old-paint.txt","description":"Throw the old paint away"}`)}),
		it(Item{ID: "z-1", Kind: "hologram", State: "done", Text: "Of a **kind** no app knows."}),
		it(Item{ID: "u-4", Kind: "user", State: "queued", Text: "And the lock?"}),
	}
}

func exampleTodos() (open, done []Todo) {
	at := exampleTime.UnixMilli()
	todo := func(t Todo) Todo { t.Created, t.Text = at, t.Title+", with all that belongs to it"; return t }
	return []Todo{
		todo(Todo{ID: "todo-run", Key: "hgm-dddddd", Title: "Paint the gate", Auto: true, Model: "haiku", Running: true, Room: "room-1", Events: []TaskEvent{{At: at, Kind: evStep, Text: "The first coat is on"}}}),
		todo(Todo{ID: "todo-ask", Key: "hgm-eeeeee", Title: "Buy a lock", Auto: true, Model: cxPrefix + "gpt-6-luna", Sent: true, Skipped: "There are two in the shop.\n\nTake the brass one?", Replies: []string{"Yes, brass", "No, steel"}}),
		todo(Todo{ID: "todo-fail", Key: "hgm-ffffff", Title: "Order sand", Auto: true, Model: "haiku", Sent: true, Skipped: "The shop didn't answer.", Failed: true}),
		todo(Todo{ID: "todo-wait", Key: "hgm-gggggg", Title: "Hang the gate", Auto: true, Model: "haiku", Sent: true}),
		todo(Todo{ID: "todo-new", Key: "hgm-cccccc", Title: "Oil the hinge", Model: "haiku", ReadOnly: true}),
	}, []Todo{
		todo(Todo{ID: "todo-done", Key: "hgm-bbbbbb", Title: "Water the beds", Auto: true, Model: goUsual, Done: at + 60000, Result: "All **five** are wet."}),
		todo(Todo{ID: "todo-off", Key: "hgm-hhhhhh", Title: "Dig a pond", Auto: true, Model: "haiku", Done: at + 120000, Cancelled: true, Result: "No room for it."}),
	}
}

// exampleIDs: the projects' IDs in the examples, the same each time.
func exampleIDs(t *testing.T) {
	set := func(m map[string]string) {
		projectIDs.Lock()
		defer projectIDs.Unlock()
		projectIDs.dir, projectIDs.byKey, projectIDs.lost, projectIDs.unsaved = stateDir, m, false, false
	}
	set(map[string]string{"Garden": "p-gardengardengar2", "Shed": "p-shedshedshedshe2"})
	t.Cleanup(func() { set(nil) })
}

func exampleChat(t *testing.T) *Chat {
	exampleIDs(t)
	emptyState(t)
	c := newChat(ChatMeta{ID: "chat-1", Project: "Garden", Title: "Garden", Created: exampleTime, Updated: exampleTime.Add(time.Hour), Model: "haiku", ModelID: "claude-haiku-5-5",
		ContextTokens: 42000, ContextWindow: 200000, SessionCost: 0.12, SessionTurns: 1, SessionSince: exampleTime.Unix(),
		Auto: &Auto{AtOnce: 2, Jobs: []Job{{Task: "todo-run"}}}})
	c.meta.Auto.settle()
	for _, it := range exampleItems() {
		c.index[it.ID] = len(c.items)
		c.items = append(c.items, it)
	}
	c.todos, c.doneTodos = exampleTodos()
	c.seq = 1000
	start := exampleTime.Add(20 * time.Minute)
	c.state = ChatState{Status: "waiting", Activity: "Waiting for you", ActivityRu: "Ждёт вас", Since: start, TurnStart: &start, Running: true, Queued: 1,
		Background: []BgTask{{Task: "bg-1", Type: "agent", Description: "Look for hinges"}}}
	return c
}

// exampleShows is what an app shows of a chat, by docs/protocol.md alone (Item, Whose words): the rows in their order and what each is, what's in
// the cards, how the tasks stand. Worked out from the message, not from the server's own state.
func exampleShows(t *testing.T, snap []byte) any {
	var m struct {
		Items     []map[string]any
		Todos     []map[string]any
		DoneTodos []map[string]any `json:"done_todos"`
	}
	if err := json.Unmarshal(snap, &m); err != nil {
		t.Fatal(err)
	}
	rows, cards, asks, tasks := []any{}, map[string][]any{}, map[string]any{}, map[string]any{}
	for _, it := range m.Items {
		if card, _ := it["fold"].(string); card != "" {
			cards[card] = append(cards[card], it["id"])
			continue
		}
		if it["parent"] != nil {
			continue
		}
		as := it["kind"]
		if as == "user" {
			as = it["role"]
		}
		rows = append(rows, map[string]any{"id": it["id"], "as": as})
		if it["replies"] != nil {
			text, tail := it["text"].(string), it["tail"].(string)
			if !strings.HasSuffix(text, tail) {
				t.Fatalf("%q doesn't end with %q", text, tail)
			}
			asks[it["id"].(string)] = map[string]any{"rest": strings.TrimSpace(strings.TrimSuffix(text, tail)), "question": it["question"], "replies": it["replies"]}
		}
	}
	for _, x := range append(m.Todos, m.DoneTodos...) {
		task := map[string]any{"stage": x["stage"], "engine": x["engine"]}
		if x["question"] != nil {
			task["question"] = x["question"]
		}
		tasks[x["id"].(string)] = task
	}
	return map[string]any{"rows": rows, "cards": cards, "asks": asks, "tasks": tasks}
}

func TestExampleChat(t *testing.T) {
	c := exampleChat(t)
	c.mu.Lock()
	defer c.mu.Unlock()
	// Whole, also what's from before a new session, which a snapshot leaves on the computer.
	data := mustJSON(map[string]any{"t": "snap", "chat": c.meta.ID, "seq": c.seq, "items": wireItems(c.items, c.items), "state": c.stateCopy(), "meta": c.metaForApp().wire(),
		"todos": wireTodos(c.todoList()), "done_todos": wireTodos(c.doneList()), "earlier": 12})
	var real, here map[string]json.RawMessage
	json.Unmarshal(c.snapshot(), &real)
	json.Unmarshal(data, &here)
	for k := range real {
		if here[k] == nil {
			t.Errorf("a snapshot has %s, the example hasn't", k)
		}
	}
	if len(real) != len(here) {
		t.Error("the example has what a snapshot hasn't")
	}
	example(t, "chat", map[string]any{"about": "A chat whole, the first message after SUB /chats/<id>, and what an app shows of it.", "message": json.RawMessage(data), "shows": exampleShows(t, data)})

	// What follows it.
	s := newSubscriber("chat-1", nil)
	s.chat, s.changes = c, true
	s.whole()
	put := func(it Item) Event { return Event{Op: "put", Item: &it} }
	ts := exampleTime.Add(40 * time.Minute)
	c.todos[4].Go = true
	open, done := c.todoList(), c.doneList()
	meta := c.metaForApp()
	meta.Title = "The garden"
	evs := []Event{
		put(Item{ID: "a-2", Kind: "ask", State: "allowed", Tool: "Bash", ToolID: "tool-7", RequestID: "request-2", Input: json.RawMessage(`{"command":"rm old-paint.txt"}`), TS: ts}),
		put(Item{ID: "t-3", Kind: "text", State: "streaming", Text: "The old", TS: ts}),
		{Op: "append", ID: "t-3", Field: "text", S: " paint is gone."},
		{Op: "del", ID: "u-4"},
		{Op: "todos", Todos: &open, DoneTodos: &done},
		{Op: "state", State: &ChatState{Status: "idle", Since: ts, Running: true}},
		{Op: "meta", Meta: &meta},
	}
	for i := range evs {
		evs[i].Seq = c.seq + int64(i) + 1
	}
	example(t, "events", map[string]any{"about": "What follows chat.json: a changed item, a new one that grows, one gone, a change in the tasks, the state, the chat itself. An event of an unknown op is passed over.",
		"message": json.RawMessage(strings.Replace(string(s.chatNews(evs)), `"events":[`, `"events":[{"op":"sing","seq":1000,"s":"la"},`, 1)),
		"shows":   map[string]any{"last_seq": evs[len(evs)-1].Seq, "changed": map[string]any{"a-2": "allowed"}, "texts": map[string]any{"t-3": "The old paint is gone."}, "gone": []string{"u-4"}, "go": []string{"todo-new"}, "status": "idle", "title": "The garden"}})
}

func TestExampleList(t *testing.T) {
	c := exampleChat(t)
	open, _ := exampleTodos()
	row := func(c *Chat) wireRow { return c.summary().wire() }
	c.mu.Lock()
	garden := row(c)
	garden.Preview = "Покрасить её сегодня?"
	c.mu.Unlock()
	shed := wireRow{wireMeta: ChatMeta{ID: "chat-2", Project: "Shed", Title: "Shed", Created: exampleTime, Updated: exampleTime, Engine: engineCodex, Model: cxPrefix + "gpt-6-luna"}.wire(), Status: "idle", Preview: "It's dry.", Unread: true}
	topic := wireRow{wireMeta: ChatMeta{ID: "chat-3", Project: "topic/moss", Title: "Moss", Created: exampleTime, Updated: exampleTime, TopicOf: "Garden"}.wire(), Status: "idle"}
	tasks := []wireTask{}
	for _, x := range open {
		tasks = append(tasks, TaskRow{Todo: x.short(), Chat: c.meta.ID, Project: "Garden"}.wire())
	}
	entry := Entry{ID: "q-1", Kind: "task", Need: needDecide, At: exampleTime.UnixMilli(), Chat: "chat-1", Project: "Garden", Task: "todo-ask", Key: "hgm-eeeeee", Title: "Buy a lock",
		Question: "Take the brass one?", Replies: []string{"Yes, brass", "No, steel"}, By: Author{Kind: "agent", Engine: engineCodex},
		Brief: &Brief{Happened: "There are two locks in the shop.", Kind: needDecide, Need: "Choose one", Then: "I buy it"}}
	list := func(chats []wireRow, tasks []wireTask) *listState {
		return &listState{chats: rowsOf(chats, func(s wireRow) string { return s.ID }), tasks: rowsOf(tasks, func(t wireTask) string { return t.Chat + "/" + t.ID }),
			topics: rowsOf([]wireRow{topic}, func(s wireRow) string { return s.ID }),
			rest: map[string]string{"settings": `{"model":"haiku","push_done":true,"stay_awake":true}`, "sleep": string(mustJSON(sleepState{Laptop: true})), "start": string(mustJSON(startsOn{Model: "haiku"}.wire())), "system": `"mac"`, "models": `"m1"`, "projects": `"p1"`,
				"older_topics": "0", "dictation": "false", "inbox": string(mustJSON(map[string]any{"open": []Entry{entry}, "history": 0}))}}
	}
	numbered := func(msg []byte, l *listState, from, rev int64) json.RawMessage { // they're counted over all apps
		var m map[string]any
		json.Unmarshal(msg, &m)
		m["rev"] = rev
		if from > 0 {
			m["from"] = from
		}
		return mustJSON(m)
	}
	was := list([]wireRow{garden, shed}, tasks)
	example(t, "list", map[string]any{"about": "The list whole, the first message after SUB /chats. The rest of its keys (limits, agents…) may be there or not.",
		"message": numbered(was.whole(), was, 0, 7), "shows": map[string]any{"chats": []string{"chat-1", "chat-2"}, "tasks": []string{"todo-run", "todo-ask", "todo-fail", "todo-wait", "todo-new"}, "inbox": []string{"q-1"}}})
	shed.Unread = false
	now := list([]wireRow{shed, garden}, append(tasks[1:2:2], tasks[3:]...))
	now.rest["older_topics"] = "3"
	example(t, "list_change", map[string]any{"about": "What follows list.json: a changed row that went up, two tasks gone, one key of the rest. What isn't there is as it was.",
		"message": numbered(now.since(was), now, 7, 8), "shows": map[string]any{"chats": []string{"chat-2", "chat-1"}, "tasks": []string{"todo-ask", "todo-wait", "todo-new"}, "older_topics": 3}})
}

func TestExampleAnswers(t *testing.T) {
	emptyState(t)
	_, missing := callAPI(rpcRequest{Method: "GET", Path: "/api/chats/none/earlier?before=x"})
	example(t, "answers", map[string]any{"about": "Answers to requests, by their id: one with a body, one that went wrong. Show `error` as it is, go by `code` where there is one.", "messages": []any{
		rpcResponse{ID: 1, Status: 200, Body: mustJSON(versionInfo{API: 16, Name: "Workbench", System: "mac", Waiting: 2, Unread: 1, Working: 1, AppAPI: 1, Can: serverCan})},
		rpcResponse{ID: 2, Status: 404, Body: mustJSON(missing)},
	}})
}
