package main

import (
	"bufio"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// lockHolder is another process with the state folder's lock, which leaves a child behind when it's killed.
func lockHolder(t *testing.T) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestOnlyServer$")
	cmd.Env = append(os.Environ(), "LUNOKOD_LOCK_CHILD=1", "LUNOKOD_STATE="+stateDir, "LUNOKOD_CONFIG="+filepath.Join(stateDir, "config.json"))
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	var child int
	line, _ := bufio.NewReader(out).ReadString('\n')
	if _, err := fmt.Sscanf(line, "locked, child %d", &child); err != nil {
		t.Fatalf("the other process says %q", line)
	}
	t.Cleanup(func() { syscall.Kill(child, syscall.SIGKILL) })
	return cmd
}

func stateSum(t *testing.T) string {
	h := sha256.New()
	err := filepath.WalkDir(stateDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		fmt.Fprintln(h, p, fi.Mode(), fi.Size(), fi.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// One process at a time has the state folder, for as long as it lives and no longer, whatever it started.
func TestOnlyServer(t *testing.T) {
	if os.Getenv("LUNOKOD_LOCK_CHILD") != "" {
		if err := lockState("lunokod serve", 0); err != nil {
			t.Fatal(err)
		}
		child := exec.Command("sleep", "60")
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		fmt.Println("locked, child", child.Process.Pid)
		time.Sleep(time.Minute)
		return
	}
	emptyState(t)
	t.Cleanup(unlockState)
	os.MkdirAll(chatsDir(), 0o755)
	os.WriteFile(filepath.Join(chatsDir(), "x.json"), []byte("{}"), 0o600)
	other := lockHolder(t)
	was := stateSum(t)

	err := lockState("lunokod serve", 300*time.Millisecond)
	if !errors.As(err, new(stateTaken)) || !strings.Contains(err.Error(), fmt.Sprintf("lunokod serve (process %d) is already at work", other.Process.Pid)) {
		t.Fatalf("a second one: %v", err)
	}
	t.Setenv("LUNOKOD_CHAT", "")
	t.Setenv("LUNOKOD_STATE", stateDir) // no service to stop
	if _, err := stopForFiles("lunokod backup restore"); !errors.As(err, new(stateTaken)) {
		t.Errorf("a command that changes the files: %v", err)
	}
	if now := stateSum(t); now != was {
		t.Error("the one turned away changed something")
	}

	// Killed while another waits: that one gets it, though the child lives on.
	time.AfterFunc(300*time.Millisecond, func() { other.Process.Kill() })
	if err := lockState("lunokod serve", 5*time.Second); err != nil {
		t.Fatalf("after its end: %v", err)
	}
	unlockState()

	// A server from before the lock has only its socket; a dead one's is no hindrance.
	l, err := net.Listen("unix", socketPath())
	if err != nil {
		t.Fatal(err)
	}
	l.(*net.UnixListener).SetUnlinkOnClose(false)
	if err := lockState("lunokod serve", 0); !errors.As(err, new(stateTaken)) {
		t.Errorf("beside an older server: %v", err)
	}
	l.Close()
	if err := lockState("lunokod serve", 0); err != nil {
		t.Errorf("a dead server's socket: %v", err)
	}
	unlockState()
	os.Remove(socketPath())
}
