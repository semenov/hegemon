package main

import (
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// The computer as a server: with the settings' switch on it doesn't fall asleep by itself while it's plugged in, so that a phone always
// reaches it. Apart from keepAwake (auto.go), which holds it for the time of work, on battery too. docs/projects-list.md, Settings.

var (
	powerMu   sync.Mutex
	powerStop func()          // lets it sleep again; nil: not held
	powerEnd  <-chan struct{} // closed when what held it has ended

	holdOnPower = awakeOnPower // the tests' own
)

// stayOnPower does as the setting says; every few seconds too, so what held it and was ended by somebody starts again.
func stayOnPower() {
	powerMu.Lock()
	defer powerMu.Unlock()
	if powerStop != nil {
		select {
		case <-powerEnd:
			powerStop = nil
		default:
		}
	}
	want := settings().StayAwake && sleepShown() != nil
	switch {
	case want && powerStop == nil:
		stop, ended, err := holdOnPower()
		if err != nil {
			log.Printf("the computer may fall asleep while plugged in: %v", err)
			return
		}
		powerStop, powerEnd = stop, ended
	case !want && powerStop != nil:
		powerStop()
		powerStop = nil
	}
}

// sleepState is the computer's sleep as the app has to know it. In the list it's "sleep", null where the switch would do nothing.
type sleepState struct {
	Laptop bool `json:"laptop"` // it has a lid, and a closed one puts it to sleep all the same
	Off    bool `json:"off"`    // sleep is off altogether, by another program or the user
}

var (
	sleepIs     atomic.Pointer[sleepState]
	sleepLooked atomic.Int64 // unix seconds
)

func sleepShown() *sleepState {
	if sleepLooked.Load() == 0 {
		lookAtSleep()
	}
	return sleepIs.Load()
}

// lookAtSleep asks the system once a minute.
func lookAtSleep() {
	now, last := time.Now().Unix(), sleepLooked.Load()
	if now-last < 60 {
		return
	}
	is, was := sleepNow(), sleepIs.Load()
	sleepIs.Store(is)
	sleepLooked.Store(now)
	if last > 0 && is != nil && was != nil && *is != *was {
		listChanged()
	}
}
