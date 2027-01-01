package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// TestSavingMeasure says how long a save holds the chat and how much it writes, on a copy of a real chat:
// LUNOKOD_BIG=<a chat's .json> go test -count=1 -v -run TestSavingMeasure .
func TestSavingMeasure(t *testing.T) {
	src := os.Getenv("LUNOKOD_BIG")
	if src == "" {
		t.Skip("LUNOKOD_BIG: a saved chat")
	}
	emptyState(t)
	kept, saved := checkKept, checkSaved
	checkKept, checkSaved, syncWrites = nil, nil, true
	defer func() { checkKept, checkSaved, syncWrites = kept, saved, false }()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(chatsDir(), 0o755)
	path := filepath.Join(chatsDir(), filepath.Base(src))
	os.WriteFile(path, data, 0o600)
	s, err := readChat(path)
	if err != nil {
		t.Fatal(err)
	}
	c := newChat(s.Meta)
	c.restore(s.Items)
	save := func() (lock, disk time.Duration) {
		c.mu.Lock()
		c.items = append(c.items, &Item{ID: fmt.Sprint("x", len(c.items)), Kind: "tool", Tool: "Bash", Result: string(data[:4000]), TS: time.Now()})
		c.index[c.items[len(c.items)-1].ID] = len(c.items) - 1
		start := time.Now()
		c.handOver(false)
		lock = time.Since(start)
		c.mu.Unlock()
		start = time.Now()
		if err := c.file.flush(); err != nil {
			t.Fatal(err)
		}
		return lock, time.Since(start)
	}
	lock, disk := save()
	fmt.Printf("%d items, %d MB. The first save after a start, whole: %s with the lock, %s without\n", len(c.items), len(data)>>20, lock, disk)
	var locks, disks []time.Duration
	for range 100 {
		l, d := save()
		locks, disks = append(locks, l), append(disks, d)
	}
	slices.Sort(locks)
	slices.Sort(disks)
	fmt.Printf("then, 100 saves: with the lock %s (at most %s), without %s (at most %s); %d bytes each\n", locks[50], locks[99], disks[50], disks[99], c.file.tail/100)
}
