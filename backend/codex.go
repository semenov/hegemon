package main

// Chats on OpenAI's Codex (the user asked, Dec 24), on their ChatGPT subscription: the third engine,
// beside Claude Code and opencode. `codex app-server` is Codex's mode for other apps: JSON-RPC, a line
// each, on stdin and stdout. One for all Codex chats, started on first use, a thread per chat
// (meta.Session). What the threads do becomes our items in Claude's shapes (codex_items.go).
//
// Each thread works in Codex's own sandbox: it reads anywhere, writes in the project's folder, and the
// network is open; for anything more it asks, and Codex's own automatic reviewer decides. What that turns
// down is the user's to decide, a card on the phone (codex_review.go).

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	engineCodex = "codex"
	cxPrefix    = "cx:" // a model value for a Codex chat: cx:<Codex's model id>
	cxIdle      = time.Hour
)

func isCX(model string) bool { return strings.HasPrefix(model, cxPrefix) }

// engineOf is the engine a model value belongs to; "" is Claude Code.
func engineOf(model string) string {
	switch {
	case isOC(model):
		return engineOpenCode
	case isCX(model):
		return engineCodex
	case isAG(model):
		return engineAntigravity
	}
	return ""
}

func codexBin() string {
	return programAt("codex", filepath.Join(homeDir, ".local", "bin", "codex"), packagesBin+"/codex")
}

type cxServer struct {
	leash *tether
	cmd   *exec.Cmd
	stdin io.WriteCloser
	in    agentInput
	out   *tailBuffer // stderr
	gone  chan struct{}

	mu      sync.Mutex
	stopped bool // we ended it
	next    int
	calls   map[int]chan cxLine
	threads map[string]*Chat // the threads loaded in this server, and their subagents'
	inbox   []cxLine         // read, not handled yet
	more    *sync.Cond
	lanes   lanes
	asked   time.Time // last wanted by a chat
}

// cxLine is a message either way: a request, its answer, or a notification.
type cxLine struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *cxError        `json:"error,omitempty"`
}

type cxError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

var (
	cxMu  sync.Mutex
	cxSrv *cxServer
	// What Codex calls our hook, once we've seen it: it runs a hook only with its hash among the trusted.
	cxHook atomic.Value
)

var cxStarting *sharedStart[cxServer] // with cxMu

// cxUp is the shared server, started if it isn't up. quit, if any: it's not wanted any more.
func cxUp(quit <-chan struct{}) (*cxServer, error) {
	s, err := upShared(&cxMu, &cxSrv, &cxStarting, quit, cxStart, func(s *cxServer) <-chan struct{} { return s.gone }, (*cxServer).stop)
	if err == nil {
		s.mu.Lock()
		s.asked = time.Now()
		s.mu.Unlock()
	}
	return s, err
}

// cxRunning is the shared server if it's up.
func cxRunning() *cxServer {
	cxMu.Lock()
	defer cxMu.Unlock()
	return cxSrv
}

// cxStart starts a server and says hello. With our hook against searches of the whole home folder
// (folders.go), as Claude's have: Codex gives hooks the same questions and takes the same answers.
func cxStart(quit <-chan struct{}) (*cxServer, error) {
	s, err := cxSpawn(cxGuard(), quit)
	if err != nil || cxGuard() == nil || cxHook.Load() != nil {
		return s, err
	}
	var list struct {
		Data []struct {
			Hooks []struct {
				Key    string `json:"key"`
				Source string `json:"source"`
				Hash   string `json:"currentHash"`
				Trust  string `json:"trustStatus"`
			} `json:"hooks"`
		} `json:"data"`
	}
	over := stopOn(quit, s.gone, s.stop)
	defer over()
	if err := s.call("hooks/list", map[string]any{"cwds": []string{homeDir}}, &list); err != nil {
		log.Printf("codex: hooks: %v", err)
		return s, nil
	}
	for _, d := range list.Data {
		for _, h := range d.Hooks {
			if h.Source == "sessionFlags" && h.Trust == "untrusted" { // ours: nobody else sets flags here
				cxHook.Store(fmt.Sprintf("hooks.state={%s={trusted_hash=%s}}", mustJSON(h.Key), mustJSON(h.Hash)))
			}
		}
	}
	if cxHook.Load() == nil {
		return s, nil
	}
	s.stop()
	return cxSpawn(cxGuard(), quit)
}

// cxGuard is the hook as command-line settings, trusted once we know how.
func cxGuard() []string {
	exe := selfCommand()
	if exe == "" {
		return nil
	}
	cmd := "'" + strings.ReplaceAll(exe, "'", `'\''`) + "' guard"
	args := []string{"-c", fmt.Sprintf(`hooks.PreToolUse=[{matcher="Bash",hooks=[{type="command",command=%s,timeout=10}]}]`, mustJSON(cmd))}
	if hook, ok := cxHook.Load().(string); ok {
		args = append(args, "-c", hook)
	}
	return args
}

// cxNoBrowser takes away the skill for the browser inside OpenAI's desktop app: there's none here ("No browser is available"), and the
// skill demands to be tried before any other browser. As one table: with the name in a dotted key Codex 0.180.0 keeps the quotes as a part
// of it, and nothing is turned off. The user's own config isn't touched.
const cxNoBrowser = `plugins={"browser@openai-bundled"={enabled=false}}`

func cxSpawn(args []string, quit <-chan struct{}) (*cxServer, error) {
	bin := codexBin()
	if bin == "" {
		return nil, errors.New("Codex isn't installed on this " + computer)
	}
	var extra []string // a scratch server's: a stand-in for the model (tools/codex-mock.py)
	json.Unmarshal([]byte(os.Getenv("LUNOKOD_CODEX_ARGS")), &extra)
	args = append([]string{"app-server", "-c", cxNoBrowser}, append(args, extra...)...)
	cmd := exec.Command(bin, args...)
	cmd.Dir = homeDir
	cmd.Env = cleanEnv()
	// It ends with its input, its commands too, if it's left the time: in our group launchd would end it at the same moment.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	s := &cxServer{cmd: cmd, out: &tailBuffer{}, gone: make(chan struct{}), calls: map[int]chan cxLine{}, threads: map[string]*Chat{}}
	s.more = sync.NewCond(&s.mu)
	cmd.Stderr = s.out
	var err error
	if s.stdin, err = cmd.StdinPipe(); err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("couldn't start Codex: %v", err)
	}
	s.leash = leash(cmd, endsWithInput)
	log.Printf("codex: started (pid %d)", cmd.Process.Pid)
	go s.read(stdout)
	go s.handle()
	over := stopOn(quit, s.gone, s.stop)
	defer over()
	if err := s.call("initialize", map[string]any{
		"clientInfo":   map[string]string{"name": "lunokod", "title": "Lunokod", "version": "1"},
		"capabilities": map[string]any{"experimentalApi": true, "requestAttestation": false}}, nil); err != nil {
		s.stop()
		return nil, fmt.Errorf("Codex didn't start: %v", err)
	}
	return s, s.write(cxLine{Method: "initialized"})
}

func (s *cxServer) write(m any) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return s.in.put(s.stdin, append(data, '\n'), func(error) {
		if s.in.gaveUp() {
			s.stop()
		}
	})
}

// call asks and waits. A chat's lock may be held: answers come past the queue of events, whose
// handling may wait for that lock.
func (s *cxServer) call(method string, params, out any) error {
	ch := make(chan cxLine, 1)
	s.mu.Lock()
	s.next++
	id := s.next
	s.calls[id] = ch
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.calls, id)
		s.mu.Unlock()
	}()
	if err := s.write(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return err
	}
	select {
	case l := <-ch:
		if l.Error != nil {
			return errors.New(l.Error.Message)
		}
		if out != nil {
			return json.Unmarshal(l.Result, out)
		}
		return nil
	case <-s.gone:
		return fmt.Errorf("Codex stopped: %s", clip(lastLines(plainOutput(s.out.String()), 2), 300))
	case <-time.After(30 * time.Second):
		return errors.New("Codex didn't answer in 30 s")
	}
}

// reply answers a request of the server's.
func (s *cxServer) reply(id json.RawMessage, result any) error {
	return s.write(map[string]any{"id": id, "result": result})
}

func (s *cxServer) refuse(id json.RawMessage, why string) {
	s.write(map[string]any{"id": id, "error": cxError{Code: -32601, Message: why}})
}

func (s *cxServer) read(stdout io.Reader) {
	r := bufio.NewReaderSize(stdout, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		var l cxLine
		if len(line) > 1 && json.Unmarshal(line, &l) == nil {
			s.mu.Lock()
			if l.Method == "" {
				var id int
				json.Unmarshal(l.ID, &id)
				if ch := s.calls[id]; ch != nil {
					ch <- l
					delete(s.calls, id)
				}
			} else {
				s.inbox = append(s.inbox, l)
				s.more.Signal()
			}
			s.mu.Unlock()
		}
		if err != nil {
			break
		}
	}
	err := s.cmd.Wait()
	s.leash.over()
	close(s.gone)
	s.mu.Lock()
	stopped := s.stopped
	s.stopped = true
	s.more.Signal()
	s.mu.Unlock()
	cxMu.Lock()
	if cxSrv == s {
		cxSrv = nil
	}
	cxMu.Unlock()
	if !stopped {
		log.Printf("codex: exited (%v): %s", err, clip(lastLines(plainOutput(s.out.String()), 4), 400))
	}
	s.lost()
}

// handle takes the events one after another, each chat's in a lane of its own: one that's held up holds up no other.
func (s *cxServer) handle() {
	for {
		s.mu.Lock()
		for len(s.inbox) == 0 && !s.stopped {
			s.more.Wait()
		}
		if len(s.inbox) == 0 {
			s.mu.Unlock()
			return
		}
		l := s.inbox[0]
		s.inbox = s.inbox[1:]
		s.mu.Unlock()
		s.route(l, s.lanes.do)
	}
}

// stop ends the server: it exits when its input ends.
func (s *cxServer) stop() {
	s.mu.Lock()
	s.stopped = true
	s.more.Signal()
	s.mu.Unlock()
	s.in.close(s.stdin)
	go func() {
		select {
		case <-s.gone:
		case <-time.After(s.in.patience()):
			endAgent(s.leash, s.cmd, s.gone)
		}
	}()
}

// lost: the server is gone; the chats that were working stop there, and what they had running went too.
func (s *cxServer) lost() {
	s.mu.Lock()
	list := map[*Chat]bool{}
	for _, c := range s.threads {
		list[c] = true
	}
	s.mu.Unlock()
	why := "Codex stopped unexpectedly"
	if s.in.gaveUp() {
		why = "Codex didn't answer and was ended"
	}
	for c := range list {
		c.mu.Lock()
		if c.cx.srv == s && !c.down {
			c.cxForget()
			if c.busy() && c.starting == nil {
				c.finishOpenItems("interrupted")
				c.markSent(len(c.queued))
				c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: why, State: "error"})
				c.notifyStopped(why)
				c.state.TurnStart = nil
				c.setStatus("idle", "")
				c.emitState()
				c.roomBroke(why)
			}
		}
		c.mu.Unlock()
	}
}

// reapCodex stops the server once no Codex chat has been used for a while: each thread loaded keeps
// MCP servers of its own up.
func reapCodex() {
	s := cxRunning()
	if s == nil || !s.unused(cxIdle) {
		return
	}
	log.Printf("codex: idle, stopping it")
	cxMu.Lock()
	if cxSrv == s {
		cxSrv = nil
	}
	cxMu.Unlock()
	s.stop()
}

// unused: none of its chats is at work, nor has been for so long.
func (s *cxServer) unused(d time.Duration) bool {
	s.mu.Lock()
	var list []*Chat
	for _, c := range s.threads {
		list = append(list, c)
	}
	recent := time.Since(s.asked) < d // a chat may be opening its thread
	s.mu.Unlock()
	if recent {
		return false
	}
	for _, c := range list {
		c.mu.Lock()
		at := c.cx.srv == s && (c.busy() || c.busyInBackground() || time.Since(c.lastUse) < c.idleAfter(d))
		c.mu.Unlock()
		if at {
			return false
		}
	}
	return true
}

// ---- a chat's thread ----

// cxChat is what a chat on Codex has going. Under c.mu.
type cxChat struct {
	srv    *cxServer // where its thread is loaded
	turn   string    // the turn that goes on
	path   string    // Codex's record of the thread
	inputs map[string][]map[string]any
	runs   map[string]*cxRun   // commands that run, by our item
	asks   map[string]cxAsk    // open questions, by request id
	reason map[string]int      // which part of its reasoning an item is at
	raw    map[string]string   // answers that are coming, as Codex writes them (codex_text.go)
	agents map[string]*cxAgent // subagents, by thread (subagents.go)
	signed bool                // the turn failed for want of a login
	// How the thread was opened: a task's may next need another folder, or to write there (openPlace).
	readOnly     bool
	copy         int
	stopping     bool            // Stop was pressed: else a turn "interrupted" is the reviewer's doing
	autoApproved map[string]bool // steps Lunokod's soft gate already approved in this turn, to avoid retrying twice
}

// cxPrompt is what Codex is told beside what every engine is.
const cxPrompt = `You work in Lunokod: the user reads the chat in an app, often on a phone and away from the ` + computer + `. ` + cxAccessPrompt + ` ` + cxBackgroundPrompt + ` ` + cxAskPrompt

// cxBackgroundPrompt: only a command Codex itself still holds when its turn ends is seen by us (cxLeave): one
// sent off with nohup shows nowhere, and nobody hears of its end.
const cxBackgroundPrompt = `A command you expect to take more than two minutes (a build, tests, a download, a server) goes on in the background: start it as an ordinary command, never with nohup, & or a redirect of its output to a file; once it's running and there's nothing else to do, end your turn without waiting for it or looking at it again. The user sees it and its output in the app and can write to you meanwhile, and you're told when it ends.`

// cxAskPrompt is for its question tool, which it has only in threads we opened with it (cxThread).
const cxAskPrompt = `When you need the user to choose between options in the middle of the work, ask with the request_user_input tool: they see it as a card and answer with a tap.`

// cxHerePrompt: told that work goes into tasks, GPT made one of what the user asked to do "right here, not as a task" (Dec 24).
const cxHerePrompt = `When the user says to do something right here in the chat, or not as a task, do it here yourself, a change in the files too.`

// cxOutside: what an approval alone doesn't help (outside.go). The errors don't name the sandbox: Astra took them for a broken Mac, tried the
// in-app browser and ended with containers in place of the browser and the service (Dec 26).
const cxOutside = `Three kinds of commands don't work in the sandbox even when approved, unless they're run with ` + "`lunokod outside`" + `: ` + outsideKinds + `. Nothing is broken or forbidden there. Run such a command as ` + "`lunokod outside -- <command>`" + ` (several: ` + "`lunokod outside -- sh -c '<commands>'`" + `) and ask for approval in that same call, from the first try. Don't put a container in place of the browser or the service. There is no in-app browser here. A local server started as an ordinary command works inside the sandbox.`

// cxAccessPrompt is what it may do and who decides on the rest; cxAccessNote tells it to the chats from before.
const cxAccessPrompt = `Your commands run in a sandbox: they read everywhere, write in the project's folder, temporary folders and the build tools' caches, and the network is open: download packages and call services as the work needs, without asking. An open network is no permission by itself: nothing paid, irreversible or public that the user didn't ask for. .git is closed for writing. For a command that needs more than the sandbox gives (git add, git commit, git push and all else that changes .git, installing outside the project), ask for approval at once instead of trying it without, for a whole step rather than for each piece of it; the justification is one plain sentence on what it's for, in the language you write to the user in. ` + cxOutside + ` The request goes with the command: don't ask the user for it in words. An automatic reviewer decides, not the user. What it turns down the user sees in the app as a card with Allow and Don't allow: don't try it again and don't look for a way around it, do what doesn't depend on it, then end your turn and say in a sentence what waits for their decision. If they allow it, you're told so.`

const cxAccessNote = "<lunokod-note>\nA change in the app, from now on, instead of what you were told about approvals and the sandbox (don't mention this note):\n\n" + cxAccessPrompt + "\n</lunokod-note>"

// cxInstructions are the thread's own instructions. Codex keeps a thread's first ones, also after a
// resume or a compact; later changes go as notes with a message (cxNotes).
func (c *Chat) cxInstructions() string {
	parts := []string{cxPrompt, secretsPrompt, c.foldersWords()}
	if c.isRoom() {
		parts[0] = cxTaskPrompt
	}
	if !c.isRoom() { // a task's rules come with it
		parts = append(parts, c.chatRules())
	}
	parts = append(parts, repliesPrompt, c.askingRules(), "Always respond in "+answersIn+".")
	// The user's rules for every project are Claude's file; Codex has its own, where there is one.
	if _, err := os.Stat(filepath.Join(codexHome(), "AGENTS.md")); err != nil {
		if rules, err := os.ReadFile(filepath.Join(homeDir, ".claude", "CLAUDE.md")); err == nil && len(rules) > 0 {
			parts = append(parts, "The user's own instructions for all projects:\n\n"+string(rules))
		}
	}
	return paragraphs(parts...)
}

func codexHome() string { return envOr("CODEX_HOME", filepath.Join(homeDir, ".codex")) }

// cxTold is what a session on another agent than Claude has been told once it has our instructions.
var cxTold = choices{Language: answersIn}

// cxNotes takes back what a session from before was told of settings that are gone. Whole: it may not have heard the rules
// at all. Caller holds c.mu.
func (c *Chat) cxNotes(told choices) string {
	var out []string
	if told.Here {
		out = append(out, "Work that belongs to another project: offer to move it to that project's chat before you start on it, as you were told at first.")
	}
	if told.Plain {
		out = append(out, repliesPrompt)
	}
	if told.Work {
		out = append(out, strings.TrimSpace(c.tasksPart()))
	}
	if told.Language != answersIn {
		out = append(out, "From now on, always respond in "+answersIn+".")
	}
	if len(out) == 0 {
		return ""
	}
	return "<lunokod-note>\nChanged in the app, from now on (don't mention this note):\n\n" + strings.Join(out, "\n\n") + "\n</lunokod-note>"
}

// cxThread is how the chat's thread works: where, and what it may do without asking.
func (c *Chat) cxThread() map[string]any {
	cfg := map[string]any{
		"project_doc_fallback_filenames": []string{"CLAUDE.md"}, // the projects here have that, not AGENTS.md
		"auto_review.policy":             cxPolicy,
	}
	for _, kv := range append(c.localEnv(), bothNames([]string{"LUNOKOD_MAIL=" + mailDir(), "LUNOKOD_OUTSIDE=" + outsideDir()})...) {
		k, v, _ := strings.Cut(kv, "=")
		cfg["shell_environment_policy.set."+k] = v
	}
	p := map[string]any{"cwd": c.projectDir(), "model": strings.TrimPrefix(c.meta.Model, cxPrefix),
		"approvalPolicy": "on-request", "approvalsReviewer": "auto_review", "config": cfg}
	if !c.isRoom() { // its question tool; Codex itself has it only in its plan mode yet (0.180.0)
		cfg["features.default_mode_request_user_input"] = true
	}
	c.cxAccess(p, cfg)
	return p
}

// cxOpen has the chat's thread loaded in the running server: a new one, or its own again. Caller holds c.mu (openAgent).
func (c *Chat) cxOpen(l *starting) (*cxServer, error) {
	if err := folderReady(c.projectDir()); err != nil {
		return nil, err
	}
	var s *cxServer
	if err := c.beside(l, func() (err error) { s, err = cxUp(l.called()); return err }); err != nil {
		return nil, err
	}
	if c.cx.srv == s && c.meta.Session != "" {
		return s, nil
	}
	os.MkdirAll(secretsDir(), 0o700)
	os.MkdirAll(mailDir(), 0o700)
	os.MkdirAll(locksDir(), 0o700)
	var r struct {
		Thread struct {
			ID   string `json:"id"`
			Path string `json:"path"`
		} `json:"thread"`
		Model string `json:"model"`
	}
	p, dir := c.cxThread(), c.projectDir()
	if err := c.beside(l, func() error {
		if s.ownPolicy(dir) {
			delete(p["config"].(map[string]any), "auto_review.policy")
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if c.meta.Session != "" {
		p["threadId"], p["excludeTurns"] = c.meta.Session, true
		err := c.beside(l, func() error { return s.call("thread/resume", p, &r) })
		if err == errCalledOff {
			return nil, err
		} else if err != nil && strings.Contains(err.Error(), "no rollout found") {
			// Codex has lost it: a new thread, which gets the conversation as after a switch.
			log.Printf("chat %s: codex: %v", c.meta.ID[:8], err)
			c.sessionLost("Codex")
			delete(p, "threadId")
			delete(p, "excludeTurns")
		} else if err != nil {
			return nil, fmt.Errorf("Couldn't go on with the Codex session: %v", err)
		}
	}
	if c.meta.Session == "" {
		p["developerInstructions"] = c.cxInstructions()
		if err := c.beside(l, func() error { return s.call("thread/start", p, &r) }); err == errCalledOff {
			if id := r.Thread.ID; id != "" { // nobody's
				go s.call("thread/unsubscribe", map[string]any{"threadId": id}, nil)
			}
			return nil, err
		} else if err != nil || r.Thread.ID == "" {
			return nil, fmt.Errorf("Couldn't start the Codex session: %v", err)
		}
		c.meta.Session, c.meta.Told, c.meta.PromptRev = r.Thread.ID, cxTold, promptRev
		c.forgets()
		c.meta.ThreadTold, c.meta.ThreadRev = cxTold, promptRev
		heard := c.hasNow()
		c.meta.Heard, c.meta.ThreadHeard = &heard, &heard
	}
	c.cxForget()
	c.cx = cxChat{readOnly: c.meta.ReadOnly, copy: c.meta.Copy, srv: s, path: r.Thread.Path, inputs: c.cx.inputs, runs: map[string]*cxRun{}, asks: map[string]cxAsk{}, reason: map[string]int{}}
	if c.cx.inputs == nil {
		c.cx.inputs = map[string][]map[string]any{}
	}
	s.mu.Lock()
	s.threads[c.meta.Session] = c
	s.mu.Unlock()
	c.meta.ModelID = r.Model
	c.scheduleSave()
	return s, nil
}

// cxForget: the thread isn't loaded any more, and nothing it started runs. Caller holds c.mu.
func (c *Chat) cxForget() {
	if c.cx.srv == nil {
		return
	}
	for _, r := range c.cx.runs {
		r.end()
	}
	c.cx.srv, c.cx.turn, c.cx.runs, c.cx.asks, c.cx.agents = nil, "", map[string]*cxRun{}, map[string]cxAsk{}, nil
	c.endBackground()
}

// cxClose lets go of the chat's thread: it stops, with what it runs. The thread stays in Codex's own
// history, or is loaded again with the next message, in the folder the chat has then. Caller holds c.mu.
func (c *Chat) cxClose() {
	s, thread, turn := c.cx.srv, c.meta.Session, c.cx.turn
	if s == nil {
		return
	}
	for id, a := range c.cx.agents {
		c.cxStopAgent(id, a)
	}
	c.cxForget()
	s.mu.Lock()
	for id, of := range s.threads {
		if of == c {
			delete(s.threads, id)
		}
	}
	s.mu.Unlock()
	go func() {
		if turn != "" {
			s.call("turn/interrupt", map[string]any{"threadId": thread, "turnId": turn}, nil)
		}
		s.call("thread/backgroundTerminals/clean", map[string]any{"threadId": thread}, nil)
		s.call("thread/unsubscribe", map[string]any{"threadId": thread}, nil)
	}()
}

func cxText(s string) map[string]any {
	return map[string]any{"type": "text", "text": s, "text_elements": []any{}}
}

// cxSend sends a message to the chat's thread; into the turn that goes on, if one does. Caller holds c.mu.
func (c *Chat) cxSend(itemID string, in messageIn, paths []string) (int, any) {
	s, err := c.cxOpen(nil)
	if err != nil {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: err.Error(), State: "error"})
		return 500, errBody(err.Error())
	}
	c.cx.autoApproved = nil
	var refs []FileRef
	for i, f := range in.Files {
		refs = append(refs, FileRef{Name: filepath.Base(paths[i]), Size: f.Size})
	}
	it := &Item{ID: itemID, Kind: "user", Text: in.Text, Files: refs, Secrets: in.secretIDs, From: in.From, Re: in.re, State: "queued", Member: in.Member}
	if strings.TrimSpace(in.Text) == "/compact" {
		if c.busy() {
			return 409, coded(whyBusy, errBody("It's working: stop it first, then compact"))
		}
		it.State = "sent"
		c.putMessage(it, in.again)
		if err := c.cxCompact(s); err != nil {
			return 500, errBody("couldn't reach Codex: " + err.Error())
		}
		c.lastUse = time.Now()
		c.startTurnIfIdle()
		c.setStatus("working", compactingWord)
		return 200, map[string]any{"ok": true, "id": itemID}
	}
	var input []map[string]any
	for n, im := range in.Images {
		input = append(input, map[string]any{"type": "localImage", "path": imagePath(c.meta.ID, itemID, n)})
		if im.Thumb != "" {
			it.Images = append(it.Images, im.Thumb)
		}
	}
	saveImages(c.meta.ID, itemID, in.Images)
	if c.meta.Handoff != "" { // after a switch: the conversation so far (handoff.go)
		input = append(input, cxText(c.meta.Handoff))
	}
	if c.meta.AfterCompact != "" {
		input = append(input, cxText(c.meta.AfterCompact))
	}
	if len(paths) > 0 {
		input = append(input, cxText(filesNote(paths, in.Files)))
	}
	if len(in.secretIDs) > 0 {
		input = append(input, cxText(secretsNote(in.secretIDs)))
	}
	if c.withRules(&in); in.note != "" {
		input = append(input, cxText(in.note))
	}
	if s := c.movedWord(); s != "" {
		input = append(input, cxText(s))
	}
	if !c.isRoom() && c.meta.PromptRev < accessRev {
		input = append(input, cxText(cxAccessNote))
	}
	if !c.isRoom() && c.meta.PromptRev < placeRev { // a thread from before heard nothing of these
		input = append(input, cxText(focusNote(strings.Join([]string{cxBackgroundPrompt, cxHerePrompt, c.placePrompt()}, "\n\n"))))
	}
	if c.tellNoFresh() {
		input = append(input, cxText(focusNote(noFreshNote)))
	}
	if c.tellLinks() {
		input = append(input, cxText(c.linksNews()))
	}
	if c.tellWhole() {
		input = append(input, cxText(focusNote(wholeNote)))
	}
	if c.tellInbox() && c.meta.PromptRev > 0 {
		input = append(input, cxText(focusNote(inboxNews+c.askingRules())))
	}
	if c.tellLists() {
		input = append(input, cxText(focusNote(listPrompt)))
	}
	if c.tellClean() {
		input = append(input, cxText(focusNote(cleanPrompt)))
	}
	if c.tellCheck() {
		input = append(input, cxText(focusNote(checkNews+checkPrompt)))
	}
	if c.tellSite() {
		input = append(input, cxText(focusNote(sitePrompt)))
	}
	if c.tellSchedules() {
		input = append(input, cxText(focusNote(c.scheduleWords())))
	}
	if c.tellProjectLinks() {
		input = append(input, cxText(focusNote(projectLinkPrompt)))
	}
	if c.tellSecrets() {
		input = append(input, cxText(focusNote(secretsNews+secretsPrompt)))
	}
	was := c.meta.Told
	if tasks := strings.TrimSpace(c.tasksPart()); tasks != "" && !c.isRoom() && c.meta.PromptRev < cxTasksRev {
		input = append(input, cxText(focusNote(tasks)))
		was.Work = false // it's in what was just said
	} else {
		for _, n := range c.taskNotes() {
			input = append(input, cxText(n))
		}
	}
	if note := c.hasNote(); note != "" {
		input = append(input, cxText(note))
	}
	if note := c.cxNotes(was); note != "" {
		input = append(input, cxText(note))
	}
	note, tasksTold := c.tasksNote()
	if note != "" {
		input = append(input, cxText(note))
	}
	if strings.TrimSpace(in.Text) != "" {
		input = append(input, cxText(in.Text))
	}
	if !c.busy() && in.thread == "" {
		c.dropReviews() // the user goes on in words
	}
	c.putMessage(it, in.again)
	c.queued = append(c.queued, itemID)
	if err := c.cxPrompt(itemID, input); err != nil {
		c.queued = c.queued[:len(c.queued)-1]
		cp := *it
		cp.State = "failed"
		c.put(&cp)
		if !c.meta.Started { // a thread nothing was said in isn't kept by Codex
			c.meta.Session = ""
		}
		return 500, errBody("couldn't reach Codex: " + err.Error())
	}
	c.meta.Handoff, c.meta.AfterCompact, c.meta.MovedFrom, c.meta.Told, c.meta.Started, c.meta.PromptRev = "", "", "", cxTold, true, promptRev
	c.meta.TasksTold, c.meta.Heard = tasksTold, c.hears()
	c.gaveRules(in, itemID)
	c.meta.Updated = time.Now()
	c.lastUse = time.Now()
	if !c.busy() {
		c.startTurnIfIdle()
		c.setStatus("thinking", "")
	}
	c.emitState()
	c.emitMeta()
	return 200, map[string]any{"ok": true, "id": itemID}
}

// cxCompact: its end comes as an item, then the turn's. Caller holds c.mu.
func (c *Chat) cxCompact(s *cxServer) error {
	return s.call("thread/compact/start", map[string]any{"threadId": c.meta.Session}, nil)
}

// cxPrompt gives the thread a message: a turn of its own, or part of the one that goes on (Codex
// decides, in its own lock). It's kept until Codex says it took it. Caller holds c.mu.
func (c *Chat) cxPrompt(itemID string, input []map[string]any) error {
	c.cx.inputs[itemID] = input
	err := c.cxTurn(input, map[string]any{"clientUserMessageId": itemID})
	if err != nil {
		delete(c.cx.inputs, itemID)
	}
	return err
}

// cxTurn starts a turn, or adds to the one that goes on. Caller holds c.mu.
func (c *Chat) cxTurn(input []map[string]any, p map[string]any) error {
	var r struct {
		Turn struct {
			ID string `json:"id"`
		} `json:"turn"`
	}
	p["threadId"], p["input"], p["model"], p["summary"] = c.meta.Session, input, strings.TrimPrefix(c.meta.Model, cxPrefix), "auto"
	if e := c.cxEffort(); e != "" {
		p["effort"] = e
	}
	if err := c.cx.srv.call("turn/start", p, &r); err != nil {
		return err
	}
	c.cx.turn = r.Turn.ID
	return nil
}

// cxResend: messages the last turn ended without taking (it was stopped) are sent again.
func (c *Chat) cxResend() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.meta.Engine != engineCodex || c.cx.srv == nil || c.cx.turn != "" || len(c.queued) == 0 {
		return
	}
	for _, id := range append([]string(nil), c.queued...) {
		input := c.cx.inputs[id]
		if input == nil {
			c.cxTaken(id)
		} else if err := c.cxPrompt(id, input); err != nil {
			for _, q := range c.queued {
				if it := c.item(q); it != nil {
					cp := *it
					cp.State = "failed"
					c.put(&cp)
				}
			}
			c.queued = nil
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "couldn't reach Codex: " + err.Error(), State: "error"})
			break
		}
	}
	if len(c.queued) == 0 {
		c.state.TurnStart = nil
		c.setStatus("idle", "")
	}
	c.emitState()
}

// cxTaken: Codex has read the message. Caller holds c.mu.
func (c *Chat) cxTaken(id string) {
	delete(c.cx.inputs, id)
	for i, q := range c.queued {
		if q == id {
			c.queued = append(c.queued[:i:i], c.queued[i+1:]...)
			if it := c.item(id); it != nil {
				cp := *it
				cp.State = "sent"
				c.put(&cp)
			}
			c.emitState()
			return
		}
	}
}

// cxInterrupt: Stop. Caller holds c.mu.
func (c *Chat) cxInterrupt() {
	if c.cx.srv == nil || c.cx.turn == "" {
		return
	}
	c.cx.stopping = true
	s, p := c.cx.srv, map[string]any{"threadId": c.meta.Session, "turnId": c.cx.turn}
	go func() {
		if err := s.call("turn/interrupt", p, nil); err != nil {
			log.Printf("chat %s: codex: interrupt: %v", c.meta.ID[:8], err)
		}
	}()
}

// cxStopTask ends a command or a subagent left running; its end comes as an event. Caller holds c.mu.
func (c *Chat) cxStopTask(process string) (int, any) {
	if c.cx.srv == nil {
		return 409, errBody("Codex isn't running, and its commands went with it")
	}
	if a := c.cx.agents[process]; a != nil {
		c.cxStopAgent(process, a)
		return 200, map[string]any{"ok": true}
	}
	if err := c.cx.srv.call("thread/backgroundTerminals/terminate", map[string]any{"threadId": c.meta.Session, "processId": process}, nil); err != nil {
		return 502, errBody("couldn't reach Codex: " + err.Error())
	}
	return 200, map[string]any{"ok": true}
}

// ---- models and limits ----

var (
	cxModelsMu   sync.Mutex
	cxModelsList []modelInfo
	cxLimitsNow  *codexLimits
)

func cxModelsPath() string { return filepath.Join(stateDir, "codex-models.json") }
func cxLimitsPath() string { return filepath.Join(stateDir, "codex-limits.json") }

// codexModels are the models Codex offers, as it lists them; none without Codex on this Mac.
func codexModels() []modelInfo {
	cxModelsMu.Lock()
	defer cxModelsMu.Unlock()
	if cxModelsList == nil {
		if data, err := os.ReadFile(cxModelsPath()); err == nil {
			json.Unmarshal(data, &cxModelsList)
		}
	}
	return cxModelsList
}

// codexLimits is how much of the ChatGPT plan's limits is used: Codex chats show it where Claude's
// show Claude's. Usually two windows, 5 hours and a week; what they are is Codex's word.
type codexLimits struct {
	Windows []codexWindow `json:"windows"`
	Plan    string        `json:"plan,omitempty"`
	At      int64         `json:"at"`
}

type codexWindow struct {
	Used    float64 `json:"used"` // 0...1
	Minutes int     `json:"minutes,omitempty"`
	Resets  int64   `json:"resets,omitempty"` // unix seconds
	Group   string  `json:"group,omitempty"`  // Antigravity's: whose models it counts (agGroup)
}

type cxLimits struct {
	RateLimits cxBucket            `json:"rateLimits"`
	ByID       map[string]cxBucket `json:"rateLimitsByLimitId"`
}
type cxBucket struct {
	Credits *struct {
		Balance               *string
		HasCredits, Unlimited *bool
	} `json:"credits"`
	Individual *struct {
		Unit, Limit, Used string
		ResetsAt          int64
		RemainingPercent  *float64
	} `json:"individualLimit"`
	Reached   *bool     `json:"spendControlReached"`
	LimitID   *string   `json:"limitId"`
	Primary   *cxWindow `json:"primary"`
	Secondary *cxWindow `json:"secondary"`
	Plan      *string   `json:"planType"`
}

type cxWindow struct {
	Used    *float64 `json:"usedPercent"`
	Minutes *int     `json:"windowDurationMins"`
	Resets  *int64   `json:"resetsAt"`
}

func currentCodexLimits() *codexLimits {
	cxModelsMu.Lock()
	defer cxModelsMu.Unlock()
	if cxLimitsNow == nil {
		if data, err := os.ReadFile(cxLimitsPath()); err == nil {
			json.Unmarshal(data, &cxLimitsNow)
		}
	}
	return cxLimitsNow
}

func setCodexLimits(l cxLimits) {
	r := l.RateLimits
	group := ""
	if r.LimitID != nil && *r.LimitID != engineCodex {
		group = *r.LimitID
	}
	windows := r.observed(group)
	for id, b := range l.ByID {
		if id != engineCodex && id != group {
			b.observed(id)
		}
	}
	if r.LimitID != nil && *r.LimitID != engineCodex { // a model with a limit of its own
		return
	}
	n := &codexLimits{At: time.Now().Unix(), Windows: windows}
	if len(n.Windows) == 0 {
		return // an update with nothing new in it
	}
	was := currentCodexLimits()
	if r.Plan != nil {
		n.Plan = *r.Plan
	} else if was != nil {
		n.Plan = was.Plan
	}
	cxModelsMu.Lock()
	cxLimitsNow = n
	cxModelsMu.Unlock()
	data, _ := json.Marshal(n)
	os.WriteFile(cxLimitsPath(), data, 0o600)
	if was == nil || string(mustJSON(was.Windows)) != string(mustJSON(n.Windows)) {
		go listChanged()
	}
}

// refreshCodex asks for the models and the limits; without chats on it, of a server just for that.
func refreshCodex() (acc cxAccount, err error) {
	s := cxRunning()
	if s == nil || cxNoLogin.Load() { // one that runs keeps the login it began with
		if s, err = cxSpawn(nil, nil); err != nil {
			return acc, err
		}
		defer s.stop()
	}
	var list struct {
		Data []struct {
			ID     string `json:"id"`
			Model  string `json:"model"`
			Name   string `json:"displayName"`
			About  string `json:"description"`
			Hidden bool   `json:"hidden"`
			Level  string `json:"defaultReasoningEffort"`
			Levels []struct {
				ID string `json:"reasoningEffort"`
			} `json:"supportedReasoningEfforts"`
		} `json:"data"`
	}
	if err := s.call("model/list", map[string]any{}, &list); err != nil {
		return acc, err
	}
	// The user's config.toml has a word before the model's own.
	var cfg struct {
		Config struct {
			Effort string `json:"model_reasoning_effort"`
		} `json:"config"`
	}
	if err := s.call("config/read", map[string]any{"includeLayers": false}, &cfg); err != nil {
		log.Printf("codex: its config: %v", err)
	}
	var ms []modelInfo
	for _, m := range list.Data {
		if !m.Hidden {
			x := modelInfo{Value: cxPrefix + m.ID, Resolved: m.Model, Name: cxName(m.Name), Description: m.About, Engine: engineCodex, Level: m.Level}
			var ids []string
			for _, l := range m.Levels {
				ids = append(ids, l.ID)
			}
			x.Levels = levelsOf(ids)
			if x.hasLevel(cfg.Config.Effort) {
				x.Level = cfg.Config.Effort
			}
			ms = append(ms, x)
		}
	}
	if len(ms) > 0 {
		cxModelsMu.Lock()
		cxModelsList = ms
		cxModelsMu.Unlock()
		data, _ := json.MarshalIndent(ms, "", "  ")
		os.WriteFile(cxModelsPath(), data, 0o644)
	}
	var who struct {
		Account *cxAccount `json:"account"`
		Needed  bool       `json:"requiresOpenaiAuth"`
	}
	if err := s.call("account/read", map[string]any{"refreshToken": false}, &who); err != nil {
		return acc, err
	}
	if who.Account != nil {
		acc = *who.Account
	}
	acc.Needed = who.Needed
	if acc.Type != "chatgpt" { // no login, an API key, or a model from elsewhere: no plan, no limits
		if acc.Type != "" || !acc.Needed {
			cxNoLogin.Store(false)
		}
		return acc, nil
	}
	return acc, s.askLimits() // it says "chatgpt" for a login that has run out too; this one asks OpenAI
}

// cxAccount is what Codex says of its login: a ChatGPT plan, an API key, or nothing. Its email isn't read.
type cxAccount struct {
	Type   string `json:"type"`
	Plan   string `json:"planType"`
	Needed bool   `json:"-"` // it wants a login at all
}

func (s *cxServer) askLimits() error {
	var l cxLimits
	if err := s.call("account/rateLimits/read", nil, &l); err != nil {
		return fmt.Errorf("limits: %s", clip(oneLine(err.Error()), 160))
	}
	cxNoLogin.Store(false)
	setCodexLimits(l)
	return nil
}

// cxName: "GPT-5.6-Sol" as the other models' names are, "GPT-5.6 Sol".
func cxName(s string) string {
	parts := strings.SplitN(s, "-", 3)
	if len(parts) == 3 && parts[0] == "GPT" {
		return parts[0] + "-" + parts[1] + " " + parts[2]
	}
	return s
}
