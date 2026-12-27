package main

import (
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

// Comments under a question of a chat's (hgm-bhm8v2; the user, Dec 27: "let's make it like comments… I can write there, the agent can,
// so that it's what one is used to"). They're for asking back: the chat's own agent answers, who knows the matter, and the question
// stays open till it's decided. A task has had that before (task_talk.go); this is the same for the chats.
//
// The comments lie in the chat's conversation, since the agent has only one: the user's word and all that the agent says and does about it
// have Item.Thread, the item they're under. The apps don't get those with the chat (forApps), only with the entry (comments.go), so the
// feed doesn't move for them. When the words decide the matter the agent says so (hegemon task go q3); from there on its work stands
// in the feed again.

// threaded: the kinds that go under the question; a card of a task or a request to the user stays in the feed.
func threaded(kind string) bool {
	return slices.Contains([]string{"text", "thinking", "tool", "turn"}, kind)
}

// putThread gives an item its place under a question, if it has one. Caller holds c.mu; old is what's there under its ID.
func (c *Chat) putThread(it, old *Item) {
	switch {
	case old != nil:
		it.Thread, it.Answers = old.Thread, old.Answers
	case it.Kind == "user":
		if w, ok := c.commenting[it.ID]; ok {
			it.Thread, it.Answers = w.thread, w.answers
		}
	case !c.isRoom() && threaded(it.Kind):
		it.Thread = c.threadNow(it)
	}
}

// commented is what a message on its way belongs to.
type commented struct{ thread, answers string }

func (c *Chat) noteComment(itemID string, in messageIn) {
	if in.thread == "" && in.Answers == "" {
		return
	}
	if c.commenting == nil {
		c.commenting = map[string]commented{}
	}
	c.commenting[itemID] = commented{in.thread, in.Answers}
}

// threadNow is what the turn under way is about, if it's only a comment; else, for a text, the comment that came in the middle of it and
// has no answer yet. Caller holds c.mu.
func (c *Chat) threadNow(it *Item) string {
	if it.Parent != "" && it.Kind == "text" {
		return ""
	}
	all, some, said, words := "", false, map[string]bool{}, 0
	mid := ""
	queued := ""
	for x := range c.backward() {
		if x.Kind == "turn" && x.State != "quiet" || x.Kind == "fresh" {
			break
		}
		if x.Kind == "notice" && x.Thread != "" { // decided there: from here on it's work
			return ""
		}
		if x.Kind == "text" && x.Thread != "" && x.Parent == "" {
			said[x.Thread] = true
		}
		if x.Kind != "user" || appSaid(x.From) && x.Thread == "" {
			continue
		}
		if x.State == "queued" {
			queued = x.Thread
			continue
		}
		if words++; x.Thread == "" {
			some = true
		} else if all == "" {
			all = x.Thread
		} else if all != x.Thread {
			some = true
		}
		if x.Thread != "" && mid == "" && !said[x.Thread] {
			mid = x.Thread
		}
	}
	switch {
	case words == 0 && queued != "": // its echo comes with the first words
		return queued
	case words > 0 && !some:
		return all
	case it.Kind == "text":
		return mid
	}
	return ""
}

// forApps is the conversation as the apps show it, without what's under the questions.
func forApps(items []*Item) []*Item {
	if slices.ContainsFunc(items, (*Item).inThread) {
		items = slices.DeleteFunc(slices.Clone(items), (*Item).inThread)
	}
	return signedAll(shownItems(items))
}

// inThread: a notice with Thread stands in the feed, it says that the matter was decided there.
func (it *Item) inThread() bool { return it.Thread != "" && it.Kind != "notice" }

// ---- the user's comment ----

// comment: POST /api/chats/:id/comment, a message with "question", the item it's about.
func comment(id string, body json.RawMessage) (int, any) {
	var in struct {
		messageIn
		Question string `json:"question"`
	}
	if err := json.Unmarshal(body, &in); err != nil || in.Question == "" {
		return 400, errBody("bad request")
	}
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	root := c.find(in.Question)
	if root == nil {
		c.mu.Unlock()
		return 404, errBody("No such question")
	}
	if word := c.askWord(root, in.Text); word != "" && len(in.Images)+len(in.Files)+len(in.Secrets) == 0 {
		c.mu.Unlock()
		return answer(id, mustJSON(map[string]any{"request_id": root.RequestID, "allow": word == permitAllowed}))
	}
	m := in.messageIn
	m.thread, m.Answers, m.Shown = in.Question, "", ""
	if m.ClientID != "" && c.find("u-"+m.ClientID) != nil {
		c.mu.Unlock()
		return 200, map[string]any{"ok": true, "id": "u-" + m.ClientID}
	}
	m.note = c.commentNote(root)
	if root.Kind == "ask" && root.State == "pending" && root.Review == nil {
		if err := c.takeBack(root); err != nil {
			c.mu.Unlock()
			return 502, errBody(err.Error())
		}
	}
	c.mu.Unlock()
	return c.send(m)
}

// askWord: the user's words under a request for a permission are a plain yes or no. Caller holds c.mu.
func (c *Chat) askWord(root *Item, text string) string {
	if root.Kind != "ask" || root.Tool == "AskUserQuestion" || root.State != "pending" && root.State != askHeld {
		return ""
	}
	talk := talkNone
	for it := range c.backward() {
		if it.ID == root.ID {
			break
		}
		if it.Thread != root.ID || it.Parent != "" || it.Kind != "user" && it.Kind != "text" {
			continue
		}
		if talk = max(talk, talkSome); it.Kind == "text" && strings.Contains(it.Text, "?") {
			talk = talkAsks
		}
	}
	return permitWord(text, talk)
}

// commentNote goes with it. Caller holds c.mu.
func (c *Chat) commentNote(root *Item) string {
	what := clip(oneLine(theQuestion(root.Text)), 600)
	q, open := c.questionAt(root.ID)
	stands, key := "It isn't open any more: it was answered, or taken back.", ""
	switch {
	case open:
		what, key = clip(oneLine(q.Text), 600), q.key()
		stands = "It stays open, with its buttons (" + clip(strings.Join(q.Replies, " / "), 300) + "), until they decide."
	case root.Kind == "ask" && (root.State == "pending" || root.State == askHeld):
		what = "may this run: " + clip(askWhat(root), 800)
		if root.Tool == "AskUserQuestion" {
			what = clip(askWhat(root), 800)
		}
		stands = "It stays before them until they press a button, and that comes to you as a message."
	case root.Kind == "notice":
		what, stands = clip(oneLine(root.Text), 600), "It was only for them to know: nothing waits for it."
	}
	s := "The user writes this as a comment under what you asked or told them earlier here: «" + what + "». " + stands + " They read your answer there, on a page with only that question and its comments, often on a phone, and may have forgotten the rest.\n" +
		"- Answer first, before anything else, in one message, short and in plain words, in their language: what they ask, what it means for them, what you advise. No quick replies in it: the question has its own. Look up what you need.\n" +
		"- Asking back is no decision: begin nothing of what the question is about.\n"
	switch {
	case key != "":
		s += "- If their words decide it (“yes, do it”, “the first one”, also “the first one, but not now”): first of all hegemon task go " + key + ", else it stays before them as if they had said nothing. Then do what was decided, and say in the end what came of it. If you can't tell whether they have decided, don't guess: answer, and ask.\n" +
			"- If after what was said the question should be another one, or have other answers: end the message with the new question and its replies as always; it takes the old one's place, comments and all. If it has become pointless: hegemon task unask " + key + " \"<why>\".\n"
	case root.Kind == "ask":
		s += "- Only the button lets that step run, or a plain yes of theirs, which the app reads by itself and which then doesn't come to you: no word of yours does. Don't try the step again meanwhile. If they seem to want it to run, tell them to press Allow.\n"
	default:
		s += "- If they ask for work, treat it as any message of theirs.\n"
	}
	return "<hegemon-note>\n" + s + "</hegemon-note>"
}

func (c *Chat) questionAt(id string) (OpenQuestion, bool) {
	i := slices.IndexFunc(c.meta.Questions, func(q OpenQuestion) bool { return q.ID == id })
	if i < 0 {
		return OpenQuestion{}, false
	}
	return c.meta.Questions[i], true
}

// questionBy is an open one by what the agent calls it, "q3"; the only one without. Caller holds c.mu.
func (c *Chat) questionBy(key, how string) (OpenQuestion, error) {
	list := c.meta.Questions
	if len(list) == 0 {
		return OpenQuestion{}, fmt.Errorf("the user has no question of yours before them: it's answered already, or taken back")
	}
	if key == "" && len(list) == 1 {
		return list[0], nil
	}
	for _, q := range list {
		if strings.TrimPrefix(strings.ToLower(key), "q") == q.key()[1:] {
			return q, nil
		}
	}
	s := "which one? hegemon task " + how + " <number>:"
	for _, q := range list {
		s += "\n- " + q.key() + ": " + q.quoted()
	}
	return OpenQuestion{}, fmt.Errorf("%s", s)
}

// goQuestion is `hegemon task go q3` in a chat: the user's words have decided the question. Only in a turn with a word of theirs.
func (c *Chat) goQuestion(key string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	q, err := c.questionBy(key, "go")
	if err != nil {
		return "", err
	}
	if by := c.turnBy(nil); by != "" {
		return "", fmt.Errorf("the user has said nothing here since: only their own words decide it, and nobody else's")
	}
	words, thread := "", false
	for it := range c.backward() {
		if it.Kind == "turn" && it.State != "quiet" || it.Kind == "fresh" {
			break
		}
		if it.fromUser() || it.Kind == "user" && it.Thread == q.ID {
			words, thread = it.Text, it.Thread == q.ID
			break
		}
	}
	if words == "" {
		return "", fmt.Errorf("the user has said nothing here since: only their own words decide it")
	}
	c.entryClosed(questionEntry(c.meta.ID, q.ID), closedAnswered, words)
	c.closeQuestion(q.ID)
	if thread {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Thread: q.ID, Text: decidedThere + clip(oneLine(words), 300)})
	}
	c.emitMeta()
	log.Printf("chat %s: the user's words have decided its question", c.meta.ID[:8])
	return "Noted: " + q.quoted() + " is decided. Now do what they decided, no more than that.", nil
}

const decidedThere = "You decided in the comments: "

// ---- a request that the agent waits over ----

// While an agent waits for Allow or an answer it hears nothing. So a comment takes the request back from it, with a no that is none, and
// the card stays (askHeld): the button's word then goes to it as a message, and the step, asked for again, goes through once.
const askHeld = "held"

const heldWord = "Nothing is decided yet: the user has a question before they answer, it comes as the next message. The request stays before them. Don't try this again and don't look for a way around it; answer them first. What they decide comes as a message."

// takeBack: caller holds c.mu.
func (c *Chat) takeBack(it *Item) error {
	if err := c.replyAsk(it, false, nil, heldWord); err != nil {
		return err
	}
	cp := *it
	cp.State = askHeld
	delete(c.asks, it.RequestID)
	c.put(&cp)
	if len(c.asks) == 0 {
		c.setStatus("working", "")
	}
	return nil
}

// askWhat is a request in words: the command, or the questions.
func askWhat(it *Item) string {
	var in struct {
		Command   string `json:"command"`
		File      string `json:"file_path"`
		Detail    string `json:"detail"`
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	json.Unmarshal(it.Input, &in)
	if len(in.Questions) > 0 {
		var qs []string
		for _, q := range in.Questions {
			qs = append(qs, q.Question)
		}
		return strings.Join(qs, " / ")
	}
	for _, s := range []string{in.Command, in.File, in.Detail} {
		if s != "" {
			return s
		}
	}
	return it.Tool + " " + string(it.Input)
}

// answerHeld: the user's word on a request that the agent no longer waits over. Caller doesn't hold c.mu.
func (c *Chat) answerHeld(req string, allow bool, answers map[string]string, message string) (int, any) {
	c.mu.Lock()
	var it *Item
	for x := range c.backward() {
		if x.Kind == "ask" && x.RequestID == req && x.State == askHeld {
			it = x
			break
		}
	}
	if it == nil {
		c.mu.Unlock()
		return 200, map[string]bool{"ok": true}
	}
	cp := *it
	note, text := "", strings.TrimSpace(message)
	ru := inRussian(c.lastRequest())
	switch {
	case it.Tool == "AskUserQuestion" && allow:
		var parts []string
		for q, a := range answers {
			parts = append(parts, q+"\n"+a)
		}
		slices.Sort(parts)
		note, text = "The user has now answered the questions you asked them with your question tool.", strings.TrimSpace(strings.Join(parts, "\n\n")+"\n\n"+text)
		cp.State, cp.Answer = "answered", clip(oneLine(strings.Join(answersOnly(answers), ", ")), 500)
	case allow:
		step := Permit{Agent: agentName(c.meta.Engine), Tool: it.Tool, Input: it.Input, Dir: c.projectDir(), At: time.Now().UnixMilli(), State: permitAllowed}
		c.meta.Permits = append(slices.Clone(c.meta.Permits), step)
		c.meta.Permits = c.meta.Permits[max(0, len(c.meta.Permits)-maxPermits):]
		note = "The user has pressed Allow for the step you had asked about. Run exactly this now, to the letter; the app says yes in their name, once:\n" + askWhat(it)
		text, cp.State = strings.TrimSpace(russianOr(ru, "Allow", "Разрешить")+"\n\n"+text), "allowed"
	default:
		note = "The user has said no to the step you had asked about: " + clip(askWhat(it), 500) + "\nLeave it out, and don't look for a way around it."
		text, cp.State, cp.Answer = strings.TrimSpace(russianOr(ru, "Don't allow", "Не разрешаю")+"\n\n"+text), "denied", message
	}
	c.put(&cp)
	c.mu.Unlock()
	status, resp := c.send(messageIn{Text: text, ClientID: "held-" + safeName(req), Answers: it.ID, note: "<hegemon-note>\nThis is from the app. " + note + "\n</hegemon-note>"})
	if status != 200 {
		c.mu.Lock()
		c.put(it)
		c.mu.Unlock()
	}
	return status, resp
}

func answersOnly(answers map[string]string) (out []string) {
	for _, a := range answers {
		out = append(out, a)
	}
	slices.Sort(out)
	return out
}

// takePermit: a step of a chat's that the user has allowed after a talk about it. Once. Caller holds c.mu.
func (c *Chat) takePermit(tool string, input json.RawMessage) bool {
	p := Permit{Tool: tool, Input: input, Dir: c.projectDir()}
	i := slices.IndexFunc(c.meta.Permits, func(had Permit) bool { return had.same(p) })
	if i < 0 {
		return false
	}
	c.meta.Permits = slices.Delete(slices.Clone(c.meta.Permits), i, i+1)
	c.scheduleSave()
	return true
}
