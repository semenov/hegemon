package main

import (
	"io"
	"os/exec"
	"strconv"
	"syscall"
)

// A server we start for ourselves that doesn't end with its input (OpenCode's, Whisper's) lived on when ours ended without stopping it:
// killed, crashed, a test that ran out of time. launchd ends what's in the real one's process group; nobody does that for a scratch server. On
// Dec 31 there were 22 such `opencode serve`, 3.3 GB, and a whisper-server of eight days, which the real server then took for its own and never
// stopped (hgm-6jwgga). macOS has nothing that ends a child with its parent, so a small shell waits beside each: its input is a pipe
// that only we hold, and it closes however we end.

const leashScript = `trap '' HUP INT TERM
read -r over
[ -n "$over" ] && exit 0
kill "$1" 2>/dev/null || exit 0
for i in 1 2 3 4 5; do sleep 1; kill -0 "$1" 2>/dev/null || exit 0; done
kill -9 "$1" 2>/dev/null`

// leash ends the started command when this process is gone. Call what it returns once the command has ended: its number may be another's then.
func leash(cmd *exec.Cmd) (over func()) {
	sh := exec.Command("/bin/sh", "-c", leashScript, "hegemon-leash", strconv.Itoa(cmd.Process.Pid))
	sh.Dir, sh.Env = "/", []string{"PATH=/usr/bin:/bin"}
	sh.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // what ends our group mustn't end it first
	in, err := sh.StdinPipe()
	if err != nil {
		return func() {}
	}
	if sh.Start() != nil { // then it's as it was before
		in.Close()
		return func() {}
	}
	return func() {
		io.WriteString(in, "over\n")
		in.Close()
		sh.Wait()
	}
}
