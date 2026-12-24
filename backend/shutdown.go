package main

import (
	"log"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// Stopping and restarting the service without losing anything (Dec 18: a restart from the
// script, a fixed 30 s after it was asked for, killed the server a second after a message came
// in: the message wasn't saved yet (saves wait a second), and its Claude, in a session of its
// own, went on answering into nothing).
//
// SIGTERM or SIGINT (launchctl kickstart -k, Ctrl-C): save every chat now, stop the Claudes, exit.
// SIGUSR1 (tools/restart-serve.sh): the same once no chat has been busy for a few seconds (at
// most restartWait), then launchd starts it again (KeepAlive).
//
// Onto a new version it restarts by itself, once nothing at all is at work (update.go).

const restartWait = 10 * time.Minute

// restarting: no more tasks are started, or the queue would never be idle; it goes on after the start
// (auto.go).
var restarting atomic.Bool

func handleSignals() {
	ch := make(chan os.Signal, 2)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT, syscall.SIGUSR1)
	go func() {
		for sig := range ch {
			if sig == syscall.SIGUSR1 {
				go func() {
					waitIdle()
					shutdown("restart")
				}()
				continue
			}
			shutdown(sig.String())
		}
	}()
}

// waitIdle returns once no chat has been busy for 3 s in a row, or after restartWait.
func waitIdle() {
	log.Printf("restart asked: waiting for the chats to be idle")
	deadline := time.Now().Add(restartWait)
	quiet := 0
	for time.Now().Before(deadline) && quiet < 3 {
		restarting.Store(true)
		busy := false
		for _, c := range append(allChats(), openRooms()...) {
			c.mu.Lock()
			if c.busy() || len(c.queued) > 0 {
				busy = true
			}
			c.mu.Unlock()
		}
		if busy {
			quiet = 0
		} else {
			quiet++
		}
		time.Sleep(time.Second)
	}
}

var stopping sync.Mutex // the first to stop the server does it

func shutdown(why string) {
	stopping.Lock()
	log.Printf("stopping (%s): saving chats", why)
	var procs []*claudeProc
	for _, c := range append(allChats(), openRooms()...) {
		c.mu.Lock()
		if c.saveTimer != nil {
			c.saveTimer.Stop()
			c.saveTimer = nil
		}
		c.writeLocked()
		if c.proc != nil {
			c.proc.stopped = true
			procs = append(procs, c.proc)
		}
		c.mu.Unlock()
	}
	// Claude runs in a session of its own, so it doesn't go with us: end it, or it answers on
	// with nobody reading.
	for _, p := range procs {
		p.stdin.Close()
		syscall.Kill(-p.cmd.Process.Pid, syscall.SIGTERM)
	}
	deadline := time.After(3 * time.Second)
	for _, p := range procs {
		select {
		case <-p.done:
		case <-deadline:
		}
	}
	for _, p := range procs {
		syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
	}
	log.Printf("stopped")
	os.Exit(0)
}
