package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// Tasks done by Codex (the user, Dec 24: the second step after its chats). A task says what does it
// (Todo.Model, "" is Claude); its conversation is a Codex chat then, and the queue, steps, reports and
// answers are the same. What differs, since nobody is there:
//   - What the sandbox doesn't allow is decided by Codex's own automatic reviewer, not by a card. A task
//     that changes nothing can't ask at all: its sandbox has the project closed.
//   - Codex isn't woken by a command that outlives its turn, so we tell it (cxWake).
//   - Limits are each engine's own, and one that's used up doesn't hold the other's tasks (limitOf).

// modelFor is the model that does the task. Caller holds c.mu.
func (c *Chat) modelFor(t Todo) string {
	switch {
	case t.Model != "":
		return t.Model
	case c.meta.Engine != "": // the chat's own model isn't Claude's
		return newChatModel("")
	}
	return c.meta.Model
}

// by names what does the task.
func (t Todo) by() string {
	if isCX(t.Model) {
		return "Codex"
	}
	return "Claude"
}

// codexModel is the one Codex suggests, "" without Codex.
func codexModel() string {
	if ms := codexModels(); len(ms) > 0 {
		return ms[0].Value
	}
	return ""
}

// limitOf: the engine's limit is used up, until when. Codex goes on over its limit on paid credits
// where there are any, so there too a used-up window is the end.
func limitOf(engine string) (time.Time, bool) {
	if engine != engineCodex {
		return limitHit()
	}
	var until time.Time
	if l := currentCodexLimits(); l != nil {
		for _, w := range l.Windows {
			if t := time.Unix(w.Resets, 0); w.Used >= 1 && t.After(time.Now()) && t.After(until) {
				until = t
			}
		}
	}
	return until, !until.IsZero()
}

// cxNoLogin: the last Codex turn failed for want of a login. Its tasks wait, except one the user starts.
var cxNoLogin atomic.Bool

const cxTaskSignedOut = "Codex is signed out: run `codex login` in a terminal on the Mac, then start the task again"

// canRun: the task's engine has a login and something left of its limit. Caller holds c.mu.
func (c *Chat) canRun(t Todo) bool {
	engine := engineOf(c.modelFor(t))
	_, hit := limitOf(engine)
	return !hit && !(engine == engineCodex && cxNoLogin.Load())
}

// givesWay: the task waits for its engine's limit, and one of the other engine could go in its place.
// Caller holds c.mu.
func (c *Chat) givesWay(j Job) bool {
	i := c.todoAt(j.Task)
	if i < 0 || j.Until <= time.Now().UnixMilli() {
		return false
	}
	mine := engineOf(c.modelFor(c.todos[i]))
	if _, hit := limitOf(mine); !hit {
		return false
	}
	next := c.pick(j.Aside, func(t Todo) bool { return c.canRun(t) && engineOf(c.modelFor(t)) != mine })
	return next >= 0
}

// ---- its thread ----

const cxTaskPrompt = `You work in Hegemon on the user's tasks while they are away; the rules come with each task, and the user reads what came of it on a phone.

Your commands run in a sandbox: they read everywhere, write in the project's folder, temporary folders and the build tools' caches, and the network is open: download packages and call services as the task needs, without asking. .git is closed for writing. For a command that needs more (git add, git commit, git push and all else that changes .git, installing outside the project, a build tool with a sandbox of its own), ask for approval at once instead of trying it without, for a whole step rather than each piece of it, and say in the justification what it's for and why the task needs it. An automatic reviewer decides, not the user. If it says no, do it in a safer way or leave it out; don't look for a way around the refusal. If the task can't go on without it, report the task as blocked and say what was refused. In a task that changes nothing in the project there's nothing to ask for: what the sandbox doesn't allow can't be done.

An open network is no permission by itself: nothing paid, irreversible or public that the task doesn't ask for, as its rules say.

The hegemon commands (hegemon task, hegemon secret) work inside the sandbox: run them as they are, without asking.

Don't end your turn while a command you need still runs: wait for it. If one goes on after your turn all the same, the app tells you when it ends.`

// cxCaches are where build tools keep what they've made: without them every build would need a review.
func cxCaches() []string {
	var out []string
	for _, p := range []string{"Library/Caches", ".cache", "go/pkg", ".npm", ".cargo/registry"} {
		if p = filepath.Join(homeDir, p); isDir(p) {
			out = append(out, realPath(p))
		}
	}
	return out
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

const cxReadProfile = "hegemon-read"

// cxTaskThread changes a thread's settings to those of a task's conversation. Caller holds c.mu.
func (c *Chat) cxTaskThread(p, cfg map[string]any) {
	if !c.meta.ReadOnly {
		p["approvalsReviewer"] = "auto_review"
		cfg["sandbox_workspace_write.network_access"] = true // as Claude's tasks have it (the user, Dec 24)
		cfg["sandbox_workspace_write.writable_roots"] = append([]string{secretsDir(), mailDir()}, cxCaches()...)
		return
	}
	files := map[string]string{":tmpdir": "write", "/tmp": "write", realPath(secretsDir()): "write", realPath(mailDir()): "write"}
	for _, d := range cxCaches() {
		files[d] = "write"
	}
	// Named, as the project may itself be in one of those: the narrower rule wins.
	files[realPath(c.projectDir())], files[realPath(copiesRoot())] = "read", "read"
	cfg["permissions"] = map[string]any{cxReadProfile: map[string]any{
		"extends": ":read-only", "filesystem": files, "network": map[string]any{"enabled": true}}}
	delete(cfg, "sandbox_workspace_write.writable_roots")
	delete(p, "sandbox")
	p["permissions"], p["approvalPolicy"] = cxReadProfile, "never"
}

// cxRules is a task's rules for Codex: they're written for Claude Code, which a background command wakes.
func cxRules(rules string) string {
	return strings.ReplaceAll(rules, "they wake you when they end.", "don't end your turn while one you need still runs.")
}

// cxWake tells Codex in a task's conversation that a command left running has ended: nothing else would,
// and the task would stand until it's asked how it goes. No lock held.
func (c *Chat) cxWake(name, status, out string) {
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	c.mu.Unlock()
	if of == nil {
		return
	}
	of.mu.Lock()
	j, on := of.auto().job(task)
	on = on && j.Report == "" && of.opening != task
	of.mu.Unlock()
	if !on || restarting.Load() {
		return
	}
	note := fmt.Sprintf("<hegemon-note>\nThis message is from the app. A command you left running has ended (%s): %s\nThe end of its output:\n%s\nGo on with the task; it still ends with `hegemon task done` or `hegemon task blocked`.\n</hegemon-note>",
		status, name, clip(lastLines(plainOutput(out), 40), 4000))
	if status, resp := c.send(messageIn{Text: "The background command has ended.", From: "Tasks", note: note, noLong: true}); status != 200 {
		log.Printf("chat %s: codex: couldn't tell of a command's end: %v", c.meta.ID[:8], resp)
	}
}

// cxReviewed shows what the automatic reviewer turned down. Caller holds c.mu.
func (c *Chat) cxReviewed(params json.RawMessage) {
	var r struct {
		Target *string `json:"targetItemId"`
		Review struct {
			Status    string  `json:"status"`
			Rationale *string `json:"rationale"`
		} `json:"review"`
		Action struct {
			Type    string   `json:"type"`
			Command string   `json:"command"`
			Host    string   `json:"host"`
			Files   []string `json:"files"`
			Server  string   `json:"server"`
			Tool    string   `json:"toolName"`
			Reason  *string  `json:"reason"`
		} `json:"action"`
	}
	json.Unmarshal(params, &r)
	if r.Review.Status == "approved" || r.Review.Status == "inProgress" {
		return
	}
	it := &Item{ID: c.newID("ask"), Kind: "ask", State: "denied", Answer: "The automatic review said no"}
	if r.Review.Status != "denied" {
		it.Answer = "The automatic review didn't answer"
	}
	if r.Target != nil {
		it.ToolID = *r.Target
	}
	if r.Review.Rationale != nil {
		it.Text = *r.Review.Rationale
	}
	switch a := r.Action; a.Type {
	case "command":
		it.Tool, it.Input = "Bash", mustJSON(map[string]any{"command": cxCommand(a.Command)})
	case "networkAccess":
		it.Tool, it.Input = "Network", mustJSON(map[string]any{"detail": a.Host})
	case "applyPatch":
		for i, f := range a.Files {
			a.Files[i] = tildePath(f)
		}
		it.Tool, it.Input = "ChangeFiles", mustJSON(map[string]any{"detail": strings.Join(a.Files, "\n")})
	case "mcpToolCall":
		it.Tool, it.Input = "Confirm", mustJSON(map[string]any{"server": a.Server, "detail": a.Tool})
	default:
		it.Tool, it.Input = "MoreAccess", mustJSON(map[string]any{"detail": ""})
	}
	c.put(it)
}

// ---- hegemon's commands from inside Codex's sandbox ----

// The sandbox lets nothing connect to our socket while the network is closed, so there the question goes
// as a file in a folder open to it, and the answer comes the same way.
func mailDir() string { return filepath.Join(stateDir, "mail") }

const mailWait = time.Minute

func askByMail(dir string, r localRequest) (a localReply, err error) {
	f, err := os.CreateTemp(dir, "ask-*.tmp")
	if err != nil {
		return a, err
	}
	name := strings.TrimSuffix(f.Name(), ".tmp")
	err = json.NewEncoder(f).Encode(r)
	f.Close()
	if err == nil {
		err = os.Rename(f.Name(), name+".ask")
	}
	if err != nil {
		os.Remove(f.Name())
		return a, err
	}
	for end := time.Now().Add(mailWait); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		data, err := os.ReadFile(name + ".answer")
		if err != nil {
			continue
		}
		os.Remove(name + ".answer")
		return a, json.Unmarshal(data, &a)
	}
	os.Remove(name + ".ask") // not taken: it must not be done later, when nobody waits for it
	return a, errors.New("no answer in a minute")
}

// serveMail answers them while Codex runs: nothing else asks this way.
func serveMail() {
	os.MkdirAll(mailDir(), 0o700)
	old, _ := filepath.Glob(filepath.Join(mailDir(), "ask-*"))
	for _, f := range old { // the last server's
		os.Remove(f)
	}
	for {
		time.Sleep(100 * time.Millisecond)
		if cxRunning() == nil {
			time.Sleep(time.Second)
			continue
		}
		list, _ := os.ReadDir(mailDir())
		for _, e := range list {
			if name, ok := strings.CutSuffix(e.Name(), ".ask"); ok {
				readMail(filepath.Join(mailDir(), name))
			}
		}
	}
}

func readMail(name string) {
	st, err := os.Lstat(name + ".ask")
	if err != nil {
		return
	}
	var r localRequest
	err = errors.New("not a plain file")
	if st.Mode().IsRegular() && st.Size() <= 1<<20 { // what's in the sandbox can put anything there, a link too
		var data []byte
		if data, err = os.ReadFile(name + ".ask"); err == nil {
			err = json.Unmarshal(data, &r)
		}
	}
	os.Remove(name + ".ask")
	if err != nil {
		log.Printf("mail: %v", err)
		return
	}
	go func() {
		if data, err := json.Marshal(answerLocal(r)); err == nil && os.WriteFile(name+".part", data, 0o600) == nil {
			os.Rename(name+".part", name+".answer")
		}
		time.AfterFunc(2*mailWait, func() { os.Remove(name + ".answer") }) // nobody waited for it
	}()
}

// askLocal asks the server, over the socket, or by mail where a sandbox is in between.
func askLocal(r localRequest) (a localReply, err error) {
	conn, err := net.Dial("unix", envOr("HEGEMON_SOCKET", socketPath()))
	if err != nil {
		if dir := os.Getenv("HEGEMON_MAIL"); dir != "" && errors.Is(err, os.ErrPermission) {
			if a, err := askByMail(dir, r); err == nil {
				return a, nil
			} else {
				return a, fmt.Errorf("the server doesn't answer: %v", err)
			}
		}
		return a, fmt.Errorf("the server doesn't answer: %v", err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Minute))
	if err := json.NewEncoder(conn).Encode(r); err != nil {
		return a, err
	}
	return a, json.NewDecoder(io.LimitReader(conn, 1<<20)).Decode(&a)
}
