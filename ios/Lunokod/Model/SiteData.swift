import Foundation
import WebKit

/// What the pages of the computers' sites keep on this device, sign-ins among it: a store for each project (Site.swift). It goes with its computer.
@MainActor enum SiteData {
    /// The stores of each computer, and those to be removed: one in use can't be, and is at the next start.
    private static let ofKey = "siteStores", goneKey = "siteStoresGone"
    private static var defaults: UserDefaults { .standard }

    static func note(_ id: UUID, of mac: String) {
        var all = noted
        guard all[mac]?.contains(id.uuidString) != true else { return }
        all[mac, default: []].append(id.uuidString)
        defaults.set(all, forKey: ofKey)
    }

    private static var noted: [String: [String]] { defaults.dictionary(forKey: ofKey) as? [String: [String]] ?? [:] }

    /// Before a site was ever opened WebKit isn't running, and asked about its stores it takes the app down (macOS and iOS 27).
    private static func wake() { _ = WKWebsiteDataStore.default() }

    static func forget(computer: String) {
        Task {
            wake()
            var all = noted
            all[computer] = nil
            // Those from before they were noted may be its too: only what's known to be another's stays.
            let gone = doomed(await WKWebsiteDataStore.allDataStoreIdentifiers.map(\.uuidString), others: all)
            defaults.set(all, forKey: ofKey)
            defaults.set(Array(Set(gone + (defaults.stringArray(forKey: goneKey) ?? []))), forKey: goneKey)
            await clean()
        }
    }

    nonisolated static func doomed(_ there: [String], others: [String: [String]]) -> [String] {
        let kept = Set(others.values.joined())
        return there.filter { !kept.contains($0) }
    }

    /// Also as the app starts.
    static func clean() async {
        guard let gone = defaults.stringArray(forKey: goneKey), !gone.isEmpty else { return }
        wake()
        let kept = Set(noted.values.joined()) // tied again meanwhile
        var left: [String] = []
        for s in gone where !kept.contains(s) {
            guard let id = UUID(uuidString: s) else { continue }
            do { try await WKWebsiteDataStore.remove(forIdentifier: id) } catch { left.append(s) }
        }
        if left.isEmpty { defaults.removeObject(forKey: goneKey) } else { defaults.set(left, forKey: goneKey) }
    }
}
