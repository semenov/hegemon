package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// One process at a time writes the state folder: the server, or a command that changes the files in its place (backup.go,
// pages.go). Two servers would write the same chats over each other, each from its own memory (docs/storage.md, One server).
//
// It's a flock on serve.lock: the system lets go of it when the process ends, however it ends. What the server starts doesn't
// inherit it, since Go opens files close-on-exec.

const (
	lockWait    = 10 * time.Second // the server before may still be saving
	lockService = 10 * time.Minute // launchd and systemd start us again at once; and a version that's only waiting isn't a bad one (watchNew)
	lockCommand = 3 * time.Second
)

func lockPath() string { return filepath.Join(stateDir, "serve.lock") }

// stateLock keeps the open file: closed, also by the garbage collector, it would let go of the lock.
var stateLock *os.File

// lockState takes the state folder for this process, waiting for it if need be; what says who we are to the others.
func lockState(what string, wait time.Duration) error {
	for end := time.Now().Add(wait); ; time.Sleep(200 * time.Millisecond) {
		err := tryLockState(what)
		if err == nil || !errors.As(err, new(stateTaken)) || time.Now().After(end) {
			return err
		}
	}
}

func unlockState() {
	if stateLock != nil {
		stateLock.Close()
		stateLock = nil
	}
}

type stateTaken struct{ by string }

func (e stateTaken) Error() string {
	return fmt.Sprintf("%s is already at work on the chats in %s; two at once would damage them", e.by, tildePath(stateDir))
}

func tryLockState(what string) error {
	f, err := os.OpenFile(lockPath(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	for {
		if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != syscall.EINTR {
			break
		}
	}
	if err == syscall.EWOULDBLOCK {
		defer f.Close()
		data := make([]byte, 200)
		n, _ := f.ReadAt(data, 0)
		return stateTaken{orAnother(strings.TrimSpace(string(data[:n])))}
	}
	if err != nil { // a disk that knows no locks (some network ones): that's no reason not to work
		log.Printf("%s can't be locked, so a second server wouldn't be noticed: %v", lockPath(), err)
	}
	ours, err := f.Stat()
	if now, nerr := os.Stat(lockPath()); err != nil || nerr != nil || !os.SameFile(ours, now) { // deleted meanwhile, with the folder (uninstall)
		f.Close()
		return stateTaken{orAnother("")}
	}
	// A server from before the lock (Dec 27) has only its socket. A dead one's refuses.
	if conn, err := net.DialTimeout("unix", socketPath(), time.Second); err == nil {
		conn.Close()
		f.Close()
		return stateTaken{orAnother("")}
	}
	f.Truncate(0)
	f.WriteAt(fmt.Appendf(nil, "%s (process %d)\n", what, os.Getpid()), 0)
	stateLock = f
	return nil
}

func orAnother(who string) string {
	if who == "" {
		return "another hegemon serve"
	}
	return who
}

// lockForServing is the server's first step, before it writes anything.
func lockForServing() error {
	const me = "hegemon serve"
	err := tryLockState(me)
	if !errors.As(err, new(stateTaken)) {
		return err
	}
	wait := lockWait
	if ownService() != "" {
		wait = lockService
	}
	log.Printf("%v; waiting for it to end, %s at most", err, wait)
	return lockState(me, wait)
}
