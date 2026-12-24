import Foundation

/// Text typed in a composer and not sent, per chat (a new chat's per project), so it's there
/// again when the chat opens (the user asked, Dec 11). Kept on the device, across launches. The id begins with
/// the computer's ("<computer>|<chat>", `Composer.draftKey`): two of them may have a project of the same name.
@MainActor enum Drafts {
    private static let key: String = {
        // Until Dec 25 there was no computer in it: those are the one's on the screen.
        let name = "composerDrafts", d = UserDefaults.standard
        if let all = d.dictionary(forKey: name) as? [String: String], let mac = Macs.current?.id, all.keys.contains(where: { !$0.contains("|") }) {
            d.set(Dictionary(all.map { ($0.key.contains("|") ? $0.key : mac + "|" + $0.key, $0.value) }, uniquingKeysWith: { a, _ in a }), forKey: name)
        }
        return name
    }()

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
