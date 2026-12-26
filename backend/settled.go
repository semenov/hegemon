package main

import (
	"log"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The same question in two places (hgm-jw4c25; the user, Dec 25: "I've just answered that in the task, I come to the
// chat and see this message, it's confusing"). A task asks the user, and the project's chat asks them about it too. Once
// they've answered in the task, the chat's question is marked (Item.Settled) and the app puts its buttons out. And a chat that is still
// at work hears of the answer at once, not after its turn (midNews), so that it doesn't ask at all.
//
// The other way round needs nothing: an answer passed on with hegemon task answer unblocks the task.

// answeredTask is a question of a task's that the user has answered in the task itself.
type answeredTask struct {
	id, key, title string
	asked, at      int64 // unix ms
	replies        []string
}

// noteAnswered: caller holds c.mu; t is as it was before the answer.
func (c *Chat) noteAnswered(t Todo) {
	if t.Skipped == "" || t.Failed {
		return // it hadn't asked anything
	}
	a := answeredTask{id: t.ID, key: strings.ToLower(t.Key), title: t.Title, at: time.Now().UnixMilli(), replies: t.Replies}
	for _, e := range t.Events {
		if e.Kind == evAsked {
			a.asked = e.At
		}
	}
	c.answered = append(c.answered, a)
	c.answered = c.answered[max(0, len(c.answered)-20):]
	c.settleQuestion()
}

// settleQuestion marks the chat's last question if the user has answered it in the task it was about. Called when they
// answer there, and when a turn ends: they may have answered while the question was being written. Caller holds c.mu.
func (c *Chat) settleQuestion() {
	if c.isRoom() || len(c.answered) == 0 {
		return
	}
	defer c.settleOpen()
	var q *Item
	theirs := exchanges(c.items)
	var began, ended int64 // of its turn
	for it := range c.backward() {
		if it.Veiled || it.Parent != "" || theirs[it.ID] {
			continue
		}
		if q == nil {
			switch it.Kind {
			case "turn":
				ended = it.TS.UnixMilli()
			case "user", "fresh":
				return
			case "text":
				if ended == 0 { // it's still at it
					return
				}
				q = it
			}
		} else if it.Kind == "turn" && it.State != "quiet" || it.Kind == "fresh" {
			break
		}
		if q != nil {
			began = it.TS.UnixMilli()
		}
	}
	if q == nil || q.Settled != "" {
		return
	}
	for _, a := range slices.Backward(c.answered) {
		if a.at < began || a.asked > ended || !c.asksAbout(q.Text, a, began) {
			continue
		}
		c.markSettled(q, a)
		return
	}
}

// settleOpen does the same for the questions the app still holds though other words came after them. Caller holds c.mu.
func (c *Chat) settleOpen() {
	for _, q := range slices.Clone(c.meta.Questions) {
		it := c.find(q.ID)
		if it == nil {
			continue
		}
		for _, a := range slices.Backward(c.answered) {
			if a.at >= q.Began && (q.Ended == 0 || a.asked <= q.Ended) && c.asksAbout(it.Text, a, q.Began) {
				c.markSettled(it, a)
				break
			}
		}
	}
}

func (c *Chat) markSettled(q *Item, a answeredTask) {
	if c.closeQuestion(q.ID) {
		c.emitMeta()
	}
	if c.item(q.ID) != nil {
		cp := *q
		cp.Settled = a.key
		c.put(&cp)
	}
	log.Printf("chat %s: its question was answered in the task %s", c.meta.ID[:8], a.key)
	news := slices.Clone(c.meta.News)
	for i, n := range news {
		if n.ID == a.id && n.What == newsAnswered {
			news[i].Text += "\n" + settledWord
			c.meta.News = news
			break
		}
	}
}

const settledWord = "Your question here was about this, so the app has put out the buttons under it. If it asked for something else too, ask that again."

// asksAbout: whether the chat's question is the one the task asked. Only where that's plain: buttons put out under
// another question would be worse than ones left. Either the task is the last one the message names, and the only one
// of those named that waited for the user; or, with none named, its title is there or the answers are the same.
// Caller holds c.mu.
func (c *Chat) asksAbout(text string, a answeredTask, began int64) bool {
	body, replies := splitReplies(text)
	if len(replies) == 0 {
		return false
	}
	low := strings.ToLower(body)
	keys := findKeys(low)
	if len(keys) == 0 {
		return utf8.RuneCountInString(a.title) >= 10 && strings.Contains(low, strings.ToLower(a.title)) || sameReplies(replies, a.replies)
	}
	last := slices.MaxFunc(keys, func(x, y string) int { return strings.LastIndex(low, x) - strings.LastIndex(low, y) })
	if last != a.key {
		return false
	}
	return !slices.ContainsFunc(keys, func(k string) bool {
		if k == a.key {
			return false
		}
		t := c.findTask(k)
		return t != nil && t.Skipped != "" || slices.ContainsFunc(c.answered, func(b answeredTask) bool { return b.key == k && b.at >= began })
	})
}

// sameReplies: the same answers in any order, and more than a yes and a no, which fit any question.
func sameReplies(a, b []string) bool {
	plain := func(list []string) (out []string) {
		for _, s := range list {
			out = append(out, strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " "))
		}
		slices.Sort(out)
		return out
	}
	x, y := plain(a), plain(b)
	return len(x) > 1 && slices.Equal(x, y) && utf8.RuneCountInString(strings.Join(x, "")) >= 24
}

// ---- in the middle of an answer ----

// midNews is what the agent should hear before its turn ends: the user has answered a task, which the chat may be about
// to ask them about. Only in a turn of theirs, and between steps: words being written can't be changed any more.
// Caller holds c.mu.
func (c *Chat) midNews() (now, rest []TaskNews) {
	if !c.busy() || c.state.Status != "thinking" && c.state.Status != "working" || c.deleted || c.down || restarting.Load() ||
		c.saying || len(c.meta.Telling) > 0 || c.meta.Cut != nil || len(c.queued)+len(c.heldBack) > 0 || c.compacting != nil || !c.usersTurn() ||
		slices.ContainsFunc(c.items, func(it *Item) bool { return it.Kind == "ask" && it.State == "pending" }) {
		return nil, nil
	}
	for _, n := range c.meta.News {
		if n.What == newsAnswered {
			now = append(now, n)
		} else {
			rest = append(rest, n)
		}
	}
	return now, rest
}

// usersTurn: the agent is answering the user, not going on by itself. Caller holds c.mu.
func (c *Chat) usersTurn() bool {
	if c.turnBy(nil) != "" {
		return false
	}
	for it := range c.backward() {
		if it.Kind == "user" || it.Kind == "turn" && it.State != "quiet" || it.Kind == "fresh" {
			return it.Kind == "user"
		}
	}
	return false
}

func midNote(news []TaskNews) string {
	var told []string
	for _, n := range news {
		told = append(told, "- "+time.UnixMilli(n.At).Format("15:04")+" "+n.words())
	}
	return "<hegemon-note>\nThis is from the app and came while you're at work here; the user hasn't written in this chat. Go on with what you're doing and answer them as you would have, without mentioning this note.\n\n" +
		strings.Join(told, "\n") +
		"\n\nSo don't ask them that here any more, and don't say that the task waits for it. Only if your answer was finished already when this came, reply with the single word " + silentWord + " and nothing else. What follows this note is only the task's name.\n</hegemon-note>"
}

// newsAfter: a turn has ended without taking the news sent into it: they belong to the next one, so they come after its
// end. True if nothing else waits, so that the turn is told of now as any other. Caller holds c.mu.
func (c *Chat) newsAfter() bool {
	it := c.item(c.meta.TellingID)
	if it == nil || it.State != "queued" || !it.Veiled {
		return false
	}
	c.del(it.ID)
	c.put(it)
	return len(c.queued) == 1 && c.queued[0] == it.ID
}

// answeredBefore: a turn of the user's is over, and the agent goes on only to take the news. They hear of the answer
// now: the turn after it is silent. Caller holds c.mu.
func (c *Chat) answeredBefore(turn *Item, stopped bool) {
	if !c.isRoom() && c.newsAfter() && !stopped && turn.State != "quiet" {
		c.notifyAnswer(turn)
	}
}
