package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

// The line for shared things (line.go) as the server sees it: whose each command is, for the managers (`lunokod task line`), who may
// change the order (`lunokod task move w-…`), and for the app, where a task's page shows who waits for whom and what a manager has moved.
//
// A project's manager moves its own project's commands only, and never past another project's that wants the same thing: that one's
// manager knows nothing of it. HQ moves any. What has begun is never interrupted.

// inLine is a ticket with whose it is.
type inLine struct {
	ticket
	project string // the project's chat, by its ID; "" for somebody's own terminal
	name    string // that project's
	task    string // Todo.ID
	key     string
	title   string
	hq      bool
}

// lineNowIn is all in the line, with their owners. No lock held.
func lineNowIn() []inLine {
	var out []inLine
	for _, t := range readLine() {
		x := inLine{ticket: t}
		c := getChat(t.Chat)
		if c != nil {
			c.mu.Lock()
			room, of, task := c.isRoom(), c.meta.Of, c.meta.Task
			c.mu.Unlock()
			if room {
				x.task = task
				c = getChat(of)
			}
		}
		if c != nil {
			c.mu.Lock()
			x.project, x.name, x.hq = c.meta.ID, c.name(), c.isPlanning()
			if i := c.todoAt(x.task); x.task != "" && i >= 0 {
				x.key, x.title = c.todos[i].Key, c.todos[i].name()
			}
			c.mu.Unlock()
		}
		out = append(out, x)
	}
	return out
}

func (x inLine) whose() string {
	switch {
	case x.key != "":
		return fmt.Sprintf("%s: %s “%s”", x.name, x.key, clip(oneLine(x.title), 80))
	case x.project != "":
		return x.name + ": its chat"
	}
	return "a terminal of the user's"
}

// thingsIn is the names in it, with those that hold and those that wait for each. A name nobody of these holds is held by a command
// from before there were tickets, if at all: `other` is what that one has written of itself.
func thingsIn(all []inLine) (names []string) {
	for _, x := range all {
		for _, n := range x.Names {
			if !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	slices.Sort(names)
	return names
}

// Room on the computer (load.go) several have at once.
func sorted(all []inLine, name string) (holds, waits []inLine) {
	for _, x := range all {
		if !slices.Contains(x.Names, name) {
			continue
		}
		if x.Held > 0 {
			holds = append(holds, x)
		} else {
			waits = append(waits, x)
		}
	}
	return holds, waits
}

// oldHolder is who holds it with no ticket, "" for nobody.
func oldHolder(name string) string {
	if !nameRe.MatchString(name) {
		return ""
	}
	f, err := os.OpenFile(filepath.Join(locksDir(), name), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return ""
	}
	defer f.Close()
	if syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB) == nil {
		return ""
	}
	b := make([]byte, 1000)
	n, _ := f.Read(b)
	return cmp.Or(oneLine(strings.ToValidUTF8(string(b[:n]), "")), "somebody")
}

const noLine = "Nobody holds or waits for a shared thing (lunokod use) just now."

// lineText is `lunokod task line [<name>]`: for a project's chat the things its own commands are in line for, for HQ (project "") all.
func lineText(project, only string) string {
	all := lineNowIn()
	var b strings.Builder
	for _, name := range thingsIn(all) {
		holds, waits := sorted(all, name)
		mine := func(x inLine) bool { return x.project == project }
		if only != "" && !strings.EqualFold(only, name) || only == "" && project != "" && !slices.ContainsFunc(waits, mine) && !slices.ContainsFunc(holds, mine) {
			continue
		}
		b.WriteString(name)
		if name == roomName {
			b.WriteString(": room for what's heavy (lunokod load)")
		}
		b.WriteString("\n")
		for _, h := range holds {
			fmt.Fprintf(&b, "  held for %s by %s, %s: %s\n", since(h.Held), h.ID, h.whose(), oneLine(h.Cmd))
		}
		if old := oldHolder(name); len(holds) == 0 && old != "" {
			fmt.Fprintf(&b, "  held by %s\n", old)
		}
		for i, x := range waits {
			fmt.Fprintf(&b, "  %d. %s, %s: %s, waits for %s", i+1, x.ID, x.whose(), oneLine(x.Cmd), since(x.At/1e6))
			if len(x.Names) > 1 {
				b.WriteString(", for " + strings.Join(x.Names, " and ") + " together")
			}
			if x.Lacks != nil && x.Lacks.What != "turn" {
				b.WriteString(", " + x.Lacks.String())
			}
			if x.stale {
				b.WriteString(", its process is stopped: the others go past it")
			}
			if x.move.By != "" {
				b.WriteString("; moved by " + mover(x.move.By) + ": " + oneLine(x.move.Why))
			}
			b.WriteString("\n")
		}
	}
	if b.Len() == 0 {
		return noLine
	}
	return strings.TrimSpace(b.String())
}

func since(ms int64) string {
	return max(0, time.Since(time.UnixMilli(ms))).Round(time.Second).String()
}

const moveUsage = "usage: lunokod task move <what> --first | --last | --before <another> | --after <another>, why on standard input. <what> is a task, for its place in the list (lunokod task list), or <w-...>, a command that waits for a shared thing (lunokod task line shows them)"

func isTicket(key string) bool { return strings.HasPrefix(strings.ToLower(key), ticketPrefix) }

// placeFlags reads what's moved, where to, and why, if that isn't on standard input.
func (r *localRequest) placeFlags(args []string) bool {
	if len(args) < 2 || strings.HasPrefix(args[0], "-") {
		return false
	}
	r.Key = args[0]
	for args = args[1:]; len(args) > 0; args = args[1:] {
		name, value, has := strings.Cut(args[0], "=")
		if name == "--first" || name == "--last" {
			if has || r.Place != "" {
				return false
			}
			r.Place = name[2:]
			continue
		}
		if !has && len(args) > 1 {
			value, args = args[1], args[1:]
		}
		switch {
		case value == "":
			return false
		case name == "--why":
			r.Text = value
		case (name == "--before" || name == "--after") && r.Place == "" && !strings.HasPrefix(value, "-"):
			r.Place = name[2:] + " " + value
		default:
			return false
		}
	}
	return r.Place != ""
}

var movingInLine sync.Mutex

// moveInLine is `lunokod task move w-…`: project "" (HQ) moves any. No lock held.
func moveInLine(req localRequest, project, by string) (string, error) {
	why := clip(oneLine(req.Text), 1000)
	id := strings.ToLower(req.Key)
	place, beside, _ := strings.Cut(strings.ToLower(req.Place), " ")
	if why == "" {
		return "", errors.New("why? A sentence on standard input, in the user's language: they see it with the new order")
	}
	movingInLine.Lock()
	defer movingInLine.Unlock()
	all := lineNowIn()
	find := func(id string) *inLine {
		if i := slices.IndexFunc(all, func(x inLine) bool { return x.ID == id }); i >= 0 {
			return &all[i]
		}
		return nil
	}
	me := find(id)
	switch {
	case me == nil:
		return "", fmt.Errorf("no command %s waits: it has had its turn, or was ended (lunokod task line)", id)
	case project != "" && me.project != project:
		return "", fmt.Errorf("%s isn't this project's: %s. Only the chat over all projects moves that", id, me.whose())
	case me.Held > 0:
		return "", fmt.Errorf("%s runs already, and isn't interrupted. If it hangs: lunokod task runs, lunokod task halt", id)
	}
	x := *me
	line := slices.DeleteFunc(slices.Clone(all), func(o inLine) bool { return o.Held > 0 })
	from := slices.IndexFunc(line, func(o inLine) bool { return o.ID == id })
	rivals := func(o inLine) bool { return o.ID != id && o.shares(x.ticket) }
	to := from // the index it gets, once it's taken out
	switch place {
	case "first":
		to = slices.IndexFunc(line, func(o inLine) bool { return o.ID == id || rivals(o) })
	case "last":
		for i, o := range line {
			if i > from && rivals(o) {
				to = i
			}
		}
	case "before", "after":
		at := slices.IndexFunc(line, func(o inLine) bool { return o.ID == beside })
		if o := find(beside); at < 0 && o != nil {
			return "", fmt.Errorf("%s runs already: nothing goes before it, and all the others come after it", beside)
		}
		if at < 0 || !rivals(line[at]) {
			return "", fmt.Errorf("%s doesn't wait for the same thing as %s (lunokod task line)", cmp.Or(beside, "that"), id)
		}
		if to = at; at > from {
			to--
		}
		if place == "after" {
			to++
		}
	default:
		return "", errors.New("where to? --first, --last, --before <w-…> or --after <w-…>")
	}
	stopped := ""
	if project != "" {
		for i := from - 1; i >= to; i-- {
			if o := line[i]; o.project != project && rivals(o) {
				to, stopped = i+1, fmt.Sprintf(" It stays behind %s, %s: a project's manager puts nothing before another project's commands. If one of yours is before that and can wait, move that one back instead.", o.ID, o.whose())
				break
			}
		}
	}
	if to == from {
		return "", errors.New("nothing to change: it's there already." + stopped)
	}
	keys := make([]int64, len(line)) // the same places, given out anew
	for i, o := range line {
		keys[i] = o.ticket.key()
		if i > 0 && keys[i] <= keys[i-1] {
			keys[i] = keys[i-1] + 1
		}
	}
	line = slices.Insert(slices.Delete(line, from, from+1), to, x)
	moves := map[string]lineMove{}
	for i, o := range line {
		m := o.move
		if o.ID == id {
			m = lineMove{By: by, Why: why, When: time.Now().UnixMilli()}
		}
		if m.Key = keys[i]; m.By != "" || m.Key != o.At {
			moves[o.ID] = m
		}
	}
	if err := ownFolder(lineDir()); err != nil {
		return "", err
	}
	data, _ := json.Marshal(moves)
	if err := writeAside(movesFile(), data); err != nil {
		return "", err
	}
	log.Printf("line: a command moved from %s", by)
	if c := getChat(x.project); c != nil && x.task != "" && !byApp(by) { // that is so with every merge, no news
		c.mu.Lock()
		if i := c.todoAt(x.task); i >= 0 {
			c.todos[i].event(evLine, strings.Join(x.Names, ", ")+": "+why)
			c.todos[i].Events[len(c.todos[i].Events)-1].Who = by
			c.todosChanged()
		}
		c.mu.Unlock()
	}
	go showLines()
	out := id + " is moved; its own session sees that by itself, and so does the user." + stopped
	for _, n := range x.Names {
		out += "\n" + lineText("", n)
	}
	return out, nil
}

// The app itself has moved it: its task merges, or it puts the project's finished work in place.
const (
	byMerge  = "merge"
	byDeploy = "deploy"
)

func byApp(by string) bool { return by == byMerge || by == byDeploy }

// goesFirst: a command waits for room (load.go) that others of its project wait for: of the task that has the turn to merge, or one that
// installs or deploys, for which only one can go at a time (deploys). So it goes before theirs, and as with a manager's move, never past
// another project's. "" if it's neither. No lock held.
func goesFirst(r *Chat, ticket string) string {
	r.mu.Lock()
	room, project, task := r.isRoom(), r.meta.ID, r.meta.Task
	if room {
		project = r.meta.Of
	}
	r.mu.Unlock()
	c := getChat(project)
	if c == nil {
		return ""
	}
	by, why := "", ""
	if room {
		c.mu.Lock()
		j, _ := c.auto().lead(task)
		c.mu.Unlock()
		if j.Merge == mergeNow {
			by, why = byMerge, "its task is being merged, and the others wait for that"
		}
	}
	if by == "" && deploys(ticket) {
		by, why = byDeploy, "it puts the finished work in place, and the others wait for that"
	}
	if by == "" {
		return ""
	}
	moveInLine(localRequest{Key: ticket, Place: "first", Text: why}, project, by) // an error: it's first already
	return by
}

// deploys: it was started by a command that holds <project>-deploy (deliverText), or <project>-deliver, as this project's own tools/deliver.py.
func deploys(id string) bool {
	all := readLine()
	find := func(id string) int {
		return slices.IndexFunc(all, func(t ticket) bool { return id != "" && t.ID == id })
	}
	i := find(id)
	if i < 0 {
		return false
	}
	i = find(all[i].Within)
	return i >= 0 && all[i].Held > 0 && slices.ContainsFunc(all[i].Names, func(n string) bool {
		return strings.HasSuffix(n, "-deploy") || strings.HasSuffix(n, "-deliver")
	})
}

// ---- what the managers are told ----

// lineRev brought linePrompt.
const lineRev = manageRev + 1

// linePrompt is a part of managerPrompt.
const linePrompt = `- What there's only one of (a simulator, a phone, a test stand) the tasks' commands share by lunokod use, and wait for it in line: who came first goes first. lunokod task line shows who holds what, and who waits in what order. That order is yours to change, without asking, where it helps: what's broken, what others wait for and what the user calls urgent goes before what can wait. lunokod task move <w-..., as that list shows it> --first, --last, --before <w-...> or --after <w-...>, with why on standard input, a sentence in the user's language: the user sees the new order, that you changed it, and why. What has begun isn't interrupted.`

// lineHere is that for HQ.
const lineHere = "For what there's only one of (a simulator, a test stand) commands of all projects wait in line (lunokod use): who came first goes first. lunokod task line shows who holds what and who waits; lunokod task move <w-..., as shown there> --first, --last, --before <w-...> or --after <w-...>, with why on standard input, a sentence in the user's language, changes that order, across projects too. The user sees that you did it, and why. What has begun isn't interrupted."

// tellLine: those that hear of managerPrompt or planningPrompt now get it there.
func (c *Chat) tellLine() bool {
	from := managerRev
	if c.isPlanning() {
		from = planningRev
	}
	return c.ofProject() && c.meta.PromptRev >= from && c.meta.PromptRev < lineRev
}

// ---- for the app ----

// LineView is a thing a task holds or waits for, while anybody waits.
type LineView struct {
	Name string    `json:"name"`
	Rows []LineRow `json:"rows"` // who has it, then who waits, in their order
	// Room on the computer itself, for something heavy, and what there isn't enough of (load.go).
	Room  bool   `json:"room,omitempty"`
	Lacks *lacks `json:"lacks,omitempty"`
}

type LineRow struct {
	ID      string `json:"id"`
	Me      bool   `json:"me,omitempty"` // this task's
	Holds   bool   `json:"holds,omitempty"`
	Since   int64  `json:"since,omitempty"`   // unix ms
	Project string `json:"project,omitempty"` // another's
	Key     string `json:"key,omitempty"`     // the task's, with its title; else the project's chat, or a terminal
	Title   string `json:"title,omitempty"`
	Cmd     string `json:"cmd,omitempty"`
	By      string `json:"by,omitempty"` // moved by a manager (byChat, byPlanning) or the app (byMerge, byDeploy), and why
	Why     string `json:"why,omitempty"`
}

var linesShown struct {
	sync.Mutex
	of map[string][]LineView // by task
}

// linesOf is what the app shows of this task's.
func linesOf(task string) []LineView {
	linesShown.Lock()
	defer linesShown.Unlock()
	return linesShown.of[task]
}

func viewsOf(all []inLine) map[string][]LineView {
	of := map[string][]LineView{}
	for _, name := range thingsIn(all) {
		holds, waits := sorted(all, name)
		if len(waits) == 0 {
			continue
		}
		rows := append(slices.Clone(holds), waits...)
		old := ""
		if len(holds) == 0 {
			old = oldHolder(name)
		}
		for i, x := range rows {
			if x.task == "" || slices.ContainsFunc(rows[:i], func(o inLine) bool { return o.task == x.task }) {
				continue
			}
			v := LineView{Name: name}
			if name == roomName {
				i := slices.IndexFunc(waits, func(o inLine) bool { return o.task == x.task })
				if i < 0 { // it has its room, and needn't know who hasn't
					continue
				}
				v.Room = true
				if l := waits[i].Lacks; l != nil && l.What != "turn" {
					v.Lacks = l
				}
			}
			if old != "" {
				v.Rows = append(v.Rows, LineRow{ID: "old", Holds: true, Cmd: clip(old, 160)})
			}
			for _, o := range rows {
				r := LineRow{ID: o.ID, Me: o.task == x.task, Holds: o.Held > 0, Since: o.At / 1e6, Key: o.key, Title: clip(oneLine(o.title), 100), Cmd: clip(oneLine(o.Cmd), 160)}
				if r.Holds {
					r.Since = o.Held
				} else {
					r.By, r.Why = o.move.By, clip(o.move.Why, 300)
				}
				if o.project != x.project {
					r.Project = o.name
				}
				v.Rows = append(v.Rows, r)
			}
			of[x.task] = append(of[x.task], v)
		}
	}
	return of
}

// showLines sends the apps what has changed. No lock held.
func showLines() {
	all := lineNowIn()
	now := viewsOf(all)
	changed := map[string]bool{}
	linesShown.Lock()
	was := linesShown.of
	linesShown.of = now
	linesShown.Unlock()
	for _, of := range []map[string][]LineView{was, now} {
		for task := range of {
			if string(mustJSON(was[task])) != string(mustJSON(now[task])) {
				changed[task] = true
			}
		}
	}
	if len(changed) == 0 {
		return
	}
	for _, c := range allChats() {
		if !c.lockSoon() {
			continue
		}
		if slices.ContainsFunc(c.todos, func(t Todo) bool { return changed[t.ID] }) {
			c.emitTodos()
		}
		c.mu.Unlock()
	}
}

func watchLine() {
	for range time.Tick(longWatch) {
		showLines()
	}
}
