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
// They're kept by us, not in a file of the project's: they're about working in Hegemon's copies, and a project
// may be several repositories.

const maxRules = 4000

// parallelPrompt is for the chats that add tasks.
const parallelPrompt = `How many tasks go at once. By default tasks that change files go one after another. The user can have up to 3 go at once, each in a copy of the project (git worktrees; a project may be one repository, or several in one folder), merged one at a time. When they want that here ("I want this in parallel", "do three at once"), or less of it, or say what must not be done at once, that's a setting: do it in this chat, right away, not as a task. Begin with the command hegemon parallel: it says how it's set now, whether copies are possible here, the rules there are, and what to do next.`

// parallelSteps is said by the command itself, when it's asked how things are: until Dec 25 every chat had it in its
// instructions, for what's done in a project once or never.
const parallelSteps = `To change it:
1. For going up from one, look at the project, reading only: its notes, how it's built, run, tested and deployed. What is there only one of that two tasks would both want: a port, a database, a phone or a simulator, an installed app, a test account, a deploy, files written outside the project? What does a fresh copy lack (it has what git has, and small ignored files such as .env, but no node_modules, no build)? Is the kind of work here such that most tasks would change the same files?
2. Ask only what can't be found out and would go wrong if guessed, two questions at most, in one message. Often there's nothing to ask. If they gave no number, take 2; 3 only where little is shared.
3. Set it: the number, and with --rules the project's rules, whole (they replace the former ones), on standard input:

hegemon parallel 2 --rules <<'EOF'
<the rules>
EOF

The rules go to every task of this project, whose session knows nothing of this conversation; the user sees them in the app, on the tasks' screen. In the user's language, a short list, 10 lines at most, only what's particular to this project:
- each shared thing, and the command that holds it while it's used: hegemon use <name> -- <command> runs the command once nobody else has that name, and others wait in line. Name what belongs to this project with its name (shop-db), what the whole ` + computer + ` has one of plainly (phone);
- what each copy takes of its own instead of waiting: by $HEGEMON_COPY, the copy's number, 1 to 3 (a port 3000 + it, a database of its own); in the project's own folder it isn't set;
- what has to be done in a new copy first (npm ci);
- what goes alone: add such tasks with --alone; a session that finds its task is one can't change that any more, so it holds what it needs.
hegemon parallel 1 goes back to one at a time, the rules stay; --no-rules drops them. Then say in a sentence or two what is set. If the project itself has to be changed for this (a fixed port made a setting), offer it as a task.`

// parallelRev brought it.
const parallelRev = 15

func (c *Chat) tellParallel() bool {
	return !c.isRoom() && !c.isPlanning() && c.meta.PromptRev < parallelRev
}

// setAtOnce changes how many go at once. Those being done end as they began. Caller holds c.mu.
func (c *Chat) setAtOnce(n int) error {
	if n < 1 || n > maxTurns {
		return errors.New("From 1 to 3 tasks can go at once")
	}
	if n > 1 {
		if why := c.cantCopy(); why != "" {
			return errors.New(why)
		}
	}
	c.setAuto(func(a *Auto) { a.AtOnce = n })
	go c.autoStep()
	return nil
}

// parallelState answers GET /api/chats/:id/parallel: whether more than one can go at once, for the tasks'
// screen. Not in the chat's meta: it's looked up on the disk.
func parallelState(id string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	return 200, map[string]any{"most": maxTurns, "why": c.cantCopy()}
}

// projectRules is what goes with every task here besides the rules for all.
type projectRules struct {
	most  int // go at once
	text  string
	alone bool // the user's only project (has.go)
}

// ownRules: caller holds c.mu.
func (c *Chat) ownRules() projectRules {
	return projectRules{c.auto().atOnce(), c.meta.TaskRules, !otherProjects(c.meta.Project)}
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
	c.mu.Lock()
	defer c.mu.Unlock()
	if req.Key != "" {
		n, err := strconv.Atoi(req.Key)
		if err != nil {
			return "", errors.New(parallelUsage)
		}
		if err := c.setAtOnce(n); err != nil {
			return "", err
		}
	}
	if req.To != "" {
		c.meta.TaskRules = req.Text
		c.emitMeta()
		c.scheduleSave()
	}
	s := c.parallelText()
	if req.Key == "" && req.To == "" && !room {
		if c.cantCopy() == "" {
			s += "\n\n" + parallelSteps
		} else {
			s += "\n\nThe rules can be set all the same, a short list in the user's language of what's particular to this project: hegemon parallel --rules, the text on standard input."
		}
	}
	if (req.Key != "" || req.To != "") && len(c.auto().Jobs) > 0 {
		s += "\nThe tasks being done now go on as they began, with the rules they were given. If one has to know something at once: hegemon task answer <its ID>."
		if f := c.inFolder(); f != nil && c.auto().copies() {
			s += "\n" + f.Key + " works in the project's folder itself: the others start beside it at once, in copies, and what they finish is merged by itself once it ends."
		}
	}
	return s, nil
}

// parallelText: caller holds c.mu.
func (c *Chat) parallelText() string {
	var b strings.Builder
	if n := c.auto().atOnce(); n > 1 {
		fmt.Fprintf(&b, "Up to %d tasks that change files go at once here, each in a copy of the project.\n", n)
	} else {
		b.WriteString("Tasks that change files go one at a time here, in the project's folder.\n")
	}
	if why := c.cantCopy(); why != "" {
		b.WriteString("More than one isn't possible as things are: " + why + "\n")
	} else {
		main := c.mainDir()
		if repos := basesOf(main); len(repos) > 1 || repos[0].Path != "." {
			var names []string
			for _, r := range repos {
				names = append(names, r.Path+" (on "+r.Base+")")
			}
			b.WriteString("A copy has all the project's repositories: " + strings.Join(names, ", ") + ".\n")
			if repos[0].Path != "." {
				files, large := looseFiles(main)
				if len(files) > 0 {
					b.WriteString("And the files in none of them: " + shortList(files) + ".\n")
				}
				if len(large) > 0 {
					b.WriteString("Too large to copy, in no repository, so tasks would find them only in the project's folder: " + shortList(large) + ".\n")
				}
			}
		} else {
			b.WriteString("Copies are possible: it's one git repository, on " + repos[0].Base + ".\n")
		}
		if ns := copiesOf(main); len(ns) > 0 {
			fmt.Fprintf(&b, "Copies made so far: %d, in %s.\n", len(ns), filepath.Dir(copyDir(main, 1)))
		}
	}
	if c.meta.TaskRules == "" {
		b.WriteString("The project has no rules of its own for tasks.")
	} else {
		b.WriteString("The project's rules for tasks:\n" + c.meta.TaskRules)
	}
	return b.String()
}

func shortList(l []string) string {
	if len(l) > 12 {
		return strings.Join(l[:12], ", ") + fmt.Sprintf(" and %d more", len(l)-12)
	}
	return strings.Join(l, ", ")
}

const parallelUsage = `usage: hegemon parallel                                 how many tasks go at once in this project, and its rules
       hegemon parallel <1|2|3> [--rules | --no-rules]  set the number; --rules: the project's rules for tasks, on standard input
       hegemon parallel --rules | --no-rules            only the rules`

func cmdParallel(args []string) error {
	r := localRequest{Cmd: "parallel"}
	for _, a := range args {
		switch {
		case slices.Contains([]string{"help", "--help", "-h"}, a):
			fmt.Println(parallelUsage)
			return nil
		case (a == "--rules" || a == "--no-rules") && r.To == "":
			r.To = a[2:]
		case r.Key == "" && len(a) == 1:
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
