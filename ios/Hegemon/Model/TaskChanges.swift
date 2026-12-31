import SwiftUI
import UIKit

// What a task changed (docs/files.md, What a task changed; backend/task_changes.go): its files, and in each the lines put in and taken out.

struct TouchedFile: Decodable, Hashable, Sendable {
    var path: String
    var state: FileState
    var secret: Bool?
    /// Lines.
    var add: Int?
    var del: Int?
}

/// In one repository; with `branch`, on that branch, not in the main line.
struct TouchedPart: Decodable, Hashable, Sendable {
    var repo: String?
    var branch: String?
    var files: [TouchedFile]
    var more: Int?
    /// Commits git no longer has.
    var gone: Int?
    /// Of very many commits only the last ones are known.
    var cut: Bool?
}

/// A file on its page: where it is among all of the task's.
struct TouchedPlace: Hashable { var part: Int; var file: Int }

@MainActor @Observable
final class TaskChanges {
    let chat: String
    let task: String
    private(set) var parts: [TouchedPart]?
    private(set) var problem: String?
    @ObservationIgnored private weak var store: AppStore?

    init(chat: String, task: String, store: AppStore) { (self.chat, self.task, self.store) = (chat, task, store) }

    var count: Int { (parts ?? []).reduce(0) { $0 + $1.files.count + ($1.more ?? 0) } }
    var add: Int { (parts ?? []).flatMap(\.files).reduce(0) { $0 + ($1.add ?? 0) } }
    var del: Int { (parts ?? []).flatMap(\.files).reduce(0) { $0 + ($1.del ?? 0) } }

    var places: [TouchedPlace] { (parts ?? []).enumerated().flatMap { p, part in part.files.indices.map { TouchedPlace(part: p, file: $0) } } }
    func file(_ at: TouchedPlace) -> (part: TouchedPart, file: TouchedFile)? {
        guard let parts, parts.indices.contains(at.part), parts[at.part].files.indices.contains(at.file) else { return nil }
        return (parts[at.part], parts[at.part].files[at.file])
    }

    func load() async {
        guard let store else { return }
        struct Answer: Decodable { let parts: [TouchedPart] }
        do {
            let data = try await store.call("GET", "/api/chats/\(chat)/taskchanges?todo=" + ChatModel.query(task), timeout: 60)
            let a = try await Task.detached { try JSONDecoder().decode(Answer.self, from: data) }.value
            problem = nil
            if a.parts != parts { parts = a.parts }
        } catch {
            if !Task.isCancelled { problem = error.localizedDescription }
        }
    }

    fileprivate func ask(_ part: TouchedPart, _ path: String, _ more: String) async throws -> FileChange {
        guard let store else { throw AppStore.StoreError.server(tr("Not connected", "Нет соединения")) }
        var q = "/api/chats/\(chat)/taskfile?todo=" + ChatModel.query(task) + "&path=" + ChatModel.query(path) + more
        if let r = part.repo { q += "&repo=" + ChatModel.query(r) }
        if let b = part.branch { q += "&branch=" + ChatModel.query(b) }
        let data = try await store.call("GET", q, timeout: 60)
        return try await Task.detached { try JSONDecoder().decode(FileChange.self, from: data) }.value
    }
}

struct FileChange: Decodable, Sendable {
    /// "text", "picture", "binary", "big", "secret".
    var kind: String
    var rev: String?
    var changed: Bool?
    /// Bytes before and after.
    var was: Int64?
    var size: Int64?
    /// The right to run was given or taken.
    var runs: Bool?
    var text: String?
    var next: Int64?
    var data: String?
}

/// One file's change as it's opened, a long one in parts as it's scrolled.
@MainActor @Observable
final class OpenedChange {
    let part: TouchedPart
    let file: TouchedFile
    private(set) var change: FileChange?
    /// As the server sends it: DiffSheet reads it.
    private(set) var text = ""
    private(set) var next: Int64?
    private(set) var old: UIImage?
    private(set) var new: UIImage?
    /// Neither came, or they can't be drawn.
    private(set) var noPicture = false
    private(set) var problem: String?
    @ObservationIgnored private var unlocked = false
    @ObservationIgnored private var busy = false
    @ObservationIgnored private let of: TaskChanges

    init(_ part: TouchedPart, _ file: TouchedFile, of: TaskChanges) { (self.part, self.file, self.of) = (part, file, of) }

    private func ask(_ more: String) async throws -> FileChange { try await of.ask(part, file.path, (unlocked ? "&open=1" : "") + more) }

    func unlock() async {
        unlocked = true
        change = nil
        await load()
    }

    /// Until it's there: the connection may be on its way.
    func load() async {
        while change == nil, !Task.isCancelled {
            guard !busy else { return }
            busy = true
            do {
                let c = try await ask("")
                (text, next, problem) = (c.text ?? "", c.next, nil)
                change = c
                busy = false
                if c.kind == "picture" { await pictures() }
            } catch {
                busy = false
                if !Task.isCancelled { problem = error.localizedDescription }
                try? await Task.sleep(for: .seconds(3))
            }
        }
    }

    private func pictures() async {
        func side(_ s: String) async -> UIImage? {
            guard let d = try? await ask("&side=" + s).data else { return nil }
            return await Task.detached { Data(base64Encoded: d).flatMap { UIImage(data: $0) } }.value
        }
        if file.state != .added { old = await side("old") }
        if file.state != .deleted { new = await side("new") }
        noPicture = old == nil && new == nil
    }

    func loadNext() async {
        guard !busy, let from = next, let rev = change?.rev else { return }
        busy = true
        let p = try? await ask("&from=\(from)&rev=" + rev)
        busy = false
        guard let p else { return }
        if p.changed == true { // the task went on meanwhile
            change = nil
            await load()
            return
        }
        text += p.text ?? ""
        next = p.next
    }
}

extension AppStore {
    /// API 13 (docs/versions.md).
    var showsChanges: Bool { server?.can("task_changes") == true }
}
