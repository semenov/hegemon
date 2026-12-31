package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// What a task has made outside the project's folder and its temporary one (hgm-mjpkvc; the user, Dec 31: "add something like a resource…
// first of all so that it's clear what it has cleaned up after itself. Say it created a virtual machine: that it deleted it"): containers,
// images, volumes, networks, simulators, virtual machines, processes left running. What's made by `hegemon make -- <command>` (make.go)
// is noted by itself, the rest by `hegemon task made`. Once nothing needs it any more, as with the temporary folder (scratch.go), the
// server removes what's still there: only what's noted, and only if it's the very same thing that nobody has used since.
// How each is told from another: made_look.go. docs/instructions.md, Cleaning up.

// madePrompt goes with cleanTask.
const madePrompt = ` What you make outside the project's folder and that one (a container, its image or volume, ` + madeOnes + `, a server left running), make with hegemon make -- <the command>: it runs as usual, and what it makes is noted for this task. Made without it: hegemon task made <` + madeKinds + `> <ID>. Remove it yourself when it's done with; what's noted and forgotten the app removes a day after the task is over. What has to stay: hegemon task keep <ID> "<why>". What isn't on this computer, a server in a cloud say, the app only shows: hegemon task made elsewhere "<what, where>".`

const madeUsage = `usage: hegemon task made: what's noted; hegemon task made <` + madeKinds + `> <ID>: notes what this task has made
  hegemon task made elsewhere "<what and where>": in a cloud, on another computer; the app only shows it
  hegemon task keep <ID> "<why>": it stays; hegemon task gone "<what>": what was elsewhere is removed`

// madeAsk is what `hegemon make` and `hegemon task made` say.
type madeAsk struct {
	Things []MadeThing `json:"things,omitempty"`
	Fresh  bool        `json:"fresh,omitempty"` // hegemon make has seen that they weren't there before
	Pids   string      `json:"pids,omitempty"`
}

func (c *Chat) madeCommand(r *Chat, req localRequest) (string, error) {
	r.mu.Lock()
	id, copied := r.meta.Task, r.meta.Copy
	r.mu.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.anyTask(id)
	if t == nil {
		return "", errors.New("no task is done in this session")
	}
	id = t.ID
	switch req.To {
	case "keep", "gone":
		i := slices.IndexFunc(t.Made, func(m MadeThing) bool {
			return m.ID == req.Key || m.Name == req.Key || len(req.Key) >= 8 && strings.HasPrefix(m.ID, req.Key) || m.Kind == mkImage && m.ID == req.Key+":latest"
		})
		if i < 0 {
			return "", fmt.Errorf("%q isn't noted for this task. First: hegemon task made <kind> <ID>\n%s", req.Key, madeText(t.Made))
		}
		m := t.Made[i]
		if req.To == "gone" {
			if m.Kind != mkElsewhere {
				return "", errors.New("the app sees by itself whether that is gone")
			}
			m.State, m.Ended = madeGone, time.Now().UnixMilli()
		} else {
			m.State, m.Why, m.Ended = madeKept, clip(oneLine(req.Text), 500), time.Now().UnixMilli()
		}
		c.setMade(id, m)
		return "Noted: " + m.label() + map[bool]string{true: " stays.", false: " is gone."}[req.To == "keep"], nil
	}
	if req.Made == nil || len(req.Made.Things) == 0 {
		return madeText(t.Made), nil
	}
	if len(t.Made)+len(req.Made.Things) > 200 {
		return "", errors.New("that's too much to keep track of: remove it yourself")
	}
	began := c.roomBegan(t.Room)
	var said, refused []string
	for _, m := range req.Made.Things {
		if m.Kind == mkElsewhere {
			m = MadeThing{Kind: mkElsewhere, ID: clip(oneLine(m.ID), 300)}
			m.Name = m.ID
		} else {
			c.mu.Unlock()
			now, err := req.Made.check(m, r, began)
			c.mu.Lock()
			if err != nil {
				refused = append(refused, m.Kind+" "+m.ID+": "+err.Error())
				continue
			}
			m = now
		}
		if by := c.madeBy(m, id); by != "" {
			refused = append(refused, m.label()+": it's noted for "+by+" already")
			continue
		}
		m.At, m.Copy, m.State = time.Now().UnixMilli(), copied, ""
		c.setMade(id, m)
		said = append(said, m.label())
	}
	out := ""
	if len(said) > 0 {
		out = "Noted for this task: " + strings.Join(said, ", ") + ". The app removes what's left of it a day after the task is over; what has to stay: hegemon task keep <ID> \"<why>\"."
	}
	if len(refused) > 0 {
		return "", errors.New(strings.TrimSpace(out + "\nNot noted, so the app won't remove it: " + strings.Join(refused, "; ")))
	}
	return out, nil
}

// roomBegan is when the session's first task began, unix ms. Caller holds c.mu.
func (c *Chat) roomBegan(room string) int64 {
	began := time.Now().UnixMilli()
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for _, t := range list {
			if t.Room == room && room != "" && len(t.Runs) > 0 {
				began = min(began, t.Runs[0].Started)
			}
		}
	}
	return began
}

// check looks at what's to be noted. An agent's word alone isn't enough: a thing older than its work was made by somebody else, and a
// process has to have come from its session.
func (a madeAsk) check(m MadeThing, r *Chat, began int64) (MadeThing, error) {
	if m.Kind == mkProcess && a.Pids != ownPids() {
		return m, errors.New("your sandbox has process numbers of its own, and ends all with the command")
	}
	if m.Host != "" && !dockerHere(m.Host) {
		return m, errors.New("that Docker is on another computer: hegemon task made elsewhere \"<what and where>\"")
	}
	now, _, err := m.look()
	if err != nil {
		return m, err
	}
	if m.Kind == mkImage && now.ID == now.Mark && !a.Fresh { // by its content alone it may be anybody's
		return m, errors.New("name an image by its tag")
	}
	if m.Tool == "multipass" {
		if a.Fresh {
			now.Born = time.Now().UnixMilli()
		} else if now.Born, err = multipassBorn(m.ID); err != nil {
			return m, err
		}
	}
	if m.Kind != mkImage || !a.Fresh { // one from the cache is as old as it was first built
		if now.Born == 0 {
			return m, errors.New("it can't be told when it was made")
		}
		if now.Born < began-2000 {
			return m, errors.New("it was made at " + time.UnixMilli(now.Born).Format("Jan 2, 15:04") + ", before this task's work began, so it isn't its own")
		}
	}
	if m.Kind == mkProcess {
		pid, _ := strconv.Atoi(m.ID)
		if err := r.started(pid); err != nil {
			return m, err
		}
	}
	return now, nil
}

// started: the process comes from this session, and isn't its agent.
func (r *Chat) started(pid int) error {
	table := processes()
	i := slices.IndexFunc(table, func(p process) bool { return p.pid == pid })
	if i < 0 {
		return errGone
	}
	if table[i].parent == os.Getpid() || pid == os.Getpid() || slices.ContainsFunc(under(pid, 1, table), func(p process) bool { return p.pid == os.Getpid() }) {
		return errors.New("that's a part of the app")
	}
	for p := table[i]; p.pid > 1; { // what's of the system shows its environment to nobody, but it may stand under one that does
		if m := chatOfProcess.FindAllStringSubmatch(processEnv(p.pid), -1); len(m) > 0 {
			if m[len(m)-1][1] == r.meta.ID {
				return nil
			}
			break
		}
		up := slices.IndexFunc(table, func(q process) bool { return q.pid == p.parent })
		if up < 0 {
			break
		}
		p = table[up]
	}
	return errors.New("nothing shows that this session has started it")
}

// madeBy is the other task here that has it noted. Caller holds c.mu.
func (c *Chat) madeBy(m MadeThing, but string) string {
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for _, t := range list {
			if t.ID != but && slices.ContainsFunc(t.Made, func(o MadeThing) bool {
				return o.Kind == m.Kind && o.ID == m.ID && o.Mark == m.Mark && (o.Born == m.Born || m.Tool == "multipass") && (o.State == "" || o.State == madeKept) && m.Kind != mkElsewhere
			}) {
				return t.Key
			}
		}
	}
	return ""
}

// setMade puts it in the task's list, over the same one. The list is made anew: copies of the task are about. Caller holds c.mu.
func (c *Chat) setMade(id string, m MadeThing) {
	t := c.anyTask(id)
	if t == nil {
		return
	}
	made := slices.Clone(t.Made)
	if i := slices.IndexFunc(made, func(o MadeThing) bool { return o.Kind == m.Kind && o.ID == m.ID && o.Host == m.Host }); i >= 0 {
		made[i] = m
	} else {
		made = append(made, m)
	}
	t.Made = made
	c.todosChanged()
}

func madeText(made []MadeThing) string {
	if len(made) == 0 {
		return "Nothing is noted for this task."
	}
	var b strings.Builder
	for _, m := range made {
		how := "there, or not looked at since"
		switch m.State {
		case madeKept:
			how = "stays: " + m.Why
		case madeGone:
			how = "gone"
		case madeRemoved:
			how = "removed by the app"
		case madeUsed:
			how = "stays: somebody has used it since"
		case madeOther:
			how = "under this name there's something else now"
		}
		if m.State == "" && m.Trouble != "" {
			how = "couldn't be removed: " + m.Trouble
		}
		fmt.Fprintf(&b, "- %s: %s\n", m.label(), how)
	}
	return strings.TrimSpace(b.String())
}

// left is what's still to be removed.
func (t Todo) left() (out []MadeThing) {
	for _, m := range t.Made {
		if m.State == "" && m.Kind != mkElsewhere {
			out = append(out, m)
		}
	}
	return out
}

// madeLeft is for the answer to a report: what this task leaves to the app. Caller holds c.mu.
func (t Todo) madeLeft() string {
	left := t.left()
	if len(left) == 0 {
		return ""
	}
	var names []string
	for _, m := range left {
		names = append(names, m.label())
	}
	return " Noted for this task: " + clip(strings.Join(names, ", "), 600) + ". What of it is still there the app removes in a day; if something has to stay, say so now: hegemon task keep <ID> \"<why>\"."
}

// The order in which they go: what uses another comes first.
var madeOrder = []string{mkProcess, mkContainer, mkNetwork, mkVolume, mkImage, mkSimulator, mkVM}

var madeOnce sync.Mutex

// madeSoon is the tidying that a report begins in the background; only the tests wait for it.
var madeSoon sync.WaitGroup

// tidyMade looks at what finished tasks have made, and removes what nobody needs any more. No lock held.
func tidyMade(now time.Time) {
	madeOnce.Lock()
	defer madeOnce.Unlock()
	uses := map[string]scratchUse{}
	chats := allChats()
	for _, c := range chats {
		c.mu.Lock()
		c.scratchUses(uses)
		c.mu.Unlock()
	}
	for _, c := range chats {
		c.mu.Lock()
		var tasks []Todo
		for _, t := range c.doneTodos {
			if len(t.left()) > 0 {
				tasks = append(tasks, t)
			}
		}
		c.mu.Unlock()
		for _, t := range tasks {
			left := t.left()
			slices.SortStableFunc(left, func(a, b MadeThing) int {
				return slices.Index(madeOrder, a.Kind) - slices.Index(madeOrder, b.Kind)
			})
			for _, m := range left {
				c.tidyOne(t, m, uses[t.Room], now)
			}
		}
	}
}

func (c *Chat) tidyOne(t Todo, m MadeThing, use scratchUse, now time.Time) {
	found, used, err := m.look()
	if err != nil && !errors.Is(err, errGone) && m.Tool == "multipass" && c.madeDue(t, m, use, now) { // off, and it shows its key only while it's on
		madeRun(3*time.Minute, nil, "multipass", "start", m.ID)
		found, used, err = m.look()
	}
	was := m
	over := use.over
	switch {
	case errors.Is(err, errGone):
		m.State = madeGone
	case err != nil: // Docker is off, say: another time
		return
	case !m.same(found):
		m.State = madeOther
	case over > 0 && !used.last.IsZero() && used.last.UnixMilli() > over+madeSlack.Milliseconds():
		m.State = madeUsed
	default:
		if !c.madeDue(t, m, use, now) {
			return
		}
		if err := m.remove(); err != nil {
			m.Trouble = clip(oneLine(err.Error()), 300)
			break
		}
		if _, _, err := m.look(); !errors.Is(err, errGone) {
			m.Trouble = "it's still there"
			break
		}
		m.State, m.Trouble = madeRemoved, ""
		log.Printf("task %s: %s %s removed: its task is over", t.Key, m.Kind, m.ID)
	}
	if m == was {
		return
	}
	if m.State != "" {
		m.Ended, m.Trouble = time.Now().UnixMilli(), ""
	} else if m.Trouble != was.Trouble {
		log.Printf("task %s: %s %s stays: %s", t.Key, m.Kind, m.ID, m.Trouble)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if t := c.anyTask(t.ID); t != nil && slices.Contains(t.Made, was) { // else it was kept meanwhile, or noted anew
		c.setMade(t.ID, m)
	}
}

// madeSlack: what the session itself still did with it while it closed.
const madeSlack = 5 * time.Minute

// madeDue: nothing needs it any more, by the same rules as the session's temporary folder. And no task works in the copy it was made
// in: one after another there uses the same names, so what the next one has found running may be this.
func (c *Chat) madeDue(t Todo, m MadeThing, use scratchUse, now time.Time) bool {
	idle := scratchIdle
	if id := m.ID[:min(12, len(m.ID))]; strings.Contains(t.Result, id) || len(m.Name) > 3 && strings.Contains(t.Result, m.Name) {
		idle = scratchLong // the user may want to look
	}
	if use.needed || use.over == 0 || now.Sub(time.UnixMilli(use.over)) < idle {
		return false
	}
	for _, r := range openRooms() {
		r.mu.Lock()
		mine := r.meta.ID == t.Room
		at := r.busy() || r.proc != nil || len(r.state.Background) > 0
		beside := m.Copy > 0 && r.meta.Copy == m.Copy && r.meta.Of == c.meta.ID
		recent := now.Sub(r.lastUse) < scratchIdle
		r.mu.Unlock()
		if mine && (at || recent) || beside && at {
			return false
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	uses := map[string]scratchUse{} // as it is this moment: it may have been taken up again
	c.scratchUses(uses)
	i := slices.IndexFunc(c.doneTodos, func(o Todo) bool { return o.ID == t.ID })
	return !uses[t.Room].needed && i >= 0 && slices.Contains(c.doneTodos[i].Made, m)
}

// inTmp: the folder is one of a task's own, a copy of the project or its temporary one.
func inTmp(dir string) bool {
	if os.Getenv("HEGEMON_COPY") != "" {
		return true
	}
	tmp := os.Getenv("HEGEMON_TMP")
	return tmp != "" && dir != "" && within(realPath(filepath.Clean(dir)), realPath(tmp))
}
