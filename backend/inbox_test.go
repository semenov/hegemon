package main

import (
	"fmt"
	"strings"
	"testing"
)

const goodBrief = `happened: В магазине два склада считают остатки по-разному, и сегодня из-за этого продали товар, которого нет.
need: decide, какой склад считать главным, пока они не сойдутся
then: С главным складом сверю остатки за вечер. Пока ответа нет, продажи идут как сейчас.
advice: Главным взять склад в Туле, его пересчитали в пятницу.
question: Считать ли остатки магазина по складу в Туле?

- → Да, по Туле
- → Нет, по Москве`

func TestBrief(t *testing.T) {
	b := parseBrief(goodBrief)
	if err := b.check(false); err != nil {
		t.Fatal(err)
	}
	if b.Kind != needDecide || !strings.HasPrefix(b.Need, "Какой склад") || b.question != "Считать ли остатки магазина по складу в Туле?" || len(b.replies) != 2 || !strings.HasPrefix(b.Advice, "Главным") {
		t.Fatalf("%+v", b)
	}
	r := b.report()
	if theQuestion(r) != b.question || !asksClearly(r) || !strings.Contains(r, "**Что произошло.** В магазине") {
		t.Fatal(r)
	}
	for name, k := range map[string][2]string{
		"question:":    {"question: Считать ли остатки магазина по складу в Туле?", "question: Делаем?"},
		"notification": {"question: Считать ли остатки магазина по складу в Туле?", "question: Какой вариант выбираете?"},
		"only points":  {"- → Да, по Туле", "- → Первый вариант"},
		"`then:`":      {"then: С главным складом сверю остатки за вечер. Пока ответа нет, продажи идут как сейчас.\n", ""},
		"`need:`":      {"need: decide, какой", "need: какой"},
		"too short":    {"В магазине два склада считают остатки по-разному, и сегодня из-за этого продали товар, которого нет.", "Склады не сошлись."},
	} {
		if err := parseBrief(strings.Replace(goodBrief, k[0], k[1], 1)).check(false); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := parseBrief(strings.Split(goodBrief, "\n\n")[0] + "\n\n- → Да\n- → Нет").check(false); err == nil {
		t.Error("yes and no alone are taken")
	}
	// Bold names, Russian ones, a colon in the text and code in it.
	b = parseBrief("**Что произошло:** Сборка упала, а в журнале написано вот что:\nerror: нет места на диске, осталось 200 МБ.\n**Что нужно:** сделать: освободить место на сервере, у меня туда нет доступа.\n**Что дальше:** Как место будет, соберу заново. Пока его нет, работает старая версия.\n**Вопрос:** Освободите 5 ГБ на сервере сборки и скажите, когда готово.\n\n- → Место есть")
	if err := b.check(false); err != nil || b.Kind != needDo || !strings.Contains(b.Happened, "error: нет места") {
		t.Fatalf("%v %+v", err, b)
	}
	// It mustn't go round for ever.
	n, checked := 0, checkBriefs
	checkBriefs = true
	defer func() { checkBriefs = checked }()
	for i := range maxReturns {
		_, err := takeBrief(parseBrief("Склады не сошлись.\n\nКакой взять?"), "Склады не сошлись.\n\nКакой взять?", false, &n, asksClearly)
		if (err == nil) != (i == maxReturns-1) {
			t.Fatal(i, err)
		}
	}
}

func (r *newsRig) inbox() (out []Entry) {
	for _, e := range inboxNow() {
		if e.Chat == r.c.meta.ID {
			out = append(out, e)
		}
	}
	return out
}

func (r *newsRig) snap() string {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return string(r.c.snapshot())
}

// A chat's question: its context, a talk under it that decides nothing, and then the user's words that do.
func TestQuestionTalk(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.userAsks("paint it", "me")
	if out, err := handleLocal(localRequest{Cmd: "task", To: "context", Chat: r.c.meta.ID, Text: goodBrief}); err != nil {
		t.Fatal(out, err)
	}
	r.says("Two ways.\n\nWhich colour shall the shed have?\n\n- → Blue\n- → Red")
	list := r.inbox()
	if len(list) != 1 || list[0].Kind != "question" || list[0].Brief == nil || !strings.HasPrefix(list[0].Brief.Happened, "В магазине") || list[0].Replies[1] != "Red" {
		t.Fatalf("%+v", list)
	}
	id, item := list[0].ID, list[0].Item
	before := r.snap()
	say := func(text, client string) {
		t.Helper()
		if st, resp := comment(r.c.meta.ID, mustJSON(map[string]string{"question": item, "text": text, "client_id": client})); st != 200 {
			t.Fatal(st, resp)
		}
	}
	say("Which lasts longer?", "c1")
	r.got("Asking back is no decision")
	if e := r.inbox()[0]; e.Comments != 1 || !e.Busy {
		t.Fatalf("%+v", e)
	}
	r.taken()
	r.says("Blue lasts longer.")
	if e := r.inbox()[0]; e.Comments != 2 || e.Busy || e.ID != id {
		t.Fatalf("%+v", e)
	}
	if now := r.snap(); strings.Contains(now, "lasts longer") || len(now) != len(before) && strings.Contains(now, `"c1"`) {
		t.Fatal("the talk stands in the feed", now)
	}
	r.wantOpen("Which colour shall the shed have? Blue/Red")
	// Asked anew there: the same entry.
	say("And green?", "c2")
	r.taken()
	r.says("Green is there too.\n\nWhich colour shall the shed have, now with green?\n\n- → Blue\n- → Green")
	r.wantOpen("Which colour shall the shed have, now with green? Blue/Green")
	if e := r.inbox()[0]; e.ID != id || e.Comments != 4 {
		t.Fatalf("%+v", e)
	}
	// Another agent's words decide nothing; the user's do.
	if _, err := r.c.goQuestion(""); err == nil {
		t.Fatal("decided in a turn that's over")
	}
	say("Green then, go on", "c3")
	r.taken()
	if _, err := handleLocal(localRequest{Cmd: "task", To: "go", Chat: r.c.meta.ID, Key: "q1"}); err != nil {
		t.Fatal(err)
	}
	r.says("It's green now.")
	r.wantOpen("")
	if len(r.inbox()) != 0 {
		t.Fatal(r.inbox())
	}
	now := r.snap()
	if !strings.Contains(now, decidedThere+"Green then") || !strings.Contains(now, "It's green now.") {
		t.Fatal("the work isn't in the feed", now)
	}
	st, resp := inboxEntry(id)
	all := string(mustJSON(resp))
	if st != 200 || !strings.Contains(all, `"how":"answered","answer":"Green then, go on"`) || strings.Count(all, `"kind":"say"`) != 5 || !strings.Contains(all, `"by":{"kind":"user"}`) || !strings.Contains(all, `"by":{"kind":"chat"`) {
		t.Fatal(st, all)
	}
	// Over a restart nothing of it is lost.
	r.c.mu.Lock()
	items := r.c.items
	n := len(r.c.itemComments(item))
	r.c.mu.Unlock()
	if kept := shownItems(items); len(kept) != len(items) || n != 6 {
		t.Fatal(len(kept), len(items), n)
	}
}

// A context without a number, given over news while another question waits: it's for the new one and leaves the open one's alone (hgm-7ze6ry).
func TestContextOfNewQuestion(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	give := func(key, text string) string {
		t.Helper()
		out, err := handleLocal(localRequest{Cmd: "task", To: "context", Chat: r.c.meta.ID, Key: key, Text: text})
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(out)
	}
	about := func(what, question string) string {
		s := strings.Replace(goodBrief, "В магазине", what+": в магазине", 1)
		return strings.Replace(s, "Считать ли остатки магазина по складу в Туле?", question, 1)
	}
	want := func(list ...string) {
		t.Helper()
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		if len(r.c.meta.Questions) != len(list) {
			t.Fatalf("%+v", r.c.meta.Questions)
		}
		for i, q := range r.c.meta.Questions {
			got := ""
			if q.Brief != nil {
				got, _, _ = strings.Cut(q.Brief.Happened, ":")
			}
			if got != list[i] {
				t.Fatalf("%s has the context %q, not %q", q.key(), got, list[i])
			}
		}
	}
	// news given to the agent, which runs the command before it says anything
	news := func(id string) {
		t.Helper()
		r.c.mu.Lock()
		r.c.meta.Telling, r.c.meta.TellingID = []TaskNews{{What: newsDone, ID: "x", Title: "A"}}, "u-"+newsPrefix+id
		r.c.mu.Unlock()
		if st, resp := r.c.send(messageIn{Text: "**A**", ClientID: newsPrefix + id, From: "A task is done", byAgent: true, quiet: true}); st != 200 {
			t.Fatal(st, resp)
		}
		r.taken()
	}
	const keys, web = "Where shall the signing keys lie?", "Shall the web version open to everybody?"
	const askKeys, askWeb = keys + "\n\n- → Here\n- → There", web + "\n\n- → Open it\n- → Keep it closed"

	r.userAsks("the keys", "me")
	give("", about("Keys", keys))
	r.says("Two ways.\n\n" + askKeys)
	want("Keys")

	news("1")
	if out := give("", about("Web", web)); !strings.Contains(out, "q1: «"+keys) {
		t.Fatal(out)
	}
	want("Keys")
	give("q1", about("Keys anew", keys)) // the other one's, by its number: the new one's still waits
	r.says("It's ready.\n\n" + askWeb)
	want("Keys anew", "Web")

	// In an open one's words: it's that one's, and asking it again without a context loses none.
	news("2")
	give("", about("Web anew", "Shall the **web version**  open to everybody?"))
	want("Keys anew", "Web anew")
	r.says("Done.\n\n" + askWeb)
	want("Keys anew", "Web anew")

	// No question came after all: it's nobody's, not even one's that has none.
	r.c.eachQuestion(func(q *OpenQuestion) { q.Brief = nil })
	news("3")
	give("", about("Roof", "Shall the roof be green?"))
	r.says("The roof is done.")
	want("", "")
}

// What a chat passes on is its word, with the user's as a quote; a change of the text shows what it was; and nobody signs as the user.
func TestAuthors(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	at := func() string {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return string(mustJSON(r.c.taskComments(r.c.anyTask("A"))))
	}
	r.c.mu.Lock()
	key := r.c.anyTask("A").Key
	r.c.mu.Unlock()
	waitFor(t, "its session, ready for words", func() bool {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return !r.c.openingOf("A")
	})
	if _, err := r.c.chatCommand(localRequest{Cmd: "task", To: "answer", Key: key, Text: "User: in blue\n\n> in blue"}); err != nil {
		t.Fatal(err)
	}
	if s := at(); !strings.Contains(s, `"by":{"kind":"chat"`) || !strings.Contains(s, `"passed":true`) || strings.Contains(s, `"kind":"say","text":"User: in blue","by":{"kind":"user"`) {
		t.Fatal(s)
	}
	if _, err := r.c.chatCommand(localRequest{Cmd: "task", To: "edit", Key: key, Text: "do A, all of it"}); err != nil {
		t.Fatal(err)
	}
	if s := at(); !strings.Contains(s, `"text":"do A, all of it","was":"do A"`) {
		t.Fatal(s)
	}
	answerTask(r.c.meta.ID, "A", messageIn{Text: "and quickly"})
	if s := at(); !strings.Contains(s, `"by":{"kind":"user"},"kind":"say","text":"and quickly"`) {
		t.Fatal(s)
	}
	readsAll(r.at())
	// One of a task's questions is an entry till it's answered, and then in the history with the answer.
	if _, err := r.c.taskCommand(r.at(), localRequest{Cmd: "task", To: "blocked", Text: goodBrief}); err != nil {
		t.Fatal(err)
	}
	r.line(turnDone)
	r.want("|A!|true")
	list := inboxNow()
	if len(list) != 1 || list[0].Kind != "task" || list[0].Brief.Kind != needDecide || list[0].Question != "Считать ли остатки магазина по складу в Туле?" || list[0].By.Kind != auAgent {
		t.Fatalf("%+v", list)
	}
	answerTask(r.c.meta.ID, "A", messageIn{Text: "Да, по Туле"})
	if left := inboxNow(); len(left) != 0 {
		t.Fatalf("%+v", left)
	}
	if _, resp := inboxEntry(list[0].ID); !strings.Contains(string(mustJSON(resp)), `"how":"answered","answer":"Да, по Туле"`) {
		t.Fatal(string(mustJSON(resp)))
	}
}

// What came after a question is told by the order of the events: the answer may have the question's own millisecond, or
// an earlier one if the clock was set back.
func TestAnsweredAtOnce(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	for _, x := range []struct {
		events []TaskEvent
		how    string
		answer string
	}{
		{[]TaskEvent{{At: 5, Kind: evAsked}, {At: 5, Kind: evAnswered, Text: "Yes"}, {At: 5, Kind: evStarted}}, closedAnswered, "Yes"},
		{[]TaskEvent{{At: 5, Kind: evFailed}, {At: 4, Kind: evAnswered, Text: "Yes"}}, closedAnswered, "Yes"},
		{[]TaskEvent{{At: 5, Kind: evAnswered, Text: "before"}, {At: 5, Kind: evAsked}, {At: 6, Kind: evStarted}}, closedGone, ""},
		{[]TaskEvent{{At: 4, Kind: evAnswered, Text: "before"}, {At: 6, Kind: evAnswered, Text: "Yes"}}, closedAnswered, "Yes"}, // the question itself isn't there
	} {
		r.c.mu.Lock()
		r.c.anyTask("A").Events = x.events
		r.c.mu.Unlock()
		e := Entry{Kind: "task", Chat: r.c.meta.ID, Task: "A", At: 5}
		if e.how(); e.How != x.how || e.Answer != x.answer {
			t.Errorf("%+v: %s %q %s", x.events, e.How, e.Answer, e.Why)
		}
	}
}

// A decision from a talk that was saved without its author is the user's, in the inbox's history too; what can't be told stays unknown.
func TestSignTalks(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	ev := func(kinds ...string) (out []TaskEvent) {
		for i, k := range kinds {
			out = append(out, TaskEvent{At: int64(i + 1), Kind: k, Text: k})
		}
		return out
	}
	for _, x := range []struct {
		events []TaskEvent
		at     int
		want   string
	}{
		{ev(evStarted, evAsked, evAnswered, evReplied, evStarted), 2, auUser},
		{ev(evStarted, evAsked, evSaid, evReplied, evAnswered, evReplied, evStarted), 4, auUser},
		{ev(evStarted, evDone, evAnswered, evReplied), 2, auUser},
		{ev(evStarted, evAsked, evAnswered, evStarted, evReplied), 2, auUnknown}, // outright, or passed on
		{ev(evStarted, evAnswered, evReplied), 1, auUnknown},                     // to a session at work
		{ev(evStarted, evAsked, evSaid, evAnswered, evReplied), 3, auUnknown},
		{ev(evAnswered), 0, auUnknown},
	} {
		r.c.mu.Lock()
		task := r.c.anyTask("A")
		task.Events = x.events
		r.c.mu.Unlock()
		inbox.mu.Lock()
		readInbox()
		inbox.History = []Entry{{ID: "t/1", Kind: "task", Chat: r.c.meta.ID, Task: "A", How: closedAnswered, Answer: evAnswered, Who: &Author{Kind: auUnknown}}}
		inbox.mu.Unlock()
		r.c.signTalks()
		r.c.mu.Lock()
		got := r.c.taskComments(r.c.anyTask("A"))[x.at].By.Kind
		r.c.mu.Unlock()
		inbox.mu.Lock()
		who := inbox.History[0].Who
		inbox.mu.Unlock()
		if got != x.want || (who == nil) != (x.want == auUser) {
			t.Errorf("%v: %s, in the inbox %v", x.events, got, who)
		}
	}
}

// A request the agent waits over: a comment takes it back, the button's word comes later and lets that step through once.
func TestHeldAsk(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.userAsks("deploy", "me")
	ask := func(id, cmd string) {
		r.lineIn(r.c, `{"type":"control_request","request_id":"`+id+`","request":{"subtype":"can_use_tool","tool_name":"Bash","input":{"command":"`+cmd+`"}}}`)
	}
	ask("p1", "make deploy")
	list := r.inbox()
	if len(list) != 1 || list[0].Need != needAllow || list[0].Command != "make deploy" {
		t.Fatalf("%+v", list)
	}
	if st, resp := comment(r.c.meta.ID, mustJSON(map[string]string{"question": list[0].Item, "text": "What is it for?", "client_id": "c1"})); st != 200 {
		t.Fatal(resp)
	}
	r.got("Nothing is decided yet")
	r.taken()
	r.says("It puts the shop online.")
	list = r.inbox()
	if len(list) != 1 || list[0].Comments != 2 {
		t.Fatalf("%+v", list)
	}
	if st, resp := answer(r.c.meta.ID, mustJSON(map[string]any{"request_id": "p1", "allow": true})); st != 200 {
		t.Fatal(resp)
	}
	r.got("The user has pressed Allow for the step you had asked about")
	if len(r.inbox()) != 0 {
		t.Fatal(r.inbox())
	}
	r.taken()
	ask("p2", "make deploy")
	if len(r.inbox()) != 0 {
		t.Fatal("it's asked again")
	}
	ask("p3", "make deploy")
	if len(r.inbox()) != 1 {
		t.Fatal("it holds twice")
	}
	if st, resp := comment(r.c.meta.ID, mustJSON(map[string]string{"question": r.inbox()[0].Item, "text": "да, ставь", "client_id": "c2"})); st != 200 {
		t.Fatal(resp)
	}
	if r.got(`"behavior":"allow"`); len(r.inbox()) != 0 {
		t.Fatal(r.inbox())
	}
}
