package main

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/chacha20poly1305"
)

// blobRelay stands in for the relay's file store; put leaves a file there as the phone does.
func blobRelay(t *testing.T) (put func(name, text string) fileIn) {
	var mu sync.Mutex
	blobs := map[string][]byte{}
	sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		id := filepath.Base(req.URL.Path)
		b, ok := blobs[id]
		if !ok {
			http.Error(w, "gone", 404)
		} else if req.Method == "DELETE" {
			delete(blobs, id)
		} else {
			w.Write(b)
		}
	}))
	t.Cleanup(sv.Close)
	cfg.Relay = "ws" + strings.TrimPrefix(sv.URL, "http")
	return func(name, text string) fileIn {
		key, nonce, id := make([]byte, 32), make([]byte, 12), make([]byte, 16)
		rand.Read(key)
		rand.Read(id)
		aead, _ := chacha20poly1305.New(key)
		f := fileIn{Blob: strings.ToLower(strings.TrimRight(base64.RawURLEncoding.EncodeToString(append(id, id...)), "="))[:32], Key: base64.StdEncoding.EncodeToString(key), Name: name, Size: int64(len(text))}
		mu.Lock()
		blobs[f.Blob] = aead.Seal(nonce, nonce, []byte(text), nil)
		mu.Unlock()
		return f
	}
}

// What's attached to an answer reaches the task's session in every state of the task: one that asks, one being
// done, a finished one, and one written to in its session.
func TestAnswerAttached(t *testing.T) {
	r := newAutoRig(t)
	put := blobRelay(t)
	pic := func(s string) []imageIn {
		return []imageIn{{Data: base64.StdEncoding.EncodeToString([]byte(s)), MediaType: "image/jpeg", Thumb: "dGh1bWI="}}
	}
	// check: the last message in its session has it all, the files can be read, the secret is the project's and only its ID is told.
	check := func(what, text, file, value string) {
		t.Helper()
		var it Item
		waitFor(t, what, func() bool { it = r.last("user"); return r.busy() && it.Text == text })
		if len(it.Images) != 1 || len(it.Files) != 1 || len(it.Secrets) != 1 {
			t.Fatalf("%s: %+v", what, it)
		}
		p := filepath.Join(filesDir(r.at().meta.ID), safeName(it.ID), it.Files[0].Name)
		if data, err := os.ReadFile(p); err != nil || string(data) != file {
			t.Fatalf("%s: the file: %q %v", what, data, err)
		}
		r.got(p)
		r.got(it.Secrets[0])
		s, err := findSecret(r.c.projectDir(), it.Secrets[0])
		if err != nil || s.Value != value || s.Folder != realPath(r.c.projectDir()) {
			t.Fatalf("%s: %+v %v", what, s, err)
		}
		if data, _ := os.ReadFile(r.sent); strings.Contains(string(data), value) {
			t.Fatalf("%s: the value was sent to Claude", what)
		}
	}
	event := func(id string) TaskEvent {
		var last TaskEvent
		for _, e := range r.todo(id).Events {
			if e.Kind == evAnswered {
				last = e
			}
		}
		return last
	}

	r.held("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")
	room := r.at().meta.ID

	// Being done: at once. The same request twice is one message, and one line of the history.
	body := map[string]any{"id": "A", "text": "look", "client_id": "m1", "images": pic("one"), "files": []fileIn{put("notes.txt", "first")}, "secrets": []string{"value-one-111"}}
	waitFor(t, "its session has begun", func() bool { return r.call("POST", "answerwith", body) == 200 }) // 409 until then
	for range 2 {
		if s := r.call("POST", "answerwith", body); s != 200 {
			t.Fatal(s)
		}
	}
	check("the one being done", "look", "first", "value-one-111")
	if e := event("A"); e.With.words() != "a picture, notes.txt, a secret" || len(allSecrets()) != 1 {
		t.Fatalf("%+v, %d secrets", e, len(allSecrets()))
	}

	// It asks: in its session, once it's its turn. Only a secret, without a word, is an answer too; a second one is added.
	r.add("B")
	r.report("blocked", "What's the token?")
	r.want("B|A!,B|true") // which holds it up meanwhile
	one := map[string]any{"id": "A", "client_id": "m2", "secrets": []string{"value-two-222"}, "files": []fileIn{put("notes.txt", "second")}}
	if s := r.call("POST", "answerwith", one); s != 200 {
		t.Fatal(s)
	}
	r.call("POST", "answerwith", map[string]any{"id": "A", "client_id": "m3", "text": "from Telegram", "images": pic("two")})
	if a := r.todo("A"); a.Skipped != "" || a.Answer != "from Telegram" || a.AnswerWith.words() != "a picture, notes.txt, a secret" {
		t.Fatalf("%+v", a)
	}
	r.report("done", "did B")
	r.want("A|A|true")
	if r.at().meta.ID != room {
		t.Fatal("not its session")
	}
	check("the answers", "from Telegram", "second", "value-two-222")
	waitFor(t, "nothing left of it", func() bool { return !r.todo("A").answered() })
	if _, err := os.Stat(answerPath("A")); !os.IsNotExist(err) {
		t.Fatal("the answer's attachments stay after it was passed on")
	}
	if len(allSecrets()) != 2 {
		t.Fatal(len(allSecrets()), "secrets")
	}

	// Done: something more, from the page and from its session.
	r.report("done", "did A")
	waitFor(t, "done", func() bool { return r.todo("A").Done > 0 })
	r.call("POST", "answerwith", map[string]any{"id": "A", "text": "and in blue", "client_id": "m4", "images": pic("three"), "files": []fileIn{put("blue.txt", "third")}, "secrets": []string{"value-three-333"}})
	check("a finished one", "and in blue", "third", "value-three-333")
	r.report("blocked", "Which blue?")
	waitFor(t, "a question", func() bool { return r.todo("A").Skipped != "" })
	status, resp := callAPI(rpcRequest{Method: "POST", Path: "/api/chats/" + room + "/messages", Body: mustJSON(map[string]any{"text": "this one", "client_id": "m5",
		"images": pic("four"), "files": []fileIn{put("sky.txt", "fourth")}, "secrets": []string{"value-four-444"}})})
	if status != 200 {
		t.Fatal(resp)
	}
	check("from its session", "this one", "fourth", "value-four-444")

	// Nothing at all is no answer, and what can't be fetched isn't taken.
	if r.call("POST", "answerwith", map[string]any{"id": "A"}) != 400 {
		t.Fatal("an empty answer")
	}
	if s := r.call("POST", "answerwith", map[string]any{"id": "A", "client_id": "m6", "files": []fileIn{{Blob: strings.Repeat("0", 32), Key: base64.StdEncoding.EncodeToString(make([]byte, 32)), Name: "x"}}, "secrets": []string{"value-five-555"}}); s != 502 || len(allSecrets()) != 4 {
		t.Fatal(s, len(allSecrets()))
	}
}

// An answer goes with the task itself into a session that doesn't have it: the files of one name are told apart, and
// the note says what is whose. Deleted before it went, it leaves no secret behind.
func TestAnswerWithTask(t *testing.T) {
	r := newAutoRig(t)
	put := blobRelay(t)
	r.held("C")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("C|C|true") // which holds them up
	r.call("POST", "todos", map[string]any{"text": "do A", "client_id": "A", "files": []fileIn{put("a.txt", "the task's")}})
	r.add("B")
	r.c.mu.Lock()
	for i := range r.c.todos {
		if !r.c.todos[i].Running {
			r.c.todos[i].Skipped = "Which?"
		}
	}
	r.c.mu.Unlock()
	r.call("POST", "answerwith", map[string]any{"id": "A", "text": "this", "files": []fileIn{put("a.txt", "the answer's")}})
	r.call("POST", "answerwith", map[string]any{"id": "B", "text": "that", "secrets": []string{"value-six-666"}})
	r.call("DELETE", "todos?todo=B", nil)
	if n := len(allSecrets()); n != 0 {
		t.Fatal(n, "secrets left")
	}
	r.report("done", "did C")
	waitFor(t, "the start", func() bool { return r.at() != r.c && r.busy() && r.last("user").Text == "do A\n\nthis" })
	it := r.last("user")
	if len(it.Files) != 2 || it.Files[0].Name != "a.txt" || it.Files[1].Name != "a 2.txt" {
		t.Fatalf("%+v", it.Files)
	}
	c := r.at()
	c.mu.Lock()
	again, _ := c.sentAgain(&it) // as after a restart
	c.mu.Unlock()
	for i, want := range []string{"the task's", "the answer's"} {
		if data, _ := os.ReadFile(again.paths[i]); string(data) != want {
			t.Fatalf("%s: %q", again.paths[i], data)
		}
	}
	r.got("With the answer came: a.txt.")
}

// Answered in the project's chat: what's attached to the user's message there goes along, once, to a task that asks, one
// being done and a finished one. The secret is the message's: it isn't kept twice or deleted with the task.
func TestAnswerFromChat(t *testing.T) {
	r := newAutoRig(t)
	put := blobRelay(t)
	write := func(id, name, value string) {
		t.Helper()
		if s := r.call("POST", "messages", map[string]any{"text": "here", "client_id": id, "files": []fileIn{put(name, "in "+name)}, "secrets": []string{value},
			"images": []imageIn{{Data: base64.StdEncoding.EncodeToString([]byte(id)), MediaType: "image/jpeg", Thumb: "dGh1bWI="}}}); s != 200 {
			t.Fatal(s)
		}
	}
	answer := func(id, text, with string) {
		t.Helper()
		out, err := r.taskCmd(localRequest{To: "answer", Key: r.todo(id).Key, Text: text})
		if err != nil || strings.Contains(out, "attached (") != (with != "") || !strings.Contains(out, with) {
			t.Fatal(out, err)
		}
	}
	// check: the message with this text in the task's session, and what came with it.
	check := func(id, text, name string) {
		t.Helper()
		var it Item
		waitFor(t, text, func() bool {
			room := getChat(r.todo(id).Room)
			if room == nil {
				return false
			}
			it = lastOf(room, "user")
			return it.Text == text
		})
		if name == "" {
			if len(it.Images)+len(it.Files)+len(it.Secrets) != 0 {
				t.Fatalf("again: %+v", it)
			}
			return
		}
		if len(it.Images) != 1 || len(it.Files) != 1 || len(it.Secrets) != 1 {
			t.Fatalf("%s: %+v", text, it)
		}
		p := filepath.Join(filesDir(r.todo(id).Room), safeName(it.ID), name)
		if data, err := os.ReadFile(p); err != nil || string(data) != "in "+name {
			t.Fatalf("%q %v", data, err)
		}
		if _, err := findSecret(r.c.projectDir(), it.Secrets[0]); err != nil {
			t.Fatal(err)
		}
		r.got(p)
		r.got(it.Secrets[0])
	}

	r.held("A")
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A|true")

	// Being done.
	write("m1", "one.txt", "value-one-111")
	answer("A", "look", "a picture, one.txt, a secret")
	check("A", "look", "one.txt")
	answer("A", "and this", "")
	check("A", "and this", "")
	r.lineIn(r.c, turnDone)

	// It asks.
	r.lineIn(getChat(r.todo("A").Room), turnDone)
	r.reportIn("A", "blocked", "Which?")
	waitFor(t, "a question", func() bool { return r.todo("A").Skipped != "" })
	write("m2", "two.txt", "value-two-222")
	answer("A", "that one", "two.txt")
	r.lineIn(r.c, turnDone)
	check("A", "that one", "two.txt")

	// Done.
	r.reportIn("A", "done", "did A")
	waitFor(t, "done", func() bool { return r.todo("A").Done > 0 })
	write("m3", "three.txt", "value-three-333")
	answer("A", "more", "three.txt")
	r.lineIn(r.c, turnDone)
	check("A", "more", "three.txt")

	// Deleted before the answer went: the secret stays with the chat's message.
	r.add("B")
	r.c.mu.Lock()
	r.c.todos[r.c.todoAt("B")].Skipped = "Which?"
	r.c.mu.Unlock()
	write("m4", "four.txt", "value-four-444")
	answer("B", "this", "four.txt")
	if b := r.todo("B"); b.AnswerWith.words() != "a picture, four.txt, a secret" {
		t.Fatalf("%+v", b)
	}
	if s := r.call("DELETE", "todos?todo=B", nil); s != 200 || len(allSecrets()) != 4 {
		t.Fatal(s, len(allSecrets()))
	}
}

// A chat that knows the rules on changing tasks hears of what goes with an answer once, an older one with those rules.
func TestAnswerNote(t *testing.T) {
	r := newAutoRig(t)
	for rev, want := range map[int]bool{editRev - 1: false, editRev: true, answerRev - 1: true, answerRev: false} {
		r.c.mu.Lock()
		r.c.meta.Started, r.c.meta.PromptRev = true, rev
		notes := strings.Join(r.c.taskNotes(), "\n")
		r.c.mu.Unlock()
		if strings.Contains(notes, answerNote) != want {
			t.Errorf("%d: %s", rev, notes)
		}
	}
}
