import Foundation

// Hints for somebody who has only begun (docs/few-projects.md, Hints for somebody new). Each comes from how things are, so
// there's no mode and no setting: who has talked in a project, or finished a task, never sees them.

extension AppStore {
    /// Nothing said in any project yet, on the only computer there is. False until that's known.
    var nothingSaid: Bool { listLoaded && Computers.shared.all.count < 2 && !chats.contains { !$0.isPlanning } }
    /// There's a conversation, or this isn't the first computer: then it's plain what a notification would be about (Push.enable).
    var somethingSaid: Bool { listLoaded && (Computers.shared.all.count > 1 || !chats.isEmpty || topics?.isEmpty == false) }
}

/// The task under whose card it says that the work goes on apart and one can go on writing: the very first one, till it's over.
/// Kept on the device: a second task comes soon, often in the same answer, and the hint has to stay where it was.
@MainActor @Observable final class FirstTask {
    static let shared = FirstTask()
    private var ids: [String: String] = UserDefaults.standard.dictionary(forKey: "firstTask") as? [String: String] ?? [:]

    func has(_ id: String, _ store: AppStore?) -> Bool { store?.mac.map { ids[$0.id] == id } ?? false }

    func look(_ store: AppStore?) {
        guard let store, let mac = store.mac?.id, ids[mac] == nil, store.listLoaded, Computers.shared.all.count < 2 else { return }
        let all = store.allTasks.map(\.todo)
        guard !all.isEmpty else { return }
        // "": somebody who has finished tasks already, on a new device too. For good.
        let first = all.allSatisfy { $0.done == nil } ? all.min { ($0.created ?? 0, $0.id) < ($1.created ?? 0, $1.id) } : nil
        ids[mac] = first?.id ?? ""
        UserDefaults.standard.set(ids, forKey: "firstTask")
    }
}
