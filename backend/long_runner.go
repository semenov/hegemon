package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// The side of a long command that lives outside of the server (long.go): `hegemon task run`, in the session's sandbox, starts `hegemon
// runner` in a session of its own, and that one starts the command, keeps its output and notes how it ended.

const runUsage = `usage: hegemon task run --title "<what runs>" --then "<what you do when it's over>" [--no-files] -- <command>
  --no-files: the command neither reads nor writes the project's folder while it runs`

// runnerState is what the runner says of the command, in state.json.
type runnerState struct {
	Pid     int    `json:"pid,omitempty"`
	Ended   int64  `json:"ended,omitempty"` // unix ms
	Exit    int    `json:"exit"`            // -1: by a signal
	Stopped bool   `json:"stopped,omitempty"`
	Error   string `json:"error,omitempty"` // it couldn't start
	Slept   int64  `json:"slept,omitempty"` // ms the computer slept meanwhile
}

// secretsOpen marks the environment of a command under `hegemon secret run`: what it writes is cleaned of the secrets there, and
// what it leaves behind wouldn't be.
const secretsOpen = "HEGEMON_SECRETS_OPEN"

func cmdTaskRun(args []string) error {
	r := localRequest{Cmd: "task", To: "run", Chat: os.Getenv("HEGEMON_CHAT"), Run: &runAsk{Pids: ownPids()}}
	var argv []string
	for ; len(args) > 0; args = args[1:] {
		if args[0] == "--" {
			argv = args[1:]
			break
		}
		name, value, has := strings.Cut(args[0], "=")
		if name == "--no-files" && !has {
			r.Run.NoFiles = true
			continue
		}
		if !has && len(args) > 1 {
			value, args = args[1], args[1:]
		}
		switch name {
		case "--title":
			r.Title = strings.TrimSpace(value)
		case "--then":
			r.Run.Then = strings.TrimSpace(value)
		default:
			return errors.New(runUsage)
		}
	}
	switch {
	case r.Chat == "":
		return errors.New("this works only in the session of a Hegemon task")
	case len(argv) == 0 || r.Title == "" || r.Run.Then == "":
		return errors.New(runUsage)
	case os.Getenv(secretsOpen) != "":
		return errors.New("the other way round, or the secret could end up in the output: hegemon task run … -- hegemon secret run <NAME> -- <command>")
	}
	if len(argv) == 1 && strings.ContainsAny(argv[0], " \t\n;|&<>$") { // a whole line in quotes
		argv = []string{"/bin/sh", "-c", argv[0]}
	}
	if _, err := exec.LookPath(argv[0]); err != nil {
		return err
	}
	r.Run.Cmd = shellLine(argv)
	var err error
	if r.Run.Dir, err = os.Getwd(); err != nil {
		return err
	}
	a, err := askLocal(r)
	if err != nil {
		return err
	}
	if a.Error != "" {
		return errors.New(a.Error)
	}
	var given runGiven
	if err := json.Unmarshal([]byte(a.Out), &given); err != nil {
		return fmt.Errorf("the server's answer: %w", err)
	}
	if err := startRunner(given.Folder, argv); err != nil {
		askLocal(localRequest{Cmd: "task", To: "halt", Chat: r.Chat, Key: given.Name, Run: &runAsk{}})
		return fmt.Errorf("it didn't start: %w", err)
	}
	fmt.Println(given.Say)
	return nil
}

// shellLine is the command as one would type it.
func shellLine(argv []string) string {
	if len(argv) == 3 && (argv[0] == "/bin/sh" || argv[0] == "sh" || argv[0] == "bash" || argv[0] == "zsh") && argv[1] == "-c" {
		return argv[2]
	}
	out := make([]string, len(argv))
	for i, a := range argv {
		if out[i] = a; a == "" || strings.ContainsAny(a, " \t\n'\"\\$`;|&<>()*?[]{}#~!") {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(out, " ")
}

// startRunner starts it, and waits until it has started the command. The command goes by standard input: in the arguments a `pkill -f`
// meant for the command would find the runner too.
func startRunner(folder string, argv []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	data, _ := json.Marshal(argv)
	cmd := exec.Command(exe, "runner", folder)
	cmd.Stdin = strings.NewReader(string(data))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // whoever ends the session ends its group
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	said, _ := io.ReadAll(out) // it closes this as soon as it knows
	if s := strings.TrimSpace(string(said)); s != "started" {
		cmd.Wait()
		if s == "" {
			s = "the runner ended at once"
		}
		return errors.New(s)
	}
	return nil
}

const (
	runnerMost = 128 << 20 // of output in a file; one before it is kept
	runnerKill = 10 * time.Second
)

// cmdRunner is `hegemon runner <folder>`.
func cmdRunner(args []string) error {
	if len(args) != 1 {
		return errors.New("hegemon task run starts it")
	}
	signal.Ignore(syscall.SIGHUP, syscall.SIGINT)
	folder := args[0]
	fail := func(err error) error {
		fmt.Println(err)
		return err
	}
	var argv []string
	if err := json.NewDecoder(os.Stdin).Decode(&argv); err != nil || len(argv) == 0 {
		return fail(errors.New("no command"))
	}
	alive, err := os.OpenFile(filepath.Join(folder, "alive"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return fail(err)
	}
	if err := syscall.Flock(int(alive.Fd()), syscall.LOCK_EX); err != nil {
		return fail(err)
	}
	defer alive.Close()
	out, err := newRunnerOut(filepath.Join(folder, "output"))
	if err != nil {
		return fail(err)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout, cmd.Stderr = out, out
	cmd.Env = append(os.Environ(), runEnv+"="+filepath.Base(folder))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 5 * time.Second // something it left behind may hold the output open
	began := time.Now()
	if err := cmd.Start(); err != nil {
		return fail(err)
	}
	s := runnerState{Pid: cmd.Process.Pid}
	if err := s.write(folder); err != nil {
		syscall.Kill(-s.Pid, syscall.SIGKILL)
		return fail(err)
	}
	fmt.Println("started")
	os.Stdout.Close()

	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	term := make(chan os.Signal, 2)
	signal.Notify(term, syscall.SIGTERM)
	look := time.NewTicker(time.Second)
	defer look.Stop()
	var kill <-chan time.Time
	stop := func() {
		if !s.Stopped {
			s.Stopped = true
			syscall.Kill(-s.Pid, syscall.SIGTERM)
			kill = time.After(runnerKill)
		}
	}
	for over := false; !over; {
		select {
		case err = <-ended:
			over = true
		case <-term:
			stop()
		case <-look.C:
			if there(filepath.Join(folder, "stop")) {
				stop()
			}
		case <-kill:
			syscall.Kill(-s.Pid, syscall.SIGKILL)
		}
	}
	// What it left behind in its group is no use to anybody, and would hold on to the project's files.
	if syscall.Kill(-s.Pid, syscall.SIGTERM) == nil {
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end) && syscall.Kill(-s.Pid, 0) == nil; {
			time.Sleep(100 * time.Millisecond)
		}
		syscall.Kill(-s.Pid, syscall.SIGKILL)
	}
	s.Exit = cmd.ProcessState.ExitCode()
	now := time.Now()
	s.Ended = now.UnixMilli()
	s.Slept = max(0, now.Round(0).Sub(began.Round(0))-now.Sub(began)).Milliseconds() // the steady clock stands still in sleep
	out.close()
	return s.write(folder)
}

func (s runnerState) write(folder string) error {
	data, _ := json.Marshal(s)
	path := filepath.Join(folder, "state.json")
	if err := os.WriteFile(path+".new", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// runnerOut writes the output to a file, and begins it anew when it has grown too big.
type runnerOut struct {
	mu   sync.Mutex
	path string
	f    *os.File
	n    int64
}

func newRunnerOut(path string) (*runnerOut, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	return &runnerOut{path: path, f: f}, err
}

func (o *runnerOut) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.n > runnerMost {
		if err := os.Rename(o.path, o.path+".before"); err == nil {
			if f, err := os.OpenFile(o.path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600); err == nil {
				o.f.Close()
				o.f, o.n = f, 0
			}
		}
	}
	n, _ := o.f.Write(p) // a full disk is no reason to end the command
	o.n += int64(n)
	return len(p), nil
}

func (o *runnerOut) close() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.f.Close()
}
