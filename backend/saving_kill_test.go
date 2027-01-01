package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Killed (SIGKILL) in the middle of writing, again and again: every save the process had finished is there, at every start.
func TestKilledWhileWriting(t *testing.T) {
	const id = "44444444-0000-4000-8000-000000000001"
	if os.Getenv("LUNOKOD_KILL_CHILD") != "" {
		checkKept, checkSaved = nil, nil
		ownsState = true
		tailsReady.Store(true)
		loadChats()
		c := getChat(id)
		c.mu.Lock()
		defer c.mu.Unlock()
		for n := len(c.items); ; n++ {
			c.put(&Item{ID: fmt.Sprintf("k-%06d", n), Kind: "text", Text: strings.Repeat(fmt.Sprint(n, " "), 3000)})
			if err := c.writeNow(n%7 == 0); err != nil {
				fmt.Println("failed", err)
				return
			}
			fmt.Println("saved", n)
		}
	}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "chats"), 0o755)
	path := filepath.Join(dir, "chats", id+".json")
	// As a server from before left it.
	os.WriteFile(path, mustJSON(map[string]any{"meta": ChatMeta{ID: id, Project: "p", ReadAt: 1, TurnCosts: true, ResumedCosts: true}, "items": []*Item{}}), 0o600)
	tails := 0
	for round := range 25 {
		cmd := exec.Command(os.Args[0], "-test.run=^TestKilledWhileWriting$")
		cmd.Env = append(os.Environ(), "LUNOKOD_KILL_CHILD=1", "LUNOKOD_STATE="+dir, "LUNOKOD_CONFIG="+filepath.Join(dir, "config.json"))
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		last := -1
		stop := time.AfterFunc(10*time.Second, func() { cmd.Process.Kill() })
		lines := bufio.NewScanner(out)
		for lines.Scan() {
			if _, err := fmt.Sscanf(lines.Text(), "saved %d", &last); err == nil && last%40 == 15+round {
				time.Sleep(time.Duration(round*83) * time.Microsecond) // at another moment of a write each time
				cmd.Process.Signal(syscall.SIGKILL)
			}
		}
		stop.Stop()
		cmd.Wait()
		if isFile(tailPath(path)) {
			tails++
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		s, err := parseChat(data)
		if err != nil {
			t.Fatalf("round %d: the .json is damaged: %v", round, err)
		}
		if tail, err := os.ReadFile(tailPath(path)); err == nil && s.readTail(tail) {
			t.Fatalf("round %d: the tail is of another .json", round)
		}
		if last < 0 || len(s.Items) <= last {
			t.Fatalf("round %d: %d items there, %d were saved", round, len(s.Items), last+1)
		}
		for i, it := range s.Items {
			if it.ID != fmt.Sprintf("k-%06d", i) || it.Text != strings.Repeat(fmt.Sprint(i, " "), 3000) {
				t.Fatalf("round %d: item %d is %s", round, i, it.ID)
			}
		}
	}
	if tails == 0 {
		t.Error("never killed with a tail there: the test tests nothing")
	}
}
