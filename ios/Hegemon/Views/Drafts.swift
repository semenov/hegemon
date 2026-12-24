import Foundation

/// Text typed in a composer and not sent, per chat (a new chat's per project), so it's there
/// again when the chat opens (the user asked, Dec 11). Kept on the device, across launches.
enum Drafts {
    private static let key = "composerDrafts"

    static func text(_ id: String) -> String? {
        (UserDefaults.standard.dictionary(forKey: key) as? [String: String])?[id]
    }

    static func keep(_ text: String, for id: String) {
        var all = UserDefaults.standard.dictionary(forKey: key) as? [String: String] ?? [:]
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ? nil : text
        guard all[id] != t else { return }
        all[id] = t
        UserDefaults.standard.set(all, forKey: key)
    }
}
