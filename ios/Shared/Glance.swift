import Foundation
import Security

/// How the work goes on a computer, for what's shown while the app is closed: the widget and the lock screen (backend/note_answer.go, live.go;
/// docs/lock-screen.md). It comes sealed, as notifications do.
struct Glance: Codable, Equatable, Sendable {
    struct Work: Codable, Equatable, Sendable, Hashable {
        var chat: String
        /// nil: the chat itself is answering.
        var task: String?
        var project: String
        var title: String?
        var step: String?
        var since: Double?
    }
    struct Ask: Codable, Equatable, Sendable, Hashable {
        var entry: String
        var chat: String
        var project: String
        var text: String
    }
    var at: Double
    /// When this stretch of work began.
    var since: Double?
    var working = 0
    var talking = 0
    var waiting = 0
    var tasks: [Work]?
    var asks: [Ask]?

    /// All but the time.
    func says(_ o: Glance?) -> Bool {
        guard var o else { return false }
        o.at = at
        return o == self
    }
}

/// What a tap on a row opens: `hegemon://open?...`, the same as a tap on a notification.
struct OpenLink: Equatable {
    var mac: String?, chat: String?, task: String?, entry: String?

    var url: URL {
        var c = URLComponents()
        (c.scheme, c.host) = ("hegemon", "open")
        c.queryItems = [("mac", mac), ("chat", chat), ("task", task), ("entry", entry)].compactMap { k, v in v.map { URLQueryItem(name: k, value: $0) } }
        return c.url ?? URL(string: "hegemon://open")!
    }

    init(mac: String? = nil, chat: String? = nil, task: String? = nil, entry: String? = nil) { (self.mac, self.chat, self.task, self.entry) = (mac, chat, task, entry) }
    init?(_ url: URL) {
        guard url.scheme == "hegemon", url.host == "open", let c = URLComponents(url: url, resolvingAgainstBaseURL: false) else { return nil }
        func get(_ k: String) -> String? { c.queryItems?.first { $0.name == k }?.value.flatMap { $0.isEmpty ? nil : $0 } }
        (mac, chat, task, entry) = (get("mac"), get("chat"), get("task"), get("entry"))
    }
}

#if !targetEnvironment(macCatalyst)
/// The last glance of each computer, and the app's language, where the widget and the notification extension find them: in the keychain group they
/// share, as the keys of notifications are, so it's encrypted on the disk too and there on a locked phone.
enum GlanceBoard {
    private static let service = "ai.semenov.hegemon.glance", language = "language"
    private static func query(_ account: String?) -> [String: Any] {
        var q: [String: Any] = [kSecClass as String: kSecClassGenericPassword, kSecAttrService as String: service,
                                kSecAttrAccessGroup as String: Bundle.main.object(forInfoDictionaryKey: "PushKeychainGroup") as? String ?? ""]
        if let account { q[kSecAttrAccount as String] = account }
        return q
    }

    private static func get(_ account: String) -> Data? {
        var out: AnyObject?
        return SecItemCopyMatching(query(account).merging([kSecReturnData as String: true]) { $1 } as CFDictionary, &out) == errSecSuccess ? out as? Data : nil
    }
    private static func set(_ data: Data, for account: String) {
        let s = SecItemUpdate(query(account) as CFDictionary, [kSecValueData as String: data] as CFDictionary)
        guard s == errSecItemNotFound else { return }
        SecItemAdd(query(account).merging([kSecValueData as String: data, kSecAttrAccessible as String: kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly]) { $1 } as CFDictionary, nil)
    }

    static func glance(_ mac: String) -> Glance? { get(mac).flatMap { try? JSONDecoder().decode(Glance.self, from: $0) } }

    /// False if there's a later one already, or the same: then nothing has to be drawn anew.
    @discardableResult
    static func keep(_ g: Glance, of mac: String) -> Bool {
        let was = glance(mac)
        // A later one from the future: the computer's clock was set back, and the widget would stand still until that time comes.
        if let was, was.at > g.at, was.at < Date().timeIntervalSince1970 + 120 { return false }
        guard let data = try? JSONEncoder().encode(g) else { return false }
        set(data, for: mac)
        return !g.says(was)
    }

    static func forget(_ mac: String) { SecItemDelete(query(mac) as CFDictionary) }

    static var all: [(mac: String, glance: Glance)] {
        var out: AnyObject?
        let q = query(nil).merging([kSecReturnAttributes as String: true, kSecReturnData as String: true, kSecMatchLimit as String: kSecMatchLimitAll]) { $1 }
        guard SecItemCopyMatching(q as CFDictionary, &out) == errSecSuccess, let rows = out as? [[String: Any]] else { return [] }
        return rows.compactMap { r in
            guard let mac = r[kSecAttrAccount as String] as? String, mac != language, let d = r[kSecValueData as String] as? Data,
                  let g = try? JSONDecoder().decode(Glance.self, from: d) else { return nil }
            return (mac, g)
        }.sorted { $0.mac < $1.mac }
    }

    /// The app's language: the extensions would go by the phone's.
    static var tongue: Tongue {
        get { (get(language).map { String(decoding: $0, as: UTF8.self) } ?? ForTheCard.read()?.tongue).flatMap(Tongue.init) ?? Tongue.first(of: Locale.preferredLanguages) }
        set { ForTheCard.change { $0.tongue = newValue.rawValue }; let d = Data(newValue.rawValue.utf8); if get(language) != d { set(d, for: language) } }
    }
}
#endif
