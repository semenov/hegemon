package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// How the work goes, on a phone whose app is closed (hgm-jeecrj; docs/lock-screen.md): an activity on the lock screen and in the Dynamic Island while
// tasks are being done, and the widget. All of it is one Glance (note_answer.go), sealed as notifications are; the relay and Apple see that something
// is being worked on, not what.
//
// One activity for all the tasks: ten at once would be ten cards. It's put there by the app if that's open, else by a push, once for each stretch
// of work: from the first task that begins until none has been done for a minute. Whoever wipes it away has seen it, and gets it again with the next stretch.

// live is what a phone gave for it.
type live struct {
	Start string `json:"start,omitempty"` // the address that puts an activity on its screen
	ID    string `json:"id,omitempty"`    // the activity there now
	To    string `json:"to,omitempty"`    // and its own address; "": none
	At    int64  `json:"at,omitempty"`    // since when, unix s
	For   int64  `json:"for,omitempty"`   // the stretch of work (Glance.Since) it was there for already
}

// What an app says it can (AppVersion.can): it has the widget and keeps a glance.
const canGlance = "glance"

const (
	liveEvery     = 10 * time.Second // what counts goes at once, that is within this
	liveSteps     = 30 * time.Second // a mere step waits longer: Apple slows down whoever sends too much
	liveBeat      = 15 * time.Minute // so that a phone can tell "nothing new" from "the computer is gone"
	liveRest      = time.Minute      // without a task: the stretch is over
	liveOld       = 8 * time.Hour    // iOS ends an activity then
	liveKeep      = 15 * 60          // s, the last word on the screen
	widgetEvery   = 20 * time.Minute // iOS lets an app be woken a few times an hour
	liveStartWait = 20 * time.Second // the app may be open and do it itself
)

var liveNow = struct {
	sync.Mutex
	read  bool
	since int64 // the stretch of work under way; 0: none
	idle  time.Time
	sent  map[string]liveSent // by device: to the activity
	told  map[string]liveSent // to the widget, also with a notification
}{sent: map[string]liveSent{}, told: map[string]liveSent{}}

type liveSent struct {
	of string // activity
	g  Glance
	at time.Time
	// The type that didn't get through; it goes again in a minute.
	failed string
	unsure bool // what's there isn't known: the server has just started
}

func workPath() string { return filepath.Join(stateDir, "work.json") }

func workSince() int64 {
	liveNow.Lock()
	defer liveNow.Unlock()
	return workRead()
}

// workRead: caller holds liveNow. A restart in the middle of the work doesn't begin another stretch.
func workRead() int64 {
	if !liveNow.read {
		liveNow.read = true
		var f struct{ Since int64 }
		if data, err := os.ReadFile(workPath()); err == nil {
			json.Unmarshal(data, &f)
		}
		liveNow.since, liveNow.idle = f.Since, time.Now()
	}
	return liveNow.since
}

// workGoes notes whether tasks are being done, and says since when.
func workGoes(working bool, now time.Time) int64 {
	liveNow.Lock()
	defer liveNow.Unlock()
	was := workRead()
	switch {
	case working:
		liveNow.idle = time.Time{}
		if was == 0 {
			liveNow.since = now.Unix()
		}
	case was != 0 && liveNow.idle.IsZero():
		liveNow.idle = now
	case was != 0 && now.Sub(liveNow.idle) >= liveRest:
		liveNow.since = 0
	}
	if liveNow.since != was {
		if err := writeAside(workPath(), mustJSON(map[string]int64{"since": liveNow.since})); err != nil {
			log.Printf("%s isn't saved: %v", workPath(), err)
		}
	}
	return liveNow.since
}

// noteLive: POST /api/live. {start}: the address for putting one there; {id, to}: one is there, and its address; {id, over}: it's gone.
func noteLive(from, body []byte) (int, any) {
	var in struct {
		Start, ID, To string
		Over          bool
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	since := workSince()
	changeDevice(func(d *pairedDevice) bool {
		if string(d.Key) != string(from) {
			return false
		}
		l := live{}
		if d.Live != nil {
			l = *d.Live
		}
		was := l
		if in.Start != "" {
			l.Start = in.Start
		}
		switch {
		case in.ID == "":
		case in.Over && in.ID == l.ID:
			l.ID, l.To = "", ""
		case !in.Over && in.To != "":
			if l.ID != in.ID {
				l.At = time.Now().Unix()
			}
			l.ID, l.To, l.For = in.ID, in.To, max(l.For, since)
		}
		if l == was {
			return false
		}
		d.Live = &l
		return true
	})
	return 200, map[string]bool{"ok": true}
}

func changeLive(id string, change func(*live)) {
	changeDevice(func(d *pairedDevice) bool {
		if d.ID != id || d.Live == nil {
			return false
		}
		l := *d.Live
		change(&l)
		if l == *d.Live {
			return false
		}
		d.Live = &l
		return true
	})
}

func widgetTold(device string, g Glance) {
	liveNow.Lock()
	defer liveNow.Unlock()
	liveNow.told[device] = liveSent{g: g, at: time.Now()}
}

// sameGlance: nothing in it has changed but the time; steps: nor what the tasks are at.
func sameGlance(a, b Glance, steps bool) bool {
	a.At, b.At = 0, 0
	a.Talking, b.Talking = 0, 0
	if !steps {
		strip := func(g *Glance) {
			g.Tasks = slices.Clone(g.Tasks)
			for i := range g.Tasks {
				g.Tasks[i].Step = ""
			}
		}
		strip(&a)
		strip(&b)
	}
	return string(mustJSON(a)) == string(mustJSON(b))
}

// What is to be sent to a phone now, if anything: the relay's type, whether at once.
func liveDue(l live, g Glance, last liveSent, now time.Time) (kind string, high bool) {
	failed := ""
	if last.of == l.ID {
		failed = last.failed
	}
	switch {
	case l.To != "" && failed == "end" && (g.Since == 0 || last.g.Since == g.Since) && now.Sub(last.at) < liveRest:
	case l.To != "" && g.Since == 0:
		return "end", true
	case l.To != "" && now.Unix()-l.At > int64(liveOld/time.Second):
		return "end", true
	case l.To != "":
		if last.of != l.ID {
			return "live", false
		}
		ago := now.Sub(last.at)
		switch {
		case !sameGlance(last.g, g, false):
			return "live", g.Waiting > last.g.Waiting
		case failed != "" && ago >= liveRest:
			return "live", g.Waiting > 0
		case !sameGlance(last.g, g, true) && ago >= liveSteps, ago >= liveBeat:
			return "live", false
		}
	case l.Start != "" && g.Working > 0 && g.Since != 0 && l.For != g.Since && now.Unix()-g.Since >= int64(liveStartWait/time.Second):
		return "start", true
	}
	return "", false
}

func liveLoop() {
	for range time.Tick(liveEvery) {
		liveStep(time.Now())
	}
}

func liveStep(now time.Time) {
	working := false
	for _, c := range allChats() {
		if !c.lockSoon() {
			continue
		}
		working = working || !c.deleted && slices.ContainsFunc(c.todos, func(t Todo) bool { return t.Running })
		c.mu.Unlock()
	}
	workGoes(working, now)
	about := relayAbout.Load()
	if about == nil || !slices.Contains(about.Can, "apple_live") {
		return // a relay from before would send it as an ordinary notification
	}
	made := map[string]Glance{} // by language
	for _, d := range loadDevices() {
		if d.PushEnv == "" || d.PushToken == "" && d.Live == nil || !mayAll(d.ID) {
			continue
		}
		g, ok := made[d.PushLang]
		if !ok {
			g = glanceNow(d.PushLang)
			made[d.PushLang] = g
		}
		liveNow.Lock()
		sent, told := liveNow.sent[d.ID], liveNow.told[d.ID]
		if _, known := liveNow.told[d.ID]; !known { // a new start: what it shows may well be true, so there's no hurry
			liveNow.told[d.ID] = liveSent{g: g, at: now, unsure: true}
			told = liveNow.told[d.ID]
		}
		liveNow.Unlock()
		if d.Live != nil {
			if kind, high := liveDue(*d.Live, g, sent, now); kind != "" {
				sendLive(d, g, kind, high, now)
			}
		}
		if d.PushToken != "" && slices.Contains(d.Can, canGlance) && now.Sub(told.at) >= widgetEvery && (told.unsure || !sameGlance(told.g, g, false)) {
			widgetTold(d.ID, g) // also if it fails: another try in a while
			if gone, _, err := sendGlance(d, g, "quiet", d.PushToken, false); err != nil {
				log.Printf("widget of %s: %v", d.Name, err)
				if gone {
					dropPushToken(d.Key, d.PushToken)
				}
			}
		}
	}
}

func sendLive(d pairedDevice, g Glance, kind string, high bool, now time.Time) {
	to := d.Live.To
	if kind == "start" {
		to = d.Live.Start
		changeLive(d.ID, func(l *live) { l.For = g.Since }) // before: twice is worse than not at all
	}
	gone, again, err := sendGlance(d, g, kind, to, high)
	sent := liveSent{of: d.Live.ID, g: g, at: now}
	if err != nil && again {
		sent.failed = kind
	}
	liveNow.Lock()
	liveNow.sent[d.ID] = sent
	liveNow.Unlock()
	if err != nil {
		log.Printf("lock screen of %s: %s: %v", d.Name, kind, err)
	} else if kind != "live" {
		log.Printf("lock screen of %s: %s", d.Name, kind)
	}
	if gone && kind == "start" {
		changeLive(d.ID, func(l *live) {
			if l.Start == to {
				l.Start = ""
			}
		})
	} else if gone || kind == "end" && sent.failed == "" { // without its address "at work" would stand there for hours
		changeLive(d.ID, func(l *live) {
			if l.To == to {
				l.ID, l.To = "", ""
			}
		})
	}
}

// clearGlance: a device was taken off the list, and doesn't know it while its app is closed. What it shows of the work goes from its screen.
func clearGlance(d pairedDevice) {
	about := relayAbout.Load()
	if about == nil || !slices.Contains(about.Can, "apple_live") || d.PushEnv == "" {
		return
	}
	send := func(kind, to string) {
		if _, _, err := sendGlance(d, Glance{At: time.Now().Unix()}, kind, to, true); err != nil {
			log.Printf("lock screen of %s: %s: %v", d.Name, kind, err)
		}
	}
	if d.Live != nil && d.Live.To != "" {
		send("end", d.Live.To)
	}
	if d.PushToken != "" && slices.Contains(d.Can, canGlance) {
		send("quiet", d.PushToken)
	}
}

// takenOff is the devices this very server took off the list: the app clears one's screen itself (removeDevice), one that left knows.
var takenOff sync.Map

// clearRevoked does it for those taken off by another process: `lunokod devices revoke` in a terminal.
func clearRevoked(were, now []pairedDevice) {
	for _, d := range were {
		if slices.ContainsFunc(now, func(o pairedDevice) bool { return o.ID == d.ID }) {
			continue
		}
		if _, own := takenOff.LoadAndDelete(d.ID); !own {
			clearGlance(d)
		}
	}
}

func sendGlance(d pairedDevice, g Glance, kind, to string, high bool) (gone, again bool, err error) {
	id, err := loadIdentity()
	if err != nil {
		return false, false, err
	}
	key, err := pushKey(id, d.Key)
	if err != nil {
		return false, false, err
	}
	// In an activity's update the box lies inside Apple's own 4 KB with a little more around it than in a notification.
	box, err := sealBox(key, id.macID(), g.fit(maxBoxPlain-160))
	if err != nil {
		return false, false, err
	}
	m := map[string]any{"kind": "apple", "env": d.PushEnv, "to": to, "box": box, "lang": d.PushLang, "type": kind}
	if high {
		m["high"] = true
	}
	if kind == "end" {
		// iOS would end it anyway, and the work goes on: it mustn't stand there as if it were true. Nor on a device taken off the list.
		if m["keep"] = liveKeep; g.Since != 0 || findDevice(d.Key) == nil {
			m["keep"] = 0
		}
	}
	return postPush(id, m)
}
