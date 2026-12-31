package main

import (
	"encoding/json"
	"log"
	"sync"
)

// What's on a device's screen: no notification is sent about that. The iPhone's app hides them itself; Google holds back all notifications of an app
// that gets some and shows none, so an Android says what it shows, POST /api/screen {chat | task | entry}, on each connection, as the page
// changes and as it leaves the screen ({}).
//
// A phone that lost the network says nothing any more, and is found out only by a ping, in some 40 s. So what wasn't sent is kept until
// the device is heard of again (its app asks for something every 15 s), and goes out if the connection ends first.

// A screen is the page on top: one of these, or none of them.
type screen struct {
	Chat  string `json:"chat"`
	Task  string `json:"task"`
	Entry string `json:"entry"` // of the inbox
}

func (s screen) shows(n pushNote) bool {
	switch {
	case s.Entry != "":
		return s.Entry == n.Entry
	case s.Task != "":
		return s.Task == n.Task
	}
	return s.Chat != "" && s.Chat == n.Chat
}

type looking struct {
	pc   *phoneChannel // the connection it said it over
	at   screen
	held []pushNote
}

var (
	onScreenMu sync.Mutex
	onScreen   = map[string]*looking{} // by the device's key
)

// looksAt: POST /api/screen.
func (pc *phoneChannel) looksAt(body []byte) {
	var at screen
	json.Unmarshal(body, &at)
	onScreenMu.Lock()
	defer onScreenMu.Unlock()
	if at == (screen{}) {
		delete(onScreen, string(pc.phoneKey))
		return
	}
	onScreen[string(pc.phoneKey)] = &looking{pc: pc, at: at}
}

// heard: the device asks for something, so it's there and has what came to its page.
func (pc *phoneChannel) heard() {
	onScreenMu.Lock()
	defer onScreenMu.Unlock()
	if l := onScreen[string(pc.phoneKey)]; l != nil {
		l.held = nil
	}
}

// goneFrom: the connection has ended. What was held back goes out after all.
func (pc *phoneChannel) goneFrom() {
	pc.mu.Lock()
	key := pc.phoneKey
	pc.mu.Unlock()
	onScreenMu.Lock()
	l := onScreen[string(key)]
	if l == nil || l.pc != pc {
		onScreenMu.Unlock()
		return
	}
	delete(onScreen, string(key))
	onScreenMu.Unlock()
	if len(l.held) == 0 {
		return
	}
	if d := findDevice(key); d != nil && d.PushToken != "" {
		log.Printf("push to %s: %d held back while it was on the screen, sent now", d.Name, len(l.held))
		for _, n := range l.held {
			go pushTo(*d, n)
		}
	}
}

// holds: what the note is about is on that device's screen, so it isn't sent now.
func holds(d pairedDevice, n pushNote) bool {
	onScreenMu.Lock()
	defer onScreenMu.Unlock()
	l := onScreen[string(d.Key)]
	if l == nil || !l.at.shows(n) {
		return false
	}
	l.held = append(l.held, n)
	return true
}
