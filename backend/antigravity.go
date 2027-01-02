package main

// Chats on Google's Antigravity (the user asked, Dec 24), on their own account: the fourth engine. `agy acp`
// is its mode for other apps, the Agent Client Protocol: JSON-RPC, a line each, on stdin and stdout. One for
// each chat, as Claude has it: its commands get the chat's environment that way. What the session does
// becomes our items in Claude's shapes (antigravity_items.go).
//
// The session is in Antigravity's own "auto" mode: commands run in its sandbox (the project, temporary
// folders; no network, no .git), what needs more its automatic review looks at, and what that doesn't let
// through is a card on the phone.
//
// Google's terms (section 6) allow running the program as it is through this protocol. So: its own agent,
// tools and compaction, a short text of rules on top, never the login's token or a change to the program.

import (
	"bufio"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	engineAntigravity = "antigravity"
	agPrefix          = "ag:"            // a model value for a chat on it: ag:<its model id, the thinking level in it>
	agIdle            = 30 * time.Minute // each takes some 230 MB, and opening a session again a second
)

func isAG(model string) bool { return strings.HasPrefix(model, agPrefix) }

func agyBin() string {
	return programAt("agy", filepath.Join(homeDir, ".local", "bin", "agy"), packagesBin+"/agy")
}

// agProc is a chat's `agy acp`.
type agProc struct {
	leash   *tether
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	in      agentInput
	out     *tailBuffer // stderr
	logPath string      // its own log: the only place that says it waits for Google (agWatch)
	gone    chan struct{}

	mu      sync.Mutex
	stopped bool // we ended it
	next    int
	calls   map[int]chan cxLine
	inbox   []cxLine // read, not handled yet: events, and the ends of turns among them
	more    *sync.Cond
	gates   int // reviews that couldn't run, by its log (gateFailed)
}

var agGateRe = regexp.MustCompile(`safety gate run failed, asking the user`)

// gateFailed says whether the log has another review that couldn't run.
func (p *agProc) gateFailed() bool {
	data, _ := os.ReadFile(p.logPath)
	p.mu.Lock()
	defer p.mu.Unlock()
	was := p.gates
	p.gates = len(agGateRe.FindAll(data, -1))
	return p.gates > was
}

// agChat is what a chat on Antigravity has going. Under c.mu.
type agChat struct {
	p        *agProc
	turn     int    // the prompt whose answer ends the turn; one sent meanwhile takes its place
	told     string // the instructions the session has
	model    string
	readOnly bool // how it was opened: a task's may next need another folder, or to write there (openPlace)
	copy     int
	text     string              // the item of the answer being written
	message  string              // and what Antigravity calls it
	raw      string              // that answer as Antigravity writes it
	asks     map[string]agAsk    // open questions, by request id
	agents   map[string]*agAgent // subagents, by conversation (subagents.go)
	refused  string              // what was turned down in this turn, to be told of when it ends (agTurnEnded)
	refusals int
	forUser  bool // a task's: a step of this turn is for the user to allow (permits.go)
	// steps not run because the review itself couldn't (agReviewOver)
	unreviewed int
	stopping   bool
	compacts   bool      // the turn is /compact
	waiting    bool      // the state says Google's servers are busy
	heard      time.Time // the last word from it
	remind     string    // the conversation was compacted: the task and its rules, for the next message
}

// agUp is how many run: lunokod's commands in their sandboxes ask by mail (serveMail).
var agUp atomic.Int32

// agMailDir is where they put it: the sandbox leaves temporary folders open, and none of ours.
// On Linux those are everybody's: if somebody else has the name, or takes it later, it's another one that nobody can guess.
func agMailDir() string {
	agMail.Lock()
	defer agMail.Unlock()
	if agMail.of == stateDir && ownFolder(agMail.dir) == nil {
		return agMail.dir
	}
	sum := sha256.Sum256([]byte(stateDir))
	dir := filepath.Join(os.TempDir(), fmt.Sprintf("lunokod-mail-%x", sum[:6]))
	if err := ownFolder(dir); err != nil {
		log.Printf("mail: %v", err)
		if d, err := os.MkdirTemp("", "lunokod-mail-"); err == nil {
			dir = d
		}
	}
	agMail.of, agMail.dir = stateDir, dir
	return dir
}

var agMail struct {
	sync.Mutex
	of, dir string // of which state
}

var agHomeMu sync.Mutex

// agHome is the settings folder (`--gemini-dir`) our Antigravities run with: the user's ~/.gemini by links, sessions
// and all, and beside them hooks.json with `lunokod guard`, so that nothing is written to the user's own. Hooks run outside the
// sandbox, and it closes this folder to commands; in a working folder they could rewrite the file (seen
// Dec 24). "" when there's nothing to add or no ~/.gemini yet.
func agHome() (string, error) {
	hook, theirs := guardHooks("run_command"), filepath.Join(homeDir, ".gemini")
	if hook == nil || !isDir(filepath.Join(theirs, "antigravity-cli")) {
		return "", nil
	}
	agHomeMu.Lock()
	defer agHomeMu.Unlock()
	ours := filepath.Join(stateDir, "antigravity")
	if err := os.MkdirAll(filepath.Join(ours, "config"), 0o700); err != nil {
		return "", err
	}
	if err := linkAll(theirs, ours, "config"); err != nil {
		return "", err
	}
	if err := linkAll(filepath.Join(theirs, "config"), filepath.Join(ours, "config"), "hooks.json"); err != nil && !os.IsNotExist(err) {
		return "", err
	}
	hooks := map[string]any{}
	if data, err := os.ReadFile(filepath.Join(theirs, "config", "hooks.json")); err == nil {
		if err := json.Unmarshal(data, &hooks); err != nil || hooks == nil {
			log.Printf("antigravity: the user's hooks.json can't be read: %v", err)
			hooks = map[string]any{}
		}
	}
	hooks["lunokod-guard"] = hook
	data, err := json.MarshalIndent(hooks, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(ours, "config", "hooks.json") // read anew at every turn, by the others too
	if err := os.WriteFile(path+".new", data, 0o600); err != nil {
		return "", err
	}
	return ours, os.Rename(path+".new", path)
}

// linkAll has every entry of from in to as a link, but one; links whose entry is gone go too.
func linkAll(from, to, but string) error {
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	old, _ := os.ReadDir(to)
	for _, e := range old {
		path := filepath.Join(to, e.Name())
		if _, err := os.Stat(path); e.Type()&os.ModeSymlink != 0 && os.IsNotExist(err) {
			os.Remove(path)
		}
	}
	for _, e := range entries {
		path, target := filepath.Join(to, e.Name()), filepath.Join(from, e.Name())
		if now, err := os.Readlink(path); e.Name() == but || err == nil && now == target {
			continue
		}
		os.Remove(path) // a file saved over the link; a folder with something in it stays
		if err := os.Symlink(target, path); err != nil && !os.IsExist(err) {
			return err
		}
	}
	return nil
}

func agStart(dir string, env []string, readOnly bool, quit <-chan struct{}) (*agProc, error) {
	bin := agyBin()
	if bin == "" {
		return nil, errors.New("Antigravity isn't installed on this " + computer)
	}
	f, err := os.CreateTemp("", "lunokod-agy-*.log")
	if err != nil {
		return nil, err
	}
	f.Close()
	args := []string{"acp", "--log-file", f.Name()}
	if home, err := agHome(); err != nil {
		log.Printf("antigravity: without the check of commands: %v", err)
	} else if home != "" {
		args = append(args, "--gemini-dir", home)
	}
	if readOnly {
		if bin, args, err = guarded(dir, bin, args); err != nil {
			return nil, err
		}
	}
	p := &agProc{cmd: exec.Command(bin, args...), out: &tailBuffer{}, logPath: f.Name(), gone: make(chan struct{}), calls: map[int]chan cxLine{}}
	p.more = sync.NewCond(&p.mu)
	p.cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // as Codex
	p.cmd.Dir, p.cmd.Env, p.cmd.Stderr = dir, env, p.out
	if p.stdin, err = p.cmd.StdinPipe(); err != nil {
		return nil, err
	}
	stdout, err := p.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := p.cmd.Start(); err != nil {
		return nil, fmt.Errorf("couldn't start Antigravity: %v", err)
	}
	p.leash = leash(p.cmd, endsWithInput)
	agUp.Add(1)
	go p.read(stdout)
	over := stopOn(quit, p.gone, p.stop)
	defer over()
	if err := p.call("initialize", map[string]any{"protocolVersion": 1,
		"clientInfo":         map[string]string{"name": "lunokod", "title": "Lunokod", "version": "1"},
		"clientCapabilities": map[string]any{"elicitation": map[string]any{"form": map[string]any{}}}}, nil); err != nil {
		p.stop()
		return nil, fmt.Errorf("Antigravity didn't start: %v", err)
	}
	return p, nil
}

func (p *agProc) write(m map[string]any) error {
	m["jsonrpc"] = "2.0"
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return p.in.put(p.stdin, append(data, '\n'), func(error) {
		if p.in.gaveUp() {
			p.stop()
		}
	})
}

func (p *agProc) number() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.next++
	return p.next
}

// begin asks for what takes long; the answer comes among the events, in its order.
func (p *agProc) begin(method string, params any) (int, error) {
	id := p.number()
	return id, p.write(map[string]any{"id": id, "method": method, "params": params})
}

// call asks and waits. A chat's lock may be held: answers come past the queue of events.
func (p *agProc) call(method string, params, out any) error {
	id, ch := p.number(), make(chan cxLine, 1)
	p.mu.Lock()
	p.calls[id] = ch
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		delete(p.calls, id)
		p.mu.Unlock()
	}()
	if err := p.write(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return err
	}
	select {
	case l := <-ch:
		if l.Error != nil {
			return *l.Error
		}
		if out != nil {
			return json.Unmarshal(l.Result, out)
		}
		return nil
	case <-p.gone:
		return fmt.Errorf("Antigravity stopped: %s", clip(lastLines(plainOutput(p.out.String()), 2), 300))
	case <-time.After(30 * time.Second):
		return errors.New("Antigravity didn't answer in 30 s")
	}
}

func (e cxError) Error() string { return e.Message }

func (p *agProc) read(stdout io.Reader) {
	r := bufio.NewReaderSize(stdout, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		var l cxLine
		if len(line) > 1 && json.Unmarshal(line, &l) == nil {
			p.mu.Lock()
			var id int
			if l.Method == "" {
				json.Unmarshal(l.ID, &id)
			}
			if ch := p.calls[id]; l.Method == "" && ch != nil {
				ch <- l
				delete(p.calls, id)
			} else {
				p.inbox = append(p.inbox, l)
				p.more.Signal()
			}
			p.mu.Unlock()
		}
		if err != nil {
			break
		}
	}
	err := p.cmd.Wait()
	p.leash.over()
	p.mu.Lock()
	if !p.stopped {
		log.Printf("antigravity: exited (%v): %s", err, clip(lastLines(plainOutput(p.out.String()), 4), 400))
	}
	p.stopped = true
	p.more.Signal()
	p.mu.Unlock()
	close(p.gone)
	agUp.Add(-1)
	os.Remove(p.logPath)
}

// handle takes the events one after another, for the chat.
func (p *agProc) handle(c *Chat) {
	for {
		p.mu.Lock()
		for len(p.inbox) == 0 && !p.stopped {
			p.more.Wait()
		}
		if len(p.inbox) == 0 {
			p.mu.Unlock()
			break
		}
		l := p.inbox[0]
		p.inbox = p.inbox[1:]
		p.mu.Unlock()
		c.agDispatch(p, l)
	}
	<-p.gone
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ag.p != p || c.down {
		return
	}
	c.ag = agChat{}
	if c.busy() && c.starting == nil {
		c.finishOpenItems("interrupted")
		c.markSent(len(c.queued))
		why := agDied
		if p.in.gaveUp() {
			why = "Antigravity didn't answer and was ended"
		}
		c.agOver(why, false)
	}
}

const agDied = "Antigravity stopped unexpectedly"

// stop ends it: it exits when its input ends, and its commands with it.
func (p *agProc) stop() {
	p.mu.Lock()
	p.stopped = true
	p.more.Signal()
	p.mu.Unlock()
	p.in.close(p.stdin)
	go func() {
		select {
		case <-p.gone:
		case <-time.After(p.in.patience()):
			endAgent(p.leash, p.cmd, p.gone)
		}
	}()
}

// ---- a chat's session ----

// agPrompt is what Antigravity is told beside what every engine is. Google's terms want no agent of another
// make in its place: these are only the rules of where it works.
const agPrompt = `You work in Lunokod: the user reads the chat in an app, often on a phone and away from the ` + computer + `.

- Before the first thing you do in a project, read the CLAUDE.md in its folder, if there is one: these are the project's instructions, and they hold for you too.
- Your commands run in a sandbox: the network and .git are closed there, and outside the project and the temporary folders little can be seen. For a command that needs more (git add, git commit, git push, anything over the network, installing, a build tool with a sandbox of its own, a browser, headless too, a service of the system with ` + serviceTool + `) set BypassSandbox at once instead of trying it without, for a whole step rather than each piece of it. An automatic review decides, not the user: don't ask for permission in words. What it doesn't let through the user sees as a card with Allow and Don't allow. An open way is no permission by itself: nothing paid, irreversible or public that the user didn't ask for.
- The ` + "`lunokod`" + ` commands (task, projects, handoff, topic, parallel) work inside the sandbox: run them as they are written, without BypassSandbox. Only ` + "`lunokod secret`" + ` needs BypassSandbox.
- Write a file's path in an answer as an ordinary Markdown link with the plain path: [main.go](/path/to/main.go).
- No Co-Authored-By or "Generated with" line for commits is given to you: add none, even where the project's notes speak of one.`

const agTaskPrompt = `You work in Lunokod on the user's tasks while they are away; the rules come with each task, and the user reads what came of it in an app, often on a phone. Follow those rules to the letter: the app hears of the task only through the lunokod commands. A task that isn't reported with ` + "`lunokod task done`" + ` or ` + "`lunokod task blocked`" + ` counts as not done, whatever you write in your messages.

- Before the first thing you do, read the CLAUDE.md in the project's folder, if there is one: these are the project's instructions, and they hold for you too.
- Your commands run in a sandbox: the network and .git are closed there, and outside the project and the temporary folders little can be seen. For a command that needs more (git add, git commit, git push, anything over the network, installing, a build tool with a sandbox of its own, a browser, headless too, a service of the system with ` + serviceTool + `) set BypassSandbox at once instead of trying it without, for a whole step rather than each piece of it. An automatic review decides. What it doesn't let through by itself the app puts to the user, with the buttons Allow and Deny, and a message tells you how to go on meanwhile. Don't look for a way around it, and don't ask for permission in words.
- ` + "`lunokod task`" + ` works inside the sandbox: run it without BypassSandbox, as the rules show it, a report through a quoted heredoc. ` + "`lunokod secret`" + ` and ` + "`lunokod use`" + ` need BypassSandbox, and so do ` + "`lunokod make`" + ` and ` + "`lunokod heavy`" + `. What ` + "`lunokod task run`" + ` starts stays in the sandbox it was started in, for good: if that command needs more, set BypassSandbox on the whole ` + "`lunokod task run`" + `.
- An open way is no permission by itself: nothing paid, irreversible or public that the task doesn't ask for.
- No Co-Authored-By or "Generated with" line for commits is given to you: add none, even where the project's notes speak of one.`

// agReadOnlyPrompt: a sandbox can't start inside another, so in ours (guarded) each command that goes to its own
// fails with 71. Outside of it they're still in ours, and its review looks at each.
const agReadOnlyPrompt = "This task changes nothing in the project: its folder is closed for writing by the app, and that stays so whatever you run. Your own sandbox can't start inside that (sandbox_apply: Operation not permitted), so here set BypassSandbox on every command from the first one, the `lunokod` ones too. Scripts and trial files go to a temporary folder (in $LUNOKOD_TMP)."

// agInstructions go on top of Antigravity's own. They're given each time the session is opened, never when
// it's made: those it would keep for good, beside any later ones. So they can change at any time, and no
// notes about changes are needed. Caller holds c.mu.
func (c *Chat) agInstructions() string {
	parts := []string{agPrompt, secretsPrompt, c.foldersWords()}
	if c.isRoom() {
		parts[0] = agTaskPrompt
		if c.meta.ReadOnly {
			parts = append(parts, agReadOnlyPrompt)
		}
	} else {
		parts = append(parts, c.chatRules())
	}
	if !c.isRoom() { // a task's messages have none, its rules say
		parts = append(parts, repliesPrompt, c.askingRules())
	}
	parts = append(parts, "Always respond in "+answersIn+".")
	if rules, err := os.ReadFile(filepath.Join(homeDir, ".claude", "CLAUDE.md")); err == nil && len(rules) > 0 {
		parts = append(parts, "The user's own instructions for all projects:\n\n"+string(rules))
	}
	return paragraphs(parts...)
}

// agOpen has the chat's session open, in the folder the chat has now, with the model and the instructions of
// now: a new one, or its own again. Caller holds c.mu (openAgent).
func (c *Chat) agOpen(l *starting) (*agProc, error) {
	dir := c.projectDir()
	if err := folderReady(dir); err != nil {
		return nil, err
	}
	if err := c.agHoldAside(); err != nil { // before it starts: MCP servers start with the session
		return nil, err
	}
	p, fresh := c.ag.p, false
	if p == nil {
		readOnly, own := c.isRoom() && c.meta.ReadOnly, c.localEnv()
		if err := c.beside(l, func() (err error) {
			os.MkdirAll(agMailDir(), 0o700)
			p, err = agStart(dir, append(cleanEnv(), append(own, bothNames([]string{"LUNOKOD_MAIL=" + agMailDir()})...)...), readOnly, l.called())
			return err
		}); err != nil {
			if p != nil { // it was called off
				p.stop()
			}
			return nil, err
		}
		fresh = true
		c.ag = agChat{p: p, readOnly: c.meta.ReadOnly, copy: c.meta.Copy, asks: map[string]agAsk{}, remind: c.ag.remind}
	}
	call := func(method string, params, out any) error {
		return c.beside(l, func() error { return p.call(method, params, out) })
	}
	fail := func(what string, err error) (*agProc, error) {
		if err == errCalledOff { // it's closed, and may be open anew
			return nil, err
		}
		if fresh {
			c.agClose()
		}
		if text := agError(err); text != err.Error() {
			return nil, errors.New(text)
		}
		return nil, fmt.Errorf("%s: %v", what, err)
	}
	place := func(more map[string]any) map[string]any {
		m := map[string]any{"cwd": dir, "mcpServers": []any{}}
		for k, v := range more {
			m[k] = v
		}
		return m
	}
	const cantStart, cantGoOn = "Couldn't start the Antigravity session", "Couldn't go on with the Antigravity session"
	open := fresh
	for c.meta.Session == "" || open || (c.agInstructions() != c.ag.told && c.ag.turn == 0) {
		made := c.meta.Session == ""
		if made {
			var r struct {
				ID string `json:"sessionId"`
			}
			if err := call("session/new", place(nil), &r); err != nil {
				return fail(cantStart, err)
			}
			if c.meta.Session = r.ID; r.ID == "" {
				return fail(cantStart, errors.New("no session"))
			}
			c.forgets()
			c.meta.Started = false
		}
		if made || !open { // loaded without them, or with the old ones
			if err := call("session/close", map[string]any{"sessionId": c.meta.Session}, nil); err != nil {
				return fail(cantStart, err)
			}
		}
		text := c.agInstructions()
		var e cxError
		err := call("session/resume", place(map[string]any{"sessionId": c.meta.Session,
			"_meta": map[string]any{"antigravity": map[string]any{"systemPrompt": map[string]any{"append": text}}}}), nil)
		if errors.As(err, &e) && (e.Code == -32002 || strings.Contains(e.Message, "Session not found")) && !made {
			// Antigravity has lost it: a new one, which gets the conversation as after a switch.
			log.Printf("chat %s: antigravity: %v", c.meta.ID[:8], err)
			c.sessionLost("Antigravity")
			continue
		} else if err != nil {
			return fail(cantGoOn, err)
		}
		c.ag.told, c.ag.model, open = text, "", false
		c.meta.PromptRev, c.meta.Told = promptRev, cxTold
		if err := call("session/set_mode", map[string]any{"sessionId": c.meta.Session, "modeId": "auto"}, nil); err != nil {
			return fail(cantStart, err)
		}
		c.scheduleSave()
	}
	if c.ag.model != c.meta.Model {
		if err := call("session/set_model", map[string]any{"sessionId": c.meta.Session, "modelId": strings.TrimPrefix(c.meta.Model, agPrefix)}, nil); err != nil {
			return fail("Couldn't switch the model", err)
		}
		c.ag.model = c.meta.Model
	}
	c.meta.ModelID = strings.TrimPrefix(c.meta.Model, agPrefix)
	if fresh { // only now: what it says is of an open session
		go p.handle(c)
		go c.agWatch(p)
		go c.agAgentsWatch(p)
	}
	return p, nil
}

// agClose lets go of the chat's session: it stops, with what it runs. It's opened again with the next
// message, in the folder the chat has then. Caller holds c.mu.
func (c *Chat) agClose() {
	if p := c.ag.p; p != nil {
		c.ag = agChat{remind: c.ag.remind}
		p.stop()
	}
}

func agText(s string) map[string]any { return map[string]any{"type": "text", "text": s} }

// agSend sends a message to the chat's session; into the turn that goes on, if one does. Caller holds c.mu.
func (c *Chat) agSend(itemID string, in messageIn, paths []string) (int, any) {
	command := strings.TrimSpace(in.Text) == "/compact"
	if command && c.busy() {
		return 409, coded(whyBusy, errBody("It's working: stop it first, then compact"))
	}
	session, was := c.toldBefore()
	if _, err := c.agOpen(nil); err != nil {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: err.Error(), State: "error"})
		return 500, errBody(err.Error())
	}
	var refs []FileRef
	for i, f := range in.Files {
		refs = append(refs, FileRef{Name: filepath.Base(paths[i]), Size: f.Size})
	}
	it := &Item{ID: itemID, Kind: "user", Text: in.Text, Files: refs, Secrets: in.secretIDs, From: in.From, Re: in.re, State: "sent", Member: in.Member}
	if c.busy() {
		it.State = "queued"
	}
	var blocks []map[string]any
	for _, im := range in.Images {
		mt := im.MediaType
		if mt == "" {
			mt = "image/jpeg"
		}
		blocks = append(blocks, map[string]any{"type": "image", "mimeType": mt, "data": im.Data})
		if im.Thumb != "" {
			it.Images = append(it.Images, im.Thumb)
		}
	}
	saveImages(c.meta.ID, itemID, in.Images)
	note, tasksTold := c.tasksNote()
	c.withRules(&in)
	if !command { // nothing may go before a command
		for _, s := range []string{c.meta.Handoff, note, in.note} {
			if s != "" {
				blocks = append(blocks, agText(s))
			}
		}
		if c.ag.remind != "" && in.rules == "" { // else they come with it
			blocks = append(blocks, agText("<lunokod-note>\n"+c.ag.remind+"\n</lunokod-note>"))
		}
		c.ag.remind, c.toldAs = "", nil
		if len(paths) > 0 {
			blocks = append(blocks, agText(filesNote(paths, in.Files)))
		}
		if len(in.secretIDs) > 0 {
			blocks = append(blocks, agText(secretsNote(in.secretIDs)))
		}
		for _, s := range []string{c.changedWord(session, was), c.movedWord(), c.meta.AfterCompact} {
			if s != "" {
				blocks = append(blocks, agText(s))
			}
		}
	}
	if strings.TrimSpace(in.Text) != "" {
		blocks = append(blocks, agText(in.Text))
	}
	c.putMessage(it, in.again)
	if err := c.agTurn(blocks); err != nil {
		cp := *it
		cp.State = "failed"
		c.put(&cp)
		return 500, errBody("couldn't reach Antigravity: " + err.Error())
	}
	if it.State == "queued" {
		c.queued = append(c.queued, itemID)
	}
	if !command {
		c.meta.Handoff, c.meta.AfterCompact, c.meta.MovedFrom, c.meta.TasksTold = "", "", "", tasksTold
		c.gaveRules(in, itemID)
	}
	c.ag.compacts = command
	c.meta.Started = true
	c.meta.Updated, c.lastUse = time.Now(), time.Now()
	if !c.busy() {
		c.startTurnIfIdle()
		c.setStatus("thinking", "")
		if command {
			c.setStatus("working", compactingWord)
		}
	}
	c.emitState()
	c.emitMeta()
	return 200, map[string]any{"ok": true, "id": itemID}
}

// agTurn starts a turn, or adds to the one that goes on: then the earlier prompt is answered at once, and
// this one's answer ends the turn. Caller holds c.mu.
func (c *Chat) agTurn(blocks []map[string]any) error {
	if err := c.agHoldAside(); err != nil {
		return err
	}
	if text, _ := blocks[0]["text"].(string); text != "/compact" { // nothing may go before a command
		if note := c.agHeldNote(); note != "" {
			blocks = append([]map[string]any{agText(note)}, blocks...)
		}
	}
	id, err := c.ag.p.begin("session/prompt", map[string]any{"sessionId": c.meta.Session, "prompt": blocks})
	if err != nil {
		return err
	}
	if c.ag.turn == 0 {
		c.agLast = nil
		c.ag.stopping, c.ag.refused, c.ag.refusals, c.ag.forUser, c.ag.unreviewed, c.ag.compacts = false, "", 0, false, 0, false
	}
	c.ag.turn, c.ag.heard = id, time.Now()
	return nil
}

// agInterrupt: Stop; its commands end too. Caller holds c.mu.
func (c *Chat) agInterrupt() {
	p := c.ag.p
	if p == nil || c.ag.turn == 0 {
		return
	}
	c.ag.stopping = true
	for req, a := range c.ag.asks {
		p.write(map[string]any{"id": a.id, "result": a.cancelled()})
		delete(c.ag.asks, req)
	}
	if err := p.write(map[string]any{"method": "session/cancel", "params": map[string]any{"sessionId": c.meta.Session}}); err != nil {
		log.Printf("chat %s: antigravity: interrupt: %v", c.meta.ID[:8], err)
	}
}

// reapAntigravity ends the ones nobody has used for a while. Caller holds c.mu.
func (c *Chat) reapAntigravity() {
	if c.ag.p != nil && !c.busy() && time.Since(c.lastUse) > c.idleAfter(agIdle) {
		log.Printf("chat %s: idle, stopping antigravity", c.meta.ID[:8])
		c.agClose()
	}
}

var agTryRe = regexp.MustCompile(`attempt \d+ failed \((.*)`)

// agWatch tells the user when it's Google that keeps them waiting: Antigravity tries again by itself, for
// minutes when the servers are full, and says so only in its log.
func (c *Chat) agWatch(p *agProc) {
	var at int64
	why, since := "", time.Time{} // the last try that failed, till something is heard after it
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-p.gone:
			return
		case <-t.C:
		}
		f, err := os.Open(p.logPath)
		if err != nil {
			return
		}
		f.Seek(at, io.SeekStart)
		data, _ := io.ReadAll(io.LimitReader(f, 4<<20))
		f.Close()
		at += int64(len(data))
		if m := agTryRe.FindAllSubmatch(data, -1); len(m) > 0 {
			why, since = string(m[len(m)-1][1]), time.Now()
		}
		if why == "" {
			continue
		}
		c.mu.Lock()
		if c.ag.turn == 0 || c.ag.heard.After(since) { // it went on
			why = ""
		} else if c.ag.p == p && len(c.asks) == 0 && time.Since(c.ag.heard) > 2*time.Second {
			what := titled{"Google doesn't answer, trying again", "Google не отвечает, пробую ещё раз"}
			if strings.Contains(why, "No capacity") || strings.Contains(why, "503") {
				what = titled{"Google's servers are full, trying again", "Серверы Google перегружены, пробую ещё раз"}
			}
			c.ag.waiting = true
			c.setActivity("thinking", what)
		}
		c.mu.Unlock()
	}
}

// ---- models and limits ----

var (
	agMu         sync.Mutex
	agModelsList []modelInfo
	agLimitsNow  *codexLimits
	agDue        *time.Timer
)

// agHalted: what the last turn said the user has to see to (no login, Google has closed it to them). Its
// tasks wait till a turn goes through.
var agHalted atomic.Bool

func agModelsPath() string { return filepath.Join(stateDir, "antigravity-models.json") }
func agLimitsPath() string { return filepath.Join(stateDir, "antigravity-limits.json") }

// antigravityModels are the models of the account, as Antigravity lists them, each thinking level apart.
func antigravityModels() []modelInfo {
	agMu.Lock()
	defer agMu.Unlock()
	if agModelsList == nil {
		if data, err := os.ReadFile(agModelsPath()); err == nil {
			json.Unmarshal(data, &agModelsList)
		}
	}
	return agModelsList
}

// antigravityModel is the one it suggests, "" without Antigravity.
func antigravityModel() string {
	return suggested(engineAntigravity, antigravityModels())
}

// currentAntigravityLimits are in the shape of Codex's.
func currentAntigravityLimits() *codexLimits {
	agMu.Lock()
	defer agMu.Unlock()
	if agLimitsNow == nil {
		if data, err := os.ReadFile(agLimitsPath()); err == nil {
			json.Unmarshal(data, &agLimitsNow)
		}
	}
	return agLimitsNow
}

func agRun(args ...string) ([]byte, error) {
	bin := agyBin()
	if bin == "" {
		return nil, errors.New("Antigravity isn't installed on this " + computer)
	}
	ctx, done := context.WithTimeout(context.Background(), 30*time.Second)
	defer done()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir, cmd.Env = os.TempDir(), cleanEnv()
	out, err := cmd.Output()
	var e *exec.ExitError
	if errors.As(err, &e) && len(e.Stderr) > 0 { // why, in its words
		return out, errors.New(clip(oneLine(string(e.Stderr)), 200))
	}
	return out, err
}

// agAskOnce is one question without a chat. Till 1.6.6 it was asked with --json, which only `agy usage` has: it never answered.
func agAskOnce(model, text string) ([]byte, error) {
	return agRun("--output-format", "json", "--model", strings.TrimPrefix(model, agPrefix), "--mode", "plan", "-p", text)
}

// parseAgyModels reads `agy models`: "gemini-helium-high	Gemini Helium (High)", a line each.
func parseAgyModels(out string) []modelInfo {
	var ms []modelInfo
	for _, l := range strings.Split(out, "\n") {
		if id, name, ok := strings.Cut(strings.TrimSpace(l), "\t"); ok && id != "" && name != "" && !strings.Contains(id, " ") {
			ms = append(ms, modelInfo{Value: agPrefix + id, Resolved: id, Name: strings.TrimSpace(name), Engine: engineAntigravity})
		}
	}
	return ms
}

// Antigravity counts Gemini's models and the others it has (Claude, GPT) apart, each with limits of its own.
const (
	agGemini = "gemini"
	agOthers = "others"
)

func agGroup(model string) string {
	if model == "" || strings.HasPrefix(strings.TrimPrefix(model, agPrefix), "gemini") {
		return agGemini
	}
	return agOthers
}

// agWindows are the limits the model goes by.
func agWindows(model string) (ws []codexWindow) {
	if l := currentAntigravityLimits(); l != nil {
		for _, w := range l.Windows {
			if cmp.Or(w.Group, agGemini) == agGroup(model) {
				ws = append(ws, w)
			}
		}
	}
	return ws
}

// agRoom: there's plenty left of the model's limits.
func agRoom(model string) bool {
	ws := agWindows(model)
	return len(ws) > 0 && !slices.ContainsFunc(ws, func(w codexWindow) bool {
		return w.Used > 0.9 && time.Unix(w.Resets, 0).After(time.Now())
	})
}

// parseAgyUsage reads `agy usage --json`; asking takes nothing of the limits. Gemini's come first, the shorter
// window before the longer.
func parseAgyUsage(data []byte) *codexLimits {
	var r struct {
		Command struct {
			Data struct {
				Groups []struct {
					Name    string `json:"name"`
					Buckets []struct {
						ID     string    `json:"id"`
						Window string    `json:"window"`
						Left   *float64  `json:"remaining_fraction"`
						Resets time.Time `json:"reset_time"`
					} `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if json.Unmarshal(data, &r) != nil {
		return nil
	}
	l := &codexLimits{At: time.Now().Unix()}
	for _, g := range r.Command.Data.Groups {
		for _, b := range g.Buckets {
			if b.Left == nil {
				continue
			}
			w := codexWindow{Used: min(1, max(0, 1-*b.Left)), Minutes: 7 * 24 * 60, Group: agOthers}
			if strings.HasPrefix(b.ID, "gemini") || strings.HasPrefix(g.Name, "Gemini") {
				w.Group = agGemini
			}
			switch name := strings.ToLower(b.Window); { // the free plan has the week alone, the paid ones 5 hours too
			case strings.Contains(name, "hour"), strings.HasSuffix(name, "h"):
				w.Minutes = 5 * 60
			case strings.Contains(name, "da"):
				w.Minutes = 24 * 60
			case strings.Contains(name, "month"):
				w.Minutes = 30 * 24 * 60
			}
			if !b.Resets.IsZero() {
				w.Resets = b.Resets.Unix()
			}
			l.Windows = append(l.Windows, w)
		}
	}
	if len(l.Windows) == 0 {
		return nil
	}
	slices.SortStableFunc(l.Windows, func(a, b codexWindow) int {
		return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(a.Minutes, b.Minutes))
	})
	return l
}

func askAntigravityLimits() error {
	out, err := agRun("usage", "--json")
	if err != nil {
		return fmt.Errorf("limits: %v", err)
	}
	l := parseAgyUsage(out)
	if l == nil {
		return fmt.Errorf("limits: %s", clip(oneLine(string(out)), 160))
	}
	recordLimits("Antigravity", l.Plan, l.Windows)
	was := currentAntigravityLimits()
	agMu.Lock()
	agLimitsNow = l
	agMu.Unlock()
	data, _ := json.Marshal(l)
	os.WriteFile(agLimitsPath(), data, 0o600)
	if was == nil || string(mustJSON(was.Windows)) != string(mustJSON(l.Windows)) {
		go listChanged()
	}
	return nil
}

// Tests put it off: it came in the middle of another one, in a synctest bubble, which ends them all.
var agLimitsAfter = 5 * time.Second

// agLimitsSoon asks a little after a turn, once for several.
func agLimitsSoon() {
	agMu.Lock()
	defer agMu.Unlock()
	if agDue != nil {
		agDue.Stop()
	}
	agDue = time.AfterFunc(agLimitsAfter, func() {
		if err := askAntigravityLimits(); err != nil {
			log.Printf("antigravity: %v", err)
		}
	})
}

// refreshAntigravity asks for the account's models and limits: a plan bought or ended changes both, and nobody
// tells us of it.
func refreshAntigravity() error {
	if agyBin() == "" {
		return nil
	}
	out, err := agRun("models")
	if err != nil {
		return fmt.Errorf("models: %v", err)
	}
	if ms := parseAgyModels(string(out)); len(ms) > 0 {
		was := antigravityModels()
		agMu.Lock()
		agModelsList = ms
		agMu.Unlock()
		data, _ := json.MarshalIndent(ms, "", "  ")
		os.WriteFile(agModelsPath(), data, 0o644)
		if string(mustJSON(was)) != string(mustJSON(ms)) {
			go listChanged() // the app asks for the models anew (modelsRev)
		}
	}
	return askAntigravityLimits()
}

// ---- what went wrong ----

const (
	agSignedOut     = "Antigravity is signed out: run `agy` in a terminal on the " + computer + " and sign in, then send the message again"
	agTaskSignedOut = "Antigravity is signed out: run `agy` in a terminal on the " + computer + " and sign in, and the task goes on by itself"
	agLimitText     = "The Antigravity limit is used up"
	agClosedText    = "Google has closed Antigravity to this account. Nothing more is sent there by itself. Its words: "
)

var (
	agLoginRe  = regexp.MustCompile(`(?i)please sign in|authentication required|not (signed|logged) in|unauthenticated`)
	agClosedRe = regexp.MustCompile(`(?i)terms of service|violat|suspended|(account|access|service).{0,40}(disabled|blocked|banned|terminated)`)
	agLimitRe  = regexp.MustCompile(`(?i)quota|resource_exhausted|rate limit|limit (reached|exceeded)`)
)

// agError is an error of Antigravity's as the user is told of it.
func agError(err error) string {
	var e cxError
	text := err.Error()
	switch {
	case agClosedRe.MatchString(text):
		return agClosedText + clip(oneLine(text), 400)
	case errors.As(err, &e) && e.Code == -32000, agLoginRe.MatchString(text):
		return agSignedOut
	case agLimitRe.MatchString(text):
		return agLimitText
	}
	return text
}
