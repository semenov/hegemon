package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The mistake itself, small: a command prints the newest file of the folder its own output goes to.
func TestRunaway(t *testing.T) {
	emptyState(t)
	id := newUUID()
	dir := filepath.Join(claudeTmp(), "hegemon-test-"+id, id, "tasks")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(filepath.Dir(filepath.Dir(dir))) })

	start := func(name, script string) (*exec.Cmd, string) {
		path := filepath.Join(dir, name+".output")
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		cmd := exec.Command("/bin/sh", "-c", script)
		cmd.Dir, cmd.Stdout, cmd.Stderr = dir, f, f
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) })
		return cmd, path
	}
	// Not cat: GNU's refuses to read what it writes.
	loop, out := start("b1", `echo the beginning; while :; do tail -c 100000 "$(ls -t *.output | head -1)"; done`)
	claude, _ := start("quiet", "sleep 60") // stands in for Claude, and is a command that's in order too
	old := filepath.Join(dir, "old.output")
	os.WriteFile(old, make([]byte, 5<<20), 0o600) // big, and nobody writes to it

	const most = 4 << 20
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if st, err := os.Stat(out); err == nil && st.Size() > most {
			break
		}
		if time.Now().After(end) {
			t.Fatal("it doesn't grow")
		}
	}
	c := newChat(ChatMeta{ID: id})
	c.proc = &claudeProc{cmd: claude}
	c.stopRunaways(1 << 40)
	if st, _ := os.Stat(out); st.Size() <= most {
		t.Fatal("cut below the limit")
	}
	c.stopRunaways(most)

	ended := make(chan error, 1)
	go func() { ended <- loop.Wait() }()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("still running")
	}
	data, _ := os.ReadFile(out)
	if s := string(data); len(s) > 2*outputEnds+4096 || !strings.HasPrefix(s, "[Hegemon stopped") || !strings.Contains(s, "\nthe beginning\n") || !strings.HasSuffix(s, "make it quieter.]\n") {
		t.Fatalf("%d bytes: %.40q … %q", len(s), s, s[max(0, len(s)-200):])
	}
	if st, _ := os.Stat(old); st.Size() != 5<<20 {
		t.Fatal("an old file is touched")
	}
	if syscall.Kill(claude.Process.Pid, 0) != nil {
		t.Fatal("another program is ended")
	}
}

// Claude itself may have the file open for writing: it isn't ended, nor is the file cut.
func TestRunawaySparesClaude(t *testing.T) {
	path := filepath.Join(realPath(t.TempDir()), "b.output")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "60")
	cmd.Stdout = f
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	defer f.Close()
	if all, err := writersOf(path); err != nil || len(all) != 2 { // it and this test
		t.Fatal(all, err)
	}
	if pids, err := freezeWriters(path, cmd.Process.Pid); err != nil || len(pids) != 0 {
		t.Fatal(pids, err)
	}
}
