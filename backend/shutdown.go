package main

import (
	"context"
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
// SIGUSR1 (tools/restart-serve.sh): the same once no chat has been busy for a few seconds, within a
// minute at most, then launchd starts it again (KeepAlive). What was cut off goes on by itself after the
// start (cut.go, auto.go), so there's no use in waiting longer: it was 10 minutes, and a task works for
// tens of minutes in one turn, so it was cut off all the same (the user, Dec 24).
//
// Onto a new version it restarts by itself, once nothing at all is at work, and the same way as on SIGUSR1 when
// that doesn't come within ten minutes (update.go).

// With stopServing and the engines' own end it comes to a minute at most.
var (
	restartWait  = 50 * time.Second
	restartQuiet = 3 * time.Second // with nothing busy, for the restart to come
	// After this long it's clear that the work won't end by itself in time: from then on it may be cut off
	// between two commands, rather than in the middle of a commit or an install at the end.
	restartLull = 30 * time.Second
)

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
					stopServing(5 * time.Second)
					shutdown("restart")
				}()
				continue
			}
			stopServing(time.Second)
			shutdown(sig.String())
		}
	}()
}

// waitIdle returns once no chat has been busy for restartQuiet; after restartLull, between two commands
// too; after restartWait in any case.
func waitIdle() {
	log.Printf("restart: waiting for the chats to be idle, %s at most", restartWait)
	start := time.Now()
	last := start // when something was busy
	for {
		restarting.Store(true)
		idle, lull := lullNow()
		now := time.Now()
		if !idle {
			last = now
		}
		switch {
		case now.Sub(last) >= restartQuiet:
			return
		case !idle && lull && now.Sub(start) >= restartLull:
			log.Printf("restart: cutting in between two commands, after %s", now.Sub(start).Round(time.Second))
			return
		case now.Sub(start) >= restartWait:
			log.Printf("restart: not waiting any longer")
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

var stopping sync.Mutex // the first to stop the server does it

func shutdown(why string) {
	stopping.Lock()
	log.Printf("stopping (%s): saving chats", why)
	procs, ags := saveAll()
	lastTry()
	// Whoever isn't gone when we are is ended by its leash, with its commands, and the next server waits for that (leash.go).
	for _, p := range procs {
		p.in.close(p.stdin)
		endAgent(p.leash, p.cmd, p.done)
	}
	for _, p := range ags {
		p.stop()
	}
	// Codex's and OpenCode's end what they run when they end.
	var cx *cxServer
	if cxMu.TryLock() { // one that's just starting is ended by its leash
		if cx = cxSrv; cx != nil {
			cx.stop()
		}
		cxMu.Unlock()
	}
	var ocs []*ocServer
	if ocMu.TryLock() {
		if ocSrv != nil {
			ocs = append(ocs, ocSrv)
		}
		for s := range ocGuards {
			ocs = append(ocs, s)
		}
		for _, s := range ocs {
			s.stop()
		}
		ocMu.Unlock()
	}
	deadline, over := context.WithTimeout(context.Background(), 3*time.Second)
	defer over()
	for _, p := range procs {
		select {
		case <-p.done:
		case <-deadline.Done():
		}
	}
	for _, p := range ags {
		select {
		case <-p.gone:
		case <-deadline.Done():
		}
	}
	if cx != nil {
		select {
		case <-cx.gone:
		case <-deadline.Done():
		}
	}
	for _, s := range ocs {
		select {
		case <-s.gone:
		case <-deadline.Done():
		}
	}
	lastTry() // what came meanwhile
	log.Printf("stopped")
	os.Exit(0)
}

// saveAll saves every chat for the last time, and returns the agents they have running.
func saveAll() (procs []*claudeProc, ags []*agProc) {
	save := func(c *Chat) {
		if c.saveTimer != nil {
			c.saveTimer.Stop()
			c.saveTimer = nil
		}
		c.noteCut()
		c.writeNow(true) // whole, for an older server too
		c.down = true    // what its engine says as it ends isn't the chat's any more
		if c.proc != nil {
			c.proc.stopped = true
			procs = append(procs, c.proc)
		}
		if l := c.starting; l != nil { // the messages that wait for it are noted
			c.starting = nil
			close(l.quit)
		}
		if c.ag.p != nil {
			ags = append(ags, c.ag.p)
		}
		c.mu.Unlock()
	}
	var held []*Chat
	for _, c := range everyChat() {
		if c.mu.TryLock() {
			save(c)
		} else {
			held = append(held, c)
		}
	}
	// Those somebody has at the moment, once the others are safe. One that hangs stays as it was last saved, a second or so before it began to;
	// its agent is ended by its leash.
	for end := time.Now().Add(saveWait); len(held) > 0; held = held[1:] {
		if c := held[0]; c.lockWithin(time.Until(end)) {
			save(c)
		} else {
			log.Printf("stopping: chat %s hangs, going without it", c.file.id[:8])
		}
	}
	return procs, ags
}

// lastTry: what the disk hasn't taken yet of the tasks, the links and the inbox, once more.
func lastTry() {
	for _, f := range writeLate() {
		log.Printf("%s: LOST, the disk doesn't take it: %v", f.what, lateError(f.path))
	}
}
