package main

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// What a question to the user has to say (hgm-bhm8v2; the user, Dec 27: "questions have to give the context too, be clearly worded, what
// action is needed from me"). It's read in the inbox, among other projects' questions, by somebody who has read nothing else. Being told
// so wasn't enough for the agents, so the parts are named, and what lacks one goes back with what is missing.
//
//	happened: what it's about and what has happened
//	need: decide | allow | do | know, and what exactly
//	then: what follows from each answer
//	advice: what the agent would do (may be left out)
//	pictures: ![what it shows](path), one in a line, where there are some (question_pictures.go)
//	question: the question itself, a notification shows it alone
//	- → ready answers

// Brief is the parts of a question, as the inbox shows them.
type Brief struct {
	Happened string    `json:"happened,omitempty"`
	Kind     string    `json:"kind,omitempty"` // decide | allow | do | know
	Need     string    `json:"need,omitempty"`
	Then     string    `json:"then,omitempty"`
	Advice   string    `json:"advice,omitempty"`
	Pictures []Picture `json:"pictures,omitempty"`
	// A key to paste in place of an answer, or one for the user (secret_cards.go)
	Secret *SecretCard `json:"secret,omitempty"`

	question string
	replies  []string
	named    bool // some part was named
}

const (
	needDecide = "decide"
	needAllow  = "allow"
	needDo     = "do"
	needKnow   = "know"
)

var briefParts = map[string]string{
	"happened": "happened", "what happened": "happened", "что произошло": "happened", "произошло": "happened",
	"need": "need", "needed": "need", "нужно": "need", "что нужно": "need", "что нужно от вас": "need", "от вас": "need",
	"then": "then", "что дальше": "then", "дальше": "then", "что будет дальше": "then", "что будет": "then",
	"advice": "advice", "совет": "advice", "мой совет": "advice",
	"pictures": "pictures", "picture": "pictures", "картинки": "pictures", "картинка": "pictures",
	"question": "question", "вопрос": "question",
}

var (
	briefLine = regexp.MustCompile(`^[\s>#*_-]*([\p{L}][\p{L} ]{2,18}?)[*_]*\s*:[*_]*\s*(.*)$`)
	needKind  = regexp.MustCompile(`(?i)^[*_` + "`" + `]*(decide|allow|do|know|решить|разрешить|сделать|знать)(?:[*_` + "`" + ` \t:,;.—–|-]+|\s|$)`)
	needWords = map[string]string{"decide": needDecide, "allow": needAllow, "do": needDo, "know": needKnow, "решить": needDecide, "разрешить": needAllow, "сделать": needDo, "знать": needKnow}
)

// parseBrief reads the parts; without any the whole text is Happened, and its last paragraph the question.
func parseBrief(text string) (b Brief) {
	body, raw := splitRaw(strings.TrimSpace(text))
	b = Brief{replies: plainReplies(raw)}
	var own []Picture // beside the answers
	for _, r := range raw {
		_, in := replyOf(r)
		own = append(own, in...)
	}
	show := func(in []Picture) { b.Pictures = append(b.Pictures, in...) }
	defer func() { b.Pictures = tied(append(b.Pictures, own...), b.replies) }()
	parts, at, fence := map[string][]string{}, "", false
	bullets, deep := false, 0 // how the first part's name stands: an item of a list in a part ("- Дальше: …") names no other part
	for _, l := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if m := briefLine.FindStringSubmatch(l); m != nil && !fence {
			if p := briefParts[strings.ToLower(strings.TrimSpace(m[1]))]; p != "" && len(parts[p]) == 0 && (!b.named || bullets || !bulleted.MatchString(l)) && (!b.named || indentOf(l) <= deep) {
				if !b.named {
					bullets, deep = bulleted.MatchString(l), indentOf(l)
				}
				at, b.named = p, true
				parts[p] = append(parts[p], m[2])
				continue
			}
		}
		parts[at] = append(parts[at], l)
	}
	get := func(p string) string {
		s, in := withoutImages(strings.TrimSpace(strings.Join(parts[p], "\n")))
		show(in)
		return s
	}
	if !b.named {
		var in []Picture
		body, in = withoutImages(body)
		show(in)
		b.question = theQuestion(body)
		b.Happened = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(body), b.question))
		return b
	}
	show(namedPictures(strings.Join(parts["pictures"], "\n")))
	b.Happened = strings.TrimSpace(get("") + "\n\n" + get("happened"))
	b.Then, b.Advice, b.question = get("then"), get("advice"), get("question")
	b.Need = get("need")
	if m := needKind.FindStringSubmatch(b.Need); m != nil {
		b.Kind, b.Need = needWords[strings.ToLower(m[1])], upperFirst(strings.TrimSpace(b.Need[len(m[0]):]))
	}
	if b.question == "" { // it stands after the last part, a paragraph of its own
		for _, p := range []*string{&b.Advice, &b.Then, &b.Need} {
			if i := strings.LastIndex(*p, "\n\n"); i >= 0 && strings.HasSuffix(strings.TrimSpace(*p), "?") {
				b.question, *p = strings.TrimSpace((*p)[i:]), strings.TrimSpace((*p)[:i])
				break
			}
		}
	}
	return b
}

func indentOf(l string) int { return len(l) - len(strings.TrimLeft(l, " \t")) }

// What says nothing to somebody who has read nothing else.
var (
	emptyQuestion = regexp.MustCompile(`(?i)^(shall|should|may|can|do|does|is|are)? ?(i|we|you|it|this|that)? ?(do|start|go on|go ahead|continue|proceed|begin|agree|ok|okay|confirm|run|want|sure)? ?(it|this|that|with it|with this|now)?\?$` +
		`|^(which|what) (one|option|variant|way)\b.{0,30}\?$` +
		`|^(ну что,? |так )?(делаем|делать|сделать|начинать|начинаем|начать|продолжать|продолжаем|продолжить|приступать|приступаем|запускать|запускаем|берём|берем|ставим|ставить|согласны|подтверждаете|разрешаете|можно|хорошо|ок|да)( это| его| её| так| дальше| сейчас)?\?$` +
		`|^(какой|который) (вариант|способ|путь).{0,30}\?$|^(что|как) (выбираете|выберете|делаем|делать|поступить|поступаем|решаете)( дальше)?\?$`)
	emptyReply = regexp.MustCompile(`(?i)^((option|variant|вариант|the|№)? ?([1-9abcабв]|first|second|third|one|two|первый|второй|третий)( (one|option|вариант))?|this|that|это|это(т|м)|так)\.?$`)
	bareReply  = regexp.MustCompile(`(?i)^(yes|no|ok|okay|да|нет|ок|хорошо)[.!]?$`)
)

// missing is what the brief lacks, each a sentence for the agent; permit: the app puts the question.
func (b Brief) missing(permit bool) (out []string) {
	runes := utf8.RuneCountInString
	say := func(s string) { out = append(out, s) }
	switch n := runes(b.Happened); {
	case n == 0:
		say("`happened:` isn't there: what this is about and what has happened, for somebody who has forgotten it")
	case n < 60:
		say("`happened:` is too short to understand it without the rest: name the thing, what was being done, and what came up")
	case n > 1500:
		say("`happened:` is long: what the user needs for this answer, in a few sentences")
	}
	if !permit {
		switch {
		case b.Kind == "":
			say("`need:` has to begin with what is needed from them, one of these words: decide (they choose), allow (you do it once they say yes), do (something only they can do with their hands), know (nothing but to read it)")
		case runes(b.Need) < 10:
			say("`need: " + b.Kind + "` has to go on with what exactly they have to " + b.Kind)
		}
	}
	if runes(b.Then) < 25 {
		say("`then:` has to say what follows: what happens after each answer, and what happens as long as there's none")
	}
	for _, p := range [][2]string{{"happened", b.Happened}, {"need", b.Need}, {"then", b.Then}, {"advice", b.Advice}} {
		if runOn(p[1]) {
			say("in `" + p[0] + ":` the numbered items stand in a row in one line, which is hard to read on a phone: make them a Markdown list below its first words, each item on a line of its own (1. …)")
		}
	}
	if permit || b.Kind == needKnow {
		return out
	}
	q := oneLine(b.question)
	switch {
	case q == "":
		say("`question:` isn't there: the one question, or the request, in one or two short sentences")
	case b.Kind != needDo && !strings.ContainsAny(q, "?？؟"):
		say("`question:` has to be a question")
	case runes(q) > 400:
		say("`question:` is too long, a notification shows it alone: one or two short sentences")
	case emptyQuestion.MatchString(q):
		say("`question:` says nothing alone (“" + q + "”), and a notification shows only that: name the thing, and what you propose to do with it")
	}
	bare := len(b.replies) > 0
	for _, r := range b.replies {
		if emptyReply.MatchString(r) {
			say("the ready answer “" + r + "” only points to the text above: say what it does")
		}
		bare = bare && bareReply.MatchString(r)
	}
	if bare {
		say("the ready answers have to say what they do, not only yes and no: “Yes, buy the domain”, “No, leave it for now”")
	}
	return out
}

// check is the error that sends it back, nil if it's whole.
func (b Brief) check(permit bool, more ...string) error {
	list := append(b.missing(permit), more...)
	if len(list) == 0 {
		return nil
	}
	want := briefWords
	if permit {
		want = permitWords
	}
	return errors.New("not taken yet: the user reads this in their inbox, among other projects' questions, and has read nothing else.\n- " + strings.Join(list, "\n- ") + "\nSend it whole once more, in the user's language, the names of the parts in English as here:\n\n" + want)
}

var blockFirst = regexp.MustCompile("^(?:\\d{1,3}[.)] |[-*+] |>|```|\\|)")

// markdown is it as a text: for apps from before the inbox, the notes and the agents.
func (b Brief) markdown(ru bool) string {
	var out []string
	add := func(en, r, s string) {
		if s = strings.TrimSpace(s); s != "" {
			if ru {
				en = r
			}
			gap := " "
			if blockFirst.MatchString(s) { // beside the name it would be no list
				gap = "\n\n"
			}
			out = append(out, "**"+en+"**"+gap+s)
		}
	}
	add("What happened.", "Что произошло.", b.Happened)
	add("What is needed from you.", "Что нужно от вас.", b.Need)
	add("What follows.", "Что будет дальше.", b.Then)
	add("My advice.", "Мой совет.", b.Advice)
	return strings.Join(out, "\n\n")
}

// report is a blocked task's: the parts, then the question and its ready answers as they always stood.
func (b Brief) report() string {
	s := b.markdown(inRussian(b.Happened + b.question))
	for _, p := range b.Pictures {
		if p.Reply == "" && p.src != "" {
			s += "\n\n![" + p.Alt + "](<" + p.src + ">)"
		}
	}
	if b.question != "" {
		s += "\n\n" + b.question
	}
	if len(b.replies) > 0 {
		s += "\n\n- → " + strings.Join(b.replies, "\n- → ")
	}
	return s
}

func (b *Brief) text() string { return b.Happened + b.Need + b.Then }

// maxReturns: an agent that can't get it right mustn't go round for ever.
const maxReturns = 3

var checkBriefs = true

// takeBrief is what of the agent's words is kept, or why they go back. returned counts how often they did. asked: enough of a question
// for the last time.
func takeBrief(b Brief, text string, permit bool, returned *int, asked func(string) bool) (Brief, error) {
	bad := b.badPictures()
	if *returned == 0 && !permit && b.looks() {
		bad = append(bad, looksWithout)
	}
	if !checkBriefs && !b.named && (permit || asked(text)) {
		b.good()
		return b, nil
	}
	err := b.check(permit, bad...)
	b.good()
	if err == nil {
		*returned = 0
		return b, nil
	}
	if *returned++; *returned >= maxReturns && (permit || asked(text)) {
		*returned = 0
		return b, nil
	}
	return b, err
}

// briefWords is the shape every question to the user has, for a task's report and a chat's (lunokod task context).
const briefWords = `happened: <what this is about and what has come up, in two to four plain sentences for somebody who has forgotten it all and will read only this; no names from the code>
need: <one word: decide, allow, do or know> <what exactly is needed from them, and why it's theirs; several steps as a Markdown list on the lines below, each on its own: 1. …>
then: <what happens after each answer, and what happens while there's none; more than two things, a list too>
advice: <what you would choose, and why; leave the line out if you have none>
pictures: <only if it's about something that can be seen: ![what it shows](path) for each, one in a line, files on this computer; one that stands for a ready answer goes beside that answer instead>
question: <the one question or request, in one or two short sentences: a notification shows only this, so it names the thing and what is proposed: not "Which option do you choose?" but "Shall the shop's discount be counted in percent, though two shops still send it in euros?">

- → <a ready answer that says what it does: "Yes, buy it"; with a picture of its own: The moon ![](path/moon.png)>
- → <another; two to four of them, or none if they can't be short>`

const permitWords = `happened: <what the task is about, what this step does and why it's needed, in plain sentences for somebody who has forgotten the task; several steps as a Markdown list, each on a line of its own: 1. …>
then: <what happens once the step is allowed, and what becomes of the task without it>`

func russianOr(ru bool, en, r string) string {
	if ru {
		return r
	}
	return en
}
