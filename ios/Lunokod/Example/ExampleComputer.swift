import UIKit

typealias Fields = [String: Any]

/// The computer of the example (Example.swift, docs/example.md): it answers the app's requests as a real one does (docs/protocol.md), from
/// what's written down in ExampleData. No network, no keys, nothing on the disk: it's all in memory and gone with the example.
@MainActor final class ExampleComputer {
    static var shared = ExampleComputer()

    struct Chat {
        var row: Fields
        var items: [Fields] = []
        var state: Fields = ["status": "idle", "running": false]
        var todos: [Fields] = []
        var done: [Fields] = []
        var seq = 1000
        /// A task's talk isn't in the list.
        var room = false
    }
    struct Refusal: Error { var status = 409; let words: String }

    var chats: [String: Chat] = [:]
    var order: [String] = []
    var projects: [Fields] = []
    var files: [String: [String: String]] = [:]
    var changes: [String: [Fields]] = [:]
    var past: [Fields] = []
    var notices: [Fields] = []
    var schedules: [Fields] = []
    var comments: [String: [Fields]] = [:]
    var settings: Fields = ["model": "", "push_done": true]
    private var lang = ""
    private var say: (@Sendable (Data) -> Void)?
    private var rev = 0
    private var listening = false
    private var open: Set<String> = []
    /// What goes on by itself, by the chat it goes on in.
    private var work: [String: [Task<Void, Never>]] = [:]

    // MARK: The connection

    func connect(_ say: @escaping @Sendable (Data) -> Void) {
        self.say = say
        if lang != Language.shared.code { fill() }
    }

    func end() {
        for t in work.values.joined() { t.cancel() }
        work = [:]
        say = nil
        (listening, open) = (false, [])
    }

    private func fill() {
        for t in work.values.joined() { t.cancel() }
        work = [:]
        lang = Language.shared.code
        (chats, order, projects, files, changes, past, notices, comments) = ([:], [], [], [:], [:], [], [], [:])
        fillIn()
    }

    private func send(_ message: Fields) {
        guard let d = try? JSONSerialization.data(withJSONObject: message) else { return Log.add("example: a message that isn't JSON") }
        say?(d)
    }

    func list() {
        guard listening else { return }
        rev += 1
        let rows = order.compactMap { chats[$0] }.filter { !$0.room }.map(row)
        let isTopic = { (r: Fields) in ChatMeta.isTopic(r["project"] as? String ?? "") }
        var l: Fields = ["t": "list", "rev": rev, "chats": rows.filter { !isTopic($0) }, "topics": rows.filter(isTopic), "older_topics": 0, "tasks": openTasks() + lately(),
                         "inbox": ["open": inbox(), "history": past.first?["closed"] ?? 0] as Fields, "system": "mac", "dictation": false, "models": "m", "settings": settings,
                         "projects": "p\(projects.count)", "schedules": schedules.map(timed), "start": ["model": settings["model"] ?? "", "engine": "claude"] as Fields, "agents": agents(), "forecast": windows(),
                         "switched": ["before": true, "google": true]]
        if let f = feed().first { l["feed"] = f }
        send(l)
    }

    private func row(_ c: Chat) -> Fields {
        var r = c.row
        for k in ["status", "activity", "activity_ru", "running"] { r[k] = c.state[k] }
        r["preview"] = c.items.last { $0["kind"] as? String == "text" && $0["fold"] == nil }.flatMap { ($0["question"] ?? $0["text"]) as? String }.map { String($0.prefix(160)) } ?? ""
        r["waiting"] = !questions(c).isEmpty || pending(c) != nil
        r["todos"] = c.todos.count
        r["need_you"] = c.todos.filter { $0["stage"] as? String == "needs_you" }.count
        r["auto"] = queue(c)
        return r
    }

    private func meta(_ c: Chat) -> Fields {
        var m = c.row
        m["holds"] = true
        m["questions"] = questions(c)
        m["auto"] = queue(c)
        return m
    }

    private func queue(_ c: Chat) -> Fields {
        ["on": c.row["queue"] as? Bool ?? true, "at_once": c.row["at_once"] as? Int ?? 3,
         "jobs": c.todos.filter { $0["running"] as? Bool == true }.map { ["task": $0["id"] ?? ""] as Fields }]
    }

    private func snap(_ id: String) {
        guard open.contains(id), let c = chats[id] else { return }
        send(["t": "snap", "chat": id, "seq": c.seq, "items": c.items, "state": c.state, "meta": meta(c), "todos": c.todos, "done_todos": c.done, "earlier": 0])
    }

    private func event(_ id: String, _ e: Fields) {
        guard chats[id] != nil else { return }
        chats[id]!.seq += 1
        guard open.contains(id) else { return }
        var e = e
        e["seq"] = chats[id]!.seq
        send(["t": "evs", "chat": id, "events": [e]])
    }

    // MARK: What changes

    func put(_ id: String, _ item: Fields) {
        guard chats[id] != nil else { return }
        let i = chats[id]!.items.firstIndex { $0["id"] as? String == item["id"] as? String }
        if let i { chats[id]!.items[i] = item } else { chats[id]!.items.append(item) }
        chats[id]!.row["updated"] = Self.time()
        event(id, ["op": "put", "item": item])
    }

    private func state(_ id: String, _ status: String, _ words: (String, String)? = nil) {
        var s: Fields = ["status": status, "running": status != "idle", "since": Self.time(), "turn_start": Self.time()]
        if let words { (s["activity"], s["activity_ru"]) = (words.0, words.1) }
        chats[id]?.state = s
        event(id, ["op": "state", "state": s])
        list()
    }

    private func told(_ id: String) {
        guard let c = chats[id] else { return }
        event(id, ["op": "meta", "meta": meta(c)])
        list()
    }

    /// A task as it is from now on: in its chat's lists, on the card in the talk, and in the list.
    private func change(_ task: String, _ make: (inout Fields) -> Void) {
        guard let (chat, t) = find(task) else { return }
        var now = t
        make(&now)
        let isIt = { (t: Fields) in t["id"] as? String == task }
        let over = ["done", "cancelled"].contains(now["stage"] as? String ?? "")
        let place = (over ? chats[chat]!.done : chats[chat]!.todos).firstIndex(where: isIt) ?? 0
        chats[chat]!.todos.removeAll(where: isIt)
        chats[chat]!.done.removeAll(where: isIt)
        if over { chats[chat]!.done.insert(now, at: place) } else { chats[chat]!.todos.insert(now, at: place) }
        todos(chat, card: now)
    }

    private func todos(_ chat: String, card: Fields? = nil) {
        guard let c = chats[chat] else { return }
        event(chat, ["op": "todos", "todos": c.todos, "done_todos": c.done])
        if let card, var i = c.items.first(where: { $0["kind"] as? String == "task" && ($0["todo"] as? Fields)?["id"] as? String == card["id"] as? String }) {
            i["todo"] = card
            put(chat, i)
        }
        told(chat)
    }

    func find(_ task: String) -> (chat: String, todo: Fields)? {
        for id in order {
            if let t = (chats[id]!.todos + chats[id]!.done).first(where: { $0["id"] as? String == task || $0["key"] as? String == task }) { return (id, t) }
        }
        return nil
    }

    private func item(_ id: String) -> (chat: String, item: Fields)? {
        for c in order { if let i = chats[c]!.items.first(where: { $0["id"] as? String == id }) { return (c, i) } }
        return nil
    }

    private func go(_ chat: String, _ what: @escaping @MainActor () async throws -> Void) {
        work[chat, default: []].append(Task { try? await what() })
    }

    static func time(_ ago: Double = 0) -> String { Coding.iso.string(from: Date(timeIntervalSinceNow: -ago * 60)) }
    static func ms(_ ago: Double = 0) -> Double { (Date.now.timeIntervalSince1970 - ago * 60) * 1000 }

    // MARK: What waits for the person

    private func questions(_ c: Chat) -> [Fields] {
        c.items.filter { $0["replies"] != nil && $0["over"] == nil }.map { ["id": $0["id"]!, "text": $0["question"] ?? "", "replies": $0["replies"]!] }
    }
    private func pending(_ c: Chat) -> Fields? { c.items.first { $0["kind"] as? String == "ask" && $0["state"] as? String == "pending" } }

    func inbox() -> [Fields] {
        var out: [Fields] = notices
        for id in order {
            let c = chats[id]!, project = c.row["project"] as? String ?? ""
            func entry(_ x: Fields) -> Fields {
                var e: Fields = ["chat": id, "project": project, "by": ["kind": "agent", "engine": c.row["engine"] ?? "claude"] as Fields]
                if ChatMeta.isTopic(project) { e["topic"] = true; e["title"] = c.row["title"] }
                e.merge(x) { _, b in b }
                if let n = comments[e["id"] as? String ?? ""]?.count, n > 0 { e["comments"] = n }
                return e
            }
            for i in c.items where i["replies"] != nil && i["over"] == nil {
                out.append(entry(["id": i["id"]!, "kind": "question", "need": "decide", "at": i["at"] ?? Self.ms(), "item": i["id"]!, "question": i["question"] ?? "", "replies": i["replies"]!, "brief": i["brief"] ?? Fields()]))
            }
            if let a = pending(c) {
                let input = a["input"] as? Fields, asks = (input?["questions"] as? [Fields])?.first?["question"] as? String
                out.append(entry(["id": a["id"]!, "kind": "ask", "need": asks == nil ? "allow" : "decide", "at": a["at"] ?? Self.ms(), "item": a["id"]!, "question": asks ?? input?["description"] ?? "",
                                  "command": input?["command"] ?? "", "brief": a["brief"] ?? Fields()]))
            }
            for t in c.todos where t["stage"] as? String == "needs_you" {
                out.append(entry(["id": "q-" + (t["id"] as! String), "kind": "task", "need": "decide", "at": t["asked"] ?? Self.ms(), "task": t["id"]!, "key": t["key"]!, "title": t["title"]!,
                                  "question": t["question"] ?? "", "replies": t["replies"] ?? [String](), "brief": t["brief"] ?? Fields()]))
            }
        }
        return out.sorted { ($0["at"] as? Double ?? 0) > ($1["at"] as? Double ?? 0) }
    }

    /// Off the inbox, into its past.
    private func close(_ id: String, _ how: String, _ answer: String? = nil) {
        guard var e = inbox().first(where: { $0["id"] as? String == id }) else { return }
        e["closed"] = Self.ms()
        e["how"] = how
        if let answer { e["answer"] = answer }
        past.insert(e, at: 0)
        notices.removeAll { $0["id"] as? String == id }
    }

    // MARK: The work that's played

    /// Text as an agent writes it, piece by piece.
    private func write(_ chat: String, _ text: String, question: String? = nil, replies: [String] = [], fold: String? = nil) async throws {
        let id = "a-" + UUID().uuidString
        var i: Fields = ["id": id, "kind": "text", "text": "", "state": "streaming", "ts": Self.time()]
        if let fold { i["fold"] = fold }
        state(chat, "writing", ("Writing", "Пишет"))
        put(chat, i)
        var rest = Substring(text)
        while !rest.isEmpty {
            let piece = rest.prefix(9)
            rest = rest.dropFirst(9)
            i["text"] = (i["text"] as! String) + piece
            if let n = chats[chat]?.items.firstIndex(where: { $0["id"] as? String == id }) { chats[chat]!.items[n] = i }
            event(chat, ["op": "append", "id": id, "field": "text", "s": String(piece)])
            try await Task.sleep(for: .milliseconds(45))
        }
        i["state"] = "done"
        if let question {
            let tail = question + "\n\n" + replies.map { "- → " + $0 }.joined(separator: "\n")
            i.merge(["text": text + "\n\n" + tail, "tail": tail, "question": question, "replies": replies, "at": Self.ms()]) { _, b in b }
        }
        put(chat, i)
    }

    private func turn(_ chat: String, _ seconds: Int) {
        put(chat, ["id": "e-" + UUID().uuidString, "kind": "turn", "ts": Self.time(), "duration_ms": seconds * 1000])
        state(chat, "idle")
        told(chat)
    }

    private func add(_ text: String, to chat: String) -> Fields {
        let letters = Array("abcdefghjkmnpqrstuvwxyz23456789"), id = "t-" + UUID().uuidString
        let key = "t-" + String((0..<5).map { _ in letters.randomElement()! }) + String((2...9).randomElement()!)
        let first = text.split(whereSeparator: \.isNewline).first.map(String.init) ?? text
        let title = first.count > 48 ? String(first.prefix(48)) + "…" : first
        var t = task(id, key, title, text, stage: "new", ago: 0)
        (t["model"], t["engine"]) = (chats[chat]?.row["model"] ?? "", chats[chat]?.row["engine"] ?? "claude")
        t["by"] = t["engine"]
        chats[chat]?.todos.insert(t, at: 0)
        return t
    }

    /// A task done before one's eyes: begun, its steps, the report.
    private func run(_ task: String, _ result: String, quick: Bool = false) {
        guard let (chat, t) = find(task) else { return }
        func begin() {
            change(task) { t in
                for k in ["question", "replies", "skipped", "brief", "asked", "answer"] { t[k] = nil }
                t.merge(["stage": "running", "running": true, "sent": true, "began": Self.ms(), "auto": true]) { _, b in b }
            }
        }
        if quick { begin() } // answered: the question is gone at once
        go("task:" + task) { [self] in
            if !quick { try await Task.sleep(for: .seconds(1)); begin() }
            let steps = quick ? [tr("The answer is taken into account", "Ответ учтён")]
                : [tr("The project is read, the place is found", "Проект прочитан, место найдено"), tr("The change is made", "Правка сделана"), tr("The tests pass", "Тесты проходят")]
            for s in steps {
                try await Task.sleep(for: .seconds(2.5))
                change(task) { t in t["steps"] = (t["steps"] as? [Fields] ?? []) + [["at": Self.ms(), "text": s]] }
            }
            try await Task.sleep(for: .seconds(2.5))
            change(task) { t in
                t["running"] = nil
                t.merge(["stage": "done", "done": Self.ms(), "result": result]) { _, b in b }
            }
            put(chat, ["id": "u-n-" + UUID().uuidString, "kind": "user", "role": "news", "state": "sent", "ts": Self.time(), "from": "News of the tasks", "text": "",
                       "news": [["what": "done", "key": t["key"]!, "title": t["title"]!] as Fields]])
            list()
        }
    }

    private static var honest: String {
        tr("This is the example, so no agent has read your message and nothing has left this device.", "Это пример: ваше сообщение не читал ни один агент, и с устройства ничего не ушло.")
    }

    private func reply(_ chat: String, to text: String) {
        guard let c = chats[chat] else { return }
        let project = c.row["project"] as? String ?? "", again = c.row["talked"] as? Bool == true
        chats[chat]?.row["talked"] = true
        go(chat) { [self] in
            state(chat, "thinking", ("Thinking", "Думает"))
            try await Task.sleep(for: .seconds(1.2))
            if c.room || project.isEmpty || ChatMeta.isTopic(project) {
                try await write(chat, Self.honest + (again ? "" : " " + tr("With your own computer connected, the answer of Claude, Codex or another agent of yours would appear here, word by word, as this one does.",
                                                                          "Когда подключён ваш компьютер, здесь по мере написания появляется ответ Claude, Codex или другого вашего агента, как сейчас этот.")))
                return turn(chat, 4)
            }
            let t = add(text, to: chat)
            put(chat, ["id": "k-" + (t["id"] as! String), "kind": "task", "ts": Self.time(), "todo": t])
            todos(chat)
            try await write(chat, Self.honest + "\n\n" + (again ? tr("The task \(t["key"]!) shows how it would go.", "Задача \(t["key"]!) показывает, как это было бы.")
                : tr("With your own computer connected, the agent makes a task of such a request, as \(t["key"]!) here: it works in a copy of the project, writes down its steps, runs the tests and reports. You can close the app meanwhile, or write on.",
                     "Когда подключён ваш компьютер, агент делает из такой просьбы задачу, как здесь \(t["key"]!): работает в копии проекта, отмечает шаги, запускает тесты и пишет отчёт. Приложение можно закрыть или писать дальше.")))
            turn(chat, 6)
            run(t["id"] as! String, tr("**Nothing was really done**: it's the example. In a real report the agent says here what it changed, what it checked and what it assumed, with pictures and links to files.",
                                       "**На самом деле ничего не сделано**: это пример. В настоящем отчёте агент пишет, что изменил, что проверил и что решил сам, с картинками и ссылками на файлы."))
        }
    }

    // MARK: Requests

    func answer(_ method: String, _ path: String, _ body: Data?) async -> (Int, Data) {
        let b = body.flatMap { try? JSONSerialization.jsonObject(with: $0) as? Fields } ?? [:]
        let u = URLComponents(string: "http://e" + path)
        var q: [String: [String]] = [:]
        for i in u?.queryItems ?? [] { q[i.name, default: []].append(i.value ?? "") }
        let parts = (u?.path ?? path).split(separator: "/").map(String.init)
        do {
            let a = try handle(method, parts, q.mapValues { $0[0] }, q, b)
            return (200, try JSONSerialization.data(withJSONObject: a))
        } catch {
            let r = error as? Refusal ?? Refusal(status: 500, words: error.localizedDescription)
            return (r.status, (try? JSONSerialization.data(withJSONObject: ["error": r.words, "code": r.status == 404 ? "not_found" : "refused"])) ?? Data())
        }
    }

    private static var refusal: Refusal { Refusal(words: tr("This needs a computer of yours: it isn't in the example.", "Для этого нужен ваш компьютер: в примере этого нет.")) }

    private func handle(_ method: String, _ p: [String], _ q: [String: String], _ all: [String: [String]], _ b: Fields) throws -> Any {
        let ok: Fields = ["ok": true]
        if method == "SUB" || method == "UNSUB" {
            let on = method == "SUB"
            if p.count == 1 { listening = on } else if on { open.insert(p[1]) } else { open.remove(p[1]) }
            if on, p.count == 2, chats[p[1]] == nil { throw Refusal(status: 404, words: "No such chat") }
            if on { Task { if p.count == 1 { list() } else { snap(p[1]) } } } // after the answer, as a computer does
            return ok
        }
        let id = p.count > 2 ? p[2] : "", last = p.count > 3 ? p[3] : ""
        switch (method, p.count > 1 ? p[1] : "") {
        case (_, "version"):
            return ["api": 16, "version": AppVersion.number, "app_api": AppVersion.api, "name": Example.name, "waiting": inbox().count, "unread": 0, "working": 1,
                    "can": ["repeat", "agent_setup", "task_talk", "cancel", "topics", "files", "naming", "task_changes", "usage", "undo", "worked_out", "task_names"]] as Fields
        case ("GET", "projects") where p.count == 2: return projects
        case (_, "schedules"): return try schedule(method, id, b)
        case (_, "projects"): return try project(method, id, last, q, all, b)
        case ("GET", "models"): return models()
        case (_, "agents"): return p.count == 2 ? agents() : ["setups": [Fields](), "agents": agents()] as Fields
        case ("GET", "commands"): return [["name": "compact", "description": tr("Shorten the conversation, keep the gist", "Сжать разговор, оставить суть"), "argumentHint": ""],
                                          ["name": "review", "description": tr("Look through the changes for mistakes", "Проверить изменения на ошибки"), "argumentHint": ""]]
        case (_, "push"):
            if let l = b["lang"] as? String, l != lang { fill(); list(); for c in open { if chats[c] == nil { continue }; snap(c) } }
            return ok
        case (_, "device"): return ok
        case ("GET", "devices"):
            return ["computer": Example.name, "kind": "mac", "account": Fields(),
                    "devices": [["id": "me", "name": UIDevice.current.name, "kind": "iphone", "added": Self.time(9000), "online": true, "me": true]]] as Fields
        case ("PATCH", "settings"):
            settings.merge(b) { _, n in n }
            return settings
        case ("GET", "tasks"): return try history(id, last, q)
        case ("GET", "topics"):
            let s = (q["q"] ?? "").lowercased()
            return order.compactMap { chats[$0] }.filter { ChatMeta.isTopic($0.row["project"] as? String ?? "") && ($0.row["title"] as? String ?? "").lowercased().contains(s) }.map(row)
        case ("POST", "topics"), ("POST", "chats") where p.count == 2: return begin(b, topic: p[1] == "topics")
        case (_, "inbox"): return try inbox(method, id, q, b)
        case (_, "chats") where p.count > 2: return try chat(method, id, last, q, b)
        default: throw Self.refusal
        }
    }

    // MARK: By the clock

    private func schedule(_ method: String, _ id: String, _ b: Fields) throws -> Any {
        guard let i = schedules.firstIndex(where: { $0["id"] as? String == id }) else { throw Refusal(status: 404, words: "No such schedule") }
        switch method {
        case "DELETE": schedules.remove(at: i)
        case "PATCH":
            if b["once"] != nil { for k in ["at", "days", "dates"] { schedules[i][k] = nil } } else if b["at"] != nil { schedules[i]["once"] = nil }
            schedules[i].merge(b) { _, n in n }
        default: // now, out of turn
            let s = schedules[i], t = add(s["title"] as! String, to: s["chat"] as! String)
            schedules[i]["runs"] = [["due": Self.ms(), "at": Self.ms(), "task": t["id"]!, "key": t["key"]!] as Fields] + (s["runs"] as? [Fields] ?? [])
            todos(s["chat"] as! String)
            run(t["id"] as! String, Self.done)
        }
        list()
        return ["ok": true]
    }

    /// With the next time, and how its runs stand.
    private func timed(_ s: Fields) -> Fields {
        var s = s
        s["runs"] = (s["runs"] as? [Fields] ?? []).map { r in
            var r = r
            if let t = r["task"] as? String { r["stage"] = find(t)?.todo["stage"] ?? "done" }
            return r
        }
        guard s["paused"] as? Bool != true else { return s }
        if let o = s["once"] { s["next"] = o; return s }
        let days = s["days"] as? [Int] ?? [], dates = s["dates"] as? [Int] ?? [], c = Calendar.current
        let times = (s["at"] as? [String] ?? []).map { $0.split(separator: ":").compactMap { Int($0) } }.filter { $0.count == 2 }
        for ahead in 0..<62 {
            let day = c.date(byAdding: .day, value: ahead, to: .now) ?? .now
            guard days.isEmpty || days.contains((c.component(.weekday, from: day) + 5) % 7 + 1), dates.isEmpty || dates.contains(c.component(.day, from: day)) else { continue }
            let next = times.compactMap { c.date(bySettingHour: $0[0], minute: $0[1], second: 0, of: day) }.filter { $0 > .now }.min()
            if let next { s["next"] = next.timeIntervalSince1970 * 1000; break }
        }
        return s
    }

    private func begin(_ b: Fields, topic: Bool) -> Fields {
        let text = b["text"] as? String ?? "", id = "example-" + UUID().uuidString
        let title = String(text.prefix(40))
        var project = b["project"] as? String ?? ""
        if topic { project = "topic/" + id } else if project.isEmpty, b["idea"] as? Bool == true { project = tr("new-idea", "novaya-ideya") + "-\(projects.count)" }
        chats[id] = Chat(row: ["id": id, "project": project, "title": topic ? title : project, "created": Self.time(), "updated": Self.time(), "model": b["model"] ?? "", "engine": "claude", "model_id": "claude-opus-5-6"])
        order.insert(id, at: 0)
        if !topic {
            if let i = projects.firstIndex(where: { $0["name"] as? String == project }) { projects[i]["chat"] = id; projects[i]["chats"] = 1 } else if !project.isEmpty {
                projects.insert(["name": project, "description": title, "modified": Self.time(), "last_chat": Self.time(), "chats": 1, "git": true, "chat": id], at: 0)
            }
        }
        message(id, b)
        list()
        return row(chats[id]!)
    }

    private func message(_ id: String, _ b: Fields) {
        let text = b["text"] as? String ?? "", client = b["client_id"] as? String ?? UUID().uuidString
        guard chats[id]?.items.contains(where: { $0["id"] as? String == "u-" + client }) == false else { return }
        var i: Fields = ["id": "u-" + client, "kind": "user", "role": "user", "state": "sent", "text": text, "ts": Self.time()]
        if let im = b["images"] as? [Fields], !im.isEmpty { i["images"] = im.compactMap { $0["thumb"] } }
        if let f = b["files"] as? [Fields], !f.isEmpty { i["files"] = f.map { ["name": $0["name"] ?? "", "size": $0["size"] ?? 0] } }
        if let s = b["secrets"] as? [String], !s.isEmpty { i["secrets"] = s.map { _ in "example" } } // the value isn't kept
        let answers = b["answers"] as? String
        if let answers { i["answers"] = answers }
        put(id, i)
        if let answers, var asked = item(answers)?.item, asked["over"] == nil {
            close(answers, "answered", text)
            asked["over"] = true
            put(id, asked)
            told(id)
            return go(id) { [self] in
                state(id, "thinking", ("Thinking", "Думает"))
                try await Task.sleep(for: .seconds(1))
                let yes = text == (asked["replies"] as? [String])?.first
                try await write(id, (asked[yes ? "then" : "else"] as? String).map { $0 + "\n\n" + Self.honest } ?? Self.honest)
                turn(id, 3)
            }
        }
        reply(id, to: text)
    }

    private func chat(_ method: String, _ id: String, _ last: String, _ q: [String: String], _ b: Fields) throws -> Any {
        let ok: Fields = ["ok": true]
        guard let c = chats[id] else { throw Refusal(status: 404, words: "No such chat") }
        let todo = b["id"] as? String ?? q["todo"] ?? ""
        switch (method, last) {
        case ("POST", "messages"): message(id, b)
        case ("POST", "read"): if c.row["unread"] as? Bool == true { chats[id]!.row["unread"] = false; list() }
        case ("POST", "interrupt"):
            for t in work.removeValue(forKey: id) ?? [] { t.cancel() }
            if var i = c.items.last, i["state"] as? String == "streaming" { i["state"] = "done"; put(id, i) }
            state(id, "idle")
            told(id)
        case ("POST", "answer"): try decide(id, b)
        case ("POST", "question"):
            guard var i = item(todo)?.item else { throw Refusal(status: 404, words: "No such question") }
            close(todo, "dropped")
            i["over"] = true
            put(id, i)
            told(id)
        case ("POST", "comment"): comment(b["question"] as? String ?? "", b)
        case ("GET", "comments"): return ["comments": q["todo"].map(talk) ?? comments[q["item"] ?? ""] ?? []] as Fields
        case ("PATCH", ""):
            for k in ["model", "effort", "title"] where b[k] != nil { chats[id]!.row[k] = b[k] }
            if let m = b["model"] as? String { chats[id]!.row["engine"] = Engine(m).word; chats[id]!.row["model_id"] = nil }
            told(id)
            return row(chats[id]!)
        case ("POST", "archive"), ("POST", "pin"), ("POST", "rename"):
            _ = try project(method, c.row["project"] as? String ?? "", last, q, [:], b)
        case ("DELETE", ""):
            chats[id] = nil
            order.removeAll { $0 == id }
            projects.removeAll { $0["name"] as? String == c.row["project"] as? String }
            list()
        case ("POST", "reset"):
            put(id, ["id": "f-" + UUID().uuidString, "kind": "fresh", "ts": Self.time(), "turns": 6])
        case ("GET", "earlier"): return ["items": [Fields](), "earlier": 0] as Fields
        case ("GET", "folder"): return folder(c.row["project"] as? String ?? "")
        case ("GET", "parallel"): return ["most": 12, "why": ""] as Fields
        case ("GET", "bgoutput"): return ["output": ""]
        case ("GET", "picture"), ("GET", "image"): return try picture()
        case ("GET", "file"): return try file(c.row["project"] as? String ?? "", q["src"] ?? "")
        case ("GET", "session"): return ["items": [Fields](), "earlier": 0, "sessions": [String](), "active": false, "seq": c.seq, "state": ["status": "idle", "running": false] as Fields] as Fields
        case ("GET", "taskchanges"): return ["parts": (changes[todo]?.isEmpty == false ? [["files": changes[todo]!.map { $0.filter { $0.key != "text" } }]] : []) as [Fields]] as Fields
        case ("GET", "taskfile"):
            guard let f = changes[todo]?.first(where: { $0["path"] as? String == q["path"] }) else { throw Refusal(status: 404, words: "No such file") }
            return ["kind": "text", "rev": "1", "text": f["text"] ?? ""] as Fields
        case ("GET", "undo"):
            let f = changes[todo] ?? [], sum = { (k: String) in f.reduce(0) { $0 + ($1[k] as? Int ?? 0) } }
            if f.isEmpty { return ["why": "nothing"] }
            return ["back": find(todo)?.todo["undone"] != nil, "files": f.count, "add": sum("add"), "del": sum("del")] as Fields
        case ("POST", "undotodo"):
            let back = b["back"] as? Bool == true
            change(todo) { $0["undone"] = back ? nil : Self.ms() }
            return ["state": "done"]
        case ("POST", "auto"):
            if let on = b["on"] { chats[id]!.row["queue"] = on }
            if let n = b["at_once"] { chats[id]!.row["at_once"] = n }
            told(id)
        case ("POST", "todos"): _ = add(b["text"] as? String ?? "", to: id); todos(id)
        case ("PATCH", "todos"): change(todo) { t in t.merge(b) { _, n in n }; if let m = b["model"] as? String { t["engine"] = Engine(m).word } }
        case ("DELETE", "todos"):
            chats[id]!.todos.removeAll { $0["id"] as? String == todo }
            chats[id]!.done.removeAll { $0["id"] as? String == todo }
            todos(id)
        case ("POST", "ordertodos"):
            let ids = b["ids"] as? [String] ?? []
            let new = ids.compactMap { i in c.todos.first { $0["id"] as? String == i } }
            chats[id]!.todos = c.todos.filter { !ids.contains($0["id"] as? String ?? "") } + new
            todos(id)
        case ("POST", "starttodo"), ("POST", "restoretodo"):
            if last == "starttodo" { run(todo, Self.done) } else { change(todo) { t in t["stage"] = "new"; for k in ["done", "result", "cancelled"] { t[k] = nil } } }
        case ("POST", "canceltodo"):
            for t in work.removeValue(forKey: "task:" + todo) ?? [] { t.cancel() }
            change(todo) { $0.merge(["stage": "cancelled", "cancelled": true, "done": Self.ms(), "result": b["reason"] ?? ""]) { _, n in n }; $0["running"] = nil }
        case ("POST", "answertodo"), ("POST", "answerwith"):
            let text = b["text"] as? String ?? ""
            close("q-" + todo, "answered", text)
            comments[todo, default: []].append(["id": UUID().uuidString, "at": Self.ms(), "by": ["kind": "user"], "kind": "say", "text": text, "decided": true])
            run(todo, tr("Done as you answered: “\(text)”.", "Сделано, как вы ответили: «\(text)».") + "\n\n" + Self.honest, quick: true)
        case ("POST", "saytodo"): comment(todo, b)
        case ("POST", "goon"), ("POST", "stoptask"): break
        default: throw Self.refusal
        }
        return ok
    }

    private static var done: String { tr("The task is done, as far as an example can do it.", "Задача сделана, насколько это возможно в примере.") + "\n\n" + honest }

    private func comment(_ on: String, _ b: Fields) {
        func say(_ text: String, _ by: Fields) { comments[on, default: []].append(["id": UUID().uuidString, "at": Self.ms(), "by": by, "kind": "say", "text": text]) }
        say(b["text"] as? String ?? "", ["kind": "user"])
        list()
        go(on) { [self] in
            try await Task.sleep(for: .seconds(1.5))
            say(Self.honest + " " + tr("On a real computer the agent answers here, and the question stays open until you decide.", "На настоящем компьютере агент ответит здесь, а вопрос останется, пока вы не решите."), ["kind": "agent", "engine": "claude"])
            if let c = find(on)?.chat { todos(c) } else { list() }
        }
    }

    /// Yes or no to a step, or an answer to an agent's question.
    private func decide(_ id: String, _ b: Fields) throws {
        guard var a = chats[id]?.items.first(where: { $0["request_id"] as? String == b["request_id"] as? String }) else { throw Refusal(status: 404, words: "No such question") }
        let allow = b["allow"] as? Bool == true, answers = (b["answers"] as? [String: String])?.values.joined(separator: ", ")
        close(a["id"] as! String, answers != nil ? "answered" : allow ? "allowed" : "denied", answers)
        a["state"] = answers != nil ? "answered" : allow ? "allowed" : "denied"
        a["answer"] = answers
        put(id, a)
        told(id)
        go(id) { [self] in
            state(id, "working", ("Working", "Работает"))
            try await Task.sleep(for: .seconds(1))
            if allow, let out = a["out"] {
                put(id, ["id": "c-" + UUID().uuidString, "kind": "tool", "tool": a["tool"]!, "tool_id": UUID().uuidString, "input": a["input"]!, "result": out, "state": "done", "ts": Self.time()])
            }
            try await write(id, (a[allow ? "then" : "else"] as? String ?? "") + "\n\n" + Self.honest)
            turn(id, 5)
        }
    }

    private func inbox(_ method: String, _ what: String, _ q: [String: String], _ b: Fields) throws -> Any {
        if method == "POST" { close(b["id"] as? String ?? "", "read"); list(); return ["ok": true] }
        guard what == "entry" else { return ["rows": q["before"]?.isEmpty == false ? [] : past, "more": false] as Fields }
        guard let e = (inbox() + past).first(where: { $0["id"] as? String == q["id"] }) else { throw Refusal(status: 404, words: "No such question") }
        var a: Fields = ["entry": e]
        if let i = (e["item"] as? String).flatMap(item)?.item { a["item"] = i }
        a["comments"] = (e["task"] as? String).map(talk) ?? comments[e["id"] as? String ?? ""] ?? []
        return a
    }

    // MARK: Projects and their files

    private func project(_ method: String, _ name: String, _ last: String, _ q: [String: String], _ all: [String: [String]], _ b: Fields) throws -> Any {
        guard let i = projects.firstIndex(where: { $0["name"] as? String == name }) else { throw Refusal(status: 404, words: "No such project") }
        let own = files[name] ?? [:]
        let chat = order.first { chats[$0]?.row["project"] as? String == name }
        switch (method, last) {
        case ("POST", "pin"), ("POST", "archive"):
            let k = last == "pin" ? "pinned" : "archived"
            projects[i][k] = b[k]
            if let chat { chats[chat]!.row[k] = b[k] }
        case ("POST", "rename"):
            let new = b["name"] as? String ?? name
            projects[i]["name"] = new
            files[new] = files.removeValue(forKey: name)
            if let chat { chats[chat]!.row["project"] = new; chats[chat]!.row["title"] = new; told(chat) }
        case ("POST", "describe"): return ["description": projects[i]["description"] ?? ""]
        case ("DELETE", ""):
            projects.remove(at: i)
            if let chat { chats[chat] = nil; order.removeAll { $0 == chat } }
        case ("GET", "folder"): return folder(name)
        case ("GET", "repos"): return ["repos": [Fields]()] as Fields
        case ("GET", "files"):
            let folders = (all["path"] ?? [""]).map { at -> Fields in
                let under = at.isEmpty ? "" : at + "/"
                var dirs: Set<String> = [], here: [Fields] = []
                for (path, text) in own where path.hasPrefix(under) {
                    let rest = path.dropFirst(under.count)
                    if let s = rest.firstIndex(of: "/") { dirs.insert(String(rest[..<s])) } else {
                        var f: Fields = ["name": String(rest), "size": text.utf8.count]
                        if rest == ".env" { f["secret"] = true; f["ignored"] = true }
                        here.append(f)
                    }
                }
                return ["path": at, "entries": dirs.sorted().map { ["name": $0, "dir": true] as Fields } + here.sorted { ($0["name"] as! String).lowercased() < ($1["name"] as! String).lowercased() }]
            }
            return ["rev": "", "folders": folders] as Fields
        case ("GET", "changes"):
            return ["rev": "1", "repos": [["path": "", "branch": "main", "files": name == "bakery" ? [["path": "src/pickup.js", "state": "added"], ["path": "src/order.js", "state": "changed"]] : []] as Fields]] as Fields
        case ("GET", "file"):
            let path = q["path"] ?? ""
            guard let text = own[path] else { throw Refusal(status: 404, words: "No such file") }
            if q["since"] == "1" { return ["name": path, "size": text.utf8.count, "rev": "1", "same": true] as Fields }
            if path.hasSuffix(".png") { return ["name": path, "kind": "picture", "type": "image/png", "size": 48000, "rev": "1", "data": try picture()["data"]!] as Fields }
            if path == ".env", q["open"] == nil { return ["name": path, "kind": "secret", "size": text.utf8.count, "rev": "0"] as Fields }
            var f: Fields = ["name": path, "kind": "text", "size": text.utf8.count, "rev": "1", "text": text]
            if name == "bakery", path == "src/order.js" { f["marks"] = [["from": 7, "lines": 3, "state": "changed"] as Fields] }
            return f
        case ("GET", "find"):
            let s = (q["q"] ?? "").lowercased()
            return ["files": own.keys.filter { $0.lowercased().contains(s) }.sorted().map { ["path": $0] }] as Fields
        case ("GET", "raw"): return try file(name, q["path"] ?? "")
        default: throw Self.refusal
        }
        list()
        return ["ok": true]
    }

    private func folder(_ project: String) -> Fields {
        ["path": "~/Dev/" + project, "trash": "", "exists": true, "deletable": true, "bytes": 1_840_000, "git": true, "changed": 0, "unpushed": 0]
    }

    /// A file an answer links to: in the answer itself, there's no store it could go through (AppStore.passedFile).
    private func file(_ project: String, _ src: String) throws -> Fields {
        let path = src.replacingOccurrences(of: ":\\d+$|#L\\d+$", with: "", options: .regularExpression)
        guard let text = files[project]?[path] else { throw Refusal(status: 404, words: "No such file") }
        let data = path.hasSuffix(".png") ? try picture()["data"] as! String : Data(text.utf8).base64EncodedString()
        return ["name": splitPath(path).name, "example": data]
    }

    private func picture() throws -> Fields {
        guard let d = ExampleData.shopPage().pngData() else { throw Self.refusal }
        return ["data": d.base64EncodedString(), "media_type": "image/png"]
    }

    // MARK: Tasks over all projects

    private func outside(_ chat: String, _ t: Fields) -> Fields {
        t.merging(["chat": chat, "project": chats[chat]?.row["project"] ?? "", "updated": t["done"] ?? t["created"] ?? 0, "status": t["stage"] ?? ""]) { _, b in b }
    }
    private func openTasks() -> [Fields] { order.flatMap { c in chats[c]!.todos.map { outside(c, $0) } } }
    /// Finished within a week: the list has them too, "done today" is counted by it.
    private func lately() -> [Fields] { doneTasks().filter { $0["done"] as? Double ?? 0 > Self.ms(7 * 1440) } }
    private func doneTasks() -> [Fields] {
        order.flatMap { c in chats[c]!.done.map { outside(c, $0) } }.sorted { ($0["done"] as? Double ?? 0) > ($1["done"] as? Double ?? 0) }
    }

    /// What was said and what happened with a task, for its page.
    private func talk(_ task: String) -> [Fields] {
        guard let t = find(task)?.todo else { return [] }
        let agent: Fields = ["kind": "agent", "engine": t["engine"] ?? "claude"]
        var out: [Fields] = [["id": "added", "at": t["created"] ?? 0, "by": agent, "kind": "event", "event": ["at": t["created"] ?? 0, "kind": "added"] as Fields]]
        if let b = t["began"] { out.append(["id": "began", "at": b, "by": ["kind": "app"], "kind": "event", "event": ["at": b, "kind": "started"] as Fields]) }
        for (n, s) in (t["steps"] as? [Fields] ?? []).enumerated() { out.append(["id": "s\(n)", "at": s["at"]!, "by": agent, "kind": "step", "text": s["text"]!]) }
        if let s = t["skipped"] { out.append(["id": "asked", "at": t["asked"] ?? Self.ms(), "by": agent, "kind": "ask", "text": s]) }
        if let r = t["result"], t["stage"] as? String == "done" { out.append(["id": "report", "at": t["done"]!, "by": agent, "kind": "report", "text": r]) }
        return (out + (comments[task] ?? [])).sorted { ($0["at"] as? Double ?? 0) < ($1["at"] as? Double ?? 0) }
    }

    private func history(_ what: String, _ last: String, _ q: [String: String]) throws -> Any {
        switch what {
        case "":
            guard let (c, t) = find(q["key"] ?? "") else { return [Fields]() }
            return [outside(c, t)]
        case "history":
            let s = (q["q"] ?? "").lowercased(), before = q["before"].flatMap(Double.init) ?? .infinity
            func fits(_ t: Fields) -> Bool {
                (s.isEmpty || ["key", "title", "text", "result"].contains { (t[$0] as? String ?? "").lowercased().contains(s) }) && (q["project"].map { $0 == t["project"] as? String } ?? true)
            }
            let found = doneTasks().filter { fits($0) && $0["done"] as? Double ?? 0 < before }
            var a: Fields = ["tasks": q["after"] == nil ? found : [], "next": ""]
            if q["open"] != nil { a["open"] = openTasks().filter(fits) }
            return a
        case "days": return ["days": days(q["q"] ?? "")]
        case "names":
            return ["names": Dictionary((openTasks() + doneTasks()).compactMap { t in (t["key"] as? String).map { ($0, t["title"] as? String ?? "") } }, uniquingKeysWith: { a, _ in a }), "at": 0] as Fields
        case "stats": return stats(q["days"].flatMap(Int.init) ?? 0)
        case "usage": return usage(q)
        case "feed": return ["rows": q["after"] == nil ? feed() : [], "next": ""] as Fields
        default:
            guard let (c, _) = find(what) else { throw Refusal(status: 404, words: "No such task") }
            if last == "picture" { return try picture() }
            return try file(chats[c]?.row["project"] as? String ?? "", q["src"] ?? "")
        }
    }

    private static func day(_ ms: Double) -> String {
        let f = DateFormatter()
        f.locale = Locale(identifier: "en_US_POSIX")
        f.dateFormat = "yyyy-MM-dd"
        return f.string(from: Date(timeIntervalSince1970: ms / 1000 - 5 * 3600)) // a day is from 5:00
    }

    private func days(_ q: String) -> [Fields] {
        var by: [String: [String: Int]] = [:]
        for t in doneTasks() where q.isEmpty || (t["title"] as? String ?? "").lowercased().contains(q.lowercased()) { by[Self.day(t["done"] as! Double), default: [:]][t["project"] as! String, default: 0] += 1 }
        return by.keys.sorted().map { ["day": $0, "n": by[$0]!.values.reduce(0, +), "projects": by[$0]!] }
    }

    func feed() -> [Fields] {
        var out: [Fields] = []
        for t in openTasks() + doneTasks() {
            func row(_ kind: String, _ at: Any?, _ text: Any? = nil) {
                guard let at = at as? Double else { return }
                var r: Fields = ["id": "\(t["id"]!)-\(kind)", "at": at, "kind": kind, "chat": t["chat"]!, "project": t["project"]!, "task": t["id"]!, "key": t["key"]!, "title": t["title"]!]
                r["text"] = text
                out.append(r)
            }
            row("added", t["created"])
            row("started", t["began"])
            row("asked", t["asked"], t["question"])
            row("done", t["done"])
        }
        return out.sorted { ($0["at"] as! Double) > ($1["at"] as! Double) }
    }

    private func stats(_ within: Int) -> Fields {
        let from = within == 0 ? 0 : Self.ms(Double(within) * 1440), all = doneTasks().filter { $0["done"] as! Double > from }, n = all.count, minute = 60_000.0
        var weeks: [String: Int] = [:], projects: [String: Int] = [:]
        for t in all {
            projects[t["project"] as! String, default: 0] += 1
            let d = Date(timeIntervalSince1970: t["done"] as! Double / 1000)
            weeks[Self.day((Calendar.current.dateInterval(of: .weekOfYear, for: d)?.start ?? d).timeIntervalSince1970 * 1000 + 6 * 3_600_000), default: 0] += 1
        }
        let by = days(""), best = by.max { ($0["n"] as! Int) < ($1["n"] as! Int) }
        var s: Fields = ["since": Self.day(all.last?["done"] as? Double ?? Self.ms()), "done": n, "total": 96 * minute, "queue": 21 * minute, "work": 24 * minute, "low": 12 * minute, "high": 41 * minute,
                         "weeks": weeks.keys.sorted().map { ["week": $0, "n": weeks[$0]!, "total": 96 * minute] as Fields },
                         "parts": ["queue": 21 * minute, "work": 24 * minute, "merge": 3 * minute, "you": 38 * minute, "other": 10 * minute],
                         "agents": Double(n) * 26 * minute, "clock": Double(n) * 15 * minute, "most": 3, "asked": n / 5, "broke": n / 12, "reopened": n / 14,
                         "projects": projects.sorted { $0.value > $1.value }.map { ["name": $0.key, "n": $0.value, "work": 24 * minute] as Fields },
                         "models": [["name": "claude-opus-5-6", "n": n - n / 3, "work": 25 * minute] as Fields, ["name": "cx:gpt-6.2-sol", "n": n / 3, "work": 22 * minute]]]
        if let best { s["best_done"] = ["n": best["n"]!, "day": best["day"]!] }
        return s
    }

    private func usage(_ q: [String: String]) -> Fields {
        let by = q["by"] ?? "project"
        func row(_ name: String, _ total: Double) -> Fields {
            let v: [String: Double] = ["total": total, "input": total * 0.97, "output": total * 0.03, "read": total * 0.88, "write": total * 0.05, "reason": total * 0.01, "estimate": total / 1_400_000]
            return ["name": name, "n": 40, "values": v, "known": v.mapValues { _ in 40 }]
        }
        let of = ["project", "task", "model", "pool", "purpose", "chat"].filter { q[$0] != nil && $0 != by }
        let talk = q["task"] == "@none" // what belongs to no task
        let part = of.isEmpty ? 1.0 : talk ? 0.3 : 0.4, all = 42_000_000.0 * part
        let split: [(String, Double)] = switch by {
        case "project": [("bakery", 0.55), ("trail-app", 0.33), ("home-budget", 0.12)]
        case "model": [("claude-opus-5-6", 0.6), ("gpt-6.2-sol", 0.33), ("claude-haiku-5-5", 0.07)]
        case "pool": [("Claude", 0.67), ("Codex", 0.33)]
        case "task": (openTasks() + doneTasks()).prefix(5).enumerated().map { ($1["key"] as! String, [0.21, 0.175, 0.14, 0.105, 0.07][$0]) } + [("@none", 0.3)]
        case "purpose": talk ? [("chat", 1)] : [("task", 0.7), ("chat", 0.3)]
        default: [("example-bakery", 1)]
        }
        let mine = q[by].map { x in split.filter { $0.0 == x } } ?? split
        return ["since": Self.ms(60 * 24 * 30), "gap": false, "total": row("", all * mine.reduce(0) { $0 + $1.1 }), "rows": mine.map { row($0.0, all * $0.1) }, "more": false, "limits": windows()]
    }
}

extension Engine {
    /// As the computer names it.
    var word: String {
        switch self {
        case .claude: "claude"
        case .codex: "codex"
        case .openCode: "opencode"
        case .antigravity: "antigravity"
        }
    }
}
