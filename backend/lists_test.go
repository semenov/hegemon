package main

import (
	"strings"
	"testing"
)

const stepsInARow = "Короткую пробу на телефоне, минут пять. 1) Откройте Mimic: ссылка должна быть на месте. 2) Подключите VPN, откройте пару сайтов. 3) В «Параметрах» включите защиту: сайты должны открываться. 4) Нажмите «Отключить»."

func TestRunOn(t *testing.T) {
	for _, s := range []string{
		stepsInARow,
		"1. Open the app. 2. Turn it on. 3. Look at the list.",
		"Do this: **1.** Open it; **2.** Turn it on; **3.** Look.",
		"1. Откройте сайт\n2. Выберите: 1) белый, 2) серый, 3) синий",
		"- Шаги: 1) открыть, 2) включить, 3) посмотреть",
	} {
		if !runOn(s) {
			t.Errorf("taken: %s", s)
		}
	}
	for _, s := range []string{
		"1. Откройте Mimic.\n2. Подключите VPN.\n3. Включите защиту.",
		"1) Откройте Mimic.\n2) Подключите VPN.\n3) Включите защиту.",
		"Два пути: 1) шланг, 2) разбрызгиватель.",
		"Условия 1), 2) и 3) выполнены; условие 1) и условие 2) и 3) тоже.",
		"Сделано (шаг 1) и проверено (шаг 2), осталось (шаг 3) дописать.",
		"Версия 1. Потом версия 2. Потом версия 3. Потом всё.",
		"Встреча 1.2.2027, сборки 1.0, 2.0, 3.0. Готово.",
		"Счёт 1:2, 3 гола. Потом 1, 2, 3 и пауза.",
		"> сделай так: 1) раз, 2) два, 3) три",
		"```\n1) a, 2) b, 3) c\n```",
		"Вывод `x: 1) a, 2) b, 3) c` верный.",
		"Остались тесты. 2) второе, 3) третье.",
	} {
		if runOn(s) {
			t.Errorf("sent back: %s", s)
		}
	}
}

func TestBriefList(t *testing.T) {
	brief := func(need string) string {
		return "happened: Новая сборка Mimic стоит на телефоне, а блокировку интернета можно проверить только на нём.\nneed: do" + need +
			"\nthen: Если всё сработало, выпускаю сборку:\n- Да: сегодня.\n- Дальше: завтра соберу для планшета.\nПока ответа нет, стоит прежняя.\nquestion: Проверьте новую сборку Mimic на iPhone: сайты открываются?\n\n- → Да, всё сработало\n- → Ссылка пропала"
	}
	if err := parseBrief(brief(" " + stepsInARow)).check(false); err == nil || !strings.Contains(err.Error(), "in `need:` the numbered") {
		t.Error(err)
	}
	const list = "1. Откройте Mimic.\n2. Подключите VPN.\n   Дальше: откройте сайт.\n3. Вопрос: видна ли ссылка?"
	for _, before := range []string{"\n", ":\n", " Короткую пробу, минут пять:\n", " Короткую пробу, минут пять:\n\n"} {
		b := parseBrief(brief(before + list))
		if err := b.check(false); err != nil {
			t.Fatal(err)
		}
		if b.Kind != needDo || !strings.HasSuffix(b.Need, list) || !strings.Contains(b.Then, "- Дальше: завтра") || !strings.HasSuffix(b.Then, "прежняя.") ||
			b.question != "Проверьте новую сборку Mimic на iPhone: сайты открываются?" || len(b.replies) != 2 {
			t.Errorf("%q: %+v", before, b)
		}
		r := b.report()
		if !strings.Contains(r, "\n1. Откройте Mimic.\n2. ") || theQuestion(r) != b.question {
			t.Errorf("%q: %s", before, r)
		}
	}
	if b := parseBrief(brief("\n- Откройте Mimic.\n- Подключите VPN.")); b.Need != "- Откройте Mimic.\n- Подключите VPN." {
		t.Errorf("%q", b.Need)
	}
	// The names themselves as a list.
	if b := parseBrief("- happened: a\n- need: do it\n- question: b?"); b.Happened != "a" || b.Kind != needDo || b.question != "b?" {
		t.Errorf("%+v", b)
	}
}

// Once in every chat's instructions and in every task's rules, by a note once in chats that go on.
func TestListsTold(t *testing.T) {
	newNewsRig(t)
	for _, project := range []string{"one", ""} {
		for _, rev := range []int{listsRev - 1, inboxRev, inboxRev - 1} {
			c := newChat(ChatMeta{Project: project, Started: true, PromptRev: rev})
			if note := c.promptNote(); !c.needsNote() || strings.Count(note, listPrompt) != 1 {
				t.Errorf("%q, %d: %s", project, rev, note)
			}
			if c.meta.PromptRev = promptRev; c.needsNote() {
				t.Errorf("%q: told again", project)
			}
			for engine, text := range map[string]string{"claude": c.claudeInstructions(), "codex": c.cxInstructions(), "opencode": c.ocInstructions(), "antigravity": c.agInstructions()} {
				if strings.Count(text, listPrompt) != 1 {
					t.Errorf("%s, %q: there %d times", engine, project, strings.Count(text, listPrompt))
				}
			}
		}
	}
	for name, rules := range map[string]string{"autoRules": autoRules, "readRules": readRules, "copyRules": copyRulesText} {
		if strings.Count(rules, listPrompt) != 1 {
			t.Error(name)
		}
	}
}
