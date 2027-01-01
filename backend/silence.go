package main

import (
	"regexp"
	"slices"
	"strings"
)

// How an agent says nothing: its answer is silentTag alone. Until Dec 30 it was the word SILENT (silentWord), which the chats of before
// may go on saying. A tag, since the app's own words to the agents stand in one too (<lunokod-note>), and since it can't be taken for
// words of an answer whatever stands beside it: GPT-6.2 Sol wrote "SILENT reste", and the user saw it (hgm-6a72aj).
//
// Neither is ever seen by the user, whatever led to it (hgm-wbnzqw; the user, Dec 27, of a "SILENT" with its time and price under it:
// "what's this, it's not the first time"). They're hidden by what they are, not by what began the turn: while they stream (veil), beside
// other words (shownText), and in what was saved before (unsaid). What began the turn decides what is left when it's over (newsTurn):
// nothing if it was the app, a program or another agent; a line that says so (nothingToAdd) if the user has written and got no word.
//
// A slip of the model's hides nothing real and shows nothing of ours (unmark, trifle): the marks go, and what's left is seen, unless
// nobody waits for it and it's a word or three. While the user waits, only the tag and "SILENT" by itself count: "Silent" may be somebody's
// answer.

const (
	silentTag  = "<lunokod-silent/>"
	silentWord = "SILENT"
)

const nothingToAdd = "Read, nothing to add"

const wordMarks = " \n\t*_`.[]()\""

func trimWord(s string) string { return strings.Trim(s, wordMarks) }

func isWord(s string) bool { return trimWord(s) == silentWord }

const (
	tagOpen = `(?:<|&lt;)[ \t]*/?[ \t]*`
	tagName = oursRe + `[-_ ]?silent` // chats of before Jan 1, 2027 may go on saying the old one
)

var (
	// With what the agent has sorted in it (ledger.go), so it may be long. The tag as the models may write it: closed or not, a pair, in any case, with something inside.
	tagMark = regexp.MustCompile(`(?i)` + tagOpen + tagName + `(?:[^<>&\n]{0,600}(?:>|&gt;)|\b[ \t]*/?)`)
	// Alone on its line its name may be short.
	tagLine = regexp.MustCompile(`(?i)^` + tagOpen + `(?:` + tagName + `|silent)(?:[ \t]+sorted[^<>&\n]{0,600})?[ \t]*/?[ \t]*(?:>|&gt;)?(?:` + tagOpen + `(?:` + tagName + `|silent)[ \t]*(?:>|&gt;)?)?$`)
	// One being written, at the end.
	tagBegun = regexp.MustCompile(`(?i)(?:<|&lt;)[ \t]*/?[ \t]*([a-z_ -]*)([^<>\n]*)$`)
	oneFence = regexp.MustCompile("^\\s*```[a-z]*(?:\\s|$)")
)

// core is a text without a code block or other marks around all of it.
func core(s string) string {
	if at := oneFence.FindString(s); at != "" {
		s = strings.TrimSuffix(strings.TrimRight(s[len(at):], " \n\t"), "```")
	}
	return trimWord(s)
}

func isTag(s string) bool { return tagLine.MatchString(core(s)) }

// cutTags takes the tags out of a text, but not those in its code, which are told of.
func cutTags(s string) (string, bool) {
	if !strings.Contains(strings.ToLower(s), "silent") {
		return s, false
	}
	if isTag(s) {
		return "", true
	}
	var out strings.Builder
	found, fence := false, false
	for l := range strings.Lines(s) {
		switch {
		case strings.HasPrefix(strings.TrimSpace(l), "```"):
			fence = !fence
		case fence:
		case isTag(l):
			l, found = l[len(strings.TrimRight(l, "\n")):], true
		default:
			at, kept := 0, ""
			for _, m := range tagMark.FindAllStringIndex(l, -1) {
				if strings.Count(l[:m[0]], "`")%2 == 0 {
					kept, at, found = kept+l[at:m[0]], m[1], true
				}
			}
			l = kept + l[at:]
		}
		out.WriteString(l)
	}
	return out.String(), found
}

// besideWord: the line is the word with one before it or two after, as in "SILENT reste".
func besideWord(l string) bool {
	f := strings.Fields(l)
	i := slices.IndexFunc(f, isWord)
	return i >= 0 && i <= 1 && len(f)-i <= 3 && !strings.ContainsAny(l, "?=0123456789")
}

// unmark is a finished text without the marks of silence, and whether it had any. strict: somebody waits for the words, so only the tag
// and the bare word are marks.
func unmark(s string, strict bool) (rest string, marked bool) {
	rest, marked = cutTags(s)
	t := strings.TrimRight(rest, " \n\t")
	i := strings.LastIndex(t, "\n") + 1
	switch line := t[i:]; {
	case isWord(line), !strict && (isSilent(line) || besideWord(line)):
		rest, marked = t[:i], true
	case !strict:
		if first, more, ok := strings.Cut(strings.TrimLeft(t, " \n\t"), "\n"); ok && isWord(first) {
			rest, marked = more, true
		}
	}
	if !marked {
		return s, false
	}
	return strings.TrimRight(rest, " \n\t"), true
}

// trifle: what stands beside a mark and is nothing to show to somebody who hasn't asked: "reste", "All as agreed."
func trifle(s string) bool {
	return len(strings.Fields(s)) <= 3 && !strings.ContainsAny(s, "?0123456789")
}

// mute: the answer says that there's nothing to say, and no more. waited: by the user, or by a task that has asked.
func mute(s string, waited, strict bool) bool {
	rest, marked := unmark(s, strict)
	return marked && (strings.TrimSpace(rest) == "" || !waited && trifle(rest))
}

// shownText is a text without the marks in it. While it streams, what may become one is held back as well; what's shown then only
// ever grows, so that appendTo can send the difference.
func shownText(s string, streaming bool) string {
	if !streaming {
		s, _ = unmark(s, true)
		return s
	}
	if b := core(s); s != "" && (b == "" || mayTag(b)) {
		return ""
	}
	i := strings.LastIndex(strings.TrimRight(s, " \n\t"), "\n") + 1
	if line := s[i:]; strings.TrimSpace(line) != "" && (mayWord(line) || mayTag(trimWord(line))) {
		s = s[:i]
	} else if j := max(strings.LastIndex(line, "<"), strings.LastIndex(line, "&lt;")); j < 0 {
	} else if m := tagBegun.FindStringSubmatchIndex(line); m != nil && mayTag(line[m[0]:]) && strings.Count(line[:m[0]], "`")%2 == 0 {
		s = s[:i+m[0]]
	}
	rest, found := cutTags(s)
	if found { // a word or three after it aren't shown yet: they may be a slip
		if m := tagMark.FindAllStringIndex(s, -1); len(m) > 0 {
			if after := s[m[len(m)-1][1]:]; trifle(after) {
				rest = strings.TrimSuffix(rest, after)
			}
		}
	}
	return rest
}

// mayWord: what has come so far of a line may still become the word, or the word with a slip beside it.
func mayWord(s string) bool {
	return strings.HasPrefix(silentWord, trimWord(s)) || strings.HasPrefix(trimWord(s), silentWord) && besideWord(s)
}

// mayTag: so for the tag, from its first character.
func mayTag(s string) bool {
	if len(s) > 640 || !strings.HasPrefix(s, "<") && !strings.HasPrefix(s, "&") { // a long answer comes by here with each piece of it
		return false
	}
	m := tagBegun.FindStringSubmatchIndex(s)
	if m == nil || m[0] != 0 {
		return tagLine.MatchString(s) || s != "" && strings.HasPrefix("&lt;", s)
	}
	name := strings.NewReplacer("-", "", "_", "", " ", "").Replace(strings.ToLower(s[m[2]:m[3]]))
	if m[4] == m[5] && (strings.HasPrefix("lunokodsilent", name) || strings.HasPrefix("hegemonsilent", name) || strings.HasPrefix("silent", name)) {
		return true
	}
	name = strings.Replace(name, oldWord, nowWord, 1)
	return strings.HasPrefix(name, "lunokodsilent") && (len(s) <= 48 || strings.HasPrefix(name, "lunokodsilentsorted"))
}

// forApp is the item as the apps get it: itself, or a copy.
func (it *Item) forApp() *Item { return it.shownAs(true) }

func (it *Item) shownAs(strict bool) *Item {
	if it.Kind != "text" {
		return it
	}
	s := shownText(it.Text, it.State == "streaming")
	if it.State != "streaming" && !strict {
		s, _ = unmark(it.Text, false)
	}
	if s == it.Text {
		return it
	}
	cp := *it
	cp.Text = s
	return &cp
}

// waits: somebody waits for the words of the turn under way; strict as in unmark: not with news that came in the middle of their
// answer, after which the agent may say to those that there's nothing. Caller holds c.mu.
func (c *Chat) waits() (waited, strict bool) {
	if c.turnBy(nil) == "tasks" {
		return false, false
	}
	user, asked := c.whoWaits()
	return user || asked, (user || asked) && !c.newsVeiled()
}

// fromUser: a message of the user's that the agent has taken, and not the app's, a program's or another agent's.
func (it *Item) fromUser() bool {
	return it.usersOwn() && !newsItem(it.ID) && !strings.HasPrefix(it.ID, "u-"+replyItem) && !it.asksChat() && it.From != fromTasks
}

// fromTasks: the queue's own messages to a task's session.
const fromTasks = "Tasks"

// fromList: until Dec 23 a task of the user's was done in the chat itself, in their own words.
const fromList = "From tasks"

// whoWaits tells who waits for the words of the turn under way: the user, or a task that has asked the chat something. Neither: the
// agent goes on by itself. Caller holds c.mu.
func (c *Chat) whoWaits() (user, asked bool) {
	for it := range c.backward() {
		switch {
		case it.Kind == "turn" && it.State != "quiet", it.Kind == "fresh":
			return false, asked
		case it.fromUser():
			return true, asked
		case it.asksChat() && it.State != "queued":
			asked = true
		}
	}
	return false, asked
}

// silentTurn: a turn that isn't about the tasks' news has ended with the word; what's left of it. Caller holds c.mu.
func (c *Chat) silentTurn(turn *Item, user, asked, spoke, acted bool) {
	switch {
	case user:
		turn.State = "" // it looked empty
		if !spoke {
			c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: nothingToAdd})
		}
	case asked:
		turn.State = "" // the task gets its answer, and goes on (linkTurn)
	case !spoke || !c.asksUser():
		turn.State = "quiet"
		if !spoke && !acted {
			c.dropThoughts()
		}
	}
}

// dropThoughts takes off what the agent thought in the turn that ends. Caller holds c.mu.
func (c *Chat) dropThoughts() {
	for i := len(c.items) - 1; i >= 0 && c.items[i].Kind != "turn" && c.items[i].Kind != "fresh"; i-- {
		if c.items[i].Kind == "thinking" {
			c.del(c.items[i].ID)
		}
	}
}

// unsaid is a saved conversation without the marks in it, as newsTurn would have left it.
func unsaid(items []*Item) []*Item {
	has := func(it *Item) bool {
		if it.Kind != "text" {
			return false
		}
		_, marked := unmark(it.Text, false)
		return marked
	}
	if !slices.ContainsFunc(items, has) {
		return items
	}
	out := make([]*Item, 0, len(items))
	var word *Item                                          // the last one of this turn
	user, asked, spoke, begun := false, false, false, false // begun: it's known who waits, a page may begin in the middle of a turn
	for _, it := range items {
		switch {
		case has(it) && it.State != "streaming":
			waited := user || asked || !begun
			if mute(it.Text, waited, waited) {
				word = it
				continue
			}
			it, spoke = it.shownAs(waited), true
		case it.Kind == "text" && it.Parent == "":
			spoke = true
		case it.fromUser():
			user, spoke, begun = true, false, true
		case it.asksChat():
			asked, begun = true, true
		case it.Kind == "turn":
			if word != nil && !spoke && it.Error == "" {
				cp := *it
				switch {
				case user:
					cp.State = ""
					out = append(out, &Item{ID: word.ID, Kind: "notice", Text: nothingToAdd, TS: word.TS})
				case !asked:
					cp.State = "quiet"
				}
				it = &cp
			}
			word, spoke, begun = nil, false, true
			if it.State != "quiet" {
				user, asked = false, false
			}
		case it.Kind == "fresh":
			word, user, asked, spoke, begun = nil, false, false, false, true
		}
		out = append(out, it)
	}
	return out
}

// ---- what the agents are told ----

// silentRev brought silentPrompt to the chats that know the word from managerPrompt or planningPrompt.
const silentRev = wholeRev + 1

const silentPrompt = "- The same tag alone when something of your own has ended in the background, a command or an agent, and what came of it means nothing to the user or was said already. If they wait for it, or something went wrong that they should know of, tell them. A message the user has written themselves is never answered with that tag: say something, however short."

const silentNews = "About the tag " + silentTag + ", with which you answer the news when there's nothing to say:\n\n"

// silentAnswer is how the agents are asked for it, everywhere.
const silentAnswer = "the tag " + silentTag + " alone, the whole answer being that one tag"

// tagRev brought silentTag to the chats that know silentWord.
const tagRev = projectLinksRev + 1

const tagNote = "When you have nothing to say to the app's news or the like, the whole answer is now the tag " + silentTag + " alone, instead of the single word " + silentWord + ". When to answer so stays as it was."

func (c *Chat) tellTag() bool {
	return c.ofProject() && c.meta.PromptRev >= c.knowsSilence() && c.meta.PromptRev < tagRev
}

// knowsSilence is the revision that told this kind of chat how to say nothing.
func (c *Chat) knowsSilence() int {
	if c.isPlanning() {
		return planningRev
	}
	return managerRev
}

func (c *Chat) tellSilent() bool {
	return c.ofProject() && c.meta.PromptRev >= c.knowsSilence() && c.meta.PromptRev < silentRev
}
