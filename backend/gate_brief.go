package main

// What of the project's instructions and of the task goes to the judge: not all of it with each command, but what has to do with
// the step, and what forbids something. Whole they were some 3000 tokens of 4000, and cut off at 8000 characters, which
// left out the end of a long CLAUDE.md, where building and installing often are.

import (
	"cmp"
	"fmt"
	"math"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	briefWordRe = regexp.MustCompile(`[\p{L}][\p{L}\d]{2,}`)
	forbidsRe   = regexp.MustCompile(`(?i)\b(?:never|don't|do not|must not|mustn't|forbidden|only after|only with|without asking|ask (?:me|first|before)|confirm\w*)\b|нельзя|никогда|запре[щт]|только (?:с|после|по)|не (?:надо|трога|удал|пуш|дела|став|публик|открыв|меня)|без (?:моего|спроса|разрешения)|спрос|спраш|подтвержд`)
	bulletRe    = regexp.MustCompile(`^\s*(?:[-*+•#>|]|\d+[.)]|` + "```" + `)`)
	sentenceRe  = regexp.MustCompile(`[.!?;:]\s+`)
)

// What a step is about, in the words people write of it.
var briefTopics = []struct {
	step  *regexp.Regexp
	words []string
}{
	{regexp.MustCompile(`\bpush\b|\bgh\b|\bglab\b`), []string{"push", "force", "remote", "origin", "github", "gitlab", "merge", "пуш", "запуш"}},
	{regexp.MustCompile(`\binstall|\bditto\b|devicectl|/Applications/|\badb\b|\.local/bin`), []string{"install", "reinstall", "iphone", "ipad", "phone", "android", "устан", "телефон", "айфон"}},
	{regexp.MustCompile(`deploy|publish|release|upload|\bssh\b|\bscp\b|\brsync\b|\bcurl\b|\bdocker\b|\bkubectl\b|terraform|doctl|\baws\b|gcloud|vercel|netlify|\bfly\b`), []string{"deploy", "publish", "release", "production", "server", "upload", "депло", "выкат", "вылож", "опублик", "выпуск", "релиз", "сервер", "прод"}},
	{regexp.MustCompile(`\brm\b|\bmv\b|delete|remove|\bdrop\b|\bclean\b|truncate|-delete\b`), []string{"delete", "remove", "clean", "wipe", "удал", "убра", "убер", "очист", "стер"}},
	{regexp.MustCompile(`kill|restart|\b(?:launch|system)ctl\b|\bstop\b`), []string{"kill", "restart", "stop", "launchd", "перезапус", "останов", "убив"}},
	{regexp.MustCompile(`\breset\b|rebase|\bmerge\b|\bbranch\b|checkout|\bcommit\b`), []string{"commit", "branch", "merge", "rebase", "коммит", "ветк", "слей", "слия"}},
	{regexp.MustCompile(`secret|token|passw|\bkey\b|\.env|\.ssh|credential`), []string{"secret", "token", "key", "password", "секрет", "ключ", "парол", "токен"}},
	{regexp.MustCompile(`mail|slack|telegram|message|\bsend\b`), []string{"send", "message", "mail", "отправ", "сообщ", "письм", "напиш"}},
	{regexp.MustCompile(`\bpay|purchase|\bbuy\b|stripe|billing|create`), []string{"paid", "pay", "buy", "cost", "плат", "куп", "оплат"}},
	{regexp.MustCompile(`\bbrew\b|\bapt\b|\bsudo\b|npm (?:i|install) -g|\bpip\b`), []string{"brew", "sudo", "global", "глобал", "систем"}},
}

// stepWords are the step's own, and those of what it's about.
func stepWords(step string) []string {
	var words []string
	for _, w := range briefWordRe.FindAllString(strings.ToLower(step), -1) {
		if !slices.Contains(words, w) && len(words) < 200 {
			words = append(words, w)
		}
	}
	low := strings.ToLower(step)
	for _, t := range briefTopics {
		if t.step.MatchString(low) || t.step.MatchString(step) {
			words = append(words, t.words...)
		}
	}
	return words
}

var stepPairRe = regexp.MustCompile(`^[\p{L}][\p{L}\d_-]*$`)

func stepPairs(step string) (pairs []string) {
	words := strings.Fields(strings.ToLower(step))
	for i := 1; i < len(words) && len(pairs) < 50; i++ {
		if stepPairRe.MatchString(words[i-1]) && stepPairRe.MatchString(words[i]) {
			pairs = append(pairs, words[i-1]+" "+words[i])
		}
	}
	return pairs
}

// hasWord: a word of s begins with w.
func hasWord(s, w string) bool {
	for at := 0; ; {
		i := strings.Index(s[at:], w)
		if i < 0 {
			return false
		}
		before, _ := utf8.DecodeLastRuneInString(s[:at+i])
		if !unicode.IsLetter(before) {
			return true
		}
		at += i + len(w)
	}
}

// briefPieces are sentences or so: wrapped lines joined, long ones cut.
func briefPieces(text string) []string {
	var lines []string
	code, open := false, false // open: the line before can go on
	for _, l := range strings.Split(text, "\n") {
		fence := strings.HasPrefix(strings.TrimSpace(l), "```")
		if strings.TrimSpace(l) == "" {
			open = false
			continue
		}
		if open && !code && !fence && !bulletRe.MatchString(l) {
			lines[len(lines)-1] += " " + strings.TrimSpace(l)
		} else {
			lines = append(lines, l)
		}
		open = !fence && !strings.HasPrefix(l, "#")
		if fence {
			code = !code
		}
	}
	var out []string
	for _, l := range lines {
		for utf8.RuneCountInString(l) > 300 {
			at := 0
			for _, m := range sentenceRe.FindAllStringIndex(l, -1) {
				if m[1] > 100 {
					at = m[1]
					break
				}
			}
			if at == 0 || at >= len(l) {
				break
			}
			out, l = append(out, l[:at]), l[at:]
		}
		out = append(out, l)
	}
	return out
}

// excerpt is what of the text has to do with the step, within so many characters; a short text is whole.
func excerpt(text, step string, limit int) string {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	pieces := briefPieces(text)
	low := make([]string, len(pieces))
	for i, p := range pieces {
		low[i] = strings.ToLower(p)
	}
	score := make([]float64, len(pieces))
	for _, w := range stepWords(step) {
		var in []int
		for i := range low {
			if hasWord(low[i], w) {
				in = append(in, i)
			}
		}
		if len(in) == 0 {
			continue
		}
		rare := math.Log(1 + float64(len(pieces))/float64(len(in))) // what's in every line says nothing
		for _, i := range in {
			score[i] += rare
		}
	}
	for _, two := range stepPairs(step) { // "make install", "git push": the very command
		for i := range low {
			if strings.Contains(low[i], two) {
				score[i] += 6
			}
		}
	}
	order := make([]int, len(pieces))
	for i := range pieces {
		order[i] = i
		if forbidsRe.MatchString(pieces[i]) { // after what's about the step
			score[i] = score[i]*1.5 + 0.5
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(score[b], score[a]) })
	taken := make([]bool, len(pieces))
	left := limit
	for _, i := range order {
		n := min(utf8.RuneCountInString(pieces[i]), 400)
		if score[i] <= 0 || left < 60 {
			break
		}
		if score[i] < score[order[0]]/4 && !forbidsRe.MatchString(pieces[i]) { // hardly about it
			continue
		}
		if n <= left {
			taken[i], left = true, left-n
		}
	}
	var b strings.Builder
	gap := false
	for i, p := range pieces {
		if !taken[i] {
			gap = true
			continue
		}
		if gap {
			b.WriteString("[…]\n")
		}
		gap = false
		b.WriteString(clip(strings.TrimRight(p, " "), 400) + "\n")
	}
	if gap {
		b.WriteString("[…]\n")
	}
	return strings.TrimSpace(b.String())
}

const laterWord = "The user added later: "

// requestExcerpt is what the user asked for: how it begins, what of it is about the step, and all they said since.
func requestExcerpt(text, step string, limit int) string {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	main, later, more := strings.Cut(text, laterWord)
	head := []rune(main)
	begin := string(head[:min(len(head), limit/3)])
	if at := strings.LastIndexAny(begin, "\n "); at > 0 && len(begin) < len(main) {
		begin = begin[:at]
	}
	out := begin
	if rest := strings.TrimSpace(main[len(begin):]); rest != "" {
		out += "\n" + excerpt(rest, step, limit*2/3)
	}
	if more { // the last of it counts most
		r := []rune(later)
		if n := len(r) - 2500; n > 0 {
			r = append([]rune("[…] "), r[n:]...)
		}
		out += "\n\n" + laterWord + string(r)
	}
	return out
}

// A text that a command only puts into a document, or a commit's message: not a script, that's judged whole. Nothing before it may be a
// quote, a comment or a substitution, in which the text would be something else than it looks.
var docTextRe = regexp.MustCompile(`^[\w./ &;~-]*(?:\bcat\s*>>?\s*([\w./~-]+\.(?:md|txt|css|html|svg))\s*<<\s*'(\w+)'|\bgit commit(?: -a)? -F -\s*<<\s*'(\w+)')[ \t]*$`)

// shortCommand is the command for the judge. What's left out of it is named: nothing may hide in a gap.
func shortCommand(cmd string) string {
	lines := strings.Split(cmd, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		out = append(out, lines[i])
		m := docTextRe.FindStringSubmatch(lines[i])
		if m == nil || strings.ContainsAny(strings.Join(lines[:i], "\n"), "'\"`\\#$(<") || m[1] != "" && strings.Count(cmd, path.Base(m[1])) > 1 {
			continue
		}
		n := slices.Index(lines[i+1:], cmp.Or(m[2], m[3]))
		if n > 3 {
			out = append(out, lines[i+1], fmt.Sprintf("[%d more lines of this text]", n-1))
			i += n
		}
	}
	cmd = strings.Join(out, "\n")
	const most = 6000
	if r := []rune(cmd); len(r) > most {
		cmd = string(r[:most*2/3]) + fmt.Sprintf("\n[%d characters of the command left out here: allow it only if nothing in them could matter]\n", len(r)-most) + string(r[len(r)-most/3:])
	}
	return cmd
}
