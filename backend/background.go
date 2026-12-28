package main

// Background tasks: commands Claude runs with run_in_background, and agents it launches the same
// way. Claude Code reports them on stream-json as system events (seen on 2.1.341):
// background_tasks_changed (the whole list, on every change), task_started (with the tool_use
// id of the call that started it), task_progress (an agent's tokens and steps), task_updated
// (a status patch) and task_notification (the end: status, a summary, the output file, the
// duration; for an agent its report). The tool's own result only says it started, so the card
// gets the outcome from these: the output's tail, or the agent's report, and the real duration.
// While any runs Claude isn't stopped for being idle: that would end them.

import (
	"encoding/json"
	"io"
	"os"
	"strings"
)

// backgroundPrompt (the user asked, Dec 20): a long command in the foreground holds the turn, and
// a question about it waits until it's done. Appended to Claude's system prompt (claude.go).
const backgroundPrompt = `The user chats with you in an app, often from a phone, and wants to be able to talk to you while long work runs. Run any command you expect to take more than about two minutes (builds, test suites, downloads, installs, deploys, data processing, training) with run_in_background, and give it a timeout well above your estimate. If you can't tell how long it takes, assume it is long. Agents for long work go to the background too.
- Make its progress readable while it runs: let the full output through instead of piping it into tail, grep or head (filter when you read it), turn on the tool's progress or verbose output, turn off buffering (python -u, stdbuf -oL), and in scripts of your own print a line per step or item with a count, like "37/200".
- Once it has started, say in a sentence or two what is running and roughly how long it should take. Then go on with work that doesn't depend on it or touch the same files, or end your turn. Don't wait for it with sleep, polling loops or a blocking read: you are woken when it finishes, and go on from there.
- When the user asks how it is going, read its latest output and say how far it is, what it is doing now and about how long is left, judged from the output and the time passed. Leave it running unless they ask to stop it. If the output shows no progress, say so and check whether it is stuck.
- Read a command's output by the file name you were given, never as "the newest file" of that folder (ls -t | head -1): the newest is the output of the very command that reads it, which then copies itself until the disk is full.
- Don't report the work as done until it has finished and you have checked the result.`

// Background is a tool item's background task, from Claude Code's task events.
type Background struct {
	Task    string `json:"task"`
	Type    string `json:"type,omitempty"`    // bash | agent
	Status  string `json:"status"`            // running | completed | failed | killed | stopped
	Summary string `json:"summary,omitempty"` // Claude Code's one line at the end
	// an agent's progress
	Tokens   int    `json:"tokens,omitempty"`
	Steps    int    `json:"steps,omitempty"`
	LastTool string `json:"last_tool,omitempty"`
}

// BgTask is one of what runs in the background now, for the chat's state.
type BgTask struct {
	Task        string `json:"task"`
	Type        string `json:"type"` // bash | agent
	Description string `json:"description,omitempty"`
	Start       int64  `json:"start,omitempty"` // unix ms
	Item        string `json:"item,omitempty"`  // the tool item that started it
	// How it's going (background_live.go): a command's last line of output, an agent's last step; and when
	// it was last heard of (unix ms).
	Last  string `json:"last,omitempty"`
	Wrote int64  `json:"wrote,omitempty"`
}

type taskLine struct {
	TaskID       string `json:"task_id"`
	ToolUseID    string `json:"tool_use_id"`
	Description  string `json:"description"`
	TaskType     string `json:"task_type"`
	Backgrounded *bool  `json:"is_backgrounded"`
	Summary      string `json:"summary"`
	OutputFile   string `json:"output_file"`
	LastToolName string `json:"last_tool_name"`
	Status       string `json:"status"`
	DurationMS   int64  `json:"duration_ms"`
	Usage        *struct {
		TotalTokens int   `json:"total_tokens"`
		ToolUses    int   `json:"tool_uses"`
		DurationMS  int64 `json:"duration_ms"`
	} `json:"usage"`
	Patch *struct {
		Status string `json:"status"`
	} `json:"patch"`
	HandbackReport *struct {
		Text string `json:"text"`
	} `json:"handback_report"`
	Tasks []struct {
		TaskID      string `json:"task_id"`
		TaskType    string `json:"task_type"`
		Description string `json:"description"`
		StartTime   int64  `json:"start_time"`
	} `json:"tasks"`
}

func bgType(taskType string) string {
	switch taskType {
	case "local_bash":
		return "bash"
	case "local_agent", "remote_agent":
		return "agent"
	}
	return strings.TrimPrefix(taskType, "local_")
}

// onTask handles the task_* and background_tasks_changed system lines. Under c.mu.
func (c *Chat) onTask(subtype string, raw []byte) {
	var t taskLine
	if json.Unmarshal(raw, &t) != nil {
		return
	}
	switch subtype {
	case "background_tasks_changed":
		c.bgList = c.bgList[:0]
		for _, x := range t.Tasks {
			c.bgList = append(c.bgList, BgTask{Task: x.TaskID, Type: bgType(x.TaskType), Description: x.Description, Start: x.StartTime})
		}
		c.showBackground()
	case "task_started":
		// A step that runs in the foreground is a task too (a subagent's commands are): only
		// what was sent to the background is shown as such.
		if t.Backgrounded != nil && !*t.Backgrounded {
			c.bgForeground[t.TaskID] = true
			c.showBackground()
			return
		}
		id, ok := c.tools[t.ToolUseID]
		if !ok {
			return
		}
		c.bgItems[t.TaskID] = id
		c.showBackground()
		c.updateBg(t.TaskID, func(it *Item) {
			it.Bg = &Background{Task: t.TaskID, Type: bgType(t.TaskType), Status: "running"}
		})
	case "task_progress":
		c.updateBg(t.TaskID, func(it *Item) {
			if it.Bg == nil || t.Usage == nil {
				return
			}
			it.Bg.Tokens, it.Bg.Steps, it.Bg.LastTool = t.Usage.TotalTokens, t.Usage.ToolUses, t.LastToolName
		})
		if t.Usage != nil {
			c.agentStep(t)
		}
	case "task_updated":
		if t.Patch == nil || t.Patch.Status == "" || t.Patch.Status == "running" || t.Patch.Status == "pending" {
			return
		}
		c.updateBg(t.TaskID, func(it *Item) {
			if it.Bg != nil && it.Bg.Status == "running" {
				it.Bg.Status = t.Patch.Status
			}
		})
	case "task_notification":
		c.updateBg(t.TaskID, func(it *Item) {
			if it.Bg == nil {
				it.Bg = &Background{Task: t.TaskID}
			}
			if t.Status != "" {
				it.Bg.Status = t.Status
			}
			if !strings.Contains(t.Summary, "delivered to you as a message") {
				it.Bg.Summary = strings.TrimSpace(t.Summary)
			}
			switch {
			case t.DurationMS > 0:
				it.DurationMS = t.DurationMS
			case t.Usage != nil && t.Usage.DurationMS > 0:
				it.DurationMS = t.Usage.DurationMS
			}
			if t.Usage != nil {
				it.Bg.Tokens, it.Bg.Steps = t.Usage.TotalTokens, t.Usage.ToolUses
			}
			switch {
			case t.HandbackReport != nil && strings.TrimSpace(t.HandbackReport.Text) != "":
				it.Result = clip(t.HandbackReport.Text, maxResult)
			case it.Bg.Type == "bash" || it.Tool == "Bash":
				if out, ok := readTail(t.OutputFile, maxResult); ok {
					it.Result = out
				}
			}
		})
		if _, ok := c.bgItems[t.TaskID]; ok {
			c.noteEnd(t)
		}
		delete(c.bgItems, t.TaskID)
		delete(c.bgOut, t.TaskID)
		delete(c.bgForeground, t.TaskID)
	}
}

// noteEnd: a task that ends while Claude is idle makes it answer by itself; a line in the chat
// says why, before that answer. Mid-turn the card is enough.
func (c *Chat) noteEnd(t taskLine) {
	if c.state.Status != "idle" {
		return
	}
	if it := c.item(c.bgItems[t.TaskID]); it != nil && it.Parent != "" {
		return // a subagent's: the subagent hears of it, not Claude
	}
	desc, kind := t.Description, "Background command"
	for _, b := range c.state.Background {
		if b.Task == t.TaskID {
			if desc == "" {
				desc = b.Description
			}
			if b.Type == "agent" {
				kind = "Agent"
			}
		}
	}
	if it := c.item(c.bgItems[t.TaskID]); it != nil {
		if it.Bg != nil && it.Bg.Type == "agent" {
			kind = "Agent"
		}
		if desc == "" {
			var in struct {
				Description string `json:"description"`
			}
			json.Unmarshal(it.Input, &in)
			desc = in.Description
		}
	}
	how := "finished"
	switch t.Status {
	case "failed":
		how = "failed"
		if i := strings.Index(t.Summary, "exit code "); i >= 0 {
			how += " (" + strings.TrimSpace(t.Summary[i:]) + ")"
		}
	case "killed", "stopped":
		how = "was stopped"
	}
	text := kind + " " + how
	if desc != "" {
		text = kind + " “" + clip(oneLine(desc), 60) + "” " + how
	}
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: text})
}

// showBackground puts what Claude Code lists as running, less the foreground steps, into the
// chat's state, each with the card it started from.
func (c *Chat) showBackground() {
	list := []BgTask{}
	for _, b := range c.bgList {
		if c.bgForeground[b.Task] {
			continue
		}
		b.Item = c.bgItems[b.Task]
		for _, old := range c.state.Background {
			if old.Task == b.Task {
				b.Last, b.Wrote = old.Last, old.Wrote
			}
		}
		list = append(list, b)
	}
	if len(list) == len(c.state.Background) {
		same := true
		for i := range list {
			if list[i] != c.state.Background[i] {
				same = false
			}
		}
		if same {
			return
		}
	}
	c.state.Background = list
	c.emitState()
	c.backgroundChanged()
}

// updateBg changes the tool item that started a task, and sends it.
func (c *Chat) updateBg(task string, f func(*Item)) {
	id, ok := c.bgItems[task]
	if !ok {
		return
	}
	it := c.item(id)
	if it == nil {
		return
	}
	cp := *it
	if it.Bg != nil {
		b := *it.Bg
		cp.Bg = &b
	}
	f(&cp)
	c.put(&cp)
	if it.Bg != nil && it.Bg.Status == "running" && cp.Bg.Status != "running" {
		c.endSteps(cp.ToolID)
	}
	c.scheduleSave()
}

// endBackground: Claude is gone, and its background tasks with it. Under c.mu.
func (c *Chat) endBackground() {
	for task := range c.bgItems {
		c.updateBg(task, func(it *Item) {
			if it.Bg != nil && it.Bg.Status == "running" {
				it.Bg.Status = "stopped"
			}
		})
	}
	c.bgItems = map[string]string{}
	c.bgOut = map[string]string{}
	c.bgForeground = map[string]bool{}
	c.bgList = nil
	if len(c.state.Background) > 0 {
		c.state.Background = nil
		c.emitState()
		c.backgroundChanged()
	}
}

// readTail reads up to max bytes from the end of a file, from a line's start.
func readTail(path string, max int) (string, bool) {
	if path == "" {
		return "", false
	}
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", false
	}
	cut := st.Size() > int64(max)
	if cut {
		f.Seek(-int64(max), io.SeekEnd)
	}
	b, _ := io.ReadAll(f)
	s := string(b)
	if cut {
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		}
		s = "…\n" + s
	}
	return strings.TrimRight(s, "\n"), true
}

// busyInBackground: something still runs in the background, so Claude must stay up.
func (c *Chat) busyInBackground() bool { return len(c.state.Background) > 0 }

// stopTask asks Claude Code to stop one background task (the control request stop_task, as the
// SDK's): its task_notification follows with status "stopped", and Claude hears of it as of any
// task's end.
func stopTask(id string, body json.RawMessage) (int, any) {
	var req struct {
		Task string `json:"task"`
	}
	if json.Unmarshal(body, &req) != nil || req.Task == "" {
		return 400, errBody("task needed")
	}
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	if l, ok := longOf(id, req.Task); ok {
		stopLong(l, "user")
		return 200, map[string]any{"ok": true}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.meta.Engine == engineCodex {
		return c.cxStopTask(req.Task)
	}
	if c.meta.Engine == engineOpenCode {
		return c.ocStopTask(req.Task)
	}
	if c.proc == nil {
		return 409, errBody("Claude isn't running, and its tasks went with it")
	}
	c.proc.write(map[string]any{"type": "control_request", "request_id": "stop-" + req.Task,
		"request": map[string]any{"subtype": "stop_task", "task_id": req.Task}})
	return 200, map[string]any{"ok": true}
}
