package main

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

// What goes to Apple besides a notification (docs/lock-screen.md): how the work goes, for the lock screen and the Dynamic Island (a Live Activity),
// and a wake without a word for the widget. As there, the relay sees a box only that phone can open: Apple's own fields, in the clear, say
// that something is being worked on, and nothing of what.
const (
	pushLive  = "live"  // changes the activity on the screen; To is that activity's own address
	pushStart = "start" // puts one there, the app being closed; To is the address for that
	pushEnd   = "end"   // the last word of it
	pushQuiet = "quiet" // the app is woken for a moment, nothing is shown
)

// The activity's kind in the app (ios/Shared/WorkActivity.swift).
const activityType = "WorkAttributes"

// Apple's addresses of activities are longer than a phone's, and it says that they may grow.
var liveTokenRe = regexp.MustCompile(`^[0-9a-f]{64,512}$`)

// Of their own, so that a busy day's steps never use up what a question needs to come through.
var (
	macLiveRate   = rate{60, 5 * time.Second}
	phoneLiveRate = rate{60, 10 * time.Second}
	allLiveRate   = rate{300, 100 * time.Millisecond}
)

func (m *pushRequest) live() bool { return m.Type != "" }

// toLive: to an activity, not to the phone.
func (m *pushRequest) toLive() bool { return m.live() && m.Type != pushQuiet }

func (m *pushRequest) checkLive() error {
	switch m.Type {
	case "":
		return nil
	case pushLive, pushStart, pushEnd, pushQuiet:
	default:
		return errors.New("bad type")
	}
	if m.Kind != "apple" {
		return errors.New("only Apple has these")
	}
	if m.Keep < 0 || m.Keep > 4*3600 {
		return errors.New("bad keep")
	}
	return nil
}

func (l *limits) takeLive(mac, phone string, st standing) string {
	all := []limit{{"this computer", "live mac " + mac, macLiveRate}, {"this phone", "live phone " + phone, phoneLiveRate}, {"all", "live all", allLiveRate}}
	if st.net != "" {
		all = append(all, limit{"this network", "net " + st.net, netRate})
	}
	if st.newbie {
		all = append(all, limit{"all new computers", "new", newRate})
	}
	return l.use(all...)
}

func startText(lang string) string {
	if lang == "ru" {
		return "Началась работа над задачами"
	}
	return "Work on your tasks has begun"
}

// livePayload is what Apple gets, with the headers it wants for it.
func livePayload(mac string, m pushRequest, now time.Time) (map[string]any, http.Header) {
	h := http.Header{}
	if m.Type == pushQuiet {
		h.Set("apns-push-type", "background")
		h.Set("apns-priority", "5") // Apple refuses any other
		h.Set("apns-topic", pushTopic)
		return map[string]any{"aps": map[string]any{"content-available": 1}, "mac": mac, "box": m.Box}, h
	}
	h.Set("apns-push-type", "liveactivity")
	h.Set("apns-topic", pushTopic+".push-type.liveactivity")
	h.Set("apns-priority", "5") // these don't count against what Apple allows in an hour
	if m.High || m.Type != pushLive {
		h.Set("apns-priority", "10")
	}
	h.Set("apns-expiration", strconv.FormatInt(now.Add(time.Hour).Unix(), 10))
	aps := map[string]any{"timestamp": now.Unix(), "event": "update", "content-state": map[string]any{"box": m.Box},
		"stale-date": now.Add(40 * time.Minute).Unix()} // the computer says something every quarter of an hour
	switch m.Type {
	case pushStart:
		aps["event"], aps["attributes-type"], aps["attributes"] = "start", activityType, map[string]any{"mac": mac}
		aps["alert"] = map[string]string{"title": "Hegemon", "body": startText(m.Lang)} // Apple won't start one without
		aps["input-push-token"] = 1
	case pushEnd:
		aps["event"], aps["dismissal-date"] = "end", now.Add(time.Duration(m.Keep)*time.Second).Unix()
		delete(aps, "stale-date")
	}
	return map[string]any{"aps": aps}, h
}
