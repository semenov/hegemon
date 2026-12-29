package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMeasure is how much memory and time the history takes (docs/storage.md, "How much it takes"), on a copy of a state folder:
//
//	TOWER_STATE=<the copy> TOWER_MEASURE=1 go test -count=1 -v -run 'TestMeasure$' .
//
// TestMeasurePages, the same way, first puts the old parts into pages, and sees to it that nothing is lost or changed.
// It writes into the copy (saves, backups).
func TestMeasure(t *testing.T) {
	if os.Getenv("TOWER_MEASURE") == "" || os.Getenv("TOWER_STATE") == "" {
		t.Skip("measures a copy of a state folder")
	}
	syncWrites = false
	tailsReady.Store(true)
	live := func() float64 {
		runtime.GC()
		debug.FreeOSMemory()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return float64(m.HeapAlloc) / 1e6
	}
	say := func(what string, a ...any) {
		fmt.Printf("%-46s %s\n", what, fmt.Sprintln(a...)[:len(fmt.Sprintln(a...))-1])
	}
	took := func(f func()) time.Duration {
		s := time.Now()
		f()
		return time.Since(s).Round(100 * time.Microsecond)
	}
	mb := func(f float64) string { return fmt.Sprintf("%.0f MB", f) }

	base := live()
	d := took(readChats)
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	say("start: read the chats", d, "asked of the system:", mb(float64(m.HeapSys)/1e6))
	chatsLive := live()
	say("live after the start", mb(chatsLive-base))

	say("the list", took(func() { summaries() }))
	var big *Chat
	for _, c := range allChats() {
		if big == nil || len(c.items) > len(big.items) {
			big = c
		}
	}
	var snap []byte
	say("open the longest chat", took(func() { big.mu.Lock(); snap = big.snapshot(); big.mu.Unlock() }), len(big.items), "items, sent:", mb(float64(len(snap))/1e6))
	var s struct{ Items []*Item }
	json.Unmarshal(snap, &s)
	if len(s.Items) > 0 {
		var resp any
		d := took(func() { _, resp = earlierItems(big.meta.ID, s.Items[0].ID, true) })
		say("load earlier", d, mb(float64(len(mustJSON(resp)))/1e6))
		mid := big.items[len(big.items)/2].ID
		say("load earlier, from the middle", took(func() { earlierItems(big.meta.ID, mid, true) }))
	}
	s.Items, snap = nil, nil

	all := allChats()
	first := took(func() {
		for _, c := range all {
			c.mu.Lock()
			c.writeLocked()
			c.mu.Unlock()
		}
	})
	kept := live()
	say("first save of every chat", first, "live more:", mb(kept-chatsLive))
	big.mu.Lock()
	big.put(&Item{ID: "measure", Kind: "notice", Text: "x"})
	d = took(func() { big.handOver(false) })
	big.mu.Unlock()
	big.file.flush()
	say("one save of the longest, its lock held", d)

	files, _ := filepath.Glob(filepath.Join(roomsDir(), "*.json"))
	var times []time.Duration
	total := took(func() {
		for _, f := range files {
			times = append(times, took(func() {
				if c := getChat(strings.TrimSuffix(filepath.Base(f), ".json")); c != nil {
					c.mu.Lock()
					c.snapshot()
					c.mu.Unlock()
				}
			}))
		}
	})
	slices.Sort(times)
	stay := len(openRooms())
	for _, r := range openRooms() {
		r.lastUse, r.asked = time.Time{}, time.Time{}
		restRoom(r)
	}
	withRooms := live()
	if len(times) > 0 {
		say("open every task's conversation once", total, "median", times[len(times)/2], "most", times[len(times)-1], "live more, once they're left:", mb(withRooms-kept), "of", stay, "stay:", len(openRooms()))
	}

	for i := range 2 {
		var b backup
		d := took(func() { b, _ = makeBackup(time.Now().Add(time.Duration(i*24) * time.Hour).Format("2006-01-02")) })
		size := int64(0)
		filepath.WalkDir(b.dir, func(p string, d os.DirEntry, err error) error {
			if fi, e := d.Info(); err == nil && e == nil && !fi.IsDir() {
				size += fi.Size()
			}
			return nil
		})
		say(fmt.Sprintf("daily copy %d", i+1), d, len(b.Files), "files,", mb(float64(size)/1e6))
		if b.dir != "" {
			defer os.RemoveAll(b.dir)
		}
	}

	// The events kept for a device that comes back: the project with the most tasks says 500 times that they changed.
	var most *Chat
	for _, c := range all {
		if most == nil || len(c.doneTodos) > len(most.doneTodos) {
			most = c
		}
	}
	before := live()
	most.mu.Lock()
	for range 500 {
		most.emitTodos()
	}
	most.mu.Unlock()
	say("500 changes of its tasks, kept as events", "live more:", mb(live()-before), "tasks:", len(most.todos)+len(most.doneTodos))
	most.ring = nil

	// What it's made of: each is taken away, and the memory looked at again.
	everyone := append(allChats(), openRooms()...)
	now := live()
	part := func(what string, f func(*Item)) {
		for _, c := range everyone {
			for _, it := range c.items {
				f(it)
			}
			for _, k := range c.file.kept {
				f(&k.Item)
			}
		}
		after := live()
		say("  of it "+what, mb(now-after))
		now = after
	}
	say("live in all", mb(now-base))
	part("commands' output", func(it *Item) { it.Result = "" })
	part("commands' input", func(it *Item) { it.Input = nil })
	part("pictures' previews", func(it *Item) { it.Images = nil })
	part("texts and summaries", func(it *Item) { it.Text, it.Summary = "", "" })
	for _, c := range everyone {
		c.file.kept, c.file.queue.jobs = nil, nil
	}
	after := live()
	say("  of it the copies as last saved", mb(now-after))
	now = after
	for _, c := range everyone {
		c.items, c.index = nil, nil
	}
	after = live()
	say("  of it the items themselves", mb(now-after))
	now = after
	taskStore.Lock()
	taskStore.byID, taskStore.written = nil, nil
	taskStore.Unlock()
	for _, c := range everyone {
		c.todos, c.doneTodos, c.ring = nil, nil, nil
	}
	say("  of it the tasks", mb(now-live()))
	runtime.KeepAlive(everyone)
}

func TestMeasurePages(t *testing.T) {
	if os.Getenv("TOWER_MEASURE") == "" || os.Getenv("TOWER_STATE") == "" {
		t.Skip("changes a copy of a state folder")
	}
	syncWrites, ownsState = true, true
	tailsReady.Store(true)
	pagesReady.Store(true)
	type sum struct {
		items int
		hash  [32]byte
	}
	sums := func(c *Chat) sum {
		c.mu.Lock()
		defer c.mu.Unlock()
		h := sha256.New()
		all := c.whole()
		for _, it := range all {
			if it.Kind == "fresh" { // a sum, added up in another order: the last digit may differ
				it.CostUSD = math.Round(it.CostUSD*1e6) / 1e6
			}
			h.Write(mustJSON(it))
		}
		return sum{len(all), [32]byte(h.Sum(nil))}
	}
	load := func() (all []*Chat) {
		chats, rooms = map[string]*Chat{}, map[string]*Chat{}
		readChats()
		files, _ := filepath.Glob(filepath.Join(roomsDir(), "*.json"))
		for _, f := range files {
			getChat(strings.TrimSuffix(filepath.Base(f), ".json"))
		}
		return append(allChats(), openRooms()...)
	}
	before := map[string]sum{}
	items := 0
	for _, c := range load() {
		before[c.meta.ID] = sums(c)
		items += before[c.meta.ID].items
	}
	start, pages := time.Now(), 0
	var most time.Duration
	for _, c := range append(allChats(), openRooms()...) {
		for {
			s := time.Now()
			made, err := c.makePage()
			if err != nil {
				t.Fatal(err)
			}
			if !made {
				break
			}
			pages++
			most = max(most, time.Since(s))
		}
		c.foldTail()
	}
	fmt.Printf("%d pages in %s, one at most %s\n", pages, time.Since(start).Round(time.Millisecond), most.Round(time.Millisecond))
	again := load()
	if len(again) != len(before) {
		t.Fatalf("%d chats of %d", len(again), len(before))
	}
	for _, c := range again {
		if now := sums(c); now != before[c.meta.ID] {
			t.Errorf("chat %s: %d items, had %d, or they differ", c.meta.ID, now.items, before[c.meta.ID].items)
		}
	}
	fmt.Printf("%d chats, %d items compared\n", len(again), items)
}
