package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// `lunokod limits [<agent>]`: how much is left of the agents' limits, for the agent that leads a project's chat (the user, Jan 2: it's to see
// "how much is left of the limits, the five hours, the week and so on"). The same readings and forecast as on the app's screen (journal.views),
// and what an agent needs beside them: when they were measured, and where tasks stop. docs/token-usage.md, For the agents.

const (
	limitsFresh = 2 * time.Minute  // asked less than that ago, an agent isn't asked again
	limitsWait  = 25 * time.Second // the command gives up after a minute
)

// limitsPrompt is a part of managerPrompt and planningPrompt.
const limitsPrompt = `- How much is left of the agents' limits (5 hours, week, month), when each resets and at what percent tasks stop: lunokod limits. Look there when the user asks, and before you set a lot of work going; don't guess, and don't search the app's files for it. If it won't be enough for what the user wants, say so, but don't hold their work back for it: tasks wait for the reset and go on by themselves.`

// limitsRev brought it to the chats that go on.
const limitsRev = keyRev + 1

// tellLimits: those that hear of managerPrompt or planningPrompt now get it there.
func (c *Chat) tellLimits() bool {
	from := managerRev
	if c.isPlanning() {
		from = planningRev
	}
	return c.ofProject() && c.meta.PromptRev >= from && c.meta.PromptRev < limitsRev
}

// limitsAgents are those asked for: all, or one by its name.
func limitsAgents(agent string) ([]string, error) {
	agents := []string{agentClaude, engineCodex, engineOpenCode, engineAntigravity}
	if agent = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(agent)), "--"); agent == "" {
		return agents, nil
	}
	if !slices.Contains(agents, agent) {
		return nil, fmt.Errorf("no agent %q: there are %s", agent, strings.Join(agents, ", "))
	}
	return []string{agent}, nil
}

// limitsCommand asks the agents first, as the app's screen does when it's opened. One that's slow is told of by its last reading.
func limitsCommand(agent string) (string, error) {
	agents, err := limitsAgents(agent)
	if err != nil {
		return "", err
	}
	asked := make(chan struct{})
	go func() {
		defer close(asked)
		agentsAnew(func(id string) time.Duration {
			if slices.Contains(agents, id) {
				return limitsFresh
			}
			return math.MaxInt64
		})
	}()
	select {
	case <-asked:
	case <-time.After(limitsWait):
	}
	return limitsText(agents, currentAgents(), meter.views(), time.Now()), nil
}

func limitsText(agents []string, known []agentInfo, views []quotaView, now time.Time) string {
	var parts []string
	for _, a := range known {
		if !slices.Contains(agents, a.ID) || a.State == agentAbsent && len(agents) > 1 {
			continue
		}
		parts = append(parts, agentLimits(a, views, now))
	}
	if len(parts) == 0 {
		return "No agent is installed on this " + computer + "."
	}
	return "The limits of the agents' subscriptions, as the app shows them; now it's " + now.Format("Mon, Jan 2, 15:04") + ". Other programs and devices on the same account count in them too. " +
		"Where tasks stop, they go on by themselves after the reset; chats can use the rest.\n\n" + strings.Join(parts, "\n\n")
}

// agentLimits is one agent's part.
func agentLimits(a agentInfo, views []quotaView, now time.Time) string {
	head := agentName(a.ID)
	if a.ID == agentClaude {
		head = "Claude"
	}
	switch a.State {
	case agentAbsent:
		return head + ": not installed on this " + computer
	case agentOut:
		return head + ": signed out, so its limits aren't known"
	case agentNoPlan:
		return head + ": no Go subscription, so there are no limits to show"
	case agentClosed:
		return head + ": Google has closed it to the account"
	}
	if a.Metered {
		return head + ": paid by use, with a key: it has no subscription's limits"
	}
	if a.Plan != "" {
		head += " (plan: " + a.Plan + ")"
	}
	pools := map[string][]quotaView{}
	var names []string
	for _, v := range views {
		if engine, _ := poolEngine(v.Pool); cmp.Or(engine, agentClaude) != a.ID {
			continue
		}
		if pools[v.Pool] == nil {
			names = append(names, v.Pool)
		}
		pools[v.Pool] = append(pools[v.Pool], v)
	}
	if len(names) == 0 {
		return head + ": no data on its limits: it hasn't told them in the last days"
	}
	var b strings.Builder
	b.WriteString(head)
	for _, name := range names {
		rows, newest := pools[name], int64(0)
		for _, v := range rows {
			newest = max(newest, v.seen)
		}
		switch _, group := poolEngine(name); group {
		case agGemini:
			b.WriteString("\nIts Gemini models")
		case agOthers:
			b.WriteString("\nIts other models (Claude, GPT), counted apart")
		}
		b.WriteString(", measured " + agoSays(newest, now) + ":")
		short, long := false, false
		for _, v := range rows {
			if v.Group == "" {
				short, long = short || !longWindow(v.codexWindow), long || longWindow(v.codexWindow)
			}
			b.WriteString("\n- " + windowSays(a.ID, v, now))
			if newest-v.seen > viewStep {
				b.WriteString(". This one was measured " + agoSays(v.seen, now))
			}
		}
		if !short {
			b.WriteString("\n- 5 hours: the agent names no such limit for this account now")
		}
		if !long {
			b.WriteString("\n- Week: the agent names no such limit for this account now")
		}
	}
	// Refused already, though the numbers don't say so yet.
	if until, hit := limitHit(); a.ID == agentClaude && hit && !slices.ContainsFunc(views, func(v quotaView) bool { return v.Pool == "Claude" && v.State == "full" }) {
		b.WriteString("\nClaude has refused the last request: the limit is used up until " + whenAt(until.Unix(), now))
	}
	return b.String()
}

// windowSays is one limit in a line.
func windowSays(agent string, v quotaView, now time.Time) string {
	s := windowName(v.codexWindow)
	if v.Group != "" {
		s += ", only for " + upperFirst(v.Group)
	}
	if v.State == "over" {
		return s + ": it has reset " + whenAt(v.Resets, now) + " and wasn't measured since"
	}
	used, left := math.Round(100*v.Used), ""
	usedSays := fmt.Sprintf("%.0f%%", used)
	switch { // as the app rounds it
	case v.Used > 0 && v.Used < .01:
		usedSays, left = "<1%", "over 99%"
	case v.Used < 1 && used >= 100:
		left = "<1%"
	default:
		left = fmt.Sprintf("%.0f%%", max(0, 100-used))
	}
	s += ": " + left + " left (" + usedSays + " used)"
	if v.Resets > 0 {
		s += ", resets " + whenAt(v.Resets, now) + " (in " + spanSays(v.Resets-now.Unix()) + ")"
	}
	if f := forecastSays(v, now); f != "" {
		s += ". " + f
	}
	stop, capped := tasksStop(agent, v.codexWindow, v.Pool, now)
	switch {
	case capped || v.Used >= stop && v.Resets > now.Unix():
		s += fmt.Sprintf(". Tasks stand now: they stop at %.0f%% used", 100*stop)
	default:
		s += fmt.Sprintf(". Tasks stop at %.0f%% used", 100*stop)
	}
	if stop < spareFrom {
		s += ", the ceiling the user has set"
	}
	return s
}

// tasksStop is from what share on tasks stand, as lowOf has it, and whether they do by the user's ceiling.
func tasksStop(agent string, w codexWindow, pool string, now time.Time) (from float64, capped bool) {
	if !longWindow(w) {
		return spareFrom, false
	}
	engine, group := poolEngine(pool)
	if group != "" {
		w.Group = group
	}
	if p, ok := paceAt(engine, w, now); ok && p.Cap < spareFromLong {
		return p.Cap, p.Capped
	}
	return spareFromLong, false
}

// forecastSays is the app's words for it (UsageForecast.words).
func forecastSays(v quotaView, now time.Time) string {
	last := ""
	if v.Lately > 0 {
		last = "At the pace of the last day it runs out around " + whenAt(v.Lately, now)
	}
	switch v.State {
	case "full":
		return "Used up"
	case "short":
		s := "At this pace it runs out around " + whenAt(v.Ends, now) + ", before it resets"
		if v.Ends < now.Unix()+60 {
			s = "It runs out any minute"
		}
		if v.Slower {
			s += "; at the pace of the last day it lasts"
		}
		return s
	case "tight":
		return cmp.Or(last, "At this pace it just about lasts until the reset")
	case "lasts":
		return cmp.Or(last, "At this pace it lasts until the reset")
	case "held":
		return "New tasks wait till about " + whenAt(v.Ends, now) + ": the user wants it used evenly, and it's ahead of that"
	case "paced":
		return "New tasks are held back so that it lasts until the reset: the user wants it used evenly"
	case "stops":
		return "At this pace tasks reach their ceiling around " + whenAt(v.Ends, now)
	case "early":
		return "Too early for a forecast"
	case "stale":
		return "Too old for a forecast"
	}
	return ""
}

func windowName(w codexWindow) string {
	switch days := w.Minutes / (24 * 60); {
	case w.Minutes == 0:
		return "Limit"
	case days == 7:
		return "Week"
	case days >= 28 && days <= 31:
		return "Month"
	case days == 1:
		return "Day"
	case days > 1:
		return fmt.Sprintf("%d days", days)
	}
	return fmt.Sprintf("%d hours", max(1, int(math.Round(float64(w.Minutes)/60))))
}

// whenAt is a time as the agents read it: the day too, unless it's today.
func whenAt(unix int64, now time.Time) string {
	t := time.Unix(unix, 0).In(now.Location())
	if t.Format(time.DateOnly) == now.Format(time.DateOnly) {
		return "today at " + t.Format("15:04")
	}
	return t.Format("Mon, Jan 2, 15:04")
}

func agoSays(unix int64, now time.Time) string {
	if d := now.Unix() - unix; d >= 60 {
		return spanSays(d) + " ago"
	}
	return "just now"
}

func spanSays(seconds int64) string {
	minutes := max(1, (seconds+30)/60)
	switch {
	case minutes < 60:
		return fmt.Sprintf("%d min", minutes)
	case minutes < 48*60:
		return strings.TrimSuffix(fmt.Sprintf("%d h %d min", minutes/60, minutes%60), " 0 min")
	}
	return fmt.Sprintf("%d days", (minutes+12*60)/(24*60))
}
