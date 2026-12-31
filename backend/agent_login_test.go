package main

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func forgetLogins(t *testing.T) (pushed func() []pushNote) {
	clean := func() {
		logins.Lock()
		logins.read, logins.told = false, nil
		logins.Unlock()
		claudeNoLogin.Store(false)
		claudeOutAt.Store(0)
	}
	clean()
	settle := loginSettle
	loginSettle = 50 * time.Millisecond
	var mu sync.Mutex
	var notes []pushNote
	f := func(n pushNote) { mu.Lock(); defer mu.Unlock(); notes = append(notes, n) }
	onNotify.Store(&f)
	t.Cleanup(func() { clean(); loginSettle = settle; onNotify.Store(nil) })
	return func() []pushNote { mu.Lock(); defer mu.Unlock(); return append([]pushNote(nil), notes...) }
}

func signIns() (out []Entry) {
	for _, e := range inboxNow() {
		if e.Kind == "signin" {
			out = append(out, e)
		}
	}
	return
}

func TestLoginWhen(t *testing.T) {
	end := time.Date(2027, 1, 5, 21, 23, 0, 0, time.Local)
	for _, k := range []struct {
		end  time.Time
		left time.Duration
		ru   string
	}{{end, 5 * 24 * time.Hour, "между 2 и 5 января"}, {end.AddDate(0, 0, -3), 5 * 24 * time.Hour, "между 30 декабря и 2 января"},
		{end, 24 * time.Hour, "со дня на день, самое позднее 5 января"}, {end, -time.Hour, "с минуты на минуту"}} {
		if got := loginWhen(k.end, k.end.Add(-k.left)).ru; got != k.ru {
			t.Errorf("%q, not %q", got, k.ru)
		}
	}
}

// Told once, by day, also after a restart; in the inbox till there's a new sign-in.
func TestLoginWarned(t *testing.T) {
	forgetAgents(t)
	pushed := forgetLogins(t)
	newAutoRig(t)
	noon := time.Now()
	noon = time.Date(noon.Year(), noon.Month(), noon.Day(), 12, 0, 0, 0, time.Local)
	is := func(left time.Duration) {
		setAgent(agentInfo{ID: agentClaude, State: agentReady, Plan: "max", SignInEnds: noon.Add(left).UnixMilli()})
	}
	is(8 * 24 * time.Hour)
	warnLogins(noon)
	if len(signIns()) != 0 {
		t.Fatal("too early", signIns())
	}
	is(5 * 24 * time.Hour)
	warnLogins(noon.Add(-10 * time.Hour)) // at night
	time.Sleep(50 * time.Millisecond)
	if len(pushed()) != 0 {
		t.Fatal("at night", pushed())
	}
	warnLogins(noon)
	logins.Lock()
	logins.read = false // a restart
	logins.Unlock()
	warnLogins(noon)
	waitFor(t, "a notification", func() bool { return len(pushed()) > 0 })
	time.Sleep(50 * time.Millisecond)
	e := signIns()
	if n := pushed(); len(n) != 1 || len(e) != 1 || n[0].Entry != e[0].ID || n[0].Chat == "" || !strings.Contains(n[0].BodyRu, "между") {
		t.Fatalf("%+v %+v", n, e)
	}
	if e[0].SignIn != agentClaude || e[0].Command != "claude auth login" || e[0].Need != needDo {
		t.Errorf("%+v", e[0])
	}
	is(30 * 24 * time.Hour)
	if len(signIns()) != 0 {
		t.Error("still there after a new sign-in")
	}
	if _, x := inboxEntry(e[0].ID); !strings.Contains(string(mustJSON(x)), "Signed in again") {
		t.Error(string(mustJSON(x)))
	}
}

// The sign-in ends under several tasks, in the words of the newest Claude Code: they wait, the list doesn't stop, the user is told once,
// and all go on after it.
func TestTasksWaitForSignIn(t *testing.T) {
	r := newAutoRig(t)
	pushed := forgetLogins(t)
	const words = "Failed to authenticate: this login reached its time limit and cannot be renewed. Run `claude auth login` to sign in again, or use `claude setup-token` and set CLAUDE_CODE_OAUTH_TOKEN for unattended jobs"
	r.add("A", "B", "C")
	r.want("A|A,B,C|true")
	news := len(r.c.meta.News)
	r.lineIn(r.at(), `{"type":"result","subtype":"success","is_error":true,"result":"`+words+`"}`)
	waitFor(t, "A waits", func() bool { return waitSignIn()[agentClaude] == 1 })
	r.c.mu.Lock()
	for _, id := range []string{"B", "C"} { // as if at once in copies
		r.c.setAuto(func(a *Auto) { a.Jobs = append(a.Jobs, Job{Task: id}) })
		r.c.taskOver(Job{Task: id}, "failed", claudeTaskSignedOut)
	}
	a, more := r.c.auto(), len(r.c.meta.News)-news
	r.c.mu.Unlock()
	r.c.autoStep()
	waitFor(t, "a notification", func() bool { return len(pushed()) > 0 })
	time.Sleep(150 * time.Millisecond)
	if n, e := pushed(), signIns(); len(n) != 1 || !strings.Contains(n[0].Body, "wait for it: 3") || len(e) != 1 || a.Fails != 0 || r.c.auto().Paused || more != 0 {
		t.Fatalf("%+v\n%+v\n%+v, news %d", n, e, r.c.auto(), more)
	}
	for _, e := range inboxNow() {
		if e.Kind == "task" {
			t.Error("a line of its own", e)
		}
	}
	was := agentChecks
	agentChecks = []agentCheck{{agentClaude, func() string { return "" }, func() (agentInfo, error) { claudeNoLogin.Store(false); return agentInfo{State: agentReady}, nil }}}
	defer func() { agentChecks = was }()
	setAgent(agentInfo{ID: agentClaude, State: agentReady})
	agentsMu.Lock()
	agentsAsked = map[string]time.Time{}
	agentsMu.Unlock()
	lookForSignIns()
	waitFor(t, "they go on", func() bool { return r.running() != "" && len(waitSignIn()) == 0 })
	if len(signIns()) != 0 {
		t.Error(signIns())
	}
}

// In a sign-in's last days Claude Code may still give the limits when no answer comes any more: only a new one counts.
func TestClaudeLoginEnds(t *testing.T) {
	forgetAgents(t)
	forgetLogins(t)
	is := func(end time.Time, limits string) agentInfo {
		standIn(t, "claude", fmt.Sprintf(`if [ "$1" = auth ]; then echo '{"loggedIn": true, "subscriptionType": "max", "loginExpiresAt": "%s"}'; exit; fi
read a; echo '{"type":"control_response","response":{"request_id":"asked-1","response":{}}}'
read b; echo '{"type":"control_response","response":{"request_id":"asked-2","response":{%s}}}'
sleep 5`, end.UTC().Format("2006-01-02T15:04:05.000Z"), limits))
		a, err := checkClaude()
		if err != nil || a.SignInEnds != end.UnixMilli() {
			t.Fatalf("%+v %v", a, err)
		}
		return a
	}
	fine := `"rate_limits":{"five_hour":{"utilization":12,"resets_at":"2036-12-24T20:00:00+00:00"}}`
	end := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	claudeNoLogin.Store(true)
	claudeOutAt.Store(end.UnixMilli())
	if is(end, fine); !claudeNoLogin.Load() {
		t.Error("the old sign-in passed for a new one")
	}
	if is(end.AddDate(0, 0, 30), fine); claudeNoLogin.Load() {
		t.Error("the new sign-in wasn't seen")
	}
	if is(time.Now().Add(-time.Hour).Truncate(time.Second), ""); !claudeNoLogin.Load() {
		t.Error("ended, and no word of its limits")
	}
}
