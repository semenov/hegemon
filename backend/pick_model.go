package main

// The model and its level named for a task in words (the user, Dec 25, hgm-ny2tvd: "so that I tell you who does this task
// and you can start it"): `hegemon task add --model "Gemini Carbon" --effort high`, `hegemon task model <task> ...` for one
// that's on the list already, begun or not, as "Who does it" on its page, and `hegemon models`, what there is to name.
//
// A model is named loosely: "carbon", "opus", "gpt astra". Of versions of the same model the newest is meant; when what
// fits is really different, the command lists it and does nothing. OpenRouter's, which take money, aren't given this way: an
// agent's word that the user agreed isn't the user's.

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// pickRev brought modelsPrompt, for the chats that add tasks.
const pickRev = 22

const modelsPrompt = `The user can also say which model does a task, or how hard it thinks ("let Carbon do it", "on Opus, high"): hegemon task add --model "<name>" --effort <level>, both or one of them, with the other options as usual. hegemon models lists the models of every agent and their levels: look there instead of guessing, and write the name as it is there ("карбон" is Carbon). A name without a version means the newest one ("Luna" is GPT-6 Luna, not GPT-5.6 Luna): don't ask about that. If the command answers that several fit, ask the user which, unless what they said settles it. For a task that's on the list already, begun or not: hegemon task model <its ID> with --model, --effort or the agent's flag (hegemon models has them), or --as-chat for the chat's own model again; then, if they want it started and it waits for that, hegemon task start <its ID>. Name an agent, a model or a level only when the user named it, or asked for one by what it is ("the cleverest of Antigravity's"); never choose one yourself because a task looks hard or easy. Who does the task, its level and whether it starts now go only into the command, not into the task's text, even where the text is the user's message word for word: the session that does it would take them for its own work. Say in your answer which one does it.`

// modelsPaid: where there's a key of OpenRouter's (modelsWords).
const modelsPaid = " Models paid from the OpenRouter balance the command refuses: only the user picks them, on the task's page."

func (c *Chat) tellModels() bool {
	return c.ofProject() && !c.isPlanning() && c.meta.PromptRev < pickRev
}

var nameWordRe = regexp.MustCompile(`[\p{L}\p{N}]+(?:\.\p{N}+)*`)

func nameWords(s string) []string { return nameWordRe.FindAllString(strings.ToLower(s), -1) }

// levelNamed is the level's id by how it's called, "" if that's no level.
func levelNamed(s string) string {
	switch s = strings.Join(nameWords(s), ""); s {
	case "extrahigh":
		return "xhigh"
	case "off":
		return "none"
	}
	if slices.Contains(effortIDs, s) {
		return s
	}
	return ""
}

func isUsual(effort string) bool {
	return slices.Contains([]string{"usual", "default"}, strings.ToLower(strings.TrimSpace(effort)))
}

func (m modelInfo) levelNames() string {
	var ids []string
	for _, l := range m.Levels {
		if l.ID == m.Level {
			l.ID += " (its usual)"
		}
		ids = append(ids, l.ID)
	}
	return strings.Join(ids, ", ")
}

// engineFlag is how the commands call the model's agent.
func (m modelInfo) engineFlag() string {
	if engine := engineOf(m.Value); engine != "" {
		return engine
	}
	return agentClaude
}

// findModel is the model meant by a name, of one agent if that's named, and the level if the name has it
// ("Gemini Carbon (High)"). own are paid models the user has picked already, for the chat or for the task.
func findModel(name, agent string, own ...string) (m modelInfo, effort string, err error) {
	var there, costly []modelInfo
	for _, m := range allModels() {
		switch {
		case m.Value == "default" || agent != "" && m.engineFlag() != agent:
		case paid(m.Value) && !slices.Contains(own, m.Value):
			costly = append(costly, m)
		default:
			there = append(there, m)
		}
	}
	fit, effort := fitting(name, agent, there)
	switch {
	case len(fit) == 1:
		return fit[0], effort, nil
	case len(fit) > 1:
		return m, "", fmt.Errorf("several models fit %q, name one of them:\n%s", name, modelLines(fit, agent == ""))
	}
	if fit, _ = fitting(name, agent, costly); len(fit) > 0 {
		return m, "", fmt.Errorf("%s is paid from the OpenRouter balance: only the user can pick it, in \"Who does it\" on the task's page. Add the task with --by-hand and tell them so, or name a model that costs nothing extra (hegemon models)", fit[0].Name)
	}
	if len(there) == 0 {
		return m, "", fmt.Errorf("%s has no models on this %s now (hegemon models)", agentName(agent), computer)
	}
	return m, "", fmt.Errorf("no model %q. There are:\n%s", name, modelLines(there, agent == ""))
}

// fitting are the models a name fits, one if it's clear. The level is only looked for in it when it fits nothing whole
// ("Qwen4 Max" is a model).
func fitting(name, agent string, list []modelInfo) (fit []modelInfo, effort string) {
	raw := strings.ToLower(strings.TrimSpace(name))
	for _, m := range list {
		for _, l := range m.Levels { // Antigravity's own name of a model at a level
			if l.Model != "" && (raw == l.Model || raw == strings.TrimPrefix(l.Model, agPrefix)) {
				return []modelInfo{m}, l.ID
			}
		}
	}
	words := nameWords(name)
	if fit = byWords(raw, words, agent, list); len(fit) > 0 {
		return fit, ""
	}
	for _, n := range []int{2, 1} { // "extra high"
		if len(words) <= n {
			continue
		}
		if effort = levelNamed(strings.Join(words[len(words)-n:], " ")); effort != "" {
			words = words[:len(words)-n]
			return byWords(strings.Join(words, " "), words, agent, list), effort
		}
	}
	return nil, ""
}

func byWords(raw string, words []string, agent string, list []modelInfo) []modelInfo {
	if len(words) == 0 {
		return nil
	}
	pick := func(fits func(modelInfo) bool) (out []modelInfo) {
		for _, m := range list {
			if fits(m) {
				out = append(out, m)
			}
		}
		// Claude's models are there in Antigravity too, where Google keeps what they're told: only by its name.
		if agent == "" && slices.ContainsFunc(out, func(m modelInfo) bool { return engineOf(m.Value) == "" }) {
			out = slices.DeleteFunc(out, func(m modelInfo) bool { return isAG(m.Value) })
		}
		return newest(out)
	}
	plain := func(ws []string) string { // "Claude Opus 5.5" is Claude Code's "Opus 5.5" too
		return strings.Join(slices.DeleteFunc(slices.Clone(ws), func(w string) bool { return w == "claude" }), " ")
	}
	in := func(name string) func(modelInfo) bool {
		return func(m modelInfo) bool {
			n := m.Name
			if name == "main" {
				n, _, _ = strings.Cut(n, " (") // "Carbon" is Gemini Carbon, not Orchestrator (Carbon)
			}
			id := m.Resolved
			if len(m.Levels) > 0 && isAG(m.Value) { // its usual level is in it
				id = strings.TrimSuffix(id, "-"+m.Level)
			}
			has := append(nameWords(n), nameWords(id)...)
			if name == "main" && n != m.Name {
				has = nameWords(n)
			}
			if engineOf(m.Value) == "" {
				has = append(has, "claude")
			}
			for _, w := range words {
				if !slices.ContainsFunc(has, func(h string) bool {
					return h == w || len(w) > 1 && !isDigit(w[0]) && strings.HasPrefix(h, w)
				}) {
					return false
				}
			}
			return true
		}
	}
	for _, fits := range []func(modelInfo) bool{
		func(m modelInfo) bool { return raw == strings.ToLower(m.Value) || raw == strings.ToLower(m.Resolved) },
		func(m modelInfo) bool { return plain(words) != "" && plain(nameWords(m.Name)) == plain(words) },
		in("main"), in("whole"),
	} {
		if out := pick(fits); len(out) > 0 {
			return out
		}
	}
	return nil
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// newest leaves of one agent's versions of the same model ("GPT-6.3 Astra", "GPT-6 Astra") only the newest.
func newest(list []modelInfo) (out []modelInfo) {
	apart := func(m modelInfo) (family string, version float64) {
		var words []string
		for _, w := range nameWords(m.Name) {
			if v, err := strconv.ParseFloat(w, 64); err == nil {
				version = v
			} else {
				words = append(words, w)
			}
		}
		return m.Engine + " " + strings.Join(words, " "), version
	}
	at := map[string]int{}
	for _, m := range list {
		family, version := apart(m)
		i, seen := at[family]
		if !seen {
			at[family] = len(out)
			out = append(out, m)
		} else if _, had := apart(out[i]); version > had {
			out[i] = m
		}
	}
	return out
}

func modelLines(list []modelInfo, agents bool) string {
	var b strings.Builder
	latest := newest(list)
	for _, m := range list {
		b.WriteString("- " + m.Name)
		if !slices.ContainsFunc(latest, func(l modelInfo) bool { return l.Value == m.Value }) {
			b.WriteString(" (older, only by its version)")
		}
		if agents {
			b.WriteString(" (--" + m.engineFlag() + ")")
		}
		if ls := m.levelNames(); ls != "" {
			b.WriteString(": " + ls)
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// modelsText: `hegemon models [<agent>]`.
func modelsText(agent string) (string, error) {
	agents := []string{agentClaude, engineCodex, engineOpenCode, engineAntigravity}
	if agent = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(agent)), "--"); agent != "" {
		if !slices.Contains(agents, agent) {
			return "", fmt.Errorf("no agent %q: there are %s", agent, strings.Join(agents, ", "))
		}
		agents = []string{agent}
	}
	var parts []string
	for _, a := range agents {
		var list, costly []modelInfo
		for _, m := range allModels() {
			switch {
			case m.engineFlag() != a || m.Value == "default":
			case paid(m.Value):
				costly = append(costly, m)
			default:
				list = append(list, m)
			}
		}
		head := agentName(a) + " (--" + a + ")"
		if a == engineAntigravity {
			head += "; Google keeps its conversations"
		}
		if len(list) > 0 {
			for _, w := range pickWarnings(list) {
				head += "; " + w
			}
			parts = append(parts, head+":\n"+modelLines(list, false))
		} else {
			parts = append(parts, head+": none on this "+computer+" now")
		}
		if len(costly) > 0 && openrouterKey() != "" {
			var names []string
			for _, m := range costly {
				names = append(names, m.Name)
			}
			parts = append(parts, "OpenCode, paid from the OpenRouter balance; only the user can pick these, on the task's page: "+strings.Join(names, ", "))
		}
	}
	return "A model and its levels, from the least; for hegemon task add or hegemon task model <task>: --model \"<name>\" --effort <level>\n\n" + strings.Join(parts, "\n\n"), nil
}

// pickWarnings is why a task on these models wouldn't go now, said once for each limit.
func pickWarnings(list []modelInfo) (out []string) {
	for _, m := range list {
		w, _ := unfit(m.Value)
		if w == "" {
			if until, hit := limitOf(m.Value); hit {
				w = "its limit is used up until " + until.Format("Jan 2, 15:04")
				if isAG(m.Value) { // counted apart
					w = map[string]string{agGemini: "the limit of its Gemini models", agOthers: "the limit of its other models"}[agGroup(m.Value)] + " is used up until " + until.Format("Jan 2, 15:04")
				}
			}
		}
		if w != "" && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// engineModel is what an agent named without a model does a task on. Caller holds c.mu.
func (c *Chat) engineModel(engine string) (model, effort string, err error) {
	switch {
	case engine == agentClaude:
		return claudeNamed, "", nil
	case engine == c.meta.Engine:
		return c.meta.Model, c.meta.Effort, nil
	case engine == engineCodex:
		if model = codexModel(); model == "" {
			err = errors.New("Codex isn't installed on this " + computer + ": leave --codex out")
		}
	case engine == engineOpenCode:
		if model = goTaskModel(); model == "" { // never one that takes money by itself
			err = errors.New("There's no OpenCode Go subscription on this " + computer + ": leave --opencode out. A model paid from the OpenRouter balance only the user can pick, on the task's page")
		}
	case engine == engineAntigravity:
		if model = antigravityModel(); model == "" {
			err = errors.New("Antigravity isn't installed on this " + computer + ": leave --antigravity out")
		}
	default:
		err = fmt.Errorf("no agent %q", engine)
	}
	return model, effort, err
}

// named reports whether the command says who does the task.
func (r localRequest) named() bool { return r.Engine != "" || r.Model != "" || r.Effort != "" }

// pickDoer sets who does the task to what the command names; what it doesn't name stays as the task has it.
// Caller holds c.mu.
func (c *Chat) pickDoer(t *Todo, req localRequest) error {
	model, effort := t.Model, t.Effort
	now, _ := c.doer(*t)
	if req.Engine != "" && (req.Model == "" || req.Engine == engineCodex || req.Engine == engineAntigravity) {
		var err error
		if model, effort, err = c.engineModel(req.Engine); err != nil {
			return err
		}
	}
	if req.Model != "" {
		m, level, err := findModel(req.Model, req.Engine, c.meta.Model, now)
		if err != nil {
			return err
		}
		model, effort = leveled(m.Value, keepsLevel(t.Effort, now, m.Value))
		if req.Effort == "" {
			req.Effort = level
		}
	}
	if req.Effort != "" {
		if model == "" { // the chat's, but at a level of its own
			if model = c.meta.Model; model == "" {
				model = claudeNamed
			}
		}
		on, _ := c.doer(Todo{Model: model})
		m, known := modelOf(on)
		if isUsual(req.Effort) {
			effort = ""
			if isAG(model) && known {
				model = m.Value
			} else if model == claudeNamed { // where "" is the chat's level
				effort = m.Level
			}
		} else {
			effort = levelNamed(req.Effort)
			label := modelLabel(on, "")
			if on == "" {
				label = defaultLabel("")
			}
			switch {
			case known && len(m.Levels) == 0:
				return fmt.Errorf("%s has no levels to choose from: leave --effort out", label)
			case known && !m.hasLevel(effort):
				return fmt.Errorf("%s has no level %q. It has: %s", label, req.Effort, m.levelNames())
			case effort == "":
				return fmt.Errorf("no level %q: there are %s", req.Effort, strings.Join(effortIDs, ", "))
			}
			model, effort = leveled(model, effort)
		}
	}
	t.Model, t.Effort = model, effort
	return nil
}

// doerWords says who does the task, for the agent that has named it: the user hears it from there. Caller holds c.mu.
func (c *Chat) doerWords(t Todo) string {
	what := c.doerName(t)
	model, _ := c.doer(t)
	for _, w := range pickWarnings([]modelInfo{{Value: model}}) {
		what += ". Tell the user: " + w
	}
	return what
}

// doerName is the agent, the model and the level. Caller holds c.mu.
func (c *Chat) doerName(t Todo) string {
	model, effort := c.doer(t)
	what := doerLabel(model, effort, "")
	if model == "" || model == claudeNamed {
		what = defaultLabel(effort)
	}
	if engine := agentName(engineOf(model)); !strings.HasPrefix(what, engine) {
		what += ", " + engine
	}
	return what
}

// modelOfTask: `hegemon task model` in the project's chat, the same as "Who does it" on the task's page. Caller holds c.mu.
func (c *Chat) modelOfTask(req localRequest) (string, error) {
	t := c.findTask(req.Key)
	if t == nil {
		return "", fmt.Errorf("no task %q in this project (`hegemon task list`)", req.Key)
	}
	if t.Cancelled {
		return "", t.isCancelled()
	}
	if t.Done > 0 {
		return "", fmt.Errorf("%s is done already. To have something more done there by another model, add a task with --after %s and --model", t.Key, t.Key)
	}
	next := *t
	if req.AsChat {
		next.Model, next.Effort = byChat, ""
	} else if err := c.pickDoer(&next, req); err != nil {
		return "", err
	} else if next.Model == "" { // the chat's own agent named, on Claude Code's default
		next.Model = claudeNamed
	}
	id, key, was := t.ID, t.Key, t.Skipped
	c.mu.Unlock()
	status, resp := editTodo(c.meta.ID, mustJSON(map[string]string{"id": id, "model": next.Model, "effort": next.Effort}))
	c.mu.Lock()
	if e, ok := resp.(map[string]string); status != 200 && ok {
		return "", errors.New(e["error"])
	}
	i := c.todoAt(id)
	if i < 0 {
		return "", errors.New(key + " has just ended")
	}
	c.showCard(id)
	then := "It starts by itself in its turn."
	switch now := c.todos[i]; {
	case now.Running:
		then = "It's being done: it goes on with that from where it is."
	case was != "" && now.Skipped == "":
		then = "It had stopped for want of the other one, and goes on by itself now."
	case now.Failed:
		then = "It has failed before: hegemon task start " + key + " has it go on, if the user wants that."
	case now.Skipped != "":
		then = "It needs the user's answer first, and goes on with that then."
	case !now.Auto && !now.asked():
		then = "It waits to be started: hegemon task start " + key + ", if the user wants that."
	}
	return key + " is done by " + c.doerWords(c.todos[i]) + ". " + then, nil
}
