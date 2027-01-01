package main

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

// A chat's question with its context, for the inbox (hgm-bhm8v2). The question stands at the end of a message, and the message was for
// somebody who follows the talk. So the agent gives the parts beside it (brief.go), by `lunokod task context`, in the same turn or for
// one that's open: the server says what's missing. Where it forgot, it's asked for them once, by a message of ours that nobody sees.
//
// And questions grow old (the user, Dec 27: "if they aren't relevant any more, they have to go by themselves"): what the server knows for
// sure it takes away itself (inbox.go, open_question.go); the rest the agent that asked is told to look at, a day after, then after
// three, then a week. What it can't tell stays: a question is never lost in silence.

// quietThread is where these exchanges lie: in the conversation, for the agent, and nowhere in the apps.
const quietThread = "-"

const fromCheck = "Check"

var (
	contextAfter = 2 * time.Minute
	recheckAfter = []time.Duration{24 * time.Hour, 3 * 24 * time.Hour, 7 * 24 * time.Hour}
)

// giveContext is `lunokod task context [q3]`. Without a number its own `question:` tells which it's for: an open one in the same words,
// else the one this turn will end with. Never simply the one that's open: that had another question's context written over its own
// (hgm-7ze6ry). Caller doesn't hold c.mu.
func (c *Chat) giveContext(key, text string) (string, error) {
	b := c.readBrief(text)
	c.mu.Lock()
	defer c.mu.Unlock()
	b, err := takeBrief(b, text, false, &c.returned, func(string) bool { return true })
	if err != nil {
		return "", err
	}
	if key == "" {
		if i := slices.IndexFunc(c.meta.Questions, func(q OpenQuestion) bool { return sameWords(q.Text, b.question) }); i >= 0 {
			key = c.meta.Questions[i].key()
		} else if c.threadNow(&Item{Kind: "turn"}) != quietThread { // there nothing new is asked
			c.context = &b
			s := "Noted, for the question this message of yours ends with. Write that message now, with the question and its ready answers at the end as always; what you gave here isn't shown in the chat, only beside the question in the user's inbox."
			if len(c.meta.Questions) > 0 {
				s += " If you meant a question the user has before them already, give this once more with its number, lunokod task context <number>:"
				for _, q := range c.meta.Questions {
					s += "\n- " + q.key() + ": " + q.quoted()
				}
			}
			return s, nil
		}
	}
	q, err := c.questionBy(key, "context")
	if err != nil {
		return "", err
	}
	if key == "" && q.Brief != nil {
		return "", fmt.Errorf("%s has its context already: %s. To replace it: lunokod task context %s", q.key(), q.quoted(), q.key())
	}
	if c.context != nil && sameWords(c.context.question, b.question) { // given again, now with the number
		c.context = nil
	}
	c.setBrief(q.ID, b)
	return "Noted for " + q.key() + ": " + q.quoted(), nil
}

// readBrief: caller doesn't hold c.mu.
func (c *Chat) readBrief(text string) Brief {
	c.mu.Lock()
	id, dir := c.meta.ID, c.projectDir()
	c.mu.Unlock()
	return readBrief(text, id, func(src string) string { return resolvePicture(src, dir) })
}

// setBrief: caller holds c.mu.
func (c *Chat) setBrief(id string, b Brief) {
	list := slices.Clone(c.meta.Questions)
	for i := range list {
		if list[i].ID == id {
			list[i].Brief = &b
		}
	}
	c.meta.Questions = list
	c.scheduleSave()
	c.emitMeta()
}

// check sends the agent a message of ours that nobody else sees. False: not now.
func (c *Chat) check(note string) bool {
	if !serving.TryRLock() {
		return false
	}
	defer serving.RUnlock()
	c.mu.Lock()
	idle := !c.deleted && !c.down && !restarting.Load() && !c.busy() && len(c.queued)+len(c.heldBack) == 0 && c.compacting == nil && c.meta.Cut == nil && !c.saying && len(c.meta.Telling) == 0 && !c.waitsForLimit()
	_, hit := limitOf(c.meta.Model)
	why, _ := agentFit(c.meta.Model)
	c.mu.Unlock()
	if !idle || hit || why != "" {
		return false
	}
	status, resp := c.send(messageIn{Text: "About the questions the user has before them.", From: fromCheck, thread: quietThread, byAgent: true, quiet: true,
		note: "<lunokod-note>\nThis message is from the app, not from the user, and they see neither it nor what you say to it. " + note + "\nDo nothing else now, and answer with one short word.\n</lunokod-note>"})
	if status != 200 {
		log.Printf("chat %s: couldn't ask about its questions: %v", c.meta.ID[:8], resp)
	}
	return status == 200
}

// askContexts looks for a question whose context the agent didn't give. No lock held.
func (c *Chat) askContexts() {
	c.mu.Lock()
	var q OpenQuestion
	found := false
	for _, x := range c.meta.Questions {
		if x.Brief == nil && !x.Nudged && x.At > 0 && time.Since(time.UnixMilli(max(x.At, x.Ended))) > contextAfter && time.Since(time.UnixMilli(x.At)) < 24*time.Hour {
			q, found = x, true
			break
		}
	}
	c.mu.Unlock()
	if !found || !c.check("The user reads your question "+q.key()+" ("+q.quoted()+") in their inbox, among other projects' questions, where your message isn't. Give its context there: lunokod task context "+q.key()+" <<'EOF', with these parts, in the user's language, the parts' names in English:\n\n"+briefWords+"\n\nThe question and its answers are the ones you asked: repeat them. If the question has become pointless meanwhile, instead: lunokod task unask "+q.key()+" \"<why>\".") {
		return
	}
	c.eachQuestion(func(x *OpenQuestion) {
		if x.ID == q.ID {
			x.Nudged = true
		}
	})
}

func (c *Chat) eachQuestion(f func(*OpenQuestion)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := slices.Clone(c.meta.Questions)
	for i := range list {
		f(&list[i])
	}
	c.meta.Questions = list
	c.scheduleSave()
}

// due: it has waited that long since it was asked, or last looked at. n: how often it was.
func due(at int64, n int) bool {
	return at > 0 && n < len(recheckAfter) && time.Since(time.UnixMilli(at)) > recheckAfter[n]
}

// recheck asks the agent once whether what waits long still has to: the chat's own questions, and those of the project's tasks,
// which its manager knows about. No lock held.
func (c *Chat) recheck() {
	c.mu.Lock()
	var own, tasks []string
	var ids, keys []string
	for _, q := range c.meta.Questions {
		if due(q.At, q.Checked) {
			own, ids = append(own, "- "+q.key()+", asked "+time.UnixMilli(q.At).Format("Jan 2, 15:04")+": "+q.quoted()), append(ids, q.ID)
		}
	}
	if c.ofProject() && !c.isPlanning() {
		for _, t := range c.todos {
			if e := t.asking(); t.Skipped != "" && !t.Failed && t.Talking == nil && due(e, t.Checked) {
				word := ""
				if t.asksPermit() {
					word = " (a step only the user can allow)"
				}
				tasks, keys = append(tasks, "- "+t.Key+" ("+t.name()+"), since "+time.UnixMilli(e).Format("Jan 2, 15:04")+word+": «"+clip(oneLine(theQuestion(t.Skipped)), 400)+"»"), append(keys, t.ID)
			}
		}
	}
	c.mu.Unlock()
	if len(own)+len(tasks) == 0 {
		return
	}
	s := "These questions have waited for the user for long. Look whether each still has to be answered: by what was said in this conversation since, the project as it is, and the tasks (lunokod task show). Only look, change nothing else."
	if len(own) > 0 {
		s += "\n\nYour own:\n" + strings.Join(own, "\n") + "\nOne that is settled for sure, or about what's no longer there: lunokod task unask <number> \"<why, a short sentence for the user>\"."
	}
	if len(tasks) > 0 {
		s += "\n\nOf the project's tasks:\n" + strings.Join(tasks, "\n") + "\nIf what a task asks has surely been decided, or done, since: lunokod task answer <task>, with what decided it and when. If the whole task is surely done or pointless: lunokod task cancel <task>, why on standard input. What only the user can allow or pay for is never yours to answer."
	}
	s += "\n\nIf you aren't sure, leave it as it is: a question too many does less harm than one lost."
	if !c.check(s) {
		return
	}
	log.Printf("chat %s: asked about %d questions that wait for long", c.meta.ID[:8], len(own)+len(tasks))
	c.eachQuestion(func(q *OpenQuestion) {
		if slices.Contains(ids, q.ID) {
			q.Checked++
		}
	})
	c.mu.Lock()
	for i := range c.todos {
		if slices.Contains(keys, c.todos[i].ID) {
			c.todos[i].Checked++
		}
	}
	c.saveTasks()
	c.mu.Unlock()
}

// asking is since when the task's question has been before the user.
func (t Todo) asking() int64 {
	for _, e := range slices.Backward(t.Events) {
		if e.Kind == evAsked || e.Kind == evFailed {
			return e.At
		}
	}
	return t.Created
}

// ---- something the user has to know ----

// maxNotices a day from a chat: what's in the inbox has to be worth looking at.
const maxNotices = 5

const noticeWords = `happened: <what has happened, in plain sentences for somebody who has read nothing else>
then: <what it means for them, and what happens now by itself; several steps as a Markdown list, each on a line of its own: 1. …>
pictures: <only if there's something to see: ![what it shows](path) for each, one in a line; else leave the line out>
question: <the same in one short sentence: a notification shows only this>`

// giveNotice is `lunokod task notify`: something important that needs no answer. It stands in the feed too.
func (c *Chat) giveNotice(text string) (string, error) {
	b := c.readBrief(text)
	b.Kind = needKnow
	bad := b.badPictures()
	for _, s := range b.missing(false) {
		bad = append(bad, s)
	}
	if b.question == "" {
		bad = append(bad, "`question:` isn't there: what it's about, in one short sentence")
	}
	if len(bad) > 0 {
		return "", errors.New("not taken yet:\n- " + strings.Join(bad, "\n- ") + "\nSend it whole once more:\n\n" + noticeWords)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if noticesSince(c.meta.ID, time.Now().Add(-24*time.Hour)) >= maxNotices {
		return "", fmt.Errorf("%d important notices from this chat in a day already: that's the limit. Say it in your message here", maxNotices)
	}
	it := &Item{ID: c.newID("n"), Kind: "notice", Text: oneLine(b.question), State: "important", Input: mustJSON(b)}
	c.put(it)
	addNotice(c, it, b)
	return "The user has it in their inbox, with a notification. Don't repeat it in your message.", nil
}

// questionCommand is what an agent of a chat, of any kind, says about its own questions to the user. false: something else.
func (c *Chat) questionCommand(req localRequest) (string, error, bool) {
	if req.above != nil {
		return "", nil, false
	}
	var answer string
	var err error
	switch req.To {
	case "unask":
		answer, err = c.unask(req.Key, strings.TrimSpace(req.Text))
	case "context":
		answer, err = c.giveContext(req.Key, req.Text)
	case "notify":
		answer, err = c.giveNotice(req.Text)
	case "go":
		answer, err = c.goQuestion(req.Key)
	default:
		return "", nil, false
	}
	return answer, err, true
}

// ---- what the agents are told ----

// inboxRev brought inboxPrompt, for chats of every kind; a task's rules come with it.
const inboxRev = silentRev + 1

const inboxPrompt = `Your questions to the user. The user has an inbox in the app, with what waits for them from all projects. A question of yours that ends with quick replies stands there without your message, and is read by somebody who has read nothing else and has forgotten the rest. So just before you write a message that ends so, give the question's context there, in the user's language, only the names of the parts in English:

lunokod task context <<'EOF'
` + briefWords + `
EOF

The app checks it and tells you what is missing. The chat doesn't show it: write your message as always, with the same question and replies at its end. Keep it to the truth: what you name as following from an answer has to follow.
- The user may ask back under the question, as in comments. That comes to you as a message with a note: answer it at once, the question stays open. Once their words decide it, there or here in the chat: lunokod task go <q3>, then do what they decided.
- A question waits for the user as long as they need, and other work that gets finished meanwhile changes nothing about it. Only if that very choice has been made elsewhere, or the thing it's about doesn't exist any more: lunokod task unask <q3> "<why>".
- Something important that they have to know and needn't answer, and would miss in the chat (money runs out, data was lost, what they rely on has stopped): lunokod task notify, with happened, then and question as above. Seldom: not for a finished task, a progress report or what they have just read here.`

// quotePrompt: the user's words have to be told apart from the agent's (author.go).
const quotePrompt = `Who said what. In the text of a task and in what you pass on to one (lunokod task add, edit, answer, handoff), the user's own words stand as a quote, every line beginning with "> ", word for word, without corrections. Only what they said themselves goes there, never your retelling; what you add stands outside, as yours. The app shows the user what you wrote under your name, the quote in it as theirs.`

const inboxNews = "Questions to the user and their words are handled in a new way.\n\n"

func (c *Chat) askingRules() string {
	if c.isRoom() {
		return ""
	}
	s := inboxPrompt + "\n\n" + picturesPrompt + "\n\n" + quotePrompt + "\n\n" + listPrompt + "\n\n" + checkPrompt + "\n\n" + cleanPrompt
	if c.hasSites() {
		s += "\n\n" + sitePrompt
	}
	if c.hasNow().Others {
		s += "\n\n" + projectLinkPrompt
	}
	return s
}

func (c *Chat) tellInbox() bool { return !c.isRoom() && c.meta.PromptRev < inboxRev }
