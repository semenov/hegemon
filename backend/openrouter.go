package main

// Until Dec 31 OpenCode's models could also be paid for by use, from an OpenRouter balance: a model value "or:<its id there>".
// The user gave it up (hgm-eewhgc), so OpenCode works on its Go subscription alone. What was saved with such a model goes on
// with the nearest one of the subscription: chats and sessions as they're loaded (newChat), tasks, schedules, the settings.
// A finished task keeps its own, which is who did it; what was spent stays in the statistics.

import "strings"

const orPrefix = "or:"

// fromRouter are the models there were, by their ids there, and what takes their place.
var fromRouter = map[string]struct{ name, now string }{
	"~deepseek/deepseek-flash-latest": {"DeepSeek Flash", goUsual},
	"~z-ai/glm-flash-latest":          {"GLM Flash", goPrefix + "glm-5.3-flash"},
	"minimax/minimax-m3.1-flash":      {"MiniMax Flash", goPrefix + "minimax-m4"},
	"~deepseek/deepseek-pro-latest":   {"DeepSeek Pro", goPrefix + "glm-5.3"},
	"~moonshotai/kimi-pro-latest":     {"Kimi Pro", goPrefix + "kimi-k3.1-pro"},
}

func onRouter(model string) bool { return strings.HasPrefix(model, orPrefix) }

// offRouter is the model to go on with; any other than OpenRouter's stays.
func offRouter(model string) string {
	if !onRouter(model) {
		return model
	}
	if m, ok := fromRouter[strings.TrimPrefix(model, orPrefix)]; ok {
		return m.now
	}
	return goUsual
}

// leaveRouter does it for what's saved. The levels of the two aren't the same, so the new one starts on its usual.
func leaveRouter(model, effort *string) bool {
	if !onRouter(*model) {
		return false
	}
	*model, *effort = offRouter(*model), ""
	return true
}

// cost is what a task's runs took from that balance, in dollars. Those done in one session with others counted what it took meanwhile.
func (t Todo) cost() float64 {
	sum := 0.0
	for _, r := range t.Runs {
		sum += r.Cost
	}
	return sum
}
