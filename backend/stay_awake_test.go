package main

import (
	"strings"
	"testing"
)

// The switch holds the computer and lets it go; one that was ended from outside is started again.
func TestStayAwake(t *testing.T) {
	emptyState(t)
	was, looked := sleepIs.Load(), sleepLooked.Load()
	sleepIs.Store(&sleepState{})
	sleepLooked.Store(1)
	held, begun := 0, 0
	var end chan struct{}
	powerMu.Lock()
	holdOnPower = func() (func(), <-chan struct{}, error) {
		held, begun, end = held+1, begun+1, make(chan struct{})
		return func() { held-- }, end, nil
	}
	powerMu.Unlock()
	t.Cleanup(func() {
		patch(t, `{"stay_awake":false}`)
		stayOnPower()
		powerMu.Lock()
		holdOnPower = awakeOnPower
		powerMu.Unlock()
		sleepIs.Store(was)
		sleepLooked.Store(looked)
	})
	is := func(what string, h, b int) {
		t.Helper()
		stayOnPower()
		powerMu.Lock()
		defer powerMu.Unlock()
		if held != h || begun != b {
			t.Fatalf("%s: held %d, begun %d", what, held, begun)
		}
	}
	is("by default", 0, 0)
	if !patch(t, `{"stay_awake":true}`).StayAwake {
		t.Fatal("not kept")
	}
	is("on", 1, 1)
	is("still on", 1, 1)
	patch(t, `{"push_done":true}`)
	is("another setting", 1, 1)
	powerMu.Lock()
	held--
	close(end)
	powerMu.Unlock()
	is("ended from outside", 1, 2)
	patch(t, `{"stay_awake":false}`)
	is("off", 0, 2)
	sleepIs.Store(nil)
	patch(t, `{"stay_awake":true}`)
	is("where it can't be", 0, 2)
	if s := listNow().rest["sleep"]; s != "null" {
		t.Fatal(s)
	}
	sleepIs.Store(&sleepState{Laptop: true})
	if s := listNow().rest["sleep"]; !strings.Contains(s, `"laptop":true`) {
		t.Fatal(s)
	}
}
