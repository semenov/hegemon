// Stands in for the computer (tools/web-demo.py): a WebSocket that answers by itself, with made-up projects. Nothing of it is in the real page.
(() => {
  const now = Date.now(), min = 60_000, iso = t => new Date(t).toISOString()
  const ru = navigator.language.startsWith("ru"), L = (en, r) => ru ? r : en
  const task = (id, key, chat, project, stage, title, more = {}) => ({ id, key, chat, project, stage, title, text: title, auto: true, engine: "claude", model: "haiku", created: now - 95 * min, ...more })
  const ask = L("Remind again after 10 minutes if a dose is missed?", "Повторять напоминание через 10 минут, если приём пропущен?"), yes = [L("Yes, remind again", "Да, повторять"), L("No, once is enough", "Нет, один раз")]
  const tasks = [
    task("t1", "hgm-k3w9pa", "c1", "meds", "needs_you", L("Reminders on the watch", "Напоминания на часах"), { sent: true, question: ask, replies: yes, skipped: ask, text: L("Show the reminders about medicine on the watch, with the button Taken.", "Показывать напоминания о лекарствах на часах, с кнопкой «Принято».") }),
    task("t2", "hgm-7hd2mx", "c1", "meds", "running", L("Export to a table", "Выгрузка в таблицу"), { running: true, started: now - 12 * min, steps: [{ at: now - 8 * min, text: L("The file is written, checking the dates", "Файл пишется, проверяю даты") }] }),
    task("t3", "hgm-q8v5ne", "c2", "garden", "new", L("A calendar of watering", "Календарь полива"), { auto: false }),
    task("t4", "hgm-b4t6zc", "c1", "meds", "done", L("Dark icon", "Тёмная иконка"), { sent: true, done: now - 40 * min, result: L("The icon has a dark version, the app is installed.", "У иконки есть тёмный вариант, приложение установлено.") }),
  ]
  const q = L("Shall the quiet hours begin at 22:00, though the last dose is at 22:30?", "Начинать тихие часы в 22:00, хотя последний приём в 22:30?"), rs = [L("Yes, from 22:00", "Да, с 22:00"), L("No, from 23:00", "Нет, с 23:00")]
  const said = (id, text, ago) => ({ id, kind: "user", role: "user", state: "sent", text, ts: iso(now - ago * min) }), text = (id, t, ago, more = {}) => ({ id, kind: "text", state: "done", text: t, ts: iso(now - ago * min), ...more })
  const chats = {
    c1: { project: "meds", questions: [{ id: "a3", question: q, replies: rs }], items: [
      said("a1", L("Where are the reminders set, and what do they do now?", "Где настраиваются напоминания и как они сейчас работают?"), 9),
      { id: "a2", kind: "tool", tool: "Bash", state: "done", input: { command: "grep -rn Reminder Sources", description: L("Find where reminders are", "Найти, где напоминания") }, result: "Sources/Reminders.swift:14: struct Reminder", ts: iso(now - 9 * min), duration_ms: 800 },
      text("a3", L("They're in `Reminders.swift`:\n\n- a repeat after **10 minutes**\n- quiet hours from 23 to 8\n\n| Medicine | Time |\n|---|---|\n| Morning | 8:00 |\n| Evening | 22:30 |\n\n", "Они в `Reminders.swift`:\n\n- повтор через **10 минут**\n- тихие часы с 23 до 8\n\n| Лекарство | Время |\n|---|---|\n| Утреннее | 8:00 |\n| Вечернее | 22:30 |\n\n") + q + rs.map(r => "\n- → " + r).join("").replace("\n", "\n\n"), 8, { question: q, replies: rs, tail: q + "\n\n" + rs.map(r => "- → " + r).join("\n") }),
      { id: "a4", kind: "turn", ts: iso(now - 8 * min), duration_ms: 41000 }] },
    c2: { project: "garden", items: [said("g1", L("What's to be planted in March?", "Что сажать в марте?"), 70), text("g2", L("Tomatoes and peppers, on the windowsill.", "Томаты и перец, на подоконнике."), 69)] },
    c3: { project: "recipes", items: [] },
  }
  let rev = 1, seq = 1, n = 0
  const row = id => { const c = chats[id], last = c.items.findLast(i => i.text); return { id, project: c.project, title: c.project, status: c.busy ? "thinking" : "idle", engine: "claude", model: "haiku", created: iso(now - 9e8), updated: last?.ts ?? iso(now - 3e8), preview: last ? (last.kind === "user" ? "You: " : "") + last.text.split("\n")[0] : "", todos: tasks.filter(t => t.chat === id && t.stage !== "done").length, need_you: tasks.filter(t => t.chat === id && t.stage === "needs_you").length, auto: { on: true }, questions: c.questions ?? [] } }
  const wait = ms => new Promise(r => setTimeout(r, ms))
  const inbox = () => tasks.filter(t => t.stage === "needs_you").map(t => ({ id: "q-" + t.id, kind: "task", need: "decide", question: t.question, replies: t.replies, at: now - 16 * min, chat: t.chat, project: t.project, task: t.id, key: t.key, title: t.title, by: { kind: "agent", engine: "claude" } }))
  const said2 = { t1: [{ id: "k1", at: now - 95 * min, by: { kind: "user" }, kind: "event", event: { at: now - 95 * min, kind: "added" } }, { id: "k2", at: now - 60 * min, by: { kind: "agent", engine: "claude" }, kind: "step", text: L("The watch shows the reminder", "Часы показывают напоминание") }] }
  const has = { list: false, chats: new Set() }

  window.WebSocket = class {
    constructor() { setTimeout(() => this.say({ t: "welcome", name: L("Made-up computer", "Пример"), api: 16, run: "demo", system: "mac", page: "demo" }), 60) }
    say(m) { this.onmessage?.({ data: JSON.stringify(m) }) }
    close() { setTimeout(() => this.onclose?.(), 0) }
    list() { if (has.list) this.say({ t: "list", rev: ++rev, chats: Object.keys(chats).map(row), topics: [], tasks: tasks.filter(t => t.stage !== "done"), inbox: { open: inbox(), history: 0 }, projects: "p", system: "mac" }) }
    whole(id) { const c = chats[id], of = f => tasks.filter(t => t.chat === id && f(t)); if (has.chats.has(id)) this.say({ t: "snap", chat: id, seq, items: c.items, meta: row(id), state: this.state(c), todos: of(t => t.stage !== "done"), done_todos: of(t => t.stage === "done"), earlier: 0 }) }
    state(c) { return { status: c.busy ? "thinking" : "idle", running: true, since: iso(Date.now()) } }
    events(id, ...all) { if (has.chats.has(id)) this.say({ t: "evs", chat: id, events: all.map(e => ({ ...e, seq: ++seq })) }) }
    async reply(id, words, own) {
      const c = chats[id], u = { id: "u-" + own, kind: "user", role: "user", state: "sent", text: words, ts: iso(Date.now()) }, a = { id: "r" + ++n, kind: "text", state: "streaming", text: "", ts: iso(Date.now()) }
      c.items.push(u); c.busy = true; c.questions = []
      this.events(id, { op: "put", item: u }, { op: "state", state: this.state(c) }); this.list(); await wait(900)
      c.items.push(a); this.events(id, { op: "put", item: { ...a } })
      const whole = L("This is an example: no agent reads it, and nothing here is real. On your computer the answer would come here word by word, just as this one does, with the commands the agent runs and the files it changes.", "Это пример: агента здесь нет и всё выдумано. На вашем компьютере ответ появлялся бы здесь по мере написания, как этот, вместе с командами агента и файлами, которые он меняет.")
      for (const w of whole.match(/\S+\s*/g)) { a.text += w; this.events(id, { op: "append", id: a.id, field: "text", s: w }); await wait(45) }
      a.state = "done"; c.busy = false; const t = { id: "r" + ++n, kind: "turn", ts: iso(Date.now()), duration_ms: 3000 }; c.items.push(t)
      this.events(id, { op: "put", item: { ...a } }, { op: "put", item: t }, { op: "state", state: this.state(c) }); this.list()
    }
    async send(raw) {
      const m = JSON.parse(raw); if (!m.id) return
      await wait(40)
      const ok = (body = { ok: true }) => this.say({ id: m.id, status: 200, body }), [, id, what] = /^(?:\/api)?\/chats\/([^/?]+)\/?([a-z]*)/.exec(m.path) ?? [], b = m.body ?? {}
      if (m.method === "SUB") { ok(); if (id) { has.chats.add(id); chats[id] ? this.whole(id) : 0 } else { has.list = true; this.list() } return }
      if (m.method === "UNSUB") { has.chats.delete(id); return ok() }
      if (m.path === "/api/projects") return ok(Object.values(chats).map(c => ({ name: c.project, chats: 1, git: true })))
      if (m.path.startsWith("/api/tasks")) { const k = new URL(m.path, "http://x").searchParams.get("key"); return ok({ tasks: tasks.filter(t => !k || t.key === k || t.id === k) }) }
      if (what === "comments") return ok({ comments: said2[new URL(m.path, "http://x").searchParams.get("todo")] ?? [] })
      if (what === "earlier") return ok({ items: [], earlier: 0 })
      ok()
      if (what === "messages") return this.reply(id, b.text, b.client_id)
      const t = tasks.find(t => t.id === b.id); if (!t) return
      const mine = { id: "m" + ++n, at: Date.now(), by: { kind: "user" }, kind: "say", text: b.text }
      if (what === "answertodo" || what === "starttodo") { Object.assign(t, { stage: "running", running: true, started: Date.now(), question: undefined, replies: undefined, skipped: undefined }) }
      if (what === "saytodo" || what === "answertodo") (said2[t.id] ??= []).push(mine)
      if (what === "canceltodo") tasks.splice(tasks.indexOf(t), 1)
      this.whole(id); this.list()
    }
  }
})()
