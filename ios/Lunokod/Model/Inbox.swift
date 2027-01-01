import SwiftUI

// What waits for you, from all the projects, and the comments under it (backend/inbox.go, threads.go, comments.go; hgm-bhm8v2).

/// Who wrote it, as the server saw it (backend/author.go).
struct Author: Codable, Equatable, Hashable, Sendable {
    /// user | agent | chat | topic | hq | task | project | program | app | unknown
    var kind: String
    var name: String?
    var engine: String?
    var key: String?

    static let user = Author(kind: "user")
    static let app = Author(kind: "app")
}

/// The parts of a question, for somebody who has read nothing else (backend/brief.go).
struct Brief: Codable, Equatable, Sendable {
    var happened: String?
    var kind: String?
    var need: String?
    var then: String?
    var advice: String?
    /// A key to give in place of an answer, or a secret for you (SecretCards.swift).
    var secret: SecretOnCard?
}

/// A line of the inbox.
struct InboxEntry: Codable, Equatable, Sendable, Identifiable {
    var id: String
    /// question | ask | task | stopped | notice | signin
    var kind: String
    /// decide | allow | do | know
    var need: String
    var at: Double
    var chat: String
    var project: String
    var projectRu: String?
    var topic: Bool?
    var item: String?
    var task: String?
    var key: String?
    var title: String?
    var failed: Bool?
    var question: String
    var questionRu: String?
    var replies: [String]?
    var brief: Brief?
    var pictures: [QuestionPicture]?
    var command: String?
    /// The agent to sign in to on the computer (backend/agent_login.go).
    var signin: String?
    var by: Author
    var comments: Int?
    /// A comment is being answered.
    var busy: Bool?

    var closed: Double?
    /// answered | allowed | denied | dropped | taken | gone | read
    var how: String?
    var answer: String?
    var who: Author?
    var why: String?
    var whyRu: String?

    enum CodingKeys: String, CodingKey {
        case id, kind, need, at, chat, project, topic, item, task, key, title, failed, question, replies, brief, pictures, command, signin, by, comments, busy, closed, how, answer, who, why
        case projectRu = "project_ru", questionRu = "question_ru", whyRu = "why_ru"
    }

    private func own(_ s: String, _ ru: String?) -> String { ServerText.own(s, ru) }
    /// Its row under Closed is another than the one that waited.
    var closedRow: String { "closed/" + id }
    var asks: String { own(question, questionRu) }
    /// The project's name as the app says it: HQ isn't a project.
    var place: String { project.isEmpty ? ChatMeta.planning : own(project, projectRu) }
    var reason: String? { why.map { own($0, whyRu) } }
    var date: Date { Date(timeIntervalSince1970: at / 1000) }
    var closedDate: Date? { closed.map { Date(timeIntervalSince1970: $0 / 1000) } }
    /// It waits for something of yours; a notice is only to be read.
    var waits: Bool { need != "know" && closed == nil }

    /// What's needed, in two words, the same everywhere.
    var needs: String {
        switch need {
        case "allow": tr("Allow or not", "Нужно разрешение")
        case "do": tr("To do by hand", "Нужно сделать вам")
        case "know": tr("To know", "Просто знать")
        default: failed == true ? tr("Didn't go through", "Не получилось") : tr("To decide", "Нужно решение")
        }
    }
    var icon: String {
        switch need {
        case "allow": "lock.open"
        case "do": "hand.point.up.left"
        case "know": "info.circle"
        default: failed == true ? "exclamationmark.triangle" : "questionmark"
        }
    }

    /// How it ended.
    var ended: String? {
        guard closed != nil else { return nil }
        let said = (answer ?? "").trimmingCharacters(in: .whitespacesAndNewlines)
        switch how {
        case "allowed": return tr("You allowed it", "Вы разрешили")
        case "denied": return tr("You didn't allow it", "Вы не разрешили")
        case "answered":
            if let who { return tr("Answered by \(who.words)", "Ответ дал \(who.words)") + (said.isEmpty ? "" : ": " + said) }
            return said.isEmpty ? tr("You answered", "Вы ответили") : tr("You: \(said)", "Вы: \(said)")
        case "dropped": return tr("You put it away", "Вы сняли вопрос")
        case "read": return tr("Read", "Прочитано")
        case "taken": return tr("Taken back by the agent", "Агент снял вопрос") + (reason.map { $0.isEmpty ? "" : ": " + $0 } ?? "")
        default: return reason.flatMap { $0.isEmpty ? nil : $0 } ?? tr("Not needed any more", "Больше не нужно")
        }
    }
    var endedIcon: String {
        switch how {
        case "allowed", "answered": "checkmark"
        case "denied": "hand.raised"
        case "read": "eye"
        default: "minus"
        }
    }
}

/// What comes with the list: all that's open, and when the history last grew.
struct InboxRows: Decodable, Equatable, Sendable {
    @RowByRow var open: [InboxEntry]
    var history: Double?
    var waiting: [InboxEntry] { open.filter(\.waits) }
}

/// Something under a question or a task: said, or happened (backend/comments.go).
struct Comment: Decodable, Equatable, Identifiable, Sendable {
    var id: String
    var at: Double
    var by: Author
    /// say | ask | report | failed | edit | event | step
    var kind: String
    var text: String?
    var textRu: String?
    /// edit: before.
    var was: String?
    var with: Attached?
    /// Of yours: queued, sending, failed.
    var state: String?
    /// Handed on by a chat.
    var passed: Bool?
    /// It decided the matter.
    var decided: Bool?
    var event: TaskEvent?

    enum CodingKeys: String, CodingKey { case id, at, by, kind, text, was, with, state, passed, decided, event, textRu = "text_ru" }

    var date: Date { Date(timeIntervalSince1970: at / 1000) }
    var words: String { ServerText.own(text ?? "", textRu) }
    var isTalk: Bool { !["event", "step"].contains(kind) }
}

extension AppStore {
    struct InboxPage: Decodable { @RowByRow var rows: [InboxEntry]; let more: Bool }
    struct EntryWhole: Decodable {
        let entry: InboxEntry, item: Item?, comments: [Comment]?
        private enum Keys: String, CodingKey { case entry, item, comments }
        init(from d: Decoder) throws {
            let c = try d.container(keyedBy: Keys.self)
            entry = try c.decode(InboxEntry.self, forKey: .entry)
            item = c.ifReadable(.item); comments = c.rows(.comments)
        }
    }

    /// Those that wait for you; `chat`: of that project alone.
    func waiting(in chat: String? = nil) -> [InboxEntry] {
        (inbox?.waiting ?? []).filter { !closedHere.contains($0.id) && (chat == nil || $0.chat == chat) }
    }

    private func query(_ s: String) -> String { s.addingPercentEncoding(withAllowedCharacters: .alphanumerics) ?? s }

    func inboxHistory(before: String = "") async throws -> InboxPage {
        try Coding.decoder.decode(InboxPage.self, from: try await call("GET", "/api/inbox?before=" + query(before)))
    }

    func inboxEntry(_ id: String) async throws -> EntryWhole {
        try Coding.decoder.decode(EntryWhole.self, from: try await call("GET", "/api/inbox/entry?id=" + query(id)))
    }

    func comments(chat: String, todo: String) async throws -> [Comment] {
        struct R: Decodable { @RowByRow var comments: [Comment] }
        return try Coding.decoder.decode(R.self, from: try await call("GET", "/api/chats/\(chat)/comments?todo=" + query(todo), timeout: 40)).comments
    }

    /// A word under a question. It asks back, or decides: the agent tells which.
    func comment(chat: String, item: String, _ text: String, _ with: Enclosed, clientID: String) async throws {
        var refs: [[String: Any]] = []
        for f in with.files { refs.append(try await upload(f)) }
        try await call("POST", "/api/chats/\(chat)/comment", body: ["question": item, "text": text, "client_id": clientID, "images": with.images.map(\.json),
                                                                   "files": refs, "secrets": with.secrets.map(\.value), "shared_secrets": with.sharedSecrets], timeout: with.files.isEmpty ? 40 : 300)
    }

    /// Your answer, by a button; what the inbox then says, the computer tells.
    func answer(_ e: InboxEntry, _ reply: String) async -> String? {
        if let no = await Consent.shared.stops(engine(of: e)) { return no }
        let cid = SameAgain.id(e.id, reply)
        let error = await closing(e) {
            switch e.kind {
            case "task": try await call("POST", "/api/chats/\(e.chat)/answertodo", body: ["id": e.task ?? "", "text": reply, "client_id": cid], timeout: 40)
            default: try await call("POST", "/api/chats/\(e.chat)/messages", body: ["text": reply, "client_id": cid, "answers": e.item ?? ""], timeout: 40)
            }
        }
        if error == nil { SameAgain.arrived(e.id) }
        return error
    }

    /// A request for a permission, or an agent's question tool.
    func answer(_ e: InboxEntry, _ ask: Item, allow: Bool, answers: [String: String]? = nil) async -> String? {
        if answers != nil, let no = await Consent.shared.stops(engine(of: e)) { return no }
        return await closing(e) {
            var body: [String: Any] = ["request_id": ask.requestId ?? "", "allow": allow]
            if let answers { body["answers"] = answers }
            try await call("POST", "/api/chats/\(e.chat)/answer", body: body, timeout: 40)
        }
    }

    /// Away with it, unanswered.
    func drop(_ e: InboxEntry) async -> String? {
        await closing(e) { try await call("POST", "/api/chats/\(e.chat)/question", body: ["id": e.item ?? ""], timeout: 40) }
    }

    /// The tasks that stopped go on.
    func goOn(_ e: InboxEntry) async -> String? {
        await closing(e) { try await call("POST", "/api/chats/\(e.chat)/auto", body: ["on": true], timeout: 40) }
    }

    func read(_ e: InboxEntry) async { _ = await closing(e) { try await call("POST", "/api/inbox/read", body: ["id": e.id]) } }

    /// Gone from the lists at once, back if the computer didn't take it.
    private func closing(_ e: InboxEntry, _ go: () async throws -> Void) async -> String? {
        withAnimation(.snappy) { _ = closedHere.insert(e.id) }
        NoteAnswers.shared.drop(entry: e.id) // one from a notification that hasn't gone yet: this one counts
        do {
            try await go()
            return nil
        } catch {
            withAnimation(.snappy) { _ = closedHere.remove(e.id) }
            return error.localizedDescription
        }
    }

    func show(inbox i: InboxRows?) {
        guard let i, i != inbox else { return }
        withAnimation(listLoaded ? .snappy : nil) { inbox = i }
        closedHere.formIntersection(i.open.map(\.id))
        Push.shared.clear(but: Set(i.open.map(\.id)))
    }
}
