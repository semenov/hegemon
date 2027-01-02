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
// that project's chat. After the user's tap it runs `lunokod handoff` with a summary; the command reaches
// the server through a socket in the state folder, and knows its chat from the environment (ensureProc).
// A long chat compacts itself (autocompact.go); until Dec 24 a new session was offered there for a new task.

const focusPrompt = `Each chat in Lunokod belongs to one project (its folder), and the user wants it to stay on that project.

Work for another project. When the user asks for something that belongs to another project, or to none, and it takes real work (research, building, a change in another folder), don't start on it: say in a sentence that it belongs elsewhere and ask whether to move it, with quick replies such as "Move it to <project>" and "Do it here". ` + "`lunokod projects`" + ` lists the projects. Answer quick questions here without asking, and so work that serves this project even if it looks at another one. The projects may have nothing to do with each other: don't look for a connection that neither the user nor this project's files speak of. If the user chooses to stay, do it here and don't ask again about that matter. Once they agree to move it, run

lunokod handoff <project> <<'EOF'
<the task>
EOF

(or ` + "`lunokod handoff --new`" + ` for something that belongs to none of them: it makes a new project, named after the task, and its chat). The text goes to that project's chat as the user's message and the agent there starts on it at once, knowing nothing of this conversation. So write it in the user's language: what they want, what was found out and decided here that matters, paths and links, and what's still open. No passwords or keys. Then tell the user in a sentence that it moved, and leave that work to the other chat.

Run this only after the user agreed to it in this chat.

` + linksNote

// focusAlone is for the user's only project.
const focusAlone = `Each chat in Lunokod belongs to one project (its folder), and the user wants it to stay on that project. When they ask for something that has nothing to do with it and takes real work (another program, a piece of research), don't start on it: say in a sentence that it could be a project of its own and ask whether to make one, with quick replies such as "Make a new project" and "Do it here". Answer quick questions here without asking. If the user chooses to stay, do it here and don't ask again about that matter. Once they agree to a new one, run

lunokod handoff --new <<'EOF'
<the task>
EOF

It makes the project, named after the task, and its chat; the text goes there as the user's message and the agent there starts on it at once, knowing nothing of this conversation. So write it in the user's language: what they want, what was found out and decided here that matters, paths and links, and what's still open. No passwords or keys. Then tell the user in a sentence that it moved, and leave that work to the other chat: what comes of it comes here as a message.

Run this only after the user agreed to it in this chat.`

// focusNote brings the above to chats that already go on (promptRev).
func focusNote(prompt string) string {
	return "<lunokod-note>\nNew in the app, from now on (don't mention this note):\n\n" + prompt + "\n</lunokod-note>"
}

// chatRules is what a project's chat, or the one over all projects, is for, for the engines whose instructions follow the
// settings: Codex at a thread's start, OpenCode and Antigravity at any time. Caller holds c.mu.
func (c *Chat) chatRules() string {
	return strings.TrimSpace(c.placePrompt() + c.tasksPart())
}

// changedWord tells OpenCode and Antigravity what changed in the settings since the session heard them: the
// instructions are the new ones by now, but with quick replies all through the conversation DeepSeek went on
// writing them after they were turned off (Dec 24). Caller holds c.mu.
func (c *Chat) changedWord(session string, was choices) string {
	if session == "" || session != c.meta.Session || c.isRoom() {
		return ""
	}
	return c.cxNotes(was)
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
	Cmd   string `json:"cmd"` // projects | models | limits | handoff | topic | task | parallel | repos | pair | send | add
	Chat  string `json:"chat"`
	To    string `json:"to,omitempty"`
	New   bool   `json:"new,omitempty"` // a project to make, named To, or after the task
	Text  string `json:"text,omitempty"`
	Key   string `json:"key,omitempty"`   // task: which one
	Part  string `json:"part,omitempty"`  // task halt, in the project's chat: which command of its, or process
	Place string `json:"place,omitempty"` // task move, add: "first", "last", "before t-…", "after t-…" (order.go), or with w-… (line_move.go)
	Why   string `json:"why,omitempty"`   // task add: with it
	Hold  bool   `json:"hold,omitempty"`  // task add: it waits for Start; land: it keeps the turn to merge until it reports
	Title string `json:"title,omitempty"` // task add, edit: what it's called

	ReadOnly bool `json:"read_only,omitempty"` // task add: it changes nothing in the project
	Alone    bool `json:"alone,omitempty"`     // task add: nothing that changes files goes beside it

	Engine string `json:"engine,omitempty"`  // task add: what does it, "claude", "codex", "opencode" or "antigravity"
	Model  string `json:"model,omitempty"`   // task add, model: by a name as the user says it (pick_model.go)
	Effort string `json:"effort,omitempty"`  // with it or alone
	AsChat bool   `json:"as_chat,omitempty"` // task model: the chat's own again
	Agreed string `json:"agreed,omitempty"`  // task add: what the user said yes to for the whole matter

	Project string `json:"project,omitempty"` // task add, in the chat over all projects: whose list it goes on
	Days    int    `json:"days,omitempty"`    // task list there: with what was done in so many

	From string `json:"from,omitempty"` // send: what the program calls itself
	ID   string `json:"id,omitempty"`   // send: of the request, asked again when no answer came

	Run  *runAsk  `json:"run,omitempty"`  // task run (long.go)
	Made *madeAsk `json:"made,omitempty"` // task made (made.go)
	Site *siteAsk `json:"site,omitempty"` // site (site.go)

	When string `json:"when,omitempty"` // task later: the tasks it waits for
	At   string `json:"at,omitempty"`   // and till when (ledger.go)

	Schedule *scheduleAsk `json:"schedule,omitempty"` // task schedule (schedules_say.go)

	Secret *SecretCard `json:"secret,omitempty"` // secret give, ask (secret_cards.go)

	above        *fromPlanning // given in the chat over all the projects (planning_tasks.go)
	needs        *Brief        // task blocked: it waits for a key (secret_cards.go)
	sender       string        // task add by a program (send.go)
	need, needBy string        // task add for another project's task: the link, and that project's name (links_say.go)
}

type localReply struct {
	Out   string `json:"out,omitempty"`
	Error string `json:"error,omitempty"`
	Later bool   `json:"later,omitempty"` // send: worth trying again
}

// socketPath: a socket's path can't be over 104 bytes, a test server's state folder may be.
func socketPath() string {
	p := filepath.Join(stateDir, "local.sock")
	if len(p) > 100 {
		sum := sha256.Sum256([]byte(stateDir))
		p = fmt.Sprintf("/tmp/lunokod-%x.sock", sum[:8])
	}
	return p
}

// localEnv tells the commands Claude runs which chat they're in and where the server is.
func (c *Chat) localEnv() []string {
	env := []string{"LUNOKOD_CHAT=" + c.meta.ID, "LUNOKOD_SOCKET=" + socketPath()}
	if c.meta.Copy > 0 { // which one, for what each takes for its own (a simulator, a port)
		env = append(env, fmt.Sprintf("LUNOKOD_COPY=%d", c.meta.Copy))
	}
	if c.isRoom() {
		env = append(env, "LUNOKOD_TMP="+c.scratchDir())
	}
	return bothNames(env)
}

func askServer(r localRequest) error {
	r.Chat = os.Getenv("LUNOKOD_CHAT")
	if r.Chat == "" && r.Cmd != "projects" && r.Cmd != "models" && r.Cmd != "limits" && r.Cmd != "add" {
		return errors.New("this works only in a Lunokod chat (in one that was open before an update, after Claude restarts)")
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
		return errors.New("usage: lunokod handoff <project> (or --new [name]), the task on standard input")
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
			if r.Cmd == "pair" { // not in handleLocal: agents ask that by mail too
				json.NewEncoder(conn).Encode(pairLocal(conn))
				return
			}
			if r.Cmd == "web" {
				json.NewEncoder(conn).Encode(webLocal())
				return
			}
			if a, mine := controlLocal(r); mine { // control.go
				json.NewEncoder(conn).Encode(a)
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
		a.Later = errors.As(err, new(tryLater))
	}
	return a
}

func handleLocal(r localRequest) (string, error) {
	if r.Cmd == "projects" && r.To == "rename" {
		return renameLater(r.Project, r.Title)
	}
	if r.Cmd == "projects" {
		return projectsText(), nil
	}
	if r.Cmd == "models" {
		return modelsText(r.Key)
	}
	if r.Cmd == "limits" { // limits_say.go
		return limitsCommand(r.Key)
	}
	if r.Cmd == "load" { // load.go
		return madeNowText(), nil
	}
	if r.Cmd == "hello" { // is it up (setup.go)
		return versionText(), nil
	}
	if r.Cmd == "add" {
		return addCommand(r)
	}
	if r.Cmd == "backup" {
		b, err := backupNow(time.Now().Format("2006-01-02-150405"))
		if err != nil {
			return "", err
		}
		return "✓ " + b.dir, nil
	}
	if r.Cmd == "send" { // no chat's: a program's (send.go)
		return sendCommand(r)
	}
	c := getChat(r.Chat)
	if c == nil {
		return "", errors.New("no such chat")
	}
	if r.Cmd == "merging" { // load.go
		return goesFirst(c, r.Key), nil
	}
	if r.Cmd == "site" { // chats, topics and tasks alike
		return siteCommand(r)
	}
	if r.Cmd == "secret" {
		return c.secretCommand(r)
	}
	if r.Cmd == "permit" {
		return c.permitHook(r)
	}
	if r.Cmd == "rules" {
		return c.reminderPartOf(r.Key), nil
	}
	if r.Text = strings.TrimSpace(r.Text); r.Text == "" && r.Cmd != "parallel" && r.Cmd != "repos" && !slices.Contains([]string{"list", "show", "start", "restore", "model", "merge", "land", "take", "leave", "wait", "drop", "go", "run", "runs", "halt", "line", "move", "unask", "made", "gone", "schedule", "sorted", "later"}, r.To) {
		return "", errors.New("the task is empty")
	}
	if c.isRoom() {
		if r.Cmd != "task" && r.Cmd != "parallel" && r.Cmd != "repos" {
			return "", errors.New("this session does one task: finish it, and mention the rest in your report (or `lunokod task add`)")
		}
		of := getChat(c.meta.Of)
		if of == nil {
			return "", errors.New("the project's chat was deleted")
		}
		if r.Cmd == "parallel" {
			return of.parallelCommand(r, true)
		}
		if r.Cmd == "repos" {
			return of.reposCommand(r, c)
		}
		return of.taskCommand(c, r)
	}
	if c.isTopic() {
		return c.topicCommand(r)
	}
	c.mu.Lock()
	err, own := c.forAgents(r), c.byItself(r)
	c.mu.Unlock()
	if err != nil {
		return "", err
	}
	if own {
		out, err := c.chatCommand(r)
		if err == nil {
			c.mu.Lock()
			c.meta.ByItself++
			c.scheduleSave()
			c.mu.Unlock()
		}
		return out, err
	}
	switch r.Cmd {
	case "parallel":
		return c.parallelCommand(r, false)
	case "repos":
		return c.reposCommand(r, nil)
	case "handoff":
		return handoffTask(c, r)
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
		if p.Path != "" { // not in the projects' folder
			b.WriteString(" (" + p.Path + ")")
		}
		if p.Archived {
			b.WriteString(" (archived)")
		}
		switch p.Folder {
		case lookGone:
			b.WriteString(" (the folder is gone: moved or deleted)")
		case lookClosed:
			b.WriteString(" (the folder can't be opened)")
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
	c.mu.Lock()
	l := Link{ID: linkName(), Kind: linkHandoff, Created: time.Now().UnixMilli(), From: LinkSide{Chat: c.meta.ID, Project: c.folderKey(), Name: from}, Text: clip(r.Text, 2000)}
	c.mu.Unlock()
	in := messageIn{Text: r.Text, ClientID: askItem + l.ID, From: "Moved from " + from, note: movedNote(from, folder, by)}
	if planning {
		in.From, in.note = "From "+from, plannedNote
	}
	l.Note = in.note
	if !r.New && r.To == "" {
		return "", errors.New("which project?")
	}

	var target *Chat
	if !r.New {
		if target = chatOf(nameOnDisk(r.To)); target == c {
			return "", errors.New("that's this chat")
		}
	}

	addLink(l) // what comes of it goes back (links.go)
	sent := false
	defer func() {
		if !sent {
			dropLink(l.ID)
		}
	}()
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
		in.settled = true
		status, resp = startNamed(in, "", "")
	case r.New:
		if _, err := startingModel(); err != nil { // before anything is made
			return "", err
		}
		if err := newProjectFolder(r.To); err != nil {
			return "", err
		}
		status, resp = startNew(r.To, false, in, "", "")
	default:
		if _, err := projectDir(r.To); err != nil {
			return "", fmt.Errorf("%v (`lunokod projects` lists them; --new makes a new one)", err)
		}
		status, resp = startChat(ChatMeta{Project: r.To, Title: clip(oneLine(r.Text), 60)}, in, "")
	}
	if status != 200 {
		if e, ok := resp.(map[string]string); ok {
			return "", errors.New(e["error"])
		}
		return "", fmt.Errorf("couldn't send it (%d)", status)
	}
	if s, ok := resp.(wireRow); ok {
		id = s.ID
	}
	target = getChat(id)
	target.mu.Lock()
	name, agent := target.name(), agentName(target.meta.Engine)
	side := LinkSide{Chat: id, Project: target.folderKey(), Name: name}
	target.mu.Unlock()
	sent = true
	editLink(l.ID, func(l *Link) { l.To = side })
	c.mu.Lock()
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Moved to " + name, Chat: id})
	c.mu.Unlock()
	log.Printf("chat %s: a task moved to %s", c.meta.ID[:8], id[:8])
	out := "Moved to " + name + ": " + agent + " there is starting on it."
	if busy {
		out = "Moved to " + name + ": " + agent + " there is busy and will take it next."
	}
	return out + " The user has a link to that chat here. What comes of it comes here as a message.", nil
}

func movedNote(from, folder, by string) string {
	return fmt.Sprintf(`<lunokod-note>
The user moved this task here from the chat of %q (%s), where it didn't belong. The text below was written by %s there, from what the user asked and what was found out. Take it as the user's request.
</lunokod-note>`, from, tildePath(folder), by)
}

const plannedNote = `<lunokod-note>
The user talked this over in ` + planningName + `, the chat over all their projects, and agreed to start on it here. The text below was written there, from what the user asked and what was found out and decided. Take it as the user's request.
</lunokod-note>`

// turnOver is what follows a turn in a project's chat, whatever its agent: a word to the user, then the queue; a
// chat that has grown long is compacted a little later. Caller holds c.mu, the chat is idle.
func (c *Chat) turnOver(turn *Item, stopped bool) {
	if turn.Error == "" {
		c.compactDue = time.Now()
	}
	by := c.turnBy(turn)
	c.keepsPlace(turn)
	if by == "tasks" && turn.Error == "" && !c.asksUser() && !c.ofProgram(turn) { // the task's own notification was there already (manager.go)
		stopped = true
	}
	if turn.About != "" { // also with a message of the user's that is taken only after it
		by = "ask"
	}
	if by == "ask" && turn.Error == "" && !c.notForUser(turn) { // it asks the user something too
		by = ""
	}
	if !stopped && turn.State != "quiet" && by != "ask" { // a task asked, not the user
		c.notifyAnswer(turn)
	}
	if len(c.meta.News) > 0 {
		time.AfterFunc(newsSettle, c.tellNews)
	}
	if c.meta.Becomes != "" {
		go c.becomeProject()
	}
	c.stepSoon()
}
