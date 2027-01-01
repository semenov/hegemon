package main

import (
	"net/http"
	"os"
	"strings"
)

// What the relay says of itself, GET /v1/about: the computer asks as it connects and tells its devices (backend/versions.go). One from before
// Dec 31 answers 404. A new thing here gets a name in can; api is for the day when something old goes.

const relayAPI = 1

// The version last released of each app that people can get by themselves (TestFlight, a store, a download), by what the app calls itself:
// "ios", "mac", "android", "linux". A device with an older one says that a newer one is out. The iPhone's and Android's aren't out. Change it once people can get the version,
// not when it's sent in (docs/versions.md).
var appsOut = map[string]string{"linux": "0.1.2", "mac": "0.1.2"}

func init() {
	for _, app := range []string{"android", "linux"} { // for a trial, as RELEASES_URL: ANDROID_OUT, LINUX_OUT (tools/android-update.py, docs/linux-app.md)
		if v := os.Getenv(strings.ToUpper(app) + "_OUT"); v != "" {
			appsOut[app] = v
		}
	}
}

type about struct {
	API   int               `json:"api"`
	Can   []string          `json:"can"`
	Frame int               `json:"frame"` // the longest message, bytes
	Apps  map[string]string `json:"apps"`
}

func (rl *relay) serveAbout(w http.ResponseWriter, r *http.Request) {
	a := about{relayAPI, []string{"files", "model", "digits", "report", "erase"}, maxFrame, appsOut}
	if rl.accounts.send != nil {
		a.Can = append(a.Can, "mail")
	}
	if rl.push.apple != nil {
		a.Can = append(a.Can, "apple_live", "apple_push") // live.go; the kind of a device's address, and "_push"
	}
	if rl.push.google != nil {
		a.Can = append(a.Can, "google_push")
	}
	answer(w, a)
}

// codeOf is the word beside an error's sentence, the same words as the computer's (backend/refusals.go). What happened is clear from the status in
// every call here.
func codeOf(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "refused"
	case http.StatusGone:
		return "gone" // Apple or Google: this address is no longer valid
	case http.StatusRequestEntityTooLarge:
		return "too_big"
	case http.StatusTooManyRequests:
		return "too_many"
	case http.StatusServiceUnavailable:
		return "not_ready" // the computer isn't connected, or the relay hasn't what this needs
	case http.StatusInsufficientStorage:
		return "full"
	}
	return "failed"
}
