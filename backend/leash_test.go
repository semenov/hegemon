package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// An agent runs a command in a session of its own (python's setsid: macOS has no program for it).
const ownSession = `python3 -c 'import os,sys; os.setsid(); os.execvp(sys.argv[1], sys.argv[1:])' `

// What the stand-ins do; each says "child <number>" of all it starts. $HEGEMON_RUNS is the folder of long commands.
var leashKinds = map[string]string{
	"plain": `exec sleep 300`,
	// Hears neither the end of its input nor TERM, nor does its command.
	"deaf": `trap '' TERM; ` + ownSession + `sh -c 'trap "" TERM; echo child $$; while :; do sleep 1; done' & while :; do sleep 1; done`,
	// Ends at once, and leaves its command running.
	"careless": ownSession + `sh -c 'echo child $$; sleep 300; :' & wait`,
	// Ends with its input, by itself: it isn't asked before.
	"input": `trap 'echo asked > "$ASKED"' TERM; cat; sleep 0.5`,
	// Hands over a long command, which outlives it.
	"runner": ownSession + `sh -c 'echo keeps $$; sleep 300; :' hegemon runner "$HEGEMON_RUNS/r1" & wait`,
}

// TestLeashHelper is the server that's killed: it starts a program on the leash, says its number, and sits there.
func TestLeashHelper(t *testing.T) {
	kind := os.Getenv("LEASH_HELPER")
	if kind == "" {
		t.Skip("TestLeash runs it")
	}
	state := os.Getenv("LEASH_STATE")
	bin, args := "/bin/sh", []string{"-c", leashKinds[kind]}
	if os.Getenv("LEASH_CLOSED") != "" {
		var err error
		if bin, args, err = sandboxed([]string{t.TempDir()}, bin, args); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), "HEGEMON_RUNS="+runsIn(state), "ASKED="+filepath.Join(state, "asked"))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdout = os.Stdout
	if _, err := cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	patience := 0
	if kind == "input" {
		patience = endsWithInput
	}
	leashOn(state, patience, cmd.Process.Pid)
	os.Stdout.WriteString("child " + strconv.Itoa(cmd.Process.Pid) + "\n")
	time.Sleep(time.Minute)
}

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

func TestLeash(t *testing.T) { testLeash(t, "") }

// In the sandbox of a task that changes nothing.
func TestLeashSandboxed(t *testing.T) {
	bin, args, err := sandboxed([]string{t.TempDir()}, "/bin/sh", []string{"-c", "exit 0"})
	if err == nil {
		err = exec.Command(bin, args...).Run()
	}
	if err != nil {
		t.Skip("no sandbox here: ", err)
	}
	testLeash(t, "yes")
}

func testLeash(t *testing.T, closed string) {
	for kind, commands := range map[string]int{"plain": 0, "deaf": 1, "careless": 1, "input": 0, "runner": 1} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			state := t.TempDir()
			srv := exec.Command(os.Args[0], "-test.run", "^TestLeashHelper$")
			srv.Env = append(os.Environ(), "LEASH_HELPER="+kind, "LEASH_STATE="+state, "LEASH_CLOSED="+closed)
			out, _ := srv.StdoutPipe()
			if err := srv.Start(); err != nil {
				t.Fatal(err)
			}
			var pids, keeps []int
			for sc := bufio.NewScanner(out); len(pids)+len(keeps) < 1+commands && sc.Scan(); {
				word, n, _ := strings.Cut(sc.Text(), " ")
				pid, _ := strconv.Atoi(n)
				switch {
				case word == "child" && pid > 0:
					pids = append(pids, pid)
				case word == "keeps" && pid > 0:
					keeps = append(keeps, pid)
				}
			}
			t.Cleanup(func() {
				for _, pid := range append(pids, keeps...) {
					syscall.Kill(-pid, syscall.SIGKILL)
				}
			})
			if len(pids)+len(keeps) != 1+commands {
				t.Fatal("it didn't start")
			}
			time.Sleep(200 * time.Millisecond)
			for _, pid := range pids {
				if !alive(pid) {
					t.Fatal("ended while its server lives")
				}
			}
			srv.Process.Kill() // it has no chance to end anything
			srv.Wait()
			for end := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) { // a deaf one gets 5 s
				left := 0
				for _, pid := range pids {
					if alive(pid) {
						left++
					}
				}
				if left == 0 {
					break
				}
				if time.Now().After(end) {
					t.Fatalf("%d of %d live on without the server", left, len(pids))
				}
			}
			for _, pid := range keeps {
				if time.Sleep(3 * time.Second); !alive(pid) {
					t.Error("a long command was ended too")
				}
			}
			if there(filepath.Join(state, "asked")) {
				t.Error("it wasn't left the time to end by itself")
			}
		})
	}
}

// One that has ended by itself: the leash goes too, and ends nobody.
func TestLeashOver(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "exit 0")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line := leash(cmd, 0)
	cmd.Wait()
	done := make(chan bool)
	go func() { line.over(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("it's still there")
	}
}

// While we live: a deaf agent and its command are ended, over returns when both are gone, and the next server waits as long.
func TestLeashNow(t *testing.T) {
	state := t.TempDir()
	cmd := exec.Command("/bin/sh", "-c", leashKinds["deaf"])
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(out)
	sc.Scan()
	child, _ := strconv.Atoi(strings.TrimPrefix(sc.Text(), "child "))
	if child == 0 {
		t.Fatal(sc.Text())
	}
	line := leashOn(state, 0, cmd.Process.Pid)
	if waitForLeashes(state, 100*time.Millisecond) == nil {
		t.Error("the next server wouldn't wait")
	}
	line.now()
	cmd.Wait()
	line.over()
	if alive(child) {
		t.Error("its command lives on")
	}
	if err := waitForLeashes(state, 2*time.Second); err != nil {
		t.Error(err)
	}
}

// Claude died, we live: what wrote into its session's files is ended with all it had started, and nobody else.
func TestEndOrphans(t *testing.T) {
	session := "leash-" + newUUID()
	dir := filepath.Join(claudeTmp(), "test-"+session, session, "tasks")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(filepath.Dir(dir)))
	f, err := os.Create(filepath.Join(dir, "b1.output"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	pid := filepath.Join(dir, "pid")
	cmd := exec.Command("/bin/sh", "-c", `sleep 300 >/dev/null 2>&1 & echo $! > "$0"; wait`, pid)
	cmd.Stdout, cmd.SysProcAttr = f, &syscall.SysProcAttr{Setsid: true}
	reader := exec.Command("tail", "-f", f.Name())
	for _, c := range []*exec.Cmd{cmd, reader} {
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		defer c.Process.Kill()
		go c.Wait()
	}
	child := 0
	waitFor(t, "it runs", func() bool {
		data, _ := os.ReadFile(pid)
		child, _ = strconv.Atoi(strings.TrimSpace(string(data)))
		return child > 0
	})
	defer syscall.Kill(child, syscall.SIGKILL)
	endOrphans(session)
	if alive(cmd.Process.Pid) || alive(child) {
		t.Error("the command lives on")
	}
	if !alive(reader.Process.Pid) {
		t.Error("one that only reads was ended")
	}
}
