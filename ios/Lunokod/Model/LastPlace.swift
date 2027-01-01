import Foundation

/// Where a dictation from outside goes unless another place is tapped: the chat that was last on the screen, or the place it last went to.
enum LastPlace {
    private static func key(_ computer: String) -> String { "dictate.last." + computer }
    /// A chat's ID or a `SharePlace`'s.
    static func keep(_ id: String, on computer: String?) {
        if let computer { UserDefaults.standard.set(id, forKey: key(computer)) }
    }
    static func of(_ computer: String, among all: [SharePlace]) -> SharePlace? { pick(UserDefaults.standard.string(forKey: key(computer)), among: all) }
    /// Nothing kept, or it's gone: the project that moved last.
    static func pick(_ id: String?, among all: [SharePlace]) -> SharePlace? {
        all.first { id != nil && ($0.chat == id || $0.id == id) } ?? all.first { $0.kind == .project } ?? all.first
    }
}
