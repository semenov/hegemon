package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// fakeSteno speaks its protocol: a word per 0.5 s of audio, "." at the end. The handler `on` may
// do something else with a message: true ends the connection there.
type fakeSteno struct {
	mu       sync.Mutex
	pcm      map[string][]byte // by session
	hellos   []map[string]any
	auth     string
	dropped  bool
	on       func(f *fakeSteno, c *websocket.Conn, have int, conn int) bool
	forgets  bool // sessions, as after a restart
	sessions int
}

func startFakeSteno(t *testing.T) *fakeSteno {
	emptyState(t)
	f := &fakeSteno{pcm: map[string][]byte{}}
	sv := httptest.NewServer(http.HandlerFunc(f.serve))
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "steno.key"), []byte("steno_test\n"), 0o600)
	by, url := conf().Dictation, stenoURL
	cfg.Dictation, stenoURL, cfg.KeepDictations = "", "ws"+strings.TrimPrefix(sv.URL, "http"), true
	t.Setenv("LUNOKOD_CONFIG", filepath.Join(dir, "config.json"))
	t.Cleanup(func() { sv.Close(); cfg.Dictation, stenoURL, cfg.KeepDictations = by, url, false })
	return f
}

func (f *fakeSteno) serve(w http.ResponseWriter, r *http.Request) {
	if f.auth = r.Header.Get("Authorization"); f.auth != "Bearer steno_test" {
		w.WriteHeader(401)
		return
	}
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(1 << 20)
	say := func(v any) {
		b, _ := json.Marshal(v)
		c.Write(context.Background(), websocket.MessageText, b)
	}
	_, b, _ := c.Read(context.Background())
	var h map[string]any
	json.Unmarshal(b, &h)
	f.mu.Lock()
	f.hellos = append(f.hellos, h)
	conn := len(f.hellos)
	id, _ := h["session"].(string)
	if id != "" && f.forgets {
		f.forgets = false
		f.mu.Unlock()
		say(map[string]any{"error": "This recording has ended", "code": "gone"})
		return
	}
	if id == "" {
		f.sessions++
		id = strings.Repeat("s", f.sessions)
	}
	have := len(f.pcm[id])
	f.mu.Unlock()
	say(map[string]any{"session": id, "have": have})
	text := func(n int) string { return strings.TrimSpace(strings.Repeat(" слово", n/(bytesPerSec/2))) }
	if have > 0 { // the text so far comes at once, as from the real one
		say(map[string]any{"text": text(have)})
	}
	told := have
	for {
		kind, b, err := c.Read(context.Background())
		if err != nil {
			return
		}
		f.mu.Lock()
		if kind == websocket.MessageBinary {
			f.pcm[id] = append(f.pcm[id], b...)
			have = len(f.pcm[id])
		}
		f.mu.Unlock()
		if f.on != nil && f.on(f, c, have, conn) {
			return
		}
		if kind == websocket.MessageBinary {
			if have-told >= 256<<10 {
				told = have
				say(map[string]any{"have": have})
			}
			say(map[string]any{"text": text(have)})
			continue
		}
		var m struct{ End, Drop bool }
		json.Unmarshal(b, &m)
		if m.Drop {
			f.mu.Lock()
			f.dropped = true
			f.mu.Unlock()
			return
		}
		say(map[string]any{"text": text(have) + ".", "final": true})
	}
}

func stenoWait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("never: " + what)
		}
	}
}

func beginDictation(t *testing.T) (string, *dictation) {
	_, b := startDictation(nil)
	id := b.(map[string]string)["id"]
	dictMu.Lock()
	defer dictMu.Unlock()
	return id, dictations[id]
}

func TestSteno(t *testing.T) {
	f := startFakeSteno(t)
	cfg.DictationGate = -55
	defer func() { cfg.DictationGate = 0 }()
	id, _ := beginDictation(t)
	h := bytesPerSec / 2
	pcm := tone(50*h, 3000) // more than may be on the way at once
	piece(t, id, 0, pcm[:h], false)
	stenoWait(t, "a word while speaking", func() bool { return piece(t, id, h, nil, false) == "слово" })
	if got := piece(t, id, h, pcm[h:], true); got != strings.TrimSpace(strings.Repeat(" слово", 50))+"." {
		t.Fatalf("final %q", got)
	}
	if string(f.pcm["s"]) != string(pcm) || f.hellos[0]["gate_db"] != -55.0 {
		t.Fatalf("%d bytes of %d, %v", len(f.pcm["s"]), len(pcm), f.hellos)
	}
	if r, _ := kept(t); r.Engine != "gigaam" || r.Model != gigaModel || r.Error != "" {
		t.Fatalf("kept %+v", r)
	}
}

// A lost connection: the same session goes on. steno restarted: a new one hears it all, and the text
// shown doesn't shrink meanwhile. together: the last two pieces before the end go as one message, as
// happens on a busy Mac; the connection is lost with all of it there, and nothing is left to send.
func TestStenoLost(t *testing.T) {
	for n := range 4 {
		forgets, together := n&1 != 0, n&2 != 0
		f := startFakeSteno(t)
		h := bytesPerSec / 2
		f.on = func(f *fakeSteno, c *websocket.Conn, have, conn int) bool {
			if conn == 1 && have >= 4*h {
				f.mu.Lock()
				f.forgets = forgets
				f.mu.Unlock()
				return true
			}
			return false
		}
		id, d := beginDictation(t)
		pcm := tone(6*h, 3000)
		shown := 0
		for i := range 5 {
			from := i * h
			if together && i == 3 {
				continue
			} else if together && i == 4 {
				from = 3 * h
			}
			piece(t, id, from, pcm[from:(i+1)*h], false)
			stenoWait(t, "the next word", func() bool {
				n := len(piece(t, id, (i+1)*h, nil, false))
				if n < shown {
					t.Fatalf("shown text shrank from %d to %d", shown, n)
				}
				shown = n
				return strings.Count(piece(t, id, (i+1)*h, nil, false), "слово") == i+1 || i == 3
			})
		}
		if got := piece(t, id, 5*h, pcm[5*h:], true); strings.Count(got, "слово") != 6 || !strings.HasSuffix(got, ".") {
			t.Fatalf("final %q", got)
		}
		if d.liveErr != "" {
			t.Fatal(d.liveErr)
		}
		last := strings.Repeat("s", f.sessions)
		if want := map[bool]int{false: 1, true: 2}[forgets]; f.sessions != want || string(f.pcm[last]) != string(pcm) {
			t.Fatalf("%d sessions, %d bytes", f.sessions, len(f.pcm[last]))
		}
		os.RemoveAll(dictationsDir())
	}
}

// Whisper goes on when steno fails, doesn't know the key, or isn't there.
func TestStenoFails(t *testing.T) {
	for _, how := range []string{"engine", "key", "absent"} {
		f := startFakeSteno(t)
		switch how {
		case "engine":
			f.on = func(f *fakeSteno, c *websocket.Conn, have, conn int) bool {
				c.Write(context.Background(), websocket.MessageText, []byte(`{"text":"слово"}`))
				c.Write(context.Background(), websocket.MessageText, []byte(`{"text":"слово","error":"Recognition failed","code":"engine"}`))
				return true
			}
		case "key":
			os.WriteFile(filepath.Join(filepath.Dir(configPath()), "steno.key"), []byte("steno_other"), 0o600)
		case "absent":
			stenoURL = "ws://127.0.0.1:1/"
		}
		id, d := beginDictation(t)
		h := bytesPerSec / 2
		d.mu.Lock() // as a piece does, without starting the real Whisper
		d.pcm = tone(h, 3000)
		d.received(0, h)
		d.mu.Unlock()
		stenoWait(t, how+": handed over", func() bool { d.mu.Lock(); defer d.mu.Unlock(); return d.live == nil })
		stopDictation(id)
		r, _ := kept(t)
		if r.Engine != "whisper" || r.Error == "" || how == "engine" && r.LiveText != "слово" || strings.Contains(r.Error, "steno_") {
			t.Fatalf("%s: kept %+v", how, r)
		}
		os.RemoveAll(dictationsDir())
	}
}

func TestStenoDrop(t *testing.T) {
	f := startFakeSteno(t)
	id, _ := beginDictation(t)
	piece(t, id, 0, tone(bytesPerSec/2, 3000), false)
	stenoWait(t, "a word", func() bool { return piece(t, id, bytesPerSec/2, nil, false) == "слово" })
	stopDictation(id)
	stenoWait(t, "the drop", func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.dropped })
}

// Nobody has asked for the recordings to be kept: it's recognized and forgotten.
func TestDictationNotKept(t *testing.T) {
	f := startFakeSteno(t)
	cfg.KeepDictations = false
	id, _ := beginDictation(t)
	piece(t, id, 0, tone(bytesPerSec/2, 3000), false)
	stenoWait(t, "a word", func() bool { return piece(t, id, bytesPerSec/2, nil, false) == "слово" })
	piece(t, id, bytesPerSec/2, nil, true)
	id, _ = beginDictation(t)
	piece(t, id, 0, tone(bytesPerSec/2, 3000), false)
	stenoWait(t, "the second one is under way", func() bool { // else it reads the settings while the test's end puts them back
		f.mu.Lock()
		defer f.mu.Unlock()
		return len(f.hellos) == 2
	})
	stopDictation(id) // dropped
	if _, err := os.Stat(dictationsDir()); err == nil {
		t.Fatal("something was written down")
	}
}
