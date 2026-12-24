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

/// What's attached to a message that isn't sent yet.
struct Enclosed {
    var images: [Attachment] = []
    var files: [FileAttachment] = []
    var secrets: [SecretAttachment] = []

    var isEmpty: Bool { images.isEmpty && files.isEmpty && secrets.isEmpty }
    static func + (a: Enclosed, b: Enclosed) -> Enclosed {
        Enclosed(images: a.images + b.images, files: a.files + b.files, secrets: a.secrets + b.secrets)
    }
}

/// What's attached beside the text: only until the app is closed (a secret isn't to be written on the phone). So it
/// outlives its screen, and a screen can take what's in its box: a tap on a task's ready answer sends that along.
extension Drafts {
    private static var enclosed: [String: Enclosed] = [:]
    /// A box's draft was changed from outside; the object is its id.
    static let changed = Notification.Name("hegemon.draftChanged")

    static func enclosed(_ id: String) -> Enclosed { enclosed[id] ?? Enclosed() }

    static func keep(_ e: Enclosed, for id: String) { enclosed[id] = e.isEmpty ? nil : e }

    /// Empties the box, for someone else to send what was in it.
    static func take(_ id: String) -> (text: String, enclosed: Enclosed) {
        let was = (text(id) ?? "", enclosed(id))
        keep("", for: id)
        keep(Enclosed(), for: id)
        NotificationCenter.default.post(name: changed, object: id)
        return was
    }

    /// Sends it by `call`; if that didn't work, it's back in the box, before what was typed meanwhile. The error, if any.
    static func send(_ text: String, _ e: Enclosed, from id: String, by call: () async -> String?) async -> String? {
        guard let error = await call() else { return nil }
        let typed = self.text(id) ?? ""
        keep([text, typed].filter { !$0.isEmpty }.joined(separator: "\n\n"), for: id)
        keep(e + enclosed(id), for: id)
        NotificationCenter.default.post(name: changed, object: id)
        return error
    }
}
