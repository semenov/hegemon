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
}

type taskLine struct {
	TaskID       string `json:"task_id"`
	ToolUseID    string `json:"tool_use_id"`
	Description  string `json:"description"`
	TaskType     string `json:"task_type"`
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
		list := []BgTask{}
		for _, x := range t.Tasks {
			b := BgTask{Task: x.TaskID, Type: bgType(x.TaskType), Description: x.Description, Start: x.StartTime}
			if id, ok := c.bgItems[x.TaskID]; ok {
				b.Item = id
			}
			list = append(list, b)
		}
		c.state.Background = list
		c.emitState()
		listChanged()
	case "task_started":
		id, ok := c.tools[t.ToolUseID]
		if !ok {
			return
		}
		c.bgItems[t.TaskID] = id
		for i := range c.state.Background {
			if c.state.Background[i].Task == t.TaskID {
				c.state.Background[i].Item = id
			}
		}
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
		delete(c.bgItems, t.TaskID)
	}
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
	if len(c.state.Background) > 0 {
		c.state.Background = nil
		c.emitState()
		listChanged()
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
