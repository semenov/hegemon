package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

// What runs in the background, while it runs (the user asked, Dec 23: show it better, and "a session's turn
// coming back doesn't mean it's finished"). A command's output goes to a file, which Claude Code names in the
// tool's result: its last line goes with the chat's state, the end of it when the app asks
// (backgroundOutput). An agent has its steps.
//
// The queue of tasks (auto.go) goes by the same: the next task doesn't start while something the project's
// chat left running is alive (worksOn), and in a task's own conversation what has gone quiet for long is
// asked about (hanging), or a server Claude forgot would hold the queue for good.

const (
	bgWatch = 2 * time.Second
	// Nothing heard for this long, the chat's background task holds no other work up: a dev server, a
	// watcher. One that goes on writing does so for bgMost at the longest.
	bgAlive = 10 * time.Minute
	bgMost  = 2 * time.Hour
	// Claude is asked about its own after this long without a word from it, then after twice that...
	bgHangs = 15 * time.Minute
)

// heard is when the task last showed life.
func (b BgTask) heard() time.Time { return time.UnixMilli(max(b.Start, b.Wrote)) }

func (b BgTask) name() string {
	if b.Description != "" {
		return clip(oneLine(b.Description), 80)
	}
	return map[bool]string{true: "an agent", false: "a command"}[b.Type == "agent"]
}

// worksOn names what of the chat's background tasks is still at work, "" for nothing. Caller holds c.mu.
func (c *Chat) worksOn() string {
	for _, b := range c.state.Background {
		if time.Since(b.heard()) < bgAlive && time.Since(time.UnixMilli(b.Start)) < bgMost {
			return b.name()
		}
	}
	return ""
}

// hanging: Claude's turn is over and what it left running says nothing any more, or has gone on by itself
// for very long. last is when Claude was last heard, checks how many times it has been asked.
func hanging(bg []BgTask, last time.Time, checks int, line bool) bool {
	wait := bgHangs
	if line { // others wait for what the session holds (queue.go)
		wait = queueQuiet
	}
	wait <<= min(checks, 5)
	if at := awakeSince(); at.After(last) {
		last = at
	}
	if time.Since(last) > 8*wait {
		return true
	}
	for _, b := range bg {
		if t := b.heard(); t.After(last) {
			last = t
		}
	}
	return time.Since(last) > wait
}

func hangNote(bg []BgTask, line string) string {
	var b strings.Builder
	for _, t := range bg {
		fmt.Fprintf(&b, "- %s (%s), running for %s", t.name(), t.Task, time.Since(time.UnixMilli(t.Start)).Round(time.Minute))
		if t.Wrote > 0 {
			fmt.Fprintf(&b, ", last heard of %s ago", time.Since(time.UnixMilli(t.Wrote)).Round(time.Minute))
		}
		b.WriteString("\n")
	}
	return "<hegemon-note>\nThis message is from the app. Your turn ended a while ago, the task isn't reported on, and this still runs in the background:\n" + b.String() +
		"The next task waits for it. " + lineThen(line) + "Look whether it's getting anywhere. " + insideWords + ". If it is, end your turn: you're woken when it ends. If it hangs, or is something that never ends by itself (a server, a watcher), stop it, and go on with the task or report on it.\n</hegemon-note>"
}

func lineThen(line string) string {
	if line == "" {
		return ""
	}
	return line + ". "
}

// learnOutput keeps where a background command's output goes. Under c.mu.
func (c *Chat) learnOutput(result json.RawMessage) {
	var r struct {
		Task string `json:"backgroundTaskId"`
		Path string `json:"backgroundOutputPath"`
	}
	if len(result) == 0 || result[0] != '{' || json.Unmarshal(result, &r) != nil || r.Task == "" || r.Path == "" {
		return
	}
	c.bgOut[r.Task] = r.Path
}

// setLive puts how a task is going into the chat's state; true if that's news. The list is copied: states
// sent before hold on to theirs. Under c.mu.
func (c *Chat) setLive(task, last string, wrote int64) bool {
	for i, b := range c.state.Background {
		if b.Task != task || b.Last == last && b.Wrote == wrote {
			continue
		}
		list := append([]BgTask(nil), c.state.Background...)
		list[i].Last, list[i].Wrote = last, wrote
		c.state.Background = list
		return true
	}
	return false
}

// agentStep: an agent's progress. Under c.mu.
func (c *Chat) agentStep(t taskLine) {
	last := fmt.Sprintf("%d steps", t.Usage.ToolUses)
	if t.Usage.ToolUses == 1 {
		last = "1 step"
	}
	if t.LastToolName != "" {
		last += " · " + t.LastToolName
	}
	if c.setLive(t.TaskID, last, time.Now().UnixMilli()) {
		c.emitState()
	}
}

// watchBackground reads the running commands' last lines. Sent only where someone looks: every couple of
// seconds for hours would push all else out of the chat's ring.
func watchBackground() {
	for range time.Tick(bgWatch) {
		for _, c := range append(allChats(), openRooms()...) {
			c.watchOnce()
		}
	}
}

func (c *Chat) watchOnce() {
	c.mu.Lock()
	defer c.mu.Unlock()
	news := false
	for _, b := range c.state.Background {
		path := c.bgOut[b.Task]
		st, err := os.Stat(path)
		if path == "" || err != nil || st.Size() == 0 || st.ModTime().UnixMilli() == b.Wrote {
			continue
		}
		out, _ := readTail(path, 4<<10)
		if c.setLive(b.Task, lastLine(out), st.ModTime().UnixMilli()) {
			news = true
		}
	}
	if news && len(c.subs) > 0 {
		c.emitState()
	}
}

var ansi = regexp.MustCompile("\x1b(\\[[0-9;?]*[ -/]*[@-~]|\\][^\x07\x1b]*(\x07|\x1b\\\\)|[@-Z\\\\-_])")

// plainOutput is a terminal's output as text: no colors, and of a line drawn over again (a progress bar)
// how it was last.
func plainOutput(s string) string {
	lines := strings.Split(ansi.ReplaceAllString(strings.ToValidUTF8(s, ""), ""), "\n")
	for i, l := range lines {
		l = strings.TrimRight(l, "\r")
		lines[i] = l[strings.LastIndexByte(l, '\r')+1:]
	}
	return strings.Join(lines, "\n")
}

func lastLine(s string) string {
	lines := strings.Split(plainOutput(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := oneLine(lines[i]); l != "" && l != "…" {
			return clip(l, 160)
		}
	}
	return ""
}

// backgroundOutput: GET /api/chats/:id/bgoutput?task=: the end of what a running command has written.
func backgroundOutput(id, task string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	if l, ok := longOf(id, task); ok {
		return 200, map[string]string{"output": longOutput(l)}
	}
	c.mu.Lock()
	path := c.bgOut[task]
	c.mu.Unlock()
	out, _ := readTail(path, maxResult)
	return 200, map[string]string{"output": strings.TrimRight(plainOutput(out), "\n ")}
}

// roomBackground is what a task's conversation has running, for the task's card. The caller may hold the
// project's chat's lock.
func roomBackground(room string) []BgTask {
	r := getChat(room)
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []BgTask
	for _, b := range r.state.Background {
		b.Last, b.Wrote = "", 0 // these change all the time; the conversation has them
		out = append(out, b)
	}
	return out
}

// backgroundChanged: something started or ended there. A task's card shows it. Under
// c.mu, a room's perhaps, so its project's chat is told apart.
func (c *Chat) backgroundChanged() {
	listChanged()
	if !c.isRoom() {
		return
	}
	if of := getChat(c.meta.Of); of != nil {
		go func() {
			of.mu.Lock()
			defer of.mu.Unlock()
			of.emitTodos()
		}()
	}
}
