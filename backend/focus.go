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

Work for another project. When the user asks for something that belongs to another project, or to none, and it takes real work (research, building, a change in another folder), don't start on it: say in a sentence that it belongs elsewhere and ask whether to move it, with quick replies such as "Move it to <project>" and "Do it here". ` + "`hegemon projects`" + ` lists the projects and sketches (small chats that belong to no project). Answer quick questions here without asking, and so work that serves this project even if it looks at another one. If the user chooses to stay, do it here and don't ask again about that matter. Once they agree to move it, run

hegemon handoff <project> <<'EOF'
<the task>
EOF

(or ` + "`hegemon handoff --sketch`" + ` for something that belongs to no project: it starts a new sketch). The text goes to that project's chat as the user's message and Claude there starts on it at once, knowing nothing of this conversation. So write it in the user's language: what they want, what was found out and decided here that matters, paths and links, and what's still open. No passwords or keys. Then tell the user in a sentence that it moved, and leave that work to the other chat.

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

const maxTask = 64 << 10

// ---- the commands' side ----

type localRequest struct {
	Cmd    string `json:"cmd"` // projects | handoff | fresh | task
	Chat   string `json:"chat"`
	To     string `json:"to,omitempty"`
	Sketch bool   `json:"sketch,omitempty"`
	New    bool   `json:"new,omitempty"` // To is a project to make (planning.go)
	Text   string `json:"text,omitempty"`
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
	return []string{"HEGEMON_CHAT=" + c.meta.ID, "HEGEMON_SOCKET=" + socketPath()}
}

func askServer(r localRequest) error {
	r.Chat = os.Getenv("HEGEMON_CHAT")
	if r.Chat == "" && r.Cmd != "projects" {
		return errors.New("this works only in a Hegemon chat (in one that was open before an update, after Claude restarts)")
	}
	conn, err := net.Dial("unix", envOr("HEGEMON_SOCKET", socketPath()))
	if err != nil {
		return fmt.Errorf("the server doesn't answer: %v", err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Minute))
	if err := json.NewEncoder(conn).Encode(r); err != nil {
		return err
	}
	var a localReply
	if err := json.NewDecoder(conn).Decode(&a); err != nil {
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
	isNew := len(args) == 2 && args[0] == "--new"
	if isNew {
		args = args[1:]
	}
	if len(args) != 1 || args[0] == "" || strings.HasPrefix(args[0], "-") && (isNew || args[0] != "--sketch") {
		return errors.New("usage: hegemon handoff <project> (or --sketch, or --new <name> in the Planning chat), the task on standard input")
	}
	text, err := taskFromStdin()
	if err != nil {
		return err
	}
	if args[0] == "--sketch" {
		return askServer(localRequest{Cmd: "handoff", Sketch: true, Text: text})
	}
	return askServer(localRequest{Cmd: "handoff", To: args[0], New: isNew, Text: text})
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
			var a localReply
			out, err := handleLocal(r)
			if a.Out = out; err != nil {
				a.Error = err.Error()
			}
			json.NewEncoder(conn).Encode(a)
		}()
	}
}

func handleLocal(r localRequest) (string, error) {
	if r.Cmd == "projects" {
		return projectsText(), nil
	}
	c := getChat(r.Chat)
	if c == nil {
		return "", errors.New("no such chat")
	}
	if r.Text = strings.TrimSpace(r.Text); r.Text == "" {
		return "", errors.New("the task is empty")
	}
	switch r.Cmd {
	case "handoff":
		return handoffTask(c, r)
	case "fresh":
		return c.askFresh(r.Text)
	case "task":
		return c.taskCommand(r.To, r.Text)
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
	b.WriteString("\nSketches:\n")
	for _, s := range summaries() {
		if s.Idea {
			fmt.Fprintf(&b, "- %s\n", s.Project)
		}
	}
	return strings.TrimSpace(b.String())
}

// handoffTask sends a task from one chat to another project's, or to a new sketch.
func handoffTask(c *Chat, r localRequest) (string, error) {
	c.mu.Lock()
	from, folder, planning := c.name(), c.projectDir(), c.isPlanning()
	c.mu.Unlock()
	in := messageIn{Text: r.Text, ClientID: newUUID(), From: "Moved from " + from, note: movedNote(from, folder)}
	if planning {
		in.From, in.note = "From "+from, plannedNote
	}
	if r.New && !planning {
		return "", errors.New("only the Planning chat starts new projects: use --sketch, or ask the user to make it")
	}
	if !r.Sketch && r.To == "" {
		return "", errors.New("which project?")
	}

	var target *Chat
	if !r.Sketch && !r.New {
		if target = chatOf(r.To); target == nil {
			for _, s := range allChats() {
				s.mu.Lock()
				ok := s.meta.Idea && s.meta.Project == r.To
				s.mu.Unlock()
				if ok {
					target = s
					break
				}
			}
		}
		if target == c {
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
	case r.Sketch:
		status, resp = createIdea(in, "")
	case r.New:
		if err := newProjectFolder(r.To); err != nil {
			return "", err
		}
		log.Printf("project %s made from the planning chat", r.To)
		status, resp = startChat(ChatMeta{Project: r.To, Title: clip(oneLine(r.Text), 60)}, in, "")
	default:
		if _, err := projectDir(r.To); err != nil {
			return "", fmt.Errorf("%v (`hegemon projects` lists them; a new project is the user's to make, a new sketch is --sketch)", err)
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
	name := target.name()
	target.mu.Unlock()
	c.mu.Lock()
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Moved to " + name, Chat: id})
	c.mu.Unlock()
	log.Printf("chat %s: a task moved to %s", c.meta.ID[:8], id[:8])
	out := "Moved to " + name + ": Claude there is starting on it."
	if busy {
		out = "Moved to " + name + ": Claude there is busy and will take it next."
	}
	return out + " The user has a link to that chat here.", nil
}

func movedNote(from, folder string) string {
	return fmt.Sprintf(`<hegemon-note>
The user moved this task here from the chat of %q (%s), where it didn't belong. The text below was written by Claude there, from what the user asked and what was found out. Take it as the user's request.
</hegemon-note>`, from, tildePath(folder))
}

const plannedNote = `<hegemon-note>
The user talked this over in the Planning chat and agreed to start on it here. The text below was written by Claude there, from what the user asked and what was found out and decided. Take it as the user's request.
</hegemon-note>`

const continuedNote = `<hegemon-note>
The user chose to start this task in a new session. The text below was written by Claude in the previous one, from what the user asked. Take it as the user's request.
</hegemon-note>`

// askFresh has the chat start over with the task once the turn that asks for it ends.
func (c *Chat) askFresh(task string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.busy() {
		return "", errors.New("no turn is running in this chat")
	}
	if c.inAuto() {
		return "", errors.New("auto mode starts the next session itself: finish this task and report it with hegemon task")
	}
	if n := len(c.state.Background); n > 0 {
		return "", fmt.Errorf("%d background task(s) of this chat still run, and a new session would stop them: wait for them, or ask the user", n)
	}
	if len(c.queued) > 0 {
		return "", errors.New("the user has just written something else: read it first")
	}
	if c.nextTodo != "" {
		return "", errors.New("a task from the user's list starts in a new session already when this turn ends")
	}
	if c.deciding != nil { // a task from the list: it goes itself, this is what it needs to know
		c.moveDecided(task)
		return "The task starts in a new session when your turn ends. End it now.", nil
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
	if c.nextTodo != "" {
		c.nextTodo = ""
		c.todosChanged()
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "The task wasn't started: it's still in Tasks"})
	}
}

// runFresh starts the new session, after the turn that asked for it.
func (c *Chat) runFresh() {
	c.mu.Lock()
	task, todo := c.freshTask, c.nextTodo
	if task == "" && todo == "" || c.busy() {
		c.mu.Unlock()
		return
	}
	if len(c.state.Background) > 0 {
		c.dropFresh()
		c.mu.Unlock()
		return
	}
	c.freshTask = ""
	c.nextTodo = ""
	if i := c.todoAt(todo); i >= 0 {
		c.openFor(c.todos[i])
	} else {
		c.startOver()
	}
	c.mu.Unlock()
	if todo != "" {
		if status, resp := c.sendTodo(todo); status != 200 {
			log.Printf("chat %s: a task: %d %v", c.meta.ID[:8], status, resp)
			c.mu.Lock()
			c.todosChanged()
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Couldn't start the task: it's still in Tasks", State: "error"})
			c.autoTurnEnded("Couldn't start the task", false)
			c.mu.Unlock()
		}
		return
	}
	if status, resp := c.send(messageIn{Text: task, ClientID: newUUID(), From: "From the previous session", note: continuedNote}); status != 200 {
		log.Printf("chat %s: fresh: %d %v", c.meta.ID[:8], status, resp)
	}
}
