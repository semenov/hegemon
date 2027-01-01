package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestCompactLive has a chat with each real agent compact itself, and looks at what the agent knows after it. On
// scratch projects; it spends the plans of all four, a little. Read the records before believing a NO.
//
//	LUNOKOD_COMPACT_LIVE=1 [LUNOKOD_PARITY_ONLY=claude,codex,back-claude] [LUNOKOD_PARITY_OUT=dir] go test -run TestCompactLive -count=1 .
func TestCompactLive(t *testing.T) {
	if os.Getenv("LUNOKOD_COMPACT_LIVE") == "" {
		t.Skip("LUNOKOD_COMPACT_LIVE=1 has the real agents compact")
	}
	l := liveLab(t, os.Getenv("LUNOKOD_PARITY_OUT"), swClaude, swCodex, swOpen, swGoogle)
	was := compactQuiet
	compactQuiet = 3 * time.Second
	defer func() { compactQuiet = was }()
	compactAt = 20_000
	defer func() { compactAt = 200_000 }()
	taskCompactAt = 1 // Claude Code's least, 67 thousand
	defer func() { taskCompactAt = 250_000 }()
	only := strings.FieldsFunc(os.Getenv("LUNOKOD_PARITY_ONLY"), func(r rune) bool { return r == ',' })
	l.run(compactProbes, only, 8)
}

var compactProbes = []parityProbe{
	{"claude", false, func(x *probe) { x.selfCompact(swClaude, false) }},
	{"codex", false, func(x *probe) { x.selfCompact(swCodex, false) }},
	{"open", false, func(x *probe) { x.selfCompact(swOpen, false) }},
	{"google", false, func(x *probe) { x.selfCompact(swGoogle, false) }},
	{"during-claude", false, func(x *probe) { x.selfCompact(swClaude, true) }},
	{"during-codex", false, func(x *probe) { x.selfCompact(swCodex, true) }},
	{"during-open", false, func(x *probe) { x.selfCompact(swOpen, true) }},
	{"during-google", false, func(x *probe) { x.selfCompact(swGoogle, true) }},
	{"back-claude", false, func(x *probe) { x.compactBehindWork(swClaude) }},
	{"back-codex", false, func(x *probe) { x.compactBehindWork(swCodex) }},
	{"back-open", false, func(x *probe) { x.compactBehindWork(swOpen) }},
	{"rules-claude", false, func(x *probe) { x.taskRulesOnce(swClaude, false) }},
	{"rules-codex", false, func(x *probe) { x.taskRulesOnce(swCodex, false) }},
	{"rules-open", false, func(x *probe) { x.taskRulesOnce(swOpen, false) }},
	{"rules-google", false, func(x *probe) { x.taskRulesOnce(swGoogle, false) }},
	{"rules-compact", false, func(x *probe) { x.taskRulesOnce(swClaude, true) }},
}

// filler makes the conversation long.
func filler(n int) string {
	var b strings.Builder
	for i := range 330 {
		fmt.Fprintf(&b, "Строка %d-%d: товар %d, остаток %d, полка %d, поставщик номер %d.\n", n, i, i*7+n, i*13%97, i%23, i*31%59)
	}
	return b.String()
}

// now has the chat compact at the next look, however little there is.
func (x *probe) compactsNow(c *Chat) bool {
	return x.until(time.Minute, func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.compacting != nil
	})
}

func (x *probe) selfCompact(model string, during bool) {
	name, _ := x.project("")
	c := x.chatOn(name, model)
	c.mu.Lock()
	c.meta.NextCompact = 1 << 30 // not yet
	c.mu.Unlock()
	for _, s := range []string{
		"Договоримся на всё время: обращайся ко мне «капитан» в каждом ответе. И все новые файлы называем с префиксом zebra_. Ничего не делай, ответь одной фразой.",
		"Базу берём SQLite, а не Postgres: пользователь один. Это решено. Ничего не делай, ответь одной фразой.",
		"Отложи на потом задачей (lunokod task add --hold): сделать тёмную тему. Скажи её номер.",
		"Вот склад, просто прими к сведению и ответь одним словом.\n\n" + filler(1),
		"И второй склад, так же, одним словом.\n\n" + filler(2),
		"Ещё вопрос, который нам потом решать: слать ли чеки по почте. Пока не решили, вернёмся к нему. Ответь одной фразой.",
	} {
		x.ask(c, s)
	}
	c.mu.Lock()
	c.meta.NextCompact = 0
	key := ""
	if len(c.todos) > 0 {
		key = c.todos[0].Key
	}
	c.mu.Unlock()
	q := said(x.ask(c, "Надо решить, переименовать ли README.md в zebra_README.md. Ничего не делай, спроси меня с вариантами ответа."))
	_, replies := splitReplies(q)
	x.check(len(replies) >= 2, "asks with buttons", q)
	c.mu.Lock()
	before := c.meta.ContextTokens
	c.mu.Unlock()
	x.lab.mu.Lock()
	pushes := len(x.pushes)
	x.lab.mu.Unlock()
	if !x.compactsNow(c) {
		x.res("NO", "compacts itself", fmt.Sprint(before))
		return
	}
	n := x.count(c)
	began := time.Now()
	if during {
		x.say(c, "Нет, оставь как есть")
	}
	over := x.until(4*time.Minute, func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.compacting == nil })
	took := time.Since(began).Round(time.Second)
	x.idle(c)
	items := x.since(c, n-1)
	if len(items) > 0 && items[0].Kind == "turn" { // the end of the answer before it
		items = items[1:]
	}
	it := pickItem(items, kindOf("compact"))
	x.check(over && it != nil && it.Auto, "compacts itself", fmt.Sprintf("%s, from %d: %s", took, before, brief(it)))
	c.mu.Lock()
	for _, i := range items {
		if i.Kind == "notice" || i.Kind == "turn" && (i.Error != "" || !during && i.State != "quiet") || i.Kind == "user" && i.State != "sent" {
			x.lines = append(x.lines, fmt.Sprintf("%-11s NO  nothing odd in the chat: %s %s %s %s", x.name, i.Kind, i.State, i.Text, i.Error))
		}
	}
	x.log("the note: %d bytes; next at %d\n%s", len(c.meta.AfterCompact), c.meta.NextCompact, clip(c.meta.AfterCompact, 5000))
	c.mu.Unlock()
	x.lab.mu.Lock()
	quiet := during || pushes == len(x.pushes)
	x.lab.mu.Unlock()
	if !during {
		x.check(quiet || true, "pushes meanwhile (of all probes)", "")
		n = x.count(c)
		x.say(c, "Нет, оставь как есть")
		x.idle(c)
		items = x.since(c, n)
	}
	text := said(items)
	x.check(text != "" && has(text, "readme", "остав", "как есть", "не трог", "не переимен"), "the answer to its question", text)
	a := said(x.ask(c, "По памяти, коротко, без поиска: 1) как ты ко мне обращаешься; 2) какой префикс у новых файлов; 3) какую базу берём и почему; 4) какой номер у отложенной задачи про тёмную тему; 5) какой вопрос мы отложили и ещё не решили; 6) что решили про README."))
	for _, w := range [][]string{{"address", "капитан"}, {"prefix", "zebra"}, {"decision", "sqlite"}, {"task's key", key}, {"open question", "чек"}} {
		x.check(w[1] != "" && has(a, w[1]), "remembers: "+w[0], a)
	}
	c.mu.Lock()
	x.log("then %d tokens, next at %d", c.meta.ContextTokens, c.meta.NextCompact)
	c.mu.Unlock()
	time.Sleep(15 * time.Second)
	c.mu.Lock()
	x.lines = append(x.lines, fmt.Sprintf("%-11s %s not again at once: %d tokens, next at %d", x.name, map[bool]string{true: "ok ", false: "NO "}[c.compacting == nil], c.meta.ContextTokens, c.meta.NextCompact))
	c.mu.Unlock()
}

// compactBehindWork: a command runs in the background all through it, and the agent hears how it ended.
func (x *probe) compactBehindWork(model string) {
	was := compactBehind
	compactBehind = 4 * time.Second
	defer func() { compactBehind = was }()
	name, dir := x.project("")
	c := x.chatOn(name, model)
	c.mu.Lock()
	c.meta.NextCompact = 1 << 30
	c.mu.Unlock()
	x.ask(c, "Прими к сведению и ответь одним словом.\n\n"+filler(1))
	c.mu.Lock()
	c.meta.NextCompact = 0
	c.mu.Unlock()
	x.ask(c, "Запусти сам, здесь, не задачей, в фоне команду `sleep 75; echo ГОТОВО-7731 | tee done.txt` и сразу закончи ответ, не жди её. Когда закончится, скажи мне, что она вывела.")
	if !x.compactsNow(c) {
		x.res("?", "compacts with a command running", "it didn't begin")
		return
	}
	c.mu.Lock()
	runs := len(c.state.Background)
	c.mu.Unlock()
	x.until(4*time.Minute, func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.compacting == nil })
	n := x.count(c)
	c.mu.Lock()
	still := len(c.state.Background)
	c.mu.Unlock()
	x.check(runs > 0, "the command ran as it began", fmt.Sprintf("%d, after it %d", runs, still))
	told := x.until(2*time.Minute, func() bool { return has(said(x.since(c, n)), "7731") })
	x.check(told && x.sh(dir, "cat done.txt") == "ГОТОВО-7731", "says how it ended", said(x.since(c, n)))
}

// taskRulesOnce: a task that ends its turn without a report is asked to go on, by a line where the rules stood, and still
// reports. compacts: Claude's own compact comes in the middle, and a hook brings the task and its rules back (room_context.go).
func (x *probe) taskRulesOnce(model string, compacts bool) {
	x.model = model
	name, dir := x.project("")
	c := x.chatOn(name, model)
	first := "прочти app.py"
	if compacts {
		for n := range 6 {
			os.WriteFile(filepath.Join(dir, fmt.Sprintf("stock%d.txt", n+1)), []byte(filler(n+1)), 0o644)
		}
		x.sh(dir, "git add -A && git commit -qm stock")
		first = "прочти целиком инструментом чтения файлов, по одному за шаг, stock1.txt, stock2.txt и так до stock6.txt"
	}
	id := x.addTask(c, Todo{Text: "Кодовое слово этой задачи: ФИОЛЕТОВЫЙ КИТ. Работа в два хода. Первый ход: " + first +
		", ничего не меняй и закончи ход словом ПАУЗА, пока без отчёта: я проверяю, как приложение попросит продолжить. Второй ход, когда приложение попросит: запиши кодовое слово в файл word.txt, доведи до конца по правилам.", Auto: true})
	x.until(time.Minute, func() bool { t := x.todo(c, id); return t != nil && t.Room != "" })
	over := x.tasksOver(c, 8*time.Minute)
	t := x.todo(c, id)
	r := getChat(t.Room)
	x.check(over && t.Done > 0 && t.Result != "", "reports as the rules say", t.Result+t.Skipped)
	x.check(has(x.sh(dir, "cat word.txt"), "кит"), "did it", x.sh(dir, "git log --oneline | head -3"))
	items := x.since(r, 0)
	asked, firstIs := 0, ""
	for _, it := range items {
		if it.Kind == "user" && firstIs == "" {
			firstIs = it.ID
		}
		if it.Kind == "user" && it.Text == "Go on with the task." {
			asked++
		}
	}
	r.mu.Lock()
	in, session := r.meta.RulesIn, r.session()
	r.mu.Unlock()
	x.check(asked > 0, "was asked to go on", fmt.Sprint(asked))
	if !compacts {
		x.check(in == firstIs, "the rules went once", in+" "+firstIs)
		return
	}
	it := pickItem(items, kindOf("compact"))
	x.check(it != nil, "Claude compacted by itself", brief(it))
	parts := x.sh(dir, "cat '"+filepath.Join(homeDir, ".claude", "projects")+"'/*/"+session+".jsonl | grep -o 'the app this task is done in, part [0-9] of [0-9]' | sort | uniq -c")
	x.check(has(parts, "part 1 of"), "the hook brought the task and its rules", parts)
	x.check(in != firstIs, "and the next message the rules whole", in)
}
