package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// standIn puts a shell script under the name first in PATH.
func standIn(t *testing.T, name, script string) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
}

func forgetAgents(t *testing.T) {
	emptyState(t)
	clean := func() {
		agentsMu.Lock()
		agentsKnown, agentsAsked = nil, map[string]time.Time{}
		agentsMu.Unlock()
		limitsMu.Lock()
		limits = nil
		limitsMu.Unlock()
		claudeNoLogin.Store(false)
		cxNoLogin.Store(false)
		agClosed.Store(false)
	}
	clean()
	t.Cleanup(clean)
}

func TestAgentClaude(t *testing.T) {
	forgetAgents(t)
	standIn(t, "claude", `echo '{"loggedIn": false, "authMethod": "none"}'; exit 1`)
	if a, err := checkClaude(); err != nil || a.State != agentOut {
		t.Errorf("signed out: %+v %v", a, err)
	}
	standIn(t, "claude", `echo '{"loggedIn": true, "authMethod": "api_key"}'`)
	if a, err := checkClaude(); err != nil || a.State != agentReady || !a.Metered {
		t.Errorf("an API key: %+v %v", a, err)
	}
	standIn(t, "claude", `echo 'error: unknown command auth'; exit 1`)
	if a, err := checkClaude(); err == nil {
		t.Errorf("an old Claude Code was understood: %+v", a)
	}
	standIn(t, "claude", `if [ "$1" = auth ]; then echo '{"loggedIn": true, "email": "someone@example.com", "subscriptionType": "max"}'; exit; fi
read a; echo '{"type":"control_response","response":{"request_id":"asked-1","response":{"models":[]}}}'
read b; echo '{"type":"control_response","response":{"request_id":"asked-2","response":{"rate_limits":{"five_hour":{"utilization":12,"utilization_precise":11.5,"resets_at":"2036-12-24T20:00:00+00:00"},"seven_day":{"utilization":48,"resets_at":"2036-12-26T15:00:00+00:00"},"seven_day_opus":{"utilization":70,"resets_at":"2036-12-26T15:00:00+00:00"},"seven_day_sonnet":null,"tangelo":null}}}}'
sleep 5`)
	limits = json.RawMessage(`{"status":"allowed","unifiedWindows":{"five_hour":{"utilization":0.9,"resetsAt":5}}}`)
	claudeNoLogin.Store(true)
	a, err := checkClaude()
	if err != nil || a.State != agentReady || a.Plan != "max" || claudeNoLogin.Load() {
		t.Errorf("on a plan: %+v %v", a, err)
	}
	now := string(currentLimits())
	for _, want := range []string{`"status":"allowed"`, `"utilization":0.115`, `"resetsAt":2113761600`, `"seven_day_opus":{"resetsAt":2113916400,"utilization":0.7}`} {
		if !strings.Contains(now, want) {
			t.Errorf("no %s in %s", want, now)
		}
	}
	// Ultra: the greeting alone has its name, and there are no 5 hours.
	standIn(t, "claude", `if [ "$1" = auth ]; then echo '{"loggedIn": true, "subscriptionType": "max"}'; exit; fi
read a; echo '{"type":"control_response","response":{"request_id":"asked-1","response":{"account":{"subscriptionType":"Claude Ultra"}}}}'
read b; echo '{"type":"control_response","response":{"request_id":"asked-2","response":{"subscription_type":"max","rate_limits":{"five_hour":null,"seven_day":{"utilization":31,"resets_at":"2036-12-26T15:00:00+00:00"},"limits":[{"kind":"weekly_all","percent":31,"scope":null},{"kind":"weekly_scoped","percent":4,"percent_precise":4.5,"resets_at":"2036-12-26T15:00:00+00:00","scope":{"model":{"display_name":"Fable","id":null},"surface":null},"scope_key":"fable"},{"kind":"weekly_scoped","percent":9,"scope":{"model":null,"surface":"x"},"scope_key":"other"}]}}}}'
sleep 5`)
	was := currentLimits()
	if a, err := checkClaude(); err != nil || a.Plan != "ultra" || strings.Contains(string(currentLimits()), "five_hour") || !strings.Contains(string(currentLimits()), `"utilization":0.31`) ||
		!strings.Contains(string(currentLimits()), `"seven_day_fable":{"resetsAt":2113916400,"utilization":0.045}`) || strings.Contains(string(currentLimits()), "other") {
		t.Errorf("on Ultra: %+v %v %s", a, err, currentLimits())
	}
	limitsMu.Lock()
	limits = was
	limitsMu.Unlock()
	// An answer's own event has two windows; Opus's week stays, the rest is the event's.
	setLimits(json.RawMessage(`{"status":"rejected","unifiedWindows":{"five_hour":{"utilization":1}}}`))
	now = string(currentLimits())
	if !strings.Contains(now, "seven_day_opus") || strings.Contains(now, `"seven_day":`) || !strings.Contains(now, "rejected") {
		t.Errorf("after an event: %s", now)
	}
	setAgent(a)
	if data, _ := os.ReadFile(agentsPath()); strings.Contains(string(data), "@") {
		t.Error("the account's email was kept")
	}
}

func TestAgentAntigravity(t *testing.T) {
	forgetAgents(t)
	standIn(t, "agy", `echo "Error: Please sign in to view account usage. Launch the CLI without arguments to sign in." >&2; [ "$1" = models ]`)
	if a, err := checkAntigravity(); err != nil || a.State != agentOut {
		t.Errorf("signed out: %+v %v", a, err)
	}
}

// What a turn finds out shows at once, and only over an agent that was thought ready.
func TestAgentsNow(t *testing.T) {
	forgetAgents(t)
	if a := currentAgents(); len(a) != 4 || a[0].State != agentUnknown {
		t.Errorf("before any check: %+v", a)
	}
	for _, id := range []string{agentClaude, engineCodex, engineAntigravity} {
		setAgent(agentInfo{ID: id, State: agentReady})
	}
	setAgent(agentInfo{ID: engineOpenCode, State: agentAbsent})
	claudeNoLogin.Store(true)
	cxNoLogin.Store(true)
	agClosed.Store(true)
	var got []string
	for _, a := range currentAgents() {
		got = append(got, a.ID+" "+a.State)
	}
	if s := strings.Join(got, ", "); s != "claude signed_out, codex signed_out, opencode absent, antigravity closed" {
		t.Error(s)
	}
	agentsMu.Lock()
	agentsKnown = nil // a restart
	agentsMu.Unlock()
	if a := currentAgents(); a[2].State != agentAbsent {
		t.Errorf("after a restart: %+v", a)
	}
}

// LUNOKOD_AGENTS=1: the real programs on this Mac; no model is called.
func TestAgentsLive(t *testing.T) {
	if os.Getenv("LUNOKOD_AGENTS") == "" {
		t.Skip("LUNOKOD_AGENTS not set")
	}
	forgetAgents(t)
	for _, c := range agentChecks {
		start := time.Now()
		a, err := c.check()
		t.Logf("%s in %s: %+v %v", c.id, time.Since(start).Round(time.Millisecond), a, err)
	}
	t.Logf("%s\n%s\n%s\n%s", currentLimits(), mustJSON(currentCodexLimits()), mustJSON(currentAntigravityLimits()), mustJSON(currentGo().Windows))
}
