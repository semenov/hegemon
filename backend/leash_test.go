package main

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestLeashHelper is the server that's killed: it starts a program on the leash, says its number, and sits there.
func TestLeashHelper(t *testing.T) {
	if os.Getenv("LEASH_HELPER") == "" {
		t.Skip("TestLeash runs it")
	}
	script := "sleep 300"
	if os.Getenv("LEASH_HELPER") == "deaf" {
		script = "trap '' TERM; while :; do sleep 1; done"
	}
	cmd := exec.Command("/bin/sh", "-c", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	leash(cmd)
	os.Stdout.WriteString("child " + strconv.Itoa(cmd.Process.Pid) + "\n")
	time.Sleep(time.Minute)
}

func TestLeash(t *testing.T) {
	for _, kind := range []string{"plain", "deaf"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			srv := exec.Command(os.Args[0], "-test.run", "^TestLeashHelper$")
			srv.Env = append(os.Environ(), "LEASH_HELPER="+kind)
			out, _ := srv.StdoutPipe()
			if err := srv.Start(); err != nil {
				t.Fatal(err)
			}
			pid := 0
			for sc := bufio.NewScanner(out); pid == 0 && sc.Scan(); {
				if n, ok := strings.CutPrefix(sc.Text(), "child "); ok {
					pid, _ = strconv.Atoi(n)
				}
			}
			if pid == 0 {
				t.Fatal("it didn't start")
			}
			t.Cleanup(func() { syscall.Kill(-pid, syscall.SIGKILL) })
			time.Sleep(200 * time.Millisecond)
			if syscall.Kill(pid, 0) != nil {
				t.Fatal("ended while its server lives")
			}
			srv.Process.Kill() // it has no chance to end anything
			srv.Wait()
			for end := time.Now().Add(15 * time.Second); syscall.Kill(pid, 0) == nil; time.Sleep(50 * time.Millisecond) { // a deaf one gets 5 s
				if time.Now().After(end) {
					t.Fatal("it lives on without its server")
				}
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
	over := leash(cmd)
	cmd.Wait()
	done := make(chan bool)
	go func() { over(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("it's still there")
	}
}
