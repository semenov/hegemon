package main

import (
	"crypto/sha256"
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
	"time"
)

// Chats that keep to their project (the user asked, Dec 22: a chat drifted into another project's
// work without them noticing, and they had to choose between a compact and a reset themselves).
// Claude is told (focusPrompt) to offer, with quick replies, to move work that belongs elsewhere to
// that project's chat, and, in a long chat, to start fresh for a new task. After the user's tap it
// runs `hegemon handoff` or `hegemon fresh` with a summary; the command reaches the server through
// a socket in the state folder, and knows its chat from the environment (ensureProc).

const focusPrompt = `Each chat in Hegemon belongs to one project (its folder), and the user wants it to stay on that project: they drift into other work without noticing.

Work for another project. When the user asks for something that belongs to another project, or to none, and it takes real work (research, building, a change in another folder), don't start on it: say in a sentence that it belongs elsewhere and ask whether to move it, with quick replies such as "Move it to <project>" and "Do it here". ` + "`hegemon projects`" + ` lists the projects. Answer quick questions here without asking, and so work that serves this project even if it looks at another one. If the user chooses to stay, do it here and don't ask again about that matter. Once they agree to move it, run

hegemon handoff <project> <<'EOF'
<the task>
EOF

(or ` + "`hegemon handoff --new`" + ` for something that belongs to none of them: it makes a new project, named after the task, and its chat). The text goes to that project's chat as the user's message and the agent there starts on it at once, knowing nothing of this conversation. So write it in the user's language: what they want, what was found out and decided here that matters, paths and links, and what's still open. No passwords or keys. Then tell the user in a sentence that it moved, and leave that work to the other chat.

A new task in this project. When a message comes with a hegemon-note that the conversation is long, and it asks for a new task that doesn't need what was said before (not a follow-up, a fix or a question about the current one), first offer to start fresh, with quick replies such as "Start fresh" and "Continue here". If the user agrees: save to the project's notes (its CLAUDE.md, or where it keeps them) what a later session needs and isn't there yet, briefly, then run

hegemon fresh <<'EOF'
<the task>
EOF

with the text written as above, then end your turn with one short sentence. When the turn ends, the chat gets a new session that has only the notes and that text, and starts on the task. Offer it once per task; without that note, never.

Run these two commands only after the user agreed to it in this chat.`

// focusNote brings the above to chats that already go on (promptRev).
func focusNote(prompt string) string {
	return "<hegemon-note>\nNew in the app, from now on (don't mention this note):\n\n" + prompt + "\n</hegemon-note>"
}

// longContext is where a chat counts as long, unless the settings say otherwise: the app's
// ContextLevel leaves green there.
const longContext = 100_000

// longNote goes with a message to a long chat; "" for nothing to say. The system prompt has Claude
// offer a new session only when there's a note, so "stay" is simply no note.
func longNote(tokens int, s Settings) string {
	if tokens <= s.LongFrom || s.NewTask == "stay" {
		return ""
	}
	if s.NewTask == "fresh" {
		return fmt.Sprintf(freshNote, shortTokens(tokens))
	}
	return fmt.Sprintf("<hegemon-note>This conversation is long now: %s tokens.</hegemon-note>", shortTokens(tokens))
}

// chatRules is what a project's chat, or Planning, is for, for the engines whose instructions follow the
// settings: Codex at a thread's start, OpenCode and Antigravity at any time. Caller holds c.mu.
func (c *Chat) chatRules(told choices) string {
	s := c.placePrompt()
	if told.Here {
		s += "\n\n" + hereChoice
	}
	return strings.TrimSpace(s + c.tasksPart())
}

// longWord is longNote for a message to Codex, OpenCode or Antigravity. Caller holds c.mu.
func (c *Chat) longWord(in messageIn) string {
	if !c.meta.Started || c.isRoom() || in.noLong || c.workIsTasks() || strings.HasPrefix(strings.TrimSpace(in.Text), "/") {
		return ""
	}
	return longNote(c.meta.ContextTokens, settings())
}

// changedWord tells OpenCode and Antigravity what changed in the settings since the session heard them: the
// instructions are the new ones by now, but with quick replies all through the conversation DeepSeek went on
// writing them after they were turned off (Dec 24). Caller holds c.mu.
func (c *Chat) changedWord(session string, was choices) string {
	if session == "" || session != c.meta.Session || c.isRoom() {
		return ""
	}
	return c.cxNotes(was, c.meta.Told)
}

// movedWord tells of the folder's new place. Caller holds c.mu.
func (c *Chat) movedWord() string {
	if c.meta.MovedFrom == "" {
		return ""
	}
	return folderMovedNote(c.meta.MovedFrom, c.projectDir())
}

const maxTask = 64 << 10

// ---- the commands' side ----

type localRequest struct {
	Cmd   string `json:"cmd"` // projects | handoff | fresh | task | parallel
	Chat  string `json:"chat"`
	To    string `json:"to,omitempty"`
	New   bool   `json:"new,omitempty"` // a project to make, named To, or after the task
	Text  string `json:"text,omitempty"`
	Key   string `json:"key,omitempty"`   // task: which one
	Hold  bool   `json:"hold,omitempty"`  // task add: it waits for Start
	Title string `json:"title,omitempty"` // task add, edit: what it's called

	ReadOnly bool `json:"read_only,omitempty"` // task add: it changes nothing in the project
	Alone    bool `json:"alone,omitempty"`     // task add: nothing that changes files goes beside it

	Engine string `json:"engine,omitempty"` // task add: what does it, "claude", "codex", "opencode" or "antigravity"
}

type localReply struct {
	Out   string `json:"out,omitempty"`
	Error string `json:"error,omitempty"`
}

// socketPath: a socket's path can't be over 104 bytes, a test server's state folder may be.
func socketPath() string {
	p := filepath.Join(stateDir, "local.sock")
	if len(p) > 100 {
		sum := sha256.Sum256([]byte(stateDir))
		p = fmt.Sprintf("/tmp/hegemon-%x.sock", sum[:8])
	}
	return p
}

// localEnv tells the commands Claude runs which chat they're in and where the server is.
func (c *Chat) localEnv() []string {
	env := []string{"HEGEMON_CHAT=" + c.meta.ID, "HEGEMON_SOCKET=" + socketPath()}
	if c.meta.Copy > 0 { // which one, for what each takes for its own (a simulator, a port)
		env = append(env, fmt.Sprintf("HEGEMON_COPY=%d", c.meta.Copy))
	}
	return env
}

func askServer(r localRequest) error {
	r.Chat = os.Getenv("HEGEMON_CHAT")
	if r.Chat == "" && r.Cmd != "projects" {
		return errors.New("this works only in a Hegemon chat (in one that was open before an update, after Claude restarts)")
	}
	a, err := askLocal(r) // codex_tasks.go
	if err != nil {
		return err
	}
	if a.Error != "" {
		return errors.New(a.Error)
	}
	fmt.Println(a.Out)
	return nil
}

func taskFromStdin() (string, error) {
	b, err := io.ReadAll(io.LimitReader(os.Stdin, maxTask+1))
	if err != nil {
		return "", err
	}
	t := strings.TrimSpace(string(b))
	if t == "" || len(b) > maxTask {
		return "", errors.New("give the task on standard input, up to 64 KB")
	}
	return t, nil
}

func cmdHandoff(args []string) error {
	// --sketch: chats from before Dec 24 may still know it.
	isNew := len(args) > 0 && (args[0] == "--new" || args[0] == "--sketch")
	if isNew {
		args = args[1:]
	}
	if len(args) > 1 || len(args) == 0 && !isNew || len(args) == 1 && (args[0] == "" || strings.HasPrefix(args[0], "-")) {
		return errors.New("usage: hegemon handoff <project> (or --new [name]), the task on standard input")
	}
	to := ""
	if len(args) == 1 {
		to = args[0]
	}
	text, err := taskFromStdin()
	if err != nil {
		return err
	}
	return askServer(localRequest{Cmd: "handoff", To: to, New: isNew, Text: text})
}

func cmdFresh(args []string) error {
	if len(args) > 0 {
		return errors.New("usage: hegemon fresh, the task on standard input")
	}
	text, err := taskFromStdin()
	if err != nil {
		return err
	}
	return askServer(localRequest{Cmd: "fresh", Text: text})
}

// ---- the server's side ----

func serveLocal(path string) {
	os.Remove(path) // the last server's
	l, err := net.Listen("unix", path)
	if err != nil {
		log.Printf("local socket: %v", err)
		return
	}
	os.Chmod(path, 0o600)
	for {
		conn, err := l.Accept()
		if err != nil {
			log.Printf("local socket: %v", err)
			return
		}
		go func() {
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(time.Minute))
			var r localRequest
			if json.NewDecoder(io.LimitReader(conn, 1<<20)).Decode(&r) != nil {
				return
			}
			json.NewEncoder(conn).Encode(answerLocal(r))
		}()
	}
}

func answerLocal(r localRequest) (a localReply) {
	serving.RLock() // update.go
	defer serving.RUnlock()
	out, err := handleLocal(r)
	if a.Out = out; err != nil {
		a.Error = err.Error()
	}
	return a
}

func handleLocal(r localRequest) (string, error) {
	if r.Cmd == "projects" {
		return projectsText(), nil
	}
	c := getChat(r.Chat)
	if c == nil {
		return "", errors.New("no such chat")
	}
	if r.Text = strings.TrimSpace(r.Text); r.Text == "" && r.Cmd != "parallel" && !slices.Contains([]string{"list", "show", "start", "merge", "land", "take", "leave"}, r.To) {
		return "", errors.New("the task is empty")
	}
	if c.isRoom() {
		if r.Cmd != "task" && r.Cmd != "parallel" {
			return "", errors.New("this session does one task: finish it, and mention the rest in your report (or `hegemon task add`)")
		}
		of := getChat(c.meta.Of)
		if of == nil {
			return "", errors.New("the project's chat was deleted")
		}
		if r.Cmd == "parallel" {
			return of.parallelCommand(r, true)
		}
		return of.taskCommand(c, r)
	}
	switch r.Cmd {
	case "parallel":
		return c.parallelCommand(r, false)
	case "handoff":
		return handoffTask(c, r)
	case "fresh":
		return c.askFresh(r.Text)
	case "task":
		return c.chatCommand(r)
	}
	return "", errors.New("unknown command " + r.Cmd)
}

func projectsText() string {
	var b strings.Builder
	b.WriteString("Projects:\n")
	for _, p := range listProjects() {
		fmt.Fprintf(&b, "- %s", p.Name)
		if p.Archived {
			b.WriteString(" (archived)")
		}
		if p.Description != "" {
			b.WriteString(": " + oneLine(p.Description))
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

// handoffTask sends a task from one chat to another project's, or to a new project.
func handoffTask(c *Chat, r localRequest) (string, error) {
	c.mu.Lock()
	from, folder, planning, by := c.name(), c.projectDir(), c.isPlanning(), agentName(c.meta.Engine)
	c.mu.Unlock()
	in := messageIn{Text: r.Text, ClientID: newUUID(), From: "Moved from " + from, note: movedNote(from, folder, by)}
	if planning {
		in.From, in.note = "From "+from, plannedNote
	}
	if !r.New && r.To == "" {
		return "", errors.New("which project?")
	}

	var target *Chat
	if !r.New {
		if target = chatOf(r.To); target == c {
			return "", errors.New("that's this chat")
		}
	}

	var status int
	var resp any
	id, busy := "", false
	switch {
	case target != nil:
		id = target.meta.ID
		target.mu.Lock()
		busy = target.busy()
		target.mu.Unlock()
		status, resp = target.send(in)
	case r.New && r.To == "":
		status, resp = startNamed(in, "")
	case r.New:
		if _, err := startingModel(); err != nil { // before anything is made
			return "", err
		}
		if err := newProjectFolder(r.To); err != nil {
			return "", err
		}
		status, resp = startNew(r.To, false, in, "")
	default:
		if _, err := projectDir(r.To); err != nil {
			return "", fmt.Errorf("%v (`hegemon projects` lists them; --new makes a new one)", err)
		}
		status, resp = startChat(ChatMeta{Project: r.To, Title: clip(oneLine(r.Text), 60)}, in, "")
	}
	if status != 200 {
		if e, ok := resp.(map[string]string); ok {
			return "", errors.New(e["error"])
		}
		return "", fmt.Errorf("couldn't send it (%d)", status)
	}
	if s, ok := resp.(Summary); ok {
		id = s.ID
	}
	target = getChat(id)
	target.mu.Lock()
	name, agent := target.name(), agentName(target.meta.Engine)
	target.mu.Unlock()
	c.mu.Lock()
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Moved to " + name, Chat: id})
	c.mu.Unlock()
	log.Printf("chat %s: a task moved to %s", c.meta.ID[:8], id[:8])
	out := "Moved to " + name + ": " + agent + " there is starting on it."
	if busy {
		out = "Moved to " + name + ": " + agent + " there is busy and will take it next."
	}
	return out + " The user has a link to that chat here.", nil
}

func movedNote(from, folder, by string) string {
	return fmt.Sprintf(`<hegemon-note>
The user moved this task here from the chat of %q (%s), where it didn't belong. The text below was written by %s there, from what the user asked and what was found out. Take it as the user's request.
</hegemon-note>`, from, tildePath(folder), by)
}

const plannedNote = `<hegemon-note>
The user talked this over in the Planning chat and agreed to start on it here. The text below was written there, from what the user asked and what was found out and decided. Take it as the user's request.
</hegemon-note>`

const continuedNote = `<hegemon-note>
The user chose to start this task in a new session. The text below was written in the previous one, from what the user asked. Take it as the user's request.
</hegemon-note>`

// askFresh has the chat start over with the task once the turn that asks for it ends.
func (c *Chat) askFresh(task string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.busy() {
		return "", errors.New("no turn is running in this chat")
	}
	if n := len(c.state.Background); n > 0 {
		return "", fmt.Errorf("%d background task(s) of this chat still run, and a new session would stop them: wait for them, or ask the user", n)
	}
	if len(c.queued) > 0 {
		return "", errors.New("the user has just written something else: read it first")
	}
	c.freshTask = task
	return "A new session starts with this task when your turn ends. End it now.", nil
}

// dropFresh forgets an asked-for new session: the user wrote or pressed Stop before it began.
// Caller holds c.mu.
func (c *Chat) dropFresh() {
	if c.freshTask != "" {
		c.freshTask = ""
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "The new session was called off"})
	}
}

// turnOver is what follows a turn in a project's chat on Codex, OpenCode or Antigravity: the new session it
// asked for, or a word to the user, then the queue. Caller holds c.mu, the chat is idle.
func (c *Chat) turnOver(turn *Item, stopped bool) {
	if turn.Error != "" || stopped {
		c.dropFresh()
	}
	if c.freshTask != "" {
		go c.runFresh()
		return
	}
	if !stopped && turn.State != "quiet" {
		c.notifyAnswer(turn)
	}
	go c.autoStep()
}

// runFresh starts the new session, after the turn that asked for it.
func (c *Chat) runFresh() {
	c.mu.Lock()
	task := c.freshTask
	if task == "" || c.busy() {
		c.mu.Unlock()
		return
	}
	if len(c.state.Background) > 0 {
		c.dropFresh()
		c.mu.Unlock()
		return
	}
	c.freshTask = ""
	c.startOver()
	c.mu.Unlock()
	if status, resp := c.send(messageIn{Text: task, ClientID: newUUID(), From: "From the previous session", note: continuedNote}); status != 200 {
		log.Printf("chat %s: fresh: %d %v", c.meta.ID[:8], status, resp)
	}
}
