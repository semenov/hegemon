package main

// How hard the model thinks: its effort, a level beside the model (the user, Dec 25). Each agent says which levels a
// model has and gets the chosen one its own way: Claude Code at its start and by a control request in the session, Codex
// with each turn, OpenCode in the model's reference (its "variant"), Antigravity in the model's id, one for each level.
//
// "" is that nobody chose: the agent goes by its own usual level, as before there was a choice. The app gets that one
// in modelInfo.Level, where it's known.

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

type level struct {
	ID    string `json:"id"`              // low, high...
	Model string `json:"model,omitempty"` // Antigravity's: the value of the model that is at this level
}

// effortIDs from the least; what an agent names otherwise goes after them.
var effortIDs = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}

// levelsOf puts an agent's levels in order. Codex's "persistent" isn't one: it's a mode, in which it works on by itself
// through stages and sleeps between them, which our chats know nothing of.
func levelsOf(ids []string) (ls []level) {
	for _, id := range ids {
		if id != "" && id != "persistent" {
			ls = append(ls, level{ID: id})
		}
	}
	sortLevels(ls)
	return ls
}

func sortLevels(ls []level) {
	rank := func(l level) int {
		if i := slices.Index(effortIDs, l.ID); i >= 0 {
			return i
		}
		return len(effortIDs)
	}
	slices.SortStableFunc(ls, func(a, b level) int { return rank(a) - rank(b) })
}

func (m modelInfo) hasLevel(id string) bool {
	return slices.ContainsFunc(m.Levels, func(l level) bool { return l.ID == id })
}

// modelOf is the model as the app has it, for Antigravity by any of its levels' values.
func modelOf(model string) (modelInfo, bool) {
	if model == "" {
		model = "default"
	}
	for _, m := range allModels() {
		if m.Value == model || slices.ContainsFunc(m.Levels, func(l level) bool { return l.Model == model }) {
			return m, true
		}
	}
	return modelInfo{}, false
}

// leveled is what to keep for a model and the level chosen for it: a level it hasn't is dropped, Antigravity's
// goes into the model.
func leveled(model, effort string) (string, string) {
	if effort == "" {
		return model, ""
	}
	m, known := modelOf(model)
	if isAG(model) {
		for _, l := range m.Levels {
			if l.ID == effort {
				return l.Model, ""
			}
		}
		return model, ""
	}
	if known && !m.hasLevel(effort) {
		return model, ""
	}
	return model, effort
}

// keepsLevel is the level for another model picked without one: the same, within one agent. The agents' levels cost
// differently, so another agent starts on its own usual one.
func keepsLevel(effort, was, model string) string {
	if engineOf(was) != engineOf(model) || isAG(model) {
		return "" // Antigravity's is in the model already
	}
	return effort
}

func effortName(id string) string {
	switch id {
	case "none":
		return "Off"
	case "xhigh":
		return "XHigh"
	case "":
		return ""
	}
	return strings.ToUpper(id[:1]) + id[1:]
}

// doerLabel is the model's name with the level, where one is chosen: "Opus 5.6 · High".
func doerLabel(model, effort, engine string) string {
	name := modelLabel(model, engine)
	if isAG(model) {
		if m, ok := modelOf(model); ok {
			for _, l := range m.Levels {
				if l.Model == model {
					effort = l.ID
				}
			}
		}
	}
	if effort != "" {
		name += " · " + effortName(effort)
	}
	return name
}

// ---- Antigravity's: a model for each level ----

// agLevel takes "Gemini Neon (High)", gemini-4-neon-high apart. "Orchestrator (Carbon)" isn't a level.
func agLevel(m modelInfo) (id, name, effort string, ok bool) {
	i := strings.LastIndex(m.Name, " (")
	if i < 0 || !strings.HasSuffix(m.Name, ")") {
		return "", "", "", false
	}
	effort = strings.ToLower(m.Name[i+2 : len(m.Name)-1])
	id, ok = strings.CutSuffix(m.Value, "-"+effort)
	return id, m.Name[:i], effort, ok && slices.Contains(effortIDs, effort)
}

// agMerged is Antigravity's list with each model once. Its value is that of its usual level: the one listed first, as
// agy puts what it suggests there (Neon at High, Carbon at Medium), but Medium where the list just goes up from the least.
func agMerged(list []modelInfo) (out []modelInfo) {
	at := map[string]int{}
	for _, m := range list {
		id, name, effort, ok := agLevel(m)
		if !ok {
			out = append(out, m)
			continue
		}
		i, seen := at[id]
		if !seen {
			i = len(out)
			at[id] = i
			m.Name, m.Level = name, effort
			out = append(out, m)
		}
		out[i].Levels = append(out[i].Levels, level{ID: effort, Model: m.Value})
	}
	for i := range out {
		m := &out[i]
		if len(m.Levels) > 1 && m.Level == "low" {
			for _, l := range m.Levels {
				if l.ID == "medium" {
					m.Level, m.Value, m.Resolved = l.ID, l.Model, strings.TrimPrefix(l.Model, agPrefix)
				}
			}
		}
		sortLevels(m.Levels)
	}
	return out
}

// ---- OpenCode's: variants ----

var (
	ocLevelsMu  sync.Mutex
	ocLevelsNow map[string][]string // by the model's value; which is the usual one OpenCode doesn't say
)

func ocLevelsPath() string { return filepath.Join(stateDir, "opencode-levels.json") }

func setOCLevels(list []ocModel) {
	now := map[string][]string{}
	for _, m := range list {
		prefix := map[string]string{"openrouter": ocPrefix, "opencode-go": goPrefix}[m.Provider]
		if prefix == "" {
			continue
		}
		for _, v := range m.Variants {
			now[prefix+m.ID] = append(now[prefix+m.ID], v.ID)
		}
	}
	if len(now) == 0 {
		return
	}
	ocLevelsMu.Lock()
	ocLevelsNow = now
	ocLevelsMu.Unlock()
	data, _ := json.Marshal(now)
	if err := os.WriteFile(ocLevelsPath(), data, 0o644); err != nil {
		log.Printf("opencode: %v", err)
	}
}

func withOCLevels(list []modelInfo) []modelInfo {
	ocLevelsMu.Lock()
	defer ocLevelsMu.Unlock()
	if ocLevelsNow == nil {
		ocLevelsNow = map[string][]string{}
		if data, err := os.ReadFile(ocLevelsPath()); err == nil {
			json.Unmarshal(data, &ocLevelsNow)
		}
	}
	out := slices.Clone(list)
	for i := range out {
		out[i].Levels = levelsOf(ocLevelsNow[out[i].Value])
	}
	return out
}

// ---- Claude Code's and Codex's ----

// setEffort tells Claude Code in its session; null is its own usual level. It holds from its next request.
func (p *claudeProc) setEffort(effort string) {
	var v any
	if effort != "" {
		v = effort
	}
	p.control(map[string]any{"subtype": "apply_flag_settings", "settings": map[string]any{"effortLevel": v}})
}

// cxEffort is the level for the next turn, "" to say none. Codex keeps the last one said for the thread, so once a level
// was said the usual one has to be said too. Caller holds c.mu.
func (c *Chat) cxEffort() string {
	if c.meta.Effort != "" {
		c.meta.EffortSaid = true
		return c.meta.Effort
	}
	if c.meta.EffortSaid {
		if m, ok := modelOf(c.meta.Model); ok {
			return m.Level
		}
	}
	return ""
}

// sameDoer: one session can do both tasks. Caller holds c.mu.
func (c *Chat) sameDoer(a, b Todo) bool {
	am, ae := c.doer(a)
	bm, be := c.doer(b)
	return am == bm && ae == be
}

// agNames are Antigravity's models under their values, named without the level.
func agNames() []modelInfo {
	out := slices.Clone(antigravityModels())
	for i, m := range out {
		if _, name, _, ok := agLevel(m); ok {
			out[i].Name = name
		}
	}
	return out
}

// defaultLabel names what Claude Code's default is now, with the level.
func defaultLabel(effort string) string {
	if d, ok := modelOf(""); ok {
		for _, m := range availableModels() {
			if m.Value != "default" && m.Resolved == d.Resolved {
				return doerLabel(m.Value, effort, "")
			}
		}
	}
	return "the default model"
}
