import LocalAuthentication
import SwiftUI
import UniformTypeIdentifiers

// The secrets kept on the computer, as the screen "Secrets" has them (backend/secrets_api.go). The list is names; a value comes one at a time, by
// Face ID, and lives in the view that shows it: never on the disk, in the log, or longer on the screen than the app is in front.

struct SecretRow: Decodable, Identifiable, Equatable {
    var id: String
    /// As the agents call it; nil till one has named it.
    var name: String?
    /// For all projects.
    var shared: Bool?
    /// Whose it is, as its chat has it; nil with `title` alone: that folder is no project any more.
    var project: String?
    var title: String?
    var created: Double // unix ms
}

/// What a person calls a secret, as an agent can: it's a variable in a command's environment.
enum SecretName {
    static func of(_ typed: String) -> String {
        let latin = typed.applyingTransform(.toLatin, reverse: false)?.applyingTransform(.stripDiacritics, reverse: false) ?? typed
        var out = ""
        for c in latin.uppercased().unicodeScalars where c != "'" && c != "\u{2B9}" && c != "\u{2BA}" { // the soft and the hard sign
            if ("A"..."Z").contains(c) || ("0"..."9").contains(c) { out.unicodeScalars.append(c) } else if !out.isEmpty, !out.hasSuffix("_") { out += "_" }
        }
        if let f = out.first, f.isNumber { out = "_" + out }
        out = String(out.prefix(64))
        while out.hasSuffix("_") { out.removeLast() }
        return out
    }
}

extension AppStore {
    var keepsSecrets: Bool { server?.can("secrets") == true }

    func secrets() async throws -> [SecretRow] {
        struct R: Decodable { @RowByRow var secrets: [SecretRow] }
        return try Coding.decoder.decode(R.self, from: try await call("GET", "/api/secrets")).secrets
    }

    func secretValue(_ id: String) async throws -> String {
        struct R: Decodable { var value: String }
        return try Coding.decoder.decode(R.self, from: try await call("GET", "/api/secrets/" + id)).value
    }

    /// `project` "": for all of them.
    func addSecret(_ value: String, name: String, project: String) async throws {
        try await call("POST", "/api/secrets", body: ["value": value, "name": name, "project": project])
    }
}

/// The phone's owner is here: asked once for a screen, again after the app was away.
@MainActor @Observable
final class SecretLock {
    private var open = false

    func close() { open = false }

    func opens() async -> Bool {
        if open { return true }
        let c = LAContext()
        var why: NSError?
        if !c.canEvaluatePolicy(.deviceOwnerAuthentication, error: &why) {
            open = why?.code == LAError.passcodeNotSet.rawValue // a device its owner keeps without a lock
            return open
        }
        open = (try? await c.evaluatePolicy(.deviceOwnerAuthentication, localizedReason: tr("Show a secret", "Показать секрет"))) == true
        return open
    }
}

enum SecretClipboard {
    static let stays: TimeInterval = 60

    /// For a minute, and on this device alone.
    @MainActor static func copy(_ value: String) {
        let pb = UIPasteboard.general
        pb.setItems([[UTType.utf8PlainText.identifier: value]], options: [.localOnly: true, .expirationDate: Date.now + stays])
        #if targetEnvironment(macCatalyst)
        // The Mac's clipboard knows no such date. Unless something else was copied meanwhile.
        let n = pb.changeCount
        Task { @MainActor in
            try? await Task.sleep(for: .seconds(stays))
            if pb.changeCount == n { pb.items = [] }
        }
        #endif
    }
}
