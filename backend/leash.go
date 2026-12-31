package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// What we start for ourselves lived on when ours ended without stopping it: killed, crashed, a test that ran out of time. On Dec 31 there
// were 22 `opencode serve` of scratch servers, 3.3 GB, and a whisper-server of eight days, which the real server then took for its own and never
// stopped (hgm-6jwgga). And Claude, in a session of its own, went on with its turn, beside the one the next server started in the same
// copy (hgm-bgjwrc). macOS has nothing that ends a child with its parent, so a small shell waits beside each: its input is a pipe
// that only we hold, and it closes however we end.
//
// Agents run each command in a session of its own, so ending the agent's group doesn't reach them, and an agent that's killed doesn't end them
// either. So the leash notes what the agent has started before it touches it, and ends what's left of that too. A process is known by its number and
// the time it began. What has let go of the agent (its parent ended: nohup, a daemon) isn't found, and `hegemon task run` is left alone
// also in the moment before it lets go.

// The script's arguments: how long the program may take to end by itself, once its input has ended with us; the folder of long commands; the programs.
// It's told "over" (they have ended), "now" (end them), or nothing: we're gone.
const leashScript = `trap '' HUP INT TERM
patience=$1 runs=$2
shift 2
read -r word
[ "$word" = over ] && exit 0
export RUNS="$runs"
table() {
  ps -axww -o pid=,ppid=,stat=,lstart=,command= | awk '{
    born = $4 $5 $6 $7 $8
    f = "/proc/" $1 "/stat" # on Linux ps reckons the time anew, and may be a second off
    if ((getline l < f) > 0) { sub(/^.*\) /, "", l); split(l, a, " "); born = a[20]; close(f) }
    if ($3 !~ /^Z/) print $1, $2, born, index($0, " runner " ENVIRON["RUNS"]) ? "keep" : "-"
  }'
}
# with_kin: those of the given ("number time" on each line) that still run, and all they have started
with_kin() {
  { printf '%s\n' "$1"; echo --; table; } | awk '
    function walk(p,  n, i, l) {
      if (p <= 1 || p in out || p in keep) return
      out[p] = 1
      print p, born[p]
      n = split(kids[p], l, " ")
      for (i = 1; i <= n; i++) walk(l[i])
    }
    !all { if ($1 == "--") all = 1; else if (NF) { was[$1] = $2; asked[$1] = 1 }; next }
    { kids[$2] = kids[$2] " " $1; born[$1] = $3; if ($4 == "keep") keep[$1] = 1 }
    END { for (p in asked) if (p in born && (was[p] == "" || was[p] == born[p])) walk(p) }'
}
roots() { for p in "$@"; do kill -0 "$p" 2>/dev/null && return 0; done; return 1; }
numbers() { printf '%s\n' "$1" | while read -r p b; do [ -n "$p" ] && echo "$p"; done; }
left() { [ -n "$kin" ] || roots "$@"; }

kin=$(with_kin "$(printf '%s\n' "$@")")
if [ "$word" != now ]; then
  i=0
  while [ $i -lt "$patience" ] && roots "$@"; do sleep 0.2; i=$((i + 1)); done
fi
for p in "$@"; do kill -TERM "-$p" 2>/dev/null || kill -TERM "$p" 2>/dev/null; done
for s in 0.2 0.3 0.5 1 then 1 2; do
  if [ $s = then ]; then # what the agent didn't end itself
    for p in $(numbers "$kin"); do case " $* " in *" $p "*) ;; *) kill -TERM "$p" 2>/dev/null;; esac; done
    continue
  fi
  sleep $s
  kin=$(with_kin "$kin")
  left "$@" || exit 0
done
for i in 1 2 3 4 5; do # one may have started another meanwhile
  for p in "$@"; do kill -0 "$p" 2>/dev/null && { kill -KILL "-$p" 2>/dev/null || kill -KILL "$p" 2>/dev/null; }; done
  for p in $(numbers "$kin"); do kill -KILL "$p" 2>/dev/null; done
  sleep 0.1
  kin=$(with_kin "$kin")
  left "$@" || exit 0
done`

const (
	// The most a leash takes: its patience, the time to end by itself, and some for a busy computer.
	leashMost = 12 * time.Second
	// Codex and Antigravity end with their input, and their commands with them: they get 2 s for it, in fifths of a second.
	endsWithInput = 10
)

// tether is the leash of one program.
type tether struct {
	in io.WriteCloser
	sh *exec.Cmd
}

// leash ends the started command, and what it has started, when this process is gone; patience is what it gets to end by itself then.
// nil if there's none; it does nothing then.
func leash(cmd *exec.Cmd, patience int) *tether { return leashOn(stateDir, patience, cmd.Process.Pid) }

// state is the state folder of the server it belongs to.
func leashOn(state string, patience int, pids ...int) *tether {
	args := []string{"-c", leashScript, "hegemon-leash", strconv.Itoa(patience), runsIn(state)}
	for _, p := range pids {
		if p <= 1 {
			return nil
		}
		args = append(args, strconv.Itoa(p))
	}
	sh := exec.Command("/bin/sh", args...)
	sh.Dir, sh.Env = "/", []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	sh.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // what ends our group mustn't end it first
	if f, err := leashLock(state, syscall.LOCK_SH); err == nil {
		sh.ExtraFiles = []*os.File{f} // held for as long as it lives
		defer f.Close()
	}
	in, err := sh.StdinPipe()
	if err != nil {
		return nil
	}
	if err := sh.Start(); err != nil {
		log.Printf("no leash for %v, it may outlive the server: %v", pids, err)
		in.Close()
		return nil
	}
	return &tether{in, sh}
}

// over: the program has ended and was waited for, its number may be another's now. If it was being ended, this returns once what it
// had started is gone too.
func (t *tether) over() {
	if t == nil {
		return
	}
	io.WriteString(t.in, "over\n")
	t.in.Close()
	t.sh.Wait()
}

// now ends the program and what it has started: asked first, killed 5 s later. It doesn't wait. false: there's no leash.
func (t *tether) now() bool {
	if t == nil {
		return false
	}
	io.WriteString(t.in, "now\n")
	return true
}

// endAgent is now for an agent in a group of its own, also without a leash.
func endAgent(t *tether, cmd *exec.Cmd, gone <-chan struct{}) {
	if t.now() {
		return
	}
	pid := cmd.Process.Pid
	syscall.Kill(-pid, syscall.SIGTERM)
	go func() {
		select {
		case <-gone:
		case <-time.After(5 * time.Second):
			syscall.Kill(-pid, syscall.SIGKILL)
		}
	}()
}

// ---- the next server waits for them ----

// leashLock: each leash holds this file together with the others, so whoever gets it alone knows that none is left.
func leashLock(state string, how int) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(state, "leashes.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), how|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// waitForLeashes returns once the agents of the server before are gone, so that no two work in one folder. After a crash that's a
// second or so, seconds if one doesn't listen; else they went with it.
func waitForLeashes(state string, most time.Duration) error {
	start := time.Now()
	for {
		f, err := leashLock(state, syscall.LOCK_EX)
		if err == nil {
			f.Close()
			if d := time.Since(start); d > 100*time.Millisecond {
				log.Printf("the agents of the server before are gone, after %.1f s", d.Seconds())
			}
			return nil
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EINTR { // a disk that knows no locks
			return nil
		}
		if time.Since(start) > most {
			return fmt.Errorf("agents of the server before are still being ended after %s", most)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// ---- Claude that died by itself ----

// endOrphans ends the commands of a Claude that died, while we live: they have no parent any more, but each writes into a file of its
// session (runaway.go). The task goes on in the same folder, with another Claude.
func endOrphans(session string) {
	if session == "" {
		return
	}
	files, _ := filepath.Glob(filepath.Join(claudeTmp(), "*", session, "tasks", "*.output"))
	var open []string
	for _, f := range files {
		if st, err := os.Lstat(f); err == nil && st.Mode().IsRegular() { // an agent's is a link to its conversation
			open = append(open, f)
		}
	}
	if len(open) == 0 {
		return
	}
	pids, err := writersOf(open...)
	if err != nil {
		log.Printf("what a Claude that died left running can't be seen: %v", err)
	}
	var left []int
	for _, p := range pids {
		if p != os.Getpid() {
			left = append(left, p)
		}
	}
	if len(left) == 0 {
		return
	}
	log.Printf("Claude died and left commands running, ending them: %s", strings.Trim(fmt.Sprint(left), "[]"))
	if t := leashOn(stateDir, 0, left...); t.now() {
		t.over()
	}
}
