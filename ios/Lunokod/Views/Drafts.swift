import CryptoKit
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
        // What was on its way when the app was closed: whether it got there isn't known, so it's in its box again.
        if let going = d.dictionary(forKey: goingKey) as? [String: String], !going.isEmpty {
            let typed = d.dictionary(forKey: name) as? [String: String] ?? [:]
            d.set(typed.merging(going) { t, was in Quote.together(was, t) }, forKey: name)
            d.removeObject(forKey: goingKey)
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

    /// Which of the secrets are for all projects, by their places, as a message says it.
    var sharedSecrets: [Int] { secrets.indices.filter { secrets[$0].shared } }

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
    static let changed = Notification.Name("lunokod.draftChanged")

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
        going(id, text)
        let error = await Behind.finish("draft", call)
        going(id, nil)
        trouble[id] = error
        if error == nil { made(id) } else { putBack(text, e, in: id) }
        return error
    }

    static func putBack(_ text: String, _ e: Enclosed, in id: String) {
        keep(Quote.together(text, self.text(id) ?? ""), for: id)
        keep(e + enclosed(id), for: id)
        NotificationCenter.default.post(name: changed, object: id, userInfo: ["back": Quote.split(text).words])
    }

    /// Why the last try from this box didn't work, for a screen opened after it.
    private(set) static var trouble: [String: String] = [:]

    private static let goingKey = "composerGoing"
    private static func going(_ id: String, _ text: String?) {
        _ = key // what the last start left is taken first
        var all = UserDefaults.standard.dictionary(forKey: goingKey) as? [String: String] ?? [:]
        all[id] = text?.isEmpty == true ? nil : text
        UserDefaults.standard.set(all, forKey: goingKey)
    }

    // MARK: The same thing sent again

    private static let triedKey = "composerTried"
    private static func tried(_ id: String, _ what: [String]?) {
        var all = UserDefaults.standard.dictionary(forKey: triedKey) as? [String: [String]] ?? [:]
        guard all[id] != what else { return }
        all[id] = what
        UserDefaults.standard.set(all, forKey: triedKey)
    }

    /// It's there: the same words again are something new.
    static func made(_ id: String) { tried(id, nil) }

    /// The boxes tried since the app was opened.
    private static var triedNow: Set<String> = []
    /// Closed on the way, the app has only the words left in the box, not what was attached: the same words within a day are that same message.
    private static let day: TimeInterval = 86_400

    /// The `client_id` for a try from this box: the same as the last time while it's the same that's sent, so that a chat whose making
    /// was heard of only by the computer isn't made twice. `send` forgets it once it's there (`made`).
    static func clientID(_ text: String, _ e: Enclosed, for id: String) -> String {
        func hash(_ what: [String]) -> String { SHA256.hash(data: Data(what.joined(separator: "\n").utf8)).map { String(format: "%02x", $0) }.joined() }
        let whole = hash([text] + e.images.map(\.id.uuidString) + e.files.map(\.id.uuidString) + e.secrets.map(\.id.uuidString)), words = hash([text])
        let first = triedNow.insert(id).inserted
        if let was = (UserDefaults.standard.dictionary(forKey: triedKey) as? [String: [String]])?[id], was.count >= 2 {
            if was[0] == whole { return was[1] }
            if first, e.isEmpty, was.count == 4, was[2] == words, let at = TimeInterval(was[3]), Date.now.timeIntervalSince1970 - at < day {
                tried(id, [whole, was[1], words, was[3]]) // and the try after this one
                return was[1]
            }
        }
        let new = UUID().uuidString
        tried(id, [whole, new, words, String(Date.now.timeIntervalSince1970)])
        return new
    }

    #if DEBUG
    /// As after a new start (LunokodTests).
    static func startAnew() { (triedNow, enclosed) = ([], [:]) }
    #endif
}
