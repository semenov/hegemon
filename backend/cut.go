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
// again. Not after a crash: nothing was noted then, and the message says "Not answered".

// Cut is what a chat had under way when the server stopped. In its meta, until it's taken up.
type Cut struct {
	At         int64    `json:"at"`                   // unix ms
	Turn       bool     `json:"turn,omitempty"`       // an answer, or work, was under way
	Early      bool     `json:"early,omitempty"`      // nothing had been done yet about the user's message
	Queued     []string `json:"queued,omitempty"`     // messages not taken yet
	Background []string `json:"background,omitempty"` // what ran in the background, by name
	To         string   `json:"to,omitempty"`         // cut off not by a stop but by a switch to this model (switching.go)
	SignedIn   bool     `json:"signed_in,omitempty"`  // it broke off for want of a sign-in, and that's over (agent_setup.go)
}

// A server that comes back later than this (the Mac was off) leaves things as they are: the user has
// moved on, and an old piece of work shouldn't start by itself.
const cutFresh = 10 * time.Minute

const fromRestart = "After a restart"

// appSaid: "Go on." from the app itself, not a message of the user's.
func appSaid(from string) bool {
	return from == fromRestart || from == fromSwitch || from == fromSignIn || from == fromCheck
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
	cut.Queued = append(cut.Queued, c.heldIDs()...)                                                               // they come after the compact
	if c.busy() && c.compacting == nil && c.naming == nil && !c.newsVeiled() && c.state.Activity != "Stopping…" { // else the user has just stopped it
		cut.Turn = len(c.queued) == 0
		c.whatWasCut(&cut, len(c.items))
	}
	for _, b := range c.state.Background {
		cut.Background = append(cut.Background, b.name())
	}
	return cut
}

// whatWasCut looks at the answer that ends before the item at end: whether anything was done yet about the
// message. Caller holds c.mu.
func (c *Chat) whatWasCut(cut *Cut, end int) {
	failed := ""
	if end < len(c.items) {
		failed = c.items[end].Error
	}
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
		return "<hegemon-note>\nThis is from the app. Your sign-in ended in the middle of your work, and the user has just signed you in again. Go on from where it stopped: check what came of the last command before you run it again. Don't mention the sign-in.\n</hegemon-note>"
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
	return "<hegemon-note>\nThis is from the app. " + s + "\n</hegemon-note>"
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
	return "<hegemon-note>\nThis is from the app. " + s + "\n</hegemon-note>"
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
	if !(c.isRoom() && !c.meta.Started) { // a task not begun begins anew, by the queue
		if !c.meta.Started && c.meta.Engine == "" {
			c.meta.Session = newUUID() // Claude may have made a file for that one, and wouldn't start it again
		}
		for _, id := range cut.Queued {
			if it := c.item(id); it != nil && (!old || linkItem(id)) { // what other agents wait for goes on all the same
				again = append(again, c.sentAgain(it))
				c.del(id)
			}
		}
	}
	if room && (c.meta.Started || cut.To != "") && len(again) == 0 && cut.note(true) != "" {
		c.meta.Cut = &Cut{At: cut.At, Turn: cut.Turn, Background: cut.Background, To: cut.To} // told with the next message, the queue's (takeCut)
	}
	c.writeLocked() // whatever comes of it, it isn't tried twice
	c.mu.Unlock()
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
		}
	}
	log.Printf("chat %s: going on (cut off: %v, messages to send again: %d, in the background: %d)", c.meta.ID[:8], cut.Turn, len(cut.Queued), len(cut.Background))
	for i, in := range again {
		if i == 0 && !old && !strings.HasPrefix(strings.TrimSpace(in.Text), "/") {
			in.note = strings.TrimSpace(cut.note(room) + "\n\n" + in.note)
		}
		if room && in.note == "" || room && !linkItem("u-"+in.ClientID) {
			in.note = strings.TrimSpace(in.note + "\n\n" + userNote)
		}
		if status, resp := c.send(in); status != 200 {
			log.Printf("chat %s: couldn't go on with what was cut off: %v", c.meta.ID[:8], resp)
		}
	}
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

// sentAgain is the message as it came, from what the chat keeps of it. Caller holds c.mu.
func (c *Chat) sentAgain(it *Item) messageIn {
	in := messageIn{Text: it.Text, ClientID: strings.TrimPrefix(it.ID, "u-"), From: it.From, secretIDs: it.Secrets, note: linkNote(it.ID), re: it.Re, again: true, thread: it.Thread, Answers: it.Answers}
	if root := c.find(it.Thread); it.Thread != "" && root != nil {
		in.note = c.commentNote(root)
	}
	if it.Re != "" {
		in.note = "<hegemon-note>\nThis is from the app. " + tapNote(it.Re) + "\n</hegemon-note>"
	}
	for n, thumb := range it.Images {
		data, err := os.ReadFile(imagePath(c.meta.ID, it.ID, n))
		if err != nil {
			log.Printf("chat %s: a picture to send again: %v", c.meta.ID[:8], err)
			continue
		}
		in.Images = append(in.Images, imageIn{Data: base64.StdEncoding.EncodeToString(data), MediaType: http.DetectContentType(data), Thumb: thumb})
	}
	for _, f := range it.Files {
		in.Files = append(in.Files, fileIn{Name: f.Name, Size: f.Size})
		in.paths = append(in.paths, filepath.Join(filesDir(c.meta.ID), safeName(it.ID), f.Name))
	}
	return in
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
		c.mu.Lock()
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
