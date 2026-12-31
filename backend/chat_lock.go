package main

import (
	"log"
	"runtime"
	"strings"
	"time"
)

// One chat whose lock is held for long (an agent that doesn't answer, a disk that hangs) stops only itself. What goes over all the
// chats doesn't wait for it: the app's list shows it as it was last seen (seen), the server's stop and its update pass it by.
// It's noted in the log once, with where every goroutine stands.

var (
	seenWait = 300 * time.Millisecond // the list waits so long for a chat
	saveWait = 3 * time.Second        // the server's stop, for all that are held
	heldMost = 30 * time.Second       // from then on it's in the log
)

// lockWithin takes the chat's lock, if it's free within d.
func (c *Chat) lockWithin(d time.Duration) bool {
	step := 100 * time.Microsecond
	for end := time.Now().Add(d); !c.mu.TryLock(); step = min(2*step, 20*time.Millisecond) {
		if time.Now().After(end) {
			return false
		}
		time.Sleep(step)
	}
	return true
}

// lockSoon is lockWithin for whoever goes over all the chats, again and again: one that's known to be held isn't waited for.
func (c *Chat) lockSoon() bool {
	if c.mu.TryLock() {
		return true
	}
	if !c.lockHeld.Load() && c.lockWithin(seenWait) {
		return true
	}
	c.watchLock()
	return false
}

// watchLock waits till the chat's lock is free, one goroutine for a chat: then the list is read anew. If that takes long, the log says so.
func (c *Chat) watchLock() {
	if !c.lockHeld.CompareAndSwap(false, true) {
		return
	}
	go func() {
		since := time.Now()
		late := time.AfterFunc(heldMost, func() {
			log.Printf("chat %s: its lock has been held for %s, where all goroutines stand follows", c.file.id[:8], heldMost)
			log.Print(whereAllStand())
		})
		c.mu.Lock()
		c.lockHeld.Store(false)
		c.mu.Unlock()
		if !late.Stop() {
			log.Printf("chat %s: its lock is free again, after %s", c.file.id[:8], time.Since(since).Round(time.Second))
		}
		listChanged()
	}()
}

// watchLocks looks for such chats also when nobody asks for the list.
func watchLocks() {
	for range time.Tick(10 * time.Second) {
		for _, c := range everyChat() {
			if c.lockSoon() {
				c.mu.Unlock()
			}
		}
	}
}

// whereAllStand is the functions every goroutine is in, by our source alone: nothing of what's in the chats.
func whereAllStand() string {
	buf := make([]byte, 4<<20)
	buf = buf[:runtime.Stack(buf, true)]
	var b strings.Builder
	for _, l := range strings.Split(string(buf), "\n") {
		if strings.HasPrefix(l, "\t") {
			l, _, _ = strings.Cut(l, " +0x")
		} else if i := strings.LastIndex(l, "("); i > 0 && !strings.HasPrefix(l, "goroutine ") { // what it was called with: only addresses, and no use
			l = l[:i]
		}
		b.WriteString(l + "\n")
	}
	return strings.TrimSpace(b.String())
}

// seen is what f says of the chat, asked with its lock held; if somebody holds that for long, what it said last. Not called with it held.
func seen[T any](c *Chat, what string, f func() T) (v T) {
	if c.lockSoon() {
		defer c.mu.Unlock()
		v = f()
		c.last.Store(what, v)
		return v
	}
	if was, ok := c.last.Load(what); ok {
		return was.(T)
	}
	return v
}
