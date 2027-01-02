package main

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
)

// A task's text is changed in the project's chat, not by hand in the app (the user, Dec 24): the page's
// Change button opens the chat with the task's ID in the box, and the chat rewrites the text and the title,
// `lunokod task show` and `edit`. One being done gets the new text in its session; one that needs the user
// or is done goes on with their words, `lunokod task answer`.

const editPrompt = `When the user wants a task changed ("in t-k7f3xq add that…"; the app's Change button puts the task's ID at the start of their message), look at its whole text first: lunokod task show <its ID>. If it hasn't been started, write it anew, whole, with what they asked for worked in and the rest kept word for word, and with a title that still fits:

lunokod task edit <its ID> ` + titleArg + ` <<'EOF'
<the whole new text>
EOF

What's attached to it stays, and what's attached to the user's last message is added. If it starts meanwhile, the new text reaches its session by itself. One that is being done, needs the user or is done isn't rewritten: pass on the user's words with lunokod task answer <its ID>; the pictures, files and secrets of their last message go along by themselves. The app shows a card of the changed task: just say in a few words what changed.`

// editRev brought it, for the chats that add tasks.
const editRev = 14

// answerRev: what's attached goes with `lunokod task answer` too (Dec 25). Those that hear of editPrompt now get it there.
const answerRev = 20

const answerNote = "From now on lunokod task answer, too, takes along what's attached to the user's last message, by itself: pictures, files and secrets. In the text only say what they are for."

func (c *Chat) tellAnswers() bool {
	return c.ofProject() && !c.isPlanning() && c.meta.PromptRev >= editRev && c.meta.PromptRev < answerRev
}

func (c *Chat) tellEdits() bool {
	return c.ofProject() && !c.isPlanning() && c.meta.PromptRev < editRev
}

// taskNotes is what's new in the rules on tasks since those the chat has. Caller holds c.mu.
func (c *Chat) taskNotes() []string {
	var out []string
	if c.tellTitles() {
		out = append(out, focusNote(titlesNote))
	}
	if c.tellEdits() {
		out = append(out, focusNote(editPrompt))
	}
	if c.tellCancel() {
		if c.isPlanning() {
			out = append(out, focusNote(cancelHere))
		} else {
			out = append(out, focusNote(cancelPrompt))
		}
	}
	if c.tellAnswers() {
		out = append(out, focusNote(answerNote))
	}
	if c.tellParallel() {
		out = append(out, focusNote(parallelPrompt))
	}
	if c.tellOpenCode() {
		out = append(out, focusNote(openCodeTasksPrompt))
	}
	if c.tellAntigravity() {
		out = append(out, focusNote(antigravityTasksPrompt))
	}
	if c.tellModels() {
		out = append(out, focusNote(modelsWords(c.hasNow())))
	}
	if c.tellManager() {
		out = append(out, focusNote(managerWords(c.hasNow())+"\n\n"+sendPrompt))
	}
	if c.tellSend() {
		out = append(out, focusNote(sendPrompt))
	}
	if c.tellManage() {
		if c.isPlanning() {
			out = append(out, focusNote(manageHere))
		} else {
			out = append(out, focusNote(manageNews+manageWords(c.hasNow())))
		}
	}
	if c.tellLine() {
		if c.isPlanning() {
			out = append(out, focusNote(lineHere))
		} else {
			out = append(out, focusNote(linePrompt))
		}
	}
	if c.tellOrder() {
		if c.isPlanning() {
			out = append(out, focusNote(orderHere))
		} else {
			out = append(out, focusNote(orderNews+orderPrompt))
		}
	}
	if c.tellSilent() {
		out = append(out, focusNote(silentNews+silentPrompt))
	}
	if c.tellWords() {
		if c.isPlanning() {
			out = append(out, focusNote(planningNamed))
		} else {
			out = append(out, focusNote(appWords(c.hasNow())))
		}
	}
	if c.tellKeys() {
		out = append(out, focusNote(keyNews+keyNamed))
	}
	if c.tellLimits() {
		out = append(out, focusNote(limitsPrompt))
	}
	if c.tellPlanning() {
		out = append(out, focusNote(planningNews+planningPrompt))
	}
	return out
}

// showTask is all of a task for the chat's Claude, and what can be done with it. Caller holds c.mu.
func showTask(t *Todo) string { return showTaskBy(t, "") }

// showTask with who does it, for the project's own agents. Caller holds c.mu.
func (c *Chat) showTask(t *Todo) string {
	if t.Done > 0 {
		return showTask(t)
	}
	model, effort := c.doer(*t)
	by := doerLabel(model, effort, "")
	if model == "" || model == claudeNamed {
		by = defaultLabel(effort)
	}
	if t.Model == "" {
		by += ", as the project's chat"
	}
	return showTaskBy(t, by)
}

func showTaskBy(t *Todo, by string) string {
	var b strings.Builder
	how := "not started yet: change it with lunokod task edit"
	switch {
	case t.Cancelled:
		how = "cancelled, it won't be done; if it's wanted after all: lunokod task restore"
	case t.undone():
		how = "done, but the user has had its changes taken out of the project again; it goes on with lunokod task answer"
	case t.Done > 0:
		how = "done: it goes on with lunokod task answer"
	case t.Running:
		how = "being done now: a word to it with lunokod task answer; it's stopped with lunokod task stop"
	case t.Failed:
		how = "failed: it goes on with lunokod task start"
	case t.Skipped != "":
		how = "needs the user: pass on their words with lunokod task answer"
	}
	fmt.Fprintf(&b, "%s, %s\nTitle: %s\n", t.Key, how, t.name())
	if by != "" {
		b.WriteString("Done by: " + by + "\n")
	}
	if t.Pictures+len(t.Files)+t.Secrets > 0 {
		var names []string
		for _, f := range t.Files {
			names = append(names, f.Name)
		}
		fmt.Fprintf(&b, "Attached: %d pictures, %d files %s, %d secrets\n", t.Pictures, len(t.Files), strings.Join(names, ", "), t.Secrets)
	}
	if s := t.sender(); s != "" {
		b.WriteString("Sent by the program " + s + ", not by the user\n")
	}
	b.WriteString("Its text:\n\n" + t.Text)
	came := "What came of it"
	if t.Cancelled {
		came = "Why it was cancelled"
	}
	for _, x := range [][2]string{{"The user's answer, not passed on yet", t.answerWords()}, {"What it needs", t.Skipped}, {came, t.Result}} {
		if x[1] != "" {
			b.WriteString("\n\n" + x[0] + ":\n\n" + x[1])
		}
	}
	if len(t.Made) > 0 {
		b.WriteString("\n\nMade by it outside the project:\n\n" + madeText(t.Made))
	}
	if t.Cancelled {
		if s := strings.TrimSpace(t.cancelNote(false, nil, nil)); s != "" {
			b.WriteString("\n\n" + s)
		}
	}
	return b.String()
}

// setText changes the task's text; what its session has is the old one from here on. Caller holds c.mu.
func (t *Todo) setText(text string, by Author) {
	if text == t.Text {
		return
	}
	was := t.Text
	t.Text, t.Changed = text, t.Sent || t.Running
	t.event(evEdited, text)
	e := &t.Events[len(t.Events)-1]
	e.Was, e.By = was, &by
}

// editTask: `lunokod task edit` in the project's chat. Caller holds c.mu.
func (c *Chat) editTask(req localRequest) (string, error) {
	i := slices.IndexFunc(c.todos, func(t Todo) bool { return strings.EqualFold(t.Key, strings.TrimSpace(req.Key)) })
	if i < 0 {
		if t := c.findTask(req.Key); t != nil && t.Cancelled {
			return "", t.isCancelled()
		} else if t != nil {
			return "", fmt.Errorf("%s is done already: pass on what the user wants with lunokod task answer %s, and it goes on in its session", req.Key, req.Key)
		}
		return "", fmt.Errorf("no task %q in this project (`lunokod task list`)", req.Key)
	}
	t := &c.todos[i]
	if t.Skipped != "" {
		return "", fmt.Errorf("%s was begun and needs the user: pass on what they want with lunokod task answer %s", t.Key, t.Key)
	}
	x, err := readTodoExtra(t.ID)
	if err != nil {
		return "", fmt.Errorf("couldn't read what's attached to it: %v", err)
	}
	had := len(x.Images) + len(x.Paths)
	if err := t.attach(req.attached(c)); err != nil {
		return "", fmt.Errorf("couldn't keep what's attached to the message: %v", err)
	}
	more := t.Pictures+len(t.Files) > had
	if title := taskTitle(req.Title); title != "" {
		t.Title = title
	}
	by := c.chatAuthor()
	if req.above != nil {
		by = Author{Kind: auHQ}
	}
	t.setText(req.Text, by)
	if more && (t.Sent || t.Running) {
		t.Changed = true
	}
	id, key, running := t.ID, t.Key, t.Running
	hint := ""
	if t.Title == "" {
		hint = titleHint
	}
	c.todosChanged()
	c.showCard(id)
	if running {
		if err := c.tellChanged(id); err != nil {
			return "", err
		}
		return key + " is being done already: its session gets the new text. Leave the work to it." + hint, nil
	}
	return "Changed " + key + "." + hint, nil
}

const changedNote = `<lunokod-note>
The user has changed the task you work on. The message below is its whole text as it is now: see what's different from the one you have, take it into account and go on. The task still ends with ` + "`lunokod task done`" + ` or ` + "`lunokod task blocked`" + `.
</lunokod-note>`

// tellChanged gives the session of a task being done its new text, if it has an older one. While the
// task is only being got ready or is to be sent again, startTask does it. Caller holds c.mu.
func (c *Chat) tellChanged(id string) error {
	i := c.todoAt(id)
	if i < 0 || !c.todos[i].Changed || !c.todos[i].Running || c.openingOf(id) {
		return nil
	}
	if j, on := c.auto().lead(id); !on || !j.Sent {
		return nil
	}
	t := &c.todos[i]
	r := getChat(t.Room)
	x, err := readTodoExtra(id)
	if r == nil {
		err = errors.New("its session is gone")
	}
	if err == nil {
		in := t.message(x)
		in.ClientID, in.From, in.note, in.secretIDs = newUUID(), "Tasks", withTakenBack(c.aboutTask(id, changedNote), c.takenBack(id)), nil
		if status, resp := r.say(in); status != 200 {
			err = fmt.Errorf("%v", resp)
			if e, ok := resp.(map[string]string); ok {
				err = errors.New(e["error"])
			}
		} else {
			c.saidMore(id, resp)
		}
	}
	if err != nil {
		log.Printf("chat %s: task %s: its new text: %v", c.meta.ID[:8], t.Key, err)
		return fmt.Errorf("the text is changed, but its session couldn't be told: %w. Pass on what the user wants with lunokod task answer %s", err, t.Key)
	}
	t.Changed = false
	c.todosChanged()
	return nil
}
