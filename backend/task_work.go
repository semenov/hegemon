package main

import (
	"cmp"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// A task is a conversation of its own (the user, Dec 23: as much as possible done by itself from
// the list, "and then I come and check"). It keeps Claude's session, the main steps Claude logs,
// and what came of it. One that needs the user is blocked with its question while the next goes on
// (they're mostly unrelated); the answer puts it first in the queue, back in its own session.

// TaskSession is where a task was worked on, to go back there.
type TaskSession struct {
	ID        string  `json:"id"`
	Told      choices `json:"told,omitzero"`
	PromptRev int     `json:"prompt_rev,omitempty"`
	Tokens    int     `json:"tokens,omitempty"`
	Window    int     `json:"window,omitempty"`
}

type TaskStep struct {
	At   int64  `json:"at"` // unix ms
	Text string `json:"text"`
}

const (
	keepDone = 30 // finished tasks the app's list gets (the store keeps them all)
	// Tasks Claude added that nobody has looked at yet: more would be work making work.
	maxClaudeTasks = 10
)

const justStarting = "The work on it is just starting: try again in a moment"

// asked: the user has just asked for this one, by Start or an answer.
func (t Todo) asked() bool { return t.Go || t.answered() }

// blockTask leaves the task until the user answers. What continues it waits with it; the rest
// goes on. Caller holds c.mu.
func (c *Chat) blockTask(i int, question string, failed bool) {
	t := &c.todos[i]
	t.Running, t.Failed, t.MergeAt = false, failed, 0
	t.Skipped, t.Replies = splitReplies(question)
	if t.Skipped = strings.TrimSpace(t.Skipped); t.Skipped == "" {
		t.Skipped = "It needs you"
	}
	if t.Checked = 0; failed || t.Need != nil && !strings.Contains(t.Skipped, t.Need.Happened) { // of a question before
		t.Need = nil
	}
	kind, how := evAsked, "blocked"
	if failed {
		kind, how = evFailed, "failed"
	}
	t.event(kind, t.Skipped)
	c.endRun(t, how, c.sessionOf(t))
	for _, j := range c.chain(i) {
		c.todos[j].Waits = t.ID
	}
}

// unblock lets the task be taken again, and what waits for it. Caller holds c.mu.
func (c *Chat) unblock(i int) {
	t := &c.todos[i]
	t.Skipped, t.Failed, t.Replies, t.Parked, t.Relay = "", false, nil, false, ""
	t.noPermits()
	c.releaseWaiting(t.ID)
}

func (c *Chat) releaseWaiting(id string) {
	for i := range c.todos {
		if c.todos[i].Waits == id {
			c.todos[i].Waits = ""
			c.todos[i].queuedNow()
		}
	}
}

// finishTask moves the task to the finished ones. Caller holds c.mu.
func (c *Chat) finishTask(id, result string) {
	i := c.todoAt(id)
	if i < 0 {
		return
	}
	t := c.todos[i]
	if t.Model, t.Effort = c.doer(t); engineOf(t.Model) == "" { // who did it, whatever the chat is on later
		t.Model, t.Ran = "", roomModel(t.Room)
	}
	t.Running, t.Skipped, t.Failed, t.Replies, t.Parked, t.Relay = false, "", false, nil, false, ""
	t.Permits = nil
	t.noAnswer()
	if len(t.left()) > 0 {
		madeSoon.Go(func() { tidyMade(time.Now()) }) // so its page says at once what it has removed itself
	}
	t.Result, t.Done = result, time.Now().UnixMilli()
	t.Group = ""
	t.event(evDone, result)
	t.runEnd("done", c.sessionOf(&t))
	undoing := t.Undoing != nil
	t.Undoing = nil
	next := c.chain(i)
	for j := range c.todos { // what continues it goes on in this conversation, whatever comes between
		if n := &c.todos[j]; n.Waits == id || len(next) > 0 && j == next[0] {
			n.Ready, n.Room, n.Session, n.After, n.Continues = true, t.Room, t.Session, "", continued(&t)
			n.queuedNow()
		}
	}
	c.doneTodos = append([]Todo{t}, c.doneTodos...)
	c.releaseWaiting(id)
	c.removeTodo(id)
	c.lookLater(&t)
	if n := len(t.Runs); n > 1 || n > 0 && undoing || len(t.Requests) > 0 { // else nothing of it was there before, nor sent
		c.later(func() { c.lookDone(id) })
	}
}

// forgetDone drops a finished task. Caller holds c.mu.
func (c *Chat) forgetDone(i int) {
	id := c.doneTodos[i].ID
	c.doneTodos = append(append([]Todo{}, c.doneTodos[:i]...), c.doneTodos[i+1:]...)
	os.RemoveAll(filepath.Join(filesDir(c.meta.ID), safeName("u-"+id)))
}

// taskCommand: `lunokod task ...` from Claude: in a task's conversation (r) about that task, in the
// project's chat about any of them (chatCommand).
func (c *Chat) taskCommand(r *Chat, req localRequest) (string, error) {
	how := req.To
	if how == "schedule" {
		return c.scheduleCommand(req, true)
	}
	if how == "made" || how == "keep" || how == "gone" {
		return c.madeCommand(r, req)
	}
	if answer, err, ours := c.answeringCommand(r, how, req); ours {
		return answer, err
	}
	if answer, err, ours := c.talkCommand(r, how, req); ours {
		return answer, err
	}
	switch how {
	case "skip": // sessions started before there was "blocked"
		how = "blocked"
	case "done", "blocked", "stop", "step", "add", "leave":
	case "ask", "need", "answer", "drop", "agreed": // links_say.go
		return c.linkCommand(r, req)
	case "wait":
		r.mu.Lock()
		id := r.meta.Task
		r.mu.Unlock()
		if c.leftToMerge(id, req.Key) {
			return "Noted already, with lunokod task merge: you go on by yourself once it ends. End your turn now with one short sentence.", nil
		}
		c.mu.Lock()
		permits := c.permitsIn(id)
		c.mu.Unlock()
		if permits && len(longRuns(id)) == 0 {
			return "", errors.New("a step of this task waits for the user's Allow, and they're asked only once you report: lunokod task blocked, with a few sentences on what the step is for. What else you wait for comes to you all the same")
		}
		if err := c.mayWait(id, req.Key); err != nil {
			return "", err
		}
		req.Key = ""
	case "run", "runs", "halt": // long.go
		return c.longCommand(r, req)
	case "unask": // a step noted for the user to allow, which it doesn't need
		r.mu.Lock()
		id := r.meta.Task
		r.mu.Unlock()
		return c.unaskPermits(id, strings.TrimSpace(req.Text))
	case "line":
		return lineText(c.meta.ID, req.Key), nil
	case "move":
		return "", errors.New("the order is the project's chat's to change, its manager's")
	case "take":
		return c.takeTasks(r, strings.Fields(req.Key))
	case "show":
		c.mu.Lock()
		t := c.findTask(req.Key)
		text := ""
		if t != nil {
			text = c.showTask(t)
		}
		c.mu.Unlock()
		if t != nil {
			return text, nil
		}
		for _, f := range findTask(req.Key) { // another project's, which it waits for; it locks each chat in turn
			return "In " + f.Project + ", to read only.\n" + showTask(&f.Todo), nil
		}
		return "", fmt.Errorf("no task %q in this project (`lunokod task list`)", req.Key)
	case "list": // two at once found the same bug, and each added a task for it
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.tasksText(50), nil
	case "merge", "land": // copies.go
		r.mu.Lock()
		id, bg := r.meta.Task, len(r.state.Background)
		r.mu.Unlock()
		if how == "merge" {
			return c.askMerge(id, bg)
		}
		if req.Key != "" {
			return c.landInner(id, req.Key)
		}
		return c.landTask(id, req.Hold)
	default:
		return "", errors.New("in a task's own session there are only run, runs, halt, go, take, leave, merge, land, done, blocked, stop, step, add, show, list, and for other projects ask, need, wait, answer, drop and agreed")
	}
	r.mu.Lock()
	id, bg := r.meta.Task, len(r.state.Background)
	r.mu.Unlock()
	var runs []Link
	if how == "wait" || how == "done" || how == "blocked" || how == "stop" {
		runs = longRuns(id)
	}
	if len(runs) > 0 && how != "wait" {
		return "", fmt.Errorf("%s of this task still runs (%s): lunokod task wait, and you go on when it ends; or stop it, if it isn't needed: lunokod task halt %s. Then report", longName(runs[0]), runs[0].Run.Title, longName(runs[0]))
	}
	c.mu.Lock()
	if how == "wait" && needFiles(runs) { // as it is: nobody else gets into its files meanwhile
		defer c.mu.Unlock()
		if bg > 0 {
			return "", fmt.Errorf("%d background task(s) of this session still run, and it closes meanwhile: wait for them, or stop what isn't needed", bg)
		}
		j, on := c.auto().job(id)
		if !on {
			return "This task isn't being done now.", nil
		}
		const end = " End your turn now with one short sentence: this session goes on by itself when there's news."
		switch c.waitOnRuns(j) {
		case "folder":
			return "Noted. The command uses the project's own folder, so no other task that changes files starts till it ends." + end, nil
		case "copies":
			return "Noted. Other tasks that wait keep as many copies of the project as may be, so for now none starts in this one's place." + end, nil
		case "disk":
			return "Noted. The disk is nearly full, so no other copy of the project is made, and none starts in this one's place." + end, nil
		}
		return "Noted. This copy stays yours, as it is." + end, nil
	}
	if how != "add" && how != "step" && (how != "stop" || req.Key != "") || how == "step" && req.Key != "" {
		var err error
		if id, err = c.which(id, req.Key); err != nil {
			c.mu.Unlock()
			return "", err
		}
	}
	if how == "leave" {
		t, dir := Todo{}, c.projectDir()
		if i := c.todoAt(id); i >= 0 {
			t = c.todos[i]
		}
		w, copied := c.workplaceOf(id)
		c.mu.Unlock()
		begun := len(ownCommits(t, w, copied, dir)) > 0
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.leaveTask(id, begun)
	}
	last := len(c.together(id)) < 2 // the session ends with this report
	permits := c.permitsIn(id)
	unlanded := []string(nil)
	dir, t := c.projectDir(), Todo{}
	if _, on := c.auto().job(id); on {
		if i := c.todoAt(id); i >= 0 {
			t = c.todos[i]
		}
	}
	w, copied := c.workplaceOf(id)
	c.mu.Unlock()
	if copied && !last {
		unlanded = ownCommits(t, w, copied, dir)
	}
	if len(unlanded) > 0 && how == "done" {
		return "", fmt.Errorf("commits of %s aren't in %s yet (%s): lunokod task merge, then lunokod task land; then report", t.Key, w.Base, strings.Join(unlanded, ", "))
	}
	if copied && how == "blocked" && !last {
		if underWay(w.Dir) != "" || !w.onBranch() {
			return "", fmt.Errorf("commit the unfinished work of %s to its branch and put %s back on %s for the other tasks; then report", t.Key, w.Dir, w.Branch)
		}
	}
	if copied && how == "done" && last {
		if err := notLanded(w); err != nil {
			return "", fmt.Errorf("the task isn't in %s yet: %v. Commit, then lunokod task merge, then lunokod task land; then report", w.Base, err)
		}
		if err := w.innerLoose(); err != nil {
			return "", fmt.Errorf("%v; then report", err)
		}
		if err := w.unnamed(req.Text); err != nil {
			return "", err
		}
	}
	if copied && (how == "blocked" || how == "wait") && last {
		if op := underWay(w.Dir); op != "" {
			return "", fmt.Errorf("a %s is under way in %s: finish it or undo it (git %s --abort), then report", op, w.Dir, op)
		}
		if dirty, _ := w.dirty(); dirty != "" {
			return "", fmt.Errorf("commit the unfinished work on %s first (this copy is given to the next task), or remove what isn't needed; then report:\n%s", t.Key, clip(dirty, 800))
		}
		if err := w.innerLoose(); err != nil {
			return "", fmt.Errorf("%v; then report", err)
		}
		if t.Group != "" && w.ahead() > 0 && w.onBranch() && hasBranch(w.Main, t.Key) {
			return "", fmt.Errorf("%s has commits that aren't in %s: merge what's finished, and bring the unfinished to %s; then report", w.Branch, w.Base, t.Key)
		}
	}
	if how == "done" {
		if err := unmet(id); err != nil {
			return "", err
		}
		r.mu.Lock()
		again := !r.relisted && runOn(req.Text)
		r.relisted = again // once: the next is taken as it is
		r.mu.Unlock()
		if again {
			return "", errors.New("not taken yet: numbered items stand in a row in one line, which is hard to read on a phone. Make them a Markdown list, each item on a line of its own (1. …), and send the whole report once more")
		}
		if port := unlinkedSite(r.meta.ID, req.Text); port != 0 { // a cheap model forgets it now and then
			return "", fmt.Errorf("not taken yet: you noted the site on port %d, and the report has no link to it. Put one in, [<what it is>](http://localhost:%d/), with the page's own path if it's another, and send the whole report once more. If the user has nothing to look at there, send it as it is", port, port)
		}
	}
	if how == "stop" && t.ReadOnly {
		return "", errors.New("this task changes nothing in the project, so it can't stop the others: report it as done or blocked, and say in the report what's broken")
	}
	var need *Brief
	if how == "blocked" {
		if permits { // the app puts the question (permitReport)
			if _, replies := splitReplies(req.Text); len(replies) > 0 || strings.HasSuffix(theQuestion(req.Text), "?") {
				return "", errors.New("the app puts the question itself: whether the step your automatic review left to the user may run, with that very step and Allow and Deny. An answer to a question of yours would allow nothing. So report again without a question and ready answers, in these parts:\n\n" + permitWords + "\n\nIf the task doesn't need that step, and you ask something else: lunokod task unask \"<why it isn't needed>\", then report")
			}
		}
		if need = req.needs; need != nil && permits {
			return "", errors.New("a step of this task waits for the user's Allow, and they're asked that first: lunokod task blocked, with a few sentences on what the step is for. If the task doesn't need the step: lunokod task unask \"<why>\", then ask for the key")
		}
		var err error
		if need != nil {
		} else if req.Text, need, err = r.takeReport(req.Text, permits, &t, c.meta.Project); err != nil {
			return "", err
		}
	}
	if how == "blocked" || how == "wait" {
		// The next task would be built on this one's unfinished work.
		if bad := t.offBranch(dir); bad != "" {
			return "", fmt.Errorf("the next task starts in this folder, and %s; then report", bad)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.todoAt(id)
	if how == "add" {
		by := "claude"
		if i >= 0 {
			by = cmp.Or(engineOf(c.modelFor(c.todos[i])), by)
		}
		return c.claudeAdds(req, by)
	}
	if _, on := c.auto().job(id); i < 0 || !on && (how != "step" || !c.todos[i].awaitsRun()) {
		return "This task isn't being done now: there's nothing to report on.", nil
	}
	if how == "step" {
		ids := []string{id}
		if req.Key == "" && len(c.together(id)) > 0 { // for all that the session does
			ids = c.together(id)
		}
		for _, id := range ids {
			c.todos[c.todoAt(id)].event(evStep, clip(oneLine(req.Text), maxEntry))
		}
		c.todosChanged()
		return "Logged. Go on.", nil
	}
	if c.unread(r, id) {
		if how == "done" && len(c.together(id)) < 2 {
			c.setJob(id, func(j *Job) { j.Before = clipReport(req.Text, maxReport) })
		}
		return unreadText, nil
	}
	if need != nil {
		c.todos[i].Need = need
	}
	if last = len(c.together(id)) < 2; bg > 0 && (last || how == "stop") {
		return "", fmt.Errorf("%d background task(s) of this session still run, and it closes after the report: wait for them, or stop what isn't needed, then report", bg)
	}
	if isCX(c.modelFor(c.todos[i])) && how != "blocked" {
		req.Text = cxShown(req.Text, false)
	}
	if !last && how != "stop" {
		return c.reportOne(r, id, how, clipReport(req.Text, maxReport)), nil
	}
	if how == "stop" {
		c.passLeadTo(r, id) // it's said by the one named
	}
	c.setJob(id, func(j *Job) { j.Report, j.Said, j.Before = how, clipReport(req.Text, maxReport), "" })
	if how == "wait" {
		return "Noted. End your turn now with one short sentence: this session goes on by itself when there's news.", nil
	}
	return "Noted." + c.todos[i].madeLeft() + " End your turn now with one short sentence.", nil
}

// takeReport is what a blocked task asks, checked (brief.go): as the user reads it, and its parts for the inbox. r is the task's session.
func (r *Chat) takeReport(text string, permit bool, t *Todo, project string) (string, *Brief, error) {
	r.mu.Lock()
	codex, main := r.meta.Engine == engineCodex, folderOf(project)
	r.mu.Unlock()
	if codex {
		text = cxShown(text, false)
	}
	b := readBrief(text, taskPictures(t.ID), func(src string) string { return reportFile(src, main, t.Key) })
	r.mu.Lock()
	defer r.mu.Unlock()
	b, err := takeBrief(b, text, permit, &r.returned, asksClearly)
	if err != nil {
		return "", nil, err
	}
	if !b.named { // as before the parts, after it has gone back often enough
		return text, nil, nil
	}
	if b.Kind == needKnow {
		b.Kind = needDecide
	}
	if permit {
		b.Kind, b.question, b.replies = needAllow, "", nil
	}
	return b.report(), &b, nil
}

// maxReport: a report is kept whole (hgm-aak4ms): at 12000 five lost their middle, and nobody was told. The command itself takes no more.
const maxReport = maxTask

// shownReport is how much of it goes to the apps with every change of the list; and at 1000 the question at its end was cut off.
const shownReport = 12000

// theQuestion is what a blocked task's report asks: its last paragraph, before the quick replies.
func theQuestion(report string) string {
	body, _ := splitReplies(report)
	body = strings.TrimSpace(body)
	return strings.TrimSpace(body[strings.LastIndex(body, "\n\n")+1:])
}

// asksClearly: the report ends with a question the app can set apart, over the rest and in the
// notification (QuickReplies.question takes only plain prose).
func asksClearly(report string) bool {
	q := theQuestion(report)
	_, replies := splitReplies(report)
	return q != "" && utf8.RuneCountInString(q) <= 600 && !mdPrefix.MatchString(q) && !strings.HasPrefix(q, "```") &&
		(len(replies) > 0 || strings.ContainsAny(q, "?？؟"))
}

// clipReport shortens a report in its middle: the question at the end, and the replies, stay.
func clipReport(s string, n int) string { return cutReport(s, n, "") }

// cutReport is that with a mark, in a paragraph of its own, where something is missing.
func cutReport(s string, n int, mark string) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	body, _ := splitReplies(s)
	replies := ""
	if strings.HasPrefix(s, body) {
		replies = s[len(body):]
	}
	body = strings.TrimSpace(body)
	at := strings.LastIndex(body, "\n\n")
	if at < 0 {
		if mark != "" {
			mark = "\n\n" + mark
		}
		return clip(body, n) + mark + replies
	}
	if mark != "" {
		mark = "\n\n" + mark
	}
	q := clip(strings.TrimSpace(body[at:]), n*2/3)
	return clip(strings.TrimSpace(body[:at]), max(0, n-utf8.RuneCountInString(q))) + mark + "\n\n" + q + replies
}

// chatCommand: the project's chat adds tasks, starts them and passes on what the user says.
func (c *Chat) chatCommand(req localRequest) (string, error) {
	if answer, err, ours := c.questionCommand(req); ours {
		return answer, err
	}
	if req.To == "schedule" {
		return c.scheduleCommand(req, false)
	}
	c.mu.Lock()
	if c.isPlanning() {
		c.mu.Unlock()
		return c.planningCommand(req)
	}
	if req.above == nil && (req.Project != "" && req.Project != c.meta.Project || req.To == "list" && req.Key != "" && req.Key != c.meta.Project) {
		c.mu.Unlock()
		return "", errors.New("this chat has only its own project's tasks. Work for another project: lunokod handoff <project>, once the user agreed")
	}
	by := byChat
	if req.above != nil {
		by = byPlanning
	}
	switch req.To { // these take seconds (manage.go)
	case "stop":
		c.mu.Unlock()
		return c.stopTask(req.Key, clip(oneLine(req.Text), 1000), by)
	case "runs":
		c.mu.Unlock()
		return c.chatRuns(req.Key)
	case "halt":
		c.mu.Unlock()
		return c.haltRun(req, by)
	case "line":
		c.mu.Unlock()
		return lineText(c.meta.ID, req.Key), nil
	case "move":
		c.mu.Unlock()
		if isTicket(req.Key) {
			return moveInLine(req, c.meta.ID, by)
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.moveTask(req.Key, req.Place, req.Text, by)
	}
	defer c.mu.Unlock()
	switch req.To {
	case "add":
		return c.claudeAdds(req, "chat")
	case "list":
		if s := c.tasksText(50); s != "" {
			return s, nil
		}
		return "No tasks.", nil
	case "start":
		if req.above == nil && strings.EqualFold(req.Key, "all") {
			return c.letAllGo()
		}
	case "edit":
		return c.editTask(req)
	case "model":
		return c.modelOfTask(req)
	case "later":
		return c.laterCommand(req)
	case "sorted":
		return c.sortedCommand(req)
	case "show", "answer", "cancel", "restore":
	default:
		return "", errors.New("in the project's chat there are add, show, edit, model, answer, start, stop, runs, halt, line, move, cancel, restore, later, sorted, unask and list; the rest is for a task's own session")
	}
	t := c.findTask(req.Key)
	if t == nil {
		return "", fmt.Errorf("no task %q in this project (`lunokod task list`)", req.Key)
	}
	if req.To == "show" {
		return c.showTask(t), nil
	}
	if req.To == "cancel" || req.To == "restore" {
		return c.cancelCommand(t, req)
	}
	if t.Cancelled {
		return "", t.isCancelled()
	}
	alone := req.above == nil && c.turnBy(nil) != "" || req.above != nil && req.above.by != ""
	if alone {
		if err := c.usersHold(t, req.To); err != nil {
			return "", err
		}
	}
	if req.To == "start" {
		if err := c.startsAnyway(t); err != nil {
			return "", err
		}
	}
	id, key := t.ID, t.Key
	if req.above == nil {
		c.linkMoved(t)
	}
	if req.To == "answer" {
		return c.answerFromChat(t, req)
	}
	c.mu.Unlock()
	status, resp := startFrom(c.meta.ID, id, alone)
	c.mu.Lock()
	if e, ok := resp.(map[string]string); status != 200 && ok {
		return "", errors.New(e["error"])
	}
	return "Passed on: the session of " + key + " goes on with it in its turn. Leave the work to it.", nil
}

// findTask is an open or finished task by its key. Caller holds c.mu.
func (c *Chat) findTask(key string) *Todo {
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for i := range list {
			if strings.EqualFold(list[i].Key, strings.TrimSpace(key)) {
				return &list[i]
			}
		}
	}
	return nil
}

// claudeAdds: by is "chat" (the user asked for it there), "claude" or another engine (found on the way). Caller
// holds c.mu.
func (c *Chat) claudeAdds(req localRequest, by string) (string, error) {
	if c.deleted {
		return "", errors.New("no such chat")
	}
	n, found := 0, by != "chat"
	for _, t := range c.todos {
		if t.By == "claude" || t.By == "codex" || t.By == engineOpenCode || t.By == engineAntigravity {
			n++
		}
	}
	if found && n >= maxClaudeTasks {
		return "", fmt.Errorf("%d tasks you added are waiting already: mention this one in your report instead", n)
	}
	t := Todo{ID: newUUID(), Text: req.Text, Title: taskTitle(req.Title), Created: time.Now().UnixMilli(), By: by, Auto: !req.Hold, ReadOnly: req.ReadOnly, Alone: req.Alone && !req.ReadOnly, Agreed: clip(req.Agreed, 2000)}
	if by == "chat" {
		t.Member = req.member(c)
	}
	if req.need != "" {
		t.For = []string{req.need}
	}
	if req.above != nil {
		t.For = []string{req.above.link}
	}
	if req.Why != "" && req.Place == "" && req.Key != "" { // a place was meant
		return "", fmt.Errorf("in add, --after means that it goes on in the session of %s. If it does, leave out --why. If it only comes after it in the list, add it without --after, then lunokod task move <the new ID> --after %s", req.Key, req.Key)
	}
	if req.Place != "" {
		if err := c.canPlace(req, found); err != nil {
			return "", err
		}
	}
	at := len(c.todos)
	if req.Key != "" {
		last := c.findTask(req.Key)
		if last != nil && req.Engine == "" && req.Model == "" { // it goes on in that one's conversation
			if t.Model, t.Effort = last.Model, last.Effort; last.Done > 0 {
				t.Model, t.Effort = c.onceMore(*last)
			}
		}
		switch {
		case last == nil:
			return "", fmt.Errorf("no task %q in this project (`lunokod task list`)", req.Key)
		case last.Cancelled:
			return "", fmt.Errorf("%w; or add this one without --after", last.isCancelled())
		case last.Done > 0: // on in its conversation, in its turn
			t.Follows, t.Ready, t.Room, t.Session, t.Continues = true, true, last.Room, last.Session, continued(last)
		default: // right after it and what else continues it
			t.Follows = true
			i := c.todoAt(last.ID)
			at = i + 1
			if next := c.chain(i); len(next) > 0 {
				at = next[len(next)-1] + 1
			} else if last.Running {
				t.After = last.ID
			}
			if last.Skipped != "" {
				t.Waits = last.ID
			}
		}
	}
	if err := c.pickDoer(&t, req); err != nil { // not named, it goes by the chat's model (modelFor)
		return "", err
	}
	if by == "chat" {
		if err := t.attach(req.attached(c)); err != nil {
			log.Printf("chat %s: a task's attachments: %v", c.meta.ID[:8], err)
		}
	}
	t.event(evAdded, by)
	t.Events[0].Who = cmp.Or(req.needBy, req.sender)
	if req.above != nil {
		t.Events[0].Text = byPlanning
	}
	if t.Agreed != "" {
		t.event(evAgreed, t.Agreed)
	}
	c.todos = slices.Insert(c.todos, at, t)
	c.askedFirst("")
	c.saveTasks() // gives it its key
	if err := c.notKept(t.ID); err != nil {
		return "", err
	}
	order := ""
	if req.Place != "" {
		by := byChat
		if req.above != nil {
			by = byPlanning
		}
		var err error
		if order, err = c.moveTask(c.todos[c.todoAt(t.ID)].Key, req.Place, req.Why, by); err != nil {
			log.Printf("chat %s: a new task's place: %v", c.meta.ID[:8], err)
			order = "It's at the end of the list, though: " + err.Error()
		} else if _, now, ok := strings.Cut(order, " The order now:"); ok {
			order = "The order now:" + now
		}
	}
	if by == "chat" && req.above == nil {
		c.did = append(c.did, didNow{sortedAdded, c.todos[c.todoAt(t.ID)].Key, req.Title + "\n" + req.Text + "\n" + req.Key})
		c.linkMoved(&c.todos[c.todoAt(t.ID)])
		c.saveTasks()
	}
	t = c.todos[c.todoAt(t.ID)]
	card := c.withDoer(t).short()
	c.put(&Item{ID: "task-" + t.ID, Kind: "task", Todo: &card})
	c.todosChanged()
	hint := ""
	if req.named() {
		hint = " It's done by " + c.doerWords(t) + "."
	}
	if t.Title == "" {
		hint += titleHint
	}
	if found {
		by := "found and added by the session of another task"
		if req.needBy != "" {
			by = "asked for by a task of the project " + req.needBy
		} else if req.sender != "" {
			by = fmt.Sprintf("sent by the program %q, not by the user", req.sender)
		}
		c.tell(newsAdded, t, by+". Its text: "+clip(t.Text, 1500))
		if req.sender != "" {
			when := ". It starts by itself in its turn."
			if req.Hold {
				when = ". It waits for the user to start it."
			} else if c.auto().Paused {
				when = ". The tasks there are on hold now: it starts once the user lets them go."
			}
			return "Added to the tasks of " + c.name() + " as " + t.Key + when, nil
		}
		return "Added to the task list as " + t.Key + ". Go on with your own work." + hint, nil
	}
	c.stepSoon()
	when := "It starts by itself in its turn, not before this turn of yours ends."
	if req.above != nil {
		c.tell(newsAdded, t, givenTo+". Its text: "+clip(t.Text, 1500))
		when = "It starts by itself in its turn."
	}
	if c.copies() {
		when = "It starts by itself as soon as there's room, in a copy of the project: what isn't committed here isn't in it."
		if req.Alone {
			when = "It starts by itself once no other task changes files."
		}
	}
	if req.ReadOnly {
		when = "It starts by itself right away, beside the others."
	}
	if req.Hold {
		when = "It waits for the user to start it."
	}
	return "Added as " + t.Key + ". " + when + " Leave the work to it." + hint + after(order), nil
}

// lastAttached is what's attached to the message Claude is answering, by the message's ID: the user may have written
// more than one meanwhile. A task's session is another one and wouldn't see it. The secrets are their IDs. Caller holds c.mu.
func (c *Chat) lastAttached() (out []sentWith) {
	for it := range c.backward() {
		if it.Kind == "turn" || it.Kind == "fresh" {
			break
		}
		if it.Kind != "user" {
			continue
		}
		w := sentWith{item: it.ID, secrets: it.Secrets}
		for n, thumb := range it.Images {
			if data, err := os.ReadFile(imagePath(c.meta.ID, it.ID, n)); err == nil {
				w.images = append(w.images, imageIn{Data: base64.StdEncoding.EncodeToString(data), MediaType: http.DetectContentType(data), Thumb: thumb})
			}
		}
		for _, f := range it.Files {
			p := filepath.Join(filesDir(c.meta.ID), safeName(it.ID), f.Name)
			if _, err := os.Stat(p); err == nil {
				w.paths, w.files = append(w.paths, p), append(w.files, f)
			}
		}
		if len(w.images)+len(w.paths)+len(w.secrets) > 0 {
			out = append(out, w)
		}
	}
	return out
}

type sentWith struct {
	item    string
	images  []imageIn
	paths   []string
	files   []FileRef // of the paths
	secrets []string
}

// attached is what goes along with a command about a task: from the user's message in this chat, or in the one over all
// the projects if it's given there. Caller holds c.mu.
func (r localRequest) attached(c *Chat) []sentWith {
	if r.above != nil {
		return r.above.with
	}
	return c.lastAttached()
}

// member is whose words in the chat a command goes on from; "" if that isn't known. Caller holds c.mu.
func (r localRequest) member(c *Chat) string {
	if r.above != nil {
		return r.above.member
	}
	return c.turnMember()
}

// attach gives the task these pictures and files. Caller holds the chat's mu.
func (t *Todo) attach(with []sentWith) error {
	x, err := readTodoExtra(t.ID)
	if err != nil {
		return err
	}
	for _, w := range with {
		for _, pic := range w.images {
			if slices.ContainsFunc(x.Images, func(im imageIn) bool { return im.Data == pic.Data }) {
				continue
			}
			if t.Thumb == "" {
				t.Thumb = pic.Thumb
			}
			x.Images = append(x.Images, pic)
		}
		for i, p := range w.paths {
			if !slices.Contains(x.Paths, p) {
				x.Paths, t.Files = append(x.Paths, p), append(t.Files, w.files[i])
			}
		}
	}
	t.Pictures = len(x.Images)
	return writeTodoExtra(t.ID, x)
}

// notifyTask tells the phones about a task: how is done, blocked or stop (the whole queue).
// Caller holds c.mu.
// textRu is what a phone in Russian gets: Claude's own words are the same in both.
func (c *Chat) notifyTask(how string, t Todo, text, textRu string) {
	model, _ := c.doer(t)
	n := pushNote{Chat: c.meta.ID, Task: t.ID, Agent: engineOf(model)}
	who := agentName(engineOf(model)) // whose words they are
	switch how {
	case "done":
		if !settings().PushDone {
			return
		}
		n.Title, n.TitleRu, n.Quiet = c.name()+": "+who+" has finished", c.nameRu()+": готово, отчёт "+who, true
		n.Body, n.BodyRu = t.name()+"\n"+pushPreview(text), t.nameRu()+"\n"+pushPreview(textRu)
		n.asks(doSay, answerTo("w", c.meta.ID, t.ID), nil)
	case "blocked":
		n.Title, n.TitleRu = c.name()+": "+who+" asks you", c.nameRu()+": вас спрашивает "+who
		if t.asksPermit() {
			n.Title, n.TitleRu = c.name()+": "+who+" asks for a permission", c.nameRu()+": "+who+" просит разрешения"
		} else if t.Failed {
			n.Title, n.TitleRu = c.name()+" needs you", c.nameRu()+": нужны вы"
		}
		n.Body, n.BodyRu = t.name()+"\n"+pushPreview(theQuestion(text)), t.nameRu()+"\n"+pushPreview(theQuestion(textRu))
		if now := c.anyTask(t.ID); now != nil {
			n.Entry = now.entry(c.meta.ID)
			if now.Need != nil {
				n.Shots = &noteShots{folder: taskPictures(t.ID), list: now.Need.Pictures}
			}
			if now.Need.ask() != nil { // a key typed into a notification would be a message: only the card
			} else if n.asks(doPick, n.Entry, t.Replies); t.asksPermit() {
				n.asks(doAllow, n.Entry, nil)
			}
		}
	case "reply": // the agent's own words, not "needs you" once more
		n.Title, n.TitleRu, n.Quiet = c.name()+": "+who+" answers", c.nameRu()+": отвечает "+who, true
		n.Body, n.BodyRu = t.name()+"\n"+pushPreview(text), t.nameRu()+"\n"+pushPreview(textRu)
		n.asks(doSay, answerTo("w", c.meta.ID, t.ID), nil)
	case "undo": // it waited for its turn, and then didn't go (undo.go)
		n.Title, n.TitleRu = c.name()+": not undone", c.nameRu()+": не получилось"
		n.Body, n.BodyRu = t.name()+"\n"+text, t.nameRu()+"\n"+textRu
	case "review": // the reviewers have written, or decided (requests.go)
		n.Title, n.TitleRu = c.name()+": review", c.nameRu()+": проверка"
		n.Body, n.BodyRu = t.name()+"\n"+pushPreview(text), t.nameRu()+"\n"+pushPreview(textRu)
	case "wait":
		n.Title, n.TitleRu = c.name()+": the tasks wait", c.nameRu()+": задачи ждут"
		n.Body, n.BodyRu = pushPreview(text), pushPreview(textRu)
	default:
		n.Title, n.TitleRu = c.name()+": the tasks stopped", c.nameRu()+": задачи остановились"
		n.Body, n.BodyRu = pushPreview(text), pushPreview(textRu)
		for _, e := range c.entries() {
			if e.Kind == "stopped" {
				n.asks(doGo, e.ID, nil)
			}
		}
	}
	log.Printf("chat %s: task push: %s", c.meta.ID[:8], how)
	notify(n)
}

const taskUsage = `usage, the text on standard input:
  lunokod task add --title "<title>" [--read-only] [--alone] [--after <task>] [--by-hand] [--first | --before <task>, --why "<why>"] [<who>] [--agreed "<what the user said yes to>"]
    <who>, only if the user named it: [--claude | --codex | --opencode | --antigravity] [--model "<name>"] [--effort <level>];
    lunokod models lists the names and the levels
  lunokod task list
  in the chat over all projects: lunokod task list [<project>] [--days <n>]; lunokod task add --project <project>, the rest as above;
    show, edit, model, answer, start, stop, runs, halt, line, move, cancel and restore as below, for a task of any project
  in the project's chat: lunokod task show <task>; lunokod task edit <task> [--title "<title>"], the whole new text;
    lunokod task model <task> <who>, or --as-chat: who does it from now on, nothing on standard input;
    lunokod task move <task> --first | --before <task> | --after <task> | --last, why on standard input: its place in the list
    (here --after is only the place; in add it goes on in that one's session);
    lunokod task answer <task>; lunokod task start <task>, or all: the list goes on that has stopped;
    lunokod task stop <task>, why on standard input: it waits for start; lunokod task runs [<task>]: the long commands, with their processes;
    lunokod task halt <task> <r1, or the number of a process in it>, why on standard input;
    lunokod task line [<name>]: who holds the shared things (lunokod use) and who waits for them, in what order;
    lunokod task move <w-...> --first | --last | --before <w-...> | --after <w-...>, why on standard input: a command's place in that line;
    lunokod task cancel <task>, why on standard input; lunokod task restore <task>;
    lunokod task later [--when <task>]... [--at "2027-01-31 09:00"] "<what to do then>": comes back to you then; alone, the list of it;
    lunokod task sorted <task or p3>... ["<what came of it>"]: a report you've read, or what you had put off, is dealt with;
    lunokod task unask [<q3>] "<why>": takes back a question the user has before them with its buttons, if it has become pointless
    lunokod task context [<q3>]: what the user has to know to answer it, in the parts it names; lunokod task go [<q3>]: their words have decided it;
    lunokod task schedule add, list, show, edit, pause, resume, run, remove: tasks at a set time, once or again and again (alone it says how);
    lunokod task notify: something important that they have to know and needn't answer
  in a question's parts, a blocked report's too, pictures: ![what it shows](path), one in a line, or one beside the ready answer it stands for:
    - → The moon ![](moon.png)
  in a task's own session: lunokod task go [<task>], in a talk with the user, once they have decided;
    lunokod task done, blocked or stop [<task>]; lunokod task step [<task>] "<text>";
    lunokod heavy [--memory 4G] [--disk 10G] -- <command>: a big build or test run, once there's room for it; lunokod load: what's free;
    lunokod make -- <command>: what it makes outside the project is noted for the task; lunokod task made [<kind> <ID>];
    lunokod task keep <ID> "<why>"; lunokod task gone "<what was elsewhere>";
    lunokod task take <task>..., before the work begins, to do others along with it; lunokod task leave <task>;
    a command that takes longer than ten minutes: lunokod task run --title "<what runs>" --then "<what you do then>" [--no-files] -- <command>,
    then lunokod task wait; lunokod task runs; lunokod task halt <r1, or the number of a process in it>; lunokod task line [<name>];
    in a copy of the project: lunokod task merge, then lunokod task land (--hold: nobody else merges until you report);
    other projects: lunokod task ask [<project>]; lunokod task need <project> --title "<title>" [--read-only]; lunokod task wait [<task>];
    lunokod task answer <task>; lunokod task drop <task>; lunokod task agreed`

var unaskKey = regexp.MustCompile(`^[qQ]?\d+$`)

func isKey(s string) bool { return keyRe.FindString(s) == s && s != "" }

// whoFlag takes what names who does the task off the arguments: how many of them it was, 0 for none.
func (r *localRequest) whoFlag(args []string) int {
	if slices.Contains([]string{"--claude", "--codex", "--opencode", "--antigravity"}, args[0]) {
		r.Engine = args[0][2:]
		return 1
	}
	for flag, to := range map[string]*string{"--model": &r.Model, "--effort": &r.Effort} {
		if v, ok := strings.CutPrefix(args[0], flag+"="); ok && strings.TrimSpace(v) != "" {
			*to = v
			return 1
		}
		if args[0] == flag && len(args) > 1 && strings.TrimSpace(args[1]) != "" && !strings.HasPrefix(args[1], "--") {
			*to = args[1]
			return 2
		}
	}
	return 0
}

// placeFlag takes a new task's place in the list off the arguments, as whoFlag; lunokod task move has placeFlags. No --after: in add
// that means something else.
func (r *localRequest) placeFlag(args []string) int {
	if args[0] == "--first" || args[0] == "--last" {
		r.Place = args[0][2:]
		return 1
	}
	if k, ok := strings.CutPrefix(args[0], "--before="); ok && k != "" {
		r.Place = "before " + k
		return 1
	}
	if args[0] == "--before" && len(args) > 1 && !strings.HasPrefix(args[1], "-") {
		r.Place = "before " + args[1]
		return 2
	}
	return 0
}

func (r *localRequest) whyFlag(args []string) int {
	if why, ok := strings.CutPrefix(args[0], "--why="); ok {
		r.Why = why
		return 1
	}
	if args[0] == "--why" && len(args) > 1 {
		r.Why = args[1]
		return 2
	}
	return 0
}

func cmdTask(args []string) error {
	r := localRequest{Cmd: "task"}
	if len(args) == 0 {
		return errors.New(taskUsage)
	}
	r.To, args = args[0], args[1:]
	if r.To == "run" {
		return cmdTaskRun(args)
	}
	if r.To == "schedule" {
		return cmdTaskSchedule(args)
	}
	stdin := true
	switch {
	case r.To == "step" && len(args) > 1 && isKey(args[0]):
		r.Key, r.Text, stdin = strings.ToLower(args[0]), strings.Join(args[1:], " "), false
	case r.To == "made":
		r.Made, stdin = &madeAsk{Pids: ownPids()}, false
		if len(args) > 0 {
			m, err := madeNamed(args)
			if err != nil {
				return err
			}
			r.Made.Things = []MadeThing{m}
		}
	case r.To == "later":
		if err := r.laterArgs(args); err != nil {
			return err
		}
		stdin = false
	case r.To == "sorted":
		if err := r.sortedArgs(args); err != nil {
			return err
		}
		stdin = false
	case r.To == "keep" && len(args) > 1:
		r.Key, r.Text, stdin = args[0], strings.Join(args[1:], " "), false
	case r.To == "gone" && len(args) > 0:
		r.Key, stdin = strings.Join(args, " "), false
	case r.To == "keep" || r.To == "gone":
		return errors.New(madeUsage)
	case r.To == "take" && len(args) > 0:
		r.Key, stdin = strings.Join(args, " "), false
	case r.To == "go" && len(args) < 2:
		r.Key, stdin = strings.Join(args, ""), false
	case (r.To == "leave" || r.To == "drop" || r.To == "wait" || r.To == "halt") && len(args) == 1:
		r.Key, stdin = args[0], false
	case r.To == "unask" && len(args) > 0:
		if r.Key, stdin = args[0], false; unaskKey.MatchString(r.Key) {
			args = args[1:]
		} else { // the only one, and why
			r.Key = ""
		}
		r.Text = strings.Join(args, " ")
	case r.To == "context" && len(args) == 1:
		r.Key = args[0]
	case r.To == "line" && len(args) < 2:
		r.Key, stdin = strings.Join(args, ""), false
	case r.To == "move":
		if !r.placeFlags(args) {
			return errors.New(moveUsage)
		}
		stdin = r.Text == ""
	case r.To == "runs" && len(args) == 1:
		r.Key, stdin = args[0], false
	case r.To == "halt" && len(args) == 2:
		r.Key, r.Part = args[0], args[1]
	case (r.To == "done" || r.To == "blocked" || r.To == "stop" || r.To == "cancel") && len(args) == 1:
		r.Key = args[0]
	case r.To == "step" && len(args) > 0:
		r.Text, stdin = strings.Join(args, " "), false
	case r.To == "list":
		for ; len(args) > 0; args = args[1:] {
			days, ok := strings.CutPrefix(args[0], "--days=")
			if args[0] == "--days" && len(args) > 1 {
				days, ok, args = args[1], true, args[1:]
			}
			if ok {
				n, err := strconv.Atoi(days)
				if err != nil || n < 1 {
					return errors.New(taskUsage)
				}
				r.Days = n
			} else if r.Key == "" && !strings.HasPrefix(args[0], "-") {
				r.Key = args[0]
			} else {
				return errors.New(taskUsage)
			}
		}
		stdin = false
	case (r.To == "unask" || r.To == "merge" || r.To == "land" || r.To == "wait" || r.To == "runs") && len(args) == 0:
		stdin = false
	case r.To == "land" && len(args) == 1 && args[0] == "--hold":
		r.Hold, stdin = true, false
	case (r.To == "start" || r.To == "show" || r.To == "restore" || r.To == "land") && len(args) == 1:
		r.Key, stdin = args[0], false
	case r.To == "ask" && len(args) < 2:
		if len(args) == 1 {
			r.Key = args[0]
		}
	case r.To == "need" && len(args) > 0:
		for ; len(args) > 0; args = args[1:] {
			if args[0] == "--read-only" {
				r.ReadOnly = true
			} else if args[0] == "--title" && len(args) > 1 {
				r.Title, args = args[1], args[1:]
			} else if title, ok := strings.CutPrefix(args[0], "--title="); ok {
				r.Title = title
			} else if r.Key == "" && !strings.HasPrefix(args[0], "-") {
				r.Key = args[0]
			} else {
				return errors.New(taskUsage)
			}
		}
		if r.Key == "" {
			return errors.New(taskUsage)
		}
	case r.To == "answer" && len(args) == 1:
		r.Key = args[0]
	case r.To == "edit" && len(args) > 0:
		r.Key = args[0]
		if args = args[1:]; len(args) == 2 && args[0] == "--title" {
			r.Title = args[1]
		} else if len(args) == 1 && strings.HasPrefix(args[0], "--title=") {
			r.Title = args[0][len("--title="):]
		} else if len(args) > 0 {
			return errors.New(taskUsage)
		}
	case r.To == "model" && len(args) > 1 && !strings.HasPrefix(args[0], "-"):
		r.Key, stdin = args[0], false
		for args = args[1:]; len(args) > 0; {
			n := r.whoFlag(args)
			if n == 0 && args[0] == "--as-chat" {
				r.AsChat, n = true, 1
			}
			if n == 0 {
				return errors.New(taskUsage)
			}
			args = args[n:]
		}
		if r.AsChat && r.named() {
			return errors.New("--as-chat is the chat's own model and level: nothing goes with it")
		}
	case r.To == "add":
		for ; len(args) > 0; args = args[1:] {
			if args[0] == "--by-hand" {
				r.Hold = true
			} else if args[0] == "--read-only" {
				r.ReadOnly = true
			} else if args[0] == "--alone" {
				r.Alone = true
			} else if n := r.placeFlag(args); n > 0 {
				args = args[n-1:]
			} else if n := r.whyFlag(args); n > 0 {
				args = args[n-1:]
			} else if n := r.whoFlag(args); n > 0 {
				args = args[n-1:]
			} else if args[0] == "--title" && len(args) > 1 {
				r.Title, args = args[1], args[1:]
			} else if title, ok := strings.CutPrefix(args[0], "--title="); ok {
				r.Title = title
			} else if args[0] == "--agreed" && len(args) > 1 {
				r.Agreed, args = args[1], args[1:]
			} else if agreed, ok := strings.CutPrefix(args[0], "--agreed="); ok {
				r.Agreed = agreed
			} else if args[0] == "--project" && len(args) > 1 {
				r.Project, args = args[1], args[1:]
			} else if project, ok := strings.CutPrefix(args[0], "--project="); ok {
				r.Project = project
			} else if args[0] == "--after" && len(args) > 1 {
				r.Key, args = args[1], args[1:]
			} else {
				return errors.New(taskUsage)
			}
		}
	case len(args) > 0 || r.To == "drop" || r.To == "take" || r.To == "leave" || r.To == "go" || r.To == "halt" || r.To == "runs" || r.To == "step" || r.To == "start" || r.To == "cancel" || r.To == "restore" || r.To == "answer" || r.To == "show" || r.To == "edit" || r.To == "model":
		return errors.New(taskUsage)
	}
	if stdin {
		var err error
		if r.Text, err = taskFromStdin(); err != nil {
			return err
		}
	}
	return askServer(r)
}

// TaskRow is a task in the list of all projects' (the main screen's Tasks): short, without its steps.
type TaskRow struct {
	Todo
	Chat      string `json:"chat"`
	Project   string `json:"project"` // the chat's name, as in the list
	ProjectID string `json:"project_id,omitempty"`
}

// Finished tasks of all projects in the list: the latest, and all of the last day (Today counts them)
// up to a limit.
const (
	allDone  = 30
	allToday = 150
)

// allTasks is every chat's tasks, then the latest finished ones of the last week. The open ones go by
// project name, as on the screen of all tasks, each project's in its own order: allChats comes from a map,
// in another order each time, and Today's lines jumped with every update.
func allTasks() []TaskRow {
	out := []TaskRow{}
	var done []TaskRow
	week := time.Now().Add(-7 * 24 * time.Hour).UnixMilli()
	for _, c := range allChats() {
		rows := seen(c, "tasks", func() (rows [2][]TaskRow) {
			name := c.name()
			for _, t := range c.todoList() {
				rows[0] = append(rows[0], TaskRow{Todo: c.withDoer(t).short(), Chat: c.meta.ID, Project: name, ProjectID: projectID(c.folderKey())})
			}
			for i, t := range c.doneTodos {
				if t.inReview() {
					rows[0] = append(rows[0], TaskRow{Todo: t.short(), Chat: c.meta.ID, Project: name, ProjectID: projectID(c.folderKey())})
				} else if i < 200 && t.Done > week {
					rows[1] = append(rows[1], TaskRow{Todo: t.short(), Chat: c.meta.ID, Project: name, ProjectID: projectID(c.folderKey())})
				}
			}
			return rows
		})
		out, done = append(out, rows[0]...), append(done, rows[1]...)
	}
	slices.SortStableFunc(out, byProject)
	slices.SortStableFunc(done, func(a, b TaskRow) int { return cmp.Or(cmp.Compare(b.Done, a.Done), byProject(a, b)) })
	day := time.Now().Add(-24 * time.Hour).UnixMilli()
	n := min(len(done), allDone)
	for n < min(len(done), allToday) && done[n].Done > day {
		n++
	}
	return append(out, done[:n]...)
}

func byProject(a, b TaskRow) int {
	return cmp.Or(strings.Compare(strings.ToLower(a.Project), strings.ToLower(b.Project)), strings.Compare(a.Chat, b.Chat))
}

// short is the task for a row: its texts clipped, nothing the row doesn't show.
func (t Todo) short() Todo {
	t.Text, t.Skipped, t.Result = clip(t.Text, 300), clipReport(t.Skipped, 600), clip(t.Result, 400)
	if t.Runs != nil { // else forApp has done it
		t.With, t.Undone, t.Undos = t.withKeys(), t.undoneAt(), nil
	}
	if t.Runs != nil {
		t.Cost = t.cost()
	}
	t.Steps = t.steps() // the last one: what it's at
	t.Steps = t.Steps[max(0, len(t.Steps)-1):]
	t.Events, t.Runs, t.Session, t.Brief, t.Thumb, t.Asked, t.Was, t.Permits = nil, nil, nil, "", "", "", nil, nil
	t.Work, t.Thread, t.Made = nil, nil, nil
	if t.Answering != nil {
		t.Answering = &Answering{At: t.Answering.At}
	}
	if t.Talking != nil {
		t.Talking = &TaskTalk{At: t.Talking.At}
	}
	if t.Awaits == nil && t.Next == nil {
		t.Awaits, t.Next = t.linked()
	}
	t.For, t.Agreed, t.Drafts = nil, "", nil
	return t
}
