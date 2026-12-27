package main

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Tasks done by OpenCode, and tasks from its chats (the user, Dec 24: "the same as for Codex"). A task's conversation is an OpenCode chat then; the queue, steps, reports
// and answers are the same. What's OpenCode's own here:
//   - What a session is told goes into its instructions, kept beside the conversation and never
//     compacted. They can be replaced at any time, so no notes about changes are needed (ocInstructions).
//   - A task that changes nothing has an OpenCode server of its own, which can't write to the project
//     (lanes.go, guarded): one server's sessions can't be told apart by the sandbox.
//   - OpenCode wakes the model itself when a background command or a subagent ends.
//   - On OpenRouter's models, which take real money, only where the user picked one, in the chat or for the task
//     (openrouter_tasks.go). Asked for "OpenCode" elsewhere, it's the Go subscription (goTaskModel).

// ocOwn is what a chat on OpenCode has going. Under c.mu.
type ocOwn struct {
	srv      *ocServer // where its session is open
	told     string    // the instructions it has
	model    string    // the model it's set to, as ours are named
	readOnly bool      // how it was opened: the next task may need to write, or another copy (openPlace)
	copy     int
	reminded bool              // it has the task's rules in its instructions (ocRemind)
	asks     map[string]string // the session that asked, by request: a subagent has its own
	cmds     map[string]string // a subagent's commands, by call
	shells   map[string]ocShell
	agents   map[string]string // a subagent's card, by its session
}

// ocShell is a command that runs, or has just ended.
type ocShell struct {
	call, file string
	exit       *int
}

const engineOpenCode = "opencode"

// letGo ends what the chat has open in Codex, OpenCode or Antigravity; the session is opened again with the next message.
// Caller holds c.mu.
func (c *Chat) letGo() {
	c.cxClose()
	c.ocClose()
	c.agClose()
}

// goTaskModel is the subscription's model for tasks when none is named: the one they were tried on.
// "" without the subscription.
func goTaskModel() string {
	ms := goModels()
	for _, m := range ms {
		if m.Value == goPrefix+"deepseek-v4.1-flash" {
			return m.Value
		}
	}
	if len(ms) > 0 {
		return ms[0].Value
	}
	return ""
}

// ---- its session ----

const ocPrompt = `You work in Hegemon: the user reads the chat in an app, often on a phone and away from the ` + computer + `.

- Each shell command, and work outside the project's folder, is looked at by an automatic reviewer before it runs. What it doesn't let through the user sees in the app as a card with Allow and Don't allow, and the command waits for that. So never ask in words for permission to run something: run it.
- A command you expect to take more than two minutes (a build, tests, a download) goes to the background ("background": true). Then do what doesn't depend on it, or end your turn: you're woken when it ends. Don't wait for it with sleep or by looking again and again.
- No Co-Authored-By or "Generated with" line for commits is given to you: add none, even where the project's notes speak of one.`

const ocTaskPrompt = `You work in Hegemon on the user's tasks while they are away; the rules come with each task, and the user reads what came of it in an app, often on a phone. Follow those rules to the letter: the app hears of the task only through the hegemon commands. A task that isn't reported with ` + "`hegemon task done`" + ` or ` + "`hegemon task blocked`" + ` counts as not done, whatever you write in your messages.

- Each shell command, and work outside the project's folder, is looked at by an automatic reviewer before it runs. If it says no, the command fails with its reason: do it in a safer way or leave it out, and don't look for a way around the refusal. If the task can't go on without it, report the task as blocked and say what was refused.
- A command you expect to take more than two minutes goes to the background ("background": true). Then do what doesn't depend on it, or end your turn: you're woken when it ends. Don't wait for it with sleep or by looking again and again.
- Give a report through a quoted heredoc, as the rules show it, not through a file or echo.
- No Co-Authored-By or "Generated with" line for commits is given to you: add none, even where the project's notes speak of one.`

// ocInstructions is what the chat's session is told beside OpenCode's own prompt and the CLAUDE.md files,
// which it reads itself. Caller holds c.mu.
func (c *Chat) ocInstructions() string {
	parts := []string{ocPrompt, secretsPrompt, c.foldersWords()}
	if c.isRoom() {
		parts[0] = ocTaskPrompt
	} else {
		parts = append(parts, c.chatRules())
	}
	if !c.isRoom() { // a task's messages have none, its rules say
		parts = append(parts, repliesPrompt, c.askingRules())
	}
	parts = append(parts, "Always respond in "+answersIn+".")
	return paragraphs(parts...)
}

// ocPermissions are the session's rules on top of OpenCode's; the last that fits counts.
func (c *Chat) ocPermissions() []map[string]string {
	rules := slices.Clone(ocRules)
	open := []string{"/tmp", realPath("/tmp"), strings.TrimSuffix(os.TempDir(), "/"), realPath(os.TempDir())}
	if c.isRoom() {
		open = append(open, filesDir(c.meta.Of)) // what's attached to the task
		rules = append(rules, map[string]string{"action": "question", "resource": "*", "effect": "deny"})
	}
	for _, d := range append(open, filesDir(c.meta.ID)) {
		rules = append(rules, map[string]string{"action": "external_directory", "resource": d + "/*", "effect": "allow"})
	}
	return rules
}

// ocGuarded starts a server that can't write to the project's folder, for one task that changes nothing.
func ocGuarded(dir string) (*ocServer, error) {
	s, err := ocStart(dir)
	if err == nil {
		log.Printf("opencode: a server of its own for a task that changes nothing (pid %d)", s.cmd.Process.Pid)
	}
	return s, err
}

// ocOpen has the chat's session open in a running server, in the folder the chat has now, with the model,
// rules and instructions of now: a new session, or its own again. Caller holds c.mu.
func (c *Chat) ocOpen() (*ocServer, error) {
	dir := c.projectDir()
	if err := folderReady(dir); err != nil {
		return nil, err
	}
	s, fresh := c.oc.srv, false
	if s == nil {
		var err error
		readOnly := c.isRoom() && c.meta.ReadOnly
		if readOnly {
			s, err = ocGuarded(dir)
		} else {
			s, err = ocUp()
		}
		if err != nil {
			return nil, err
		}
		fresh = true
		c.oc = ocOwn{srv: s, readOnly: c.meta.ReadOnly, copy: c.meta.Copy, asks: map[string]string{}, cmds: map[string]string{}, shells: map[string]ocShell{}}
	}
	fail := func(err error) (*ocServer, error) {
		if fresh {
			c.ocClose()
		}
		return nil, err
	}
	if fresh && c.meta.Session != "" {
		var ses struct {
			Location struct {
				Directory string `json:"directory"`
			} `json:"location"`
		}
		var gone ocStatus
		err := s.call("GET", "/api/session/"+c.meta.Session, nil, &ses)
		if errors.As(err, &gone) && gone.code == 404 { // OpenCode has lost it: a new one, which gets the conversation as after a switch
			log.Printf("chat %s: %v", c.meta.ID[:8], err)
			c.sessionLost("OpenCode")
		} else if err != nil {
			return fail(fmt.Errorf("Couldn't go on with the OpenCode session: %v", err))
		} else {
			if realPath(ses.Location.Directory) != realPath(dir) {
				if err := s.call("POST", "/api/session/"+c.meta.Session+"/move", map[string]any{"directory": dir}, nil); err != nil {
					return fail(fmt.Errorf("Couldn't go on with the OpenCode session: %v", err))
				}
			}
			if err := s.call("PATCH", "/api/session/"+c.meta.Session, map[string]any{"permissions": c.ocPermissions()}, nil); err != nil {
				return fail(fmt.Errorf("Couldn't go on with the OpenCode session: %v", err))
			}
		}
	}
	if c.meta.Session == "" {
		var ses struct {
			ID string `json:"id"`
		}
		title := c.meta.Title
		if title == "" { // else OpenCode has a model make one up
			title = c.name()
		}
		err := s.call("POST", "/api/session", map[string]any{
			"location": map[string]string{"directory": dir}, "model": ocModelRef(c.meta.Model, c.meta.Effort),
			"permissions": c.ocPermissions(), "title": title}, &ses)
		if err != nil || ses.ID == "" {
			return fail(fmt.Errorf("Couldn't start the OpenCode session: %v", err))
		}
		c.meta.Session, c.meta.Started = ses.ID, true
		c.meta.TasksTold, c.oc.told, c.oc.model = "", "", c.meta.Model+"#"+c.meta.Effort
		fresh = true
		c.scheduleSave()
	}
	s.mu.Lock()
	s.chats[c.meta.Session] = c
	s.mu.Unlock()
	at := "/api/session/" + c.meta.Session
	if fresh { // the server keeps it only while it lives
		if err := s.call("PUT", at+"/environment", map[string]any{"variables": c.ocEnv()}, nil); err != nil {
			return fail(fmt.Errorf("Couldn't start the OpenCode session: %v", err))
		}
	}
	if now := c.meta.Model + "#" + c.meta.Effort; c.oc.model != now {
		if err := s.call("POST", at+"/model", map[string]any{"model": ocModelRef(c.meta.Model, c.meta.Effort)}, nil); err != nil {
			return fail(err)
		}
		c.oc.model = now
	}
	c.meta.ModelID = ocModelID(c.meta.Model)
	if text := c.ocInstructions(); text != c.oc.told {
		if err := s.call("PUT", ocEntry(c.meta.Session, "hegemon"), map[string]any{"value": text}, nil); err != nil {
			return fail(fmt.Errorf("Couldn't start the OpenCode session: %v", err))
		}
		c.oc.told = text
		c.meta.PromptRev, c.meta.Told = promptRev, cxTold
	}
	return s, nil
}

func ocEntry(session, key string) string {
	return "/api/experimental/session/" + session + "/instructions/entries/" + key
}

// ocEnv is the environment of the session's commands: without the keys OpenCode itself was started with.
func (c *Chat) ocEnv() map[string]string {
	env := map[string]string{}
	for _, kv := range append(cleanEnv(), c.localEnv()...) {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	return env
}

// ocClose lets go of the chat's session: it stops, with what it runs in the background. It's opened again with
// the next message, in the folder the chat has then. Caller holds c.mu.
func (c *Chat) ocClose() {
	s := c.oc.srv
	if s == nil {
		return
	}
	session, own, jobs := c.meta.Session, c.oc.readOnly && c.isRoom(), c.ocJobs()
	c.oc = ocOwn{}
	c.endBackground()
	s.forget(c)
	go func() {
		if own {
			s.stop()
			return
		}
		ocCancel(s, jobs)
		if session != "" {
			s.call("POST", "/api/session/"+session+"/interrupt", nil, nil)
		}
	}()
}

func (c *Chat) ocJobs() []string {
	var ids []string
	for _, b := range c.bgList {
		ids = append(ids, b.Task)
	}
	return ids
}

func ocCancel(s *ocServer, jobs []string) {
	for _, id := range jobs {
		if err := s.call("POST", "/api/experimental/job/"+id+"/cancel", nil, nil); err != nil {
			log.Printf("opencode: ending %s: %v", id, err)
		}
	}
}

// ocStopTask ends a command or a subagent in the background; its end comes as an event. Caller holds c.mu.
func (c *Chat) ocStopTask(id string) (int, any) {
	if c.oc.srv == nil {
		return 409, errBody("OpenCode isn't running, and its commands went with it")
	}
	if err := c.oc.srv.call("POST", "/api/experimental/job/"+id+"/cancel", nil, nil); err != nil {
		return 502, errBody("couldn't reach OpenCode: " + err.Error())
	}
	return 200, map[string]any{"ok": true}
}

// ocPictures are the message's pictures for OpenCode, which reads them itself.
func ocPictures(chat, item string, images []imageIn) []map[string]any {
	var out []map[string]any
	for n := range images {
		p := imagePath(chat, item, n)
		out = append(out, map[string]any{"uri": (&url.URL{Scheme: "file", Path: p}).String(), "name": filepath.Base(p)})
	}
	return out
}

// ocRemind: OpenCode has compacted a task's conversation, and the summary may have lost the task and its
// rules. They go into its instructions, which it reads before the next step. No lock held.
func (c *Chat) ocRemind() {
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	c.mu.Unlock()
	text := of.taskReminder(task)
	if text == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.oc.srv == nil || c.meta.Session == "" || c.meta.Task != task {
		return
	}
	if err := c.oc.srv.call("PUT", ocEntry(c.meta.Session, "task"), map[string]any{"value": text}, nil); err != nil {
		log.Printf("chat %s: opencode: the task's rules after a compact: %v", c.meta.ID[:8], err)
		return
	}
	c.oc.reminded = true
}

// taskReminder is the task being done, whole, with its rules, for a session that may have lost them; "" when it
// isn't being done now. No lock held; c is the project's chat, or nil.
func (c *Chat) taskReminder(task string) string {
	if c == nil {
		return ""
	}
	c.mu.Lock()
	i := c.todoAt(task)
	if i < 0 || !c.todos[i].Running {
		c.mu.Unlock()
		return ""
	}
	t, more, own := c.todos[i], c.togetherNote(task, 1<<16), c.ownRules()
	var w *workplace
	if p, ok := c.workplaceOf(task); ok {
		w = &p
	}
	c.mu.Unlock()
	text := "The conversation was compacted. The task you're on, " + t.Key + ", as the user gave it:\n\n" + t.Text
	if w != nil && w.Dir != "" {
		text += "\n\n" + w.note()
	}
	return text + after(matterNote(t)) + "\n\nIts rules, whole:\n\n" + rulesFor(t, w, own) + after(more)
}

// ocForget takes them out again: the next message brings its own. Caller holds c.mu.
func (c *Chat) ocForget() {
	if !c.oc.reminded || c.oc.srv == nil {
		return
	}
	c.oc.reminded = false
	if err := c.oc.srv.call("DELETE", ocEntry(c.meta.Session, "task"), nil, nil); err != nil {
		log.Printf("chat %s: opencode: %v", c.meta.ID[:8], err)
	}
}

// ---- in the background ----

type ocJob struct {
	Kind        string `json:"kind"`
	ID          string `json:"id"`
	Session     string `json:"sessionID"`
	Status      string `json:"status"`
	Command     string `json:"command"`
	Description string `json:"description"`
	Time        struct {
		Started int64 `json:"started"`
	} `json:"time"`
}

// ocShellStarted keeps which card a command belongs to, and where its output goes. Caller holds c.mu.
func (c *Chat) ocShellStarted(id string, sh ocShell) { c.oc.shells[id] = sh }

func (c *Chat) ocShellEnded(id string, exit *int) {
	if sh, ok := c.oc.shells[id]; ok {
		sh.exit = exit
		c.oc.shells[id] = sh
	}
}

// ocJobUpdated: a command or a subagent goes on in the background, or has ended. Caller holds c.mu.
func (c *Chat) ocJobUpdated(j ocJob) {
	at := slices.IndexFunc(c.bgList, func(b BgTask) bool { return b.Task == j.ID })
	if j.Status == "running" {
		if at >= 0 || j.Kind != "shell" && j.Kind != "subagent" {
			return
		}
		b := BgTask{Task: j.ID, Type: "bash", Start: j.Time.Started}
		item := ""
		if j.Kind == "shell" {
			sh := c.oc.shells[j.ID]
			item, c.bgOut[j.ID] = c.tools[sh.call], sh.file
			if b.Description = commandTitle(j.Command).en; b.Description == "" {
				b.Description = clip(oneLine(j.Command), 80)
			}
		} else {
			b.Type, b.Description = "agent", clip(oneLine(j.Description), 80)
			item = c.oc.agents[j.ID]
			for _, it := range slices.Backward(c.items) {
				if item != "" {
					break
				}
				if it.Kind == "tool" && it.Tool == "Task" && it.State == "running" && it.Bg == nil && strings.Contains(string(it.Input), string(mustJSON(j.Description))) {
					item = it.ID
					break
				}
			}
		}
		c.bgItems[j.ID] = item
		c.updateBg(j.ID, func(it *Item) { it.Bg = &Background{Task: j.ID, Type: b.Type, Status: "running"} })
		c.bgList = append(c.bgList, b)
		c.showBackground()
		return
	}
	sh := c.oc.shells[j.ID]
	delete(c.oc.shells, j.ID)
	if at < 0 { // it was done within its turn
		return
	}
	end := taskLine{TaskID: j.ID, Status: "completed"}
	switch {
	case j.Status == "cancelled":
		end.Status = "stopped"
	case j.Status == "error", sh.exit != nil && *sh.exit != 0:
		end.Status = "failed"
		if sh.exit != nil {
			end.Summary = fmt.Sprintf("exit code %d", *sh.exit)
		}
	}
	out := ""
	if sh.file != "" {
		out, _ = readTail(sh.file, maxResult)
	}
	c.updateBg(j.ID, func(it *Item) {
		if it.Bg == nil {
			return
		}
		it.Bg.Status = end.Status
		it.DurationMS = time.Since(it.TS).Milliseconds()
		if out != "" {
			it.Result = out
		}
		if end.Status == "failed" {
			it.State = "error"
		}
	})
	c.lastUse = time.Now()
	c.bgEnded(end)
}

var ocAgentSaid = regexp.MustCompile(`(?s)^<background-result kind="subagent" sessionID="([^"]+)"[^>]*>\n(.*)\n</background-result>\s*$`)

// ocHeard: OpenCode passes on what a subagent came back with; its card shows it. Caller holds c.mu.
func (c *Chat) ocHeard(text string) {
	if m := ocAgentSaid.FindStringSubmatch(text); m != nil {
		c.updateBg(m[1], func(it *Item) { it.Result = clip(m[2], maxResult) })
	}
}

// ---- what the session may do ----

const gateCant = "The automatic check didn't answer. Try the command again in a moment"

// ocRequest is what the user asked for, for the gate: in a task's conversation the tasks it does. No lock held.
func (c *Chat) ocRequest() (request, rules string, task bool) {
	c.mu.Lock()
	of, id, last, dir := getChat(c.meta.Of), c.meta.Task, c.lastRequest(), c.projectDir()
	c.mu.Unlock()
	if of == nil {
		return last, "", false
	}
	var b strings.Builder
	of.mu.Lock()
	for _, id := range of.together(id) {
		if i := of.todoAt(id); i >= 0 {
			fmt.Fprintf(&b, "%s\n\n", clip(of.todos[i].Text, 2500))
		}
	}
	of.mu.Unlock()
	c.mu.Lock()
	for _, it := range c.whole() { // the user's own words in it: their answers
		if it.Kind == "user" && it.From == "" && !strings.Contains(b.String(), strings.TrimSpace(it.Text)) {
			fmt.Fprintf(&b, "The user added later: %s\n\n", clip(it.Text, 800))
		}
	}
	c.mu.Unlock()
	for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
		if data, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
			rules = clip(string(data), 8000)
			break
		}
	}
	return b.String(), rules, true
}

// ocRefused: nobody is there in a task's conversation, so what the gate doesn't let through is refused, and
// the card says why. Caller holds c.mu.
func (c *Chat) ocRefused(session, req, call, tool string, input any, why string) {
	c.put(&Item{ID: "ask-" + req, Kind: "ask", Tool: tool, ToolID: call, Input: mustJSON(input), RequestID: req,
		Text: why, State: "denied", Answer: "Nobody is here to answer"})
	msg := "Refused by the automatic check: " + strings.TrimSuffix(why, ".") + ". " + autoDenied
	if strings.HasPrefix(why, gateCant) {
		msg = gateCant + "."
	}
	if err := c.ocReplyTo(session, req, false, msg); err != nil {
		log.Printf("chat %s: permission reply: %v", c.meta.ID[:8], err)
	}
}

// A word of a command that the shell takes as it is.
const plainWord = `(?:[\w./:=@,+-]+|'[^']*'|"[^"$` + "`" + `\\]*")`

// One command of ours, or a few in a row ("hegemon task step … && hegemon task ask …").
const ownOne = `hegemon (?:task(?: ` + plainWord + `)+|models(?: [\w-]+)?)`

const ownTask = ownOne + `(?:(?: &&|;) ` + ownOne + `)*`

var (
	taskLineRe = regexp.MustCompile(`^` + ownTask + `$`)
	taskHereRe = regexp.MustCompile(`^(` + ownTask + `) <<-? ?'(\w+)'$`)
)

// startsOther: `hegemon task run` in it starts a command, and that's what is to be reviewed.
func startsOther(cmd string) bool {
	return slices.ContainsFunc(shellCommands(cmd), func(c shellCommand) bool {
		return len(c.words) > 2 && c.words[0] == "hegemon" && c.words[1] == "task" && c.words[2] == "run"
	})
}

// ownCommand: the command is one of ours about tasks and nothing else, so there's nothing to review. A
// report judged by its words could be stopped, and the task would never end.
func ownCommand(cmd string) bool {
	if startsOther(cmd) {
		return false
	}
	head, body, here := strings.Cut(strings.TrimSpace(cmd), "\n")
	if !here {
		return taskLineRe.MatchString(head)
	}
	m := taskHereRe.FindStringSubmatch(strings.TrimSpace(head))
	if m == nil {
		return false
	}
	lines := strings.Split(body, "\n")
	return slices.Index(lines, m[2]) == len(lines)-1
}
