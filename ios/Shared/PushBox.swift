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

    static func key(phone: Curve25519.KeyAgreement.PrivateKey, macKey: Data) -> Data? {
        guard let mac = try? Curve25519.KeyAgreement.PublicKey(rawRepresentation: macKey),
              let shared = try? phone.sharedSecretFromKeyAgreement(with: mac) else { return nil }
        return shared.hkdfDerivedSymmetricKey(using: SHA256.self, salt: Data(), sharedInfo: Data("hegemon-push-v1".utf8), outputByteCount: 32)
            .withUnsafeBytes { Data($0) }
    }

    /// `box` is base64 of nonce ‖ ciphertext ‖ tag, bound to the computer's ID.
    static func open(_ box: String, mac: String, key: Data) -> PushBox? { open(box, mac: mac, key: key, as: PushBox.self) }

    static func open<T: Decodable>(_ box: String, mac: String, key: Data, as: T.Type) -> T? {
        guard let data = Data(base64Encoded: box), let sealed = try? ChaChaPoly.SealedBox(combined: data),
              let plain = try? ChaChaPoly.open(sealed, using: SymmetricKey(data: key), authenticating: Data(mac.utf8)) else { return nil }
        return try? JSONDecoder().decode(T.self, from: plain)
    }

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

    static func get(_ mac: String) -> Data? {
        var out: AnyObject?
        let q = query(mac).merging([kSecReturnData as String: true]) { $1 }
        return SecItemCopyMatching(q as CFDictionary, &out) == errSecSuccess ? out as? Data : nil
    }

    /// The error, or 0.
    static func set(_ key: Data, for mac: String) -> OSStatus {
        if get(mac) == key { return errSecSuccess }
        delete(mac)
        let q = query(mac).merging([kSecValueData as String: key,
                                    kSecAttrAccessible as String: kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly]) { $1 }
        return SecItemAdd(q as CFDictionary, nil)
    }

    static func delete(_ mac: String) { SecItemDelete(query(mac) as CFDictionary) }
}
#endif
