package main

// The agents on this Mac: Claude Code, Codex, OpenCode, Antigravity. Whether each is installed, signed in,
// and what plan it's on, for the app's screen of them and the panel over its list (the user asked, Dec 24;
// their friends are to use Lunokod too, so nothing is assumed of what's here). Each program is asked itself, in
// ways that call no model and take nothing of the limits; no login or token is read, and what the programs
// say of the account (an email, a name) isn't kept or sent.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	agentAbsent  = "absent"
	agentOut     = "signed_out"
	agentNoPlan  = "no_plan" // OpenCode: signed in, but without the Go subscription, which Lunokod's models are on
	agentClosed  = "closed"  // Google has closed Antigravity to the account
	agentReady   = "ready"
	agentUnknown = "unknown" // not asked yet, or it didn't answer
)

type agentInfo struct {
	ID         string `json:"id"` // claude, or an engine
	State      string `json:"state"`
	Plan       string `json:"plan,omitempty"`        // max, plus, as the program calls it
	Metered    bool   `json:"metered,omitempty"`     // paid by use, with an API key: no limits to show
	SignInEnds int64  `json:"signin_ends,omitempty"` // unix ms: when it has to be signed in to anew, where the program says (agent_login.go)
	Program    string `json:"program,omitempty"`     // what to type for it in a terminal, if its name alone may not be found: ~/.local/bin/claude
}

const agentClaude = "claude"

// A check says what the agent is now; an error is no answer, and what was known stays.
var agentChecks []agentCheck

type agentCheck struct {
	id    string
	bin   func() string
	check func() (agentInfo, error)
}

// Not where it's declared: Codex's check leads to a chat's instructions, and these ask which agents there are (has.go).
func init() {
	agentChecks = []agentCheck{{agentClaude, claudeBin, checkClaude}, {engineCodex, codexBin, checkCodex}, {engineOpenCode, opencodeBin, checkOpenCode}, {engineAntigravity, agyBin, checkAntigravity}}
}

var (
	agentsMu    sync.Mutex
	agentsKnown map[string]agentInfo
	agentsAsked = map[string]time.Time{}
	agentsBusy  [4]sync.Mutex // one check of an agent at a time

	claudeNoLogin atomic.Bool // the last answer failed for want of a login: `claude auth status` doesn't always know
	agClosed      atomic.Bool
	claudeOutAt   atomic.Int64 // which sign-in that was, by its end: signin_ends then
	ocSignedIn    atomic.Bool  // as OpenCode's server said last
)

func agentsPath() string { return filepath.Join(stateDir, "agents.json") }

// loadAgents fills in what was known before a restart. Caller holds agentsMu.
func loadAgents() {
	if agentsKnown == nil {
		agentsKnown = map[string]agentInfo{}
		if data, err := os.ReadFile(agentsPath()); err == nil {
			json.Unmarshal(data, &agentsKnown)
		}
	}
}

// currentAgents are all four, always in the same order.
func currentAgents() []agentInfo {
	agentsMu.Lock()
	defer agentsMu.Unlock()
	loadAgents()
	var out []agentInfo
	for _, c := range agentChecks {
		a, ok := agentsKnown[c.id]
		if !ok {
			a = agentInfo{ID: c.id, State: agentUnknown}
		}
		// What a turn found out since.
		switch {
		case a.State != agentReady:
		case c.id == agentClaude && claudeNoLogin.Load(), c.id == engineCodex && cxNoLogin.Load():
			a.State = agentOut
		case c.id == engineAntigravity && agClosed.Load():
			a.State = agentClosed
		}
		out = append(out, a)
	}
	return out
}

// knownAgent is what its last check said.
func knownAgent(id string) agentInfo {
	agentsMu.Lock()
	defer agentsMu.Unlock()
	loadAgents()
	return agentsKnown[id]
}

func setAgent(a agentInfo) {
	agentsMu.Lock()
	defer agentsMu.Unlock()
	loadAgents()
	if was, ok := agentsKnown[a.ID]; ok && was == a {
		return
	}
	agentsKnown[a.ID] = a
	data, _ := json.Marshal(agentsKnown)
	os.WriteFile(agentsPath(), data, 0o600)
	go listChanged()
}

// agentsAnew asks those not asked for so long, all at once, and waits for them.
func agentsAnew(least func(id string) time.Duration) {
	if os.Getenv("LUNOKOD_AGENTS") == "staged" { // a scratch server: as agents.json and the limits' files say
		return
	}
	var wg sync.WaitGroup
	for i := range agentChecks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			askAgent(i, least(agentChecks[i].id))
		}()
	}
	wg.Wait()
}

// askAgent asks one of them, if it hasn't been for so long.
func askAgent(i int, least time.Duration) {
	c := agentChecks[i]
	agentsBusy[i].Lock()
	defer agentsBusy[i].Unlock()
	agentsMu.Lock()
	recent, first := time.Since(agentsAsked[c.id]) < least, agentsAsked[c.id].IsZero()
	if !recent {
		agentsAsked[c.id] = time.Now()
	}
	agentsMu.Unlock()
	if recent {
		return
	}
	before, was := mustJSON(currentAgents()), stateOf(c.id)
	if a, err := c.check(); err != nil {
		log.Printf("%s: %v", c.id, err)
	} else {
		a.ID = c.id
		if a.State != agentAbsent {
			a.Program = typedAs(c.bin())
		}
		setAgent(a)
		if (was == agentOut || first) && stateOf(c.id) == agentReady { // first: signed in while the server was down; in a terminal too: the task's page says it goes on by itself
			goOnSignedIn(c.id)
		}
	}
	if string(before) != string(mustJSON(currentAgents())) { // a turn's finding, cleared by the check
		listChanged()
	}
}

func every(d time.Duration) func(string) time.Duration {
	return func(string) time.Duration { return d }
}

// typedAs is how a program under the home folder is called in any terminal: the agents' installers put it into ~/.local/bin, which on a
// new Mac isn't in PATH at all, and on Linux only after the next login. "" where the name is enough.
func typedAs(bin string) string {
	if p := tildePath(bin); strings.HasPrefix(p, "~/") && !strings.ContainsAny(p, " '\"$") {
		return p
	}
	return ""
}

const agentsPause = 15 * time.Second

func noneReady() bool {
	return !slices.ContainsFunc(currentAgents(), func(a agentInfo) bool { return a.State == agentReady })
}

// agentsLoop keeps them known while no app asks: Antigravity's plan and limits every half hour, since its
// tasks may wait for them, the others, each a program to start, every 6 hours.
func agentsLoop() {
	for {
		agentsAnew(func(id string) time.Duration {
			if id == engineAntigravity {
				return time.Minute
			}
			return 6*time.Hour - time.Minute
		})
		for end := time.Now().Add(30 * time.Minute); time.Now().Before(end); time.Sleep(agentsPause) {
			warnLogins(time.Now())
			lookForSignIns()
			// Somebody looks at the app and has no agent yet: installed or signed in in a terminal, it's there at once, not in 6 hours.
			if listWatched() && noneReady() {
				agentsAnew(every(agentsPause))
			}
		}
	}
}

// refreshAgents is the app's screen of them, opened: answered when they're all asked.
func refreshAgents() (int, any) {
	agentsAnew(every(15 * time.Second))
	return 200, currentAgents()
}

// ---- each of them ----

func onMac(bin string) bool {
	if bin == "" {
		return false
	}
	_, err := exec.LookPath(bin)
	return err == nil
}

// signedOutRe is what the programs say without a login, or with one that has run out.
var signedOutRe = regexp.MustCompile(`(?i)please sign in|authentication required|not (signed|logged) in|unauthenticated|\b401\b|unauthorized|refresh token|login expired|run /login`)

func checkClaude() (agentInfo, error) {
	bin := claudeBin()
	if !onMac(bin) {
		return agentInfo{State: agentAbsent}, nil
	}
	ctx, done := context.WithTimeout(context.Background(), 20*time.Second)
	defer done()
	cmd := exec.CommandContext(ctx, bin, "auth", "status")
	cmd.Dir, cmd.Env = os.TempDir(), cleanEnv()
	out, err := cmd.Output() // signed out it's 1, with the same JSON
	var s struct {
		LoggedIn *bool  `json:"loggedIn"`
		Plan     string `json:"subscriptionType"`
		Ends     string `json:"loginExpiresAt"` // since 2.1.318; null for a key
	}
	if json.Unmarshal(out, &s) != nil || s.LoggedIn == nil {
		return agentInfo{}, fmt.Errorf("auth status: %v", errors.Join(err, errors.New("no answer")))
	}
	if !*s.LoggedIn {
		return agentInfo{State: agentOut}, nil
	}
	a := agentInfo{State: agentReady, Plan: s.Plan, Metered: s.Plan == ""}
	if a.Metered {
		claudeNoLogin.Store(false)
		return a, nil
	}
	end, err := time.Parse(time.RFC3339, s.Ends)
	if err == nil {
		a.SignInEnds = end.UnixMilli()
	}
	plan, known, err := askClaudePlan()
	if err != nil {
		log.Printf("claude: limits: %v", err)
		for _, was := range currentAgents() { // not back to the sign-in's word for one missed answer
			if was.ID == agentClaude && was.State == agentReady {
				plan = was.Plan
			}
		}
	}
	a.Plan = cmp.Or(plan, a.Plan)
	switch over := a.SignInEnds > 0 && time.Now().After(end); {
	case known && a.SignInEnds > 0 && claudeOutAt.Load() == a.SignInEnds && time.Now().After(end.Add(-loginEarly)):
		// The very sign-in an answer has just failed on, in its last days: that it still gives the limits means nothing.
	case known:
		claudeNoLogin.Store(false)
	case over || err != nil && claudeLoginRe.MatchString(err.Error()):
		claudeNoLogin.Store(true)
	}
	return a, nil
}

func checkCodex() (agentInfo, error) {
	if !onMac(codexBin()) {
		return agentInfo{State: agentAbsent}, nil
	}
	acc, err := refreshCodex()
	switch {
	case err != nil && signedOutRe.MatchString(err.Error()):
		return agentInfo{State: agentOut}, nil
	case err != nil:
		return agentInfo{}, err
	case acc.Type == "" && acc.Needed:
		return agentInfo{State: agentOut}, nil
	}
	return agentInfo{State: agentReady, Plan: acc.Plan, Metered: acc.Type != "chatgpt"}, nil
}

func checkOpenCode() (agentInfo, error) {
	if !onMac(opencodeBin()) {
		return agentInfo{State: agentAbsent}, nil
	}
	a := agentInfo{State: agentReady}
	if err := refreshGo(true); err != nil {
		return a, err
	}
	switch {
	case currentGo() != nil:
		a.Plan = "go"
	case ocSignedIn.Load():
		a.State = agentNoPlan
	default:
		a.State = agentOut
	}
	return a, nil
}

func checkAntigravity() (agentInfo, error) {
	if !onMac(agyBin()) {
		return agentInfo{State: agentAbsent}, nil
	}
	if agClosed.Load() { // nothing more is sent there by itself
		return agentInfo{State: agentReady}, nil // currentAgents says it's closed
	}
	err := refreshAntigravity()
	if err != nil && signedOutRe.MatchString(err.Error()) {
		return agentInfo{State: agentOut}, nil
	}
	return agentInfo{State: agentReady}, err
}

// ---- Claude's limits, asked for ----

type claudeWindow struct {
	Used    *float64 `json:"utilization"`
	Precise *float64 `json:"utilization_precise"`
	Resets  string   `json:"resets_at"`
}

// askClaudeLimits asks Claude Code for what its /usage shows, which calls no model. Until Dec 24 they came only with
// an answer's rate_limit_event, so before the first one, and after a window had reset, nothing was known.
func askClaudeLimits() (known bool, err error) {
	_, known, err = askClaudePlan()
	return known, err
}

// askClaudePlan asks for the plan's name too. Claude Code's greeting has the one it's sold under ("Claude Ultra", Jan 1), while
// `auth status` and get_usage still say "max" for it.
func askClaudePlan() (plan string, known bool, err error) {
	var raw json.RawMessage
	err = withClaude(func(ask func(request any) (json.RawMessage, error)) error {
		hello, err := ask(map[string]any{"subtype": "initialize"})
		if err != nil {
			return err
		}
		var r struct {
			Account struct {
				Plan string `json:"subscriptionType"`
			} `json:"account"`
		}
		json.Unmarshal(hello, &r)
		plan = strings.TrimPrefix(strings.ToLower(r.Account.Plan), "claude ")
		raw, err = ask(map[string]any{"subtype": "get_usage"})
		return err
	})
	if err != nil {
		return plan, false, err
	}
	windows := parseClaudeUsage(raw)
	if len(windows) == 0 {
		return plan, false, nil
	}
	mergeLimits(windows)
	return plan, true, nil
}

// parseClaudeUsage gives the windows as rate_limit_event has them: five_hour, seven_day, and a week of
// one model's where the plan counts one apart (seven_day_opus). Fable's has no field of its own, it's only in the list
// `limits`, as the week of a scope: any model's there is taken, by its key, but not that of a place (`surface`).
func parseClaudeUsage(raw json.RawMessage) map[string]map[string]any {
	var r struct {
		Limits map[string]json.RawMessage `json:"rate_limits"`
	}
	json.Unmarshal(raw, &r)
	out := map[string]map[string]any{}
	for name, data := range r.Limits {
		if !slices.Contains([]string{"five_hour", "seven_day", "seven_day_opus", "seven_day_sonnet"}, name) {
			continue // others have names that say nothing
		}
		var w *claudeWindow
		if json.Unmarshal(data, &w) != nil || w == nil {
			continue
		}
		used := w.Used
		if w.Precise != nil && (*w.Precise > 0 || used == nil) {
			used = w.Precise
		}
		if used == nil {
			continue
		}
		m := map[string]any{"utilization": *used / 100}
		if t, err := time.Parse(time.RFC3339, w.Resets); err == nil {
			m["resetsAt"] = t.Unix()
		}
		out[name] = m
	}
	var scoped struct {
		Limits struct {
			List []struct {
				Kind    string   `json:"kind"`
				Key     string   `json:"scope_key"`
				Percent *float64 `json:"percent"`
				Precise *float64 `json:"percent_precise"`
				Resets  string   `json:"resets_at"`
				Scope   struct {
					Model   *struct{} `json:"model"`
					Surface any       `json:"surface"`
				} `json:"scope"`
			} `json:"limits"`
		} `json:"rate_limits"`
	}
	json.Unmarshal(raw, &scoped)
	for _, l := range scoped.Limits.List {
		used := cmp.Or(l.Precise, l.Percent)
		name := "seven_day_" + l.Key
		if l.Kind != "weekly_scoped" || l.Scope.Model == nil || l.Scope.Surface != nil || !scopeKeyRe.MatchString(l.Key) || used == nil || out[name] != nil {
			continue
		}
		out[name] = map[string]any{"utilization": *used / 100}
		if t, err := time.Parse(time.RFC3339, l.Resets); err == nil {
			out[name]["resetsAt"] = t.Unix()
		}
	}
	return out
}

var scopeKeyRe = regexp.MustCompile(`^[a-z]+$`) // a model's family, which its models have in their names

// mergeLimits puts the windows into the last event's, whose other fields the queue goes by (limitHit).
func mergeLimits(windows map[string]map[string]any) {
	limitsMu.Lock()
	all := map[string]json.RawMessage{}
	json.Unmarshal(limits, &all)
	limitsMu.Unlock()
	if all == nil {
		all = map[string]json.RawMessage{}
	}
	all["unifiedWindows"] = mustJSON(windows)
	setLimits(mustJSON(all))
}

// keepWeeks: an answer's event has only the 5 hours and the week; a model's own week, asked for, stays till it ends.
func keepWeeks(was, now json.RawMessage) json.RawMessage {
	type window struct {
		Resets int64 `json:"resetsAt"`
	}
	var old, all map[string]json.RawMessage
	var before, after map[string]json.RawMessage
	json.Unmarshal(was, &old)
	json.Unmarshal(old["unifiedWindows"], &before)
	if json.Unmarshal(now, &all) != nil || json.Unmarshal(all["unifiedWindows"], &after) != nil || after == nil {
		return now
	}
	added := false
	for name, data := range before {
		var w window
		json.Unmarshal(data, &w)
		if _, ok := after[name]; !ok && strings.HasPrefix(name, "seven_day_") && w.Resets > time.Now().Unix() {
			after[name], added = data, true
		}
	}
	if !added {
		return now
	}
	all["unifiedWindows"] = mustJSON(after)
	return mustJSON(all)
}
