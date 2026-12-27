package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// The speech model for the phone (docs/dictation.md, On the iPhone): files put by hand into <data>/models/<version>/, 483 MB, the
// same for everybody and never changed; the app knows their sizes and checksums. They are Sber's GigaAM, MIT, with its license beside them.
//
//	GET /v1/model/<version>/<file>    with a token signed by a computer that's connected here, was lately, or is signed in
//
// The phone asks its computer for the token, so only those who use Hegemon load it. It takes the large file in pieces (Range).

const (
	modelCtx     = "hegemon-model-v1"
	modelMostAge = 48 * time.Hour
)

// A whole load is some 40 requests. Many at once would leave little of the network to the chats.
var (
	modelRate  = rate{400, 30 * time.Second}
	modelTurns = make(chan struct{}, 12)

	modelVersion = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,60}$`)
	modelPart    = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,80}$`)
)

type modelToken struct {
	Mac string `json:"mac"`
	Key string `json:"key"`
	Exp int64  `json:"exp"`
}

func (rl *relay) serveModel(w http.ResponseWriter, r *http.Request) {
	version, file := r.PathValue("version"), r.PathValue("file")
	parts := strings.Split(file, "/")
	bad := !modelVersion.MatchString(version) || len(parts) > 4
	for _, p := range parts {
		bad = bad || !modelPart.MatchString(p)
	}
	if bad {
		fail(w, http.StatusNotFound, errors.New("no such file"))
		return
	}
	var t modelToken
	err := openToken(r, modelCtx, &t, func() (string, string, int64) { return t.Mac, t.Key, t.Exp })
	if err == nil && time.Unix(t.Exp, 0).After(time.Now().Add(modelMostAge+tokenSlack)) {
		err = errors.New("the token is good for too long")
	}
	if err != nil {
		fail(w, http.StatusForbidden, err)
		return
	}
	if !rl.knows(t.Mac) {
		fail(w, http.StatusForbidden, errors.New("this computer isn't connected"))
		return
	}
	if who := rl.accounts.limits.use(limit{"this computer", "model " + t.Mac, modelRate}); who != "" {
		tooMany(w, who)
		return
	}
	select {
	case modelTurns <- struct{}{}:
		defer func() { <-modelTurns }()
	case <-time.After(20 * time.Second):
		tooMany(w, "all")
		return
	case <-r.Context().Done():
		return
	}
	f, err := os.Open(filepath.Join(rl.models, version, filepath.FromSlash(file)))
	if err != nil {
		fail(w, http.StatusNotFound, errors.New("no such file"))
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		fail(w, http.StatusNotFound, errors.New("no such file"))
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "private")
	http.ServeContent(w, r, "", info.ModTime(), f)
}

// here notes that a computer has connected: one that fell asleep since then doesn't stop its phone's load. With rl.mu held.
func (rl *relay) here(mac string) {
	for m, at := range rl.lately {
		if time.Since(at) > modelMostAge {
			delete(rl.lately, m)
		}
	}
	rl.lately[mac] = time.Now()
}

// knows: it's connected, or was within two days, or signed in with an email.
func (rl *relay) knows(mac string) bool {
	rl.mu.Lock()
	on := rl.macs[mac] != nil || time.Since(rl.lately[mac]) < modelMostAge
	rl.mu.Unlock()
	if on {
		return true
	}
	rl.accounts.mu.Lock()
	defer rl.accounts.mu.Unlock()
	_, c := rl.accounts.of(mac)
	return c != nil
}
