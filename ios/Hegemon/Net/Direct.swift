import Foundation
import Network
import Observation
import os
import SwiftUI

/// Where a computer listens for devices in its own network (backend/direct.go): in GET /api/version and in the code's link.
struct DirectInfo: Codable, Equatable, Sendable {
    var port: Int
    /// Its addresses, and its name there, for when they've changed.
    var at: [String]

    init?(port: Int, at: [String]) {
        guard (1...65535).contains(port) else { return nil }
        self.port = port
        self.at = Array(at.filter(Self.isNear).prefix(6))
    }

    /// "47433,192.168.1.5,studio.local", as the link has it.
    init?(link: String) {
        let parts = link.split(separator: ",").map(String.init)
        guard let port = parts.first.flatMap({ Int($0) }) else { return nil }
        self.init(port: port, at: Array(parts.dropFirst()))
    }

    /// An address of a private network or a name in it. Anybody can write a link, and it must not lead the app elsewhere.
    static func isNear(_ s: String) -> Bool {
        if let ip = IPv4Address(s) {
            let b = [UInt8](ip.rawValue)
            return b[0] == 10 || b[0] == 172 && (16...31).contains(b[1]) || b[0] == 192 && b[1] == 168
        }
        return s.hasSuffix(".local") && s.count < 80 && s.allSatisfy { $0.isASCII && ($0.isLetter || $0.isNumber || $0 == "-" || $0 == ".") }
    }
}

/// How the app reaches a computer now.
enum Way: String, Sendable { case direct, relay }

/// The direct way to a computer in the same network, past the relay (docs/devices.md, Directly): where each one is, whether this device is in a network
/// at all, and the system's permission for it. iOS and macOS ask the user once, at the first try; so nothing is tried before we've said why
/// (`LocalNetworkCard`) and they tapped Continue.
@MainActor @Observable
final class Direct {
    static let shared = Direct()

    /// Continue was tapped once.
    private(set) var asked = Macs.defaults.bool(forKey: "directAsked")
    /// The system doesn't let us into the local network. Known only by trying.
    fileprivate(set) var denied = false
    /// There's a network at hand, not only cellular.
    fileprivate(set) var near = true
    /// Another network, or the permission came.
    @ObservationIgnored var changed: (() -> Void)?

    private struct Net { var near = true, epoch = 0, mark = "", asked = Macs.defaults.bool(forKey: "directAsked"), failed: [String: Int] = [:] }
    private nonisolated static let net = OSAllocatedUnfairLock(initialState: Net())
    private nonisolated static let monitor = NWPathMonitor()

    private init() {
        Self.monitor.pathUpdateHandler = { p in
            let near = p.availableInterfaces.contains { $0.type == .wifi || $0.type == .wiredEthernet }
            let mark = "\(p.status) \(p.availableInterfaces.map(\.name)) \(p.gateways)"
            let other = Self.net.withLock { n in
                guard n.mark != mark else { return false }
                (n.near, n.mark) = (near, mark)
                n.epoch += 1
                return true
            }
            guard other else { return }
            let kinds = p.availableInterfaces.map { i in
                switch i.type { case .wifi: "Wi-Fi"; case .cellular: "cellular"; case .wiredEthernet: "wire"; default: "other" }
            }
            Log.add("network: \(ours: p.status == .satisfied ? kinds.joined(separator: ", ") : "none")")
            Task { @MainActor in
                if Direct.shared.near != near { withAnimation(.snappy) { Direct.shared.near = near } }
                Direct.shared.changed?()
            }
        }
        Self.monitor.start(queue: DispatchQueue(label: "ai.semenov.hegemon.path"))
    }

    // MARK: Where computers are

    nonisolated static func info(_ mac: String) -> DirectInfo? {
        Macs.defaults.data(forKey: "direct." + mac).flatMap { try? JSONDecoder().decode(DirectInfo.self, from: $0) }
    }

    /// True if it's news.
    @discardableResult
    nonisolated static func learn(_ d: DirectInfo?, of mac: String) -> Bool {
        guard let d, let fit = DirectInfo(port: d.port, at: d.at), fit != info(mac) else { return false }
        Macs.defaults.set(try? JSONEncoder().encode(fit), forKey: "direct." + mac)
        net.withLock { $0.failed[mac] = nil }
        return true
    }

    nonisolated static func forget(_ mac: String) {
        for k in ["direct.", "directLast."] { Macs.defaults.removeObject(forKey: k + mac) }
        net.withLock { $0.failed[mac] = nil }
    }

    /// The server on this very Mac: by its own address, which needs no network and no permission.
    nonisolated static func isHere(_ mac: String) -> Bool {
        #if targetEnvironment(macCatalyst)
        ThisMac.id == mac
        #else
        false
        #endif
    }

    /// Where to try it now; none if it isn't known, there's no network, or the user hasn't been told why yet.
    nonisolated static func ends(_ mac: String, _ info: DirectInfo? = nil) -> [NWEndpoint] {
        guard let d = info ?? self.info(mac), let port = NWEndpoint.Port(rawValue: UInt16(clamping: d.port)) else { return [] }
        if isHere(mac) { return [.hostPort(host: "127.0.0.1", port: port)] }
        guard net.withLock({ $0.asked && $0.near }) else { return [] }
        return d.at.map { .hostPort(host: NWEndpoint.Host($0), port: port) }
    }

    /// Which network this is, counted: what failed in one is tried again in the next.
    nonisolated static var epoch: Int { net.withLock { $0.epoch } }

    /// How long the relay waits for the direct way before it's tried too: long where that worked the last time, not at all where it has failed.
    nonisolated static func headStart(_ mac: String) -> TimeInterval {
        if net.withLock({ $0.failed[mac] == $0.epoch }) { return 0 }
        return isHere(mac) ? 2 : Macs.defaults.string(forKey: "directLast." + mac) == Way.direct.rawValue ? 1.2 : 0.4
    }

    nonisolated static func went(_ way: Way, _ mac: String) {
        if Macs.defaults.string(forKey: "directLast." + mac) != way.rawValue { Macs.defaults.set(way.rawValue, forKey: "directLast." + mac) }
    }
    nonisolated static func failed(_ mac: String) { net.withLock { $0.failed[mac] = $0.epoch } }

    // MARK: The permission

    #if !SHARE_EXTENSION // it has no application of its own, and asks for nothing
    /// Whether to say why, and then ask: this computer can be reached directly, and we haven't yet.
    func offers(_ mac: PairedMac?, _ d: DirectInfo?) -> Bool {
        guard !asked, near, let mac, let d, !d.at.isEmpty else { return false }
        return !Self.isHere(mac.id)
    }

    /// Continue: from now on the local network may be used, and the first use brings the system's question. Back once it's answered.
    func ask(_ mac: String, _ d: DirectInfo?) async {
        Macs.defaults.set(true, forKey: "directAsked")
        Self.net.withLock { $0.asked = true }
        withAnimation(.snappy) { asked = true }
        guard let end = Self.ends(mac, d).first else { return }
        // While the question is on the screen the app isn't active; if there's none, it was answered some time before.
        var waited = 0.0, was = false, done = false
        let probe = DirectSocket(end)
        let trying = Task { _ = try? await probe.ready(); done = true }
        while !done, waited < (was ? 1.2 : 3) {
            try? await Task.sleep(for: .seconds(0.2))
            if UIApplication.shared.applicationState == .active { waited += 0.2 } else { (was, waited) = (true, 0) }
        }
        trying.cancel()
        probe.close()
    }
    #endif

    fileprivate nonisolated static func permitted(_ allowed: Bool) {
        Task { @MainActor in if shared.denied == allowed { withAnimation(.snappy) { shared.denied = !allowed } } }
    }

    #if !SHARE_EXTENSION
    static func openSettings() {
        #if targetEnvironment(macCatalyst)
        let s = "x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_LocalNetwork"
        #else
        let s = UIApplication.openSettingsURLString
        #endif
        if let u = URL(string: s) { UIApplication.shared.open(u) }
    }
    #endif
}

/// A WebSocket straight to the computer. Apple's Network, not URLSession: it says at once when the network has gone and whether the system lets us in.
final class DirectSocket: RelaySocket, @unchecked Sendable {
    private let nw: NWConnection
    private let q = DispatchQueue(label: "ai.semenov.hegemon.direct")
    private struct State { var waiting: CheckedContinuation<Void, Error>?; var up: Bool?; var code = 0; var refused = false }
    private let state = OSAllocatedUnfairLock(initialState: State())

    init(_ end: NWEndpoint) {
        let tcp = NWProtocolTCP.Options()
        tcp.noDelay = true
        tcp.enableKeepalive = true
        tcp.keepaliveIdle = 20
        let p = NWParameters(tls: nil, tcp: tcp)
        p.prohibitedInterfaceTypes = [.cellular]
        let ws = NWProtocolWebSocket.Options()
        ws.autoReplyPing = true
        ws.maximumMessageSize = 16 << 20
        p.defaultProtocolStack.applicationProtocols.insert(ws, at: 0)
        // With the path the endpoint has to be a URL.
        var url: NWEndpoint?
        if case .hostPort(let host, let port) = end { url = URL(string: "ws://\(host):\(port)/v1/phone").map { .url($0) } }
        nw = NWConnection(to: url ?? end, using: p)
        nw.stateUpdateHandler = { [weak self] s in
            guard let self else { return }
            switch s {
            case .ready:
                Direct.permitted(true)
                self.settle(true)
            case .waiting(let e): // the system tries on by itself, as it does while its question is on the screen
                if case .posix(.ECONNREFUSED) = e { // but not again before the network changes: nobody listens there, the server is starting anew say
                    self.state.withLock { $0.refused = true }
                    self.settle(false)
                    self.nw.cancel()
                } else if self.nw.currentPath?.unsatisfiedReason == .localNetworkDenied { Direct.permitted(false) }
            case .failed: self.settle(false); self.nw.cancel()
            case .cancelled: self.settle(false)
            default: break
            }
        }
        // Out of the network: without this a request would wait for an answer until a ping fails.
        nw.viabilityUpdateHandler = { [weak self] fine in
            guard let self, !fine else { return }
            self.q.asyncAfter(deadline: .now() + 1) { [weak self] in
                guard let self, self.state.withLock({ $0.up == true }), self.nw.currentPath?.status != .satisfied else { return }
                Log.add("the network has gone, the direct connection with it")
                self.nw.cancel()
            }
        }
        nw.start(queue: q)
    }

    private func settle(_ up: Bool) {
        let c = state.withLock { s in
            if s.up != false { s.up = up }
            defer { s.waiting = nil }
            return s.waiting
        }
        if up { c?.resume() } else { c?.resume(throwing: why) }
    }
    private var why: Error { state.withLock { $0.refused } ? RelayConnection.Refused() : RelayConnection.RelayError.connectionLost }

    /// Returns once it's open. Waits for as long as nobody closes it.
    func ready() async throws {
        try await withCheckedThrowingContinuation { (c: CheckedContinuation<Void, Error>) in
            let up = state.withLock { s in
                if s.up == nil { s.waiting = c }
                return s.up
            }
            if up == true { c.resume() } else if up == false { c.resume(throwing: why) }
        }
    }

    func send(_ data: Data, completion: @escaping @Sendable (Error?) -> Void) {
        let about = NWConnection.ContentContext(identifier: "message", metadata: [NWProtocolWebSocket.Metadata(opcode: .binary)])
        nw.send(content: data, contentContext: about, isComplete: true, completion: .contentProcessed { e in
            completion(e == nil ? nil : RelayConnection.RelayError.connectionLost)
        })
    }

    func receive() async throws -> Data {
        while true {
            let (data, kind): (Data?, NWProtocolWebSocket.Opcode?) = try await withCheckedThrowingContinuation { c in
                nw.receiveMessage { data, about, _, error in
                    let m = about?.protocolMetadata(definition: NWProtocolWebSocket.definition) as? NWProtocolWebSocket.Metadata
                    if error != nil || data == nil && m == nil {
                        c.resume(throwing: RelayConnection.RelayError.connectionLost)
                    } else { c.resume(returning: (data, m?.opcode)) }
                }
            }
            switch kind {
            case .close:
                state.withLock { $0.code = 1000 }
                nw.cancel()
                throw RelayConnection.RelayError.connectionLost
            case .ping, .pong: continue
            default: return data ?? Data()
            }
        }
    }

    func ping() async throws {
        let done = OSAllocatedUnfairLock(initialState: false)
        try await withCheckedThrowingContinuation { (c: CheckedContinuation<Void, Error>) in
            @Sendable func end(_ e: Error?) {
                guard done.withLock({ was in defer { was = true }; return !was }) else { return }
                if e == nil { c.resume() } else { c.resume(throwing: RelayConnection.RelayError.connectionLost) }
            }
            let m = NWProtocolWebSocket.Metadata(opcode: .ping)
            m.setPongHandler(q) { end($0) }
            nw.send(content: Data("p".utf8), contentContext: .init(identifier: "ping", metadata: [m]), isComplete: true, completion: .contentProcessed { if let e = $0 { end(e) } })
        }
    }

    func close() { nw.cancel() }

    var closeCode: Int { state.withLock { $0.code } }
}
