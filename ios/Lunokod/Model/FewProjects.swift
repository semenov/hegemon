import Foundation

/// How many projects a computer has. Somebody with one doesn't choose among them, so the app opens in its chat, and the
/// list has no chat over all projects, no search and no project's name on every task (the user, Dec 25: docs/few-projects.md). Saved for each
/// computer: it's needed at launch, before the list has come.
struct FewProjects: Codable, Equatable {
    /// All, archived ones too: what came with the second project doesn't go when one is archived.
    var total: Int
    /// The only one, if it's one.
    var only: String?
    /// The chat of the only one that isn't archived, if it has one.
    var chat: String?

    init(_ chats: [ChatSummary], _ projects: [Project]) {
        let chats = chats.filter { !$0.isPlanning }
        let talked = Set(chats.map(\.project)), silent = projects.filter { !talked.contains($0.name) }
        let names = talked.union(silent.map(\.name))
        total = names.count
        only = total == 1 ? names.first : nil
        let live = chats.filter { $0.archived != true }
        chat = live.count == 1 && !silent.contains { $0.archived != true } ? live[0].id : nil
    }

    private static func key(_ mac: String) -> String { "fewProjects." + mac }

    static func saved(_ mac: String?) -> FewProjects? {
        mac.flatMap { UserDefaults.standard.data(forKey: key($0)) }.flatMap { try? JSONDecoder().decode(FewProjects.self, from: $0) }
    }

    static func save(_ few: FewProjects?, _ mac: String) {
        UserDefaults.standard.set(few.flatMap { try? JSONEncoder().encode($0) }, forKey: key(mac))
    }

    /// What's open as the app starts: the only project's chat. With several computers the list, it's the way to the others.
    @MainActor static let start: [String: [Route]] = {
        #if DEBUG
        if UserDefaults.standard.bool(forKey: "startAtList") { return [:] } // -startAtList YES: for the UI tests that begin there
        #endif
        guard Macs.all.count == 1, let mac = Macs.current?.id, let chat = saved(mac)?.chat else { return [:] }
        return [mac: [.chat(chat)]]
    }()
}

extension AppStore {
    /// One project or none; also while that isn't known yet, so that nothing shows for a moment and goes.
    var fewProjects: Bool { few.map { $0.total < 2 } ?? !projectsFailed }

    /// A project's name for a place where tasks of several may be together: nothing where there's only that one.
    func among(_ project: String) -> String? { few?.only == project ? nil : project }

    func countProjects() {
        guard listLoaded, projectsLoaded, let id = mac?.id else { return }
        let now = FewProjects(chats, projects)
        guard now != few else { return }
        few = now
        FewProjects.save(now, id)
    }
}
