package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// `hegemon use <name> -- <command>`: holds a thing there's only one of on this Mac (a simulator, the phone,
// a port) while the command runs; others that ask for it wait in line (line.go). For tasks done at once (copies.go), in any
// project. A lock on a file, so it's free as soon as the process ends, however it does.

const useUsage = "usage: hegemon use <name>[,<name>] -- <command>: runs it once nobody else uses these (a simulator, the phone, a port); who comes first goes first"

func locksDir() string { return envOr("HEGEMON_LOCKS", filepath.Join(homeDir, ".hegemon", "locks")) }

func cmdUse(args []string) error {
	i := slices.Index(args, "--")
	if i != 1 || len(args) < 3 {
		return errors.New(useUsage)
	}
	names := strings.Split(strings.ToLower(args[0]), ",")
	slices.Sort(names)
	names = slices.Compact(names)
	if err := os.MkdirAll(locksDir(), 0o700); err != nil {
		return err
	}
	here, _ := os.Getwd()
	var things []*os.File
	for _, n := range names {
		if !nameRe.MatchString(n) {
			return fmt.Errorf("%q can't be a name: letters, digits, '.', '_' and '-'", n)
		}
		f, err := os.OpenFile(filepath.Join(locksDir(), n), os.O_RDWR|os.O_CREATE, 0o600)
		if err != nil {
			return err
		}
		defer f.Close()
		things = append(things, f)
	}
	words := clip(oneLine(shellLine(args[2:])), 200)
	me, err := enterLine(ticket{Names: names, At: time.Now().UnixNano(), Pid: os.Getpid(), Pids: ownPids(), Dir: here, Cmd: words,
		Chat: os.Getenv("HEGEMON_CHAT"), Run: os.Getenv(runEnv), Within: os.Getenv(usingEnv)})
	if err != nil {
		return err
	}
	defer me.leave()
	if err := me.wait(things); err != nil {
		return err
	}
	for _, f := range things { // for those from before there was a line
		f.Truncate(0)
		f.WriteAt([]byte(fmt.Sprintf("%s (pid %d) since %s: %s\n", here, os.Getpid(), time.Now().Format("15:04"), words)), 0)
	}
	cmd := exec.Command(args[2], args[3:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), usingEnv+"="+me.ID)
	if err := cmd.Start(); err != nil {
		return err
	}
	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		for s := range sig {
			cmd.Process.Signal(s)
		}
	}()
	err = cmd.Wait()
	var ended *exec.ExitError
	if errors.As(err, &ended) {
		me.leave()
		os.Exit(max(ended.ExitCode(), 1))
	}
	return err
}
