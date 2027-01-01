package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

// A chat's question to the user stays before them until they answer it (hgm-cdvnxa; the user, Dec 26: "it asks me something,
// our answer buttons appear, some events fly into the chat, the buttons hide, it asks again in a slightly different form… I'm about
// to press, messages come again, and now it doesn't ask and shows no buttons"). The buttons were a property of the last message, so
// any news took them away, and whether the question came back was up to the agent.
//
// Now a question with ready answers is the chat's own state (ChatMeta.Questions), and the app keeps it over the field. News of tasks,
// other projects' messages, tasks' questions, programs: none of them touches it. It goes when the user answers, by a button or in
// words, puts it away with the cross, or has answered it in the task it was about; or when the agent takes it back (hegemon task
// unask), since the news made it pointless.

// OpenQuestion is one the user hasn't answered.
type OpenQuestion struct {
	ID      string    `json:"id"`   // the item it ends
	N       int       `json:"n"`    // q3 for the agent: a number of its own, places in the list change
	Text    string    `json:"text"` // the question alone (theQuestion)
	Replies []string  `json:"replies"`
	At      int64     `json:"at"`              // unix ms
	Began   int64     `json:"began,omitempty"` // its turn did, and ended
	Ended   int64     `json:"ended,omitempty"`
	Brief   *Brief    `json:"brief,omitempty"`    // its context, for one who has read nothing else (context.go)
	Shown   []Picture `json:"pictures,omitempty"` // the message's (question_pictures.go)
	Msg     string    `json:"msg,omitempty"`      // the comment that asks it now, if it changed there (threads.go)
	Nudged  bool      `json:"nudged,omitempty"`   // the agent was asked for its context
	Checked int       `json:"checked,omitempty"`  // and whether it still stands, so often
	Doubted bool      `json:"doubted,omitempty"`  // it took it back over some news, and was asked whether that's so
}

const (
	maxOpen     = 5
	reopenAfter = 3 * 24 * time.Hour // backfillQuestions
)

func (q OpenQuestion) key() string { return fmt.Sprintf("q%d", q.N) }

func (q OpenQuestion) quoted() string { return "«" + clip(oneLine(q.Text), 500) + "»" }

func (q OpenQuestion) same(o OpenQuestion) bool {
	return sameWords(q.Text, o.Text) || sameReplies(q.Replies, o.Replies)
}

func sameWords(a, b string) bool {
	plain := func(s string) string {
		return strings.ToLower(strings.Join(strings.Fields(strings.NewReplacer("*", "", "`", "").Replace(s)), " "))
	}
	return plain(a) == plain(b)
}

// openQuestion takes up what the turn that has just ended asked. A question of the turn with the user comes first, it's what
// they talk about; one asked over some news goes after those that wait, so that nothing changes under a finger. Caller holds c.mu.
func (c *Chat) openQuestion(turn *Item) {
	if c.isRoom() {
		return
	}
	c.meta.Holds = true
	c.keysCame()
	if turn.State == "quiet" {
		return
	}
	q, ok := c.askedIn(turn)
	brief := c.context
	c.context = nil
	if !ok {
		if i := slices.IndexFunc(c.meta.Questions, func(o OpenQuestion) bool { return o.ID == turn.Thread && o.Brief == nil }); brief != nil && i >= 0 {
			c.setBrief(turn.Thread, *brief)
		}
		return // for no other question: nobody knows whose it is, and one without is asked about (askContexts)
	}
	q.Brief = brief
	byUser := c.turnBy(turn) == ""
	list := slices.Clone(c.meta.Questions)
	i := slices.IndexFunc(list, func(o OpenQuestion) bool { return turn.Thread != "" && o.ID == turn.Thread })
	if turn.Thread != "" { // asked anew in the comments: the same entry, with all that was said under it
		q.Msg, q.ID = q.ID, turn.Thread
	} else {
		i = slices.IndexFunc(list, q.same)
	}
	if i >= 0 {
		if byUser || slices.Equal(list[i].Replies, q.Replies) {
			q.N = list[i].N
			if q.Brief == nil && (turn.Thread != "" || sameWords(q.Text, list[i].Text)) {
				q.Brief = list[i].Brief
			}
			if turn.Thread == "" && c.commented(list[i].ID) { // its comments stay with it
				q.Msg, q.ID = q.ID, list[i].ID
			}
			list[i] = q
		} // else asked again over news, with other buttons: the user has the first ones before them
	} else {
		c.meta.QuestionN++
		q.N = c.meta.QuestionN
		if byUser {
			list = append([]OpenQuestion{q}, list...)
		} else {
			list = append(list, q)
		}
	}
	c.meta.Questions = list[:min(len(list), maxOpen)]
	c.scheduleSave()
	for _, o := range c.meta.Questions {
		if o.ID == q.ID && o.Msg == q.Msg {
			c.showsPictures(o)
		}
	}
	if q.Brief == nil {
		time.AfterFunc(contextAfter+time.Second, c.askContexts)
	}
}

// commented: something was said under it. Caller holds c.mu.
func (c *Chat) commented(id string) bool {
	return slices.ContainsFunc(c.items, func(it *Item) bool { return it.Thread == id })
}

// askedIn is the question with ready answers a turn asked, though something else may have been written after it. Caller holds c.mu.
func (c *Chat) askedIn(turn *Item) (q OpenQuestion, ok bool) {
	for it := range c.backward() {
		if it.ID == turn.ID {
			continue
		}
		if it.Kind == "turn" && it.State != "quiet" || it.Kind == "fresh" {
			break
		}
		if ok {
			q.Began = it.TS.UnixMilli()
			continue
		}
		if it.usersOwn() && !it.event() || it.Kind == "ask" { // they've said something since
			break
		}
		if it.Kind == "text" && it.Parent == "" && !it.Veiled && it.Settled == "" && it.Thread == turn.Thread {
			if _, replies := splitReplies(it.Text); len(replies) > 0 {
				q = OpenQuestion{ID: it.ID, Text: theQuestion(it.Text), Replies: replies, At: it.TS.UnixMilli(), Began: it.TS.UnixMilli(), Ended: turn.TS.UnixMilli()}
				ok = true
			}
		}
	}
	return q, ok
}

// event: no word of the user's, but news, another project's or task's message, a program's.
func (it *Item) event() bool {
	return newsItem(it.ID) || strings.HasPrefix(it.ID, "u-"+replyItem) || strings.HasPrefix(it.ID, "u-"+askItem)
}

// closeQuestion: false if it isn't open. Caller holds c.mu.
func (c *Chat) closeQuestion(id string) bool {
	n := len(c.meta.Questions)
	c.meta.Questions = slices.DeleteFunc(slices.Clone(c.meta.Questions), func(q OpenQuestion) bool { return q.ID == id })
	if len(c.meta.Questions) == n {
		return false
	}
	c.scheduleSave()
	return true
}

// ---- the user's answer ----

// answersQuestion looks which question a message of the user's answers, takes it off, and tells the agent what it can't see
// itself. Any words of theirs take off the one they had before them: whether that was the answer only the agent can tell, and if it
// wasn't, it asks again. True if something changed. Caller holds c.mu.
func (c *Chat) answersQuestion(in *messageIn) bool {
	if c.isRoom() || strings.HasPrefix(strings.TrimSpace(in.Text), "/") {
		return false
	}
	var notes []string
	changed := false
	if len(c.meta.Dropped) > 0 {
		notes = append(notes, "The user has put away without an answer: "+strings.Join(c.meta.Dropped, ", ")+". Don't ask that again unless they come back to it.")
		c.meta.Dropped, changed = nil, true
	}
	if in.From == "" && !in.byAgent && !in.quiet && !in.given && !in.again && !in.resent && !in.Task && in.thread == "" {
		note, did := c.takeAnswer(in)
		if changed = changed || did; note != "" {
			notes = append(notes, note)
		}
	}
	if len(notes) > 0 {
		in.note = strings.TrimSpace(in.note + "\n\n<hegemon-note>\nThis is from the app. " + strings.Join(notes, "\n") + "\n</hegemon-note>")
	}
	if in.note != "" {
		in.note = c.withQuestions(in.note)
	}
	return changed
}

// takeAnswer is answersQuestion for the one question. Caller holds c.mu.
func (c *Chat) takeAnswer(in *messageIn) (note string, did bool) {
	list := c.meta.Questions
	at := func(id string) int {
		return slices.IndexFunc(list, func(q OpenQuestion) bool { return id != "" && q.ID == id })
	}
	seen := c.lastSaid()
	i, tapped := at(in.Answers), in.Answers != ""
	if i < 0 && tapped { // taken off meanwhile, on another device or by the agent: they answered it all the same
		if it := c.find(in.Answers); it != nil && it.ID != seen {
			in.re = clip(theQuestion(it.Text), 600)
			return tapNote(in.re), true
		}
		return "", false
	}
	if len(list) == 0 {
		return "", false
	}
	if i < 0 { // typed; an older app sends its buttons like that too
		order := []int{at(in.Shown), at(seen)}
		for n := range list {
			order = append(order, n)
		}
		order = slices.DeleteFunc(order, func(n int) bool { return n < 0 })
		i = order[0]
		if j := slices.IndexFunc(order, func(n int) bool { return slices.Contains(list[n].Replies, strings.TrimSpace(in.Text)) }); j >= 0 {
			i, tapped = order[j], true
		}
	}
	q := list[i]
	if !tapped {
		if (q.ID == seen || q.Msg != "" && q.Msg == seen) && !strings.ContainsAny(in.Text, "?？؟") {
			c.entryClosed(questionEntry(c.meta.ID, q.ID), closedAnswered, in.Text)
			c.closeQuestion(q.ID)
			return "The user had this question of yours before them as they wrote this: " + q.quoted() + ". The app has taken it off. If this isn't an answer to it and you still need one, ask it again at the end of your message, in the same words and with the same replies.", true
		}
		return "The user has this question of yours before them as they write this: " + q.quoted() + ". It stays there with its buttons. If what they write decides it: hegemon task go " + q.key() + ", then do that. If not, answer what they write, and don't ask the question again.", false
	}
	c.entryClosed(questionEntry(c.meta.ID, q.ID), closedAnswered, in.Text)
	c.closeQuestion(q.ID)
	in.Answers = q.ID
	if q.ID != seen {
		in.re = clip(q.Text, 600)
		return tapNote(in.re), true
	}
	return "", true
}

func tapNote(question string) string {
	return "The user has answered this question of yours, asked earlier: «" + clip(oneLine(question), 500) + "». What follows is the answer to it, not to anything said since."
}

// lastSaid is the last thing the agent said or was told, if it was words of its own: then a "Yes" can only be about that. Caller holds c.mu.
func (c *Chat) lastSaid() string {
	for it := range c.backward() {
		if it.Thread != "" {
			continue
		}
		if it.Kind == "fresh" || it.Kind == "user" && it.State != "queued" {
			return ""
		}
		if it.Kind == "text" && it.Parent == "" {
			return it.ID
		}
	}
	return ""
}

// dropQuestion: the user has put one away with the cross.
func dropQuestion(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	var in struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &in); err != nil || in.ID == "" {
		return 400, errBody("bad request")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := slices.IndexFunc(c.meta.Questions, func(q OpenQuestion) bool { return q.ID == in.ID }); i >= 0 {
		c.meta.Dropped = append(slices.Clone(c.meta.Dropped), c.meta.Questions[i].quoted())
		c.entryClosed(questionEntry(id, in.ID), closedDropped, "")
		c.closeQuestion(in.ID)
		c.emitMeta()
	}
	return 200, map[string]bool{"ok": true}
}

// ---- what the agent is told ----

// With none held, a question without ready answers may still wait in the chat: only the agent knows of it.
const (
	askAgain    = "If the user still has a question of yours to answer here, ask it again at the end of what you write."
	askAgainCut = "If you were asking the user something, ask again."
)

// withQuestions puts the open questions into a note that would have the agent ask again. Caller holds c.mu.
func (c *Chat) withQuestions(note string) string {
	if len(c.meta.Questions) == 0 {
		return note
	}
	held := c.questionsWord()
	note = strings.Replace(note, askAgain, held, 1)
	return strings.Replace(note, askAgainCut, askAgainCut+" But not this: "+held, 1)
}

func (c *Chat) questionsWord() string {
	list := c.meta.Questions
	what, it, keys := "this question of yours", "it", list[0].key()
	if len(list) > 1 {
		what, it, keys = "these questions of yours", "them", "<number>"
	}
	s := "The user still has " + what + " before them, with the buttons: the app keeps " + it + " there until they answer, whatever you write.\n"
	for _, q := range list {
		s += "- " + q.key() + ": " + q.quoted()
		if q.Brief.ask() != nil {
			s += " (a card with a field to paste it into)"
		} else {
			s += " (" + clip(strings.Join(q.Replies, " / "), 300) + ")"
		}
		s += "\n"
	}
	return s + "So don't ask " + it + " again, in these words or others, don't repeat the replies, and don't say that you wait for an answer. Leave " + it + " alone, too, when the news are about something else. Only when what you're told here answers one of them itself, or what it asks about is done already or no longer there, take that one back, even if there's nothing else to do or say: run `hegemon task unask " + keys + " \"<what in the news has answered it>\"`, which the user sees, or they would answer it for nothing. That a question isn't about the task in the news is no reason. If another is needed instead, ask that at the end of your message as always; a question about something else too."
}

// unask is the agent taking a question back. It has to say why, and the user reads that: without it GPT-6 Luna took back every other
// one just because the news were about something else.
func (c *Chat) unask(key, why string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := c.meta.Questions
	if len(list) == 0 {
		return "", errors.New("the user has no question of yours before them: it's answered already, or taken back")
	}
	i := slices.IndexFunc(list, func(q OpenQuestion) bool {
		return strings.EqualFold(strings.TrimPrefix(strings.ToLower(key), "q"), q.key()[1:])
	})
	if key == "" && len(list) == 1 {
		i = 0
	}
	if i < 0 {
		s := "which one? hegemon task unask <number>:"
		for _, q := range list {
			s += "\n- " + q.key() + ": " + q.quoted()
		}
		return "", errors.New(s)
	}
	q := list[i]
	if why == "" {
		return "", fmt.Errorf("not taken back: %s stays before the user until they answer. Only if it's answered already or what it asks about is gone, say what has done that: hegemon task unask %s \"<why>\". The user reads it. That other work came up is no reason: then leave it", q.quoted(), q.key())
	}
	if c.turnBy(nil) != "" && !q.Doubted { // GPT-6 Luna: "the delivery page is ready, so the color of the buttons isn't needed any more" (hgm-bhm8v2)
		c.meta.Questions = slices.Clone(list)
		c.meta.Questions[i].Doubted = true
		c.scheduleSave()
		return "", fmt.Errorf("not taken back, the user still has it before them: %s Ready answers: %s. Only they choose between these. That some work is finished doesn't choose for them, and a question that nobody needs to hurry with stays: so leave it, that's right in most cases. The news themselves are another matter: tell the user of them as you would have, above all if they asked to hear of it. The one exception: the news says outright which of these answers it has become, or that the very thing asked about is gone. Then run the command once more, with those words of the news as the reason", q.quoted(), clip(strings.Join(q.Replies, " / "), 300))
	}
	c.entryClosed(questionEntry(c.meta.ID, q.ID), closedTaken, clip(oneLine(why), 300))
	c.closeQuestion(q.ID)
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "The chat took its question back: " + clip(oneLine(why), 300)})
	c.emitMeta()
	log.Printf("chat %s: the agent took its question back", c.meta.ID[:8])
	return "Taken back, the user doesn't have it before them any more: " + q.quoted(), nil
}

// ---- from before ----

// backfillQuestions: chats from before the server held the questions get the one that waits, though news came after it.
func backfillQuestions() {
	for _, c := range chats {
		if c.meta.Holds || c.isRoom() {
			continue
		}
		c.meta.Holds = true
		ended, last := false, true
		for it := range c.backward() {
			if it.usersOwn() && !it.event() || it.Kind == "fresh" || it.Kind == "ask" || !last && time.Since(it.TS) > reopenAfter {
				break
			}
			if it.Kind == "turn" {
				ended = true
			}
			if it.Kind != "text" || it.Parent != "" || it.Veiled || !ended {
				continue
			}
			if _, replies := splitReplies(it.Text); len(replies) > 0 {
				if it.Settled == "" {
					c.meta.QuestionN = 1
					c.meta.Questions = []OpenQuestion{{ID: it.ID, N: 1, Text: theQuestion(it.Text), Replies: replies, At: it.TS.UnixMilli(), Began: it.TS.UnixMilli()}}
				}
				break
			}
			last = false
		}
		c.writeLocked()
	}
}
