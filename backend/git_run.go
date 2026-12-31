package main

// Every git the server runs has a time by which it's over (hgm-jt667n): a hook, a filter or a network disk that hangs would hold the project,
// or the whole app. When the time is up, all that git had started goes with it. docs/task-copies.md, Git has its time.

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Variables for the tests.
var (
	gitLooks = time.Minute      // for one that only looks; on an overloaded computer a status takes seconds
	gitWorks = 10 * time.Minute // for one that writes files, with the project's hooks and filters: a copy of a large project, git-lfs
	gitGrace = 3 * time.Second  // to put away its lock and what it has half made, before it's killed
)

// errGitLate: the time was up. What git would have said isn't known then, so a "no" may not be made of it where something is removed after.
var errGitLate = errors.New("git didn't finish in time and was stopped (a hook, a filter or a disk that hangs?)")

// gitLong are the commands that write files, or run hooks and filters over many.
var gitLong = []string{"add", "am", "cat-file --filters", "checkout", "cherry-pick", "clone", "commit", "hash-object", "merge", "rebase", "reset", "restore", "revert", "stash", "switch", "worktree"}

// gitCommand is the arguments from the command itself on, without the settings before it.
func gitCommand(args []string) []string {
	for i := 0; i < len(args); i++ {
		if args[i] == "-c" {
			i++
		} else if !strings.HasPrefix(args[i], "-") {
			return args[i:]
		}
	}
	return args
}

// gitTime is how long the command may take.
func gitTime(args []string) time.Duration {
	c := gitCommand(args)
	if len(c) > 0 && slices.Contains(gitLong, c[0]) || len(c) > 1 && slices.Contains(gitLong, c[0]+" "+c[1]) {
		return gitWorks
	}
	return gitLooks
}

type gitSaid struct {
	out  []byte
	err  string // what it said of what went wrong
	code int    // -1: it didn't come to its end by itself
}

// gitRuns is all git of the server but that with other servers (farRunIn, cloning). env: besides what there is.
func gitRuns(long time.Duration, dir string, env []string, in []byte, args ...string) (gitSaid, error) {
	ctx, cancel := context.WithTimeout(context.Background(), long)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // a stop of the server doesn't cut it off halfway; and a group of its own, to be ended whole
	cmd.Env = append(append(os.Environ(), "GIT_EDITOR=true", "GIT_TERMINAL_PROMPT=0", "LC_ALL=C"), env...)
	if in != nil {
		cmd.Stdin = bytes.NewReader(in)
	}
	var out, said bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &said
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) } // git removes its lock then
	cmd.WaitDelay = gitGrace
	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) && ctx.Err() == nil { // git is through, something its hook left running holds the output
		err = nil
	}
	s := gitSaid{out: out.Bytes(), err: strings.TrimSpace(said.String()), code: -1}
	if cmd.ProcessState != nil {
		s.code = cmd.ProcessState.ExitCode()
	}
	if err != nil && ctx.Err() != nil {
		if cmd.Process != nil {
			syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // whoever didn't listen
		}
		s.code, err = -1, errGitLate
		log.Printf("git: stopped after %v: %s", long, clip(strings.Join(args, " "), 200))
	}
	return s, err
}

// git is for the server's own work in a repository: merging, committing, switching. Its filters and hooks hold there. To only look: asksGit.
func git(dir string, args ...string) (string, error) {
	s, err := gitDoes(dir, nil, nil, args...)
	return strings.TrimRight(string(s.out), "\n"), err
}

// gitDoes is git with what it says to the last byte, in on its standard input.
func gitDoes(dir string, env []string, in []byte, args ...string) (gitSaid, error) {
	s, err := gitRuns(gitTime(args), "", env, in, append([]string{"-C", dir, "-c", "core.fsmonitor=false", "-c", "log.showSignature=false"}, args...)...)
	switch {
	case errors.Is(err, errGitLate):
		err = fmt.Errorf("git %s: %w", gitCommand(args)[0], err)
	case err != nil:
		err = fmt.Errorf("git %s: %s", gitCommand(args)[0], clip(cmp.Or(s.err, strings.TrimSpace(string(s.out)), err.Error()), 1500))
	}
	return s, err
}

func gitBytes(dir string, in []byte, args ...string) ([]byte, error) {
	s, err := gitDoes(dir, nil, in, args...)
	if err != nil {
		return nil, err
	}
	return s.out, nil
}

func gitOK(dir string, args ...string) bool {
	_, err := git(dir, args...)
	return err == nil
}

// gitIs is gitOK where a wrong "no" would cost something: with an error git hasn't answered.
func gitIs(dir string, args ...string) (bool, error) {
	s, err := gitDoes(dir, nil, nil, args...)
	if err != nil && s.code > 0 {
		return false, nil
	}
	return err == nil, err
}

// branchOf is the branch the folder is on, "" without git or on none.
func branchOf(dir string) (string, error) {
	s, err := gitDoes(dir, nil, nil, "symbolic-ref", "--short", "-q", "HEAD")
	if err != nil && s.code > 0 {
		return "", nil
	}
	return strings.TrimSpace(string(s.out)), err
}

func gitBranch(dir string) string {
	b, _ := branchOf(dir)
	return b
}

func headOfRepo(dir string) (string, error) {
	s, err := gitDoes(dir, nil, nil, "rev-parse", "-q", "--verify", "HEAD")
	if err != nil {
		if s.code > 0 {
			err = nil
		}
		return "", err
	}
	return strings.TrimSpace(string(s.out)), nil
}

func gitHead(dir string) string {
	h, _ := headOfRepo(dir)
	return h
}
