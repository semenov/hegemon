package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// TestTraffic plays a stretch of real work again, from a copy of the state folder, and counts what one app would
// get, packed as for the relay: the list, the project's chat with most done in it and the busiest task's
// conversation, all open. In a pretend time, so that the pauses between messages are the real ones. Conditions stay
// the same from one version of the server to another (docs/traffic.md):
//
//	LUNOKOD_STATE=<copy> LUNOKOD_TRAFFIC=2026-12-24T19:46:00+07:00 LUNOKOD_TRAFFIC_MIN=60 go test -run TestTraffic -v
func TestTraffic(t *testing.T) {
	from, err := time.Parse(time.RFC3339, os.Getenv("LUNOKOD_TRAFFIC"))
	if err != nil {
		t.Skip("LUNOKOD_TRAFFIC not set")
	}
	mins := 60
	fmt.Sscan(os.Getenv("LUNOKOD_TRAFFIC_MIN"), &mins)
	to := from.Add(time.Duration(mins) * time.Minute)
	synctest.Test(t, func(t *testing.T) { playTraffic(t, from, to) })
}

type trafficCount struct{ n, raw, packed int }

func playTraffic(t *testing.T, from, to time.Time) {
	time.Sleep(time.Until(from))
	readChats()
	files, _ := os.ReadDir(roomsDir())
	for _, f := range files {
		getChat(strings.TrimSuffix(f.Name(), ".json"))
	}
	type step struct {
		at  time.Time
		who *Chat
		do  func()
	}
	var steps []step
	did := map[*Chat]int{}
	for _, c := range append(allChats(), openRooms()...) {
		c.down = true // nothing is saved
		var play []*Item
		for _, it := range slices.Clone(c.items) {
			if !it.TS.Before(from) {
				c.del(it.ID)
				if it.TS.Before(to) {
					play = append(play, it)
				}
			}
		}
		did[c] = len(play)
		for i, it := range play {
			end := it.TS.Add(2 * time.Second)
			if i+1 < len(play) && play[i+1].TS.Before(end) {
				end = play[i+1].TS
			}
			steps = append(steps, step{it.TS, c, func() { c.playItem(it, end) }})
		}
		for _, list := range [][]Todo{c.todos, c.doneTodos} {
			for i := range list {
				evs := list[i].Events
				list[i].Events = nil
				for _, e := range evs {
					at := time.UnixMilli(e.At)
					if at.Before(from) {
						list[i].Events = append(list[i].Events, e)
					} else if at.Before(to) {
						steps = append(steps, step{at, nil, func() {
							c.mu.Lock()
							defer c.mu.Unlock()
							list[i].Events = append(slices.Clone(list[i].Events), e)
							c.emitTodos()
						}})
					}
				}
			}
		}
	}
	sort.SliceStable(steps, func(i, j int) bool { return steps[i].at.Before(steps[j].at) })
	most := func(of []*Chat, n func(*Chat) int) *Chat {
		return slices.MaxFunc(of, func(a, b *Chat) int { return n(a) - n(b) })
	}
	chat := most(allChats(), func(c *Chat) int { return len(c.todos) + len(c.doneTodos) })
	room := most(openRooms(), func(c *Chat) int { return did[c] })

	var mu sync.Mutex
	got := map[string]*trafficCount{}
	count := func(what string) func([]byte) error {
		return func(b []byte) error {
			for _, k := range []string{"list", "snap", "evs"} {
				if bytes.Contains(b, []byte(`"t":"`+k)) {
					what := what + " " + k
					if k == "evs" && bytes.Contains(b, []byte(`"op":"todos`)) {
						what += " with tasks"
					}
					mu.Lock()
					if got[what] == nil {
						got[what] = &trafficCount{}
					}
					c := got[what]
					c.n, c.raw, c.packed = c.n+1, c.raw+len(b), c.packed+len(packMessage(b))
					mu.Unlock()
					return nil
				}
			}
			return nil
		}
	}
	subs := trafficSubs(t, chat, room, count)
	byChat := map[*Chat][]step{}
	for _, s := range steps {
		byChat[s.who] = append(byChat[s.who], s)
	}
	var wg sync.WaitGroup
	for _, steps := range byChat {
		wg.Go(func() {
			for _, s := range steps {
				time.Sleep(time.Until(s.at))
				s.do()
			}
		})
	}
	wg.Wait()
	time.Sleep(time.Minute)
	for _, s := range subs {
		s.stop()
	}
	synctest.Wait()
	total := 0
	for _, k := range sortedKeys(got) {
		c := got[k]
		total += c.packed
		fmt.Printf("%-26s %6d messages %9.2f MB packed, %8d bytes each (%d raw)\n", k, c.n, float64(c.packed)/1e6, c.packed/c.n, c.raw/c.n)
	}
	fmt.Printf("%-26s %6d steps %12.2f MB in %s; chat %s, task %s\n", "all", len(steps), float64(total)/1e6, to.Sub(from), chat.name(), room.meta.Title)
}

func sortedKeys[T any](m map[string]T) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// playItem has an item come as it does from Claude: started, its text or input streamed, done.
func (c *Chat) playItem(it *Item, end time.Time) {
	do := func(f func()) { c.mu.Lock(); f(); c.mu.Unlock() }
	begin := *it
	switch it.Kind {
	case "text", "tool", "thinking":
		begin.State, begin.Text, begin.Result, begin.Input, begin.Pictures = "running", "", "", nil, 0
	case "turn":
		do(func() { c.put(it); c.setStatus("idle", "") })
		return
	default:
		do(func() { c.put(it) })
		if it.Kind == "user" {
			do(func() { c.setStatus("working", "Thinking") })
		}
		return
	}
	do(func() { c.put(&begin) })
	stream, field := it.Text, "text"
	switch it.Kind {
	case "text":
		do(func() { c.setStatus("working", "Writing") })
	case "thinking":
		do(func() { c.setStatus("working", "Thinking") })
	case "tool":
		stream, field = string(it.Input), "input_raw"
	}
	n := int(max(0, time.Until(end))/(40*time.Millisecond)) + 1
	for size := max(20, len(stream)/n+1); len(stream) > 0; {
		k := min(size, len(stream))
		do(func() { c.appendTo(it.ID, field, strings.ToValidUTF8(stream[:k], "")) })
		stream = stream[k:]
		time.Sleep(40 * time.Millisecond)
	}
	if it.Kind == "tool" {
		do(func() {
			mid := begin
			mid.Input = it.Input
			c.put(&mid)
			c.setTool(it.Tool, it.Input)
			c.meta.ContextTokens += 300
			c.emitMeta()
		})
		time.Sleep(max(100*time.Millisecond, time.Until(end)))
	}
	do(func() { c.put(it) })
}

func trafficSubs(t *testing.T, chat, room *Chat, count func(string) func([]byte) error) []*subscriber {
	changes := os.Getenv("LUNOKOD_TRAFFIC_WHOLE") == "" // else as an app from before Dec 24
	list := subscribeList(changes, count("list:"))
	a, err := subscribeChat(chat.meta.ID, 0, changes, true, count("project's chat:"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := subscribeChat(room.meta.ID, 0, changes, true, count("task's chat:"))
	if err != nil {
		t.Fatal(err)
	}
	subs := []*subscriber{list, a, b}
	for _, s := range subs {
		s.start()
	}
	return subs
}
