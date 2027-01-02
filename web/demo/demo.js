// Stands in for the computer (tools/web-demo.py): a WebSocket that answers by itself, with made-up projects. Nothing of it is in the real page.
(() => {
  const now = Date.now(), min = 60_000, iso = t => new Date(t).toISOString()
  const ru = navigator.language.startsWith("ru"), L = (en, r) => ru ? r : en
  const task = (id, key, chat, project, stage, title, more = {}) => ({ id, key, chat, project, stage, title, text: title, auto: true, engine: "claude", model: "haiku", created: now - 95 * min, ...more })
  const ask = L("Remind again after 10 minutes if a dose is missed?", "Повторять напоминание через 10 минут, если приём пропущен?"), yes = [L("Yes, remind again", "Да, повторять"), L("No, once is enough", "Нет, один раз")]
  const tasks = [
    task("t1", "t-k3w9pa", "c1", "meds", "needs_you", L("Reminders on the watch", "Напоминания на часах"), { sent: true, question: ask, replies: yes, skipped: ask, text: L("Show the reminders about medicine on the watch, with the button Taken.", "Показывать напоминания о лекарствах на часах, с кнопкой «Принято».") }),
    task("t2", "t-7hd2mx", "c1", "meds", "running", L("Export to a table", "Выгрузка в таблицу"), { running: true, started: now - 12 * min, steps: [{ at: now - 8 * min, text: L("The file is written, checking the dates", "Файл пишется, проверяю даты") }] }),
    task("t3", "t-q8v5ne", "c2", "garden", "new", L("A calendar of watering", "Календарь полива"), { auto: false }),
    task("t4", "t-b4t6zc", "c1", "meds", "done", L("Dark icon", "Тёмная иконка"), { sent: true, done: now - 40 * min, work: { parts: [{ commits: [{ hash: "4c1f0ab", subject: "A dark icon" }] }] }, result: L("The icon has a dark version, the app is installed.", "У иконки есть тёмный вариант, приложение установлено.") }),
  ]
  const q = L("Shall the quiet hours begin at 22:00, though the last dose is at 22:30?", "Начинать тихие часы в 22:00, хотя последний приём в 22:30?"), rs = [L("Yes, from 22:00", "Да, с 22:00"), L("No, from 23:00", "Нет, с 23:00")]
  const said = (id, text, ago) => ({ id, kind: "user", role: "user", state: "sent", text, ts: iso(now - ago * min) }), text = (id, t, ago, more = {}) => ({ id, kind: "text", state: "done", text: t, ts: iso(now - ago * min), ...more })
  const chats = {
    c1: { project: "meds", questions: [{ id: "a3", question: q, replies: rs }], items: [
      said("a1", L("Where are the reminders set, and what do they do now?", "Где настраиваются напоминания и как они сейчас работают?"), 9),
      { id: "a2", kind: "tool", tool: "Bash", state: "done", input: { command: "grep -rn Reminder Sources", description: L("Find where reminders are", "Найти, где напоминания") }, result: "Sources/Reminders.swift:14: struct Reminder", ts: iso(now - 9 * min), duration_ms: 800 },
      text("a2t", L("What was taken this week, by days:\n\n![Doses taken](week.svg)\n\nThe rules are in [quiet-hours.md](notes/quiet-hours.md), the last month in [march.pdf](march.pdf).", "Что принято за неделю, по дням:\n\n![Принятые дозы](week.svg)\n\nПравила — в [quiet-hours.md](notes/quiet-hours.md), прошлый месяц — в [march.pdf](march.pdf)."), 9),
      text("a3", L("They're in `Reminders.swift`:\n\n- a repeat after **10 minutes**\n- quiet hours from 23 to 8\n\n| Medicine | Time |\n|---|---|\n| Morning | 8:00 |\n| Evening | 22:30 |\n\n", "Они в `Reminders.swift`:\n\n- повтор через **10 минут**\n- тихие часы с 23 до 8\n\n| Лекарство | Время |\n|---|---|\n| Утреннее | 8:00 |\n| Вечернее | 22:30 |\n\n") + q + rs.map(r => "\n- → " + r).join("").replace("\n", "\n\n"), 8, { question: q, replies: rs, tail: q + "\n\n" + rs.map(r => "- → " + r).join("\n") }),
      { id: "a4", kind: "turn", ts: iso(now - 8 * min), duration_ms: 41000 }] },
    c2: { project: "garden", items: [said("g1", L("What's to be planted in March?", "Что сажать в марте?"), 70), text("g2", L("Tomatoes and peppers, on the windowsill.", "Томаты и перец, на подоконнике."), 69)] },
    c3: { project: "recipes", items: [], model: "cx:gpt-6" },
    c4: { project: "topic/r1", items: [said("r1", L("Which router is good for the cottage?", "Какой роутер взять для дачи?"), 20), text("r2", L("One with an LTE modem and two sockets for an outer antenna.", "Со встроенным модемом LTE и двумя разъёмами под внешнюю антенну."), 19)] },
  }
  // Two files, sealed beforehand as the computer seals them, and pictures drawn here
  const papers = {
    "quiet-hours.md": { key: "OZPYSos8A/xSIDTt/W4HrGN/jvIfomnBrGVOrlvi9Xk=", size: 225, sealed: "6m8nJ1B/6KS00Fccm2sDbxMtz/GL5ES3Mh2NlsYHfJznp39Gvjh/U17YIn9Cprv5IXCcnDcoIVkRnvHL496c8G0qy+qZnUMMRCWTcbKjIGa+uwJC5uY93os4JbRS6OHLAKWTgJA7Kk4wkziVj32hgRT/KX0lc41SEIxrJPea9k7Xtk6GCZhYv7bdqR2W5txkA3UprGR8aQst2fis8DDtNdk76eflSOdgrwSnQFqQ9WJIdB9kgDxnJs8z0Wwfi4evqjH63qfkjBYJdxVuS5/+1DB+8PzLsyJmGt/RKfwgGfns7rG+bHnkLGWPgnETODx5Hh3Nir5Ti4LQTuj9Ew==" },
    "march.pdf": { key: "jwhkWzofBDMMsTOvmWrGym4QepV6PlsOh+4OeNWopLw=", size: 644, sealed: "b/E/UkDDJezzNw/yK0pFJG12TcWbgejsKSIXxNUQUhFjSPumBGbA+1qtcchIQ1EoiDsEkSxIKs6dqju865Jn36AoRdciKDKV3p8qKG+l2X1jFq8ojUnUx2Wh66CQPFg+S2zpzqUaPjsrAx9IbKh6wInsbf/qIH1ckltx6XQ9hDphgvL5lxr42Afm+2/Vf50H0ry8J7G2ZtwKrmmOs7zv8WDPT11UyNcW/5+7w4KNcU/pEUg5o00a9cgp9fpbanQSCCNYbZU0LZ6+RxFxYMy01ho56W6E8BuOc82EvevjTdy8YCFkuarK3r/21TUEcHJ0Nn2r9KA2YB6l+BrLPRigmjVlWolhoUIgZMfEwpCkoREo+WwU6dpQez/xGUEM1qqBJPHWlcN7U5z/qpmQIpp8wq4uIEgTJP3113KFa1nx720zT4kG5mXFwL7Dq/W1wVF+eAR3ahJUW9jwitdkZpqY/izWQY+254ONxMNKW3aAoNowxO0lzfCihTcVffoIh4lDtp7oFN8CdttzgNOvYjBZTt/9sIpKalvGrrtId9zl70ydTbyjEN2vZqKRneiVcYEUcBEAzbCCotTYHP9KSdJBi6J9GIs7De6yZTJWVxNRh2wwlEvFtE8nhBN5uyAh/p7Fjf6BQBKYlBkdGGWrCnCQOD1UIrEddGFxK+GHnPCv3SuMcrOgcZpgBO08VPABmqNGI18PqV2e1tdoVQuPFBQbBgAl4UvXDCs+wv4VVW3Q3qWgTDw0SUclmmeNr19yrRhhhpQCg92dafHsKVfOJp0sOHAzuBO1rcn2CvpxVJytUcn1cy3K7y8Tg0Nzv7EDZlWdbAQtUroqj6azI5IwX1WYt9ReamCbfp3jqjw3gG994U5VZBc6KC5fS06gxeRgbkza" },
  }
  const svg = (w, h, inside) => btoa(`<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" font-family="sans-serif">${inside}</svg>`)
  const chart = svg(960, 520, `<rect width="960" height="520" fill="#1f1f23"/><text x="48" y="70" font-size="30" fill="#f4f4f5">22:00 - 8:00</text>` + [92, 88, 95, 60, 97, 90, 84].map((v, i) => `<rect x="${60 + i * 124}" y="${470 - v * 3.6}" width="84" height="${v * 3.6}" rx="12" fill="${v < 70 ? "#9d8cff" : "#5cf2cf"}"/>`).join(""))
  const watch = late => svg(400, 480, `<rect width="400" height="480" rx="90" fill="#000"/><text x="200" y="120" font-size="64" text-anchor="middle" fill="#f4f4f5">22:30</text><circle cx="200" cy="235" r="62" fill="#5cf2cf"/><path d="M172 236l20 20 38-42" stroke="#000" stroke-width="12" fill="none"/>` + (late ? `<rect x="60" y="350" width="280" height="70" rx="35" fill="#9d8cff"/><text x="200" y="395" font-size="30" text-anchor="middle" fill="#000">+10 min</text>` : ""))
  const sent = {}, blobs = {}
  const real = window.fetch.bind(window)
  window.fetch = async (url, o = {}) => {
    const id = /\/v1\/blobs\/(.+)$/.exec(String(url))?.[1]
    if (!id) return real(url, o)
    if (o.method === "PUT") blobs[id] = true
    return new Response(papers[id] && !o.method ? Uint8Array.from(atob(papers[id].sealed), c => c.charCodeAt(0)) : null)
  }
  let rev = 1, seq = 1, n = 0
  // What was said in the first one long ago: a search finds it, and it comes in by parts
  const weeks = [[L("Which color shall the morning ones be?", "Каким цветом делаем утренние?"), L("**Orange**, as the sun: it's told from the violet of the evening ones in the dark too.\n\n```swift\nstatic let morning = Color(hex: 0xFFB25C)\nstatic let evening = Color(hex: 0x9D8CFF)\n```", "**Оранжевым**, как солнце: он и в темноте отличается от фиолетового у вечерних.\n\n```swift\nstatic let morning = Color(hex: 0xFFB25C)\nstatic let evening = Color(hex: 0x9D8CFF)\n```")],
    [L("Does it remind when the phone is silent?", "Напоминает ли, когда телефон без звука?"), L("Yes, it's marked as urgent, so it comes through.", "Да, напоминание помечено срочным и проходит.")], [L("Add the vitamins", "Добавь витамины"), L("Added: at 8:00, with the morning ones, in the same color.", "Добавил: в 8:00, вместе с утренними, тем же цветом.")]]
  chats.c1.old = Array.from({ length: 40 }, (_, i) => { const ago = (45 - i) * 720, [ask, answer] = weeks[i % 3]; return [said("o" + i, ask, ago), text("p" + i, answer, ago - 1), { id: "q" + i, kind: "turn", ts: iso(now - (ago - 1) * min), duration_ms: 21000 }] }).flat()
  const all = c => [...c.old ?? [], ...c.items], count = l => l.filter(i => i.kind === "user" || i.kind === "text").length
  const row = id => { const c = chats[id], last = c.items.findLast(i => i.text); return { ...c.at, id, project: c.project, title: c.project, status: c.busy ? "thinking" : "idle", engine: c.model?.startsWith("cx:") ? "codex" : "claude", model: c.model ?? "opus", effort: c.effort ?? "", created: iso(now - 9e8), updated: last?.ts ?? iso(now - 3e8), preview: last ? (last.kind === "user" ? "You: " : "") + last.text.split("\n")[0] : "", todos: tasks.filter(t => t.chat === id && t.stage !== "done").length, need_you: tasks.filter(t => t.chat === id && t.stage === "needs_you").length, auto: { on: true }, questions: c.questions ?? [] } }
  // The project's files, the same in each, and what the task with commits changed
  const files = {
    "README.md": L("# Medicine\n\nReminds you to take it. The code is in [Reminders.swift](Sources/Reminders.swift).\n\n- a repeat after **10 minutes**\n- quiet hours\n", "# Лекарства\n\nНапоминает их принять. Код в [Reminders.swift](Sources/Reminders.swift).\n\n- повтор через **10 минут**\n- тихие часы\n"),
    "Sources/Reminders.swift": 'import Foundation\n\n/// When to remind, and how often.\nstruct Reminder {\n    let medicine: String\n    var time: DateComponents\n    var again: TimeInterval? = 10 * 60\n\n    func isQuiet(_ hour: Int) -> Bool {\n        // From 23 to 8\n        hour >= 23 || hour < 8\n    }\n}\n',
    "Sources/Icon.swift": 'enum Icon: String {\n    case light = "Icon"\n    case dark = "IconDark"\n}\n',
    "tools/build.sh": '#!/bin/sh\nset -e\nxcodebuild -scheme Meds build\n',
  }
  const states = [{ path: "Sources/Reminders.swift", state: "changed" }, { path: "Sources/Icon.swift", state: "added" }]
  const folder = at => { const pre = at ? at + "/" : "", got = new Map(); for (const [p, t] of Object.entries(files)) if (p.startsWith(pre)) { const [name, more] = p.slice(pre.length).split("/"); got.set(name, more ? { name, dir: true } : { name, size: t.length }) } return { path: at, entries: [...got.values()].sort((a, b) => !!b.dir - !!a.dir || (a.name < b.name ? -1 : 1)) } }
  const diffs = {
    "Sources/Reminders.swift": '@@ -3,8 +3,9 @@ import Foundation\n /// When to remind, and how often.\n struct Reminder {\n     let medicine: String\n-    var time: Date\n+    var time: DateComponents\n+    var again: TimeInterval? = 10 * 60\n \n     func isQuiet(_ hour: Int) -> Bool {\n-        hour >= 22\n+        // From 23 to 8\n+        hour >= 23 || hour < 8\n     }\n }\n',
    "Sources/Icon.swift": '@@ -0,0 +1,4 @@\n' + files["Sources/Icon.swift"].replace(/^(?=.)/gm, "+"),
  }
  const looked = path => {
    const u = new URL(path, "http://x"), q = u.searchParams, what = u.pathname.split("/").pop(), at = q.get("path") ?? "", t = files[at]
    if (what === "files") return { rev: "1", folders: ["", ...q.getAll("path")].filter((p, i, all) => all.indexOf(p) === i).map(folder) }
    if (what === "changes") return { rev: "1", repos: [{ path: "", branch: "main", files: states }] }
    if (what === "find") return { files: Object.keys(files).filter(p => p.toLowerCase().includes((q.get("q") ?? "").toLowerCase())).map(path => ({ path })) }
    if (what === "file" && t !== undefined) return q.has("since") ? { same: true, rev: "1" } : { kind: "text", rev: "1", size: t.length, text: t, marks: at.endsWith("Reminders.swift") ? [{ from: 6, lines: 2, state: "changed" }] : [] }
    if (what === "taskchanges") return { parts: [{ files: [{ ...states[1], add: 4, del: 0 }, { ...states[0], add: 4, del: 2 }] }] }
    if (what === "taskfile" && diffs[at]) return { kind: "text", text: diffs[at], size: files[at].length, was: 300 }
  }
  const wait = ms => new Promise(r => setTimeout(r, ms))
  const inbox = () => tasks.filter(t => t.stage === "needs_you").map(t => ({ id: "q-" + t.id, kind: "task", need: "decide", pictures: t.replies?.map((r, i) => ({ id: String(i), reply: r, w: 400, h: 480 })), question: t.question, replies: t.replies, at: now - 16 * min, chat: t.chat, project: t.project, task: t.id, key: t.key, title: t.title, by: { kind: "agent", engine: "claude" } }))
  const said2 = { t1: [{ id: "k1", at: now - 95 * min, by: { kind: "user" }, kind: "event", event: { at: now - 95 * min, kind: "added" } }, { id: "k2", at: now - 60 * min, by: { kind: "agent", engine: "claude" }, kind: "step", text: L("The watch shows the reminder", "Часы показывают напоминание") }] }
  const day = 86400, unix = Math.round(now / 1000), limit = (pool, minutes, used, left, state, more = {}) => ({ pool, minutes, used, resets: unix + left, at: unix - 60, state, ...more })
  const settings = { model: "opus", effort: "", push_done: true, stay_awake: true, pace: { claude: { even: true, cap: 80 } } }
  const more = {
    agents: [{ id: "claude", state: "ready", plan: "max" }, { id: "codex", state: "ready", plan: "plus" }, { id: "opencode", state: "signed_out" }, { id: "antigravity", state: "absent" }], settings, models: "m", start: { model: "opus", effort: "high" }, sleep: { laptop: true }, switched: {},
    forecast: [limit("Claude", 300, 0.38, 2.4 * 3600, "lasts"), limit("Claude", 10080, 0.61, 3.2 * day, "paced", { cap: 80 }), limit("Codex", 300, 0.12, 4 * 3600, "lasts"), limit("Codex", 10080, 0.82, 2.5 * day, "short", { ends: unix + 1.1 * day })],
  }
  const levels = (...a) => a.map(id => ({ id })), models = [
    { value: "default", resolvedModel: "claude-opus-5-5", displayName: "Default", description: "Opus 5.5 · Most capable", levels: levels("low", "medium", "high", "xhigh", "max"), level: "high" }, { value: "opus", resolvedModel: "claude-opus-5-5", displayName: "Opus 5.5", levels: levels("low", "medium", "high", "xhigh", "max"), level: "high" },
    { value: "sonnet", resolvedModel: "claude-sonnet-5-5", displayName: "Sonnet 5.5", levels: levels("low", "medium", "high", "max"), level: "high" }, { value: "haiku", resolvedModel: "claude-haiku-5-5", displayName: "Haiku 5.5" }, { value: "cx:gpt-6", displayName: "GPT-6", levels: levels("low", "medium", "high", "xhigh"), level: "medium" }, { value: "cx:gpt-6-luna", displayName: "GPT-6 Luna", levels: levels("low", "medium", "high"), level: "medium" }]
  const devices = [{ id: "d1", name: L("This browser", "Этот браузер"), kind: "browser", added: iso(now - 2 * 864e5), last_seen: iso(now), online: true, me: true }, { id: "d2", name: "iPhone", kind: "iphone", added: iso(now - 60 * 864e5), last_seen: iso(now), online: true }, { id: "d3", name: "iPad", kind: "ipad", added: iso(now - 40 * 864e5), last_seen: iso(now - 6 * 864e5) }]
  /** Shares of all that was used, by what it's asked for. */
  const usage = q => {
    const by = q.get("by"), days = +q.get("days") || 90, part = ["pool", "project", "task", "model"].some(k => q.has(k)) ? 0.4 : 1, whole = 41e6 * days * part
    const row = (name, x) => ({ name, n: Math.ceil(x * 900), values: { total: whole * x, input: whole * x * 0.985, read: whole * x * 0.93, write: whole * x * 0.04, output: whole * x * 0.015, estimate: whole * x * 7e-7 }, known: { total: Math.ceil(x * 900) } })
    const names = { project: ["meds", "garden", "recipes", "@hq"], task: ["t-7hd2mx", "t-k3w9pa", "t-b4t6zc", "@none"], model: ["claude-opus-5-5", "gpt-6", "claude-haiku-5-5"], pool: ["Claude", "Codex"], purpose: ["chat", "task", "compact"], chat: ["c1", "c2"] }[by] ?? []
    const shares = [0.52, 0.27, 0.14, 0.07], sum = names.reduce((s, _, i) => s + shares[i], 0)
    return { since: now - 90 * 864e5, total: row("", 1), service: row("", 0.02), rows: names.map((n, i) => row(n, shares[i] / sum)) }
  }
  const heard = new Map(), hearing = [{ id: "gigaam-v4", name: "GigaAM v4", about: L("Russian, and English words in it", "Русский и английские слова в нём"), languages: ["ru", "en"], state: "ready", size: 292e6, bytes: 292e6 }]
  const happened = [{ id: "f1", at: now - 12 * min, kind: "started", project: "meds", title: L("Export to a table", "Выгрузка в таблицу") }, { id: "f2", at: now - 40 * min, kind: "asked", chat: "c1", project: "meds", task: "t1", title: L("Reminders on the watch", "Напоминания на часах") }]
  const has = { list: false, chats: new Set() }

  window.WebSocket = class {
    constructor() { setTimeout(() => this.say({ t: "welcome", name: L("Made-up computer", "Пример"), api: 16, run: "demo", system: "mac", version: "1.9", page: "demo" }), 60) }
    say(m) { this.onmessage?.({ data: JSON.stringify(m) }) }
    close() { setTimeout(() => this.onclose?.(), 0) }
    list() { if (has.list) this.say({ t: "list", rev: ++rev, chats: Object.keys(chats).filter(c => c !== "c4").map(row), topics: [{ ...row("c4"), title: L("Which router for the cottage", "Какой роутер взять для дачи"), topic_of: "garden", unread: true }], older_topics: 2, feed: happened[0], tasks: tasks.filter(t => t.stage !== "done"), inbox: { open: inbox(), history: 0 }, projects: "p", system: "mac", ...more }) }
    whole(id) { const c = chats[id], of = f => tasks.filter(t => t.chat === id && f(t)); if (has.chats.has(id)) this.say({ t: "snap", chat: id, seq, items: c.items, meta: row(id), state: this.state(c), todos: of(t => t.stage !== "done"), done_todos: of(t => t.stage === "done"), earlier: count(c.old ?? []) }) }
    state(c) { return { status: c.busy ? "thinking" : "idle", running: true, since: iso(Date.now()) } }
    events(id, ...all) { if (has.chats.has(id)) this.say({ t: "evs", chat: id, events: all.map(e => ({ ...e, seq: ++seq })) }) }
    async reply(id, words, own, pictures = [], some = []) {
      sent["u-" + own] = pictures
      const c = chats[id], u = { id: "u-" + own, kind: "user", role: "user", state: c.busy ? "queued" : "sent", takeable: c.busy, text: words, ts: iso(Date.now()), ...(pictures.length ? { images: pictures.map(p => p.thumb) } : {}), ...(some.length ? { files: some.map(f => ({ name: f.name, size: f.size })) } : {}) }, a = { id: "r" + ++n, kind: "text", state: "streaming", text: "", ts: iso(Date.now()) }
      c.items.push(u)
      if (c.busy) { this.events(id, { op: "put", item: { ...u } }); while (c.busy) await wait(100); if (!c.items.includes(u)) return; u.state = "sent"; u.takeable = false }
      c.busy = true; c.questions = []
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
      if (m.path === "/api/models") return ok(models)
      if (m.path === "/api/devices") return ok({ computer: L("Made-up computer", "Пример"), devices })
      if (m.path === "/api/settings") { Object.assign(settings, b, { pace: { ...settings.pace, ...b.pace } }); ok(settings); return this.list() }
      if (m.path === "/api/agents") { await wait(600); return ok() }
      if (m.path === "/api/hearing") return ok({ models: hearing })
      if (m.path.startsWith("/api/hearing/")) { // a word for every half a second of the sound
        const had = heard.get(m.path) ?? 0, have = Math.max(had, b.offset + atob(b.audio ?? "").length), words = L("This is an example so the words are made up", "Это пример поэтому слова придуманы заранее").split(" ").slice(0, Math.floor(have / 16000))
        heard.set(m.path, have)
        return ok({ text: words.join(" ") + (b.final && words.length ? "." : ""), have, final: b.final })
      }
      if (m.path.startsWith("/api/tasks/names")) return ok({ names: Object.fromEntries(tasks.map(t => [t.key, t.title])), at: now })
      if (m.path.startsWith("/api/tasks/usage")) return ok(usage(new URL(m.path, "http://x").searchParams))
      if (m.method === "PATCH" && id) { const c = chats[id]; c.model = b.model || "opus"; c.effort = b.effort; ok(row(id)); this.whole(id); return this.list() }
      if (m.path === "/api/projects") return ok(Object.values(chats).filter(c => c !== chats.c4).map(c => ({ name: c.project, chats: 1, git: true })))
      if (/^\/api\/tasks(\?|$)/.test(m.path)) { const k = new URL(m.path, "http://x").searchParams.get("key"); return ok({ tasks: tasks.filter(t => !k || t.key === k || t.id === k) }) }
      if (/^\/api\/projects\/[^/]+\/(files|changes|find|file)\?/.test(m.path) || /^task(changes|file)$/.test(what)) { const a = looked(m.path); return a ? ok(a) : this.say({ id: m.id, status: 404, body: { error: "No such file" } }) }
      if (what === "comments") return ok({ comments: said2[new URL(m.path, "http://x").searchParams.get("todo")] ?? [] })
      const asked = new URL(m.path, "http://x").searchParams, src = asked.get("src") ?? ""
      if (m.path === "/api/uploads") { const id = "up" + ++n; return ok({ id, url: `${location.origin}/v1/blobs/${id}`, token: "t" }) }
      if (m.path.startsWith("/api/inbox?")) return ok({ rows: [], more: false })
      if (m.path.startsWith("/api/inbox/entry")) { const e = inbox().find(e => e.id === asked.get("id")); return e ? ok({ entry: e, comments: [] }) : this.say({ id: m.id, status: 404, body: { error: "No such entry" } }) }
      if (m.path.startsWith("/api/inbox/picture")) return ok({ data: watch(asked.get("p") === "0"), media_type: "image/svg+xml" })
      if (what === "image") { const p = sent[asked.get("item")]?.[asked.get("n")]; if (p) return ok({ data: p.data, media_type: p.media_type }) }
      if (what === "picture" || /^\/api\/tasks\/[^/]+\/picture/.test(m.path)) return ok({ data: chart, media_type: "image/svg+xml" })
      if (what === "file" || /^\/api\/tasks\/[^/]+\/file/.test(m.path)) {
        const name = src.split("/").at(-1), f = papers[name]
        return f ? ok({ url: `${location.origin}/v1/blobs/${name}`, key: f.key, token: "t", del_token: "d", name, size: f.size }) : this.say({ id: m.id, status: 404, body: { error: "no such file" } })
      }
      if (what === "earlier") { const old = chats[id].old ?? [], i = old.findIndex(x => x.id === asked.get("before")), to = i < 0 ? old.length : i, from = Math.max(0, to - 30); return ok({ items: old.slice(from, to), earlier: count(old.slice(0, from)) }) }
      if (what === "around") {
        const l = all(chats[id]), k = ["item", "before", "after"].find(k => asked.has(k)), i = l.findIndex(x => x.id === asked.get(k)), from = Math.max(0, k === "after" ? i + 1 : i - 20), to = k === "before" ? i : Math.min(l.length, i + 21)
        return i < 0 ? this.say({ id: m.id, status: 404, body: { error: "not found" } }) : ok({ items: l.slice(from, to), earlier: count(l.slice(0, from)), later: count(l.slice(to)) })
      }
      if (what === "search") { const words = (asked.get("q") ?? "").toLowerCase().split(/\s+/).filter(Boolean); return ok({ found: all(chats[id]).filter(x => x.text && words.every(w => x.text.toLowerCase().includes(w))).reverse().map(x => ({ id: x.id, ts: x.ts, mine: x.kind === "user", found: x.text })), next: "" }) }
      if (what === "takeback") { const c = chats[id], u = c.items.find(x => x.id === b.item); if (u?.state !== "queued") return this.say({ id: m.id, status: 409, body: { error: "read already", code: "already_read" } }); c.items.splice(c.items.indexOf(u), 1); this.events(id, { op: "del", id: u.id }); return ok() }
      if (m.path.startsWith("/api/tasks/feed")) return ok({ rows: happened })
      if (m.path.startsWith("/api/tasks/days")) return ok({ days: [4, 5, 2, 1, 1, 3, 2, 2, 6, 6, 3, 7, 4].map((n, i) => { const d = new Date(now - (13 - i) * 864e5); return { day: `${d.getFullYear()}-${`${d.getMonth() + 1}`.padStart(2, 0)}-${`${d.getDate()}`.padStart(2, 0)}`, n } }) })
      const placed = /^\/api\/chats\/(\w+)\/(pin|archive)$/.exec(m.path)
      if (placed) { Object.assign(chats[placed[1]].at ??= {}, placed[2] === "pin" ? { pinned: b.pinned, archived: false } : { archived: b.archived, pinned: false }); ok(); return this.list() }
      if (m.path.startsWith("/api/topics")) return ok([])
      ok()
      if (what === "messages") return this.reply(id, b.text, b.client_id, b.images, b.files)
      const t = tasks.find(t => t.id === b.id); if (!t) return
      const mine = { id: "m" + ++n, at: Date.now(), by: { kind: "user" }, kind: "say", text: b.text }
      if (what === "answertodo" || what === "starttodo") { Object.assign(t, { stage: "running", running: true, started: Date.now(), question: undefined, replies: undefined, skipped: undefined }) }
      if (what === "saytodo" || what === "answertodo") (said2[t.id] ??= []).push(mine)
      if (what === "canceltodo") tasks.splice(tasks.indexOf(t), 1)
      this.whole(id); this.list()
    }
  }
})()
