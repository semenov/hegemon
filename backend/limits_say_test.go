package main

import (
	"strings"
	"testing"
	"time"
)

func TestLimitsSaid(t *testing.T) {
	emptyState(t)
	startTestMeter(t)
	now := time.Now()
	in := func(h float64) int64 { return now.Unix() + int64(h*3600) }
	all, _ := limitsAgents("")
	known := []agentInfo{{ID: agentClaude, State: agentReady, Plan: "ultra"}, {ID: engineCodex, State: agentReady, Plan: "plus"},
		{ID: engineOpenCode, State: agentAbsent}, {ID: engineAntigravity, State: agentReady}}
	recordLimits("Claude", "ultra", []codexWindow{{Used: .62, Minutes: 10080, Resets: in(80)}, {Used: .984, Minutes: 10080, Resets: in(80), Group: "fable"}})
	recordLimits("Codex", "plus", []codexWindow{{Used: .004, Minutes: 300, Resets: in(3)}, {Used: .96, Minutes: 300, Resets: in(2), Group: "spark"}, {Used: 1, Minutes: 10080, Resets: in(50)}})
	said := func(agents []string) string { return limitsText(agents, known, meter.views(), time.Now()) }
	has := func(s string, want ...string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(s, w) {
				t.Errorf("no %q in\n%s", w, s)
			}
		}
	}
	s := said(all)
	has(s, "Claude (plan: ultra), measured just now:\n- Week: 38% left (62% used), resets ", "(in 3 days)", "Tasks stop at 98% used",
		"Week, only for Fable: 2% left (98% used)", "- 5 hours: the agent names no such limit",
		"- 5 hours: over 99% left (<1% used)", "only for Spark: 4% left", "Tasks stand now: they stop at 95% used", "- Week: 0% left (100% used)", "Used up",
		"Antigravity: no data")
	if strings.Contains(s, "OpenCode") || strings.Count(s, "names no such limit") != 1 {
		t.Error(s)
	}
	if s = said([]string{engineOpenCode}); !strings.Contains(s, "OpenCode: not installed") || strings.Contains(s, "Claude") {
		t.Error(s)
	}
	// The user's ceiling is where tasks stop.
	patch(t, `{"pace":{"claude":{"cap":60}}}`)
	has(said(all), "Tasks stand now: they stop at 60% used, the ceiling the user has set")
	patch(t, `{"pace":{"claude":{"cap":70}}}`)
	has(said(all), "Tasks stop at 70% used, the ceiling the user has set")

	recordLimits("Antigravity", "", []codexWindow{{Used: .1, Minutes: 10080, Resets: in(100), Group: agGemini}, {Used: .2, Minutes: 300, Resets: in(1), Group: agOthers}})
	has(said(all), "Its Gemini models, measured just now:\n- Week: 90% left", "Its other models (Claude, GPT), counted apart, measured just now:\n- 5 hours: 80% left", "- Week: the agent names no such limit")
	known = []agentInfo{{ID: agentClaude, State: agentOut}, {ID: engineCodex, State: agentReady, Metered: true}}
	has(said(all), "Claude: signed out", "Codex: paid by use")
	if said(all); !strings.HasPrefix(limitsText(all, nil, nil, now), "No agent") {
		t.Error("none")
	}
	if _, err := limitsAgents("grok"); err == nil {
		t.Error("an agent there isn't")
	}
}

// What was measured long ago says so, and one that has reset since has no percent.
func TestLimitsOld(t *testing.T) {
	now := time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC)
	rows := func(seen, resets time.Duration, state string) []quotaView {
		return []quotaView{{quota: quota{Pool: "Claude", codexWindow: codexWindow{Used: .5, Minutes: 300, Resets: now.Add(resets).Unix()}}, State: state, seen: now.Add(seen).Unix()}}
	}
	a := agentInfo{ID: agentClaude, State: agentReady}
	for _, x := range []struct {
		rows []quotaView
		want string
	}{
		{rows(-90*time.Minute, 2*time.Hour, "stale"), "measured 1 h 30 min ago:\n- 5 hours: 50% left (50% used), resets today at 17:00 (in 2 h). Too old for a forecast. Tasks stop at 95% used"},
		{rows(-4*time.Hour, -time.Hour, "over"), "measured 4 h ago:\n- 5 hours: it has reset today at 14:00 and wasn't measured since\n"},
	} {
		if s := agentLimits(a, x.rows, now); !strings.Contains(s, x.want) {
			t.Errorf("%s\nwant %s", s, x.want)
		}
	}
}

// It's told once: in the instructions of who leads, and by a note in the chats that go on.
func TestLimitsTold(t *testing.T) {
	emptyState(t)
	for _, project := range []string{"one", ""} {
		for _, engine := range []string{"", engineCodex, engineOpenCode, engineAntigravity} {
			for _, rev := range []int{limitsRev - 1, planningRev, managerRev - 1} {
				c := newChat(ChatMeta{Project: project, Engine: engine, Started: true, PromptRev: rev})
				if n := strings.Count(strings.Join(c.taskNotes(), "\n"), limitsPrompt); n != 1 || !c.needsNote() {
					t.Errorf("%q, %q, %d: told %d times", project, engine, rev, n)
				}
			}
			c := newChat(ChatMeta{Project: project, Engine: engine, Started: true, PromptRev: promptRev})
			if n := strings.Count(c.ownPrompt(), limitsPrompt); c.needsNote() || n != 1 {
				t.Errorf("%q, %q: told again, or %d times in the instructions", project, engine, n)
			}
		}
	}
	if newChat(ChatMeta{Project: "topic/1a2b3c4d", Started: true, PromptRev: limitsRev - 1}).tellLimits() {
		t.Error("a topic is told")
	}
	if !ownCommand("lunokod limits") || !ownCommand("lunokod limits codex") || ownCommand("lunokod limits > x") {
		t.Error("a judge is asked, or isn't")
	}
}
