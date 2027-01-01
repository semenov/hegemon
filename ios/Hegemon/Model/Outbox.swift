import SwiftUI

// What you've written to a chat and the computer hasn't said it has: on its way, or not sent (hgm-v4d2nd). It used to live in the open chat
// alone, and went without a word with the screen or the app. Now it's here, and on the disk, until the computer has it or you take it away.
// A secret's value is never written: after a new start the message says it has to be attached again. docs/chat-ui.md, Not sent.

@MainActor @Observable final class Outbox {
    struct Message: Identifiable {
        /// The `client_id`, the same however often it's sent: the computer takes it once.
        let id: String
        let computer, chat, text: String
        var with = Enclosed()
        var at = Date.now
        /// The question it was written under, or whose button it is (`tapped`), and that question's words when it's no longer in sight.
        var question: String?
        var tapped = false
        var re: String?
        /// Why it didn't go; nil while it's on its way.
        var error: String?
        /// There was no connection for it: it goes by itself once there is.
        var waits = false
        /// All its files and secrets; after a new start some may be gone from `with`.
        var files: [FileRef] = []
        var secrets = 0

        var lostSecrets: Bool { with.secrets.count < secrets }
        var lostFiles: Bool { with.files.count < files.count }
        var whole: Bool { !lostSecrets && !lostFiles }

        var item: Item {
            var it = Item(id: "local-" + id, kind: "user", text: text, state: error == nil ? "sending" : "failed", ts: at,
                          images: with.images.map { $0.thumb.base64EncodedString() },
                          files: files.isEmpty ? nil : files,
                          secrets: secrets == 0 ? nil : (0..<secrets).map(String.init))
            (it.re, it.error) = (re, error)
            return it
        }
    }

    /// How old one may be and still go by itself. Later the words may be out of date: then it's "Not sent", with a button.
    static let fresh: TimeInterval = 600

    static let shared = Outbox()
    /// The oldest first.
    private(set) var messages: [Message] = []

    init() { messages = Self.kept() }

    subscript(id: String) -> Message? { messages.first { $0.id == id } }
    func of(_ chat: String, on computer: String?) -> [Message] { messages.filter { $0.chat == chat && $0.computer == computer ?? "" } }
    func failed(in chat: String) -> Bool { messages.contains { $0.chat == chat && $0.error != nil } }

    // MARK: Sending

    func send(_ m: Message, by store: AppStore?, from model: ChatModel) {
        var m = m
        // Behind those that wait: in the order they were written.
        m.waits = messages.contains { $0.waits && $0.chat == m.chat && $0.computer == m.computer }
        messages.append(m)
        Self.keep(m, whole: true)
        if m.waits { goOn(by: store) } else { deliver(m, store, model) }
    }

    func again(_ id: String, by store: AppStore?, from model: ChatModel) {
        guard var m = self[id], m.error != nil, m.whole else { return }
        (m.error, m.at) = (nil, .now)
        messages.removeAll { $0.id == id }
        messages.append(m)
        Self.keep(m)
        deliver(m, store, model, again: true)
    }

    /// There's a connection: those that waited go, one after another.
    func goOn(by store: AppStore?) {
        guard let store, let computer = store.mac?.id, !goingOn.contains(computer), messages.contains(where: { $0.waits && $0.computer == computer }) else { return }
        goingOn.insert(computer)
        Task {
            defer { goingOn.remove(computer) }
            while store.connection == .online, let m = messages.first(where: { $0.waits && $0.computer == computer }) {
                guard Date.now.timeIntervalSince(m.at) < Self.fresh else { failed(m.id, tr("Not sent", "Не отправлено"), store); continue }
                await attempt(m, store, nil)
                // No answer though there's a connection: not at once again.
                if self[m.id]?.waits == true { try? await Task.sleep(for: .seconds(2)) }
            }
        }
    }
    @ObservationIgnored private var goingOn: Set<String> = []

    /// Those left waiting by the last start.
    func watch(_ store: AppStore) { for m in messages where m.waits && m.computer == store.mac?.id { watch(m.id, store) } }

    /// One that has waited too long says so, though there's still no connection.
    private func watch(_ id: String, _ store: AppStore) {
        guard let m = self[id] else { return }
        Task { [weak store] in
            try? await Task.sleep(for: .seconds(max(0, Self.fresh - Date.now.timeIntervalSince(m.at)) + 1))
            guard let now = self[id], now.waits, now.at == m.at, let store, !goingOn.contains(m.computer) else { return }
            failed(id, tr("Not sent", "Не отправлено"), store)
        }
    }

    private func failed(_ id: String, _ why: String, _ store: AppStore?, _ model: ChatModel? = nil) {
        guard let i = messages.firstIndex(where: { $0.id == id }) else { return }
        (messages[i].error, messages[i].waits) = (why, false)
        Self.keep(messages[i])
        tell(messages[i], store, model)
    }
    private func tell(_ m: Message, _ store: AppStore?, _ model: ChatModel?) {
        let now = store?.model(m.chat)
        for c in [model, now === model ? nil : now] { c?.notSent(m) }
    }

    /// The model may be off the screen by the time it's over, and another one there.
    private func deliver(_ m: Message, _ store: AppStore?, _ model: ChatModel, again: Bool = false) {
        Task { [weak model] in await attempt(m, store, model, again: again) }
    }

    private func attempt(_ m: Message, _ store: AppStore?, _ model: ChatModel?, again: Bool = false) async {
        do {
            guard let store else { throw RelayConnection.RelayError.notPaired }
            try await Behind.finish("message") { try await store.post(m) }
            got(m.id)
            // One that had got there the first time isn't told of anew.
            guard again || m.waits else { return }
            Task {
                try? await Task.sleep(for: .seconds(2))
                if let now = store.model(m.chat), now.index["local-" + m.id] != nil { store.askWhole(m.chat) }
            }
        } catch {
            // Not here any more: the answer was lost, but the computer has it.
            guard let i = messages.firstIndex(where: { $0.id == m.id }) else { return }
            guard let store, RelayConnection.isConnectionError(error), Date.now.timeIntervalSince(m.at) < Self.fresh else {
                return failed(m.id, error.localizedDescription, store, model)
            }
            guard !messages[i].waits else { return }
            messages[i].waits = true
            Log.add("a message waits for the connection")
            tell(messages[i], store, model)
            watch(m.id, store)
            goOn(by: store)
        }
    }

    /// The computer has it, or it isn't wanted any more.
    func got(_ id: String) {
        if var m = self[id] { // may be taken back while the agent hasn't read it
            if m.with.files.reduce(0, { $0 + $1.data.count }) > Self.recentFiles { m.with.files = [] }
            recent = recent.suffix(4) + [m]
        }
        drop { $0.id == id }
    }
    /// What the computer has got lately and no agent has read yet, with what was attached: a secret is nowhere else. In memory alone.
    @ObservationIgnored private(set) var recent: [Message] = []
    private static let recentFiles = 20 << 20
    func read(_ id: String) { if recent.contains(where: { $0.id == id }) { recent.removeAll { $0.id == id } } }
    func forget(chat: String) { drop { $0.chat == chat } }
    func forget(computer: String) { drop { $0.computer == computer } }

    private func drop(_ which: (Message) -> Bool) {
        guard messages.contains(where: which) else { return }
        for m in messages where which(m) { try? FileManager.default.removeItem(at: Self.folder(m.id)) }
        messages.removeAll(where: which)
    }

    // MARK: On the disk: a folder each, with message.json, the pictures and the files

    private struct Saved: Codable {
        let id, computer, chat, text: String
        let at: Date
        let question: String?, tapped: Bool, re, error: String?
        let images: Int, files: [FileRef], secrets: Int
    }

    private nonisolated static let home: URL = {
        #if targetEnvironment(macCatalyst)
        // There Application Support is every app's: beside the keys (Keychain).
        var u = URL.applicationSupportDirectory.appendingPathComponent("ai.semenov.hegemon/outbox")
        #else
        var u = URL.applicationSupportDirectory.appendingPathComponent("outbox")
        #endif
        try? FileManager.default.createDirectory(at: u, withIntermediateDirectories: true, attributes: [.posixPermissions: 0o700])
        var v = URLResourceValues()
        v.isExcludedFromBackup = true
        try? u.setResourceValues(v)
        return u
    }()
    private nonisolated static func folder(_ id: String) -> URL { home.appendingPathComponent(id) }

    /// `whole`: with what's attached, the first time.
    private static func keep(_ m: Message, whole: Bool = false) {
        let dir = folder(m.id)
        do {
            if whole {
                try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
                for (n, im) in m.with.images.enumerated() {
                    try im.data.write(to: dir.appendingPathComponent("\(n).jpg"))
                    try im.thumb.write(to: dir.appendingPathComponent("\(n).thumb"))
                }
            }
            let s = Saved(id: m.id, computer: m.computer, chat: m.chat, text: m.text, at: m.at, question: m.question, tapped: m.tapped, re: m.re, error: m.error,
                          images: m.with.images.count, files: m.files, secrets: m.secrets)
            try JSONEncoder().encode(s).write(to: dir.appendingPathComponent("message.json"), options: .atomic)
        } catch { Log.add("a message isn't kept on the disk: \(error)") }
        guard whole, !m.with.files.isEmpty else { return }
        // They may be large: not in the way of the screen. Already sent by then: its folder is gone, and nothing is written.
        let files = m.with.files.map(\.data)
        Task.detached {
            for (n, d) in files.enumerated() { try? d.write(to: dir.appendingPathComponent("\(n).file"), options: .atomic) }
        }
    }

    /// What was left by the last start. One that was on its way then may have got there: the chat will say.
    private static func kept() -> [Message] {
        let fm = FileManager.default
        var out: [Message] = []
        for dir in (try? fm.contentsOfDirectory(at: home, includingPropertiesForKeys: nil)) ?? [] {
            guard let data = try? Data(contentsOf: dir.appendingPathComponent("message.json")), let s = try? JSONDecoder().decode(Saved.self, from: data) else {
                if !fm.fileExists(atPath: dir.appendingPathComponent("message.json").path) { try? fm.removeItem(at: dir) } // cut off before it was one
                continue
            }
            // On its way or waiting when the app was closed: it goes on, if it's all here and not too long ago.
            let on = s.error == nil && s.secrets == 0 && Date.now.timeIntervalSince(s.at) < fresh
            var m = Message(id: s.id, computer: s.computer, chat: s.chat, text: s.text, at: s.at, question: s.question, tapped: s.tapped, re: s.re,
                            error: on ? nil : s.error ?? tr("Not sent", "Не отправлено"), waits: on, files: s.files, secrets: s.secrets)
            m.with.images = (0..<s.images).compactMap { n in
                guard let d = try? Data(contentsOf: dir.appendingPathComponent("\(n).jpg")), let t = try? Data(contentsOf: dir.appendingPathComponent("\(n).thumb")) else { return nil }
                return Attachment(data: d, thumb: t)
            }
            m.with.files = s.files.enumerated().compactMap { n, f in
                guard let d = try? Data(contentsOf: dir.appendingPathComponent("\(n).file"), options: .mappedIfSafe), d.count == f.size else { return nil }
                return FileAttachment(name: f.name, data: d)
            }
            if m.waits, !m.whole { (m.waits, m.error) = (false, tr("Not sent", "Не отправлено")) }
            out.append(m)
        }
        return out.sorted { $0.at < $1.at }
    }

    #if DEBUG
    /// As after a new start (HegemonTests).
    func readAgain() { messages = Self.kept() }
    func put(_ m: Message) { messages.append(m) }
    #endif
}

/// iOS stops an app that left the screen within seconds; asked, it gives one some time to finish what's being sent.
@MainActor enum Behind {
    static func finish<T>(_ what: String, _ work: () async throws -> T) async rethrows -> T {
        var id = UIBackgroundTaskIdentifier.invalid
        func end() {
            guard id != .invalid else { return }
            UIApplication.shared.endBackgroundTask(id)
            id = .invalid
        }
        id = UIApplication.shared.beginBackgroundTask(withName: what) { MainActor.assumeIsolated { end() } }
        defer { end() }
        return try await work()
    }
}

extension AppStore {
    fileprivate func post(_ m: Outbox.Message) async throws {
        var refs: [[String: Any]] = []
        for f in m.with.files { refs.append(try await upload(f)) }
        // With files the Mac fetches them before it answers.
        var body: [String: Any] = ["text": m.text, "client_id": m.id, "images": m.with.images.map(\.json), "files": refs, "secrets": m.with.secrets.map(\.value),
                                   "shared_secrets": m.with.sharedSecrets]
        if let q = m.question { body[m.tapped ? "answers" : "shown"] = q }
        _ = try await call("POST", "/api/chats/\(m.chat)/messages", body: body, timeout: refs.isEmpty ? 40 : 300)
    }
}

extension ChatModel {
    /// Whether it can be sent again from here: yours, and not in a task's conversation seen from its page.
    func canSendAgain(_ it: Item) -> Bool {
        it.kind == "user" && it.state == "failed" && it.from == nil && task == nil && !borrowed && !isPiece && (it.id.hasPrefix("u-") || it.id.hasPrefix("local-"))
    }

    /// The one here of what isn't sent; nil: the computer has the message, only its agent didn't get it.
    func unsent(_ it: Item) -> Outbox.Message? { it.id.hasPrefix("local-") ? Outbox.shared[String(it.id.dropFirst(6))] : nil }

    func sendAgain(_ it: Item) {
        guard Consent.shared.has(hears) else {
            Task { if await Consent.shared.ask(hears) { sendAgain(it) } }
            return
        }
        guard let i = index[it.id] else { return }
        Haptics.send()
        if let m = unsent(it) {
            guard m.whole else { return }
            Outbox.shared.again(m.id, by: store, from: self)
            if m.tapped, let q = m.question { answeredHere.insert(q) }
            withAnimation(.smooth(duration: 0.3)) { toEnd(i, Outbox.shared[m.id]?.item ?? it) } // where the computer will have it
            return
        }
        guard it.id.hasPrefix("u-") else { return }
        boxes[i].item.state = "sending"
        Task {
            do { // it has all of it, and puts it at the chat's end itself (backend/send_again.go)
                guard let store else { throw RelayConnection.RelayError.notPaired }
                _ = try await Behind.finish("message") {
                    try await store.call("POST", "/api/chats/\(id)/messages", body: ["text": it.text ?? "", "client_id": String(it.id.dropFirst(2))], timeout: 40)
                }
            } catch {
                guard let i = index[it.id], boxes[i].item.state == "sending" else { return }
                (boxes[i].item.state, boxes[i].item.error) = ("failed", error.localizedDescription)
            }
        }
    }

    /// It's here, and the computer can't be reached now; it goes by itself.
    func waits(_ it: Item) -> Bool {
        guard it.state == "sending", let m = unsent(it) else { return false }
        if case .offline = store?.connection { return true }
        return m.waits
    }

    /// Not wanted any more.
    func dropUnsent(_ it: Item) {
        guard let m = unsent(it) else { return }
        Outbox.shared.got(m.id)
        Outbox.shared.read(m.id)
        withAnimation(.smooth(duration: 0.3)) { remove(it.id) }
    }

    /// Back into the chat's box, before what's typed there: something of it has to be attached again.
    func unsentToBox(_ it: Item) {
        guard let m = unsent(it) else { return }
        Drafts.putBack(m.text, m.with, in: Composer.draftKey(store?.mac?.id, id))
        dropUnsent(it)
    }
}
