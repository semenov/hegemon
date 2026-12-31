import CryptoKit
import Foundation
import Security

/// What a notification says, encrypted by the computer (backend/push.go) for this phone, so that neither the relay,
/// which hands it to Apple, nor Apple can read it. In the app and in its notification extension.
///
/// The key comes from the two keys that pairing left on both sides, so nothing has to be sent for it. The app works
/// it out and leaves it in a keychain group shared with the extension, which has no use for the phone's own key.
struct PushBox: Decodable {
    var title: String
    var body: String
    var chat: String?
    var task: String?
    /// The line of the inbox it's about.
    var entry: String?
    /// How it can be answered here (NoteButtons.swift): pick | allow | go | say, where the answer goes, the ready answers.
    var `do`: String?
    var to: String?
    var picks: [String]?
    /// Which agent an answer goes to; none from a server before Dec 31.
    var agent: String?
    /// How the work goes, for the widget.
    var glance: Glance?
    /// Its picture, in the relay's store, sealed with a key of its own.
    var pic: Pic?

    struct Pic: Decodable { var url: String; var key: String; var token: String }

    static func key(phone: Curve25519.KeyAgreement.PrivateKey, macKey: Data) -> Data? {
        guard let mac = try? Curve25519.KeyAgreement.PublicKey(rawRepresentation: macKey),
              let shared = try? phone.sharedSecretFromKeyAgreement(with: mac) else { return nil }
        return shared.hkdfDerivedSymmetricKey(using: SHA256.self, salt: Data(), sharedInfo: Data("hegemon-push-v1".utf8), outputByteCount: 32)
            .withUnsafeBytes { Data($0) }
    }

    /// `box` is base64 of nonce ‖ ciphertext ‖ tag, bound to the computer's ID.
    static func open(_ box: String, mac: String, key: Data) -> PushBox? { open(box, mac: mac, key: key, as: PushBox.self) }

    static func open<T: Decodable>(_ box: String, mac: String, key: Data, as: T.Type) -> T? { try? unseal(box, mac: mac, key: key, as: T.self) }

    private static func unseal<T: Decodable>(_ box: String, mac: String, key: Data, as: T.Type) throws -> T {
        guard let data = Data(base64Encoded: box), let sealed = try? ChaChaPoly.SealedBox(combined: data) else { throw Unopened.Why("not a box, \(box.utf8.count) bytes") }
        guard let plain = try? ChaChaPoly.open(sealed, using: SymmetricKey(data: key), authenticating: Data(mac.utf8)) else { throw Unopened.Why("sealed with another key") }
        do { return try JSONDecoder().decode(T.self, from: plain) } catch { throw Unopened.Why("not understood: \(Unopened.place(error))") }
    }

    #if !targetEnvironment(macCatalyst)
    /// Opened with the key that's kept here. If it can't be, the reason is left for the app's log: on the screen there's only a general line then.
    static func open<T: Decodable>(_ box: String, mac: String, as: T.Type, by who: String) -> T? {
        switch tried(box, mac: mac, as: T.self) {
        case .success(let t): return t
        case .failure(let e): Unopened.note(who, e.text); return nil
        }
    }

    static func tried<T: Decodable>(_ box: String, mac: String, as: T.Type) -> Result<T, Unopened.Why> {
        let (key, status) = PushKeys.read(mac)
        guard let key else { return .failure(.init("no key (\(status))")) }
        do { return .success(try unseal(box, mac: mac, key: key, as: T.self)) } catch { return .failure(error as? Unopened.Why ?? .init("?")) }
    }
    #endif

    /// The same made here: what the app itself puts on the lock screen looks as if the computer had sent it.
    static func seal<T: Encodable>(_ what: T, mac: String, key: Data) -> String? {
        guard let plain = try? JSONEncoder().encode(what) else { return nil }
        return try? ChaChaPoly.seal(plain, using: SymmetricKey(data: key), authenticating: Data(mac.utf8)).combined.base64EncodedString()
    }
}

#if !targetEnvironment(macCatalyst) // the Mac app gets no notifications
/// The keys of `PushBox`, one per computer, where the extension finds them, also on a locked phone
/// (not before it's first unlocked after a restart: then the notification keeps its general text).
enum PushKeys {
    private static func query(_ mac: String) -> [String: Any] {
        [kSecClass as String: kSecClassGenericPassword,
         kSecAttrService as String: "ai.semenov.hegemon.push",
         kSecAttrAccount as String: mac,
         // With the team's prefix, which only the build knows (project.yml).
         kSecAttrAccessGroup as String: Bundle.main.object(forInfoDictionaryKey: "PushKeychainGroup") as? String ?? ""]
    }

    static func get(_ mac: String) -> Data? { read(mac).key }

    /// From the keychain, else from the file: what draws the lock screen may read only that (ForTheCard).
    static func read(_ mac: String) -> (key: Data?, status: OSStatus) {
        let (key, status) = kept(mac)
        return (key ?? ForTheCard.read()?.keys[mac], status)
    }

    private static func kept(_ mac: String) -> (Data?, OSStatus) {
        var out: AnyObject?
        let q = query(mac).merging([kSecReturnData as String: true]) { $1 }
        let s = SecItemCopyMatching(q as CFDictionary, &out)
        return (s == errSecSuccess ? out as? Data : nil, s)
    }

    /// The error, or 0.
    static func set(_ key: Data, for mac: String) -> OSStatus {
        ForTheCard.change { $0.keys[mac] = key }
        if kept(mac).0 == key { return errSecSuccess }
        SecItemDelete(query(mac) as CFDictionary)
        let q = query(mac).merging([kSecValueData as String: key,
                                    kSecAttrAccessible as String: kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly]) { $1 }
        return SecItemAdd(q as CFDictionary, nil)
    }

    static func delete(_ mac: String) {
        ForTheCard.change { $0.keys[mac] = nil }
        SecItemDelete(query(mac) as CFDictionary)
    }
}

#endif

/// The notifications' keys and the app's language once more, in the folder the app shares with its extensions. On a real iPhone iOS keeps what draws
/// a Live Activity away from the keychain (errSecNotAvailable; a simulator doesn't); that folder it may read, not write. As
/// in the keychain: encrypted on the disk until the first unlock, in no backup. Only the app writes it. docs/lock-screen.md
struct ForTheCard: Codable, Equatable {
    var keys: [String: Data] = [:]
    var tongue: String?

    private static func file(_ dir: URL?) -> URL? { dir?.appendingPathComponent("card/card.json") }

    static func read(_ dir: URL? = AppGroup.folder) -> ForTheCard? {
        file(dir).flatMap { try? Data(contentsOf: $0) }.flatMap { try? JSONDecoder().decode(ForTheCard.self, from: $0) }
    }

    static func change(_ dir: URL? = AppGroup.folder, _ how: (inout ForTheCard) -> Void) {
        guard let f = file(dir) else { return }
        let was = read(dir)
        var c = was ?? ForTheCard()
        how(&c)
        guard c != was, let data = try? JSONEncoder().encode(c) else { return }
        var folder = f.deletingLastPathComponent()
        try? FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        var v = URLResourceValues()
        v.isExcludedFromBackup = true // the folder: a file written anew would lose it
        try? folder.setResourceValues(v)
        try? data.write(to: f, options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])
    }
}

/// Why an extension couldn't open a box. It has no log anybody sees, so it leaves a line in the folder it shares with the app, and the app puts
/// that into its own log. What draws the lock screen may not write there: it says so on the card itself (WorkLive.swift). Only words of ours and numbers: the log goes with a report of a problem.
enum Unopened {
    struct Why: Error { let text: String; init(_ t: String) { text = t } }
    static let most = 40

    /// Where in the JSON it went wrong, by our own names of the fields.
    static func place(_ e: any Error) -> String {
        guard let e = e as? DecodingError else { return "?" }
        func at(_ c: DecodingError.Context, _ last: String = "") -> String { (c.codingPath.map { $0.intValue.map(String.init) ?? $0.stringValue } + [last]).filter { !$0.isEmpty }.joined(separator: ".") }
        return switch e {
        case .keyNotFound(let k, let c): "no " + at(c, k.stringValue)
        case .typeMismatch(_, let c), .valueNotFound(_, let c): "another type at " + at(c)
        default: "not JSON"
        }
    }

    private static func file(_ dir: URL?) -> URL? { dir?.appendingPathComponent("unopened.log") }

    /// The same one again within ten minutes isn't written: the lock screen is drawn many times.
    static func note(_ who: String, _ why: String, in dir: URL? = AppGroup.folder, now: Date = .now) {
        guard let f = file(dir) else { return }
        var lines = read(f)
        let words = who + ": " + why
        if let l = lines.last(where: { $0.words == words }), now.timeIntervalSince(l.at) < 600 { return }
        lines.append((now, words))
        let text = lines.suffix(most).map { "\(Int($0.at.timeIntervalSince1970)) \($0.words)" }.joined(separator: "\n")
        try? Data(text.utf8).write(to: f, options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])
    }

    /// What's there, once.
    static func take(in dir: URL? = AppGroup.folder) -> [(at: Date, words: String)] {
        guard let f = file(dir) else { return [] }
        let lines = read(f)
        if !lines.isEmpty { try? FileManager.default.removeItem(at: f) }
        return lines
    }

    private static func read(_ f: URL) -> [(at: Date, words: String)] {
        guard let s = try? String(contentsOf: f, encoding: .utf8) else { return [] }
        return s.split(separator: "\n").compactMap { l in
            let p = l.split(separator: " ", maxSplits: 1)
            guard p.count == 2, let t = Double(p[0]) else { return nil }
            return (Date(timeIntervalSince1970: t), String(p[1]))
        }
    }
}
