package main

// What a new chat starts on (the user, Dec 24: "which agent and model is chosen by default, for the whole app"): the
// settings' model, of any agent, or without a choice there Claude Code's own. The user's friends may have no Claude
// at all, so without a choice it's the agent that's there; and one that was chosen but has gone, or signed out, doesn't
// leave a new project with an error: it starts on another, which is said in the chat, on New and in the settings.
//
// Nothing here ever picks what the user has to agree to: OpenRouter's models, which take money, and Antigravity,
// whose conversations Google keeps, unless it's the only agent on the Mac.

import (
	"cmp"
	"errors"
	"log"
	"slices"
	"time"
)

type startsOn struct {
	Model string `json:"model"`
	// The level chosen with it, "" for the model's usual (effort.go).
	Effort string `json:"effort,omitempty"`
	Why    string `json:"why,omitempty"` // it isn't what's chosen, or can't start: what's wrong with that
	none   bool   // and there's nothing else to start on
}

// startNow is what a chat started without a model is on, as far as is known now.
func startNow() startsOn {
	chosen := settings().Model
	if chosen == "" {
		chosen = conf().Model
	}
	why, gone := unfit(chosen)
	if why == "" {
		_, effort := leveled(chosen, settings().Effort)
		return startsOn{Model: chosen, Effort: effort}
	}
	if gone { // only the model
		return startsOn{Model: firstModel(engineOf(chosen)), Why: why}
	}
	others := false // than Antigravity, on this Mac
	for _, a := range currentAgents() {
		others = others || a.ID != engineAntigravity && a.State != agentAbsent
	}
	for _, a := range currentAgents() {
		if a.State != agentReady || a.ID == engineAntigravity && others {
			continue
		}
		engine := a.ID
		if engine == agentClaude {
			engine = ""
		}
		m := firstModel(engine)
		if bad, _ := unfit(m); bad != "" || m == "" && engine != "" {
			continue
		}
		if chosen == "" && stateOf(agentClaude) == agentAbsent {
			why = "" // nobody chose Claude, and it isn't here
		}
		return startsOn{Model: m, Why: why}
	}
	return startsOn{Model: chosen, Why: why, none: true}
}

// firstModel is an agent's when none is named; "" when it has none (for Claude: Claude Code's own default).
func firstModel(engine string) string {
	switch engine {
	case engineCodex:
		return codexModel()
	case engineOpenCode:
		return goTaskModel()
	case engineAntigravity:
		return antigravityModel()
	}
	return claudeModel()
}

func stateOf(agent string) string {
	for _, a := range currentAgents() {
		if a.ID == agent {
			return a.State
		}
	}
	return agentUnknown
}

// unfit says why no chat can start on the model, "" when one can, or nothing is known against it; gone: its agent is
// there, only the model isn't.
func unfit(model string) (why string, gone bool) {
	who, engine := agentName(engineOf(model)), cmp.Or(engineOf(model), agentClaude)
	state := stateOf(engine)
	switch state {
	case agentAbsent:
		return who + " isn't installed on the " + computer, false
	case agentOut:
		return who + " is signed out on the " + computer, false
	case agentClosed:
		return "Google has closed Antigravity to the account on the " + computer, false
	}
	var list []modelInfo
	switch {
	case paid(model) && openrouterKey() == "":
		return "OpenRouter isn't connected on the " + computer, false
	case paid(model) && orHalted() == orNoKey:
		return "OpenRouter's key on the " + computer + " doesn't work", false
	case paid(model) && orHalted() != "":
		return "There's no money left on OpenRouter", false
	case isGo(model) && currentGo() == nil && state != agentUnknown:
		return "OpenCode Go isn't connected on the " + computer, false
	case isGo(model):
		list = goModels()
	case engine == engineCodex:
		list = codexModels()
	case engine == engineAntigravity:
		list = antigravityModels()
	}
	if len(list) > 0 && !slices.ContainsFunc(list, func(m modelInfo) bool { return m.Value == model }) {
		return who + " doesn't have the model " + modelLabel(model, "") + " any more", true
	}
	return "", false
}

// startingModel is startNow for a chat that's about to start: before it takes another agent, the one chosen is asked
// again, as the user may have just signed in. With no chat's lock held: it may take seconds.
func startingModel() (startsOn, error) {
	s := startNow()
	if s.Why != "" {
		agent := cmp.Or(engineOf(cmp.Or(settings().Model, conf().Model)), agentClaude)
		agentsAnew(func(id string) time.Duration {
			if id == agent {
				return 10 * time.Second
			}
			return 1000 * time.Hour
		})
		s = startNow()
	}
	// Signed out it starts all the same: the agent's own words in the chat say what to do, and the message stays there.
	if s.none && stateOf(cmp.Or(engineOf(s.Model), agentClaude)) == agentAbsent {
		return s, errors.New(s.Why + ", and no other agent is ready: look at Agents and usage in the settings")
	}
	if s.Why != "" {
		log.Printf("a new chat: %s; on %q", s.Why, s.Model)
	}
	return s, nil
}

// word is the notice in a chat that starts on what the user didn't choose; "" for none.
func (s startsOn) word() string {
	engine := engineOf(s.Model)
	switch {
	case s.none:
		return "" // its own error comes next
	case s.Why == "" && engine == engineAntigravity && settings().Model == "": // the only one here
		return "This chat is on Antigravity: Google keeps its conversations, its people may read them, and they're used to improve its products"
	case s.Why == "":
		return ""
	}
	on := agentName(engine)
	if s.Model != "" && engine == engineOf(cmp.Or(settings().Model, conf().Model)) {
		on = doerLabel(s.Model, "", engine)
	}
	return s.Why + ", so this chat is on " + on
}
