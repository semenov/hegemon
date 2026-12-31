package main

import (
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// What a project's chat still has to do about its tasks, kept by the app and not by the conversation (hgm-aak4ms; the user, Dec 31: "couldn't
// something get lost, because of a compact say… should we make some confirmation of delivery, or keep them persistently"). That the news
// reach the agent is manager.go's; here is what becomes of them:
//
//   - A report of a task that's done or has failed is unsorted (ChatMeta.Unsorted) from the turn in which it was told until it's known what came
//     of it. The agent says so without a step of its own, in the tag with which it says nothing (<hegemon-silent sorted="hgm-…"/>); or the app sees
//     it from what the agent did in that turn (sortReports); or by `hegemon task sorted`. It's noted in the task's history (evSorted).
//   - What the agent promised or put off is on a list (ChatMeta.Later, `hegemon task later`), and comes back as news when the tasks it waits for
//     are over, or at its time.
//   - What of both is still open goes along with other news, once by itself, and with the first message to an agent that has lost the
//     conversation, to a compact or a switch (ledgerNote).

// Unsorted is a report the agent has had, with nothing noted of what came of it.
type Unsorted struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Title string `json:"title"`
	What  string `json:"what"` // newsDone | newsFailed
	At    int64  `json:"at"`   // of the report, unix ms
	Told  int64  `json:"told"` // when it was last put to the agent
	Asked int    `json:"asked,omitempty"`
}

// Later is something the agent promised or put off.
type Later struct {
	N     int      `json:"n"`
	Text  string   `json:"text"`
	When  []string `json:"when,omitempty"` // until these tasks are over, by key
	At    int64    `json:"at,omitempty"`   // or until then, unix ms
	Made  int64    `json:"made"`
	Due   int64    `json:"due,omitempty"`  // since when it can be done
	Told  int64    `json:"told,omitempty"` // when the agent last heard that
	Asked int      `json:"asked,omitempty"`
}

func (l Later) key() string { return fmt.Sprintf("p%d", l.N) }

const (
	newsDue    = "due"    // what was put off: Key-less, By its number
	newsRemind = "remind" // a report nothing is noted about: Text is what it was
)

const (
	maxLater    = 50
	maxUnsorted = 50
	maxReminded = 3 // times; after that only when the conversation was lost, and in the list
	duePrefix   = "later-"
)

// remindAfter: by then the agent's turn is long over, and its provider still keeps the conversation cached (5 minutes).
var remindAfter = 3 * time.Minute

// keepsLedger: the chats this is about.
func (c *Chat) keepsLedger() bool { return c.ofProject() && !c.isPlanning() && !c.isRoom() }

// ends: a task's report, which nobody else tells the chat of.
func (n TaskNews) ends() bool { return n.What == newsDone || n.What == newsFailed }

// didNow is what the agent has done in the turn under way that may be about a report.
type didNow struct{ how, what, text string }

// Who of evSorted: how it was.
const (
	sortedNothing = "nothing" // read, and nothing to do
	sortedAdded   = "added"   // Text: the tasks' keys
	sortedLater   = "later"   // Text: what was put off
	sortedTold    = "told"    // a word to the user
	sortedSaid    = "said"    // Text: in the agent's words
)

// ---- after a turn ----

// tagSorted finds what the agent named as sorted, in its tags of silence.
var sortedID = regexp.MustCompile(`(?i)hgm-[a-z0-9]{6}\b|\bp\d+\b`)

func tagSorted(s string) (out []string) {
	if !strings.Contains(strings.ToLower(s), "sorted") {
		return nil
	}
	for _, m := range tagMark.FindAllString(s, -1) {
		if _, ids, ok := strings.Cut(strings.ToLower(m), "sorted"); ok {
			out = append(out, sortedID.FindAllString(ids, -1)...)
		}
	}
	return out
}

// heardOf: these news have reached the agent; what of them has to be sorted is noted. Caller holds c.mu.
func (c *Chat) heardOf(news []TaskNews) {
	if !c.keepsLedger() {
		return
	}
	now := time.Now().UnixMilli()
	list, later := slices.Clone(c.meta.Unsorted), slices.Clone(c.meta.Later)
	for _, n := range news {
		i := slices.IndexFunc(list, func(u Unsorted) bool { return u.ID == n.ID })
		switch {
		case n.Sorted: // by the command, in the turn under way
		case n.What == newsDue:
			for j := range later {
				if duePrefix+later[j].key() == n.ID {
					later[j].Told = now
					later[j].Asked++
				}
			}
		case n.What == newsRemind && i >= 0:
			list[i].Told = now
			list[i].Asked++
		case n.ends() && n.Key != "":
			u := Unsorted{ID: n.ID, Key: n.Key, Title: n.Title, What: n.What, At: n.At, Told: now}
			if i >= 0 {
				list = slices.Delete(list, i, i+1)
			}
			list = append(list, u)
		}
	}
	if over := len(list) - maxUnsorted; over > 0 {
		log.Printf("chat %s: %d reports left unsorted", c.meta.ID[:8], over)
		list = list[over:]
	}
	c.meta.Unsorted, c.meta.Later = list, later
}

// sortReports, at the end of a turn that brought these news: marks are what the agent named in its tags, words what the user sees of it, "" if
// it was for somebody else. Where several reports came at once, what it did or said counts for those it named only. Caller holds c.mu.
func (c *Chat) sortReports(news []TaskNews, marks []string, words string) {
	did := c.did
	c.did = nil
	if !c.keepsLedger() {
		return
	}
	for _, id := range marks {
		c.sorted(id, sortedNothing, "")
	}
	reports := map[string]bool{}
	for _, n := range news {
		if n.ends() || n.What == newsRemind || n.What == newsDue {
			reports[n.ID] = true
		}
	}
	for _, u := range slices.Clone(c.meta.Unsorted) {
		about := func(s string) bool {
			s = strings.ToLower(s)
			return len(reports) == 1 && reports[u.ID] || strings.Contains(s, strings.ToLower(u.Key)) || utf8.RuneCountInString(u.Title) >= 10 && strings.Contains(s, strings.ToLower(u.Title))
		}
		var added, later []string
		for _, d := range did {
			if about(d.text) && d.how == sortedAdded {
				added = append(added, d.what)
			} else if about(d.text) && d.how == sortedLater {
				later = append(later, d.what)
			}
		}
		switch {
		case len(added) > 0:
			c.sorted(u.Key, sortedAdded, strings.Join(added, ", "))
		case len(later) > 0:
			c.sorted(u.Key, sortedLater, strings.Join(later, "; "))
		case strings.TrimSpace(words) != "" && about(words):
			c.sorted(u.Key, sortedTold, "")
		}
	}
}

// sorted takes a report, or something put off, off the lists: false if it isn't there. Caller holds c.mu.
func (c *Chat) sorted(id, how, text string) bool {
	id = strings.ToLower(id)
	if i := slices.IndexFunc(c.meta.Later, func(l Later) bool { return l.key() == id }); i >= 0 {
		log.Printf("chat %s: %s is sorted: %s", c.meta.ID[:8], id, how)
		c.meta.Later = slices.Delete(slices.Clone(c.meta.Later), i, i+1)
		c.meta.News = slices.DeleteFunc(slices.Clone(c.meta.News), func(n TaskNews) bool { return n.ID == duePrefix+id })
		c.scheduleSave()
		return true
	}
	i := slices.IndexFunc(c.meta.Unsorted, func(u Unsorted) bool { return strings.EqualFold(u.Key, id) })
	if i < 0 {
		return false
	}
	c.meta.Unsorted = slices.Delete(slices.Clone(c.meta.Unsorted), i, i+1)
	c.meta.News = slices.DeleteFunc(slices.Clone(c.meta.News), func(n TaskNews) bool { return n.What == newsRemind && strings.EqualFold(n.Key, id) })
	if t := c.findTask(id); t != nil {
		t.event(evSorted, text)
		t.Events[len(t.Events)-1].Who = how
		c.todosChanged()
	}
	log.Printf("chat %s: the report of %s is sorted: %s", c.meta.ID[:8], id, how)
	c.scheduleSave()
	return true
}

// ---- what comes back ----

// isOver: the task is done, cancelled or deleted, in whatever project. Caller holds the chat's mu.
func (c *Chat) isOver(key string) bool {
	if t := c.findTask(key); t != nil {
		return t.Done > 0
	}
	t := storedByKey(key)
	return t == nil || t.Status == stDone
}

func storedByKey(key string) *storedTask {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	for _, t := range taskStore.byID {
		if strings.EqualFold(t.Key, key) {
			cp := storedTask{Status: t.Status}
			cp.Key, cp.Title = t.Key, t.Title
			return &cp
		}
	}
	return nil
}

// stepLedger adds to the news what was put off till now, and what was told and never sorted. Caller holds c.mu.
func (c *Chat) stepLedger() {
	if len(c.meta.Later)+len(c.meta.Unsorted) == 0 || !c.keepsLedger() || c.meta.Archived || c.deleted {
		return
	}
	now := time.Now()
	at := now.UnixMilli()
	if n := len(c.meta.News); n > 0 { // they've settled: it goes with them
		at = c.meta.News[n-1].At
	}
	later := slices.Clone(c.meta.Later)
	var due []TaskNews
	for i, l := range later {
		if l.Due == 0 && (l.At > 0 && now.UnixMilli() >= l.At || len(l.When) > 0 && !slices.ContainsFunc(l.When, func(k string) bool { return !c.isOver(k) })) {
			later[i].Due = now.UnixMilli()
			due = append(due, later[i].news(at))
		}
	}
	if len(due) > 0 {
		c.meta.Later = later
	}
	// A report whose task has been taken up again, or is gone, says nothing any more: the next one comes.
	if gone := func(u Unsorted) bool {
		t := c.findTask(u.Key)
		return t == nil || t.Cancelled || t.Done == 0 && !(t.Failed && u.What == newsFailed)
	}; slices.ContainsFunc(c.meta.Unsorted, gone) {
		c.meta.Unsorted = slices.DeleteFunc(slices.Clone(c.meta.Unsorted), gone)
		c.scheduleSave()
	}
	// With other news, or once by itself.
	fits := func(told int64, asked, by int) bool {
		if len(c.meta.News)+len(due) > 0 {
			return asked < maxReminded
		}
		return asked == by && now.Sub(time.UnixMilli(told)) > remindAfter
	}
	var again []TaskNews
	for _, l := range c.meta.Later {
		if l.Due > 0 && l.Told > 0 && fits(l.Told, l.Asked, 1) {
			again = append(again, l.news(at))
		}
	}
	for _, u := range c.meta.Unsorted {
		if fits(u.Told, u.Asked, 0) {
			again = append(again, TaskNews{At: at, What: newsRemind, ID: u.ID, Key: u.Key, Title: u.Title, Text: u.What, How: time.UnixMilli(u.At).Format("Jan 2, 15:04")})
		}
	}
	for _, n := range append(due, again...) {
		if !slices.ContainsFunc(c.meta.News, func(x TaskNews) bool { return x.ID == n.ID }) {
			c.addNews(n)
			c.scheduleSave()
		}
	}
}

func (l Later) news(at int64) TaskNews {
	return TaskNews{At: at, What: newsDue, ID: duePrefix + l.key(), By: l.key(), Title: clip(oneLine(l.Text), 120), Text: l.Text}
}

// ledgerWords is one of these news for the agent.
func (n TaskNews) ledgerWords() string {
	if n.What == newsDue {
		return n.By + ", which you put off, can be done now:\n" + indent(n.Text) + "\n  Do it, then: hegemon task sorted " + n.By + " \"<what came of it>\"."
	}
	how := "is done"
	if n.Text == newsFailed {
		how = "has failed"
	}
	return fmt.Sprintf("%s %q %s, you had its report on %s, and what came of it isn't noted. If you don't remember it: hegemon task show %s.", n.Key, clip(oneLine(n.Title), 120), how, n.How, n.Key)
}

// sortAsk is what the agent is to do about the reports among the news, and the tag it answers with if that's nothing; "" with no reports.
func sortAsk(news []TaskNews) string {
	var ids []string
	due := false
	for _, n := range news {
		due = due || n.What == newsDue
		if (n.ends() || n.What == newsRemind) && n.Key != "" && !slices.Contains(ids, n.Key) {
			ids = append(ids, n.Key)
		}
	}
	if len(ids) == 0 && due {
		return "\n\nIf it's done, or pointless by now, and there's nothing the user has to hear, answer with " + silentAnswer + "."
	} else if len(ids) == 0 {
		return ""
	}
	return "\n\nSort each: is there anything in it found, left undone or suggested that isn't a task yet, or anything promised here? Then add it (hegemon task add), put it off (hegemon task later) or say it, naming the ID it's from. If nothing is left to do about any of them, which is usual, the whole answer is this tag alone, with the IDs you have sorted: <hegemon-silent sorted=\"" +
		strings.Join(ids, " ") + "\"/>: then the user sees nothing of this."
}

// ledgerNote is what's open, for an agent that has lost the conversation. "" if nothing is. Caller holds c.mu.
func (c *Chat) ledgerNote() string {
	if !c.keepsLedger() {
		return ""
	}
	s := c.laterText()
	var ids []string
	for _, u := range c.meta.Unsorted {
		if !slices.ContainsFunc(c.meta.Telling, func(n TaskNews) bool { return n.ID == u.ID }) {
			ids = append(ids, u.Key+" "+fmt.Sprintf("%q", clip(oneLine(u.Title), 80)))
		}
	}
	if len(ids) > 0 {
		s += "\nReports you've had with nothing noted of what came of them (hegemon task show; then hegemon task sorted): " + strings.Join(ids, ", ")
	}
	return strings.TrimSpace(s)
}

// laterText is the list of what was put off. Caller holds c.mu.
func (c *Chat) laterText() string {
	if len(c.meta.Later) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("What you promised or put off (hegemon task later):\n")
	for _, l := range c.meta.Later {
		b.WriteString("- " + l.key() + l.until() + ": " + oneLine(l.Text) + "\n")
	}
	return b.String()
}

func (l Later) until() string {
	var w []string
	if len(l.When) > 0 {
		w = append(w, "when "+strings.Join(l.When, " and ")+map[bool]string{true: " is", false: " are"}[len(l.When) == 1]+" over")
	}
	if l.At > 0 {
		w = append(w, "at "+time.UnixMilli(l.At).Format("2006-01-02 15:04"))
	}
	switch {
	case l.Due > 0:
		return ", can be done now"
	case len(w) > 0:
		return ", " + strings.Join(w, ", or ")
	}
	return ""
}

// ---- commands ----

const laterUsage = `usage: hegemon task later [--when <task>]... [--at "2027-01-31 09:00"] "<what to do then>"; alone it shows the list. Off it: hegemon task sorted <p3> "<what came of it>"`

// laterCommand is `hegemon task later`. Caller holds c.mu.
func (c *Chat) laterCommand(r localRequest) (string, error) {
	text := strings.TrimSpace(r.Text)
	if text == "" {
		if s := c.ledgerNote(); s != "" {
			return s, nil
		}
		return "Nothing is put off, and all reports are sorted.", nil
	}
	if len(c.meta.Later) >= maxLater {
		return "", fmt.Errorf("%d things are put off already: that's the limit. Sort some of them first (hegemon task later shows them)", maxLater)
	}
	if utf8.RuneCountInString(text) > 2000 {
		return "", errors.New("up to 2000 characters: say it shorter, or make a task of it")
	}
	l := Later{Text: text, Made: time.Now().UnixMilli()}
	for _, k := range strings.Fields(strings.ToLower(strings.ReplaceAll(r.When, ",", " "))) {
		if c.findTask(k) == nil && storedByKey(k) == nil {
			return "", fmt.Errorf("no task %q (hegemon task list)", k)
		}
		if !slices.Contains(l.When, k) {
			l.When = append(l.When, k)
		}
	}
	if len(l.When) > 0 && !slices.ContainsFunc(l.When, func(k string) bool { return !c.isOver(k) }) {
		return "", fmt.Errorf("%s: over already, so there's nothing to wait for: do it now", strings.Join(l.When, ", "))
	}
	if r.At != "" {
		at, err := laterAt(r.At, time.Now().In(here()))
		if err != nil {
			return "", err
		}
		l.At = at.UnixMilli()
	}
	c.meta.LaterN++
	l.N = c.meta.LaterN
	c.meta.Later = append(slices.Clone(c.meta.Later), l)
	c.did = append(c.did, didNow{sortedLater, clip(oneLine(text), 300), text + " " + strings.Join(l.When, " ")})
	c.scheduleSave()
	back := "It comes back to you" + strings.TrimPrefix(l.until(), ",") + ", and after a compact."
	if len(l.When) == 0 && l.At == 0 {
		back = "With no task or time to wait for, it comes back only after a compact."
	}
	return "Noted as " + l.key() + ". " + back + " Once it's done: hegemon task sorted " + l.key() + " \"<what came of it>\".", nil
}

// laterAt reads a time: "2027-01-31 09:00", "09:00" (the next one), "+2h".
func laterAt(s string, now time.Time) (time.Time, error) {
	s = strings.TrimSpace(s)
	if d, err := time.ParseDuration(strings.TrimPrefix(s, "+")); err == nil && d > 0 {
		return now.Add(d), nil
	}
	if t, err := time.ParseInLocation("15:04", s, now.Location()); err == nil {
		at := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, now.Location())
		if !at.After(now) {
			at = at.AddDate(0, 0, 1)
		}
		return at, nil
	}
	at, err := time.ParseInLocation("2006-01-02 15:04", strings.Replace(s, "T", " ", 1), now.Location())
	if err != nil {
		return at, fmt.Errorf("--at %q isn't a time: \"2027-01-31 09:00\", \"09:00\" or \"+2h\"", s)
	}
	if !at.After(now) {
		return at, fmt.Errorf("%s is past already", s)
	}
	return at, nil
}

// sortedCommand is `hegemon task sorted`. Caller holds c.mu.
func (c *Chat) sortedCommand(r localRequest) (string, error) {
	text, how := clip(oneLine(r.Text), 600), sortedSaid
	if text == "" {
		how = sortedNothing
	}
	var done, not []string
	for _, id := range strings.Fields(r.Key) {
		told := slices.IndexFunc(c.meta.Telling, func(n TaskNews) bool { return n.ends() && strings.EqualFold(n.Key, id) })
		if told >= 0 { // in the very turn that brings it
			c.heardOf(c.meta.Telling[told : told+1])
		}
		if c.sorted(id, how, text) {
			done = append(done, id)
			if told >= 0 {
				c.meta.Telling = slices.Clone(c.meta.Telling)
				c.meta.Telling[told].Sorted = true
			}
		} else {
			not = append(not, id)
		}
	}
	if len(done) == 0 {
		return "", fmt.Errorf("nothing open under %s: it's sorted already, or was never there (hegemon task later shows what's open)", strings.Join(not, ", "))
	}
	s := "Noted: " + strings.Join(done, ", ") + "."
	if len(not) > 0 {
		s += " Nothing was open under " + strings.Join(not, ", ") + "."
	}
	return s, nil
}

// laterArgs and sortedArgs read the commands' arguments.
func (r *localRequest) laterArgs(args []string) error {
	var words []string
	for ; len(args) > 0; args = args[1:] {
		flag, v, eq := strings.Cut(args[0], "=")
		if flag != "--when" && flag != "--at" {
			if strings.HasPrefix(args[0], "--") {
				return errors.New(laterUsage)
			}
			words = append(words, args[0])
			continue
		}
		if !eq {
			if len(args) < 2 {
				return errors.New(laterUsage)
			}
			v, args = args[1], args[1:]
		}
		if flag == "--at" {
			r.At = v
		} else {
			r.When = strings.TrimSpace(r.When + " " + v)
		}
	}
	if r.Text = strings.Join(words, " "); r.Text == "" && r.When+r.At != "" {
		return errors.New(laterUsage)
	}
	return nil
}

func (r *localRequest) sortedArgs(args []string) error {
	n := 0
	for n < len(args) && sortedID.FindString(args[n]) == args[n] && args[n] != "" {
		n++
	}
	if n == 0 {
		return errors.New(`usage: hegemon task sorted <task or p3>... ["<what came of it>"]`)
	}
	r.Key, r.Text = strings.ToLower(strings.Join(args[:n], " ")), strings.Join(args[n:], " ")
	return nil
}

// ---- what the agents are told ----

// ledgerPrompt is a part of managerPrompt; chats that knew that before get it by itself.
const ledgerPrompt = `- Nothing that a task reports, and nothing you promise, may get lost: this conversation gets compacted, the app's lists don't. So the report of each finished or failed task has to be sorted, once: does it name something found, left undone or suggested that isn't a task yet? Add the task, put it off or tell the user, and name the ID of the task whose report it's from (in the new task's text, in what you put off, in your words). If nothing is left to do, name its ID in the tag instead, which costs nothing: <hegemon-silent sorted="hgm-abc123 hgm-def456"/>. Otherwise: hegemon task sorted <ID>... "<what came of it, briefly>". What isn't sorted the app reminds you of. If the news say that a report is shortened, read it whole first (hegemon task show).
- What you promise ("when that's done, I'll…") or put off goes on the app's list in the same turn, not only into your words: hegemon task later --when <task> "<what to do then, so that you understand it with all of this forgotten>". Several --when wait for all of them; --at "2027-01-31 09:00" for a time; with neither it's only kept. It comes back to you by itself then, and after a compact; hegemon task later shows the list. Once it's done or pointless: hegemon task sorted <p3> "<what came of it>", or its number in the tag. What can be a task right away is a task.`

const ledgerNews = "What you have to do about the tasks' reports, and what you promise, is now kept by the app too.\n\n"

// ledgerRev brought it to the chats that go on.
const ledgerRev = scheduleRev + 1

func (c *Chat) tellLedger() bool {
	return c.keepsLedger() && c.meta.PromptRev >= managerRev && c.meta.PromptRev < ledgerRev
}
