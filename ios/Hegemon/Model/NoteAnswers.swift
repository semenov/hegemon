import Foundation
import UserNotifications

// Answers given from a notification, the app being closed (docs/lock-screen.md). iOS starts it for a moment, some 30 s, also on a locked phone. So
// the answer goes to the disk first; it leaves it once the computer has said that it has it (or that the question is over), however late, always under the
// same `client_id`, by which the computer takes it once.

@MainActor final class NoteAnswers {
    struct Answer: Codable, Equatable {
        var id = UUID().uuidString
        let computer, to: String
        var chat, task, entry, agent: String?
        /// The notification's title, for what there's to say later.
        var title: String
        /// What was pressed or written, for the person.
        var words: String
        var text: String?
        var pick: Int?
        var allow: Bool?
        var at = Date.now
        /// It was said that it hasn't gone yet.
        var told = false

        var body: [String: Any] {
            var b: [String: Any] = ["to": to, "client_id": id]
            if let text { b["text"] = text }
            if let pick { b["pick"] = pick }
            if let allow { b["allow"] = allow }
            return b
        }

        /// nil: it isn't one of our buttons.
        init?(action: String, text: String?, info: [AnyHashable: Any], title: String) {
            guard let mac = info["mac"] as? String, let to = info["to"] as? String else { return nil }
            (computer, self.to, self.title) = (mac, to, title)
            (chat, task, entry) = (info["chat"] as? String, info["task"] as? String, info["entry"] as? String)
            agent = info["agent"] as? String
            switch action {
            case NoteButtons.say:
                let t = (text ?? "").trimmingCharacters(in: .whitespacesAndNewlines)
                guard !t.isEmpty else { return nil }
                (self.text, words) = (t, t)
            case NoteButtons.allow: (allow, words) = (true, tr("Allow", "Разрешить"))
            case NoteButtons.deny: (allow, words) = (false, tr("Don't allow", "Не разрешать"))
            case NoteButtons.go: (allow, words) = (true, tr("Go on", "Продолжить"))
            default:
                guard action.hasPrefix(NoteButtons.pick), let n = Int(action.dropFirst(NoteButtons.pick.count)), let picks = info["picks"] as? [String], picks.indices.contains(n) else { return nil }
                (pick, self.text, words) = (n, picks[n], picks[n])
            }
        }
    }

    enum Outcome: Equatable { case taken, over, refused(String), later }

    static let shared = NoteAnswers()
    private(set) var waiting: [Answer] = []
    private let home: URL
    private let macs: () -> [PairedMac]
    private let connect: (PairedMac) -> RelayConnection
    private let tell: (Answer, Outcome) -> Void
    private let agreed: @MainActor (String?) -> Bool
    private var sending: Task<Void, Never>?

    init(home: URL = URL.applicationSupportDirectory.appendingPathComponent("answers"), macs: @escaping () -> [PairedMac] = { Macs.all },
         connect: @escaping (PairedMac) -> RelayConnection = { .shared(for: $0) }, tell: @escaping (Answer, Outcome) -> Void = NoteAnswers.say,
         agreed: @escaping @MainActor (String?) -> Bool = { $0.map { Consent.shared.has($0) } ?? Engine.allCases.contains { Consent.shared.has($0) } }) {
        (self.home, self.macs, self.connect, self.tell, self.agreed) = (home, macs, connect, tell, agreed)
        for f in (try? FileManager.default.contentsOfDirectory(at: home, includingPropertiesForKeys: nil)) ?? [] {
            if let a = (try? Data(contentsOf: f)).flatMap({ try? JSONDecoder().decode(Answer.self, from: $0) }) { waiting.append(a) }
        }
        waiting.sort { $0.at < $1.at }
    }

    private func file(_ id: String) -> URL { home.appendingPathComponent(id + ".json") }
    private func keep(_ a: Answer) {
        do {
            try FileManager.default.createDirectory(at: home, withIntermediateDirectories: true)
            // Readable on a locked phone, and nowhere before it's first unlocked.
            try JSONEncoder().encode(a).write(to: file(a.id), options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])
        } catch { Log.add("answers: not kept on the disk: \(error.localizedDescription)") }
    }
    private func remove(_ id: String) {
        waiting.removeAll { $0.id == id }
        try? FileManager.default.removeItem(at: file(id))
    }

    private static var asksFirst: String { tr("Open Lunokod and answer there: it asks first whether your words may go to the agent.", "Откройте Lunokod и ответьте там: сначала он спросит, можно ли передавать ваши слова агенту.") }
    private func keepWords(_ a: Answer) {
        guard let words = a.text, a.pick == nil else { return }
        Drafts.putBack(words, Enclosed(), in: Composer.draftKey(a.computer, a.entry.map { "entry:" + $0 } ?? a.chat ?? ""))
    }

    /// One was given just now: kept, and sent if it can be.
    func take(_ a: Answer) async {
        // Words go to an agent only once the user has agreed to that, and there's no card here: they wait in the box of what they answer.
        if a.text != nil, !agreed(a.agent) {
            keepWords(a)
            return tell(a, .refused(Self.asksFirst))
        }
        if let e = a.entry, waiting.contains(where: { $0.entry == e }) { drop(entry: e) } // another answer to the same: the last one counts
        waiting.append(a)
        keep(a)
        await drain()
        // One was on its way as this came: it wasn't among those tried.
        if waiting.contains(where: { $0.id == a.id && !$0.told }) { await drain() }
    }

    /// Answered in the app meanwhile, or not to be sent any more.
    func drop(entry: String) { for a in waiting where a.entry == entry { remove(a.id) } }
    func forget(computer: String) { for a in waiting where a.computer == computer { remove(a.id) } }

    /// Tries all that wait, once each.
    func drain() async {
        if let sending { return await sending.value }
        guard !waiting.isEmpty else { return }
        let t = Task { await tryAll() }
        sending = t
        await t.value
        sending = nil
    }

    private func tryAll() async {
        var silent: Set<String> = [], reached: Set<String> = []
        for a in waiting {
            guard waiting.contains(where: { $0.id == a.id }) else { continue }
            guard let mac = macs().first(where: { $0.id == a.computer }) else { remove(a.id); continue }
            let o: Outcome = silent.contains(mac.id) ? .later : await send(a, connect(mac))
            Log.add("answers: \(a.to.prefix(1)) \(o == .taken ? "sent" : o == .later ? "waits" : "not wanted")")
            guard o == .later else {
                reached.insert(mac.id)
                remove(a.id)
                tell(a, o)
                continue
            }
            silent.insert(mac.id)
            if !a.told, let i = waiting.firstIndex(where: { $0.id == a.id }) {
                waiting[i].told = true
                keep(waiting[i])
                tell(a, o)
            }
        }
        #if !targetEnvironment(macCatalyst)
        for m in macs() where reached.contains(m.id) { await LiveWork.shared.answered(m.id, connect(m)) }
        #endif
        if let last = waiting.last { AnswerWake.ask(after: Date.now.timeIntervalSince(last.at)) }
    }

    private func send(_ a: Answer, _ conn: RelayConnection) async -> Outcome {
        var body = a.body
        body["agents"] = Engine.allCases.map(\.tag).filter { agreed($0) } // the one of the notification may have been changed for another since
        do {
            let (status, resp) = try await Behind.finish("answer") {
                try await conn.request("POST", "/api/inbox/answer", body: JSONSerialization.data(withJSONObject: body), timeout: 15)
            }
            if (200..<300).contains(status) { return .taken }
            let said = try? JSONSerialization.jsonObject(with: resp) as? [String: Any]
            switch said?["code"] as? String {
            case "over": return .over
            case "no_consent":
                keepWords(a)
                return .refused(Self.asksFirst)
            case "unknown_call": return .refused(Update.cannot(nil))
            default: return .refused((said?["error"] as? String).map(ServerText.show) ?? "\(status)")
            }
        } catch {
            switch error {
            case RelayConnection.RelayError.notPaired, RelayConnection.RelayError.oldApp, RelayConnection.RelayError.refused: return .refused(error.localizedDescription)
            default: return .later
            }
        }
    }

    // MARK: What the person hears of it: nothing, if it went

    nonisolated static func say(_ a: Answer, _ o: Outcome) {
        let center = UNUserNotificationCenter.current(), id = "answer-" + a.id
        center.removeDeliveredNotifications(withIdentifiers: [id])
        let c = UNMutableNotificationContent()
        c.title = a.title
        switch o {
        case .taken: return
        case .later: c.body = tr("Not sent yet: “\(a.words)”. The computer can't be reached; the answer will go by itself.", "Ещё не отправлено: «\(a.words)». Компьютер недоступен, ответ уйдёт сам.")
        case .over: c.body = tr("“\(a.words)” wasn't needed: the question is over already.", "«\(a.words)» не понадобилось: вопрос уже закрыт.")
        case .refused(let why): c.body = tr("Not sent: “\(a.words)”. \(why)", "Не отправлено: «\(a.words)». \(why)")
        }
        c.userInfo = ["mac": a.computer, "chat": a.chat, "task": a.task, "entry": a.entry].compactMapValues { $0 }
        c.threadIdentifier = a.chat ?? ""
        center.add(UNNotificationRequest(identifier: id, content: c, trigger: nil))
    }
}

/// Wakes the app when an answer waits and there may be a connection again: iOS fetches a few bytes from the relay as soon as there's a network, also
/// with the app gone, and tells us. What the bytes say doesn't matter.
enum AnswerWake {
    static let session = "ai.semenov.hegemon.answers"

    private final class Hand: NSObject, URLSessionDownloadDelegate, @unchecked Sendable {
        var done: (() -> Void)?
        func urlSession(_ s: URLSession, downloadTask: URLSessionDownloadTask, didFinishDownloadingTo location: URL) {}
        func urlSession(_ s: URLSession, task: URLSessionTask, didCompleteWithError error: Error?) {
            Task { @MainActor in
                await NoteAnswers.shared.drain()
                self.done?()
                self.done = nil
            }
        }
    }
    private static let hand = Hand()
    private static let line: URLSession = {
        let c = URLSessionConfiguration.background(withIdentifier: session)
        c.isDiscretionary = false
        c.sessionSendsLaunchEvents = true
        c.urlCache = nil
        return URLSession(configuration: c, delegate: hand, delegateQueue: .main)
    }()

    /// `after`: how long it has waited; the longer, the seldomer.
    static func ask(after: TimeInterval) {
        #if !targetEnvironment(macCatalyst)
        guard let url = URL(string: "http" + Macs.relay.dropFirst(2) + "/healthz") else { return }
        line.getAllTasks { all in
            guard all.allSatisfy({ $0.state != .running }) else { return }
            let t = line.downloadTask(with: url)
            t.earliestBeginDate = .now.addingTimeInterval(min(max(after / 2, 20), 1800))
            t.resume()
        }
        #endif
    }

    static func woken(_ done: @escaping () -> Void) {
        hand.done = done
        _ = line
    }
}
