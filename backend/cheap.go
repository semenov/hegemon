package main

// Which model is the cheap one of each agent, and that everything but the real server takes it where none is named (the
// user, Dec 24: "tests should take a cheap model by default", or they spend the plan on Opus). In the program and not
// in the tests' files, since a scratch server is this program too. How well they follow our rules: docs/testing.md.
//
// What's named stays: a test that needs a better model names it, and says beside it why. In the app nothing changes.

import (
	"log"
	"os"
	"slices"
	"strings"
)

// cheapModels are by engine ("" is Claude), the first that the account has.
var cheapModels = map[string][]string{
	"":                {"haiku"},
	engineCodex:       {cxPrefix + "gpt-6-luna", cxPrefix + "gpt-5.6-luna"},
	engineOpenCode:    {goPrefix + "deepseek-v4.1-flash"},
	engineAntigravity: {agPrefix + "gemini-helium-medium", agPrefix + "gemini-helium-low"},
}

// onCheap: this isn't the real server but a scratch one (TOWER_STATE) or a test. TOWER_MODELS=app gives it the
// app's own defaults, for a look at those.
func onCheap() bool { return cheapIn(stateDir) }

func cheapIn(state string) bool { return state != ownState() && os.Getenv("TOWER_MODELS") != "app" }

// cheapOf is the engine's cheap model, of those there are; "" where it has none of them.
func cheapOf(engine string, there []modelInfo) string {
	for _, m := range cheapModels[engine] {
		if slices.ContainsFunc(there, func(x modelInfo) bool { return x.Value == m }) {
			return m
		}
	}
	return ""
}

// suggested is the model of a list to take when none is named: the first; on a scratch server the cheap one.
func suggested(engine string, list []modelInfo) string {
	if len(list) == 0 {
		return ""
	}
	if onCheap() {
		if m := cheapOf(engine, list); m != "" {
			return m
		}
		log.Printf("%s has none of the cheap models %s any more, so it's %s: look at cheapModels (cheap.go)", agentName(engine), strings.Join(cheapModels[engine], ", "), list[0].Value)
	}
	return list[0].Value
}

// claudeRuns is what Claude Code is started with for the chat's model: "" is its own default, Opus.
func claudeRuns(model string) string {
	if model == "" && onCheap() {
		return cheapModels[""][0]
	}
	return model
}
