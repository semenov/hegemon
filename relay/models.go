package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// The speech model for the apps (docs/dictation.md, On the device): files put by hand into <data>/models/<version>/, 483 MB, the
// same for everybody and never changed; the app knows their sizes and checksums. They are Sber's GigaAM, MIT, with its license beside them.
//
//	GET /v1/model/<version>/<file>    with a token signed by a computer that's connected here, was lately, or is signed in
//
// The phone asks its computer for the token, so only those who use Lunokod load it. It takes the large file in pieces (Range).

const (
	modelCtx     = "hegemon-model-v1"
	modelMostAge = 48 * time.Hour
)

// A whole load is some 40 requests, three at once. Many at once would leave little of the network to the chats, and slow
// ones would keep the others waiting, so one computer, or one network without emails, has only a part of the turns.
//
// The traffic is counted in MB, as it goes out: a load is 483.
var (
	modelRate    = rate{400, 30 * time.Second}
	modelMacRate = rate{4000, 10 * time.Second}
	modelNetRate = rate{6000, 5 * time.Second}
	modelNewRate = rate{20000, 2 * time.Second} // all the newcomers together
	modelTurns   = make(chan struct{}, 12)
	modelIdle    = time.Minute // nothing taken for so long
	modelLongest = time.Hour   // one piece of 16 MB
)

const modelTurnsEach = 6

var (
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
	st, known := rl.standing(t.Mac)
	if !known {
		fail(w, http.StatusForbidden, errors.New("this computer isn't connected"))
		return
	}
	traffic := []limit{{"this computer", "MB " + t.Mac, modelMacRate}}
	turn := "mac " + t.Mac
	if st.net != "" {
		traffic, turn = append(traffic, limit{"this network", "MB from " + st.net, modelNetRate}), "net "+st.net
	}
	if st.newbie {
		traffic = append(traffic, limit{"all new computers", "MB", modelNewRate})
	}
	if who := rl.accounts.limits.use(append(traffic, limit{"this computer", "model " + t.Mac, modelRate})...); who != "" {
		tooMany(w, who)
		return
	}
	if !rl.turns.take(turn, modelTurnsEach) {
		tooMany(w, "this computer")
		return
	}
	defer rl.turns.giveBack(turn)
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
	out := &counted{ResponseWriter: w, ctl: http.NewResponseController(w), until: time.Now().Add(modelLongest)}
	defer func() { rl.accounts.limits.spend(float64(out.n)/(1<<20), traffic...) }()
	http.ServeContent(out, r, "", info.ModTime(), f)
}

// counted counts what goes out, and ends a request that nobody reads from. net/http takes the deadline off after the answer.
type counted struct {
	http.ResponseWriter
	ctl   *http.ResponseController
	n     int64
	until time.Time
}

func (c *counted) Write(b []byte) (int, error) {
	c.ctl.SetWriteDeadline(sooner(time.Now().Add(modelIdle), c.until))
	n, err := c.ResponseWriter.Write(b)
	c.n += int64(n)
	return n, err
}

func sooner(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

// turns is how many requests of each are going on.
type turns struct {
	mu sync.Mutex
	of map[string]int
}

func (t *turns) take(who string, most int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.of[who] >= most {
		return false
	}
	if t.of == nil {
		t.of = map[string]int{}
	}
	t.of[who]++
	return true
}

func (t *turns) giveBack(who string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.of[who]--; t.of[who] <= 0 {
		delete(t.of, who)
	}
}
