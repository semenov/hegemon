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
// a port) while the command runs; another that asks for it waits. For tasks done at once (copies.go), in any
// project. A lock on a file, so it's free as soon as the process ends, however it does.

const useUsage = "usage: hegemon use <name>[,<name>] -- <command>: runs it once nobody else uses these (a simulator, the phone, a port)"

func locksDir() string { return envOr("HEGEMON_LOCKS", filepath.Join(homeDir, ".hegemon", "locks")) }

func cmdUse(args []string) error {
	i := slices.Index(args, "--")
	if i != 1 || len(args) < 3 {
		return errors.New(useUsage)
	}
	names := strings.Split(strings.ToLower(args[0]), ",")
	slices.Sort(names) // everyone in the same order, or two could wait for each other
	names = slices.Compact(names)
	if err := os.MkdirAll(locksDir(), 0o700); err != nil {
		return err
	}
	here, _ := os.Getwd()
	for _, n := range names {
		if !nameRe.MatchString(n) {
			return fmt.Errorf("%q can't be a name: letters, digits, '.', '_' and '-'", n)
		}
		f, err := os.OpenFile(filepath.Join(locksDir(), n), os.O_RDWR|os.O_CREATE, 0o600)
		if err != nil {
			return err
		}
		defer f.Close()
		for try := 0; ; try++ {
			err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
			if err == nil {
				break
			}
			if err != syscall.EWOULDBLOCK && err != syscall.EINTR {
				return err
			}
			if try%60 == 0 {
				by, _ := os.ReadFile(f.Name())
				fmt.Fprintf(os.Stderr, "waiting for %s, used by %s\n", n, strings.TrimSpace(string(by)))
			}
			time.Sleep(500 * time.Millisecond)
		}
		f.Truncate(0)
		f.WriteAt([]byte(fmt.Sprintf("%s (pid %d) since %s: %s\n", here, os.Getpid(), time.Now().Format("15:04"), clip(strings.Join(args[2:], " "), 200))), 0)
	}
	cmd := exec.Command(args[2], args[3:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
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
	err := cmd.Wait()
	var ended *exec.ExitError
	if errors.As(err, &ended) {
		os.Exit(max(ended.ExitCode(), 1))
	}
	return err
}
