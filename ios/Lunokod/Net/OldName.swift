#if targetEnvironment(macCatalyst)
import Foundation

/// Until Jan 1, 2027 the app was Hegemon inside: another id, so another folder and other settings (docs/renaming.md). On the iPhone the new one is
/// another app, tied anew; here it takes over what the old one kept, and stays the same device for its computers.
enum OldName {
    private static let id = "ai.semenov.hegemon"

    /// Before anything else reads the settings or the keys. Cut off, it's gone over again: the folder moves in one step, and the mark is the last.
    static func takeOver(defaults: UserDefaults = .standard, home: URL = .applicationSupportDirectory) {
        let old = home.appendingPathComponent(id), now = home.appendingPathComponent("app.lunokod"), files = FileManager.default
        if (try? files.attributesOfItem(atPath: old.path)[.type]) as? FileAttributeType == .typeDirectory {
            let inside = (try? files.contentsOfDirectory(atPath: now.path)) ?? []
            if inside.isEmpty { try? files.removeItem(at: now) } // another one of ours may have been started before, and left it bare
            // The link at the old path: for whoever goes back to the old app.
            if (try? files.moveItem(at: old, to: now)) != nil { try? files.createSymbolicLink(at: old, withDestinationURL: now) }
        }
        guard !defaults.bool(forKey: "tookOver") else { return }
        for (k, v) in defaults.persistentDomain(forName: id) ?? [:] where defaults.object(forKey: k) == nil { defaults.set(v, forKey: k) }
        defaults.set(true, forKey: "tookOver")
    }

    /// The server's own at this path (its last word is "lunokod"), or under the old name until the server has moved it.
    nonisolated static func place(_ now: String) -> String {
        let old = (now as NSString).deletingLastPathComponent + "/hegemon", files = FileManager.default
        return files.fileExists(atPath: now) || !files.fileExists(atPath: old) ? now : old
    }
}
#endif
