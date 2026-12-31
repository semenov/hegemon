package main

import (
	"bytes"
	"log"
	"os"
	"sync/atomic"
	"time"
)

// Go looks at the computer's time zone once, as a program starts, and the server runs for weeks: after a flight "every morning at 9" would
// come by the old one till the next restart, and a time an agent names would be read by it.

var (
	zoneFile = "/etc/localtime" // macOS and Linux
	zoneIs   []byte             // as it was at the last look; under scheduleStep
	zoneNow  atomic.Pointer[time.Location]
)

// here is the zone the computer has now; nil in zoneNow: the one of the server's start. time.Local itself can't be changed while others read it.
func here() *time.Location {
	if z := zoneNow.Load(); z != nil {
		return z
	}
	return time.Local
}

// followZone takes the zone the computer has now. Caller holds scheduleStep.
func followZone() {
	if _, own := os.LookupEnv("TZ"); own {
		return
	}
	now, err := os.ReadFile(zoneFile)
	if err != nil || bytes.Equal(now, zoneIs) {
		return
	}
	first := zoneIs == nil
	loc, err := time.LoadLocationFromTZData("Local", now)
	if err != nil {
		return
	}
	if zoneIs = now; !first {
		zoneNow.Store(loc)
		log.Print("the computer is in another time zone now")
	}
}
