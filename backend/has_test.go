package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// person sets what somebody has: the projects' folders, and the agents that are installed and signed in.
func person(t *testing.T, projects []string, agents ...string) {
	t.Helper()
	emptyState(t)
	conf()
	was := cfg
	cfg.ProjectsDir = t.TempDir()
	addProjects(projects...)
	havingAgents(t, agents...)
	noFolderStates := func() { foldersMu.Lock(); folders = nil; foldersMu.Unlock() }
	noFolderStates()
	t.Cleanup(noFolderStates)
	t.Setenv("OPENROUTER_API_KEY", "")
	home := homeDir
	homeDir = t.TempDir() // no key and no instructions of the one who runs the tests
	t.Cleanup(func() { cfg, homeDir = was, home })
}

func addProjects(names ...string) {
	for _, p := range names {
		os.MkdirAll(filepath.Join(cfg.ProjectsDir, p), 0o755)
	}
}

func havingAgents(t *testing.T, agents ...string) {
	set := func(known map[string]agentInfo, cx, ag []modelInfo, plan *goPlan) {
		agentsMu.Lock()
		agentsKnown = known
		agentsMu.Unlock()
		cxModelsMu.Lock()
		cxModelsList = cx
		cxModelsMu.Unlock()
		agMu.Lock()
		agModelsList = ag
		agMu.Unlock()
		goMu.Lock()
		goNow = plan
		goMu.Unlock()
	}
	known, cx, ag, plan := map[string]agentInfo{}, []modelInfo{}, []modelInfo{}, (*goPlan)(nil)
	for _, a := range []string{agentClaude, engineCodex, engineOpenCode, engineAntigravity} {
		known[a] = agentInfo{ID: a, State: agentAbsent}
	}
	for _, a := range agents {
		known[a] = agentInfo{ID: a, State: agentReady}
		switch a {
		case engineCodex:
			cx = []modelInfo{{Value: "cx:gpt-6-luna"}}
		case engineAntigravity:
			ag = []modelInfo{{Value: "ag:gemini-helium-medium"}}
		case engineOpenCode:
			plan = &goPlan{}
		}
	}
	set(known, cx, ag, plan)
	t.Cleanup(func() { set(nil, nil, nil, nil) })
}

// instructions is all a chat's agent begins with, whichever it is.
func (c *Chat) instructions() string {
	switch c.meta.Engine {
	case engineCodex:
		return c.cxInstructions(c.cxChoices())
	case engineOpenCode:
		return c.ocInstructions()
	case engineAntigravity:
		return c.agInstructions()
	}
	return c.claudeInstructions()
}

var fourAgents = []string{"", engineCodex, engineOpenCode, engineAntigravity}

// aboutOthers is what somebody with one project shouldn't hear.
var aboutOthers = regexp.MustCompile(`(?i)other projects?\b|another project|different project|hegemon projects|handoff <project>|task need`)

func TestOneProjectOneAgent(t *testing.T) {
	names := map[string]*regexp.Regexp{"": regexp.MustCompile(`\bClaude\b|--claude|Opus`), engineCodex: regexp.MustCompile(`Codex|--codex|Luna|GPT`),
		engineOpenCode: regexp.MustCompile(`OpenCode|--opencode|DeepSeek`), engineAntigravity: regexp.MustCompile(`Antigravity|--antigravity|Gemini|Carbon`)}
	for _, engine := range fourAgents {
		person(t, []string{"one"}, agentID(engine))
		c := newChat(ChatMeta{Project: "one", Engine: engine})
		text := c.instructions()
		if m := aboutOthers.FindString(text); m != "" {
			t.Errorf("%q hears of %q", engine, m)
		}
		for of, re := range names {
			if m := re.FindString(text); of != engine && m != "" {
				t.Errorf("%q hears of %q", engine, m)
			}
		}
		if strings.Contains(text, "OpenRouter") {
			t.Errorf("%q hears of OpenRouter with no key", engine)
		}
		for _, s := range []string{"- → Yes, restart it", "hegemon task add --title", "hegemon handoff --new", "You are the manager", "hegemon models", "hegemon parallel", "--agreed"} {
			if !strings.Contains(text, s) {
				t.Errorf("%q isn't told of %q", engine, s)
			}
		}
		for _, ro := range []bool{true, false} {
			for _, w := range []*workplace{nil, {Dir: "/x"}} {
				rules := rulesFor(Todo{ReadOnly: ro, Model: map[string]string{engineCodex: "cx:x"}[engine]}, w, c.ownRules())
				if m := aboutOthers.FindString(rules); m != "" || !strings.Contains(rules, "hegemon task wait") || strings.Contains(rules, "{") {
					t.Errorf("a task: %q\n%s", m, rules)
				}
			}
		}
	}
}

// Three projects: told of them, and that they may have nothing in common. All the agents: told how to give each a task.
func TestSeveralProjects(t *testing.T) {
	person(t, []string{"one", "two", "three"}, agentClaude, engineCodex, engineOpenCode, engineAntigravity)
	for _, engine := range fourAgents {
		c := newChat(ChatMeta{Project: "one", Engine: engine})
		text := c.instructions()
		for _, s := range []string{"hegemon handoff <project>", "may have nothing to do with each other", "Tasks ask other projects", "work done in other projects"} {
			if strings.Count(text, s) != 1 {
				t.Errorf("%q: %q is there %d times", engine, s, strings.Count(text, s))
			}
		}
		for _, id := range fourAgents {
			if flag := "--" + agentID(id); id != engine && !strings.Contains(text, flag) {
				t.Errorf("%q isn't told of %s", engine, flag)
			}
		}
		if rules := rulesFor(Todo{}, nil, c.ownRules()); !strings.Contains(rules, "hegemon task need <project>") || !strings.Contains(rules, "nothing to do with it") {
			t.Error(rules)
		}
	}
	setFolder("two", func(s *folderState) { s.Archived = true })
	setFolder("three", func(s *folderState) { s.Archived = true })
	if c := newChat(ChatMeta{Project: "one"}); c.hasNow().Others {
		t.Error("archived ones count")
	}
}

// What has come since the session began is told once; what goes isn't told, nor told again when it's back.
func TestHasNote(t *testing.T) {
	for _, engine := range []string{"", engineCodex} {
		person(t, []string{"one"}, agentID(engine))
		c := newChat(ChatMeta{Project: "one", Engine: engine, Started: true, PromptRev: promptRev})
		began := c.hasNow()
		c.meta.Heard = &began
		next := func() string { // the next message
			s := c.hasNote()
			if engine == "" && c.needsNote() != (s != "") {
				t.Error("needsNote says otherwise")
			}
			c.meta.Heard = c.hears()
			return s
		}
		if s := next(); s != "" {
			t.Fatal(s)
		}
		addProjects("two")
		if s := next(); strings.Count(s, "hegemon handoff <project>") != 1 || strings.Count(s, managerOthers) != 1 || strings.Contains(s, "hegemon models") {
			t.Errorf("a second project: %s", s)
		}
		if s := next(); s != "" {
			t.Errorf("again: %s", s)
		}
		havingAgents(t, agentClaude, engineCodex, engineOpenCode)
		other := "--codex"
		if engine != "" {
			other = "--claude"
		}
		if s := next(); !strings.Contains(s, other) || !strings.Contains(s, "--opencode") || strings.Count(s, "hegemon models") == 0 || strings.Contains(s, "handoff") {
			t.Errorf("new agents: %s", s)
		}
		havingAgents(t, agentID(engine))
		os.RemoveAll(filepath.Join(cfg.ProjectsDir, "two"))
		if s := next(); s != "" {
			t.Errorf("what's gone is told: %s", s)
		}
		addProjects("two")
		havingAgents(t, agentClaude, engineCodex, engineOpenCode, engineAntigravity)
		if s := next(); !strings.Contains(s, "--antigravity") || strings.Contains(s, "--opencode") || strings.Contains(s, "handoff") {
			t.Errorf("back again: %s", s)
		}
		// A chat from before this was counted knows of all there was.
		c.meta.Heard = nil
		if s := next(); s != "" || !c.meta.Heard.Others || !c.meta.Heard.Antigravity {
			t.Errorf("an old chat: %s %+v", s, c.meta.Heard)
		}
		// It's on disk, not in what goes to the app.
		data, _ := json.Marshal(c.meta)
		app, _ := json.Marshal(c.metaForApp())
		if !strings.Contains(string(data), `"heard":{`) || strings.Contains(string(app), `"heard"`) {
			t.Errorf("%s\n%s", data, app)
		}
	}
}

func TestPlanningHearsNoNews(t *testing.T) {
	person(t, []string{"one"}, agentClaude)
	c := newChat(ChatMeta{Started: true, PromptRev: promptRev, Heard: &having{Claude: true}})
	havingAgents(t, agentClaude, engineCodex)
	if s := c.hasNote(); s != "" {
		t.Error(s)
	}
}

// Work for other projects set to be done here: the news of them doesn't take that back.
func TestHasNoteHere(t *testing.T) {
	person(t, []string{"one"}, agentClaude)
	c := newChat(ChatMeta{Project: "one", Started: true, PromptRev: promptRev, Heard: &having{Claude: true}})
	patchSettings(json.RawMessage(`{"other_project":"here"}`))
	addProjects("two")
	if s := c.hasNote(); !strings.Contains(s, hereChoice) {
		t.Error(s)
	}
}

func TestFoldersWords(t *testing.T) {
	if !foldersGuarded {
		t.Skip()
	}
	person(t, nil)
	for dir, want := range map[string]string{"Dev": "the project's folder, ~/Dev, or", "work/code": "the project's folder, ~/work/code, or", "": "the project's folder, or",
		"Documents/code": "projects themselves in one of these, ~/Documents/code"} {
		cfg.ProjectsDir = filepath.Join(homeDir, dir)
		if s := foldersWords(); !strings.Contains(s, want) || strings.Contains(s, "{") || strings.Contains(s, "open to you") != (dir == "Documents/code") {
			t.Errorf("%q: %s", dir, s)
		}
	}
	cfg.ProjectsDir = filepath.Join(homeDir, "work")
	if s := searchRefusal("find ~"); !strings.Contains(s, "the project's, ~/work, ~/.config") {
		t.Error(s)
	}
}

// Every piece that's swapped for those who have less is still in the whole text.
func TestInstructionsFit(t *testing.T) {
	for text, pairs := range map[string][]string{managerPrompt: managerAlone, agreedPrompt: agreedAlone, modelsPrompt: modelsOfOne} {
		for i := 0; i < len(pairs); i += 2 {
			if strings.Count(text, pairs[i]) != 1 {
				t.Errorf("it isn't there any more, so who has one project or one agent hears of others: %q", pairs[i])
			}
		}
	}
	for name, rules := range map[string]string{"autoRules": autoRules, "readRules": readRules, "copyRules": copyRulesText} {
		if strings.Count(rules, "{links}") != 1 {
			t.Error(name, "has no place for what's said of other projects")
		}
	}
	if strings.Count(workPrompt, "{agreed}") != 1 {
		t.Error("workPrompt has no {agreed}")
	}
}

// personal is what only the one who began Hegemon has: their servers, projects, folders, names. No text of the program's may say
// it, to an agent or to a person (docs/instructions.md). Comments may.
var personal = regexp.MustCompile(`(?i)homebase|hangar|vladislav|\bvlad\b|/Users/[a-z]|~/Dev\b|~/Sketches\b|\b192\.168\.\d|semenov` + private())

// private is the names of servers and projects that aren't public, from docs/mine.md, which isn't in git: none where it isn't there.
func private() (more string) {
	notes, _ := os.ReadFile("../docs/mine.md")
	if m := regexp.MustCompile(`(?m)^personal: (.+)$`).FindSubmatch(notes); m != nil {
		for _, name := range strings.Split(string(m[1]), ",") {
			if name = strings.TrimSpace(name); name != "" {
				more += `|\b` + regexp.QuoteMeta(name) + `\b`
			}
		}
	}
	return more
}

// personalMay are the places where such a word does something and is told to nobody, or is Hegemon's own address.
var personalMay = map[string]string{
	"hegemon.semenov.ai":         "the relay",
	"ai.semenov.hegemon":         "the app's id",
	"ai.semenov.tower":           "its id before",
	"github.com/semenov/hegemon": "the repository",
}

func TestNothingPersonal(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	n := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		fs := token.NewFileSet()
		tree, err := parser.ParseFile(fs, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(node ast.Node) bool {
			l, ok := node.(*ast.BasicLit)
			if !ok || l.Kind != token.STRING {
				return true
			}
			n++
			s, _ := strconv.Unquote(l.Value)
			if s = strings.TrimSpace(s); len(s) < 30 && !strings.Contains(s, " ") && !strings.Contains(s, "~/") {
				return true // a name in the code: a command it knows, an old address
			}
			for may := range personalMay {
				s = strings.ReplaceAll(s, may, "")
			}
			if m := personal.FindString(s); m != "" {
				t.Errorf("%s says %q, which only one person has (docs/instructions.md): %s", fs.Position(l.Pos()), m, clip(oneLine(s), 120))
			}
			return true
		})
	}
	if n < 1000 {
		t.Errorf("only %d texts looked at", n)
	}
	for _, s := range []string{"see `homebase ls`", "search ~/Dev", "ask Vlad"} {
		if !personal.MatchString(s) {
			t.Errorf("%q goes unnoticed", s)
		}
	}
}
