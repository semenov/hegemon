import Foundation
import Security

/// Small wrapper for generic-password items: the phone's private keys, one per paired Mac.
enum Keychain {
    private static let service = "ai.semenov.hegemon"

    #if targetEnvironment(macCatalyst)
    // A development build on the Mac has no keychain entitlement (SecItemAdd fails with
    // -34018), so there the keys are files only this user can read, like the server's own
    // keys in ~/.config/hegemon.
    private static func file(_ account: String) -> URL {
        let dir = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
            // Not "Hegemon": the disk ignores case, and that is the server's state folder.
            .appendingPathComponent("ai.semenov.hegemon/keys", isDirectory: true)
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true, attributes: [.posixPermissions: 0o700])
        return dir.appendingPathComponent(account.replacingOccurrences(of: "/", with: "_"))
    }

    static func get(_ account: String) -> Data? { try? Data(contentsOf: file(account)) }

    @discardableResult
    static func set(_ data: Data, for account: String) -> Bool {
        let url = file(account)
        return FileManager.default.createFile(atPath: url.path, contents: data, attributes: [.posixPermissions: 0o600])
    }

    static func delete(_ account: String) { try? FileManager.default.removeItem(at: file(account)) }
    #else

    static func get(_ account: String) -> Data? {
        let q: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecReturnData as String: true,
            kSecMatchLimit as String: kSecMatchLimitOne,
        ]
        var out: AnyObject?
        return SecItemCopyMatching(q as CFDictionary, &out) == errSecSuccess ? out as? Data : nil
    }

    @discardableResult
    static func set(_ data: Data, for account: String) -> Bool {
        delete(account)
        let q: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecValueData as String: data,
            kSecAttrAccessible as String: kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly,
        ]
        return SecItemAdd(q as CFDictionary, nil) == errSecSuccess
    }

    static func delete(_ account: String) {
        let q: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
        ]
        SecItemDelete(q as CFDictionary)
    }
    #endif
}
