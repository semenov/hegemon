package main

import (
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"slices"
	"strings"
	"time"
)

// The order of a project's tasks is one, for the user, who drags them, and for the agent of the project's chat, its manager, who has
// `hegemon task move` (hgm-mdf8nd; the user, Dec 26: "let's have one order, for me and for the agent, so that one can look and
// understand what's going on. If it has changed, I'll know the agent did it, and take it up with the agent"). No priorities, no order of the agent's own, and what
// the user has moved isn't held against it. What the list shows is what's done next (pick).
//
// The list also orders itself (askedFirst): what the user started or answered, what goes on, what others wait for. One put somewhere on purpose
// stays there all the same (Place), until something new happens to it itself.

// Place is where a task was put on purpose, and by whom.
type Place struct {
	At  int64  `json:"at"`            // unix ms
	By  string `json:"by,omitempty"`  // byChat, byPlanning; "" the user, by dragging
	To  string `json:"to,omitempty"`  // first, last, or before, after with the other's key; "" where it only came along with the one it continues
	Why string `json:"why,omitempty"` // in the agent's words
	// The rank it has there (askedFirst), and the one it had by itself: once that is a better one (the user has started it, say), it counts again.
	Rank int `json:"rank"`
	From int `json:"from"`
}

const (
	rankFirst = 1 // as of those asked for that have begun: what's asked for later comes after it
	rankAsked = 5 // up to here they're what the user asked for, and what goes with it
	rankLast  = 7
)

// orderRev brought orderPrompt.
const orderRev = lineRev + 1

// orderPrompt is a part of managerPrompt; chats that knew that before get it by itself.
const orderPrompt = `- The order of the tasks is yours to keep, without asking. There is one list, the one the user sees and drags tasks in, and the tasks are done in that order. What's broken comes before what's new, and so does what other tasks or projects wait for and what the user calls urgent; what's large and not pressing waits. Mostly the order is right as it is: move a task only for a reason, not to tidy up.
  - hegemon task move <its ID> --first, --last, --before <another's ID> or --after <another's ID>, with why on standard input: a short sentence in the user's language, which they see on the task ("Without it the build fails for everybody"). Here --after is only the place in the list; in hegemon task add it means that the new task goes on in the other's session. What continues a task moves along with it.
  - A new one right in its place: hegemon task add --first --why "<why>", or --before <another's ID> --why "<why>", with the rest as usual. Right after one that it has nothing else to do with: add it, then hegemon task move <the new ID> --after <that ID>.
  - hegemon task start is not for the order: it's for one that has stopped, or that doesn't start by itself.
  - What has begun isn't interrupted: the first one takes the next free place. "Urgent" means first in the list and no more: don't stop another task for it, and don't ask whether you should. Only if the user says in so many words not to wait for the one being done: put it first, stop one that's being done (hegemon task stop) and start that again straight away (hegemon task start), and it goes on after the urgent one, from where it was.
  - hegemon task list shows the order, and what was moved by whom. If the user has put something somewhere themselves, move it only for a reason they couldn't know of, and tell them.`

// orderNews goes before it to a chat that has been the manager already.
const orderNews = "As the manager of this project you can now change the order of its tasks:\n\n"

// orderHere is that for HQ, which has it in planningPrompt.
const orderHere = "The order in which a project's tasks are done is its list's, the one the user sees and drags tasks in; the project's own chat keeps it. When the user calls something urgent here, or the matter needs it, change it yourself, in any project: hegemon task move <its ID> --first, --last, --before <another's ID> or --after <another's ID> (only the place in the list), with why on standard input, a short sentence in the user's language, which they see on the task; for a new one hegemon task add … --first --why \"<why>\". What has begun isn't interrupted, also for something urgent: the first one takes the next free place."

// tellOrder: those that hear of managerPrompt or planningPrompt now get it there.
func (c *Chat) tellOrder() bool {
	from := managerRev
	if c.isPlanning() {
		from = planningRev
	}
	return c.ofProject() && c.meta.PromptRev >= from && c.meta.PromptRev < orderRev
}

// ranked is the rank of each task by what has happened to it, as askedFirst orders them. id is the one asked for just now, "" for none.
// Caller holds c.mu.
func (c *Chat) ranked(id string) func(t Todo) int {
	with := map[string]bool{}
	if i := c.todoAt(id); i >= 0 {
		for _, j := range c.chain(i) {
			with[c.todos[j].ID] = true
		}
	}
	needed := neededTasks()
	return func(t Todo) int {
		fresh := 0
		if !t.begun() {
			fresh = 2
		}
		switch {
		case t.Running:
			return 0
		case t.ID == id:
			return 2 + fresh
		case t.asked():
			return 1 + fresh
		case id != "" && (with[t.ID] || t.Waits == id):
			return rankAsked
		case t.Auto && t.Skipped == "" && !t.Parked && t.Waits == "" && (!t.Follows || t.Ready) && (t.begun() || needed[t.ID]):
			return 6
		}
		return rankLast
	}
}

// placed is the rank of a task that has this one by itself.
func (t Todo) placed(own int) int {
	switch p := t.Place; {
	case p == nil || own == 0:
		return own
	case own < p.From:
		return min(own, p.Rank)
	default:
		return p.Rank
	}
}

// early: it was put among those the user asked for, and so isn't passed over for them; late: the user asked for it, and it was put
// behind others all the same.
func (t Todo) early() bool { return t.Place != nil && t.Place.Rank <= rankAsked }
func (t Todo) late() bool {
	return t.Place != nil && t.Place.Rank > rankAsked && t.Place.From <= rankAsked
}

// settle gives the tasks with these IDs, which stand in the list where they were put just now, a rank that keeps them there: that of
// the next one, or, put after another on purpose, of the one before. Caller holds c.mu.
func (c *Chat) settle(ids []string, p Place, after bool) {
	own := c.ranked("")
	p.At = time.Now().UnixMilli()
	line := c.inLine()
	at := func(id string) *Todo { return &c.todos[c.todoAt(id)] }
	put := func(id string, rank int) {
		t, q := at(id), p
		if q.Rank, q.From = rank, own(*t); id == line[0] {
			q.Rank = rankFirst
		}
		t.Place = &q
	}
	for i, id := range line {
		if after && i > 0 && slices.Contains(ids, id) {
			prev := *at(line[i-1])
			put(id, prev.placed(own(prev)))
		}
	}
	rank := rankLast
	for _, id := range slices.Backward(line) {
		if t := *at(id); !slices.Contains(ids, id) {
			rank = t.placed(own(t))
		} else if !after || id == line[0] {
			put(id, rank)
		}
	}
}

// keepFollowing: what continued the task before it in this list still does, whatever came between: it's told by name where its place
// no longer says so. Caller holds c.mu.
func (c *Chat) keepFollowing(old []Todo) {
	for j, t := range old {
		if !t.Follows || t.Ready || t.Running || t.After != "" {
			continue
		}
		i := c.todoAt(t.ID)
		switch {
		case j == 0 && i > 0: // it was the first: there's nothing it continues
			c.todos[i].Follows = false
		case j > 0 && (i == 0 || c.todos[i-1].ID != old[j-1].ID):
			c.todos[i].After = old[j-1].ID
		}
	}
}

// dragged is what was moved between two orders of the same tasks: one, or two that have changed places; nil if it's more than that.
func dragged(old, now []string) []string {
	if len(old) != len(now) {
		return nil
	}
	a, b := 0, len(old)-1
	for a < b && old[a] == now[a] {
		a++
	}
	for a < b && old[b] == now[b] {
		b--
	}
	switch {
	case a >= b:
		return nil
	case b == a+1 && old[a] == now[b] && old[b] == now[a]:
		return []string{old[a], old[b]}
	case old[a] == now[b] && slices.Equal(old[a+1:b+1], now[a:b]):
		return []string{old[a]}
	case old[b] == now[a] && slices.Equal(old[a:b], now[a+1:b+1]):
		return []string{old[b]}
	}
	return nil
}

// inLine is the tasks that have a place in the order: not those being done, nor those that need the user. Caller holds c.mu.
func (c *Chat) inLine() (ids []string) {
	for _, t := range c.todos {
		if !t.Running && t.Skipped == "" {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// placeIn reads "first", "last", "before hgm-…" or "after hgm-…".
func placeIn(s string) (how, key string, err error) {
	how, key, _ = strings.Cut(strings.TrimSpace(s), " ")
	if key = strings.ToLower(strings.TrimSpace(key)); (how == "first" || how == "last") && key == "" || (how == "before" || how == "after") && key != "" {
		return how, key, nil
	}
	return "", "", errors.New("where to? --first, --last, --before <task> or --after <task>")
}

// moveTask puts a task, with what continues it, to its place in the list: `hegemon task move`, from the project's chat or HQ (by).
// Caller holds c.mu.
func (c *Chat) moveTask(key, place, why, by string) (string, error) {
	out, err := c.ordering(func() (string, error) { return c.reorder(key, place, why, by) })
	if err != nil {
		return "", err
	}
	c.todosChanged()
	c.stepSoon()
	return out, nil
}

// ordering runs f, which only works out a new order of the tasks. Should it panic, the list is as it was before, whoever asked is told,
// and the server goes on. That's safe only for such an f: it saves and sends nothing, never lets go of c.mu, and the locks it takes
// besides are let go of by a defer. Elsewhere a panic ends the server on purpose (docs/restart.md). Caller holds c.mu.
func (c *Chat) ordering(f func() (string, error)) (out string, err error) {
	was := slices.Clone(c.todos)
	defer func() {
		if p := recover(); p != nil {
			c.todos = was
			log.Printf("chat %s: ordering its tasks panicked: %v, where follows\n%s", c.meta.ID[:8], p, debug.Stack())
			out, err = "", errors.New("an error in Hegemon itself, noted in its log: the order is as it was")
		}
	}()
	return f()
}

// reorder is moveTask's own part, for ordering. Caller holds c.mu.
func (c *Chat) reorder(key, place, why, by string) (string, error) {
	how, ref, err := placeIn(place)
	if err != nil {
		return "", err
	}
	why = clip(oneLine(why), 300)
	if why == "" {
		return "", errors.New("why? The user sees it on the task: a short sentence in their language")
	}
	t := c.findTask(key)
	switch {
	case t == nil:
		return "", fmt.Errorf("no task %q in this project (`hegemon task list`)", key)
	case t.Done > 0:
		return "", fmt.Errorf("%s is over: it has no place in the order", t.Key)
	case t.Running:
		return "", fmt.Errorf("%s is being done already", t.Key)
	case t.Failed:
		return "", fmt.Errorf("%s has failed: hegemon task start %s has it go on, and next", t.Key, t.Key)
	case t.Skipped != "":
		return "", fmt.Errorf("%s waits for the user: once they've answered, it goes on before those not begun", t.Key)
	case t.toMerge():
		return "", fmt.Errorf("%s is finished, and is merged by itself before others start", t.Key)
	}
	id := t.ID
	c.askedFirst("") // the order as it is now
	along := c.withFollowers(id)
	if ref != "" {
		o := c.findTask(ref)
		switch {
		case o == nil:
			return "", fmt.Errorf("no task %q in this project (`hegemon task list`)", ref)
		case o.ID == id:
			return "", errors.New("that's the same task")
		case o.Done > 0:
			return "", fmt.Errorf("%s is over: it has no place in the order. --first puts it next", o.Key)
		case o.Skipped != "":
			return "", fmt.Errorf("%s waits for the user and has no place in the order now: choose another, or --first", o.Key)
		case slices.Contains(along, o.ID):
			return "", fmt.Errorf("%s continues %s, so it comes after it in any case", o.Key, c.todos[c.todoAt(id)].Key)
		case o.Running: // it has begun: right after it is first
			how, ref = "first", ""
		default:
			ref = o.ID
		}
	}
	old := slices.Clone(c.todos)
	var block, rest []Todo
	for _, x := range c.todos {
		if slices.Contains(along, x.ID) {
			block = append(block, x)
		} else {
			rest = append(rest, x)
		}
	}
	at := len(rest)
	switch how {
	case "first":
		if at = slices.IndexFunc(rest, func(x Todo) bool { return !x.Running && x.Skipped == "" }); at < 0 {
			at = len(rest)
		}
	case "before", "after":
		if at = slices.IndexFunc(rest, func(x Todo) bool { return x.ID == ref }); how == "after" {
			at++
		}
	}
	next := slices.Insert(rest, at, block...)
	pos := func(id string) int { return slices.IndexFunc(next, func(x Todo) bool { return x.ID == id }) }
	if on := c.continues(id); on != nil && pos(on.ID) > pos(id) {
		return "", fmt.Errorf("%s goes on in the session of %s, so it can't come before it: move %s, and this one moves along", c.todos[c.todoAt(id)].Key, on.Key, on.Key)
	}
	c.todos = next
	c.keepFollowing(old)
	c.settle(along, Place{By: by}, how == "after")
	t = &c.todos[c.todoAt(id)]
	t.Place.To, t.Place.Why = how, why
	if ref != "" {
		t.Place.To += " " + c.todos[c.todoAt(ref)].Key
	}
	t.event(evMoved, why)
	e := &t.Events[len(t.Events)-1]
	e.Who, e.Place = by, t.Place.To
	c.askedFirst("") // sorts the list in place: another task may stand where t points now
	t = &c.todos[c.todoAt(id)]
	log.Printf("chat %s: task %s: moved from %s: %s", c.meta.ID[:8], t.Key, by, t.Place.To)
	return c.orderText(*t), nil
}

// continues is the open task this one goes on after, in its session, nil for none. Caller holds c.mu.
func (c *Chat) continues(id string) *Todo {
	i := c.todoAt(id)
	if t := c.todos[i]; !t.Follows || t.Ready {
		return nil
	} else if t.After != "" {
		if i = c.todoAt(t.After); i < 0 {
			return nil
		}
		return &c.todos[i]
	}
	if i == 0 {
		return nil
	}
	return &c.todos[i-1]
}

// withFollowers is the task and all that continue it, one after another. Caller holds c.mu.
func (c *Chat) withFollowers(id string) []string {
	out := []string{id}
	for more := true; more; {
		more = false
		for _, t := range c.todos {
			if on := c.continues(t.ID); on != nil && !t.Running && !slices.Contains(out, t.ID) && slices.Contains(out, on.ID) {
				out, more = append(out, t.ID), true
			}
		}
	}
	return out
}

// orderText tells the agent what has come of it: what may keep the task from starting in its turn, and the order now. Caller holds c.mu.
func (c *Chat) orderText(t Todo) string {
	s := t.Key + " is moved. What has begun goes on, and it starts in its turn."
	switch {
	case !t.Auto && !t.asked():
		s = t.Key + " is moved, but it doesn't start by itself: it waits for hegemon task start."
	case t.Parked && !t.asked():
		s = t.Key + " is moved. It waits for " + t.waitsFor() + ", and takes its turn once that's there."
	case t.Alone:
		s += " It goes alone: once its turn has come, nothing else that changes files starts until it's over."
	case t.aside():
		s += " It changes no files, so it doesn't wait for those that do."
	}
	if t.Place != nil && !strings.HasPrefix(t.Place.To, "first") && neededTasks()[t.ID] {
		s += " Another task waits for it."
	}
	var b strings.Builder
	n := 0
	for _, x := range c.todos {
		if x.Running || x.Skipped != "" {
			continue
		}
		if n++; n > 10 {
			continue
		}
		fmt.Fprintf(&b, "\n%d. %s %q", n, x.Key, clip(oneLine(x.name()), 80))
	}
	if n > 10 {
		fmt.Fprintf(&b, "\nand %d more", n-10)
	}
	return s + " The order now:" + b.String()
}

// movedBy is who put it where it is, for the list.
func (t Todo) movedBy() string {
	p := t.Place
	switch {
	case p == nil:
		return ""
	case p.By == "":
		return " (put here by the user)"
	case p.To == "":
		return ""
	}
	return map[string]string{byPlanning: " (moved from " + planningName + ": "}[p.By] + map[string]string{byChat: " (moved by you: "}[p.By] + p.To + ")"
}

// startsAnyway: it waits in line to start by itself. Started from the chat it would go ahead of the others, with nobody seeing whose
// doing that was, nor why. Caller holds c.mu.
func (c *Chat) startsAnyway(t *Todo) error {
	if c.auto().Paused || !t.Auto || t.Running || t.asked() || t.begun() || t.Skipped != "" || t.Parked || t.Waits != "" || t.Done > 0 || t.Follows && !t.Ready {
		return nil
	}
	return fmt.Errorf("%s starts by itself in its turn. To have it done sooner: hegemon task move %s --first, with why on standard input", t.Key, t.Key)
}

// canPlace: a new task may be put there. Caller holds c.mu.
func (c *Chat) canPlace(req localRequest, found bool) error {
	how, ref, err := placeIn(req.Place)
	switch {
	case err != nil:
		return err
	case found:
		return errors.New("the project's chat keeps the order of the tasks, and hears of this one: add it without a place")
	case strings.TrimSpace(req.Why) == "":
		return errors.New(`why there? --why "<a short sentence in the user's language>": they see it on the task`)
	case ref != "" && c.findTask(ref) == nil:
		return fmt.Errorf("no task %q in this project (`hegemon task list`)", ref)
	}
	if last := c.findTask(req.Key); last != nil && last.Done == 0 && how != "last" {
		return fmt.Errorf("it goes on in the session of %s, so it comes after that one: add it without a place, and move %s if they're urgent", last.Key, last.Key)
	}
	return nil
}
