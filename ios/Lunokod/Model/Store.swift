import Foundation
import Observation
import SwiftUI
import QuartzCore
import UIKit
import CryptoKit

/// One computer's state in the app (Computers has them all): the paired Mac, the live connection to it, the chat list and open chats.
/// The Mac pushes everything (list, snapshots, events) over the encrypted channel; this applies it.
@MainActor @Observable
final class AppStore {
    enum Connection: Equatable { case online, connecting, offline(Trouble) }

    private(set) var mac: PairedMac?
    var connection: Connection = .connecting
    var chats: [ChatSummary] = [] { didSet { countProjects(); syncProjectLinks() } }
    /// The topics (Topics.swift), the latest first, without the old ones; nil from a server that has none.
    var topics: [ChatSummary]?
    /// How many old ones only a search finds.
    var olderTopics = 0
    /// What goes by the clock, in all the projects (Schedules.swift).
    var schedules: [Schedule] = []
    /// Found by a search and maybe not in `topics`.
    @ObservationIgnored var foundTopics: [String: ChatSummary] = [:]
    /// The main screen shows the topics, not the projects: so until the app is closed, it opens on the projects.
    var showsTopics = false
    /// Every project's tasks (AllTasksView).
    var allTasks: [TaskRow] = [] { didSet { syncTaskNames() } }
    @ObservationIgnored var keptNames: KeptNames? // TaskNames.swift
    @ObservationIgnored var namesAsked: Task<Void, Never>?
    /// Written on the screen of all tasks, and not among them yet (NewTask.swift).
    var askedTasks: [AskedTask] = []
    /// The last thing that happened in any project; the rest is behind it (FeedView).
    var latest: FeedRow?
    /// What waits for you, from all the projects (Inbox.swift); nil from a server that has none.
    var inbox: InboxRows?
    /// Those of the questions, whose numbers are what's in them.
    @ObservationIgnored let questionPictures = ChatPictures()
    /// Answered here, and not taken off the list by the computer yet.
    var closedHere: Set<String> = []
    /// How many were done on each day (DoneHistory), as last counted.
    var taskDays: TaskDays?
    @ObservationIgnored private var taskDaysOf: Date?
    var listLoaded = false { didSet { countProjects(); if listLoaded, somethingSaid { Push.shared.enable(may: true) } } }
    /// The list as the Mac last sent it: `chats` has what was changed here meanwhile too. Changes go on top of it.
    @ObservationIgnored private var macList: (rev: Int, chats: SentRows<ChatSummary>, tasks: SentRows<TaskRow>, topics: SentRows<ChatSummary>?)?
    @ObservationIgnored private var listAgain: Task<Void, Never>?
    #if DEBUG
    @ObservationIgnored private var checking: (chats: SentRows<ChatSummary>, tasks: SentRows<TaskRow>, topics: SentRows<ChatSummary>?)?
    #endif
    var limits: Limits?
    var codexLimits: CodexLimits?
    /// The windows of all the subscriptions with the computer's forecast (backend/forecast.go); nil from a server before Dec 31. Read them by `windows(_:)`.
    var forecast: [UsageReport.Window]?
    var antigravityLimits: CodexLimits?
    /// Which agents the Mac has (Agents.swift); nil from a server from before it told.
    var agents: [AgentInfo]?
    @ObservationIgnored private var modelsRev: String?
    /// The mark of the projects' folders on the computer (backend/projects_watch.go); nil until the list on this connection says it.
    @ObservationIgnored private var projectsRev: String?
    /// Requests for the projects are numbered: an answer that comes after a later one's is dropped.
    @ObservationIgnored private var projectsAsked = 0
    @ObservationIgnored private var projectsShown = 0
    /// OpenCode Go's; nil without the subscription.
    var goLimits: CodexLimits?
    /// The settings on the Mac; nil from a server that doesn't have them yet.
    var settings: ServerSettings?
    var sleep: SleepState?
    /// The server's version and what it can do; nil until it has said.
    private(set) var server: ServerInfo?
    /// What new chats start on; nil from a server from before only Claude could be the default.
    var startsOn: StartsOn?
    /// Who could take over a chat or a task whose limit ran out; nil from a server where a chat at work can't go over.
    var moves: [Move]?
    /// What the user has gone over to before, so that it's explained once (SwitchSheet.swift). A server from before Dec 31 doesn't
    /// keep it: then it's once until the app is started anew.
    var switched = Switched()
    private var dictation: Bool?
    /// Changes on their way: a list sent before them would put the old value back for a moment.
    @ObservationIgnored private var settingsSaving = 0
    var projects: [Project] = [] { didSet { countProjects(); syncProjectLinks() } }
    /// Whether `projects` has come, or couldn't be got.
    @ObservationIgnored private(set) var projectsLoaded = false
    private(set) var projectsFailed = false
    /// How many projects there are (FewProjects.swift); until they've come, as it was the last time.
    var few: FewProjects?
    /// The models Claude Code offers on the Mac.
    var models: [ModelInfo] = []
    var commands: [String: [SlashCommand]] = [:]

    @ObservationIgnored private var conn: RelayConnection?
    @ObservationIgnored private var listenTask: Task<Void, Never>?
    @ObservationIgnored private var reconnectTask: Task<Void, Never>?
    @ObservationIgnored private var healthTask: Task<Void, Never>?
    /// The pause between two tries to connect, and how long the next one is.
    @ObservationIgnored private var pausing: Task<Void, Never>?
    @ObservationIgnored private var nextPause = 0.0
    private static let longestPause = 3.0
    @ObservationIgnored private var open: [String: WeakChat] = [:]
    @ObservationIgnored private var active = false
    /// The number of the connection all is subscribed on; nil while there's none, or it's being done.
    @ObservationIgnored private var subscribed: Int?
    /// The last connection that is known to be over.
    @ObservationIgnored private var over = 0
    /// What has to be asked for whole: the list, and these chats. They stay here until the computer has answered.
    @ObservationIgnored private var listWanted = false
    @ObservationIgnored private var wholeWanted: Set<String> = []
    /// Since when there's no connection, while the app is open.
    @ObservationIgnored private var lostAt: Date?
    /// Most losses pass by themselves in seconds (the server going over to a new version, another network): until then it's only "Connecting".
    private static let patience = 7.0
    /// The app has come back to the screen, and nothing is subscribed anew yet; when it left it.
    @ObservationIgnored private var isBack = false
    @ObservationIgnored private var leftAt: Date?

    /// How this computer is reached now, or was last.
    private(set) var way: Way?

    private struct WeakChat { weak var model: ChatModel? }

    init(mac: PairedMac?) {
        self.mac = mac
        few = FewProjects.saved(mac?.id)
    }

    // MARK: While another computer is on the screen

    /// What it last said of itself then; nil if it doesn't answer.
    private(set) var attention: Attention?
    /// Whether it has answered, or failed to, since the app started.
    private(set) var asked = false
    @ObservationIgnored private var asking = false
    /// The address for notifications it was last given since the app started.
    @ObservationIgnored private var pushSent: String?

    /// The same of the computer on the screen, from its list.
    var own: Attention {
        let live = chats.filter { $0.archived != true } + (topics ?? [])
        return Attention(waiting: live.filter { $0.waiting == true }.count + allTasks.filter { $0.todo.status == .needsYou }.count,
                         unread: live.filter { $0.unread == true && $0.waiting != true }.count,
                         working: live.filter { $0.status != "idle" && $0.waiting != true }.count)
    }

    func askAttention() async {
        guard !asking else { return }
        asking = true
        defer { asking = false }
        attach()
        do {
            let said = try await call("GET", "/api/version", timeout: 10)
            let a = try Coding.decoder.decode(Attention.self, from: said)
            if let mac, let v = try? Coding.decoder.decode(ServerInfo.self, from: said) { Direct.learn(v.direct, of: mac.id) }
            withAnimation(.snappy) { attention = a; asked = true }
            // The address may have changed since that computer was last on the screen, and its notifications would stop.
            if let t = Push.shared.token, pushSent != t + Language.shared.code { sendPushToken() }
        } catch {
            withAnimation(.snappy) { attention = nil; asked = true }
        }
    }

    /// Another computer comes on the screen: nothing is sent here any more, but the connection stays, what's on its way ends, and the list
    /// is kept for the way back.
    func stepAside() {
        pause()
        stopReconnecting()
        let chats = Array(open.keys)
        open = [:]
        wholeWanted = []
        subscribed = nil
        guard connection == .online else { return }
        Task {
            _ = try? await call("UNSUB", "/chats")
            for id in chats where !active { _ = try? await call("UNSUB", "/chats/\(id)") }
        }
    }

    // MARK: Lifecycle

    func start() {
        guard mac != nil else { return }
        attach()
        if !active { // back from the background: at once, not after the pause it was in, and what was wrong then may be over
            stopReconnecting()
            isBack = true
            if case .offline(let t) = connection, t != .removed { connection = .connecting }
        }
        active = true
        Outbox.shared.watch(self)
        reconnect()
        for id in open.keys where open[id]?.model != nil { markRead(id) } // back to a chat on the screen
        healthTask?.cancel()
        healthTask = Task { [weak self] in
            var n = 0
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(2))
                n += 1
                guard let self, self.active, self.connection == .online, let conn = self.conn else { continue }
                // An answer that has stopped in the middle: the agent thinks, or the way is dead.
                if self.open.values.contains(where: { $0.model?.state.busy == true }) { await conn.check(quiet: 4) }
                guard n % 7 == 0, self.connection == .online else { continue }
                // A request pings a connection that was quiet for a while; a dead one drops and reconnects.
                if let (status, data) = try? await conn.request("GET", "/api/version", body: nil, timeout: 8), status == 200 { self.learn(version: data) }
                await conn.tryDirect()
            }
        }
    }

    /// Another network: what's open may be dead without a word, and a pause for the old one's sake is over.
    func networkChanged() {
        guard active, let conn else { return }
        nextPause = 0
        pausing?.cancel()
        Task {
            await conn.back()
            await conn.check()
            tryDirect()
        }
    }

    /// Over to the direct way, if it's there now.
    func tryDirect() {
        guard active, connection == .online, let conn else { return }
        Task { await conn.tryDirect(soon: true) }
    }

    private func learn(version data: Data) {
        guard let v = try? Coding.decoder.decode(ServerInfo.self, from: data) else { return }
        if let mac, Direct.learn(v.direct, of: mac.id) { tryDirect() }
        guard v != server else { return }
        withAnimation(.snappy) { server = v }
        if listLoaded { loadTaskNames() } // the first time the list is here before it's known that the computer tells them
    }

    private func attach() {
        guard let mac, conn == nil else { return }
        let c = RelayConnection.shared(for: mac)
        conn = c
        listenTask = Task { [weak self] in
            for await ev in c.events {
                guard let self else { return }
                switch ev {
                case .push(let data): self.handlePush(data)
                case .lost(let number):
                    self.ended(number)
                    if self.connection == .online { self.connection = .connecting }
                    if self.active { self.reconnect() }
                case .on(let way, let moved, let number):
                    self.ended(number - 1)
                    if self.way != way { withAnimation(.snappy) { self.way = way } }
                    if moved, self.active { self.reconnect() } // only subscribes anew: what was missed in between comes
                }
            }
        }
    }

    /// While `reconnect` is at work it learns of it from here: nothing else would begin it anew.
    private func ended(_ number: Int) {
        over = max(over, number)
        if let s = subscribed, s <= over { subscribed = nil }
    }

    func pause() {
        if active { leftAt = .now }
        active = false
        healthTask?.cancel()
    }

    /// Subscribes again (list and open chats), retrying until it works while the app is active.
    func reconnect() {
        guard reconnectTask == nil else { return }
        if lostAt == nil { lostAt = .now }
        let back = isBack, only = connection == .online // nothing was lost: back from the notification centre, or over to the other way
        isBack = false
        reconnectTask = Task { [weak self] in
            self?.nextPause = 0
            var tries = 1
            if back { await self?.conn?.back() }
            while let self, self.active, !Task.isCancelled {
                do {
                    try await self.subscribeAll()
                    guard !Task.isCancelled else { return }
                    // From here to the end nothing comes in between: a loss after this begins a new one.
                    guard self.subscribed != nil else { throw RelayConnection.RelayError.connectionLost }
                    self.tellFresh(back, only, tries)
                    self.lostAt = nil
                    withAnimation(.snappy) { self.connection = .online }
                    ShareInbox.shared.start()
                    Outbox.shared.goOn(by: self)
                    break
                } catch {
                    guard !Task.isCancelled else { return } // another connection by now
                    tries += 1
                    let trouble = Trouble(error)
                    if trouble == .removed || trouble == .oldApp || Date.now.timeIntervalSince(self.lostAt ?? .now) >= Self.patience {
                        withAnimation(.snappy) { self.connection = .offline(trouble) } // stays while it goes on trying
                    }
                    if trouble == .removed { break }
                    // The first time at once if it only broke: back from the background the old one is often dead.
                    if self.nextPause == 0, trouble != .silent { self.nextPause = 0.5 }
                    let pause = self.nextPause
                    self.nextPause = min(max(pause * 2, 0.5), Self.longestPause)
                    let t = Task { _ = try? await Task.sleep(for: .seconds(pause)) }
                    self.pausing = t
                    await t.value
                }
            }
            guard !Task.isCancelled else { return }
            self?.reconnectTask = nil
        }
    }

    /// How long it took from the loss, or from the app's return, till the list and the open chats were asked for anew and answered: by these lines
    /// real returns are measured (docs/bad-network.md, Measured).
    private func tellFresh(_ back: Bool, _ only: Bool, _ tries: Int) {
        let took = Date.now.timeIntervalSince(lostAt ?? .now), chats = open.count
        let away = back ? leftAt.map { Int(Date.now.timeIntervalSince($0)) } : nil
        let what: LogWords = back ? away.map { "back after \($0) s" } ?? "started" : only ? "asked anew" : "connection again"
        Log.add("\(what): on in \(took, "%.2f") s, tries \(tries), chats open \(chats), \(ours: way?.rawValue ?? "no way")")
    }

    private func stopReconnecting() {
        reconnectTask?.cancel()
        pausing?.cancel()
        reconnectTask = nil
        lostAt = nil
    }

    /// All of it on one connection: broken in the middle, it begins anew, or the list would stand still on one that only has the chat.
    private func subscribeAll() async throws {
        guard let conn else { throw RelayConnection.RelayError.notPaired }
        subscribed = nil
        let on = try await conn.connectIfNeeded()
        try Task.checkCancellation()
        projectsRev = nil // they're loaded below anyway
        try await subscribeList(on)
        registerPush()
        Task { _ = try? await call("POST", "/api/device", body: ["kind": Device.kind, "can": AppVersion.can]) }
        var done: Set<String> = []
        while true { // one may be opened, or something asked for whole, meanwhile
            try Task.checkCancellation()
            open = open.filter { $0.value.model != nil }
            if listWanted { try await subscribeList(on) }
            else if let id = open.keys.first(where: { !done.contains($0) || wholeWanted.contains($0) }) {
                done.insert(id)
                // A chat the computer refuses, deleted meanwhile say, doesn't hold up the rest.
                do { try await subscribe(id, on) } catch let e as StoreError { Log.add("chat \(id: id): \(e.localizedDescription)") }
            } else { break }
        }
        subscribed = on > over ? on : nil
        Task { if let d = try? await call("GET", "/api/version") { learn(version: d) } }
        Task { await loadProjects() }
        Task { await loadModels() }
    }

    private func subscribeList(_ on: Int) async throws {
        listWanted = false
        do { try await call("SUB", "/chats", body: ["changes": true], timeout: 15, on: on) } catch { listWanted = true; throw error }
    }

    private func subscribe(_ id: String, _ on: Int) async throws {
        let whole = wholeWanted.remove(id) != nil
        let after = whole ? 0 : open[id]?.model?.seq ?? 0
        do { try await call("SUB", "/chats/\(id)", body: ["after": after, "changes": true], timeout: 15, on: on) } catch {
            if whole, error is RelayConnection.RelayError { wholeWanted.insert(id) }
            throw error
        }
    }

    /// One subscription alone has failed. A connection that broke says so itself (`ended`); one that's there and didn't answer: all of it anew.
    private func failed(_ error: Error, _ on: Int) {
        if error is RelayConnection.RelayError, active, subscribed == on { reconnect() }
    }

    // MARK: Push notifications

    /// Gives the Mac this phone's push token (on every connect; the Mac keeps it per phone).
    private func registerPush() {
        guard !isExample else { return }
        let push = Push.shared
        push.onToken = { _ in Computers.shared.current.sendPushToken() } // the others get it when they're next asked
        Push.keepKeys()
        push.enable(may: somethingSaid)
        sendPushToken()
    }

    func sendPushToken() {
        if isExample { Task { _ = try? await call("POST", "/api/push", body: ["lang": Language.shared.code]) }; return } // it speaks the app's language
        guard let token = Push.shared.token else { return }
        let lang = Language.shared.code
        Task {
            guard (try? await call("POST", "/api/push", body: ["kind": "apple", "token": token, "env": Push.env, "lang": lang])) != nil else { return }
            pushSent = token + lang
        }
    }

    // MARK: Requests

    /// Uploads a file for a message; its reference for it, with the key.
    func upload(_ file: FileAttachment) async throws -> [String: Any] {
        if isExample { return ["name": file.name, "size": file.data.count] } // it stays here
        return try await Upload.put(file) { try await self.call("POST", $0, body: $1, timeout: 20) }
    }

    @discardableResult
    func call(_ method: String, _ path: String, body: [String: Any]? = nil, timeout: TimeInterval = 20, on: Int? = nil) async throws -> Data {
        guard let conn else { throw RelayConnection.RelayError.notPaired }
        let data = try body.map { try JSONSerialization.data(withJSONObject: $0) }
        let (status, resp) = try await conn.request(method, path, body: data, timeout: timeout, on: on)
        guard (200..<300).contains(status) else {
            let said = try? JSONSerialization.jsonObject(with: resp) as? [String: Any]
            let msg = said?["error"] as? String, code = said?["code"] as? String
            // A server from before Dec 31 gives no codes: by the words it always used.
            if code == "unknown_call" || code == nil && msg?.hasPrefix("no such call: ") == true { throw StoreError.oldComputer(Update.cannot(server)) }
            if let code, let msg, path.hasPrefix("/api/hearing") || path.hasSuffix("/takeback") { throw StoreError.coded(code, ServerText.show(msg)) } // Dictation goes by the code
            throw StoreError.server(msg.map(ServerText.show) ?? trc("Something went wrong on the Mac (\(status)).", "На Маке что-то пошло не так (\(status))."))
        }
        return resp
    }

    enum StoreError: LocalizedError {
        case server(String)
        /// Its server is from before this call. The text says to update it, and how.
        case oldComputer(String)
        /// With the server's word for what's wrong (docs/protocol.md, Errors), where the app does something about it.
        case coded(String, String)
        var errorDescription: String? {
            switch self { case .server(let s), .oldComputer(let s), .coded(_, let s): s }
        }
    }

    func loadProjects() async {
        projectsAsked += 1
        let n = projectsAsked
        guard let data = try? await call("GET", "/api/projects"),
              let ps = try? Coding.decoder.rows(Project.self, from: data) else { projectsFailed = true; return }
        guard n > projectsShown else { return }
        projectsShown = n
        projectsLoaded = true
        projectsFailed = false
        withAnimation(few == nil ? nil : .snappy) { projects = ps }
        ShareInbox.shared.learn(self)
    }

    /// Has the Mac ask every agent anew. What it finds comes with the list too.
    func refreshAgents() async {
        guard let data = try? await call("POST", "/api/agents", timeout: 60),
              let a = try? Coding.decoder.rows(AgentInfo.self, from: data) else { return }
        agents = a
    }

    /// Another Mac's plans aren't this one's.
    private func forgetLimits() {
        limits = nil; forecast = nil; codexLimits = nil; goLimits = nil; antigravityLimits = nil; agents = nil
    }

    func loadModels() async {
        guard let data = try? await call("GET", "/api/models"),
              let ms = try? Coding.decoder.rows(ModelInfo.self, from: data), !ms.isEmpty else { return }
        models = ms
    }

    func loadCommands(project: String) async {
        guard commands[project] == nil,
              let data = try? await call("GET", "/api/commands?project=" + (project.addingPercentEncoding(withAllowedCharacters: .urlQueryAllowed) ?? "")),
              let cs = try? Coding.decoder.rows(SlashCommand.self, from: data) else { return }
        commands[project] = cs
    }

    // MARK: Chats

    /// The model for a chat, subscribed while someone holds it.
    func chat(_ id: String, borrowed: Bool = false) -> ChatModel {
        if let m = open[id]?.model {
            if m.borrowed, !borrowed { m.borrowed = false; m.showUnsent(); markRead(id) }
            return m
        }
        let m = ChatModel(id: id, store: self)
        m.borrowed = borrowed
        if let s = row(id) {
            m.meta = ChatMeta(id: id, project: s.project, title: s.title, model: s.model, engineName: s.engineName, effort: s.effort, modelId: s.modelId, auto: s.auto, topicOf: s.topicOf)
        }
        open[id] = WeakChat(model: m)
        if !borrowed { m.showUnsent() }
        askWhole(id)
        markRead(id)
        return m
    }

    /// The model of a chat that's open.
    func model(_ id: String) -> ChatModel? { open[id]?.model }

    /// The chat whole, and then what changes in it. While there's no connection it waits for `subscribeAll`.
    func askWhole(_ id: String) {
        wholeWanted.insert(id)
        guard let on = subscribed else { return }
        Task { do { try await subscribe(id, on) } catch { failed(error, on) } }
    }

    /// Another project's chat, for a page of its task: what's unread in it stays so. True if it wasn't
    /// open yet, and is to be closed with the page.
    func borrow(_ id: String) -> (ChatModel, Bool) {
        let new = open[id]?.model == nil
        return (chat(id, borrowed: true), new)
    }

    /// A task by its key, of any project and age, and its project's chat; nil if there's none.
    func findTask(_ key: String) async throws -> (todo: Todo, chat: String?)? {
        struct Found: Decodable {
            let todo: Todo
            let project: String
            let chat: String?
            enum Keys: String, CodingKey { case project, chat }
            init(from d: Decoder) throws {
                todo = try Todo(from: d)
                let c = try d.container(keyedBy: Keys.self)
                project = try c.decode(String.self, forKey: .project)
                chat = try c.decodeIfPresent(String.self, forKey: .chat)
            }
        }
        let data = try await call("GET", "/api/tasks?key=\(key)")
        guard let f = try Coding.decoder.decode([Found].self, from: data).first else { return nil }
        // A server from before task links doesn't name the chat.
        return (f.todo, f.chat ?? chats.first { $0.project == f.project }?.id)
    }

    /// Tasks the Mac said there are (`lookUpTasks`), by key.
    private var foundTasks: Set<String> = []

    /// Whether the app knows a task by this key, of any project.
    func knowsTask(_ key: String) -> Bool {
        foundTasks.contains(key) || allTasks.contains { $0.todo.key == key }
    }

    /// Asks the Mac about those of these keys the app doesn't know. One that isn't there is asked about again
    /// next time: it may have been added since.
    func lookUpTasks(_ keys: Set<String>) async {
        for k in keys where !knowsTask(k) {
            if (try? await findTask(k)) != nil { foundTasks.insert(k) }
        }
    }

    /// How many tasks were done on each day, all of them, by this device's time zone; `q`: only those a search finds.
    func loadTaskDays(_ q: String = "") async throws -> TaskDays {
        try await history("days", ["tz": TimeZone.current.identifier, "q": q])
    }

    /// The days for the small charts (LatelyBars), once a day: in between only today changes, and that the list tells.
    func refreshTaskDays(for day: Date) async {
        guard connection == .online, taskDays == nil || taskDaysOf != day else { return }
        if let d = try? await loadTaskDays() { (taskDays, taskDaysOf) = (d, day) }
    }

    /// A page of the finished tasks, the latest first (DoneHistory).
    func loadHistory(_ a: DoneTasks.Ask, after: String = "") async throws -> DoneList.Page {
        try await history("history", ["q": a.q, "open": a.open && !a.q.isEmpty ? "1" : "", "project": a.project ?? "", "after": after,
                                      "before": a.before.map { String(Int($0.timeIntervalSince1970 * 1000)) } ?? ""])
    }

    /// A page of what happened, the latest first (FeedView).
    func loadFeed(after: String = "") async throws -> FeedList.Page { try await history("feed", ["after": after]) }

    /// How the tasks finished in the last days went, 0 for all of them (DoneStats).
    func loadTaskStats(days: Int) async throws -> TaskStats {
        try await history("stats", ["tz": TimeZone.current.identifier, "days": "\(days)", "week": "\(Calendar.current.firstWeekday - 1)"])
    }

    func loadUsage(_ args: [String: String]) async throws -> UsageReport {
        try await history("usage", args)
    }

    private func history<T: Decodable>(_ what: String, _ args: [String: String]) async throws -> T {
        let query = args.filter { !$0.value.isEmpty }.map { "\($0.key)=\($0.value.addingPercentEncoding(withAllowedCharacters: .alphanumerics) ?? "")" }
        return try Coding.decoder.decode(T.self, from: try await call("GET", "/api/tasks/\(what)?" + query.joined(separator: "&")))
    }

    /// Tells the Mac the chat was read: it's on the screen, the app in front. The list's mark
    /// goes at once here, without waiting for the Mac's list.
    func markRead(_ id: String) {
        guard active, let m = open[id]?.model, !m.borrowed else { return }
        askedTasks.removeAll { $0.chat == id && $0.state == .answered }
        if let i = chats.firstIndex(where: { $0.id == id }), chats[i].unread == true { chats[i].unread = false }
        if let i = topics?.firstIndex(where: { $0.id == id }), topics?[i].unread == true { topics?[i].unread = false }
        Task { try? await call("POST", "/api/chats/\(id)/read") }
    }

    func close(_ id: String) {
        guard open[id] != nil else { return }
        open[id] = nil
        Task { try? await call("UNSUB", "/chats/\(id)") }
    }

    /// Starts a chat in a project with its first message; returns its id.
    func createChat(project: String, text: String, images: [Attachment], model: String?) async throws -> String {
        var body: [String: Any] = ["project": project, "text": text, "client_id": UUID().uuidString,
                                   "images": images.map(\.json)]
        if let model { body["model"] = model }
        let data = try await call("POST", "/api/chats", body: body, timeout: 40)
        let s = try Coding.decoder.decode(ChatSummary.self, from: data)
        if !chats.contains(where: { $0.id == s.id }) { chats.insert(s, at: 0) }
        Haptics.send()
        return s.id
    }

    /// Begins a topic with its first message.
    func createTopic(_ body: [String: Any], timeout: TimeInterval) async throws -> ChatSummary {
        let s = try Coding.decoder.decode(ChatSummary.self, from: try await call("POST", "/api/topics", body: body, timeout: timeout))
        if topics?.contains(where: { $0.id == s.id }) == false { topics?.insert(s, at: 0) }
        return s
    }

    /// All the topics it finds, the old ones too, by their titles and what was said in them.
    func findTopics(_ q: String) async throws -> [ChatSummary] {
        let data = try await call("GET", "/api/topics?q=" + (q.addingPercentEncoding(withAllowedCharacters: .alphanumerics) ?? ""))
        let found = try Coding.decoder.rows(ChatSummary.self, from: data)
        for t in found { foundTopics[t.id] = t }
        return found
    }

    /// Deletes the chat, and moves its folder to the Mac's Trash (archive.go); nil, or what went wrong.
    func delete(_ id: String) async -> String? {
        do {
            _ = try await call("DELETE", "/api/chats/\(id)?trash=1", timeout: 60)
            Outbox.shared.forget(chat: id)
            chats.removeAll { $0.id == id }
            topics?.removeAll { $0.id == id }
            foundTopics[id] = nil
            Haptics.done()
            return nil
        } catch {
            return error.localizedDescription
        }
    }

    /// Archives the chat (out of the main list, under "Archived") or brings it back.
    func archive(_ id: String, _ archived: Bool) async -> String? {
        do {
            _ = try await call("POST", "/api/chats/\(id)/archive", body: ["archived": archived])
            if let i = chats.firstIndex(where: { $0.id == id }) { chats[i].archived = archived }
            Haptics.tap()
            return nil
        } catch {
            return error.localizedDescription
        }
    }

    /// Pins a chat (it stays in Recent however old) or unpins it.
    func pin(_ id: String, _ pinned: Bool) async -> String? {
        do {
            _ = try await call("POST", "/api/chats/\(id)/pin", body: ["pinned": pinned])
            if let i = chats.firstIndex(where: { $0.id == id }) {
                chats[i].pinned = pinned
                if pinned { chats[i].archived = false }
            }
            Haptics.tap()
            return nil
        } catch {
            return error.localizedDescription
        }
    }

    // MARK: Projects (projects.go): the same for a folder with no chat

    /// Projects' repositories as last heard (Around.swift).
    var around: [String: ProjectRepos] = [:]

    func projectPath(_ name: String) -> String {
        "/api/projects/" + (name.addingPercentEncoding(withAllowedCharacters: .urlPathAllowed) ?? name)
    }

    private func projectCall(_ method: String, _ name: String, _ tail: String = "", body: [String: Any]? = nil, timeout: Double = 20) async -> String? {
        do {
            _ = try await call(method, projectPath(name) + tail, body: body, timeout: timeout)
            await loadProjects()
            return nil
        } catch {
            return error.localizedDescription
        }
    }

    func pinProject(_ name: String, _ pinned: Bool) async -> String? {
        if let i = projects.firstIndex(where: { $0.name == name }) {
            withAnimation(.snappy) {
                projects[i].pinned = pinned
                if pinned { projects[i].archived = false }
            }
        }
        Haptics.tap()
        return await projectCall("POST", name, "/pin", body: ["pinned": pinned])
    }

    func archiveProject(_ name: String, _ archived: Bool) async -> String? {
        if let i = projects.firstIndex(where: { $0.name == name }) {
            withAnimation(.snappy) {
                projects[i].archived = archived
                if archived { projects[i].pinned = false }
            }
        }
        Haptics.tap()
        return await projectCall("POST", name, "/archive", body: ["archived": archived])
    }

    func renameProject(_ name: String, to new: String) async -> String? {
        await projectCall("POST", name, "/rename", body: ["name": new], timeout: 40)
    }

    func deleteProject(_ name: String) async -> String? {
        let e = await projectCall("DELETE", name, timeout: 60)
        if e == nil { Haptics.done() }
        return e
    }

    /// Asks the Mac to describe the project again; the new description, or what went wrong.
    func describeProject(_ name: String) async -> Result<String, Error> {
        if let no = await Consent.shared.stops(.claude) { return .failure(NoConsent(errorDescription: no)) }
        do {
            let data = try await call("POST", projectPath(name) + "/describe", timeout: 150)
            let d = (try? JSONSerialization.jsonObject(with: data) as? [String: String])?["description"] ?? ""
            if let i = projects.firstIndex(where: { $0.name == name }) { projects[i].description = d }
            return .success(d)
        } catch {
            return .failure(error)
        }
    }

    func projectFolder(_ name: String) async -> FolderInfo? {
        guard let data = try? await call("GET", projectPath(name) + "/folder", timeout: 30) else { return nil }
        return try? JSONDecoder().decode(FolderInfo.self, from: data)
    }

    /// The chat's folder: what deleting it would move to the Trash.
    func folder(_ id: String) async -> FolderInfo? {
        guard let data = try? await call("GET", "/api/chats/\(id)/folder", timeout: 30) else { return nil }
        return try? JSONDecoder().decode(FolderInfo.self, from: data)
    }

    /// A file the server has put in the relay's store, encrypted: fetched, saved in a temporary folder of its own and deleted there.
    func passedFile(_ path: String) async throws -> URL {
        do { return try await passedOnce(path) } catch let e as URLError where e.code != .cancelled { return try await passedOnce(path) }
    }

    private func passedOnce(_ path: String) async throws -> URL {
        let d = try await call("GET", path, timeout: 300)
        let said = try JSONSerialization.jsonObject(with: d) as? [String: Any]
        if isExample, let data = (said?["example"] as? String).flatMap({ Data(base64Encoded: $0) }) { return try Self.save(data, said?["name"] as? String ?? "") }
        guard let ref = said,
              let url = (ref["url"] as? String).flatMap(URL.init(string:)),
              let token = ref["token"] as? String,
              let key = (ref["key"] as? String).flatMap({ Data(base64Encoded: $0) }),
              let name = ref["name"] as? String else { throw AppStore.StoreError.server(trc("The Mac sent no file", "Мак не прислал файл")) }
        var req = URLRequest(url: url, timeoutInterval: 300)
        req.setValue("Bearer " + token, forHTTPHeaderField: "Authorization")
        let (sealed, resp) = try await URLSession.shared.data(for: req)
        guard (resp as? HTTPURLResponse)?.statusCode == 200 else { throw AppStore.StoreError.server(tr("Couldn't get the file", "Не удалось получить файл")) }
        if let del = ref["del_token"] as? String {
            var r = URLRequest(url: url)
            r.httpMethod = "DELETE"
            r.setValue("Bearer " + del, forHTTPHeaderField: "Authorization")
            Task.detached { _ = try? await URLSession.shared.data(for: r) }
        }
        let plain = try ChaChaPoly.open(ChaChaPoly.SealedBox(combined: sealed), using: SymmetricKey(data: key))
        return try Self.save(plain, name)
    }

    private static func save(_ plain: Data, _ name: String) throws -> URL {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent("files/" + UUID().uuidString)
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        let safe = name.replacingOccurrences(of: "/", with: "-")
        let out = dir.appendingPathComponent(safe.isEmpty ? "file" : safe)
        try plain.write(to: out)
        return out
    }

    // MARK: Settings (settings.go)

    /// Changes one setting, here at once and on the Mac; put back if the Mac doesn't take it. `sent`: what goes there, if only a part of it.
    func set<T: Equatable>(_ key: WritableKeyPath<ServerSettings, T>, _ name: ServerSettings.CodingKeys, _ value: T, sent: Any? = nil) async -> String? {
        guard let old = settings?[keyPath: key], old != value else { return nil }
        settings?[keyPath: key] = value
        settingsSaving += 1
        defer { settingsSaving -= 1 }
        do {
            let data = try await call("PATCH", "/api/settings", body: [name.rawValue: sent ?? value])
            if settingsSaving == 1, let s = try? JSONDecoder().decode(ServerSettings.self, from: data) { settings = s }
            return nil
        } catch {
            settings?[keyPath: key] = old
            askList() // what another device set meanwhile was passed over
            return error.localizedDescription
        }
    }

    /// The model of new chats and its level, together.
    func setStart(_ p: ModelPick) async -> String? {
        let old = settings
        settings?.model = p.model
        settings?.effort = p.effort
        settingsSaving += 1
        defer { settingsSaving -= 1 }
        do {
            let data = try await call("PATCH", "/api/settings", body: ["model": p.model, "effort": p.effort])
            if settingsSaving == 1, let s = try? JSONDecoder().decode(ServerSettings.self, from: data) { settings = s }
            return nil
        } catch {
            if let old { settings?.model = old.model; settings?.effort = old.effort }
            askList()
            return error.localizedDescription
        }
    }

    // MARK: Pairing

    /// `asked`: the user has said yes to this very link, with another key or server and all.
    func pair(_ link: PairLink, asked: Bool = false) async throws {
        if !asked, link.differs, !(await LinkOpened.sure(link)) { throw CancellationError() }
        #if targetEnvironment(macCatalyst)
        // UIDevice says "iPad" here; the host name is the Mac's ("Vlads-MacBook-Pro.local"). Not ProcessInfo's hostName: it asks the
        // network, and the window stood still for half a minute.
        var host = [CChar](repeating: 0, count: 256)
        gethostname(&host, 255)
        let name = String(cString: host).replacingOccurrences(of: ".local", with: "")
        #else
        #if DEBUG
        let name = UserDefaults.standard.string(forKey: "phoneName") ?? UIDevice.current.name // the film's (docs/film.md)
        #else
        let name = UIDevice.current.name
        #endif
        #endif
        let m = try await RelayConnection.pair(link, phoneName: name)
        #if targetEnvironment(macCatalyst)
        if ThisMac.id == nil || ThisMac.id == m.id { ThisMac.forgotten = false }
        #endif
        Computers.shared.paired(m)
    }

    /// Tied again: another connection, and everything anew.
    func reattach(_ m: PairedMac) {
        conn = nil
        listenTask?.cancel()
        stopReconnecting()
        connection = .connecting
        mac = m
        projectsLoaded = false
        chats = []
        (topics, olderTopics, foundTopics, showsTopics) = (nil, 0, [:], false)
        macList = nil
        taskDays = nil
        latest = nil
        (inbox, closedHere) = (nil, [])
        foundTasks = []
        schedules = []
        settings = nil
        sleep = nil
        switched = Switched()
        forgetLimits()
        listLoaded = false
        attention = nil
        pushSent = nil
        way = nil
    }

    /// Takes this device off the computer's list and lets the connection go (`Computers.forget`).
    func leave() {
        guard let mac else { return }
        pause()
        stopReconnecting()
        listenTask?.cancel()
        let c = conn ?? RelayConnection.shared(for: mac)
        let raw = Keychain.get(mac.keyAccount)
        conn = nil
        Task { // before it's dropped: else the computer keeps this device on its list
            await c.keep(raw) // the keychain's is gone by then
            _ = try? await c.request("POST", "/api/unpair", body: nil, timeout: 5)
            RelayConnection.drop(mac.id, c)
        }
    }

    // MARK: Dictation

    /// Speech can be recognized on the computer (backend: canDictate). Nobody asks now, every device recognizes by itself; it belongs to
    /// the way through the computer (Dictation). Kept between launches; a computer that hasn't said, or an older server, has it.
    var canDictate: Bool { dictation ?? !UserDefaults.standard.bool(forKey: noDictationKey) }
    private var noDictationKey: String { "noDictation.\(mac?.id ?? "")" }

    private func learn(dictation can: Bool) {
        guard can != dictation else { return }
        withAnimation(listLoaded ? .snappy : nil) { dictation = can }
        UserDefaults.standard.set(!can, forKey: noDictationKey)
    }

    // MARK: Pushes

    private func handlePush(_ data: Data) {
        guard let h = try? Coding.decoder.decode(PushHeader.self, from: data) else { return }
        switch h.t {
        case "list":
            guard let l = try? Coding.decoder.decode(ListPush.self, from: data) else {
                Log.add("list: can't decode"); return
            }
            #if DEBUG
            if let was = checking { // -demoCheckList: what came as changes against the whole
                checking = nil
                Log.add("list check: \(ours: was.chats == l.chats && was.tasks == (l.tasks ?? SentRows()) && was.topics == l.topics ? "same" : "APART"), \(l.chats.all.count) chats, \(l.tasks?.all.count ?? 0) tasks")
            }
            #endif
            macList = (l.rev ?? 0, l.chats, l.tasks ?? SentRows(), l.topics)
            show(chats: l.chats.rows, tasks: l.tasks?.rows ?? [])
            show(topics: l.topics?.rows, older: l.olderTopics)
            forecast = l.forecast
            show(limits: l.limits, codex: l.codex, antigravity: l.antigravity, models: l.models)
            if let s = l.system { Computer.shared.learn(s, of: mac) }
            if l.agents != agents { withAnimation(listLoaded ? .snappy : nil) { agents = l.agents } }
            show(go: l.go)
            if l.start != startsOn { startsOn = l.start }
            if l.moves != moves { moves = l.moves }
            if let s = l.switched, s != switched { switched = s }
            learn(dictation: l.dictation ?? true)
            if l.feed != latest { latest = l.feed }
            if (l.schedules ?? []) != schedules { schedules = l.schedules ?? [] }
            show(inbox: l.inbox)
            show(folders: l.projects)
            if settingsSaving == 0, l.settings != settings { settings = l.settings }
            if l.sleep != sleep { sleep = l.sleep }
            listLoaded = true
            loadTaskNames()
            #if DEBUG
            Marks.shown("list")
            #endif
        case "list+":
            let l = try? Coding.decoder.decode(ListChange.self, from: data)
            // One of a subscription since replaced: the list that came after has it.
            if let l, let m = macList, l.from < m.rev { return }
            guard let l, let m = macList, l.from == m.rev,
                  let cs = l.chats.map({ $0.applied(to: m.chats) }) ?? m.chats,
                  let ts = l.tasks.map({ $0.applied(to: m.tasks) }) ?? m.tasks,
                  let tops = l.topics.map({ $0.applied(to: m.topics ?? SentRows()) }) ?? .some(m.topics ?? SentRows()) else {
                Log.add("list: a change doesn't fit; asking for all of it")
                askList()
                return
            }
            macList = (l.rev, cs, ts, m.topics == nil ? nil : tops)
            #if DEBUG
            if UserDefaults.standard.bool(forKey: "demoCheckList") {
                Log.add("list: \(l.chats?.set?.count ?? 0) chats and \(l.tasks?.set?.count ?? 0) tasks changed, \(data.count) bytes")
                Task {
                    try? await Task.sleep(for: .seconds(1.5)) // nothing newer by then
                    if macList?.rev == l.rev { checking = (cs, ts, m.topics == nil ? nil : tops); askList() }
                }
            }
            #endif
            show(chats: cs.rows, tasks: ts.rows)
            if somethingSaid { Push.shared.enable(may: true) } // the first message has gone
            show(topics: macList?.topics?.rows, older: l.rest.olderTopics ?? olderTopics)
            let r = l.rest
            if let f = r.forecast { forecast = f }
            show(limits: r.limits, codex: r.codex, antigravity: r.antigravity, models: r.models)
            if let a = r.agents, a != agents { withAnimation(.snappy) { agents = a } }
            if let go = r.go { show(go: go) }
            if let s = r.start, s != startsOn { startsOn = s }
            if let m = r.moves, m != moves { moves = m }
            if let s = r.switched, s != switched { switched = s }
            if let d = r.dictation { learn(dictation: d) }
            if let f = r.feed { withAnimation(.snappy) { latest = f } }
            if let s = r.schedules, s != schedules { withAnimation(.snappy) { schedules = s } }
            show(inbox: r.inbox)
            show(folders: r.projects)
            if settingsSaving == 0, let s = r.settings, s != settings { settings = s }
            if let s = r.sleep, s != sleep { sleep = s }
        case "snap":
            do {
                #if DEBUG
                let began = CACurrentMediaTime()
                defer { Marks.shown("chat", from: began); Marks.shown("chat since the start") }
                #endif
                let s = try Coding.decoder.decode(SnapPush.self, from: data)
                open[s.chat]?.model?.apply(s)
            } catch {
                Log.add("snapshot: \(error)")
            }
        case "evs":
            guard let e = try? Coding.decoder.decode(EventsPush.self, from: data) else {
                Log.add("events: can't decode"); return
            }
            open[e.chat]?.model?.apply(e.events)
        default:
            break
        }
    }

    /// The whole list again.
    func askList() {
        guard let on = subscribed else { listWanted = true; return } // with the rest, by `subscribeAll`
        guard listAgain == nil else { return }
        listAgain = Task {
            do { try await subscribeList(on) } catch { failed(error, on) }
            listAgain = nil
        }
    }

    private func show(chats cs: [ChatSummary], tasks: [TaskRow]) {
        // The projects again when a chat came, went, moved or was pinned or archived.
        let shape = { (cs: [ChatSummary]) in cs.map { "\($0.id) \($0.project) \($0.pinned == true) \($0.archived == true)" }.sorted() }
        let reload = shape(cs) != shape(chats) || projects.isEmpty
        if cs != chats || tasks != allTasks {
            lookForDone(tasks)
            #if DEBUG
            Frames.note("list came")
            #endif
            withAnimation(.snappy) { chats = cs; allTasks = tasks; followAsked() }
        }
        if reload { Task { await loadProjects() } }
    }

    private func show(topics ts: [ChatSummary]?, older: Int?) {
        if ts != topics || older ?? 0 != olderTopics { withAnimation(listLoaded ? .snappy : nil) { topics = ts; olderTopics = older ?? 0 } }
        learnTopics()
    }

    private func show(limits l: Limits?, codex: CodexLimits?, antigravity: CodexLimits?, models m: String?) {
        if let l { limits = l }
        if let codex { codexLimits = codex }
        if let antigravity { antigravityLimits = antigravity }
        // A plan bought or ended on the Mac: other models. The first word of it goes with the list just loaded.
        if let m, m != modelsRev {
            if modelsRev != nil { Task { await loadModels() } }
            modelsRev = m
        }
    }

    /// A folder came, went or was renamed on the computer. The first word of it goes with the projects just loaded.
    private func show(folders rev: String?) {
        guard let rev, !rev.isEmpty, rev != projectsRev else { return }
        if projectsRev != nil { Task { await loadProjects() } }
        projectsRev = rev
    }

    /// Bought or ended: its models come into the menu or leave it.
    private func show(go: CodexLimits?) {
        let had = goLimits != nil
        goLimits = go
        if had != (go != nil) { Task { await loadModels() } }
    }
}

enum Haptics {
    static func send() { UIImpactFeedbackGenerator(style: .medium).impactOccurred(intensity: 0.7) }
    static func tap() { UIImpactFeedbackGenerator(style: .light).impactOccurred() }
    static func done() { UINotificationFeedbackGenerator().notificationOccurred(.success) }
    static func attention() { UINotificationFeedbackGenerator().notificationOccurred(.warning) }
}

// MARK: - One chat

/// An item as the chat shows it. Text that streams in is revealed smoothly: `shown` catches up
/// with the text at reading pace, faster when it falls behind.
@MainActor @Observable
final class ItemBox: Identifiable {
    let id: String
    @ObservationIgnored private var kept: Item
    /// Words added to its text (`append`) aren't a change of the item for who looks at it: the whole chat does, at each of its rows' kinds and
    /// states, and it was all drawn again at every portion of an answer. Who shows the text reads `text` or `visibleText`.
    var item: Item {
        get { access(keyPath: \.item); return kept }
        set { withMutation(keyPath: \.item) { kept = newValue } }
    }
    var shown: Int
    var count: Int
    var text: String? { _ = count; return item.text }

    init(_ item: Item, revealed: Bool) {
        id = item.id
        kept = item
        let n = item.text?.count ?? 0
        count = n
        shown = revealed ? n : 0
    }

    func append(_ s: String) {
        // Its first words are one: a thought without any has no row.
        if (kept.text ?? "").isEmpty { item.text = s } else { kept.text! += s }
        count += s.count
    }

    var visibleText: String {
        guard let t = text else { return "" }
        return shown >= count ? t : Self.wholeLink(t, upTo: shown)
    }

    /// The first `n` characters, a link among the last of them drawn as one from its first letter:
    /// `[report.pdf](/Users/…` would flash its brackets and path until the reveal is past them.
    static func wholeLink(_ t: String, upTo n: Int) -> String {
        let end = t.index(t.startIndex, offsetBy: n, limitedBy: t.endIndex) ?? t.endIndex
        let head = t[..<end]
        let line = head.lastIndex(of: "\n").map(head.index(after:)) ?? head.startIndex
        guard let open = head[line...].lastIndex(of: "["),
              let link = t[open...].prefixMatch(of: /\[([^\[\]\n]+)\]\(/), let to = LinkTarget.read(t[link.range.upperBound...]), to.end > end,
              head[line..<open].filter({ $0 == "`" }).count % 2 == 0,
              head[..<line].split(separator: "\n").filter({ $0.drop { $0 == " " }.hasPrefix("```") }).count % 2 == 0
        else { return String(head) }
        let before = head[..<open]
        if before.hasSuffix("!") { return String(before.dropLast()) } // a picture: when it's whole
        let label = link.output.1.prefix(n - t.distance(from: t.startIndex, to: open))
        return before + "[" + label + "](" + t[link.range.upperBound..<to.end]
    }

    var revealing: Bool { shown < count }
    /// How many of the last shown characters are still fading in. Grows as text is revealed,
    /// decays every frame, so a pause lets the tail settle in about half a second.
    var fade: Double = 0
    /// Fractional characters owed to the reveal between frames.
    @ObservationIgnored var carry: Double = 0
}

@MainActor @Observable
final class ChatModel: Identifiable {
    let id: String
    var meta: ChatMeta
    /// Questions answered on this device, which the Mac hasn't heard of yet; and those that went by themselves while the chat was open (QuestionCard.swift).
    var answeredHere: Set<String> = []
    var gone: [String: OpenQuestion] = [:]
    /// Answers to requests that are on their way or didn't get there, by the request's item (Confirmed.swift).
    var answering: [String: Answering] = [:]
    /// Queued messages on their way back into the box; and why one couldn't be (TakeBack.swift).
    var taking: Set<String> = []
    var notTaken: [String: String] = [:]
    /// Stop is on its way.
    var stopping = false
    /// Picked here, and the computer hasn't said yes yet: the old one works till then.
    var comingModel: ModelPick?
    /// The last of what the computer didn't do, as it was said to the user.
    @ObservationIgnored var problem: String?
    /// A line of the inbox to open over the chat, tapped in the feed.
    var tappedEntry: String?
    /// Where the chat is scrolled, and how its place is kept while the agent works by itself (ChatHold.swift).
    @ObservationIgnored let place = ScrollGeo()
    var hold: ChatHold?
    var pad = ChatPad()
    @ObservationIgnored var holds = 0
    @ObservationIgnored var led = false
    /// When the user gave the chat to another agent here: what the computer says of it is waited for, like an answer.
    @ObservationIgnored var switchedAt = Date.distantPast
    var justSwitched: Bool { Date.now.timeIntervalSince(switchedAt) < 5 }
    /// Counts what it said of it, for the chat to go to its end.
    var switchesTold = 0
    var revealing: Bool { ticker != nil }
    /// The same for a view, which hears when it changes.
    private(set) var writing = false
    var state = ChatState()
    var seq = 0
    var loaded = false
    /// Messages before the first box, still on the Mac (`loadEarlier` brings them).
    var earlier = 0
    var boxes: [ItemBox] = []
    /// Tasks put aside for later (`Todo`).
    var todos: [Todo] = []
    /// The finished ones, the latest first.
    var doneTodos: [Todo] = []
    /// Both as the Mac last sent them, without what was changed here meanwhile: changes go on top of these.
    @ObservationIgnored private var macTodos: (open: SentRows<Todo>, done: SentRows<Todo>)?
    /// Tasks opened by their key which the lists above may not have: finished long ago, or the chat
    /// is still loading.
    var found: [String: Todo] = [:]
    /// Those opened from the history, clipped as its cards: what the page shows until it has the whole.
    @ObservationIgnored var rows: [String: Todo] = [:]
    /// Open only for a page of its task: it isn't read by that.
    @ObservationIgnored var borrowed = false
    func todo(_ id: String) -> Todo? { (todos + doneTodos).first { $0.id == id } ?? found[id] }
    /// A task whose card in the chat was tapped: the chat opens its page and clears this.
    var tappedTask: String?
    /// Bumped on every visible change, so the list can stay pinned to the bottom.
    var tick = 0

    /// Set on the model of a task's conversation, a part of the chat (`TaskSession`): the task, and
    /// where a message goes from there.
    @ObservationIgnored private(set) var task: String?
    @ObservationIgnored private weak var parent: ChatModel?
    @ObservationIgnored private var sessions: [String] = []
    /// The chat is in the task's session now: what comes is the task's.
    @ObservationIgnored private var active = false
    /// The open task's conversation, which gets the chat's events too.
    @ObservationIgnored private weak var part: ChatModel?
    /// What went wrong loading it or sending from it.
    var partError: String?

    @ObservationIgnored var index: [String: Int] = [:]
    @ObservationIgnored private(set) weak var store: AppStore?
    @ObservationIgnored private var ticker: FrameTicker?

    init(id: String, store: AppStore) {
        self.id = id
        self.store = store
        meta = ChatMeta(id: id, project: "", title: "")
    }

    /// The conversation of a task from before rooms (`Todo.room`): its part of this chat.
    func conversation(of task: String) -> ChatModel? {
        guard let store else { return nil }
        let m = ChatModel(id: id, store: store)
        m.task = task
        m.parent = self
        m.meta = meta
        part = m
        return m
    }

    func loadConversation() async {
        guard let store, let parent, let task else { return }
        do {
            let data = try await store.call("GET", "/api/chats/\(id)/session?todo=\(task)", timeout: 40)
            let c = try Coding.decoder.decode(TaskConversation.self, from: data)
            boxes = c.items.map { ItemBox($0, revealed: true) }
            reindex()
            (earlier, sessions, active, seq) = (c.earlier, c.sessions, c.active, c.seq)
            state = c.active ? c.state : ChatState()
            partError = nil
            loaded = true
            tick += 1
            // What came to the chat while this was on its way.
            if c.seq < parent.seq {
                missed += 1
                if missed < 3 { await loadConversation() }
            } else { missed = 0 }
        } catch {
            partError = error.localizedDescription
        }
    }
    @ObservationIgnored private var missed = 0

    /// A piece of this chat from any time, to read (ChatSearch.swift): nothing comes to it, and nothing in it is waited for.
    @ObservationIgnored private(set) var isPiece = false
    /// Messages after a piece's last box.
    var later = 0
    enum Side: String { case before, after }

    func piece() -> ChatModel? {
        guard let store else { return nil }
        let m = ChatModel(id: id, store: store)
        m.isPiece = true
        (m.meta, m.todos, m.doneTodos) = (meta, todos, doneTodos)
        return m
    }

    private func pieceItems(_ what: String, _ item: String) async throws -> PieceItems {
        guard let store else { throw AppStore.StoreError.server(tr("Not connected", "Нет соединения")) }
        return try Coding.decoder.decode(PieceItems.self, from: try await store.call("GET", "/api/chats/\(id)/around?\(what)=\(Self.query(item))", timeout: 40))
    }

    func loadPiece(around item: String) async {
        partError = nil
        do {
            let p = try await pieceItems("item", item)
            boxes = p.items.map { ItemBox($0, revealed: true) }
            reindex()
            (earlier, later, loaded) = (p.earlier, p.later, true)
        } catch { partError = error.localizedDescription }
    }

    /// What goes on from the piece's end. `ready`: it's here, about to go in.
    func loadPiece(_ side: Side, ready: () -> Void) async {
        guard let edge = (side == .before ? boxes.first { $0.item.hasID } : boxes.last { $0.item.hasID })?.id,
              let p = try? await pieceItems(side.rawValue, edge), let at = index[edge] else { return }
        let new = p.items.map { ItemBox($0, revealed: true) }
        ready()
        if side == .before {
            boxes = new + boxes[at...]
            earlier = p.earlier
        } else {
            boxes = boxes[...at] + new
            later = p.later
        }
        reindex()
    }

    /// Top-level items (a subagent's tool calls show inside its card). Thinking that comes as
    /// several blocks in a row (Claude Code sends the time first, then the text at once) is one
    /// row: only its first block is listed, and `thinkingRun` gathers the rest. Thinking with nothing
    /// to say isn't there at all, so the steps around it stay together.
    /// What agents wrote to each other is one row too, its question (AgentTalk.swift); so are news of the tasks (NewsCard.swift).
    var visible: [ItemBox] {
        let empty = newsTurns.filter(\.isEmpty).map(\.news.id)
        return rows(of: boxes.filter { $0.item.fold == nil && !empty.contains($0.id) })
    }

    func rows(of boxes: [ItemBox]) -> [ItemBox] {
        var out: [ItemBox] = []
        for b in boxes where b.item.parent == nil {
            if b.item.kind == "turn", b.item.state == "quiet" { continue } // nothing to draw, but it took 8 pt
            if b.item.kind == "thinking", out.last?.item.kind == "thinking" { continue }
            out.append(b)
        }
        out = out.filter { $0.item.kind != "thinking" || ThinkingRow.shows(thinkingRun($0)) }
        guard out.contains(where: { $0.item.isUnknown }) else { return out }
        var told: Set<String> = [] // one row for those one after another
        return out.filter { b in
            guard b.item.isUnknown else { return true }
            guard !told.contains(b.id) else { return false }
            told.formUnion(unknownRun(b).map(\.id))
            return true
        }
    }

    /// The items this app can't show that follow each other from `box` on, with nothing drawn between them (UnknownRow).
    func unknownRun(_ box: ItemBox) -> [ItemBox] {
        guard let i = index[box.id], i < boxes.count, boxes[i] === box else { return [box] }
        var run = [box]
        for b in boxes[(i + 1)...] where b.item.parent == nil {
            if b.item.isUnknown { run.append(b); continue }
            if b.item.kind == "turn", b.item.state == "quiet" { continue }
            if b.item.kind == "thinking", !ThinkingRow.shows(thinkingRun(b)) { continue }
            break
        }
        return run
    }

    /// The pictures that came from the Mac, within a limit.
    @ObservationIgnored let pictures = ChatPictures()

    /// Brings the part of the chat before what's loaded (the snapshot starts at the last compact).
    func loadEarlier() async {
        guard earlier > 0, let store, let first = boxes.first(where: { $0.item.hasID })?.id,
              let data = try? await store.call("GET", (task.map { "/api/chats/\(id)/session?todo=\($0)&" } ?? "/api/chats/\(id)/earlier?") + "before=\(first)", timeout: 40),
              let e = try? Coding.decoder.decode(EarlierItems.self, from: data),
              let at = index[first] else { return }
        boxes.removeFirst(at) // without an ID to ask by: they come again at the end of this part
        boxes.insert(contentsOf: e.items.map { ItemBox($0, revealed: true) }, at: 0)
        reindex()
        earlier = e.earlier
        tick += 1
    }

    /// A message's picture as sent, for the viewer.
    func fullImage(item: String, n: Int) async -> UIImage? {
        guard let data = try? await pictures.data("\(item)#\(n)", { try await self.imageData(item, n) }) else { return nil }
        return await Task.detached { UIImage(data: data) }.value
    }

    /// A message's picture as the chat shows it, if it's here already. By the number the computer gives the message, so the same one stays once it has it.
    func sentNow(_ item: String, _ n: Int) -> UIImage? { pictures.now(Self.sentKey(item, n)) }

    private static func sentKey(_ item: String, _ n: Int) -> String { "sent/\(item.hasPrefix("local-") ? "u-" + item.dropFirst(6) : item)#\(n)" }

    /// The same, sharp: of a message that's still here its own, else kept on the device or from the computer. Nil: the small one that came with it stays.
    func sentPicture(_ item: String, _ n: Int) async -> UIImage? {
        try? await pictures.shown(Self.sentKey(item, n), for: .sent) { [weak self] in
            guard let self, let store, !store.isExample else { throw CancellationError() } // the example has one picture for all
            if item.hasPrefix("local-") {
                guard let all = Outbox.shared[String(item.dropFirst(6))]?.with.images, all.indices.contains(n) else { throw CancellationError() }
                return all[n].data
            }
            let key = "\(id)/\(item)#\(n)", computer = store.mac?.id
            if let computer, let kept = await Task.detached(operation: { KeptPictures.here.get(key, of: computer) }).value { return kept }
            let data = try await pictureData("/api/chats/\(id)/image?item=\(item)&n=\(n)&small=1")
            if let computer { Task.detached(priority: .utility) { KeptPictures.here.put(data, key, of: computer) } }
            return data
        }.small
    }

    /// One of a tool's result, small in its card.
    func toolPicture(item: String, n: Int) async -> ShownPicture? {
        try? await pictures.shown("\(item)#\(n)", for: .strip) { [weak self] in
            guard let self else { throw CancellationError() }
            return try await imageData(item, n)
        }
    }

    private func imageData(_ item: String, _ n: Int) async throws -> Data {
        guard !item.hasPrefix("local-") else { throw CancellationError() }
        return try await pictureData("/api/chats/\(id)/image?item=\(item)&n=\(n)")
    }

    /// A picture an answer shows (`![alt](src)`): a file on the Mac, which keeps a copy beside the
    /// chat, or a web address, loaded by the phone itself once the user has tapped it (WebPicture).
    func answerPicture(item: String, src: String) async throws -> ShownPicture {
        try await picture("\(item)#\(src)", src: src, from: "/api/chats/\(id)/picture?item=\(Self.query(item))&src=\(Self.query(src))")
    }

    /// The same in a task's text, question or report; a new text may show another picture at the same path.
    func taskPicture(_ task: String, text: String, src: String) async throws -> ShownPicture {
        try await picture("task:\(task)#\(text.hashValue)#\(src)", src: src, from: "/api/tasks/\(Self.query(task))/picture?src=\(Self.query(src))")
    }

    private func picture(_ key: String, src: String, from path: String) async throws -> ShownPicture {
        if let web = WebPicture(src) { return try await pictures.shown(key, for: .answer, unpack: WebPicture.image) { try await web.load() } }
        return try await pictures.shown(key, for: .answer) { [weak self] in
            guard let self else { throw CancellationError() }
            return try await pictureData(path)
        }
    }

    private func pictureData(_ path: String) async throws -> Data {
        guard let store else { throw AppStore.StoreError.server(tr("Not connected", "Нет соединения")) }
        let data = try await store.call("GET", path, timeout: 40)
        guard let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let bytes = (json["data"] as? String).flatMap({ Data(base64Encoded: $0) }) else {
            throw AppStore.StoreError.server(trc("The Mac sent no picture", "Мак не прислал картинку"))
        }
        return bytes
    }

    /// A file an answer links, `[name](path)`, from the Mac: it comes through the relay's file
    /// store encrypted, is saved in a temporary folder of its own and deleted from the relay.
    func macFile(item: String, src: String) async throws -> URL {
        try await macFile("/api/chats/\(id)/file?item=\(Self.query(item))&src=\(Self.query(src))")
    }

    /// The same for a link in a task's report or question.
    func macFile(task: String, src: String) async throws -> URL {
        try await macFile("/api/tasks/\(Self.query(task))/file?src=\(Self.query(src))")
    }

    static func query(_ s: String) -> String {
        var q = CharacterSet.urlQueryAllowed
        q.remove(charactersIn: "&=+?#")
        return s.addingPercentEncoding(withAllowedCharacters: q) ?? s
    }

    private func macFile(_ path: String) async throws -> URL {
        guard let store else { throw AppStore.StoreError.server(tr("Not connected", "Нет соединения")) }
        return try await store.passedFile(path)
    }

    /// The thinking blocks that follow each other from `box` on.
    func thinkingRun(_ box: ItemBox) -> [ItemBox] {
        guard var i = index[box.id], i < boxes.count, boxes[i] === box else { return [box] }
        var run = [box]
        i += 1
        while i < boxes.count, boxes[i].item.parent == nil, boxes[i].item.kind == "thinking" {
            run.append(boxes[i])
            i += 1
        }
        return run
    }

    /// The whole answer a turn's footer closes, as Markdown: its prose, from your message to the
    /// footer, without tool calls or thinking (the footer's copy button).
    func answerMarkdown(endingAt box: ItemBox) -> String {
        guard var i = index[box.id], i < boxes.count, boxes[i] === box else { return "" }
        var parts: [String] = []
        i -= 1
        while i >= 0, boxes[i].item.kind != "user", boxes[i].item.kind != "turn" {
            let it = boxes[i].item
            if it.parent == nil, it.kind == "text", !it.words.isEmpty {
                parts.append(it.words.trimmingCharacters(in: .whitespacesAndNewlines))
            }
            i -= 1
        }
        return parts.reversed().joined(separator: "\n\n")
    }

    /// What's read aloud of it: the words after its last step, not all that was said between the steps.
    func lastWords(endingAt box: ItemBox) -> String {
        guard let i = index[box.id], i < boxes.count, boxes[i] === box else { return "" }
        var parts: [String] = []
        for b in boxes[..<i].reversed() {
            let it = b.item
            if it.kind == "user" || it.kind == "turn" { break }
            guard it.parent == nil else { continue }
            if it.kind == "text", !it.words.isEmpty { parts.append(it.words) } else if it.kind == "tool", !parts.isEmpty { break }
        }
        return parts.reversed().joined(separator: "\n\n")
    }

    /// Whether an answer is the chat's last word: no message of yours, other answer or new session
    /// after it. Its closing question is set apart only until then (the user asked, Dec 22).
    func isLastWord(_ box: ItemBox) -> Bool {
        guard !isPiece, let i = index[box.id], i < boxes.count, boxes[i] === box else { return false }
        // A task's question answered since, and what was said to it, isn't said to the user.
        return !boxes[(i + 1)...].contains { $0.item.parent == nil && ["user", "text", "fresh"].contains($0.item.kind) && $0.item.fold == nil && !$0.item.asksChat }
    }

    /// Whether an answer's quick replies can be sent: its turn has ended, it's still the chat's last
    /// word, and Claude is idle and waits for no other answer. Task cards and notices that come
    /// after it don't count (the user asked, Dec 24: a finished task's card took the buttons away), nor does the
    /// conversation being compacted: the reply is held until that's over.
    func repliesLive(_ box: ItemBox) -> Bool {
        guard !state.works || state.compacting == true || answersTask, isLastWord(box), let i = index[box.id] else { return false }
        let after = boxes[(i + 1)...]
        guard let end = after.firstIndex(where: { $0.item.kind == "turn" }) else { return false }
        // A request in the same turn came after the question; a later one (a background agent's)
        // only holds the buttons back until it's answered.
        return !after[..<end].contains { $0.item.kind == "ask" }
            && !after[end...].contains { $0.item.kind == "ask" && $0.item.asksNow }
    }

    func children(of toolID: String?) -> [ItemBox] {
        guard let toolID else { return [] }
        return boxes.filter { $0.item.parent == toolID }
    }

    // MARK: Applying pushes

    func apply(_ s: SnapPush) { holding(true) { take(s) } }

    private func take(_ s: SnapPush) {
        // Messages from here ("local-…") it doesn't have: on their way, or not sent.
        let there = Set(s.items.map(\.id)), all = waitingHere(), mine = all.filter { !there.contains("u-" + $0.id.dropFirst(6)) }
        for b in all where !mine.contains(where: { $0 === b }) { Outbox.shared.got(String(b.id.dropFirst(6))) }
        boxes = s.items.map { ItemBox($0, revealed: true) } + mine
        reindex()
        // What it says of a request it has answered counts; an answer on its way or not sent stays.
        answering = answering.filter { id, a in a != .taken && index[id].map { boxes[$0].item.asksNow } != false }
        if let st = s.state { state = st }
        if let m = s.meta { meta = m }
        seq = s.seq
        earlier = s.earlier ?? 0
        let (open, done) = (s.todos ?? SentRows(), s.doneTodos ?? SentRows())
        todos = open.rows
        doneTodos = done.rows
        #if DEBUG
        if let m = macTodos, UserDefaults.standard.bool(forKey: "demoCheckList") {
            Log.add("tasks check: \(ours: m.open == open && m.done == done ? "same" : "APART"), \(todos.count) and \(doneTodos.count) done")
        }
        #endif
        macTodos = (open, done)
        loaded = true
        tick += 1
        if let part { Task { await part.loadConversation() } }
    }

    func apply(_ events: [ChatEvent]) { holding(events.contains { $0.seq > seq && $0.moves(self) }) { take(events) } }

    private func take(_ events: [ChatEvent]) {
        #if DEBUG
        Frames.note("events")
        #endif
        for ev in events {
            if ev.seq <= seq { continue } // already applied (a catch-up overlapping a snapshot)
            seq = ev.seq
            switch ev.op {
            case "put":
                guard let it = ev.item, task == nil || isTasks(it) else { continue }
                put(it)
            case "append":
                guard let id = ev.id, let i = index[id], let s = ev.s else { continue }
                let b = boxes[i]
                if ev.field == "input_raw" {
                    b.item.inputRaw = (b.item.inputRaw ?? "") + s
                } else {
                    b.append(s)
                    startRevealing()
                }
            case "del":
                guard let id = ev.id, let i = index[id] else { continue }
                boxes.remove(at: i)
                reindex()
            case "state":
                if let st = ev.state, task == nil || active {
                    let wasBusy = state.works && state.compacting != true
                    state = st
                    if wasBusy && !st.busy && task == nil && !answeredTask { Haptics.done() }
                }
            case "meta":
                if let m = ev.meta { meta = m }
            case "todos":
                if let t = ev.todos { showTodos(t, ev.doneTodos ?? SentRows()) }
            case "todos+":
                if let parent { (todos, doneTodos) = (parent.todos, parent.doneTodos); continue } // it has them already
                guard let m = macTodos, let t = ev.todosNew.map({ $0.applied(to: m.open) }) ?? m.open,
                      let d = ev.doneNew.map({ $0.applied(to: m.done) }) ?? m.done else {
                    Log.add("tasks: a change doesn't fit; asking for the chat again")
                    store?.askWhole(id)
                    continue
                }
                showTodos(t, d)
                #if DEBUG
                if UserDefaults.standard.bool(forKey: "demoCheckList") {
                    Log.add("tasks: \(ev.todosNew?.set?.count ?? 0) and \(ev.doneNew?.set?.count ?? 0) done changed")
                    let at = seq
                    Task {
                        try? await Task.sleep(for: .seconds(1.5))
                        if seq == at { store?.askWhole(id) }
                    }
                }
                #endif
            default:
                break
            }
        }
        if task == nil { loaded = true }
        tick += 1
        part?.applyPart(events)
    }

    private func showTodos(_ open: SentRows<Todo>, _ done: SentRows<Todo>) {
        macTodos = (open, done)
        #if DEBUG
        Frames.note("tasks came")
        #endif
        // No withAnimation: it first draws what else has changed in this batch, and a view drawn there, a new task's card, then
        // doesn't hear of the change made inside (hgm-r9ggb5). The screens animate it themselves.
        todos = open.rows
        doneTodos = done.rows
    }

    /// The chat's events, once the conversation is there (it's loaded as of an event).
    private func applyPart(_ events: [ChatEvent]) {
        if loaded { apply(events) }
    }

    /// Whether the chat's item is of this task's conversation; follows the chat from session to session.
    private func isTasks(_ it: Item) -> Bool {
        if index[it.id] != nil { return true }
        if it.kind == "fresh" {
            active = it.session.map(sessions.contains) ?? false
            if !active { state = ChatState() }
            return active && !boxes.isEmpty
        }
        return active && !it.id.hasPrefix("auto-") // auto mode's summary is the chat's
    }

    private func put(_ it: Item) {
        if it.kind == "user", it.state != "queued", it.id.hasPrefix("u-") { Outbox.shared.read(String(it.id.dropFirst(2))) }
        if it.kind == "ask", !it.asksNow { answering[it.id] = nil }
        if let i = index[it.id] {
            let b = boxes[i]
            let oldCount = b.count
            b.item = it
            b.count = it.text?.count ?? 0
            if b.count < oldCount || b.shown > b.count { b.shown = b.count }
            if b.revealing { startRevealing() }
        } else {
            // A change to something from before what's loaded: it isn't here to change.
            if earlier > 0, let ts = it.ts, let first = boxes.first?.item.ts, ts < first { return }
            // New prose streams in from nothing; anything else appears whole.
            let streams = (it.kind == "text" || it.kind == "thinking") && it.state == "streaming"
            let b = ItemBox(it, revealed: !streams)
            index[it.id] = boxes.count
            if it.kind == "user", it.id.hasPrefix("u-") { Outbox.shared.got(String(it.id.dropFirst(2))) }
            if it.kind == "user", let i = localCopy(of: it) {
                // Our optimistic copy: replace it in place.
                boxes[i] = b
                reindex()
            } else {
                boxes.append(b)
            }
            guard task == nil else { return }
            if it.kind == "ask", it.asksNow { Haptics.attention() }
            if it.kind == "turn" { store?.markRead(id) } // the answer ended while it's on the screen
        }
    }

    /// What the outbox has for this chat, in the boxes there are.
    private func waitingHere() -> [ItemBox] {
        guard task == nil else { return [] }
        return Outbox.shared.of(id, on: store?.mac?.id).map { m in index["local-" + m.id].map { boxes[$0] } ?? ItemBox(m.item, revealed: true) }
    }

    /// A chat just opened has them before the computer says anything: there may be no connection.
    func showUnsent() {
        boxes += waitingHere().filter { index[$0.id] == nil }
        reindex()
    }

    func notSent(_ m: Outbox.Message) {
        guard index["u-" + m.id] == nil else { return }
        if let i = index["local-" + m.id] { boxes[i].item = m.item } else { showUnsent() }
        if m.tapped, let q = m.question { answeredHere.remove(q) }
    }

    func toEnd(_ i: Int, _ it: Item) {
        boxes.remove(at: i)
        boxes.append(ItemBox(it, revealed: true))
        reindex()
        tick += 1
    }

    func remove(_ id: String) {
        guard let i = index[id] else { return }
        boxes.remove(at: i)
        reindex()
    }

    /// The "Sending…" copy of a message the Mac now confirms: the same client id ("local-<id>",
    /// "u-<id>"), or failing that the same text (a picture alone has none, so not by text only).
    private func localCopy(of it: Item) -> Int? {
        if it.id.hasPrefix("u-"), let i = index["local-" + it.id.dropFirst(2)] { return i }
        return boxes.lastIndex { $0.id.hasPrefix("local-") && $0.item.state == "sending" && ($0.item.text ?? "") == (it.text ?? "") && !($0.item.text ?? "").isEmpty }
    }

    private func reindex() {
        index = [:]
        for (i, b) in boxes.enumerated() { index[b.id] = i }
    }

    /// Reveals streamed text on the display's own clock, by time rather than by frame, 60 times a second: at 120 the letters
    /// look the same, and the frames between are left to the scroll, which has to keep all of them (`ChatEnd`): about 90 characters a second at rest, faster the further it falls behind.
    private func startRevealing() {
        guard ticker == nil else { return }
        writing = true
        var waited = 0.0
        ticker = FrameTicker { [weak self] passed in
            guard let self else { return false }
            waited += passed
            guard waited > 1.0 / 75 else { return true }
            let dt = waited
            waited = 0
            var any = false
            for b in self.boxes where b.revealing || b.fade > 0.5 {
                if b.revealing {
                    let backlog = Double(b.count - b.shown)
                    b.carry += dt * (90 + backlog * 5)
                    let step = Int(b.carry)
                    if step > 0 {
                        b.carry -= Double(step)
                        b.shown = min(b.count, b.shown + step)
                        b.fade = min(b.fade + Double(step), 60)
                    }
                }
                // The fading edge settles with a ~0.15 s time constant.
                b.fade = b.fade > 0.5 ? b.fade * exp(-dt / 0.15) : 0
                any = true
            }
            if any { self.tick += 1 } else { (self.ticker, self.writing) = (nil, false) }
            return any
        }
    }

    // MARK: Actions

    /// `answers`: the question whose button this is.
    func send(_ text: String, images: [Attachment], files: [FileAttachment] = [], secrets: [SecretAttachment] = [], answers: OpenQuestion? = nil) {
        if let task { // into the task's own session, as an answer to it
            Task { partError = await parent?.answerTodo(task, text, Enclosed(images: images, files: files, secrets: secrets)) }
            return
        }
        guard Consent.shared.has(hears) else { // a button's; the box asks before it lets its words go
            Task { if await Consent.shared.ask(hears) { send(text, images: images, files: files, secrets: secrets, answers: answers) } }
            return
        }
        // Words of yours right under a question may answer it: whether they do, the agent sees (backend/open_question.go).
        let question = text.trimmingCharacters(in: .whitespaces).hasPrefix("/") ? nil : answers ?? openQuestions.first(where: isInSight)
        if let answers { answeredHere.insert(answers.id) }
        hold = nil
        withAnimation(.smooth(duration: 0.3)) { pad = ChatPad() }
        let m = Outbox.Message(id: UUID().uuidString, computer: store?.mac?.id ?? "", chat: id, text: text, with: Enclosed(images: images, files: files, secrets: secrets),
                               question: question?.id, tapped: answers != nil, re: answers.flatMap { isInSight($0) ? nil : $0.text },
                               files: files.map(\.ref), secrets: secrets.count)
        boxes.append(ItemBox(m.item, revealed: true))
        reindex()
        tick += 1
        Haptics.send()
        Outbox.shared.send(m, by: store, from: self)
    }

    #if DEBUG
    /// For UI tests (`-demoTasks`): in the app tasks come from the chat alone.
    func addTodo(_ text: String) async -> String? {
        await todoCall("POST", "todos", ["text": text, "client_id": UUID().uuidString])
    }
    #endif

    func todoCall(_ method: String, _ path: String, _ body: [String: Any]? = nil, timeout: TimeInterval = 40) async -> String? {
        guard let store else { return tr("Not connected", "Нет соединения") }
        do {
            try await store.call(method, "/api/chats/\(id)/" + path, body: body, timeout: timeout)
            return nil
        } catch {
            if let macTodos { (todos, doneTodos) = (macTodos.open.rows, macTodos.done.rows) } // what was changed here at once isn't so
            return error.localizedDescription
        }
    }

    /// Starts a task by hand, in a session of its own: it's next.
    func startTodo(_ todo: String) async -> String? {
        if let no = await Consent.shared.stops(engine(ofTask: todo)) { return no }
        Haptics.send()
        return await todoCall("POST", "starttodo", ["id": todo])
    }

    /// The task's own switch: it starts by itself in its turn, or waits for Start.
    func setTodoAuto(_ todo: String, _ on: Bool) async -> String? {
        Haptics.tap()
        if let i = todos.firstIndex(where: { $0.id == todo }) { todos[i].auto = on }
        return await todoCall("PATCH", "todos", ["id": todo, "auto": on])
    }

    /// Whether it changes nothing in the project's files, and so goes beside the others.
    func setTodoReadOnly(_ todo: String, _ on: Bool) async -> String? {
        Haptics.tap()
        if let i = todos.firstIndex(where: { $0.id == todo }) { todos[i].readonly = on }
        return await todoCall("PATCH", "todos", ["id": todo, "readonly": on])
    }

    func setTodoAlone(_ todo: String, _ on: Bool) async -> String? {
        Haptics.tap()
        if let i = todos.firstIndex(where: { $0.id == todo }) { todos[i].alone = on }
        return await todoCall("PATCH", "todos", ["id": todo, "alone": on])
    }

    /// What does it: a model, "default" for Claude (`claudeNamed` on the Mac; "" for a server from before), or "chat", the chat's.
    func setTodoModel(_ todo: String, _ model: String, _ effort: String = "") async -> String? {
        if let no = await Consent.shared.stops(model == "chat" ? meta.engine : Engine(model)) { return no }
        Haptics.tap()
        if !["chat", "default"].contains(model) { store?.switched.note(from: "", to: model, chat: false) }
        let i = todos.firstIndex { $0.id == todo }, was = i.map { todos[$0] }
        if let i {
            todos[i].chosen = model != "chat"
            todos[i].model = model == "chat" ? meta.model ?? "" : model == "default" ? "" : model
            todos[i].engine = Engine(todos[i].model ?? "").tag
            todos[i].effort = model == "chat" ? meta.effort : effort
        }
        let e = await todoCall("PATCH", "todos", ["id": todo, "model": model, "effort": effort])
        if e != nil, let was, let i = todos.firstIndex(where: { $0.id == todo }) { (todos[i].model, todos[i].engine, todos[i].effort, todos[i].chosen) = (was.model, was.engine, was.effort, was.chosen) }
        return e
    }

    /// How many of the project's tasks that change files go at once.
    func setAtOnce(_ n: Int) async -> String? {
        let was = meta.auto
        meta.auto?.atOnce = n
        let e = await todoCall("POST", "auto", ["at_once": n])
        if e != nil { meta.auto = was }
        return e
    }

    /// Why no more than one can go at a time here, nil if more can (or the Mac doesn't say), and how many at most.
    func atOnceHere() async -> (why: String?, most: Int?) {
        struct Reply: Codable { var why: String; var most: Int? }
        guard let store, let data = try? await store.call("GET", "/api/chats/\(id)/parallel"),
              let r = try? JSONDecoder().decode(Reply.self, from: data) else { return (nil, nil) }
        return (r.why.isEmpty ? nil : ServerText.show(r.why), r.most)
    }

    /// Stops Claude at a task; it waits for Start then.
    func stopTodo(room: String) async -> String? {
        Haptics.tap()
        do {
            try await store?.call("POST", "/api/chats/\(room)/interrupt")
            return nil
        } catch {
            return error.localizedDescription
        }
    }

    /// A task's conversation (backend/rooms.go), subscribed until `closeRoom`.
    func openRoom(_ id: String) -> ChatModel? { store?.chat(id) }
    func closeRoom(_ id: String) { store?.close(id) }

    /// The task continues the one before it.
    func setTodoFollows(_ todo: String, _ on: Bool) async -> String? {
        Haptics.tap()
        return await todoCall("PATCH", "todos", ["id": todo, "follows": on])
    }

    /// The project's whole queue: on, or held. The switch moves at once.
    func setAuto(_ on: Bool) async -> String? {
        Haptics.tap()
        let was = meta.auto
        var a = was ?? AutoMode(on: on)
        a.on = on
        a.why = nil
        meta.auto = a
        let e = await todoCall("POST", "auto", ["on": on])
        if e != nil { meta.auto = was }
        return e
    }

    func deleteTodo(_ todo: String) async -> String? {
        Haptics.tap()
        let e = await todoCall("DELETE", "todos?todo=\(todo)")
        if e == nil { found[todo] = nil }
        return e
    }

    /// It isn't done any more, and stays with when and why (backend/cancel.go).
    func cancelTodo(_ todo: String, _ reason: String) async -> String? {
        Haptics.tap()
        found[todo] = nil
        return await todoCall("POST", "canceltodo", ["id": todo, "reason": reason])
    }

    /// A cancelled one is to be done after all.
    func restoreTodo(_ todo: String) async -> String? {
        Haptics.send()
        let e = await todoCall("POST", "restoretodo", ["id": todo])
        if e == nil { found[todo] = nil }
        return e
    }

    /// What it changed goes out of the project, or back into it (backend/undo.go); `agent`: its agent does it, in the task's own chat.
    func undoTodo(_ todo: String, back: Bool, agent: Bool) async -> String? {
        var body: [String: Any] = ["id": todo, "back": back]
        if agent {
            if let no = await Consent.shared.stops(engine(ofTask: todo)) { return no }
            body["agent"] = true
            body["client_id"] = UUID().uuidString
            body["text"] = back ? tr("Bring back into the project what this task changed.", "Верни в проект то, что изменила эта задача.")
                : tr("Undo what this task changed: take it out of the project, and only that.", "Убери из проекта то, что изменила эта задача, и только это.")
        }
        let e = await todoCall("POST", "undotodo", body)
        await refind(todo)
        return e
    }

    /// It waits for its turn, and isn't wanted any more.
    func dropUndo(_ todo: String) async -> String? {
        let e = await todoCall("POST", "undotodo", ["id": todo, "drop": true])
        await refind(todo)
        return e
    }

    /// One finished long ago isn't in the lists, so nothing of it comes by itself.
    func refind(_ todo: String) async {
        guard let key = found[todo]?.key, let t = try? await store?.findTask(key) else { return }
        found[todo] = t.todo
    }

    /// The user's word on a task that needs them, or something more on a finished one: it goes on
    /// in its own session, first in the queue.
    /// `talk`: the user's words from the task's page. One that isn't being done stays as it is: its agent answers, and tells itself
    /// whether they have decided (backend/task_talk.go).
    func answerTodo(_ todo: String, _ text: String, _ with: Enclosed = Enclosed(), talk: Bool = false) async -> String? {
        if let no = await Consent.shared.stops(engine(ofTask: todo)) { return no }
        Haptics.send()
        let place = "todo:" + todo + (talk ? ":talk" : "")
        var body: [String: Any] = ["id": todo, "text": text, "client_id": SameAgain.id(place, text, with)]
        if with.isEmpty {
            let error = await todoCall("POST", talk ? "saytodo" : "answertodo", body)
            if error == nil { SameAgain.arrived(place) }
            return error
        }
        guard let store else { return tr("Not connected", "Нет соединения") }
        do {
            var refs: [[String: Any]] = []
            for f in with.files { refs.append(try await store.upload(f)) }
            (body["images"], body["files"], body["secrets"]) = (with.images.map(\.json), refs, with.secrets.map(\.value))
            body["shared_secrets"] = with.sharedSecrets
            // Under a name of its own: a server from before Dec 25 would take the text and drop the rest.
            try await store.call("POST", "/api/chats/\(id)/" + (talk ? "saytodo" : "answerwith"), body: body, timeout: with.files.isEmpty ? 40 : 300)
            SameAgain.arrived(place)
            return nil
        } catch {
            return error.localizedDescription
        }
    }

    /// Moves tasks at once here, then on the Mac. The indices are in that section; the Mac has one queue for all, so those of
    /// the other sections stay at their places in it.
    func moveTodos(_ stage: Todo.Stage, from: IndexSet, to: Int) async -> String? {
        let queue = todos.filter { $0.status == .new }
        var moved = queue.filter { $0.standing == stage }
        moved.move(fromOffsets: from, toOffset: to)
        var rest = moved.makeIterator()
        let next = queue.map { $0.standing == stage ? rest.next() ?? $0 : $0 }
        todos = todos.filter { $0.status == .running } + next + todos.filter { $0.status == .needsYou }
        return await todoCall("POST", "ordertodos", ["ids": todos.map(\.id)])
    }

    /// Claude summarizes the conversation so far and goes on from the summary.
    func compact() {
        Haptics.tap()
        send("/compact", images: [])
    }

    /// Renames the chat's folder (~/Dev/<name>); Claude's session moves along.
    func rename(to name: String) async -> String? {
        if meta.isTopic { return await store?.retitle(id, name) }
        do {
            _ = try await store?.call("POST", "/api/chats/\(id)/rename", body: ["name": name])
            Haptics.done()
            return nil
        } catch {
            return error.localizedDescription
        }
    }

    /// A new Claude session: it forgets the conversation; the history stays on screen.
    func reset() async -> String? {
        Haptics.tap()
        do {
            _ = try await store?.call("POST", "/api/chats/\(id)/reset")
            return nil
        } catch {
            return error.localizedDescription
        }
    }

    /// The end of what a running one has written, as JSON.
    func backgroundOutput(_ task: String) async throws -> Data {
        guard let store else { throw CancellationError() }
        return try await store.call("GET", "/api/chats/\(id)/bgoutput?task=\(task)")
    }
}

/// Calls `step` with the frame's duration on every display refresh until it returns false.
@MainActor
final class FrameTicker: NSObject {
    private var link: CADisplayLink?
    private var last: CFTimeInterval = 0
    private let step: (Double) -> Bool

    init(_ step: @escaping (Double) -> Bool) {
        self.step = step
        super.init()
        let l = CADisplayLink(target: self, selector: #selector(frame(_:)))
        l.preferredFrameRateRange = CAFrameRateRange(minimum: 60, maximum: 120, preferred: 120)
        l.add(to: .main, forMode: .common)
        link = l
    }

    func stop() { link?.invalidate(); link = nil }

    @objc private func frame(_ l: CADisplayLink) {
        let dt = last == 0 ? l.targetTimestamp - l.timestamp : l.timestamp - last
        last = l.timestamp
        if !step(min(max(dt, 1.0 / 240), 1.0 / 20)) {
            l.invalidate()
            link = nil
        }
    }
}
