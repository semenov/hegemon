package main

// OpenCode Go, OpenCode's own subscription (the user bought it on Dec 24): its models in OpenCode
// chats, and its limits as Claude's and Codex's are shown. Everything comes from
// OpenCode's own server, which has the login (`opencode auth login` on the Mac): it's never read
// here. Without the subscription none of this is offered.

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const goPrefix = "go:" // a model value for an OpenCode chat: go:<OpenCode Go model id>

// goUsual is what tasks and chats are on when none is named: the one they were tried on.
const goUsual = goPrefix + "deepseek-v4.1-flash"

var goAfter = 5 * time.Second // never in the tests (TestMain)

func isGo(model string) bool { return strings.HasPrefix(model, goPrefix) }

// goPicked are the subscription's models offered, of its 34, those that use the least of the
// limit first (what a model's tokens cost against its own monthly allowance, opencode.ai/docs/go).
// Not here, as they answer only with the account's privacy settings opened: DeepSeek V4 Pro and
// LongCat 2.5 (servers in China), Beam Contributor (trains on what it's sent).
var goPicked = []modelInfo{
	goModel("hy4-flash", "Hy4.1 Flash"),
	goModel("deepseek-v4.1-flash", "DeepSeek V4.1 Flash"),
	goModel("glm-5.3-flash", "GLM-5.3 Flash"),
	goModel("glm-5.3", "GLM-5.3"),
	goModel("kimi-k3.1-pro", "Kimi K3.1 Pro"),
	goModel("minimax-m4", "MiniMax M4"),
	goModel("qwen4-max", "Qwen4 Max"),
}

func goModel(id, name string) modelInfo {
	return modelInfo{Value: goPrefix + id, Resolved: id, Name: name, Engine: "opencode"}
}

// goPlan is what's known of the subscription; none (nil) without it. Windows are as Codex's: 5
// hours, a week, and the billing month (30 days for the app, which only shows when it ends).
type goPlan struct {
	Windows []codexWindow `json:"windows"`
	Models  []string      `json:"models,omitempty"` // the ids OpenCode has now
	At      int64         `json:"at"`
}

var (
	goMu     sync.Mutex
	goNow    *goPlan
	goLoaded bool
	goDue    *time.Timer
)

func goPlanPath() string { return filepath.Join(stateDir, "go-plan.json") }

func currentGo() *goPlan {
	goMu.Lock()
	defer goMu.Unlock()
	if !goLoaded {
		goLoaded = true
		if data, err := os.ReadFile(goPlanPath()); err == nil {
			json.Unmarshal(data, &goNow)
		}
	}
	return goNow
}

func setGo(p *goPlan) {
	was := currentGo()
	goMu.Lock()
	goNow = p
	goMu.Unlock()
	data, _ := json.Marshal(p)
	os.WriteFile(goPlanPath(), data, 0o600)
	if (was == nil) != (p == nil) || p != nil && string(mustJSON(was.Windows)) != string(mustJSON(p.Windows)) {
		go listChanged()
	}
}

// goModels are the picked ones that OpenCode still has; none without the subscription.
func goModels() []modelInfo {
	p := currentGo()
	if p == nil {
		return nil
	}
	var ms []modelInfo
	for _, m := range goPicked {
		if len(p.Models) == 0 || slices.Contains(p.Models, m.Resolved) {
			ms = append(ms, m)
		}
	}
	return ms
}

// goUsedUp: OpenCode has just said so; the limits it gives when asked come later. The shortest window that
// ends then is the one.
func goUsedUp(until time.Time) {
	p := currentGo()
	if p == nil {
		return
	}
	next := *p
	next.Windows = slices.Clone(p.Windows)
	for i := range next.Windows {
		if w := &next.Windows[i]; !time.Unix(w.Resets, 0).Before(until.Add(-time.Minute)) || i == len(next.Windows)-1 {
			w.Used, w.Resets = 1, until.Unix()
			recordLimits("OpenCode Go", "", next.Windows[i:i+1])
			break
		}
	}
	setGo(&next)
}

type ocMeter struct {
	Percent  *float64 `json:"percent"`
	Limited  bool     `json:"limited"`
	ResetsAt float64  `json:"resetsAt"` // unix ms
}

// ocUsage is OpenCode's answer about the workspace it's signed in to; null when it isn't.
type ocUsage struct {
	Go *struct {
		Rolling ocMeter `json:"rolling"`
		Weekly  ocMeter `json:"weekly"`
		Monthly ocMeter `json:"monthly"`
	} `json:"go"`
}

func (u *ocUsage) plan(models []string) *goPlan {
	if u == nil || u.Go == nil {
		return nil
	}
	p := &goPlan{Models: models, At: time.Now().Unix()}
	for _, m := range []struct {
		ocMeter
		minutes int
	}{{u.Go.Rolling, 5 * 60}, {u.Go.Weekly, 7 * 24 * 60}, {u.Go.Monthly, 30 * 24 * 60}} {
		used := 1.0
		if !m.Limited {
			if m.Percent == nil {
				continue
			}
			used = *m.Percent / 100
		}
		p.Windows = append(p.Windows, codexWindow{Used: used, Minutes: m.minutes, Resets: int64(m.ResetsAt / 1000)})
	}
	return p
}

// askGo asks OpenCode's server for the subscription's limits, and with `models` for its models,
// which it has only a second or two after it starts.
func (s *ocServer) askGo(models bool) error {
	var raw json.RawMessage
	if err := s.call("GET", "/api/experimental/usage/limits", nil, &raw); err != nil {
		return err
	}
	ocSignedIn.Store(string(raw) != "null")
	// Signed out it's null: no plan.
	var u ocUsage
	if err := json.Unmarshal(raw, &u); err != nil {
		return err
	}
	var ids []string
	if was := currentGo(); was != nil {
		ids = was.Models
	}
	if models {
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
			if list, _ := s.models(); len(list) > 0 {
				setOCLevels(list)
				if got := goIDs(list); len(got) > 0 || u.Go == nil {
					ids = got
					break
				}
			}
		}
	}
	p := u.plan(ids)
	if p != nil {
		recordLimits("OpenCode Go", "", p.Windows)
	}
	setGo(p)
	return nil
}

type ocModel struct {
	ID       string `json:"id"`
	Provider string `json:"providerID"`
	Limit    struct {
		Context int `json:"context"`
	} `json:"limit"`
	Variants []struct {
		ID string `json:"id"`
	} `json:"variants"`
}

// models are all that OpenCode knows; none for the first second or two after its start.
func (s *ocServer) models() (list []ocModel, err error) {
	err = s.call("GET", "/api/model", nil, &list)
	return list, err
}

func goIDs(list []ocModel) []string {
	var ids []string
	for _, m := range list {
		if m.Provider == "opencode-go" {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

func ocRunning() *ocServer {
	ocMu.Lock()
	defer ocMu.Unlock()
	return ocSrv
}

// goLoop: the limits every 10 minutes while OpenCode's server is up for a chat; agentsLoop asks for them
// and the models without one.
func goLoop() {
	for range time.Tick(10 * time.Minute) {
		if s := ocRunning(); s != nil {
			if err := s.askGo(false); err != nil {
				log.Printf("opencode go: %v", err)
			}
		}
	}
}

// refreshGo asks a server started just for that if there's none, as Codex's.
func refreshGo(models bool) error {
	s := ocRunning()
	if s == nil {
		var err error
		if s, err = ocSpawn(nil, "", nil); err != nil {
			return err
		}
		defer s.stop()
	}
	return s.askGo(models)
}

// goSoon asks for the limits shortly, once however many turns end meanwhile.
func goSoon(after time.Duration) {
	goMu.Lock()
	defer goMu.Unlock()
	if goDue != nil {
		goDue.Stop()
	}
	goDue = time.AfterFunc(after, func() {
		if s := ocRunning(); s != nil {
			if err := s.askGo(false); err != nil {
				log.Printf("opencode go: %v", err)
			}
		}
	})
}

// goOpened: a phone opened a chat on the subscription. Its limits may be from hours ago, and it's
// likely to be written to: OpenCode's server is started for it.
func goOpened() {
	if p := currentGo(); p != nil && time.Since(time.Unix(p.At, 0)) < time.Minute {
		return
	}
	go func() {
		if _, err := ocUp(nil); err != nil {
			log.Printf("opencode go: %v", err)
			return
		}
		goSoon(0)
	}()
}

var (
	goLimitName  = regexp.MustCompile(`"limitName"\s*:\s*"([^"]+)"`)
	goLimitReset = regexp.MustCompile(`"resetsAt"\s*:\s*"([^"]+)"`)
)

// goLimitError: the turn failed because a limit of the subscription is used up. What to say, and
// when it's back (zero if nobody told).
func goLimitError(raw json.RawMessage) (string, time.Time, bool) {
	var e struct {
		Type     string  `json:"type"`
		RetryMS  float64 `json:"retryAfterMs"`
		Response struct {
			Body string `json:"body"`
		} `json:"response"`
	}
	if json.Unmarshal(raw, &e) != nil || e.Type != "provider.go-limit" {
		return "", time.Time{}, false
	}
	var until time.Time
	if m := goLimitReset.FindStringSubmatch(e.Response.Body); m != nil {
		until, _ = time.Parse(time.RFC3339, m[1])
	}
	if until.IsZero() && e.RetryMS > 0 {
		until = time.Now().Add(time.Duration(e.RetryMS) * time.Millisecond)
	}
	if until.IsZero() { // as the limits said last
		if p := currentGo(); p != nil {
			for _, w := range p.Windows {
				if t := time.Unix(w.Resets, 0); w.Used >= 1 && t.After(until) {
					until = t
				}
			}
		}
	}
	name := ""
	if m := goLimitName.FindStringSubmatch(e.Response.Body); m != nil {
		name = strings.ToLower(m[1])
	}
	text := "The OpenCode Go limit is used up"
	switch {
	case strings.Contains(name, "week"):
		text = "The weekly OpenCode Go limit is used up"
	case strings.Contains(name, "month"):
		text = "The monthly OpenCode Go limit is used up"
	case strings.Contains(name, "hour"), strings.Contains(name, "rolling"):
		text = "The 5-hour OpenCode Go limit is used up"
	}
	return text, until, true
}

const (
	goSignedOut = "OpenCode Go isn't connected on the " + computer + ": run `opencode auth login` in a terminal there, then send the message again"
	goNoPlan    = "OpenCode works in Hegemon on the OpenCode Go subscription, and the account on the " + computer + " doesn't have it: pick another agent"
	goNoModel   = "OpenCode Go doesn't have this model any more: pick another one"
)

// goError puts what OpenCode says of a login or a model that's gone ("Model unavailable: …" for both)
// into words that tell what to do.
func goError(raw json.RawMessage, text string) string {
	var e struct {
		Type string `json:"type"`
	}
	json.Unmarshal(raw, &e)
	switch {
	case stateOf(engineOpenCode) == agentNoPlan && (e.Type == "provider.auth" || strings.HasPrefix(text, "Model unavailable")):
		return goNoPlan
	case e.Type == "provider.auth", strings.HasPrefix(text, "Model unavailable") && currentGo() == nil:
		return goSignedOut
	case strings.HasPrefix(text, "Model unavailable"):
		return goNoModel
	}
	return text
}
