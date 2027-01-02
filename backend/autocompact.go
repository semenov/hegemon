package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A project's chat compacts itself once it has grown to compactAt (the user, Dec 24: "yes, compact
// from 200 thousand"). It took the place of the offer of a new session for a new task, from before there were tasks.
//
//   - Between answers only: the answer is over and nobody has written for a while (compactQuiet); while something of
//     the chat's runs in the background, later (compactBehind), as the agent goes on by itself when that ends.
//   - Only a chat that's in use: an answer that ended makes it due, so after an update, or a restart, the old long
//     chats stay as they are until somebody writes there.
//   - The app keeps the whole conversation on the screen (Item.Auto), with the agent's last question and its buttons.
//   - What comes from the user meanwhile is held here and goes to the agent after it, in order (Chat.heldBack).
//   - What an agent's own summary leaves out isn't lost: the next message brings the user's words, the last answer
//     whole and the path of all the rest (compactNote).
//   - A compact reads the whole conversation once more, so it isn't tried again before the chat has grown by a good
//     part (ChatMeta.NextCompact), nor begun with the limit used up.
//
// Tasks' own sessions aren't touched: they work for hours in one turn, and the agents compact there themselves.

var (
	compactQuiet  = 2 * time.Minute  // within the 5 minutes an agent's provider keeps the conversation cached
	compactBehind = 15 * time.Minute // with something running in the background
	compactLimit  = 10 * time.Minute // it takes a minute or two; what doesn't end is ended
)

const compactingWord = "Compacting the conversation"

// compaction is one the app has begun by itself.
type compaction struct {
	done    bool // the agent has said so
	stopped bool // the user pressed Stop
	tokens  int
	updated time.Time // the chat keeps its place in the list
}

// heldMessage came while the conversation was being compacted; its item is there, "queued".
type heldMessage struct {
	id    string
	in    messageIn
	paths []string
}

// compactPrompt goes with Claude's /compact; the others take no words of ours, and have compactNote alone.
const compactPrompt = `The app does this by itself between two answers, and the user goes on as if nothing had happened. So keep, in the user's language and as exactly as it was said: every question to the user that's still open, with the answers offered; every decision and agreement, with why, and what was turned down; the user's standing requests and preferences; the tasks talked about, by their keys (abc-123456) and how they stand; names, paths, links, numbers and commands that may be needed again; what was promised and not done yet. Leave out how the finished work went.`

// compactAt: a project's chat is compacted by itself from so many tokens (the user, Dec 24: "yes, compact from 200 thousand").
// LUNOKOD_COMPACT_AT is for a scratch server, to have it soon.
var compactAt = func() int {
	if n, err := strconv.Atoi(os.Getenv("LUNOKOD_COMPACT_AT")); err == nil {
		return n
	}
	return 200_000
}()

// compactFrom is how long the chat may grow: that, or less where the model holds
// less. By then the agent itself hasn't begun to compact yet, which it would do in the middle of an answer.
// Caller holds c.mu.
func (c *Chat) compactFrom() int {
	from := compactAt
	window := c.meta.ContextWindow
	if window == 0 {
		window = knownWindow(c.meta.ModelID)
	}
	if window > 0 {
		from = min(from, window*7/10)
	}
	return from
}

// compactIfDue compacts the conversation, if it's time to. No lock held.
func (c *Chat) compactIfDue() {
	if !serving.TryRLock() {
		return
	}
	defer serving.RUnlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.compactDue.IsZero() || c.busy() || len(c.queued)+len(c.heldBack) > 0 || restarting.Load() || c.down {
		return
	}
	from, tokens := c.compactFrom(), c.meta.ContextTokens
	if c.deleted || c.isRoom() || tokens < from || c.meta.NextCompact < 0 || tokens < c.meta.NextCompact {
		c.compactDue = time.Time{}
		return
	}
	wait := compactQuiet
	if c.busyInBackground() {
		wait = compactBehind
	}
	if time.Since(c.compactDue) < wait || time.Since(c.lastUse) < compactQuiet || time.Since(time.Unix(0, userAt.Load())) < userQuiet || dictating() {
		return
	}
	for _, it := range c.items {
		if it.Kind == "ask" && it.State == "pending" { // what Codex's review turned down waits for a tap
			return
		}
	}
	why, _ := unfit(c.meta.Model)
	if _, hit := limitOf(c.meta.Model); hit {
		why = "the limit is used up"
	}
	if why == "" && c.needsStart() { // compacted at the next look, once it's up
		c.start().aside = true
		return
	}
	c.compactDue = time.Time{}
	if why != "" {
		log.Printf("chat %s: long, %d tokens, not compacted: %s", c.meta.ID[:8], tokens, why)
		return
	}
	k := &compaction{tokens: tokens, updated: c.meta.Updated}
	if err := c.beginCompact(); err != nil {
		log.Printf("chat %s: couldn't compact: %v", c.meta.ID[:8], err)
		c.meta.NextCompact = tokens + from/8
		return
	}
	log.Printf("chat %s: compacting by itself, %d tokens", c.meta.ID[:8], tokens)
	c.compacting, c.state.Compacting = k, true
	c.startTurnIfIdle()
	c.setStatus("working", compactingWord)
	time.AfterFunc(compactLimit, func() { c.compactStuck(k) })
}

// beginCompact asks the chat's agent for it. Caller holds c.mu.
func (c *Chat) beginCompact() error {
	switch c.meta.Engine {
	case engineCodex:
		s, err := c.cxOpen(nil)
		if err != nil {
			return err
		}
		return c.cxCompact(s)
	case engineOpenCode:
		s, err := c.ocOpen(nil)
		if err != nil {
			return err
		}
		return c.ocCompact(s)
	case engineAntigravity:
		if _, err := c.agOpen(nil); err != nil {
			return err
		}
		if err := c.agTurn([]map[string]any{agText("/compact")}); err != nil {
			return err
		}
		c.ag.compacts = true
		return nil
	}
	if err := c.ensureProc(); err != nil {
		return err
	}
	return c.proc.write(map[string]any{"type": "user", "message": map[string]any{"role": "user",
		"content": []map[string]any{{"type": "text", "text": "/compact " + compactPrompt}}}})
}

// compacted puts the item where the agent has swapped the conversation for its summary, asked to by the app or the
// user, or by itself. Caller holds c.mu.
func (c *Chat) compacted(text, summary string) *Item {
	it := &Item{ID: c.newID("n"), Kind: "compact", Text: text, Summary: summary, Auto: c.compacting != nil}
	c.put(it)
	c.meta.NextCompact = -1 // how much is left is known with the next answer (setContext)
	if c.compacting != nil {
		c.compacting.done = true
	}
	return it
}

// nextCompact: the size after a compact is known. Where the agent's own part alone is nearly as much as the setting,
// the chat has to grow by half of it before the next. Caller holds c.mu.
func (c *Chat) nextCompact(tokens int) {
	if c.meta.NextCompact < 0 && tokens > 0 {
		c.meta.NextCompact = tokens + c.compactFrom()/2
	}
}

// compactTurn makes the end of a turn that only compacted nobody's answer: no footer, no push, and no error the
// user could do anything about. Caller holds c.mu.
func (c *Chat) compactTurn(turn *Item) {
	if c.compacting == nil {
		return
	}
	if turn.Error != "" {
		log.Printf("chat %s: the compact failed: %s", c.meta.ID[:8], turn.Error)
	}
	turn.State, turn.Error, turn.Limit, turn.Until = "quiet", "", false, 0
}

// compactEnds: the chat goes idle, however it came to that. Caller holds c.mu.
func (c *Chat) compactEnds() {
	k := c.compacting
	c.compacting, c.state.Compacting = nil, false
	c.meta.Updated = k.updated
	switch {
	case k.done:
		c.meta.AfterCompact = c.compactNote()
	case k.stopped:
		c.meta.NextCompact = k.tokens + c.compactFrom()/2
	default:
		c.meta.NextCompact = k.tokens + c.compactFrom()/8
	}
	log.Printf("chat %s: the compact is over (done: %v, messages held: %d)", c.meta.ID[:8], k.done, len(c.heldBack))
	if len(c.heldBack)+len(c.heldWords) > 0 {
		go c.sayHeld()
	}
}

// compactStuck ends one that doesn't end by itself: the user's messages may be waiting for it.
func (c *Chat) compactStuck(k *compaction) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.compacting != k || c.down {
		return
	}
	log.Printf("chat %s: the compact takes over %s: ending it", c.meta.ID[:8], compactLimit)
	c.stopTurn()
	time.AfterFunc(20*time.Second, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.compacting == k && !c.down { // it doesn't listen: the next message opens the session anew
			c.cutOff()
		}
	})
}

// hold keeps a message until the compact is over, or the project has its name. Caller holds c.mu.
func (c *Chat) hold(itemID string, in messageIn, paths []string) {
	it := &Item{ID: itemID, Kind: "user", Text: in.Text, Secrets: in.secretIDs, From: in.From, Re: in.re, State: "queued", Takeable: in.takeable, Member: in.Member}
	if c.starting != nil {
		c.starting.aside = false
	}
	if c.compacting != nil && strings.HasPrefix(strings.TrimSpace(in.Text), "/compact") { // it's being done
		it.State = "sent"
		c.put(it)
		return
	}
	for _, im := range in.Images {
		if im.Thumb != "" {
			it.Images = append(it.Images, im.Thumb)
		}
	}
	saveImages(c.meta.ID, itemID, in.Images)
	for i, f := range in.Files {
		it.Files = append(it.Files, FileRef{Name: filepath.Base(paths[i]), Size: f.Size})
	}
	c.putMessage(it, false)
	c.heldBack = append(c.heldBack, heldMessage{itemID, in, paths})
	c.meta.Updated, c.lastUse = time.Now(), time.Now()
	if c.compacting != nil {
		c.compacting.updated = c.meta.Updated
	}
	c.emitState()
	c.emitMeta()
}

// sayHeld gives the agent what came during the compact. No lock held.
func (c *Chat) sayHeld() {
	if !serving.TryRLock() {
		return // stopping: they're noted for the next server (underWay)
	}
	defer serving.RUnlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sayHeldNow()
}

// sayHeldNow is sayHeld with c.mu held.
func (c *Chat) sayHeldNow() {
	for len(c.heldBack) > 0 && c.compacting == nil && c.naming == nil && c.starting == nil && len(c.after) == 0 && !c.deleted && !c.down {
		if c.needsStart() {
			c.start()
			return
		}
		h := c.heldBack[0]
		c.heldBack = c.heldBack[1:]
		if status, resp := c.dispatch(h.id, h.in, h.paths); status != 200 {
			log.Printf("chat %s: a message held back: %v", c.meta.ID[:8], resp)
			c.notTaken(h.id, agentRefused)
		}
	}
	if c.starting != nil || len(c.after) > 0 {
		return
	}
	for _, note := range c.heldWords {
		c.cxTell(note)
	}
	c.heldWords = nil
	if c.busy() || c.state.TurnStart == nil { // else the agent has just started, and whoever waited for it sends in a moment
		c.emitState()
	}
}

// compactNote goes with the first message after it, for what the summary may have lost: Codex's and Antigravity's
// can't be told what to keep, nor read. Caller holds c.mu.
func (c *Chat) compactNote() string {
	whole := c.itemsFrom(isFresh)
	items := whole
	for i, it := range whole {
		if it.Kind == "fresh" {
			items = whole[i+1:]
		}
	}
	parts := c.saidParts(items, c.heldIDs(), false)
	last := ""
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i].who == "answer" && parts[i].short != "" {
			last = clipMiddle(strings.TrimPrefix(parts[i].text, "Assistant: "), 12000)
			parts = append(parts[:i:i], parts[i+1:]...)
			break
		}
	}
	var b strings.Builder
	b.WriteString("<lunokod-note>\nThe conversation had grown long, and the app compacted it by itself after your last answer. The user goes on as if nothing had happened: don't mention it. What you agreed on with them holds: decisions, standing requests, questions still open, tasks. So that nothing is lost, this is from before it, word for word.")
	if said := inShort(parts); said != "" {
		b.WriteString("\n\nWhat the user said, the latest of it, and how your answers ended:\n\n" + said)
	}
	if last != "" {
		b.WriteString("\n\nYour last answer, whole; the user's next message may be a reply to it:\n\n" + last)
	}
	if path := c.keepConversation(whole, c.heldIDs()); path != "" {
		fmt.Fprintf(&b, "\n\nThe whole conversation, with what the commands gave, is in %s. It may be long: search it when something said earlier matters and isn't here.", path)
	}
	return b.String() + "\n</lunokod-note>"
}

func (c *Chat) heldIDs() []string {
	var ids []string
	for _, h := range c.heldBack {
		if !newsItem(h.id) { // told anew by themselves
			ids = append(ids, h.id)
		}
	}
	return ids
}
