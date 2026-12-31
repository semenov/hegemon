package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// How many tasks that change files a project does at once (Auto.AtOnce), and its rules for tasks: what there's
// one of and has to be held while it's used, what a copy takes of its own, what is done alone (the user, Dec 24:
// "maybe through the chat, since it depends on the project what can be done in parallel there, what's shared,
// maybe there has to be a queue for it"). The number is set in the app too; the rules only in the chat, where
// Claude looks at the project first: `hegemon parallel`. Every task of the project gets them with its own
// rules (rulesFor), and the chat with the list of tasks (tasksNote).
//
// They're kept by us, not in a file of the project's: they're about working in Hegemon's copies.

const maxRules = 4000

// parallelPrompt is for the chats that add tasks.
var parallelPrompt = strings.ReplaceAll(`How many tasks go at once. In a project with git in its own folder each task that changes files works in a copy of the project (a git worktree) and is merged into it; by default they go one after another, and the user can have up to {most} go at once. Without git there they go one after another in the folder itself. When they want that here ("I want this in parallel", "do three at once"), or less of it, or say what must not be done at once, that's a setting: do it in this chat, right away, not as a task. Begin with the command hegemon parallel: it says how it's set now, whether more is possible here, the rules there are, and what to do next.`, "{most}", strconv.Itoa(maxTurns))

// parallelSteps is said by the command itself, when it's asked how things are: until Dec 25 every chat had it in its
// instructions, for what's done in a project once or never.
var parallelSteps = strings.ReplaceAll(`To change it:
1. For going up from one, or for a task that couldn't manage in a copy, look at the project, reading only: its notes, how it's built, run, tested and deployed. What is there only one of that two tasks would both want: a port, a database, a phone or a simulator, an installed app, a test account, a deploy, files written outside the project? What does a fresh copy lack (it has what git has, and small ignored files such as .env, but no node_modules, no build, nothing uncommitted)? Is the kind of work here such that most tasks would change the same files?
2. Ask only what can't be found out and would go wrong if guessed, two questions at most, in one message. Often there's nothing to ask. If they gave no number, take 2; 3 and more only where little is shared. Up to {most} are possible: they're merged one at a time and share this ` + computer + `'s memory and the limits of the subscription, so past 3 or 4 it goes faster only where the tasks are long and their builds and checks light.
3. Set it: the number, and with --rules the project's rules, whole (they replace the former ones), on standard input:

hegemon parallel 2 --rules <<'EOF'
<the rules>
EOF

The rules go to every task of this project, whose session knows nothing of this conversation; the user sees them in the app, on the tasks' screen. In the user's language, a short list, 10 lines at most, only what's particular to this project:
- what each copy takes of its own, so that nobody waits; this comes first, wherever it's possible: by $HEGEMON_COPY, the copy's number, from 1 up (a port 3000 + it, a database, a data folder, a simulator of its own); in the project's own folder it isn't set;
- what there's really only one of (a phone, a test stand), and the command that holds it, for the shortest time, without the builds before it: hegemon use <name> -- <command> runs the command once nobody else has that name, and others wait in line. Name what belongs to this project with its name (shop-db), what the whole ` + computer + ` has one of plainly (phone);
- what has to be done in a new copy first (npm ci);
- what goes alone: add such tasks with --alone; a session that finds its task is one can't change that any more, so it holds what it needs.
hegemon parallel 1 goes back to one at a time, the rules stay; --no-rules drops them. Then say in a sentence or two what is set. If the project itself has to be changed for this (a fixed port made a setting), offer it as a task.`, "{most}", strconv.Itoa(maxTurns))

// parallelRev brought it.
const parallelRev = 15

func (c *Chat) tellParallel() bool {
	return c.ofProject() && !c.isPlanning() && c.meta.PromptRev < parallelRev
}

// setAtOnce changes how many go at once; why: lookOneByOne has just said it. Those being done end as they began. Caller holds c.mu.
func (c *Chat) setAtOnce(n int, why string) error {
	if n < 1 || n > maxTurns {
		return fmt.Errorf("From 1 to %d tasks can go at once", maxTurns)
	}
	if n > 1 && why != "" {
		return errors.New(why)
	}
	c.setAuto(func(a *Auto) { a.AtOnce = n })
	go c.autoStep()
	return nil
}

// parallelState answers GET /api/chats/:id/parallel: whether more than one can go at once, looked up anew for the tasks'
// screen (Auto.Serial is from the last time).
func parallelState(id string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	return 200, map[string]any{"most": maxTurns, "why": c.lookOneByOne()}
}

// projectRules is what goes with every task here besides the rules for all.
type projectRules struct {
	most  int // go at once
	text  string
	alone bool     // the user's only project (has.go)
	repos []string // it lies around these (around.go)
	dir   string   // its folder
}

// ownRules: caller holds c.mu.
func (c *Chat) ownRules() projectRules {
	return projectRules{c.atOnce(), c.meta.TaskRules, !otherProjects(c.meta.Project), innerRepos(c.mainDir()), c.mainDir()}
}

func (p projectRules) note() string {
	if p.text == "" {
		return ""
	}
	return "\n\nThis project's own rules for tasks, agreed with the user; where they say otherwise than the above, they hold:\n" + p.text
}

// parallelCommand: `hegemon parallel` in a chat; room: said in a task's conversation.
func (c *Chat) parallelCommand(req localRequest, room bool) (string, error) {
	if c.isPlanning() {
		return "", errors.New("this is for a project: its own chat sets it")
	}
	if room && (req.Key != "" || req.To != "") {
		return "", errors.New("the number and the rules are set in the project's chat, with the user: say in your report what should be there")
	}
	if utf8.RuneCountInString(req.Text) > maxRules {
		return "", fmt.Errorf("the rules are over %d characters: keep only what's particular to this project", maxRules)
	}
	if req.To == "rules" && req.Text == "" {
		return "", errors.New("give the rules on standard input")
	}
	why := c.lookOneByOne()
	c.mu.Lock()
	main, base := c.mainDir(), c.folderBase()
	c.mu.Unlock()
	if base == "" {
		base = mergeBase(main)
	}
	copies := len(copiesOf(main))
	c.mu.Lock()
	defer c.mu.Unlock()
	if req.Key != "" {
		n, err := strconv.Atoi(req.Key)
		if err != nil {
			return "", errors.New(parallelUsage)
		}
		if err := c.setAtOnce(n, why); err != nil {
			return "", err
		}
	}
	if req.To != "" {
		c.meta.TaskRules = req.Text
		c.emitMeta()
		c.scheduleSave()
	}
	s := c.parallelText(base, copies)
	if req.Key == "" && req.To == "" && !room {
		if why == "" {
			s += "\n\n" + parallelSteps
		} else {
			s += "\n\nThe rules can be set all the same, a short list in the user's language of what's particular to this project: hegemon parallel --rules, the text on standard input."
		}
	}
	if (req.Key != "" || req.To != "") && len(c.auto().Jobs) > 0 {
		s += "\nThe tasks being done now go on as they began, with the rules they were given. If one has to know something at once: hegemon task answer <its ID>."
		if f := c.inFolder(); f != nil && c.atOnce() > 1 {
			s += "\n" + f.Key + " works in the project's folder itself: the others start beside it at once, in copies, and what they finish is merged by itself once it ends."
		}
	}
	return s, nil
}

// parallelText: base is what the tasks are merged into, copies how many there are. Caller holds c.mu.
func (c *Chat) parallelText(base string, copies int) string {
	var b strings.Builder
	if why := c.auto().Serial; why != "" {
		b.WriteString(why + " They work in the project's folder itself, and more at once isn't possible.\n")
		if !there(filepath.Join(c.mainDir(), ".git")) {
			b.WriteString("It takes a git repository with a commit in " + c.mainDir() + " itself; repositories deeper in it don't count. Offer the user git init there only if they want tasks in parallel, and mind what must not be committed (.gitignore).\n")
		}
	} else {
		if n := c.atOnce(); n > 1 {
			fmt.Fprintf(&b, "Up to %d tasks that change files go at once here", n)
		} else {
			b.WriteString("Tasks that change files go one at a time here")
		}
		fmt.Fprintf(&b, ", each in a copy of the project, merged into %s. Up to %d at once are possible.\n", base, maxTurns)
		if copies > 0 {
			fmt.Fprintf(&b, "Copies there now: %d, in %s; one that isn't needed for a week is removed, and made anew when it is.\n", copies, copiesRoot())
		}
	}
	if c.meta.TaskRules == "" {
		b.WriteString("The project has no rules of its own for tasks.")
	} else {
		b.WriteString("The project's rules for tasks:\n" + c.meta.TaskRules)
	}
	return b.String()
}

var parallelUsage = strings.ReplaceAll(`usage: hegemon parallel                                 how many tasks go at once in this project, and its rules
       hegemon parallel <1-{most}> [--rules | --no-rules] set the number; --rules: the project's rules for tasks, on standard input
       hegemon parallel --rules | --no-rules            only the rules`, "{most}", strconv.Itoa(maxTurns))

func isNumber(s string) bool { _, err := strconv.Atoi(s); return err == nil }

func cmdParallel(args []string) error {
	r := localRequest{Cmd: "parallel"}
	for _, a := range args {
		switch {
		case slices.Contains([]string{"help", "--help", "-h"}, a):
			fmt.Println(parallelUsage)
			return nil
		case (a == "--rules" || a == "--no-rules") && r.To == "":
			r.To = a[2:]
		case r.Key == "" && isNumber(a):
			r.Key = a
		default:
			return errors.New(parallelUsage)
		}
	}
	if r.To == "rules" {
		var err error
		if r.Text, err = taskFromStdin(); err != nil {
			return errors.New("give the rules on standard input")
		}
	}
	return askServer(r)
}
