package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The user's word on a task: an answer to what it asks, more on a finished one, something for the one being
// done. With pictures, files and secrets, as a message in the chat (the user asked, Dec 25: a task wanted a
// secret in its answer and there was no way to attach one). An answer that waits for its turn keeps
// them in a file beside the task's own (readTodoExtra), and they go to the session with it.

// Attached is what came with an answer, for the app.
type Attached struct {
	Pictures int       `json:"pictures,omitempty"`
	Files    []FileRef `json:"files,omitempty"`
	Secrets  int       `json:"secrets,omitempty"`
}

func (a *Attached) words() string {
	if a == nil {
		return ""
	}
	var out []string
	count := func(n int, one, many string) {
		if n == 1 {
			out = append(out, one)
		} else if n > 1 {
			out = append(out, fmt.Sprintf("%d %s", n, many))
		}
	}
	count(a.Pictures, "a picture", "pictures")
	for _, f := range a.Files {
		out = append(out, f.Name)
	}
	count(a.Secrets, "a secret", "secrets")
	return strings.Join(out, ", ")
}

// with is both, a new one: what's shown already isn't changed.
func (a *Attached) with(b *Attached) *Attached {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return &Attached{Pictures: a.Pictures + b.Pictures, Files: slices.Concat(a.Files, b.Files), Secrets: a.Secrets + b.Secrets}
}

// answered: the user's word waits to be passed on. It may be only what's attached.
func (t Todo) answered() bool { return t.Answer != "" || t.AnswerWith != nil }

func answerPath(id string) string {
	return filepath.Join(stateDir, "todos", safeName(id)+"-answer.json")
}

// noAnswer: it was passed on, or isn't needed any more.
func (t *Todo) noAnswer() {
	t.Answer, t.AnswerWith, t.AnswerBy, t.Talked = "", nil, "", false
	os.Remove(answerPath(t.ID))
}

func (x todoExtra) files(refs []FileRef) []fileIn {
	var out []fileIn
	for i, f := range refs {
		if i < len(x.Paths) { // a finished task's are gone, the names stay
			out = append(out, fileIn{Name: f.Name, Size: f.Size})
		}
	}
	return out
}

// answerTodo: POST /api/chats/:id/answertodo {id, text}, and with what a message may have attached
// /api/chats/:id/answerwith: a server from before Dec 25 would drop it without a word, and doesn't know that one.
func answerTodo(id string, body json.RawMessage) (int, any) {
	var in struct {
		messageIn
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		return 400, errBody("bad request")
	}
	return answerTask(id, in.ID, in.messageIn)
}

// answerTask: the user's word on a task that waits for them, or something more on a finished one. It's next in
// the queue, auto mode on or off. To the one being done it goes at once.
func answerTask(id, todo string, in messageIn) (status int, resp any) {
	in.Text = strings.TrimSpace(in.Text)
	said := in.Text
	ok := map[string]bool{"ok": true}
	c := getChat(id)
	switch {
	case c == nil:
		return 404, errBody("No such chat")
	case in.empty():
		return 400, errBody("Empty answer")
	}
	if in.ClientID == "" {
		in.ClientID = newUUID()
	}
	refuses := func() (int, any) { // caller holds c.mu
		i := c.todoAt(todo)
		same := func(t Todo) bool { return t.ID == todo && t.AnswerID == in.ClientID }
		if slices.ContainsFunc(c.todos, same) || slices.ContainsFunc(c.doneTodos, same) { // the same request again, its answer lost
			return 200, ok
		}
		if i < 0 && !c.isDone(todo) {
			return 404, errBody("No such task")
		}
		if i < 0 && c.anyTask(todo).Cancelled {
			return 409, errBody(cancelledFirst)
		}
		if i >= 0 && c.todos[i].Running && (getChat(c.todos[i].Room) == nil || c.gettingReady(todo)) {
			return 409, coded(whyBusy, errBody(justStarting))
		}
		return 0, nil
	}
	c.mu.Lock()
	status, resp = refuses()
	dir := c.mainDir()
	c.mu.Unlock()
	if status != 0 {
		return status, resp
	}

	// Files first, outside the lock: fetching them from the relay takes a while.
	x := todoExtra{Images: in.Images, Paths: in.paths, Lent: in.secretIDs}
	var with *Attached
	if len(in.Images)+len(in.Files)+len(in.Secrets)+len(in.secretIDs) > 0 {
		with = &Attached{Pictures: len(in.Images), Secrets: len(in.Secrets) + len(in.secretIDs)}
	}
	if len(in.Files) > 0 && in.paths == nil {
		var err error
		if x.Paths, err = fetchFiles(filepath.Join(filesDir(id), safeName("u-"+todo), safeName("a-"+in.ClientID)), in.Files); err != nil {
			log.Printf("chat %s: an answer's files: %v", id[:8], err)
			return 502, errBody("Couldn't get the file: " + err.Error())
		}
	}
	for i, p := range x.Paths {
		with.Files = append(with.Files, FileRef{Name: filepath.Base(p), Size: in.Files[i].Size})
	}
	if len(in.Secrets) > 0 {
		var err error
		if x.Secrets, err = addSecrets(dir, in.Secrets, in.SharedSecrets...); err != nil {
			return 400, errBody("Couldn't keep the secret: " + err.Error())
		}
	}
	taken := false
	defer func() {
		if !taken {
			dropSecrets(x.Secrets)
		}
	}()

	c.mu.Lock()
	defer c.mu.Unlock()
	if status, resp = refuses(); status != 0 { // it may have started meanwhile
		return status, resp
	}
	if in.by == "" {
		c.meta.ByItself = 0 // the user's word
	}
	i := c.todoAt(todo)
	word := ""
	if i >= 0 && c.todos[i].asksPermit() { // may a step of it run: the user's own yes, and nobody else's (permits.go)
		if !in.late {
			word = permitWord(in.Text, c.todos[i].talkedSince())
		}
		if in.by != "" {
			return 409, errBody("This task asks the user to allow a step, and only they can answer that")
		}
		if word == permitAllowed && (in.inChat || in.through) {
			return 409, errBody("Only the user can allow this step, with the button on the task's page")
		}
		in.talk = in.talk && word == ""
	}
	if i >= 0 && c.todos[i].Running { // into the work under way
		t := &c.todos[i]
		r := getChat(t.Room)
		m := messageIn{Text: in.Text, ClientID: in.ClientID, Images: x.Images, secretIDs: slices.Concat(x.Secrets, x.Lent), note: c.aboutTask(todo, userNote), Member: in.Member}
		if in.by != "" {
			m.note = c.aboutTask(todo, agentNote(in.by, *t))
		}
		m.note = withTakenBack(m.note, c.takenBack(todo))
		if with != nil {
			m.Files = x.files(with.Files)
		}
		m.paths = lend(t.Room, m.ClientID, x.Paths)
		if status, resp = r.say(m); status != 200 {
			return status, resp
		}
		taken = true
		c.saidMore(todo, resp)
		r.awaitReply("u-"+m.ClientID, todo)
		t.AnswerID = in.ClientID
		t.answeredBy(in, said, with)
		c.tellAnswer(*t, in, said, with)
		c.todosChanged()
		return status, resp
	}
	if t := c.anyTask(todo); in.talk && t.talks() {
		taken = true
		m := messageIn{Text: in.Text, ClientID: in.ClientID, Images: x.Images, secretIDs: slices.Concat(x.Secrets, x.Lent), paths: x.Paths, Member: in.Member}
		if with != nil {
			m.Files = x.files(with.Files)
		}
		c.talkOn(t, m, with)
		return 200, ok
	}
	if i >= 0 && with == nil && c.todos[i].Answer == in.Text { // the same again, from an app that doesn't number them
		return 200, ok
	}
	if with != nil {
		had, err := readExtra(answerPath(todo))
		if err != nil {
			return 500, errBody(err.Error())
		}
		if i < 0 || !c.todos[i].answered() {
			had = todoExtra{}
		}
		had.Images, had.Paths, had.Secrets = append(had.Images, x.Images...), append(had.Paths, x.Paths...), append(had.Secrets, x.Secrets...)
		had.Lent = append(had.Lent, x.Lent...)
		if err := writeExtra(answerPath(todo), had); err != nil {
			return 500, errBody(err.Error())
		}
	}
	taken = true
	if i < 0 {
		j := slices.IndexFunc(c.doneTodos, func(t Todo) bool { return t.ID == todo })
		t := c.doneTodos[j]
		c.doneTodos = append(append([]Todo{}, c.doneTodos[:j]...), c.doneTodos[j+1:]...)
		t.Done, t.Follows, t.Ready, t.Reopened, t.Place = 0, false, false, true, nil
		t.Model, t.Effort = c.onceMore(t)
		t.event(evReopened, "")
		c.todos = append(c.todos, t)
		i = len(c.todos) - 1
	}
	t := &c.todos[i]
	if t.asksPermit() {
		t.decidePermits(word)
	}
	asked := t.asked() // it has its place already
	if text := in.Text; !t.answered() {
		t.AnswerBy, t.Talked = in.by, in.decided
	} else if t.AnswerBy != in.by { // of two, each has to be told whose it is
		if in.by != "" {
			text = "[From another agent, " + in.by + ", not from the user:] " + text
		} else {
			t.Answer, text = "[From another agent, "+t.AnswerBy+", not from the user:] "+t.Answer, "[From the user:] "+text
		}
		in.Text, t.AnswerBy = text, ""
	}
	t.Answer = strings.TrimSpace(t.Answer + "\n\n" + in.Text)
	t.AnswerWith, t.AnswerID = t.AnswerWith.with(with), in.ClientID
	t.answeredBy(in, said, with)
	c.tellAnswer(*t, in, said, with)
	if t.Skipped != "" {
		t.Asked = t.Skipped
	}
	// Next, with what continues it: after the one being done and those asked for before.
	if !asked {
		c.askedFirst(todo)
	}
	c.unblock(c.todoAt(todo))
	c.todosChanged()
	c.stepSoon()
	return 200, ok
}

// answerFromChat: `lunokod task answer` in the project's chat: Claude's words there, with what's attached to the
// user's message it answers. A second answer from the same message doesn't take it along again. Caller holds c.mu.
func (c *Chat) answerFromChat(t *Todo, req localRequest) (string, error) {
	id, key, had := t.ID, t.Key, t.AnswerFrom
	me := c.chatAuthor()
	me.Member = req.member(c)
	in := messageIn{Text: req.Text, inChat: true, author: &me}
	if req.above != nil { // the project's chat hears of it, and through whom it came
		in.inChat, in.through, in.author = false, true, &Author{Kind: auHQ, Member: me.Member}
		if req.above.by != "" {
			in.by, in.who = "the one in "+planningName+", the chat over all the projects, which knows what was agreed with the user there", planningName
		}
	} else if by := c.turnBy(nil); by == "tasks" { // it goes on from news: these are the chat's words, not the user's
		in.by, in.who = "the one in this project's chat, its manager, which knows what was agreed with the user there", c.name()
	} else if by != "" {
		in.by, in.who = "the one in this project's chat, which heard from another project", c.name()
	}
	var from []string
	var with Attached
	for _, w := range req.attached(c) {
		from = append(from, w.item)
		if slices.Contains(had, w.item) {
			continue
		}
		in.Images, in.paths, in.secretIDs = append(in.Images, w.images...), append(in.paths, w.paths...), append(in.secretIDs, w.secrets...)
		for _, f := range w.files {
			in.Files = append(in.Files, fileIn{Name: f.Name, Size: f.Size})
		}
		with.Pictures, with.Files, with.Secrets = len(in.Images), append(with.Files, w.files...), len(in.secretIDs)
	}
	c.mu.Unlock()
	status, resp := answerTask(c.meta.ID, id, in)
	c.mu.Lock()
	if status != 200 {
		if e, ok := resp.(map[string]string); ok {
			return "", errors.New(e["error"])
		}
		return "", fmt.Errorf("%v", resp)
	}
	if t := c.findTask(key); t != nil && len(from) > 0 {
		t.AnswerFrom = from
		c.todosChanged()
	}
	along := ""
	if w := with.words(); w != "" {
		along = ", with what the user attached (" + w + ")"
	}
	return "Passed on" + along + ": the session of " + key + " goes on with it in its turn. Leave the work to it.", nil
}

func (t *Todo) answeredBy(in messageIn, said string, with *Attached) {
	if in.decided { // in a talk: what they said is there already, and turns out to be the answer
		for i := range slices.Backward(t.Events) {
			if t.Events[i].Kind == evSaid {
				t.Events = slices.Clone(t.Events) // copies of the task are about
				m := ""
				if t.Events[i].By != nil {
					m = t.Events[i].By.Member
				}
				t.Events[i].Kind, t.Events[i].By = evAnswered, &Author{Kind: auUser, Member: m} // only they say things in a talk
				return
			}
		}
	}
	kind := evAnswered
	if in.by != "" {
		kind = evPassed
	}
	t.event(kind, said)
	e := &t.Events[len(t.Events)-1]
	e.With, e.Who = with, in.who
	if e.By = in.author; e.By == nil && in.by == "" {
		e.By = &Author{Kind: auUser, Member: in.Member}
	}
}

// withAnswer puts the waiting answer into the message that takes the task to its session. back: into the one that
// has the task already, so only the answer goes, unless the task was changed.
func (t Todo) withAnswer(in messageIn, back bool) (messageIn, error) {
	if !t.answered() {
		return in, nil
	}
	x, err := readExtra(answerPath(t.ID))
	if err != nil {
		return in, err
	}
	if back && !t.Changed { // else with what may have been attached since
		in = messageIn{ClientID: in.ClientID}
	}
	if back {
		in.Text = t.Answer
	} else {
		in.Text = strings.TrimSpace(in.Text + "\n\n" + t.Answer)
	}
	if t.AnswerWith != nil {
		in.Images = slices.Concat(in.Images, x.Images)
		in.Files = slices.Concat(in.Files, x.files(t.AnswerWith.Files))
		in.paths = slices.Concat(in.paths, x.Paths)
		in.secretIDs = slices.Concat(in.secretIDs, x.Secrets, x.Lent)
	}
	return in, nil
}

// lend gives the files to a message of the task's session: in that message's own folder, as if they had come
// with it, so they're found there after a restart or a switch to another agent. Two of one name are told
// apart. They are hard links: the task keeps its own.
func lend(room, clientID string, paths []string) []string {
	if len(paths) == 0 {
		return paths
	}
	dir := filepath.Join(filesDir(room), safeName("u-"+clientID))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return paths
	}
	out := make([]string, len(paths))
	used := map[string]bool{}
	for i, p := range paths {
		name, ext := filepath.Base(p), filepath.Ext(p)
		for n := 2; used[name]; n++ {
			name = strings.TrimSuffix(filepath.Base(p), ext) + fmt.Sprintf(" %d", n) + ext
		}
		used[name] = true
		out[i] = filepath.Join(dir, name)
		if out[i] == p { // it's there: a word sent again after a restart
			continue
		}
		os.Remove(out[i]) // from a try before
		if err := os.Link(p, out[i]); err != nil {
			log.Printf("a file for a task's session: %v", err)
			out[i] = p
		}
	}
	return out
}

// answerWords is the waiting answer for the project's chat, with what came with it.
func (t Todo) answerWords() string {
	if w := t.AnswerWith.words(); w != "" {
		return strings.TrimSpace(t.Answer + "\n(attached: " + w + ")")
	}
	return t.Answer
}

// tellAnswer: the user has written in the task itself, not through the chat, which may be about to ask them the same.
// Caller holds c.mu.
func (c *Chat) tellAnswer(t Todo, in messageIn, said string, with *Attached) {
	if in.by != "" || in.inChat {
		return
	}
	text := ""
	if t.Skipped != "" && !t.Failed {
		text = "It had asked: " + clip(oneLine(theQuestion(t.Skipped)), 600) + "\n"
	}
	if w := with.words(); w != "" {
		said = strings.TrimSpace(said + " (attached: " + w + ")")
	}
	if in.through {
		text = "They wrote it in " + planningName + ", the chat over all the projects, which passed it on. " + text
	}
	c.tell(newsAnswered, t, text+"Their words: "+clip(said, 1500))
	c.noteAnswered(t)
	go c.tellNews() // now, if the chat is at work (midNews)
}
