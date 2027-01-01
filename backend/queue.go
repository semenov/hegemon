package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// Who holds a thing there's only one of (`lunokod use`, use.go), and who stands in line for it (hgm-7a3kn5; the user, Dec 26: twice in
// one night a command had done its work and didn't end, and three other tasks waited for it until they asked themselves; "so that it's
// noticed by itself, in every project and with every agent, and mended quickly, above all when there's a queue behind it").
//
// Nothing is ended here. A quiet command may be an honest one, and only somebody who looks can tell: what works in a container or a virtual
// machine isn't seen from outside. What's done is to have the one who can tell look soon: the task's session, or the project's chat, its manager (manage.go).
//
// It's all read from the list of processes, so it needs nothing of the scripts, nor of the `lunokod use` itself: one with a process under
// it holds what it names, one with none waits. Whose it is stands in its environment (LUNOKOD_CHAT).

var (
	runQuiet   = 15 * time.Minute // nothing new from a long command: somebody looks; after twice that, again
	queueQuiet = 5 * time.Minute  // that, when others wait for what it holds
	usesKept   = 20 * time.Second // the list of processes is as old as this at most
)

var useRe = regexp.MustCompile(`^\S*(?:lunokod|hegemon)[^/ ]* use (\S+) -- `)

// useOf is a `lunokod use` that runs.
type useOf struct {
	process
	names []string
	holds bool
}

func usersIn(table []process) (list []useOf) {
	parents := map[int]bool{}
	for _, p := range table {
		if !strings.HasPrefix(p.stat, "Z") {
			parents[p.parent] = true
		}
	}
	for _, p := range table {
		if m := useRe.FindStringSubmatch(p.cmd); m != nil {
			list = append(list, useOf{p, strings.Split(strings.ToLower(m[1]), ","), parents[p.pid]})
		}
	}
	return list
}

// line is what of the holder's others wait for, and how many do.
func (u useOf) line(all []useOf) (names []string, n int) {
	if !u.holds {
		return nil, 0
	}
	for _, o := range all {
		waits := false
		for _, name := range o.names {
			if !o.holds && slices.Contains(u.names, name) {
				waits = true
				if !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
		}
		n += btoi(waits)
	}
	return names, n
}

// lineWords: "It holds mac-bench, and 3 other commands wait for that".
func lineWords(names []string, n int) string {
	if n == 0 {
		return ""
	}
	others := "another command waits"
	if n > 1 {
		others = fmt.Sprintf("%d other commands wait", n)
	}
	return "It holds " + strings.Join(names, " and ") + " (lunokod use), and " + others + " for that"
}

var lastTable struct {
	sync.Mutex
	at    time.Time
	table []process
}

// processesNow is the list, perhaps some seconds old.
func processesNow() []process {
	lastTable.Lock()
	defer lastTable.Unlock()
	if time.Since(lastTable.at) > usesKept {
		lastTable.table, lastTable.at = processes(), time.Now()
	}
	return lastTable.table
}

// holdsUp says what others wait for that this long command holds, "" for nothing.
func (l Link) holdsUp() string {
	table := processesNow()
	all := usersIn(table)
	if len(all) < 2 {
		return ""
	}
	for _, p := range processesOf(l, table) {
		for _, u := range all {
			if u.pid == p.pid {
				if s := lineWords(u.line(all)); s != "" {
					return s
				}
			}
		}
	}
	return ""
}

// insideWords goes with every word of a quiet command.
const insideWords = "Its work may be over though it hasn't ended: a command that goes into a container, a virtual machine or another computer (docker exec, multipass exec, ssh) may not return as long as something started there still holds its output, and how much processor it uses here says nothing. So look there, whether anything of it still works"

// ---- the computer's sleep: nobody was quiet then ----

var woke struct {
	sync.Mutex
	last, at time.Time
}

// awakeSince is when the computer last woke up, as far as this server has seen: zero if it hasn't slept.
func awakeSince() time.Time {
	woke.Lock()
	defer woke.Unlock()
	return woke.at
}

// noteAwake is called every few seconds.
func noteAwake(now time.Time) {
	now = now.Round(0) // by the clock on the wall: the other stands still in sleep
	woke.Lock()
	defer woke.Unlock()
	if !woke.last.IsZero() && now.Sub(woke.last) > time.Minute {
		woke.at = now
	}
	woke.last = now
}

// ---- what a session holds with a command of its own, not handed over ----

// held is what the sessions hold that others wait for, by chat.
var held struct {
	sync.Mutex
	of    map[string]string
	asked map[int]heldAsked // by process
}

type heldAsked struct {
	at    time.Time
	times int
}

// holdsLine is "" if nobody waits for anything this chat's or task's session holds.
func holdsLine(chat string) string {
	held.Lock()
	defer held.Unlock()
	return held.of[chat]
}

// chatOfPid is whose session started it.
func chatOfPid(pid int) string {
	if m := chatOfProcess.FindStringSubmatch(processEnv(pid)); m != nil {
		return m[1]
	}
	return ""
}

func inRuns(table []process) map[int]bool {
	in := map[int]bool{}
	for _, l := range linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.Run.How == "" }) {
		for _, p := range processesOf(l, table) {
			in[p.pid] = true
		}
	}
	return in
}

// sessionUses is what this session holds or waits for by commands of its own.
func sessionUses(room string, table []process) (list []useOf) {
	in := inRuns(table)
	for _, u := range usersIn(table) {
		if !in[u.pid] && room != "" && chatOfPid(u.pid) == room {
			list = append(list, u)
		}
	}
	return list
}

func watchHeld() {
	for range time.Tick(30 * time.Second) {
		if somebodyWorks() {
			lookHeld(processesNow())
		}
	}
}

func somebodyWorks() bool {
	for _, c := range everyChat() {
		if !c.lockSoon() {
			continue
		}
		works := c.busy() || len(c.state.Background) > 0
		c.mu.Unlock()
		if works {
			return true
		}
	}
	held.Lock()
	defer held.Unlock()
	return len(held.of) > 0 // to see that it's over
}

// lookHeld finds the sessions others wait for, and has one that has gone quiet looked at. No lock held.
func lookHeld(table []process) {
	all, in := usersIn(table), map[int]bool(nil)
	now, there := map[string]string{}, map[int]bool{}
	type found struct {
		u    useOf
		chat *Chat
		line string
	}
	var list []found
	for _, u := range all {
		s := lineWords(u.line(all))
		if s == "" {
			continue
		}
		if in == nil {
			in = inRuns(table)
		}
		if in[u.pid] { // lookLong
			continue
		}
		c := getChat(chatOfPid(u.pid))
		if c == nil { // somebody's own terminal
			continue
		}
		there[u.pid] = true
		now[c.meta.ID] = s
		list = append(list, found{u, c, s})
	}
	held.Lock()
	held.of = now
	for pid := range held.asked {
		if !there[pid] {
			delete(held.asked, pid)
		}
	}
	held.Unlock()
	for _, f := range list {
		tellHeld(f.u, f.chat, f.line)
	}
}

// tellHeld: the project's chat hears of a session that others wait for and that says nothing: in the middle of a turn it can't be asked
// itself. One whose turn is over is asked by the queue of tasks (hanging).
func tellHeld(u useOf, r *Chat, line string) {
	r.mu.Lock()
	room, busy, last, task, of := r.isRoom(), r.busy(), r.lastUse, r.meta.Task, r.meta.Of
	for _, b := range r.state.Background {
		if t := b.heard(); t.After(last) {
			last = t
		}
	}
	r.mu.Unlock()
	if at := awakeSince(); at.After(last) {
		last = at
	}
	if room != busy { // the chat itself hears it once it's free
		return
	}
	held.Lock()
	asked := held.asked[u.pid]
	wait := queueQuiet
	if busy {
		wait *= 2 // it may be thinking
	}
	if asked.at.After(last) {
		last = asked.at
	}
	quiet := time.Since(last)
	if quiet < wait<<min(asked.times, 4) {
		held.Unlock()
		return
	}
	if held.asked == nil {
		held.asked = map[int]heldAsked{}
	}
	held.asked[u.pid] = heldAsked{time.Now(), asked.times + 1}
	held.Unlock()

	c := r
	if room {
		if c = getChat(of); c == nil {
			return
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	text := fmt.Sprintf("process %d, %s, running for %s. %s. Nothing has been heard of it for %s.", u.pid, clip(oneLine(u.cmd), 300), u.age, line, quiet.Round(time.Minute))
	if !room {
		c.addNews(TaskNews{At: time.Now().UnixMilli(), What: newsHolds, ID: fmt.Sprintf("held-%d", u.pid), Title: "lunokod use " + strings.Join(u.names, ","), Text: text})
		c.scheduleSave()
		return
	}
	if i := c.todoAt(task); i >= 0 {
		c.tell(newsHolds, c.todos[i], text)
	}
}

// describeUse is for `lunokod task runs`.
func describeUse(u useOf, all []useOf) string {
	s := "- in its session itself: " + clip(oneLine(u.cmd), 300) + "\n"
	if !u.holds {
		return s + "  waits for " + strings.Join(u.names, " and ") + "\n"
	}
	if w := lineWords(u.line(all)); w != "" {
		s += "  " + w + ".\n"
	}
	return s
}
