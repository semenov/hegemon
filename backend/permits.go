package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Steps of a task that only the user can let through (hgm-tv88eq, Dec 27: Antigravity's automatic review left a build for the
// user's iPhone to them; we said no at once, since nobody is there in a task. They had said yes in the task twice, and the same
// command was turned down again).
//
// The agent isn't kept waiting: its request gets a no, the step is noted with the task (Todo.Permits), and the agent does what
// doesn't depend on it. When it reports, or stops, the task waits for the user as a blocked one does, without a place in the queue
// or a program running: the report has the very command, and two ready answers. Allow lets that step through once, when the agent
// runs it again and its review leaves it to the user again. So the answer may come in a minute or in two days, over restarts too.
//
// Only the user's own answer in the app allows anything, the button or a plain yes in the comments (permitWord): not another agent's,
// nor the chat's that passes their words on, nor a task's own reading of what they said in a talk. A changed command is another one, and is asked about anew.

// Permit is a step the user is asked about, or has been.
type Permit struct {
	Agent string          `json:"agent"` // whose review left it to them
	Tool  string          `json:"tool"`
	Input json.RawMessage `json:"input"`
	Cwd   string          `json:"cwd,omitempty"` // where it runs, if the agent says it
	Dir   string          `json:"dir"`           // the project's folder then: next time it may be another copy
	At    int64           `json:"at"`            // unix ms
	State string          `json:"state"`
	Why   string          `json:"why,omitempty"`  // the review's reason, if it gives one
	Gate  bool            `json:"gate,omitempty"` // Lunokod's soft check judged it (gate.go)

	Review *deniedReview `json:"review,omitempty"` // Codex: what its reviewer has to be told after a yes
}

// reviewer is whose check left the step to the user.
func (p Permit) reviewer() string {
	if p.Gate || p.Agent == agentName(engineOpenCode) { // ours judged it (gate.go)
		return "Lunokod's automatic check"
	}
	return p.Agent + "'s own automatic review"
}

func (p Permit) reviewerRu() string {
	if p.Gate || p.Agent == agentName(engineOpenCode) {
		return "автоматическая проверка Lunokod"
	}
	return "автоматическая проверка самого " + p.Agent
}

const (
	permitOpen    = "open"
	permitAllowed = "allowed" // and not run yet
	permitDenied  = "denied"
	permitFull    = "full" // no state: it isn't noted, too many wait already

	maxPermits    = 3    // open at once: one question holds them all
	maxPermitShow = 5000 // characters of a step in the question
)

func (p Permit) fields() map[string]any {
	m := map[string]any{}
	json.Unmarshal(p.Input, &m)
	return m
}

func (p Permit) str(key string) string { s, _ := p.fields()[key].(string); return s }

// same: the very same step, though perhaps in another copy of the project. The agent's word on what it's for doesn't count.
func (p Permit) same(o Permit) bool {
	key := func(p Permit) string {
		m := p.fields()
		for _, k := range []string{"description", "timeout", "run_in_background"} {
			delete(m, k)
		}
		for k, v := range m {
			if s, ok := v.(string); ok {
				if k == "command" {
					s = strings.TrimSpace(s)
				}
				m[k] = p.in(s, "\x00")
			}
		}
		return p.Tool + string(mustJSON(m))
	}
	return key(p) == key(o)
}

// sameWhere: in the same folder too.
func (p Permit) sameWhere(o Permit) bool {
	where := func(p Permit) string {
		if p.Cwd == "" || p.Cwd == p.Dir {
			return ""
		}
		return p.in(p.Cwd, "\x00")
	}
	return p.same(o) && where(p) == where(o)
}

// in puts another folder in place of the project's.
func (p Permit) in(s, dir string) string {
	if p.Dir == "" {
		return s
	}
	var out strings.Builder
	for {
		i := strings.Index(s, p.Dir)
		if i < 0 {
			return out.String() + s
		}
		out.WriteString(s[:i])
		s = s[i+len(p.Dir):]
		if s != "" && (s[0] == '-' || s[0] == '_' || s[0] == '.' || s[0] >= '0' && s[0] <= '9' || s[0] >= 'a' && s[0] <= 'z' || s[0] >= 'A' && s[0] <= 'Z') {
			out.WriteString(p.Dir) // another folder, whose name begins the same
		} else {
			out.WriteString(dir)
		}
	}
}

// movedTo is the step as it is in this folder.
func (p Permit) movedTo(dir string) Permit {
	m := p.fields()
	for k, v := range m {
		if s, ok := v.(string); ok {
			m[k] = p.in(s, dir)
		}
	}
	p.Input, p.Cwd, p.Dir = mustJSON(m), p.in(p.Cwd, dir), dir
	return p
}

func (t Todo) permits(state string) (out []Permit) {
	for _, p := range t.Permits {
		if p.State == state {
			out = append(out, p)
		}
	}
	return out
}

// asksPermit: the user has such a question before them.
func (t Todo) asksPermit() bool {
	return !t.Running && t.Skipped != "" && !t.Failed && len(t.permits(permitOpen)) > 0
}

// setPermits: what's there may be in a copy of the task elsewhere, so it's a new list.
func (t *Todo) setPermits(f func(Permit) (Permit, bool)) {
	var out []Permit
	for _, p := range t.Permits {
		if p, keep := f(p); keep {
			out = append(out, p)
		}
	}
	t.Permits = out
}

// noPermits takes back what's still asked: the task goes on without an answer to it.
func (t *Todo) noPermits() {
	t.setPermits(func(p Permit) (Permit, bool) { return p, p.State != permitOpen })
}

// ---- from the agent ----

// askPermit is how it stands with a step its agent's review has left to the user. ask: if it's a new one, it's noted, to be asked.
// No lock held.
func (c *Chat) askPermit(task string, p Permit, ask bool) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.todoAt(task)
	if i < 0 || !c.todos[i].Running { // only a talk about it
		return ""
	}
	t := &c.todos[i]
	for _, had := range t.Permits {
		if had.sameWhere(p) {
			return had.State
		}
	}
	if !ask {
		return ""
	}
	if len(t.permits(permitOpen)) >= maxPermits {
		return permitFull
	}
	p.At, p.State = time.Now().UnixMilli(), permitOpen
	t.Permits = append(slices.Clone(t.Permits), p)
	log.Printf("chat %s: task %s: a step is for the user to allow", c.meta.ID[:8], t.Key)
	c.todosChanged()
	return permitOpen
}

// permitRan: a step has gone through, so the user's yes to it is used up. No lock held.
func (c *Chat) permitRan(task string, p Permit) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := c.todoAt(task); i >= 0 {
		t := &c.todos[i]
		n := len(t.Permits)
		t.setPermits(func(had Permit) (Permit, bool) { return had, had.State != permitAllowed || !had.same(p) })
		if len(t.Permits) < n {
			c.todosChanged()
		}
	}
}

// unaskPermits: the agent does without the steps noted, so nobody is asked about them. No lock held.
func (c *Chat) unaskPermits(task, why string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.permitsIn(task) {
		return "", errors.New("no step of this task waits for the user's Allow")
	}
	if why == "" {
		return "", errors.New("say why the step isn't needed: hegemon task unask \"<why>\"")
	}
	for _, id := range c.together(task) {
		if i := c.todoAt(id); i >= 0 && len(c.todos[i].permits(permitOpen)) > 0 {
			c.todos[i].noPermits()
			c.todos[i].event(evStep, clip(oneLine(why), maxEntry))
		}
	}
	c.todosChanged()
	return "Noted: the user isn't asked about it.", nil
}

// ---- the question ----

// gatherPermits: of several tasks done in one session, the one reported on now brings the open ones to the user. Caller holds c.mu.
func (c *Chat) gatherPermits(id string) {
	i := c.todoAt(id)
	if i < 0 {
		return
	}
	for _, o := range c.together(id) {
		if j := c.todoAt(o); j >= 0 && o != id {
			if open := c.todos[j].permits(permitOpen); len(open) > 0 {
				c.todos[i].Permits = append(slices.Clone(c.todos[i].Permits), open...)
				c.todos[j].noPermits()
			}
		}
	}
}

// permitsIn: the session that does this task has steps to ask the user about. Caller holds c.mu.
func (c *Chat) permitsIn(task string) bool {
	return slices.ContainsFunc(c.together(task), func(id string) bool {
		i := c.todoAt(id)
		return i >= 0 && len(c.todos[i].permits(permitOpen)) > 0
	})
}

func inRussian(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) >= 0
}

var leadingCd = regexp.MustCompile(`^cd (?:"[^"]*"|'[^']*'|\S+) && `)

// brief is the step in a line, for the question itself, which a notification shows alone.
func (p Permit) brief() string {
	s := p.str("command")
	if s != "" {
		s = leadingCd.ReplaceAllString(strings.TrimSpace(s), "")
	} else if s = p.str("file_path"); s == "" {
		s = p.Tool + " " + string(mustJSON(p.fields()))
	}
	s = clip(strings.ReplaceAll(oneLine(s), "`", "'"), 140)
	return "`" + s + "`"
}

// shown is the step whole, as Markdown.
func (p Permit) shown(ru bool) string {
	say := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	head, kind, body := "", "", ""
	switch {
	case p.str("command") != "":
		kind, body = "sh", strings.TrimSpace(p.str("command"))
		if head = oneLine(p.str("description")); head != "" {
			head = say("The agent calls it: ", "Агент назвал его так: ") + clip(head, 200)
		}
		if p.Cwd != "" && p.Cwd != p.Dir {
			head = strings.TrimSpace(head + "\n\n" + say("In the folder ", "В папке ") + "`" + p.Cwd + "`")
		}
	case p.Tool == "Edit":
		head, kind = say("A change of the file ", "Изменение файла ")+"`"+p.str("file_path")+"`", "diff"
		sign := func(mark, s string) string { return mark + strings.ReplaceAll(s, "\n", "\n"+mark) }
		body = sign("-", p.str("old_string")) + "\n" + sign("+", p.str("new_string"))
	case p.Tool == "Write":
		head, body = say("The file ", "Записать файл ")+"`"+p.str("file_path")+"`", p.str("content")
	default:
		body = p.Tool + "\n" + string(mustJSON(p.fields()))
	}
	if utf8.RuneCountInString(body) > maxPermitShow {
		body = headTail(body, maxPermitShow)
		head = strings.TrimSpace(head + "\n\n" + say("It's long: a part is left out here at […], the task's conversation has it whole.", "Он длинный: здесь на месте […] часть пропущена, целиком он есть в разговоре задачи."))
	}
	fence := "```"
	for strings.Contains(body, fence) {
		fence += "`"
	}
	return strings.TrimSpace(head + "\n\n" + fence + kind + "\n" + body + "\n" + fence)
}

// permitReport is what the user reads: the agent's words on what it's about, whose review didn't let the step through, the step
// itself, and the question with its two answers. In the task's language, as the agents' own reports are. Caller holds c.mu.
func permitReport(t Todo, words string) string {
	words, _ = splitReplies(words)
	words = clip(strings.TrimSpace(words), 3000)
	ru := inRussian(t.Text + t.Title + words)
	open := t.permits(permitOpen)
	one := len(open) == 1
	say := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	var parts []string
	if words != "" {
		parts = append(parts, words)
	}
	who, whoRu := open[0].reviewer(), open[0].reviewerRu()
	why, whyRu := "It gave no reason.", "Причину она не назвала."
	if open[0].Why != "" {
		why, whyRu = "Its reason: “"+clip(oneLine(open[0].Why), 500)+"”.", "Её причина: «"+clip(oneLine(open[0].Why), 500)+"»."
	}
	if one {
		parts = append(parts, say("This step wasn't let through by "+who+", which left it to you. "+why, "Этот шаг не пропустила "+whoRu+" и оставила решение вам. "+whyRu))
	} else {
		parts = append(parts, say("These steps weren't let through by "+who+", which left them to you. "+why, "Эти шаги не пропустила "+whoRu+" и оставила решение вам. "+whyRu))
	}
	var briefs []string
	for _, p := range open {
		parts = append(parts, p.shown(ru))
		briefs = append(briefs, p.brief())
	}
	if a := agreedOf(t); a != "" {
		parts = append(parts, say("What you have agreed to in this task before: “", "На что вы уже согласились в этой задаче: «")+clip(oneLine(a), 500)+say("”", "»"))
	}
	if one {
		do := say("run", "выполнить")
		if open[0].str("command") == "" {
			if do = say("take the step", "сделать шаг"); open[0].Tool == "Edit" || open[0].Tool == "Write" {
				do = say("change the file", "изменить файл")
			}
		}
		parts = append(parts, say("Allow the task to "+do+", once: ", "Разрешить задаче один раз "+do+" ")+briefs[0]+"?")
		return strings.Join(parts, "\n\n") + say("\n\n- → Allow\n- → Deny", "\n\n- → Разрешить\n- → Отклонить")
	}
	parts = append(parts, say("Allow the task these steps, each once: ", "Разрешить задаче эти шаги, каждый один раз: ")+strings.Join(briefs, ", ")+"?")
	return strings.Join(parts, "\n\n") + say("\n\n- → Allow all\n- → Deny all", "\n\n- → Разрешить все\n- → Отклонить все")
}

// ---- the answer ----

var (
	permitYes = []string{"allow", "allow all", "разрешить", "разрешить все", "разрешить всё", "разрешаю"}
	permitNo  = []string{"deny", "deny all", "don't allow", "dont allow", "no don't allow", "отклонить", "отклонить все", "отклонить всё", "не разрешать", "не разрешаю", "нет не разрешаю", "не надо", "нет не надо"}
	// These count only while nobody has said anything after the question: later they may answer that.
	bareNo = []string{"no", "нет"}
	// A yes in the user's own words is made of these and nothing else: "да, ставь", "ok, run it".
	yesSay  = []string{"allow", "разрешаю", "разрешить"}
	yesDo   = []string{"ставь", "устанавливай", "установи", "поставь", "запускай", "запусти", "выполняй", "выполни", "run", "install"}
	yesBare = []string{"yes", "ok", "okay", "sure", "yep", "да", "ок", "окей", "ага", "давай", "делай", "можно", "конечно", "ahead", "do"}
	yesFill = []string{"go", "it", "please", "all", "them", "ну", "это", "их", "его", "её", "все", "всё", "пожалуйста", "хорошо"}
)

// What was said since the question: nothing, something, or the agent has asked something itself, which a yes may be about.
const (
	talkNone = iota
	talkSome
	talkAsks
)

// permitWord is what an answer says to such a question: allowed, denied, or "" for anything that isn't plainly one of the two: a
// condition, a "but", a question of theirs. Only the server reads it so, never an agent. A button's words may have others under them,
// sent along with something attached.
func permitWord(answer string, talk int) string {
	first, rest, _ := strings.Cut(strings.TrimSpace(answer), "\n")
	if strings.Contains(first, "?") {
		return ""
	}
	first = strings.ToLower(strings.Join(strings.Fields(strings.NewReplacer(",", " ", ".", " ", "!", " ", "’", "'").Replace(first)), " "))
	switch {
	case slices.Contains(permitYes, first):
		return permitAllowed
	case slices.Contains(permitNo, first), talk == talkNone && slices.Contains(bareNo, first):
		return permitDenied
	case strings.TrimSpace(rest) != "":
		return ""
	}
	say, do, bare := false, false, false
	for _, w := range strings.Fields(first) {
		switch {
		case slices.Contains(yesSay, w):
			say = true
		case slices.Contains(yesDo, w):
			do = true
		case slices.Contains(yesBare, w):
			bare = true
		case !slices.Contains(yesFill, w):
			return ""
		}
	}
	if say || do && talk != talkAsks || bare && talk == talkNone {
		return permitAllowed
	}
	return ""
}

// talkedSince: caller holds c.mu.
func (t *Todo) talkedSince() int {
	said := talkNone
	for _, e := range slices.Backward(t.Events) {
		if e.reports() {
			break
		}
		if e.Kind != evSaid && e.Kind != evReplied {
			continue
		}
		if e.Kind == evReplied && strings.Contains(e.Text, "?") {
			return talkAsks
		}
		said = talkSome
	}
	return said
}

// decidePermits puts the user's word down; "": they said something else, and the step isn't allowed by that.
func (t *Todo) decidePermits(word string) {
	if word == "" {
		t.noPermits()
		return
	}
	t.setPermits(func(p Permit) (Permit, bool) {
		if p.State == permitOpen {
			p.State = word
		}
		return p, true
	})
}

// ---- what the agent is told ----

// left says whose decision it was, so that the agent doesn't tell the user something else.
func (p Permit) left() string {
	if p.Gate || p.Agent == agentName(engineOpenCode) {
		return "Lunokod's automatic check didn't let it through and leaves it to the user (" + strings.TrimSuffix(cmp.Or(p.Why, "no reason given"), ".") + "). Nobody has said no."
	}
	s := "It was the automatic review of " + p.Agent + " that didn't let it through and left it to the user: not Lunokod, and nobody has said no."
	if p.Why != "" {
		return s + " Its reason: " + p.Why
	}
	return s + " It gives no reason, so don't name one, and don't guess."
}

// permitRules is in every task's rules: Claude's and Codex's own reviews refuse in words of their own, which say nothing of it.
const permitRules = `- A step that an automatic review doesn't let through isn't lost: the app has noted it, and asks the user once you report, with that very step and the buttons Allow and Deny. So don't try it again and don't look for a way around it; do what doesn't depend on it. If the task can't be finished without it: hegemon task blocked, saying what the step is for, with no question of your own. Finished without it, or with something harmless instead: report as usual, nobody is asked. If you have to ask the user something else: first hegemon task unask "<why the step isn't needed>".`

// permitTold is the message after a step was put before the user.
func permitTold(p Permit, how, what string) string {
	what = clip(what, 500)
	switch how {
	case permitDenied:
		return "This step wasn't allowed: " + what + "\nThe user has said no to this very step. Don't try it again or look for a way around it. Go on with what doesn't depend on it; if the task can't be finished without it, hegemon task blocked."
	case permitFull:
		return "This step didn't run: " + what + "\n" + p.left() + " The user is about to be asked about other steps of yours, and this one isn't added to them. Stop here: put your work into the state in which a blocked task is left, then hegemon task blocked, with a few sentences on what those steps are for. You can come to this one after the answer."
	}
	return "This step didn't run: " + what + "\n" + p.left() + `
The app will ask the user, once you've reported: they see this very step with the buttons Allow and Deny, and may answer in hours. Your session goes on then.
- Now do what doesn't depend on it. Don't try the step again, and don't look for a way around it: no other command that does the same, no script for the user to run instead.
- When only this is left: put your work into the state in which a blocked task is left, then hegemon task blocked, with these two parts on standard input, in the user's language, the names of the parts in English:

` + permitWords + `

  No question, no ready answers and no command in it: the app adds them.
- If the task turns out to be finished without the step, report it as done. Then nobody is asked.`
}

// permitNote goes with the message that takes the task up again: what the user has said to its steps. dir: the folder it works in now.
func permitNote(t Todo, dir string) string {
	var s []string
	for _, p := range t.permits(permitAllowed) {
		p = p.movedTo(dir)
		do := "Make this very change: " + p.Tool + " " + string(mustJSON(p.fields()))
		if cmd := p.str("command"); cmd != "" {
			if do = "Run exactly this, to the letter"; p.Agent == agentName(engineCodex) || p.Agent == agentName(engineAntigravity) {
				do += ", outside the sandbox as before"
			}
			if p.Cwd != "" {
				do += ", in " + p.Cwd
			}
			do += ":\n" + cmd
		}
		s = append(s, "The user has pressed Allow for a step of yours that "+p.reviewer()+" had left to them. "+do+"\nIf the review leaves it to the user again, the app says yes in their name, once. It holds for this step only: a changed one is asked about anew.")
	}
	for _, p := range t.permits(permitDenied) {
		s = append(s, "The user has said no to this step of yours: "+clip(p.brief(), 300)+". Leave it out, and don't look for a way around it. If the task can't be finished without it, say so in the report.")
	}
	return strings.Join(s, "\n\n")
}

// permitNudge: the session has stopped without a report, and the user is still to be asked.
func permitNudge(t Todo) string {
	if len(t.permits(permitOpen)) == 0 {
		return ""
	}
	return "A step of this task waits for the user's Allow. The app asks them as soon as you report: hegemon task blocked, with a few sentences on what the step is for, no question and no ready answers."
}

// permitTalk goes with what the user writes while the question is before them.
const permitTalk = "- What they're asked is whether a step may run that the agent's own automatic review has left to them. Only the button Allow allows it, or a plain yes of theirs, which the app reads by itself (\"allow\", \"yes, run it\", «разрешаю», «да, ставь») and which then doesn't come to you: neither hegemon task go nor your word does. If they seem to want it to run, but said it another way, tell them to press Allow, and don't use go. If they want the task done another way, without that step: hegemon task go.\n"

// permitNews goes to the project's chat with the question.
const permitNews = "\n\n(Whether this step may run only the user can say, with the button of that question, which stands in the inbox and on the task's page: a yes passed on by you isn't taken. So don't ask them for it here; if they say it here, send them to that button.)"
