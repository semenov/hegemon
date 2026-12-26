package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// What `hegemon outside` starts has the asker's folder, environment, input and output and ends with it; from our sandbox for
// tasks that change nothing it isn't open.
func TestOutside(t *testing.T) {
	emptyState(t)
	dir := realPath(t.TempDir())
	bin := filepath.Join(dir, "hegemon")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	was := testCommand
	testCommand = bin
	defer func() { testCommand = was }()
	go serveOutside()
	for i := 0; i < 100 && !isSocket(filepath.Join(outsideDir(), "sock")); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	env := append(os.Environ(), "HEGEMON_OUTSIDE="+outsideDir(), "CODEX_SANDBOX=seatbelt", "MARK=here")
	ask := func(args ...string) *exec.Cmd {
		cmd := exec.Command(bin, append([]string{"outside", "--"}, args...)...)
		cmd.Dir, cmd.Env = dir, env
		return cmd
	}
	cmd := ask("sh", "-c", `cat; echo "$MARK-$CODEX_SANDBOX-$PWD"; exit 7`)
	cmd.Stdin = strings.NewReader("in ")
	out, _ := cmd.CombinedOutput()
	if string(out) != "in here--"+dir+"\n" || cmd.ProcessState.ExitCode() != 7 {
		t.Errorf("%q, exit %d", out, cmd.ProcessState.ExitCode())
	}
	if out, err := ask("no-such-program").CombinedOutput(); err == nil || !strings.Contains(string(out), "no-such-program") {
		t.Errorf("%q %v", out, err)
	}
	if left, _ := filepath.Glob(filepath.Join(outsideDir(), "*")); len(left) != 1 {
		t.Errorf("left: %v", left)
	}

	// Killed, it takes the command along.
	cmd = ask("sh", "-c", "echo $$ > pid; sleep 60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := ""
	for i := 0; i < 200 && pid == ""; i++ {
		time.Sleep(20 * time.Millisecond)
		pid = strings.TrimSpace(readAll(filepath.Join(dir, "pid")))
	}
	cmd.Process.Kill()
	cmd.Wait()
	gone := false
	for i := 0; i < 250 && !gone; i++ {
		time.Sleep(20 * time.Millisecond)
		gone = exec.Command("kill", "-0", pid).Run() != nil
	}
	if pid == "" || !gone {
		t.Errorf("the command (%q) outlives who asked", pid)
	}

	if !canGuard() {
		t.Skip("no sandbox here")
	}
	project := t.TempDir()
	b, args, err := guarded(project, bin, []string{"outside", "--", "touch", filepath.Join(project, "x")})
	if err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command(b, args...)
	cmd.Env = env
	out, err = cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "not approved") || isFile(filepath.Join(project, "x")) {
		t.Errorf("a task that changes nothing gets out: %q", out)
	}
}

func isSocket(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode()&os.ModeSocket != 0
}
