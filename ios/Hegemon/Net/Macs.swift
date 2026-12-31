import Foundation

/// A Mac the app talks to: paired through the relay, or the made-up one of the example (Example.swift), which is never in `Macs`.
struct PairedMac: Codable, Identifiable, Equatable, Sendable {
    enum Kind: String, Codable, Sendable { case relay, demo }

    var id: String // the Mac's ID for relay Macs
    var name: String
    var kind: Kind
    // relay
    var relay: String?
    var macKey: Data? // the Mac's X25519 public key

    /// Keychain account of the phone's private key for this Mac.
    var keyAccount: String { "phone-key." + id }
}

enum Macs {
    static var defaults: UserDefaults { .standard }
    private static let listKey = "macs", currentKey = "currentMac"
    static let relay = "wss://lunokod.semenov.ai"
    /// Where a code that was typed is looked for.
    static var newRelay: String {
        #if DEBUG
        if let r = defaults.string(forKey: "relay") { return r } // -relay ws://127.0.0.1:<port>: a scratch one
        #endif
        return relay
    }
    /// Hangar's relay, where Tower began, Tower's own, and this one's address until Dec 31 (an alias of it: older links and apps are there).
    static let oldRelays: Set<String> = ["wss://hangar.semenov.ai", "wss://tower.semenov.ai", "wss://hegemon.semenov.ai"]

    static var all: [PairedMac] {
        get {
            forgetOldSettings()
            // Entry by entry, so an entry from an older build (a "direct" server) is just skipped.
            let items = defaults.data(forKey: listKey).flatMap { try? JSONDecoder().decode([Lossy].self, from: $0) } ?? []
            let list = items.compactMap(\.mac)
            // Macs paired on an older relay are on the current one now.
            let moved = list.map { m -> PairedMac in
                var m = m
                if let r = m.relay, oldRelays.contains(r) { m.relay = relay }
                return m
            }
            if moved != list { defaults.set(try? JSONEncoder().encode(moved), forKey: listKey) }
            return moved
        }
        set { defaults.set(try? JSONEncoder().encode(newValue), forKey: listKey) }
    }

    static var current: PairedMac? {
        let list = all
        let id = defaults.string(forKey: currentKey)
        return list.first { $0.id == id } ?? list.first
    }

    static func select(_ id: String) { defaults.set(id, forKey: currentKey) }

    static func add(_ mac: PairedMac) {
        var list = all.filter { $0.id != mac.id }
        list.append(mac)
        all = list
        select(mac.id)
    }

    static func remove(_ id: String) {
        all = all.filter { $0.id != id }
        Keychain.delete("phone-key." + id)
        Direct.forget(id)
        #if !targetEnvironment(macCatalyst)
        PushKeys.delete(id)
        #endif
        if defaults.string(forKey: currentKey) == id { defaults.removeObject(forKey: currentKey) }
    }

    /// Builds before pairing kept a server address and tokens; nothing reads them any more.
    private static func forgetOldSettings() {
        for k in ["publicURL", "token", "managerToken", "macsMigrated"] where defaults.object(forKey: k) != nil {
            defaults.removeObject(forKey: k)
        }
    }

    private struct Lossy: Decodable {
        let mac: PairedMac?
        init(from decoder: Decoder) throws { mac = try? PairedMac(from: decoder) }
    }
}

/// A `hegemon://pair?...` link, as `hegemon pair` shows it, or the https form of it that
/// it prints for sending to the phone (`https://<relay>/pair#...`).
struct PairLink: Sendable, Equatable {
    let relay: String
    let macID: String
    let macKey: Data
    let secret: Data
    let name: String
    /// Where it is in its own network; nil from a server that isn't reached directly.
    let direct: DirectInfo?

    init?(_ string: String) {
        guard var c = URLComponents(string: string.trimmingCharacters(in: .whitespacesAndNewlines)) else { return nil }
        if c.scheme == "https" || c.scheme == "http", c.path == "/pair", let fragment = c.percentEncodedFragment {
            c.percentEncodedQuery = fragment // the web page does the same before opening the app
        } else if (c.scheme != "hegemon" && c.scheme != "tower" && c.scheme != "hangar") || c.host != "pair" {
            return nil
        }
        let q = Dictionary((c.queryItems ?? []).map { ($0.name, $0.value ?? "") }, uniquingKeysWith: { a, _ in a })
        guard let relay = Self.address(q["relay"] ?? ""), let mac = q["mac"], Self.isID(mac),
              let key = Data(base64URL: q["key"] ?? ""), key.count == 32,
              let secret = Data(base64URL: q["secret"] ?? ""), !secret.isEmpty else { return nil }
        self.relay = relay
        macID = mac
        macKey = key
        self.secret = secret
        direct = q["at"].flatMap { DirectInfo(link: $0) }
        // Go's url.Values encodes spaces as "+" (a literal "+" would be %2B).
        let n = (q["name"] ?? "").replacingOccurrences(of: "+", with: " ").split(whereSeparator: \.isWhitespace).joined(separator: " ")
        name = n.isEmpty ? "Mac" : String(n.prefix(60))
    }

    /// The relay's address in one form, nil if it isn't one: encrypted, a server and nothing more. A debug build takes a scratch one on this very device too.
    static func address(_ string: String) -> String? {
        guard let c = URLComponents(string: string), let scheme = c.scheme?.lowercased(), let host = c.host?.lowercased(), !host.isEmpty,
              c.user == nil, c.password == nil, c.query == nil, c.fragment == nil, ["", "/"].contains(c.path) else { return nil }
        var fine = scheme == "wss"
        #if DEBUG
        fine = fine || scheme == "ws" && ["127.0.0.1", "localhost"].contains(host)
        #endif
        guard fine else { return nil }
        let a = "\(scheme)://\(host)" + (c.port.map { ":\($0)" } ?? "")
        return Macs.oldRelays.contains(a) ? Macs.relay : a
    }

    /// A computer's ID: 32 hex digits.
    static func isID(_ s: String) -> Bool { s.utf8.count == 32 && s.utf8.allSatisfy { (48...57).contains($0) || (97...102).contains($0) } }

    /// The computer it leads to.
    var mac: PairedMac { PairedMac(id: macID, name: name, kind: .relay, relay: relay, macKey: macKey) }

    /// The computer with this ID the device is tied to already.
    var known: PairedMac? { Macs.all.first { $0.id == macID } }

    /// It names that computer, but with another key or server. A computer's ID comes from its keys, which are made together, so another key
    /// under the same ID is hardly ever the same computer; another server may be, if it was moved.
    var differs: Bool { known.map { $0.macKey != macKey || Self.address($0.relay ?? "") != relay } ?? false }

    /// It goes through a server that isn't ours.
    var elsewhere: Bool { relay != Self.address(Macs.newRelay) }
    var host: String { URLComponents(string: relay)?.host ?? relay }
}

extension Data {
    init?(base64URL s: String) {
        var b = s.replacingOccurrences(of: "-", with: "+").replacingOccurrences(of: "_", with: "/")
        b += String(repeating: "=", count: (4 - b.count % 4) % 4)
        self.init(base64Encoded: b)
    }
}
