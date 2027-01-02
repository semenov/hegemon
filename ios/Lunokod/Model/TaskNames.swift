import Foundation
import Observation

/// What the tasks of the computer on the screen are called, by key: in a text the title stands in place of the number (TaskKey; hgm-nxkxb5,
/// backend/task_names.go). One that isn't here, another computer's say, stays a number.
@Observable final class TaskNames {
    nonisolated(unsafe) static let shared = TaskNames()

    @ObservationIgnored private var names: [String: String] = [:]
    /// Those some text has asked about.
    @ObservationIgnored private var wanted: Set<String> = []
    @ObservationIgnored private let lock = NSLock() // texts are also built off the main thread
    /// Goes up only when one of these has another name, so a new task doesn't draw every text again.
    private(set) var revision = 0

    /// A view that asks here is drawn again once the name is known.
    func name(_ key: String) -> String? {
        _ = revision
        return lock.withLock {
            wanted.insert(key)
            return names[key]
        }
    }

    func update(_ new: [String: String]) {
        let seen = lock.withLock {
            let changed = wanted.contains { names[$0] != new[$0] }
            names = new
            return changed
        }
        guard seen else { return }
        revision += 1
        TableBlock.clearCache()
    }

    /// As the server's: a title is a few words, whatever somebody has written there.
    static func short(_ name: String) -> String {
        let s = name.split(whereSeparator: \.isWhitespace).joined(separator: " ")
        return s.count > 80 ? s.prefix(79) + "…" : s
    }
}

/// What a computer has told of its tasks' names, kept on the device: the texts have them at once, and only what's new is asked for.
struct KeptNames: Codable {
    var names: [String: String] = [:]
    /// Up to when, by the computer's clock.
    var at: Double = 0

    private static func file(_ mac: String) -> URL {
        URL.cachesDirectory.appendingPathComponent("task-names-\(mac.filter { $0.isLetter || $0.isNumber }).json")
    }

    static func of(_ mac: String?) -> KeptNames {
        guard let mac, let d = try? Data(contentsOf: file(mac)) else { return KeptNames() }
        return (try? JSONDecoder().decode(KeptNames.self, from: d)) ?? KeptNames()
    }

    func keep(_ mac: String?) {
        guard let mac else { return }
        Task.detached(priority: .utility) { try? JSONEncoder().encode(self).write(to: Self.file(mac), options: .atomic) }
    }
}

extension AppStore {
    /// The names as the texts get them: the kept ones, and over them the list's, which has each change first.
    func syncTaskNames() {
        guard self === Computers.shared.current else { return }
        if keptNames == nil { keptNames = KeptNames.of(mac?.id) }
        var all = keptNames?.names ?? [:]
        for r in allTasks { if let k = r.todo.key { all[k] = TaskNames.short(r.todo.name) } }
        TaskNames.shared.update(all)
    }

    /// Asks for what's new, each time the whole list has come: then the connection is new.
    func loadTaskNames() {
        guard self === Computers.shared.current, server?.can("task_names") == true, namesAsked == nil else { return }
        if keptNames == nil { keptNames = KeptNames.of(mac?.id) }
        namesAsked = Task {
            defer { namesAsked = nil }
            guard let d = try? await call("GET", "/api/tasks/names?since=\(Int(keptNames?.at ?? 0))"),
                  let new = try? JSONDecoder().decode(KeptNames.self, from: d) else { return }
            guard new.at != keptNames?.at || !new.names.allSatisfy({ keptNames?.names[$0] == $1 }) else { return }
            keptNames?.names.merge(new.names) { _, n in n }
            keptNames?.at = new.at
            keptNames?.keep(mac?.id)
            syncTaskNames()
        }
    }

    /// The computer has no such task any more: its number again.
    func forgetName(_ key: String) {
        guard keptNames?.names.removeValue(forKey: key) != nil else { return }
        keptNames?.keep(mac?.id)
        syncTaskNames()
    }
}
