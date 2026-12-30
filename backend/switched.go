package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// Switched: what the user has already gone over to, on any of the devices. The app explains a switch to another agent
// once, and warns of money and of what Google keeps the first time only (docs/engines.md, "Switching to another agent"). Not a setting: nobody
// changes it, the server sees it. Kept in switched.json, sent with the list.
type Switched struct {
	Before bool `json:"before"` // a chat, to another agent
	Paid   bool `json:"paid"`   // a chat or a task, to a model paid from the OpenRouter balance
	Google bool `json:"google"` // to Antigravity
}

var (
	switchedMu  sync.Mutex
	switchedNow *Switched
)

func switchedPath() string { return filepath.Join(stateDir, "switched.json") }

// switched never blocks for long: it's called with a chat's lock held.
func switched() Switched {
	switchedMu.Lock()
	defer switchedMu.Unlock()
	return loadSwitched()
}

// loadSwitched: caller holds switchedMu.
func loadSwitched() Switched {
	if switchedNow == nil {
		var s Switched
		if data, err := os.ReadFile(switchedPath()); err == nil {
			if err := json.Unmarshal(data, &s); err != nil {
				log.Printf("switched.json can't be used, a switch is explained once more: %v", err)
			}
		}
		switchedNow = &s
	}
	return *switchedNow
}

// noteSwitched: the user, not an agent, had a chat (or only a task) go over from one model to another.
func noteSwitched(from, to string, chat bool) {
	other := engineOf(from) != engineOf(to)
	addSwitched(Switched{Before: chat && other, Paid: paid(to) && !paid(from), Google: other && engineOf(to) == engineAntigravity})
}

func addSwitched(s Switched) {
	switchedMu.Lock()
	defer switchedMu.Unlock()
	was := loadSwitched()
	s = Switched{s.Before || was.Before, s.Paid || was.Paid, s.Google || was.Google}
	if s == was {
		return
	}
	switchedNow = &s
	if err := writeAside(switchedPath(), mustJSON(s)); err != nil {
		log.Printf("switched.json can't be saved: %v", err)
	}
	listChanged()
}

// backfillSwitched: who switched before this was kept knows it all already; the chats tell. Once.
func backfillSwitched() {
	if _, err := os.Stat(switchedPath()); err == nil {
		return
	}
	var s Switched
	for _, c := range allChats() {
		c.mu.Lock()
		if len(c.meta.Left) > 0 && !c.isRoom() {
			_, left := c.meta.Left[agentID(engineAntigravity)]
			s = Switched{true, s.Paid || paid(c.meta.Model), s.Google || left || c.meta.Engine == engineAntigravity}
		}
		c.mu.Unlock()
	}
	addSwitched(s)
}
