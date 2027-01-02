package main

import (
	"encoding/base64"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// What a restart cuts off goes on by itself after it (Dec 24, when the restart asked for came to wait a
// minute, not ten: until then an answer cut off in a chat stayed so). A task is taken up by the queue
// (auto.go: "Go on with the task."); a chat is told to go on, and a message its engine hadn't taken yet is sent
// again. Not after a crash: nothing was noted then, the message says "Not answered", and the answer that it was cut off (crash.go).

// Cut is what a chat had under way when the server stopped. In its meta, until it's taken up.
type Cut struct {
	At         int64    `json:"at"`                   // unix ms
	Turn       bool     `json:"turn,omitempty"`       // an answer, or work, was under way
	Early      bool     `json:"early,omitempty"`      // nothing had been done yet about the user's message
	Queued     []string `json:"queued,omitempty"`     // messages not taken yet
	Background []string `json:"background,omitempty"` // what ran in the background, by name
	To         string   `json:"to,omitempty"`         // cut off not by a stop but by a switch to this model (switching.go)
	Limit      bool     `json:"limit,omitempty"`      // a limit broke it off, and it's back (limit_wait.go)
	SignedIn   bool     `json:"signed_in,omitempty"`  // it broke off for want of a sign-in, and that's over (agent_setup.go)
}

// A server that comes back later than this (the Mac was off) leaves things as they are: the user has
// moved on, and an old piece of work shouldn't start by itself.
const cutFresh = 10 * time.Minute

const fromRestart = "After a restart"

// appSaid: "Go on." from the app itself, not a message of the user's.
func appSaid(from string) bool {
	return from == fromRestart || from == fromSwitch || from == fromSignIn || from == fromLimit || from == fromCheck
}

// noteCut keeps what's under way for the next server. Caller holds c.mu, before the last save.
func (c *Chat) noteCut() {
	if a := c.auto(); len(a.Jobs) > 0 { // the tasks being done didn't end their turns by themselves (auto.go)
		a.Jobs = append([]Job{}, a.Jobs...)
		for i := range a.Jobs {
			a.Jobs[i].Cut = true
		}
		c.meta.Auto = &a
	}
	was := c.meta.Cut
	c.meta.Cut = nil
	cut := c.underWay()
	if was != nil && c.isRoom() { // stopped again before the queue took it up
		cut.Turn = cut.Turn || was.Turn
		cut.Background = append(was.Background, cut.Background...)
	}
	if len(cut.Queued) > 0 || cut.Turn || len(cut.Background) > 0 {
		c.meta.Cut = &cut
	}
}

// underWay is what the chat has going now. Caller holds c.mu.
func (c *Chat) underWay() Cut {
	cut := Cut{At: time.Now().UnixMilli()}
	for _, id := range c.queued {
		// In a task's conversation the queue says its own words again; the user's are only here.
		if it := c.item(id); it != nil && !newsItem(id) && (!c.isRoom() || it.From == "" || linkItem(id)) {
			cut.Queued = append(cut.Queued, id)
		}
	}
	cut.Queued = append(cut.Queued, c.heldIDs()...)                                                                                    // they come after the compact
	if c.busy() && c.compacting == nil && c.naming == nil && c.starting == nil && !c.newsVeiled() && c.state.Activity != "Stopping…" { // else the user has just stopped it
		cut.Turn = len(c.queued) == 0
		c.whatWasCut(&cut, len(c.items), "")
	}
	for _, b := range c.state.Background {
		cut.Background = append(cut.Background, b.name())
	}
	return cut
}

// whatWasCut looks at the answer that ends before the item at end: whether anything was done yet about the
// message. failed: the error it ended with. Caller holds c.mu.
func (c *Chat) whatWasCut(cut *Cut, end int, failed string) {
	began := false
	for i := end - 1; i >= 0 && c.items[i].Kind != "turn" && c.items[i].Kind != "fresh"; i-- {
		switch it := c.items[i]; it.Kind {
		case "user":
			if it.State != "sent" {
				continue
			}
			if strings.TrimSpace(it.Text) == "/compact" { // nothing to go on with: done anew
				cut.Turn, cut.Queued = false, append([]string{it.ID}, cut.Queued...)
			} else {
				cut.Turn, cut.Early = true, !began
				if appSaid(it.From) && !began { // cut off again: what was there before the first time?
					continue
				}
			}
		case "text", "tool", "thinking":
			if it.Kind == "text" && failed != "" && strings.TrimSpace(it.Text) == failed {
				continue // Claude Code says a limit as an answer too
			}
			cut.Turn, began = true, began || it.Kind != "thinking"
			continue
		default:
			continue
		}
		break
	}
}

// note is for a chat; in a task's conversation (task) nobody is there to ask.
func (k *Cut) note(task bool) string {
	if k.To != "" {
		return k.switchNote(task)
	}
	if k.SignedIn {
		if !k.Turn {
			return ""
		}
		return "<lunokod-note>\nThis is from the app. Your sign-in ended in the middle of your work, and the user has just signed you in again. Go on from where it stopped: check what came of the last command before you run it again. Don't mention the sign-in.\n</lunokod-note>"
	}
	if k.Limit {
		if !k.Turn {
			return ""
		}
		return "<lunokod-note>\nThis is from the app. Your usage limit ran out in the middle of your work, and it's back now; the user didn't stop you. Go on from where it stopped: check what came of the last command before you run it again. " + askAgainCut + " Don't mention the limit.\n</lunokod-note>"
	}
	var s string
	switch {
	case k.Turn && k.Early && !task: // told it was cut off in its work, DeepSeek did by itself what belongs in a task
		s = "The server was restarted before you did anything about the user's last message; the user didn't stop you. Take that message as if it had just come, by the same rules as any other: work that belongs in a task goes into a task. Don't mention the restart."
	case k.Turn:
		s = "The server was restarted and cut you off in the middle of your work; the user didn't stop you. Go on from where it stopped. A command that ran then was cut off too: check what came of it before you run it again."
		if !task {
			s += " " + askAgainCut + " Work they asked for that belongs in a task and isn't in one yet goes into a task now, as always: being cut off is no reason to do it here."
		}
		s += " Don't mention the restart unless it matters to them."
	case len(k.Background) > 0:
		s = "The server was restarted, and what you had running in the background ended with it; you won't be told of its end."
	default:
		return ""
	}
	if len(k.Background) > 0 {
		s += " This ran in the background and was ended: " + strings.Join(k.Background, "; ") + ". Look at what came of it, and start again what is still needed."
	}
	return "<lunokod-note>\nThis is from the app. " + s + "\n</lunokod-note>"
}

// switchNote is note for the model that takes over.
func (k *Cut) switchNote(task bool) string {
	var s string
	switch {
	case k.Turn && k.Early && !task:
		s = "The user moved this chat to you before anything was done about their last message. Take that message as if it had just come, by the same rules as any other: work that belongs in a task goes into a task. Don't mention the switch."
	case k.Turn:
		s = "The user moved this work to you in the middle: the conversation above ends where it was cut off. Go on from there. A command that ran then was cut off too: look at what's there (git status, the files) and check what came of it before you run it again."
		if !task {
			s += " If the user was being asked something, ask again. Work they asked for that belongs in a task and isn't in one yet goes into a task now, as always."
		}
	case len(k.Background) == 0:
		return ""
	}
	if len(k.Background) > 0 {
		s += " This ran in the background and was ended: " + strings.Join(k.Background, "; ") + ". Look at what came of it, and start again what is still needed."
	}
	return "<lunokod-note>\nThis is from the app. " + s + "\n</lunokod-note>"
}

// goOnAfterRestart takes up what the last server's stop cut off, once at the start.
func goOnAfterRestart() {
	list := append(allChats(), allTopics()...)
	for _, c := range list {
		c.mu.Lock()
		var ids []string
		for _, j := range c.auto().Jobs {
			if i := c.todoAt(j.Task); i >= 0 {
				ids = append(ids, c.todos[i].Room)
			}
		}
		c.mu.Unlock()
		for _, id := range ids {
			if r := getChat(id); r != nil && !slices.Contains(list, r) {
				list = append(list, r)
			}
		}
	}
	for _, c := range list {
		c.linksLeft()
		c.showCrash()
		c.goOn()
	}
}

func (c *Chat) goOn() {
	if !serving.TryRLock() {
		return // stopping again: the note stays
	}
	defer serving.RUnlock()
	c.mu.Lock()
	cut := c.meta.Cut
	if cut == nil || c.deleted {
		c.mu.Unlock()
		return
	}
	room := c.isRoom()
	c.meta.Cut = nil
	old := time.Since(time.UnixMilli(cut.At)) > cutFresh
	var again []messageIn
	var lost []Item
	if !(c.isRoom() && !c.meta.Started) { // a task not begun begins anew, by the queue
		if !c.meta.Started && c.meta.Engine == "" {
			c.meta.Session = newUUID() // Claude may have made a file for that one, and wouldn't start it again
		}
		for _, id := range cut.Queued {
			it := c.item(id)
			if it == nil || old && !linkItem(id) { // what other agents wait for goes on all the same
				continue
			}
			in, whole := c.sentAgain(it)
			if !whole {
				lost = append(lost, c.notTaken(id, pictureGone))
				continue
			}
			// It stays where it is until the agent takes it (putMessage). If this server ends before that, the next one finds it queued,
			// and says that it wasn't answered (restore).
			cp := *it
			cp.State, cp.Error = "queued", ""
			c.put(&cp)
			again = append(again, in)
		}
	}
	if room && (c.meta.Started || cut.To != "") && len(again) == 0 && cut.note(true) != "" {
		c.meta.Cut = &Cut{At: cut.At, Turn: cut.Turn, Background: cut.Background, To: cut.To} // told with the next message, the queue's (takeCut)
	}
	if old && !room && cut.Turn && len(again) == 0 {
		c.brokeOff(serverCut, false)
	}
	c.writeLocked() // whatever comes of it, it isn't tried twice
	c.mu.Unlock()
	for _, it := range lost {
		c.linkNotTaken(it, it.Error)
	}
	if old && len(again) == 0 {
		return
	}
	if len(again) == 0 {
		if room || cut.note(false) == "" {
			return
		}
		again = []messageIn{{Text: "Go on.", From: fromRestart}}
		if cut.To != "" {
			again[0].From = fromSwitch
		} else if cut.SignedIn {
			again[0].From = fromSignIn
		} else if cut.Limit {
			again[0].From = fromLimit
		}
	}
	log.Printf("chat %s: going on (cut off: %v, messages to send again: %d, in the background: %d)", c.meta.ID[:8], cut.Turn, len(cut.Queued), len(cut.Background))
	told := old
	for _, in := range again {
		tells := !told && !strings.HasPrefix(strings.TrimSpace(in.Text), "/")
		if tells {
			in.note = strings.TrimSpace(cut.note(room) + "\n\n" + in.note)
		}
		if room && in.note == "" || room && !linkItem("u-"+in.ClientID) {
			in.note = strings.TrimSpace(in.note + "\n\n" + userNote)
		}
		if status, resp := c.send(in); status != 200 {
			log.Printf("chat %s: couldn't go on with what was cut off: %v", c.meta.ID[:8], resp)
			c.mu.Lock()
			it := c.notTaken("u-"+in.ClientID, agentRefused)
			if in.From == fromRestart && !room {
				c.brokeOff(whyNot(status, resp), true)
			}
			c.mu.Unlock()
			c.linkNotTaken(it, whyNot(status, resp))
		} else if tells {
			told = true
		}
	}
	if room && !told && cut.note(true) != "" { // the session hears of it with the next message, whosever it is
		c.mu.Lock()
		if c.meta.Cut == nil {
			c.meta.Cut = &Cut{At: cut.At, Turn: cut.Turn, Background: cut.Background, To: cut.To}
			c.scheduleSave()
		}
		c.mu.Unlock()
	}
}

// What stands under a message of the user's that no agent has answered, and that isn't sent again by itself.
const (
	serverStopped = "Not answered: the server stopped. Send it again"
	startStopped  = "Not answered: stopped before the agent had started. Send it again"
	agentRefused  = "Not answered: the agent couldn't take it. Send it again"
	pictureGone   = "Not answered: its picture is gone. Attach it and send it again"
)

// notTaken leaves the message where it stands, with why it has no answer, and returns it. Caller holds c.mu.
func (c *Chat) notTaken(id, why string) Item {
	it := c.item(id)
	if it == nil { // "Go on." is nobody's words
		return Item{}
	}
	cp := *it
	cp.State, cp.Error = "failed", why
	c.put(&cp)
	return cp
}

// putMessage puts a message as it goes to the agent. One that's sent again has stood where it was until now, and goes to the
// end: both at once, so that no save finds the chat without it. Caller holds c.mu.
func (c *Chat) putMessage(it *Item, again bool) {
	if old := c.item(it.ID); old != nil && (again || old.State == "failed") {
		it.Thread, it.Answers = old.Thread, old.Answers
		c.del(it.ID)
	}
	c.put(it)
}

// unanswered are the messages still "queued" on the disk that no answer came to: the server ended without noting anything
// (a crash). An answer that ends after a message is one to it only if it began after it: what's written into an
// answer under way is taken after that, or its echo is still to come. An answer that broke off, or a turn that said nothing, is none.
// Nor is one that answers a message known to be taken: several that waited are answered one after another, and stand above the ends of
// all those answers. In doubt it has none: the user can send it again, while one shown as taken that no agent had is lost unseen.
func unanswered(items []*Item) map[string]bool {
	type waiting struct {
		id     string
		inside bool // written into an answer that goes on
	}
	var ws []waiting // in their order, which is that of the answers
	going, taken := false, 0
	for _, it := range items {
		switch it.Kind {
		case "user":
			switch {
			case it.State == "queued":
				ws = append(ws, waiting{it.ID, going})
			case it.State == "sent" && !strings.HasPrefix(strings.TrimSpace(it.Text), "/"):
				taken++
				ws = nil // the agent takes them in their order, so those before it too (onUser)
			}
			going = going || it.State != "failed"
		case "text", "thinking", "tool", "ask":
			going = going || it.Parent == ""
		case "fresh":
			going, taken = false, 0
		case "turn":
			its := taken > 0
			if its {
				taken--
			}
			if len(ws) > 0 && !ws[0].inside && !its && it.State != "quiet" && it.Error == "" {
				ws = ws[1:]
			}
			for i := range ws {
				ws[i].inside = false
			}
			going = false
		}
	}
	out := map[string]bool{}
	for _, w := range ws {
		out[w.id] = true
	}
	return out
}

// takeCut is what a task's session is told of the restart, once, with the first message after it. Caller
// holds c.mu.
func (c *Chat) takeCut(in *messageIn) {
	if c.meta.Cut == nil || !c.isRoom() || strings.HasPrefix(strings.TrimSpace(in.Text), "/") {
		return
	}
	in.note = strings.TrimSpace(c.meta.Cut.note(true) + "\n\n" + in.note)
	c.meta.Cut = nil
}

// sentAgain is the message as it came, from what the chat keeps of it; not whole if a picture of it can't be read.
// Caller holds c.mu.
func (c *Chat) sentAgain(it *Item) (in messageIn, whole bool) {
	whole = true
	in = messageIn{Text: it.Text, ClientID: strings.TrimPrefix(it.ID, "u-"), From: it.From, secretIDs: it.Secrets, note: linkNote(it.ID), re: it.Re, again: true, thread: it.Thread, Answers: it.Answers, Member: it.Member}
	if root := c.find(it.Thread); it.Thread != "" && root != nil {
		in.note = c.commentNote(root)
	}
	if it.Re != "" {
		in.note = "<lunokod-note>\nThis is from the app. " + tapNote(it.Re) + "\n</lunokod-note>"
	}
	for n, thumb := range it.Images {
		data, err := os.ReadFile(imagePath(c.meta.ID, it.ID, n))
		if err != nil {
			log.Printf("chat %s: a picture to send again: %v", c.meta.ID[:8], err)
			whole = false
			continue
		}
		in.Images = append(in.Images, imageIn{Data: base64.StdEncoding.EncodeToString(data), MediaType: http.DetectContentType(data), Thumb: thumb})
	}
	for _, f := range it.Files {
		in.Files = append(in.Files, fileIn{Name: f.Name, Size: f.Size})
		in.paths = append(in.paths, filepath.Join(filesDir(c.meta.ID), safeName(it.ID), f.Name))
	}
	return in, whole
}

// ---- when to stop ----

// commandRuns: a command of the chat's is under way, so a stop would cut it in the middle. An agent isn't
// one, its own commands are. Caller holds c.mu.
func (c *Chat) commandRuns() bool {
	if c.state.Status == "waiting" { // for the user: it hasn't begun
		return false
	}
	for i := len(c.items) - 1; i >= 0 && c.items[i].Kind != "turn"; i-- {
		if it := c.items[i]; it.Kind == "tool" && it.State == "running" && it.Bg == nil && it.Tool != "Agent" && it.Tool != "Task" {
			return true
		}
	}
	return false
}

// lullNow: whether nothing at all is busy, and else whether it's a good moment to cut in: between two
// commands, and with no answer being written to the user.
func lullNow() (idle, lull bool) {
	idle, lull = true, true
	for _, c := range everyChat() {
		if !c.lockSoon() {
			idle = false
			continue
		}
		if c.busy() || len(c.queued) > 0 {
			idle = false
			if c.commandRuns() || !c.isRoom() && c.state.Status == "writing" {
				lull = false
			}
		}
		c.mu.Unlock()
	}
	return idle, lull
}

// stopServing has nothing more answered or started, once what's being answered is; not longer than d.
func stopServing(d time.Duration) {
	for end := time.Now().Add(d); !serving.TryLock(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			log.Printf("stopping: some request doesn't end, not waiting for it")
			return
		}
	}
}
