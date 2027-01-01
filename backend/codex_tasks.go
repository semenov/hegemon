package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// Tasks done by Codex (the user, Dec 24: the second step after its chats). A task says what does it
// (Todo.Model, or it goes by the chat's model); its conversation is a Codex chat then, and the queue, steps, reports and
// answers are the same. What differs, since nobody is there:
//   - What Codex's automatic reviewer turns down stays so: no card to allow it (codex_review.go). A task
//     that changes nothing can't ask at all: its sandbox has the project closed.
//   - Codex isn't woken by a command that outlives its turn, so we tell it (cxWake), in a project's chat too.
//   - Limits are each engine's own, and one that's used up doesn't hold the other's tasks (limitOf).

// Who does a task (the user, Dec 24: "the same model everywhere"): the chat's own model, whichever it is when the
// task starts, for money too if that's what the chat is on. Todo.Model is "" then. Another only when somebody named it:
// a word in the chat, or "Who does it" on the task's page. Nothing goes over to another agent or model by itself.

// claudeNamed is Todo.Model of a task that Claude was named for: on the chat's model, if that's one of Claude's.
const claudeNamed = "default"

// modelFor is the model that does the task. Caller holds c.mu.
func (c *Chat) modelFor(t Todo) string {
	model, _ := c.doer(t)
	return model
}

// doer is the model that does the task and the level it thinks at, both the chat's or both the task's own
// ("" is the model's usual level). Caller holds c.mu.
func (c *Chat) doer(t Todo) (model, effort string) {
	if t.Running { // on what it began with, whatever the chat is on by now
		if r := getChat(t.Room); r != nil {
			does := seen(r, "doer", func() [2]string { return [2]string{r.meta.Model, r.meta.Effort} })
			return does[0], does[1]
		}
	}
	switch {
	case t.Model == claudeNamed && c.meta.Engine != "":
		if model = claudeModel(); t.Effort == "" && model == settings().Model {
			_, effort = leveled(model, settings().Effort)
			return model, effort
		}
		return model, t.Effort
	case t.Model == "", t.Model == claudeNamed && t.Effort == "":
		return c.meta.Model, c.meta.Effort
	case t.Model == claudeNamed:
		return c.meta.Model, t.Effort
	}
	return t.Model, t.Effort
}

// withDoer is the task as others see it: with the model that does it, and whether that was named for it. Not to be
// saved. Caller holds c.mu.
func (c *Chat) withDoer(t Todo) Todo {
	t = c.withContinued(t)
	if t.Done == 0 {
		t.Chosen = t.Model != ""
		t.Model, t.Effort = c.doer(t)
		t = c.foreseen(t)
	}
	return t
}

// onceMore is Todo.Model for what goes on where a finished task ended: with who did that. "" there is Claude
// (finishTask). With it the task's own level. Caller holds c.mu.
func (c *Chat) onceMore(done Todo) (model, effort string) {
	switch {
	case done.Model == "" && c.meta.Engine != "":
		return claudeNamed, done.Effort
	case done.Model == c.meta.Model, done.Model == "":
		return "", ""
	}
	return leveled(done.Model, done.Effort)
}

// by names what does the task, as withDoer gives it.
func (t Todo) by() string { return agentName(engineOf(t.Model)) }

func agentName(engine string) string {
	switch engine {
	case engineCodex:
		return "Codex"
	case engineOpenCode:
		return "OpenCode"
	case engineAntigravity:
		return "Antigravity"
	}
	return "Claude"
}

// codexModel is the one Codex suggests, "" without Codex.
func codexModel() string {
	return suggested(engineCodex, codexModels())
}

// limitOf: the limit the model goes by is used up, until when. Codex goes on over its limit on paid credits
// where there are any, so there too a used-up window is the end. Tasks stop a little before it (taskLimit, spare.go).
func limitOf(model string) (time.Time, bool) {
	if engineOf(model) == "" {
		return limitHit()
	}
	var until time.Time
	for _, w := range limitWindows(model) {
		if t := time.Unix(w.Resets, 0); w.Used >= 1 && t.After(time.Now()) && t.After(until) {
			until = t
		}
	}
	return until, !until.IsZero()
}

// payer is what the model's limit is counted in, its engine but for Antigravity, whose Gemini and others have
// a limit each.
func payer(model string) string {
	if engine := engineOf(model); engine != engineAntigravity {
		return engine
	}
	return engineAntigravity + "/" + agGroup(model)
}

// cxNoLogin: the last Codex turn failed for want of a login. Its tasks wait, except one the user starts.
var cxNoLogin atomic.Bool

const cxTaskSignedOut = "Codex is signed out: run `codex login` in a terminal on the " + computer + ", and the task goes on by itself"

const claudeTaskSignedOut = "Claude is signed out: run `claude auth login` in a terminal on the " + computer + ", and the task goes on by itself"

const goTaskSignedOut = "OpenCode Go isn't connected on the " + computer + ": run `opencode auth login` in a terminal there, and the task goes on by itself"

// noUseTrying: the turn's error stays until the user does something about it: what to tell them.
func noUseTrying(failed string) string {
	if strings.HasPrefix(failed, agClosedText) {
		return failed
	}
	switch failed {
	case claudeSignedOut:
		return claudeTaskSignedOut
	case cxSignedOut:
		return cxTaskSignedOut
	case agSignedOut:
		return agTaskSignedOut
	case goSignedOut:
		return goTaskSignedOut
	case goNoModel:
		return goNoModel
	case goNoPlan:
		return goNoPlan
	}
	return ""
}

// canRun: the task's engine has a login and enough left of its limit. Caller holds c.mu.
func (c *Chat) canRun(t Todo) bool {
	model := c.modelFor(t)
	if _, hit := taskLimit(model); hit || !c.inPace(t) {
		return false
	}
	switch engine := engineOf(model); {
	case engine == engineOpenCode:
		return currentGo() != nil
	case engine == engineCodex:
		return !cxNoLogin.Load()
	case engine == engineAntigravity:
		return !agHalted.Load()
	}
	return !claudeNoLogin.Load()
}

// givesWay: the task waits for its engine's limit, and one on another limit could go in its place.
// Caller holds c.mu.
func (c *Chat) givesWay(j Job) bool {
	i := c.todoAt(j.Task)
	if i < 0 || j.Until <= time.Now().UnixMilli() {
		return false
	}
	mine := c.modelFor(c.todos[i])
	if _, hit := taskLimit(mine); !hit {
		return false
	}
	other := func(t Todo) bool { return c.canRun(t) && payer(c.modelFor(t)) != payer(mine) }
	if f := c.inFolder(); f != nil && f.ID == j.Task && slices.ContainsFunc(c.todos, func(t Todo) bool { return t.toMerge() && t.Auto && other(t) }) {
		return true // it keeps finished ones from being merged
	}
	next := c.pick(j.Aside, other)
	return next >= 0
}

// ---- its thread ----

const cxTaskPrompt = `You work in Lunokod on the user's tasks while they are away; the rules come with each task, and the user reads what came of it in an app, often on a phone.

Your commands run in a sandbox: they read everywhere, write in the project's folder, temporary folders and the build tools' caches, and the network is open: download packages and call services as the task needs, without asking. .git is closed for writing. For a command that needs more (git add, git commit, git push and all else that changes .git, installing outside the project), ask for approval at once instead of trying it without, for a whole step rather than each piece of it, and say in the justification what it's for and why the task needs it. ` + cxOutside + ` An automatic reviewer decides, not the user. If it says no, do it in a safer way or leave it out; don't look for a way around the refusal. If the task can't go on without it, report the task as blocked and say what was refused. In a task that changes nothing in the project there's nothing to ask for: what the sandbox doesn't allow can't be done.

An open network is no permission by itself: nothing paid, irreversible or public that the task doesn't ask for, as its rules say.

The lunokod commands (lunokod task, lunokod secret, lunokod use itself) work inside the sandbox: run them as they are, without asking; lunokod make -- <command> and lunokod heavy -- <command> need what the command in them needs. What lunokod task run starts stays in the sandbox too, for good: if that command needs more than the sandbox gives, ask for approval of the whole lunokod task run, and for the three kinds above write lunokod task run ... -- lunokod outside -- <command>.

Don't end your turn while a command you need still runs: wait for it. If one goes on after your turn all the same, the app tells you when it ends.`

// cxCaches are where build tools keep what they've made: without them every build would need a review.
func cxCaches() []string {
	var out []string
	for _, p := range append(slices.Clone(buildCaches), ".cache", "go/pkg", ".npm", ".cargo/registry") {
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

const cxWorkProfile, cxReadProfile = "lunokod-work", "lunokod-read"

// cxAccess is what the thread's sandbox lets it do: write in the project and where tools need to, or, for a task that changes
// nothing, not in the project. A profile of ours for both: Codex's "workspace-write" can't close a file for reading, and with the
// network open a thread could have sent the computer's keys anywhere. Caller holds c.mu.
func (c *Chat) cxAccess(p, cfg map[string]any) {
	// `lunokod secret` names the user's secrets there; the other commands may ask the server by mail.
	ownFolder(longDir()) // a long command's output (long.go)
	files := map[string]string{realPath(secretsDir()): "write", realPath(mailDir()): "write", realPath(longDir()): "write"}
	for _, d := range cxCaches() {
		files[d] = "write"
	}
	ownFolder(outsideDir())
	files[realPath(outsideDir())] = "read" // open for writing only to an approved command: that's how one is told (outside.go)
	name, from := cxWorkProfile, ":workspace"
	if c.isRoom() && c.meta.ReadOnly {
		name, from = cxReadProfile, ":read-only"
		files[":tmpdir"], files["/tmp"] = "write", "write"
		// Named, as the project may itself be in one of those: the narrower rule wins.
		files[realPath(c.projectDir())], files[realPath(copiesRoot())] = "read", "read"
		p["approvalPolicy"] = "never"
	} else {
		files[realPath(locksDir())] = "write"
	}
	os.MkdirAll(appKeys(), 0o700) // bubblewrap would put a file in the place of a folder that isn't there
	for _, f := range keyFiles() {
		files[f] = "deny"
	}
	cfg["permissions"] = map[string]any{name: map[string]any{
		"extends": from, "filesystem": files, "network": map[string]any{"enabled": true}}} // the network as Claude has it (the user, Dec 24: first for tasks, then for chats too)
	// Not by thread/start's own "permissions": Codex 0.180.0 then fails its first requests, the reviewer's too, with "failed to load
	// workspace requirements: invalid input parameter", some of them past all its retries (seen Dec 25).
	cfg["default_permissions"] = name
}

// cxReadBrowser is readBrowser for Codex, which can't ask there: all in one process Chromium needs none of what the sandbox closes.
const cxReadBrowser = `To look at a page or take a screenshot of it: a browser doesn't start here as usual, but Chromium's headless shell does (the one Playwright takes for headless chromium) with the arguments --no-sandbox --single-process. One page per launch: go on in the same page, closing it ends the browser. Chrome itself and WebKit don't start.`

// cxRules is a task's rules for Codex: they're written for Claude Code, which a background command wakes, and
// which writes to .git without asking: gone on after a wait, GPT-6 Luna took the sandbox's refusal for the end of it (Dec 25).
func cxRules(rules string) string {
	rules = strings.ReplaceAll(rules, readBrowser, cxReadBrowser)
	return strings.ReplaceAll(rules, "they wake you when they end.", "don't end your turn while one you need still runs. Where git is refused (index.lock, \"Operation not permitted\"), nothing is broken: the sandbox closes .git, so ask for approval in the same call, each time.")
}

// cxWake tells Codex that a command or a subagent left running has ended: nothing else would, and a task would stand
// until it's asked how it goes. No lock held.
func (c *Chat) cxWake(what, name, status, outIs, out string) {
	command := what == "A command"
	what = fmt.Sprintf("%s you left running has ended (%s): %s\n%s:\n%s", what, status, name, outIs, out)
	ended := "<lunokod-note>\nThis message is from the app. " + what + "\n"
	c.mu.Lock()
	of, task := getChat(c.meta.Of), c.meta.Task
	if !c.isRoom() {
		c.cxTell(ended + "Go on with what waited for it, or tell the user in a few words how it ended.\n</lunokod-note>")
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	if of == nil {
		return
	}
	of.mu.Lock()
	j, on := of.auto().job(task)
	on = on && j.Report == "" && !of.opening[task]
	if on && j.Spare && !j.Own && j.Until > time.Now().UnixMilli() { // woken by each, it began the next step in the pause every time
		of.setJob(j.Task, func(j *Job) { j.Ended = headTail(strings.TrimSpace(j.Ended+"\n\n"+what), 6000) })
		on = false
	}
	of.mu.Unlock()
	if !on || restarting.Load() {
		return
	}
	note := ended + "Go on with the task; it still ends with `lunokod task done` or `lunokod task blocked`.\n</lunokod-note>"
	if status, resp := c.send(messageIn{Text: map[bool]string{true: "The background command has ended.", false: "The subagent has ended."}[command], From: fromTasks, note: note}); status != 200 {
		log.Printf("chat %s: codex: couldn't tell of a command's end: %v", c.meta.ID[:8], resp)
	}
}

// cxTell has Codex take a word of ours in a project's chat, with no message of the user's shown for it: a
// turn starts, or the one going hears it. Caller holds c.mu.
func (c *Chat) cxTell(note string) {
	if c.compacting != nil || c.starting != nil {
		c.heldWords = append(c.heldWords, note)
		return
	}
	if restarting.Load() || c.cx.srv == nil || c.meta.Session == "" {
		return
	}
	if err := c.cxTurn([]map[string]any{cxText(note)}, map[string]any{}); err != nil {
		log.Printf("chat %s: codex: couldn't tell of a command's end: %v", c.meta.ID[:8], err)
		return
	}
	c.meta.Updated, c.lastUse = time.Now(), time.Now()
	if !c.busy() {
		c.startTurnIfIdle()
		c.setStatus("thinking", "")
	}
}

// ---- lunokod's commands from inside Codex's sandbox ----

// The sandbox lets nothing connect to our socket while the network is closed, so there the question goes
// as a file in a folder open to it, and the answer comes the same way.
func mailDir() string { return filepath.Join(stateDir, "mail") }

const mailWait = time.Minute

func askByMail(dir string, r localRequest) (a localReply, err error) {
	if err := ownFolder(dir); err != nil { // else whoever made it reads this, and answers
		return a, err
	}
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

// A mailbox is such a folder. What's in the sandbox writes there too, and can put links or whole folders in place of ours, so all
// goes by the folder as it was opened and never out of it: an answer written by its path went wherever a link led, outside the
// sandbox (the audit, Dec 25).
type mailbox struct {
	dir  func() string
	root *os.Root
	at   time.Time // when the folder last changed, as it was listed
}

// same: nothing was put there or taken since it was listed. It's asked ten times a second, and listing the folder costs ten times this.
// A change right after the listing may have the same time where the disk's clock is coarse, so a fresh one doesn't count yet.
func (b *mailbox) same() bool {
	st, err := b.root.Stat(".")
	if err != nil {
		return false
	}
	was := b.at
	b.at = st.ModTime()
	return was.Equal(b.at) && time.Since(b.at) > time.Second
}

// open has the folder itself open, made anew if it's gone: /tmp gets cleaned.
func (b *mailbox) open() error {
	dir := b.dir()
	at, err := os.Lstat(dir)
	if err == nil && b.root != nil {
		if had, e := b.root.Stat("."); e == nil && os.SameFile(at, had) {
			return nil
		}
	}
	if b.root != nil {
		b.root.Close()
		b.root = nil
	}
	if err := ownFolder(dir); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	at, err = os.Lstat(dir)
	if had, e := root.Stat("."); err != nil || e != nil || !os.SameFile(at, had) {
		root.Close()
		return errors.New(dir + " was changed for another")
	}
	b.root = root
	return nil
}

// names are the letters there that end in one of these.
func (b *mailbox) names(ends ...string) []string {
	d, err := b.root.Open(".")
	if err != nil {
		return nil
	}
	defer d.Close()
	list, _ := d.Readdirnames(-1)
	return slices.DeleteFunc(list, func(n string) bool {
		return !strings.HasPrefix(n, "ask-") || !slices.ContainsFunc(ends, func(end string) bool { return strings.HasSuffix(n, end) })
	})
}

// serveMail answers them while Codex or Antigravity runs: nothing else asks this way. The server's goes on for good, a test's ends
// with the test (mailFor).
func serveMail(ctx context.Context) {
	os.MkdirAll(stateDir, 0o755)
	boxes := []*mailbox{{dir: mailDir}, {dir: agMailDir}}
	said := map[*mailbox]string{}
	open := func(b *mailbox) bool {
		err := b.open()
		if err != nil && said[b] != err.Error() {
			said[b] = err.Error()
			log.Printf("mail: %v", err)
		}
		return err == nil
	}
	for _, b := range boxes {
		if open(b) {
			for _, n := range b.names("") { // the last server's
				b.root.Remove(n)
			}
		}
	}
	pause := func(d time.Duration) bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(d):
			return true
		}
	}
	for pause(100 * time.Millisecond) {
		if cxRunning() == nil && agUp.Load() == 0 && len(linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.Run.How == "" })) == 0 { // those may log steps
			if !pause(time.Second) {
				return
			}
			continue
		}
		for _, b := range boxes {
			if open(b) && !b.same() {
				for _, n := range b.names(".ask") {
					readMail(b.root, strings.TrimSuffix(n, ".ask"))
				}
			}
		}
	}
}

func readMail(box *os.Root, name string) {
	data, err := readLetter(box, name+".ask")
	box.Remove(name + ".ask")
	var r localRequest
	if err == nil {
		err = json.Unmarshal(data, &r)
	}
	if err != nil {
		log.Printf("mail: %v", err)
		return
	}
	if r.Cmd == "send" && r.Chat == "" { // only agents write so
		r.Chat = "mail"
	}
	go func() {
		if data, err := json.Marshal(answerLocal(r)); err == nil {
			err = writeLetter(box, name+".answer", data)
			if err != nil {
				log.Printf("mail: %v", err)
			}
		}
		time.AfterFunc(2*mailWait, func() { box.Remove(name + ".answer") }) // nobody waited for it
	}()
}

const maxLetter = 1 << 20

func readLetter(box *os.Root, name string) ([]byte, error) {
	if st, err := box.Lstat(name); err != nil || !st.Mode().IsRegular() {
		return nil, cmp.Or(err, errors.New("not a plain file"))
	}
	f, err := box.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0) // a pipe put there meanwhile must not hold us
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() || st.Size() > maxLetter {
		return nil, cmp.Or(err, errors.New("not a plain file, or too big"))
	}
	return io.ReadAll(io.LimitReader(f, maxLetter))
}

// writeLetter puts the answer in place whole: a new file under a name nobody knows, then its real name, over whatever has that.
func writeLetter(box *os.Root, name string, data []byte) error {
	part := name + "." + rand.Text() + ".part"
	f, err := box.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err = cmp.Or(err, f.Close()); err == nil {
		err = box.Rename(part, name)
	}
	if err != nil {
		box.Remove(part)
	}
	return err
}

// askLocal asks the server, over the socket, or by mail where a sandbox is in between.
func askLocal(r localRequest) (a localReply, err error) {
	conn, err := net.Dial("unix", envOr("LUNOKOD_SOCKET", socketPath()))
	if err != nil {
		if dir := os.Getenv("LUNOKOD_MAIL"); dir != "" && errors.Is(err, os.ErrPermission) {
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
