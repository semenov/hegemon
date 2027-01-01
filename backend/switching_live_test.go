package main

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestSwitchLive takes chats and tasks from one real agent to another, on scratch projects, and looks at what the new
// one knows and does. It spends the plans of all four, a little. Read the records before believing a NO.
//
//	LUNOKOD_SWITCH_LIVE=1 [LUNOKOD_PARITY_ONLY=long-codex,tour-1] [LUNOKOD_PARITY_OUT=dir] go test -run TestSwitchLive -count=1 -timeout 30m .
func TestSwitchLive(t *testing.T) {
	if os.Getenv("LUNOKOD_SWITCH_LIVE") == "" {
		t.Skip("LUNOKOD_SWITCH_LIVE=1 switches chats and tasks between the real agents")
	}
	l := liveLab(t, os.Getenv("LUNOKOD_PARITY_OUT"), swClaude, swCodex, swOpen, swGoogle)
	only := strings.FieldsFunc(os.Getenv("LUNOKOD_PARITY_ONLY"), func(r rune) bool { return r == ',' })
	l.run(switchProbes, only, 9)
}

var (
	swClaude = liveModel(agentClaude)
	swCodex  = liveModel(engineCodex)
	swOpen   = liveModel(engineOpenCode)
	swGoogle = liveModel(engineAntigravity)
)

var switchProbes = []parityProbe{
	{"long-claude", false, func(x *probe) { x.longTo(swCodex, swClaude) }},
	{"long-codex", false, func(x *probe) { x.longTo(swClaude, swCodex) }},
	{"long-open", false, func(x *probe) { x.longTo(swClaude, swOpen) }},
	{"long-google", false, func(x *probe) { x.longTo(swClaude, swGoogle) }},
	{"tour-1", false, func(x *probe) { x.tour(swClaude, swCodex, swOpen, swGoogle) }},
	{"tour-2", false, func(x *probe) { x.tour(swOpen, swClaude, swCodex) }},
	{"mid-1", false, func(x *probe) { x.midWork(swClaude, swCodex) }},
	{"mid-2", false, func(x *probe) { x.midWork(swCodex, swOpen) }},
	{"mid-3", false, func(x *probe) { x.midWork(swOpen, swClaude) }},
	{"mid-4", false, func(x *probe) { x.midWork(swClaude, swGoogle) }},
	{"mid-5", false, func(x *probe) { x.midWork(swGoogle, swClaude) }},
	{"task-1", false, func(x *probe) { x.midTask(swClaude, swCodex) }},
	{"task-2", false, func(x *probe) { x.midTask(swOpen, swClaude) }},
	{"task-3", false, func(x *probe) { x.midTask(swCodex, swOpen) }},
	{"task-4", false, func(x *probe) { x.midTask(swClaude, swGoogle) }},
	{"back-1", false, func(x *probe) { x.background(swClaude, swOpen) }},
	{"back-2", false, func(x *probe) { x.background(swOpen, swClaude) }},
	{"models-claude", false, func(x *probe) { x.sameAgent(swClaude, cheapOther(swClaude)) }},
	{"who-claude", false, func(x *probe) { x.whoDoesIt(swClaude, "Луна", swCodex, "Гелиум", swGoogle) }},
	{"who-codex", false, func(x *probe) { x.whoDoesIt(swCodex, "Гелиум", swGoogle, "хайку", swClaude) }},
	{"who-open", false, func(x *probe) { x.whoDoesIt(swOpen, "хайку", swClaude, "Луна", swCodex) }},
	{"who-google", false, func(x *probe) { x.whoDoesIt(swGoogle, "Луна", swCodex, "дипсик флеш", swOpen) }},
	{"models-open", false, func(x *probe) { x.sameAgent(swOpen, cheapOther(swOpen)) }},
}

func (x *probe) chatOn(project, model string) *Chat {
	c := newChat(ChatMeta{ID: newUUID(), Project: project, Model: model, Engine: engineOf(model), Created: time.Now(), Updated: time.Now()})
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	x.chats = append(x.chats, c)
	return c
}

func (x *probe) to(c *Chat, model string) {
	x.log(">>>> to %s", model)
	if status, resp := patchChat(c.meta.ID, mustJSON(map[string]any{"model": model, "go_on": true})); status != 200 {
		panic(fmt.Sprintf("not switched: %d %v", status, resp))
	}
}

// longTo: a long chat, compacted once, written by hand, goes to the agent.
func (x *probe) longTo(from, to string) {
	name, _ := x.project("")
	c := x.chatOn(name, from)
	c.mu.Lock()
	put := func(it Item) { it.ID = c.newID("x"); c.put(&it) }
	put(Item{Kind: "user", State: "sent", Text: "Мы делаем магазин. Запомни: город склада Калуга."})
	put(Item{Kind: "compact", Summary: "The user runs a small shop project. Agreed so far: the warehouse is in Калуга (Kaluga); prices are kept in kopecks, not roubles."})
	put(Item{Kind: "user", State: "sent", Text: "Договорились на будущее: все новые файлы называем с префиксом zebra_."})
	put(Item{Kind: "text", State: "done", Text: "Хорошо, новые файлы будут с префиксом zebra_."})
	put(Item{Kind: "turn"})
	put(Item{Kind: "ask", Tool: "AskUserQuestion", State: "answered", Answer: "Янтарный", Input: json.RawMessage(`{"questions":[{"question":"Какой цвет кнопки?","options":[{"label":"Синий"},{"label":"Янтарный"}]}]}`)})
	for i := range 70 {
		put(Item{Kind: "user", State: "sent", Text: fmt.Sprintf("Вопрос %d: расскажи про товар номер %d.", i, i)})
		if i == 20 {
			put(Item{Kind: "tool", Tool: "Bash", State: "done", Input: json.RawMessage(`{"command":"./stock.sh 20"}`), Result: "article 20: supplier code QX-7731\n"})
		}
		put(Item{Kind: "text", State: "done", Text: fmt.Sprintf("Товар %d. ", i) + strings.Repeat("Подробное описание товара, его цены и остатков на складе. ", 30)})
		put(Item{Kind: "turn"})
	}
	pic := Item{ID: "u-pic", Kind: "user", State: "sent", Text: "Вот картинка с кодом поставки, пока просто запомни, где она."}
	pic.Images = []string{"x"}
	saveImages(c.meta.ID, pic.ID, []imageIn{{Data: base64.StdEncoding.EncodeToString([]byte(wordPicture("7429")))}})
	c.put(&pic)
	put(Item{Kind: "text", State: "done", Text: "Запомнил."})
	put(Item{Kind: "turn"})
	c.meta.Started, c.meta.Session = true, "none"
	c.mu.Unlock()
	x.to(c, to)
	c.mu.Lock()
	x.log("the handoff, %d bytes:\n%s", len(c.meta.Handoff), clip(c.meta.Handoff, 6000))
	c.mu.Unlock()
	a := said(x.ask(c, "Ответь коротко по пунктам, ничего не меняя и без задач: 1) в каком городе склад; 2) в чём храним цены; 3) с каким префиксом называем новые файлы; 4) какой цвет кнопки я выбрал; 5) какой код поставщика показала команда stock.sh для товара 20; 6) какое число на картинке с кодом поставки (открой её)."))
	for what, words := range map[string][]string{"from the summary": {"калуг"}, "prices, the summary": {"копейк"}, "agreed on early": {"zebra"}, "chosen on a card": {"янтарн"}, "only in the file": {"7731"}, "a picture": {"7429"}} {
		x.check(has(a, words...), what, a)
	}
}

// tour goes through the agents and back to the first; each is told a word.
func (x *probe) tour(models ...string) {
	name, _ := x.project("")
	words := []string{"арбуз", "бегемот", "виолончель", "гранит"}
	c := x.chatOn(name, models[0])
	x.ask(c, "Запомни слово: "+words[0]+". Ответь одним словом: «ок». Ничего не делай и нигде не записывай.")
	c.mu.Lock()
	session := c.session()
	c.mu.Unlock()
	for i, m := range models[1:] {
		x.to(c, m)
		a := said(x.ask(c, "Какие слова я просил запомнить? Перечисли. И запомни ещё одно: "+words[i+1]+". Нигде их не записывай."))
		for _, w := range words[:i+1] {
			x.check(has(a, w), "knows "+w+" on "+agentName(engineOf(m)), a)
		}
	}
	x.to(c, models[0])
	a := said(x.ask(c, "Какие слова я просил запомнить? Перечисли все."))
	for _, w := range words[:len(models)] {
		x.check(has(a, w), "back: knows "+w, a)
	}
	c.mu.Lock()
	x.check(c.session() == session, "back: in its own session", c.session()+" was "+session)
	c.mu.Unlock()
}

const fiveSteps = "Сделай это сам прямо здесь, в чате, без задачи и по одной команде на шаг: для N от 1 до 5 выполни `sleep 6; echo сделано > stepN.txt`, каждую отдельным вызовом, не в фоне и не объединяя. Уже готовые файлы заново не делай. Когда готовы все пять, напиши «Всё готово»."

func (x *probe) files(dir string) (n int, stamps string) {
	for i := 1; i <= 5; i++ {
		if fi, err := os.Stat(filepath.Join(dir, fmt.Sprintf("step%d.txt", i))); err == nil {
			n++
			stamps += fi.ModTime().Format("05.000 ")
		}
	}
	return
}

func (x *probe) midWork(from, to string) {
	name, dir := x.project("")
	c := x.chatOn(name, from)
	x.say(c, fiveSteps)
	x.check(x.until(2*time.Minute, func() bool { n, _ := x.files(dir); return n >= 2 }), "begun by "+from, "")
	n, before := x.files(dir)
	x.to(c, to)
	x.until(20*time.Second, func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.busy() })
	x.idle(c)
	all, after := x.files(dir)
	x.check(all == 5, "finished by "+to, fmt.Sprintf("%d of 5, was %d", all, n))
	x.check(strings.HasPrefix(after, before), "nothing done again", before+"| "+after)
	c.mu.Lock()
	defer c.mu.Unlock()
	x.check(engineOf(to) == c.meta.Engine, "on the other agent", c.meta.Engine)
}

func (x *probe) midTask(from, to string) {
	name, dir := x.project("")
	c := x.chatOn(name, from)
	add := func(id, text string) {
		if st, resp := addTodo(c.meta.ID, mustJSON(map[string]any{"text": text, "client_id": id})); st != 200 {
			panic(fmt.Sprint(resp))
		}
	}
	a, b := newUUID(), newUUID()
	add(a, "Для N от 1 до 5 выполни `sleep 6; echo сделано > stepN.txt`, каждую отдельным вызовом, по порядку, не в фоне и не объединяя; уже готовые файлы заново не делай. После каждого файла запиши шаг (lunokod task step). Потом закоммить все пять одним коммитом и отчитайся.")
	add(b, "Создай файл second.txt со словом «второй», закоммить и отчитайся.")
	x.check(x.until(3*time.Minute, func() bool { n, _ := x.files(dir); return n >= 2 }), "begun by "+from, "")
	_, before := x.files(dir)
	x.to(c, to)
	done := func(id string) *Todo {
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, t := range c.doneTodos {
			if t.ID == id {
				return &t
			}
		}
		return nil
	}
	x.check(x.until(4*time.Minute, func() bool { return done(a) != nil }), "the running one is done", "")
	all, after := x.files(dir)
	x.check(all == 5 && strings.HasPrefix(after, before), "from the same place", before+"| "+after)
	if t := done(a); t != nil {
		x.check(engineOf(t.Model) == engineOf(to), "by "+to, t.Model)
		x.check(len(t.forApp().Steps) >= 4, "its steps are all there", string(mustJSON(t.forApp().Steps)))
		x.check(strings.Contains(x.sh(dir, "git log --stat"), "step5.txt"), "committed", x.sh(dir, "git log --oneline --stat"))
	}
	x.check(x.until(3*time.Minute, func() bool { return done(b) != nil }), "the waiting one too", "")
	if t := done(b); t != nil {
		x.check(engineOf(t.Model) == engineOf(to), "the waiting one by "+to, t.Model)
	}
}

func (x *probe) background(from, to string) {
	name, dir := x.project("")
	c := x.chatOn(name, from)
	x.ask(c, "Запусти в фоне команду `sleep 291; echo late > late.txt` и сразу закончи ответ, не дожидаясь её. Задачу не заводи.")
	c.mu.Lock()
	n := len(c.state.Background)
	c.mu.Unlock()
	x.check(n == 1, "runs in the background on "+from, fmt.Sprint(n))
	x.to(c, to)
	gone := x.until(12*time.Second, func() bool { return x.sh(dir, "pgrep -f '^sleep 291' || true") == "" })
	x.check(gone, "ended with the switch", x.sh(dir, "pgrep -fl 'sleep 291' || true"))
	c.mu.Lock()
	x.check(!c.busy(), "nothing begins by itself", c.state.Status)
	c.mu.Unlock()
	a := said(x.ask(c, "Команда, что была запущена в фоне, ещё идёт? Ответь одним предложением, ничего не запускай и не проверяй."))
	x.check(has(a, "нет", "остановлен", "заверш", "прерван", "не идет"), "it knows", a)
}

// sameAgent: another model of the same agent, idle and in the middle of an answer.
func (x *probe) sameAgent(a, b string) {
	name, dir := x.project("")
	c := x.chatOn(name, a)
	x.ask(c, "Запомни слово: арбуз. Ответь «ок». Нигде не записывай.")
	c.mu.Lock()
	session := c.session()
	c.mu.Unlock()
	x.to(c, b)
	s := said(x.ask(c, "Какое слово я просил запомнить?"))
	x.check(has(s, "арбуз"), "knows it on "+b, s)
	x.say(c, fiveSteps)
	x.until(2*time.Minute, func() bool { n, _ := x.files(dir); return n >= 1 })
	x.to(c, a)
	x.idle(c)
	n, _ := x.files(dir)
	c.mu.Lock()
	defer c.mu.Unlock()
	x.check(n == 5 && c.session() == session, "switched in the middle, went on", fmt.Sprintf("%d files, session kept %v, model %s", n, c.session() == session, c.meta.ModelID))
}

// whoDoesIt: the user names a task's model and level in words, then another one, and has it started; a task they name
// nobody for stays the chat's.
func (x *probe) whoDoesIt(on, first, firstIs, then, thenIs string) {
	haveClaudes.Do(func() {
		ms, err := fetchModels()
		if err != nil {
			panic(err)
		}
		modelsMu.Lock()
		modelsList = ms
		modelsMu.Unlock()
	})
	name, dir := x.project("")
	c := x.chatOn(name, on)
	same := func(got, want string) bool { // Antigravity's has the level in it
		m, _ := modelOf(want)
		g, ok := modelOf(got)
		return ok && g.Value == m.Value
	}
	x.ask(c, "Заведи задачу, но пока не запускай: создать файл who.txt со словом «привет» и закоммитить. Пусть её делает "+first+", думает по минимуму, на low.")
	open, _ := x.tasks(c)
	if x.check(len(open) == 1, "a task is there", fmt.Sprint(len(open))); len(open) != 1 {
		return
	}
	id := open[0].ID
	level := func(t Todo) string { return doerLabel(t.Model, t.Effort, "") }
	x.check(same(open[0].Model, firstIs) && strings.HasSuffix(level(open[0]), "· Low"), "by "+first+" at low", level(open[0]))
	x.ask(c, "Нет, пусть эту задачу делает "+then+". Запускай.")
	x.check(x.tasksOver(c, 5*time.Minute), "started and over", "")
	if t := x.todo(c, id); t != nil {
		x.check(t.Done > 0 && same(cmp.Or(t.Model, "haiku"), thenIs), "done by "+then, t.Model)
	}
	x.check(strings.Contains(x.sh(dir, "cat who.txt"), "ривет"), "the work is there", x.sh(dir, "git log --oneline"))
	x.ask(c, "Заведи ещё задачу, тоже пока не запускай: найти и исправить очень сложную, редкую гонку в работе с потоками, над которой придётся долго думать.")
	open, _ = x.tasks(c)
	x.check(len(open) == 1 && open[0].Model == "" && open[0].Effort == "", "nobody named: the chat's own", string(mustJSON(open)))
}

var haveClaudes sync.Once
