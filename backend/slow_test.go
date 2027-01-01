package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// The way to the relay is stuck, with a big message to one phone in it: what comes from the phones is still read, that one's
// and the others', a new one's handshake too.
func TestSlowUplink(t *testing.T) {
	hold := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err == nil {
			<-hold // reads nothing
			c.CloseNow()
		}
	}))
	defer srv.Close()
	defer close(hold)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	m := &macMux{conn: conn, ctx: ctx, chans: map[uint32]*phoneChannel{}}
	static, _ := newEphemeral()
	eph, _ := newEphemeral()
	phone, _ := newEphemeral()
	sc, err := deriveChannel(static, eph, phone.PublicKey().Bytes(), phone.PublicKey().Bytes())
	if err != nil {
		t.Fatal(err)
	}
	theirs := *sc
	theirs.send, theirs.recv = sc.recv, sc.send
	m.handle(1, frameOpen, nil)
	m.handle(2, frameOpen, nil)
	pc := m.chans[1]
	pc.sc, pc.phoneKey = sc, phone.PublicKey().Bytes()

	big := make([]byte, frameMost-sealAdds)
	rand.Read(big)
	sent := make(chan error, 1)
	go func() {
		for range 10 {
			if err := m.send(1, pc, "chat", big); err != nil {
				sent <- err
				return
			}
		}
		sent <- nil
	}()
	time.Sleep(300 * time.Millisecond)
	select {
	case err := <-sent:
		t.Fatal("it isn't stuck: ", err)
	default:
	}
	done := make(chan struct{})
	go func() {
		m.handle(1, frameData, theirs.seal([]byte("not a request"))) // the same phone's
		m.handle(2, frameData, []byte("not a handshake"))            // another's, which is answered
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("reading waits for the writing")
	}
	if m.chans[1] == nil || m.chans[2] != nil {
		t.Fatal("not handled")
	}
}

// Tasks are saved, listed and changed at once: the chat's and the store's share no lists (for -race).
func TestStoreSharesNothing(t *testing.T) {
	emptyState(t)
	c := testChat(t, newUUID())
	c.mu.Lock()
	for i := range 3 {
		td := Todo{ID: fmt.Sprint(i), Text: "x", Runs: []TaskRun{{Started: 1, Repos: []RepoMark{{Path: "."}}}}}
		td.event(evAdded, "")
		c.todos = append(c.todos, td)
	}
	c.saveTasks()
	c.mu.Unlock()
	var all sync.WaitGroup
	all.Go(func() {
		for n := range 100 {
			c.mu.Lock()
			for i := range c.todos {
				r := &c.todos[i].Runs[0]
				r.Cost, r.Repos[0].Head = float64(n), fmt.Sprint(n)
				c.todos[i].event(evStep, "a")
				c.todos[i].Events[len(c.todos[i].Events)-1].Who = "b"
			}
			c.saveTasks()
			c.mu.Unlock()
		}
	})
	all.Go(func() {
		for range 100 {
			mustJSON(storedTasks())
		}
	})
	all.Wait()
	open, _ := projectTasks(c.folderKey())
	if len(open) != 3 || open[0].Runs[0].Repos[0].Head != "99" || len(open[0].Events) != 101 {
		t.Fatalf("%+v", open)
	}
	open[0].Runs[0].Cost = -1 // nor what it gives a new chat
	if storedTasks()[0].Runs[0].Cost == -1 || storedTasks()[1].Runs[0].Cost == -1 || storedTasks()[2].Runs[0].Cost == -1 {
		t.Fatal("a chat got the store's own")
	}
}

// du that takes too long is ended, without a race for its process (for -race).
func TestFolderSize(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "f"), make([]byte, 300_000), 0o644)
	if n := folderSize(dir); n < 300_000 || n > 1_000_000 {
		t.Errorf("%d", n)
	}
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "du"), []byte("#!/bin/sh\necho 5 x\nexec sleep 30\n"), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	was := duTime
	duTime = 200 * time.Millisecond
	defer func() { duTime = was }()
	start := time.Now()
	if n := folderSize(dir); n != 0 || time.Since(start) > 5*time.Second {
		t.Errorf("%d after %s", n, time.Since(start))
	}
}

// Claude's input is closed while a write hangs in it: the write ends with an error, the closing doesn't wait, and there's no race.
func TestCloseWhileWriting(t *testing.T) {
	cmd := exec.Command("sleep", "30") // reads nothing
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()
	defer cmd.Process.Kill()
	p := &claudeProc{cmd: cmd, stdin: stdin, done: make(chan struct{})}
	defer close(p.done) // or end would look for its group
	wrote := make(chan error, 1)
	if err := p.tell(strings.Repeat("x", 4<<20), func(err error) { wrote <- err }); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	start := time.Now()
	p.end()
	if d := time.Since(start); d > time.Second {
		t.Errorf("closing took %s", d)
	}
	select {
	case err := <-wrote:
		if err == nil {
			t.Error("written?")
		}
	case <-time.After(3 * time.Second):
		t.Error("the write still hangs")
	}
}

// Claude dies in the middle of a task: the queue hears of it at once, and tries again soon.
func TestClaudeDiesInTask(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	room := r.at()
	room.mu.Lock()
	p := room.proc
	room.mu.Unlock()
	p.cmd.Process.Kill()
	waitFor(t, "the queue knows", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		j := r.job("A")
		left := time.Until(time.UnixMilli(j.Until))
		return strings.Contains(j.Err, "Claude stopped unexpectedly") && j.Tries == 1 && left > 0 && left <= 30*time.Second
	})
}

// The same with Codex.
func TestCodexDiesInTask(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	room := r.at()
	s := &cxServer{}
	room.mu.Lock()
	room.proc.stop()
	room.proc = nil
	room.meta.Engine = engineCodex
	room.cx = cxChat{srv: s}
	room.mu.Unlock()
	s.threads = map[string]*Chat{"x": room}
	s.lost()
	waitFor(t, "the queue knows", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		j := r.job("A")
		return j.Err == "Codex stopped unexpectedly" && j.Tries == 1 && j.Until > 0
	})
}

// A message Claude can't be given isn't left "queued", and the next one goes to a new Claude.
func TestClaudeWriteFails(t *testing.T) {
	r := newAutoRig(t)
	r.sayTo(r.c, "one", "a")
	r.lineIn(r.c, turnDone)
	r.c.mu.Lock()
	p := r.c.proc
	p.stdin.Close()
	r.c.mu.Unlock()
	if status, _ := r.c.send(messageIn{Text: "two", ClientID: "b"}); status != 500 {
		t.Fatal(status)
	}
	r.c.mu.Lock()
	n, busy := len(r.c.queued), r.c.busy()
	r.c.mu.Unlock()
	if n != 0 || busy || users(r.c) != "one:sent|two:failed" {
		t.Fatal(n, busy, users(r.c))
	}
	<-p.done
	waitFor(t, "it's let go of", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.c.proc == nil })
	r.sayTo(r.c, "three", "c")
	r.got("three")
}

// ocStand is a stand-in for OpenCode's server: it keeps what was asked of it.
func ocStand(t *testing.T, c *Chat, fails string) (s *ocServer, asked func() string) {
	var mu sync.Mutex
	var log []string
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		log = append(log, r.Method+" "+r.URL.Path)
		mu.Unlock()
		if fails != "" && strings.HasSuffix(r.URL.Path, fails) {
			w.WriteHeader(500)
		}
		w.Write([]byte("{}"))
	}))
	t.Cleanup(web.Close)
	cmd := exec.Command("sh", "-c", "trap '' TERM; echo ready; while :; do sleep 0.1; done")
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	out.Read(make([]byte, 6)) // it doesn't listen from here on
	s = &ocServer{base: web.URL, cmd: cmd, out: &tailBuffer{}, gone: make(chan struct{}), chats: map[string]*Chat{"ses": c}}
	go func() { cmd.Wait(); close(s.gone) }()
	t.Cleanup(func() { cmd.Process.Kill(); <-s.gone })
	c.mu.Lock()
	c.meta.Engine, c.meta.Model, c.meta.Session = engineOpenCode, "go:x", "ses"
	c.oc = ocOwn{srv: s, model: "go:x", reminded: true}
	c.oc.told = c.ocInstructions()
	c.mu.Unlock()
	return s, func() string { mu.Lock(); defer mu.Unlock(); return strings.Join(log, "\n") }
}

// /compact with OpenCode as with the others: not in the middle of a turn, busy at once, and the task's rules stay.
func TestOpenCodeCompact(t *testing.T) {
	r := newAutoRig(t)
	_, asked := ocStand(t, r.c, "")
	r.c.mu.Lock()
	r.c.setStatus("working", "")
	r.c.mu.Unlock()
	if status, _ := r.c.send(messageIn{Text: "/compact", ClientID: "a"}); status != 409 || asked() != "" || users(r.c) != "" {
		t.Fatal(status, asked(), users(r.c))
	}
	r.c.mu.Lock()
	r.c.setStatus("idle", "")
	r.c.mu.Unlock()
	r.sayTo(r.c, "/compact", "b")
	r.c.mu.Lock()
	busy, reminded := r.c.busy(), r.c.oc.reminded
	r.c.mu.Unlock()
	if !busy || !reminded || !strings.Contains(asked(), "/compact") || strings.Contains(asked(), "DELETE") {
		t.Fatal(busy, reminded, asked())
	}

	_, _ = ocStand(t, r.c, "/compact")
	r.c.mu.Lock()
	r.c.setStatus("idle", "")
	r.c.mu.Unlock()
	if status, _ := r.c.send(messageIn{Text: "/compact", ClientID: "c"}); status != 500 || lastOf(r.c, "user").State != "failed" || r.busy() {
		t.Fatal(status, users(r.c))
	}
}

// OpenCode's common server ends when nobody has used it for an hour, also if it doesn't listen to the signal; a chat at work keeps it.
func TestOpenCodeReaped(t *testing.T) {
	r := newAutoRig(t)
	s, _ := ocStand(t, r.c, "")
	was := ocStopTime
	ocStopTime = 200 * time.Millisecond
	ocMu.Lock()
	ocSrv = s
	ocMu.Unlock()
	t.Cleanup(func() {
		ocStopTime = was
		ocMu.Lock()
		ocSrv = nil
		ocMu.Unlock()
	})
	set := func(used, last time.Duration, status string) {
		s.mu.Lock()
		s.used = time.Now().Add(-used)
		s.mu.Unlock()
		r.c.mu.Lock()
		r.c.lastUse = time.Now().Add(-last)
		r.c.setStatus(status, "")
		r.c.mu.Unlock()
	}
	for _, k := range []struct {
		used, last time.Duration
		status     string
	}{{time.Minute, 2 * time.Hour, "idle"}, {2 * time.Hour, time.Minute, "idle"}, {2 * time.Hour, 2 * time.Hour, "working"}} {
		if set(k.used, k.last, k.status); true {
			reapOpenCode()
		}
		if ocRunning() != s {
			t.Fatalf("stopped: %+v", k)
		}
	}
	set(2*time.Hour, 2*time.Hour, "idle")
	reapOpenCode()
	if ocRunning() != nil {
		t.Fatal("it stays")
	}
	select {
	case <-s.gone:
	case <-time.After(3 * time.Second):
		t.Fatal("it doesn't listen, and lives on")
	}
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if r.c.oc.srv != nil {
		t.Fatal("the chat still has it")
	}
}

func TestLogSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lunokod.log")
	out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) // as launchd gives it
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	other, _ := os.Create(filepath.Join(dir, "other"))
	defer other.Close()
	log.SetOutput(other)
	defer log.SetOutput(os.Stderr)
	read := func(p string) string { data, _ := os.ReadFile(p); return string(data) }
	trim := func(outs ...*os.File) {
		t.Helper()
		if err := trimLog(path, 10, outs...); err != nil {
			t.Fatal(err)
		}
	}
	out.WriteString("short")
	trim(out)
	out.WriteString(" and longer\n")
	trim(other) // a server that writes elsewhere leaves it alone
	if read(path) != "short and longer\n" {
		t.Fatalf("%q", read(path))
	}
	for i, want := range []string{"short and longer\n", "the second one\n"} {
		trim(out, other)
		if read(path) != "" || read(path+".1") != want {
			t.Fatalf("%d: %q %q", i, read(path), read(path+".1"))
		}
		out.WriteString("the second one\n")
	}
	if fi, _ := os.Stat(path); read(path) != "the second one\n" || fi.Mode().Perm() != 0o600 {
		t.Fatalf("%q %v", read(path), fi.Mode())
	}
}

// A copy of a task is read without the lock: what's done to the task afterwards doesn't change it.
func TestCopiesStay(t *testing.T) {
	dir := t.TempDir()
	begun := func() Todo {
		td := Todo{ID: "1", Key: "x-1", Text: "x"}
		td.Runs = make([]TaskRun, 0, 8)
		td.Runs = append(td.Runs, TaskRun{Started: 1, Repos: []RepoMark{{Path: ".", Copy: 1, Branch: "main", Head: "0"}}})
		td.event(evAdded, "")
		td.event(evSaid, "yes")
		return td
	}
	for name, change := range map[string]func(*Todo){
		"end":    func(t *Todo) { t.runEnd("done", "s") },
		"landed": func(t *Todo) { t.landed(".", []Commit{{Hash: "1"}}) },
		"adopt":  func(t *Todo) { t.lastRun().adopt(t.Key, dir) },
		"pause":  func(t *Todo) { t.pause("limit", time.Now()) },
		"again":  func(t *Todo) { t.runStart([]RepoMark{{Path: "a"}}) },
		"answer": func(t *Todo) { t.answeredBy(messageIn{decided: true}, "yes", nil) },
	} {
		td := begun()
		now, was := td, string(mustJSON(td))
		change(&td)
		if name != "adopt" && string(mustJSON(td)) == was {
			t.Errorf("%s: nothing was done", name)
		}
		if got := string(mustJSON(now)); got != was {
			t.Errorf("%s: the copy changed:\n%s\n%s", name, was, got)
		}
	}
}
