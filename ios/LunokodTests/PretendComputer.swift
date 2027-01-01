import CryptoKit
import Foundation
import Network
@testable import Lunokod

/// A computer at the other end of a `RelayConnection`: it shakes hands, opens what comes and seals what it says, as backend/e2e.go does, and like
/// backend/repeat.go answers a request that comes twice under one key as it did the first time. No network and no server.
final class PretendComputer: @unchecked Sendable {
    struct Request { let id: Int; let method, path: String; let key: String?; let body: [String: Any]; let json: [String: Any]
        /// Over which of the connections, from 1.
        var on = 0
    }
    /// What becomes of a request.
    enum Fate {
        case answer(Int, Any, etag: String? = nil)
        /// It's done, and the connection breaks before the answer is there.
        case doneAndLost(Any)
        /// The connection breaks and it isn't done.
        case lost
        case silence
    }

    let id = "0123456789abcdef0123456789abcdef"
    /// Which start of the server this is; nil: one from before it said so.
    var run: String? = "first"
    /// It says this in place of the welcome.
    var refusal: [String: Any]?
    /// It isn't there: the relay closes with this code.
    var closes: Int?
    /// It takes long messages in parts and sends them so, `partBytes` each; the relay lets it say nothing of those it got (`tells`).
    var parts = false, partBytes = 1000, tells = true
    private(set) var partsCame = 0
    /// The relay is there, and answers pings, but this computer never says a word.
    var mute = false
    /// How many of the next connections lead nowhere: nothing is answered.
    var hangs = 0
    /// How many of the next ones are refused at its address: the server isn't there yet.
    var refuses = 0
    /// It doesn't answer pings.
    var deaf = false
    /// Another computer than the one the device is tied to.
    var impostor = false
    /// A code is good for one device; which ones came with it, and which without.
    private(set) var hellos: [String] = []
    var fate: (Request) -> Fate = { _ in .answer(200, ["ok": true]) }
    /// After the answer to a request.
    var after: (Request) -> Void = { _ in }

    /// All that came, and those of them that were done.
    private(set) var came: [Request] = []
    private(set) var done: [Request] = []
    private(set) var sockets: [Socket] = []

    private let lock = NSRecursiveLock()
    private let own = Curve25519.KeyAgreement.PrivateKey(), other = Curve25519.KeyAgreement.PrivateKey()
    private let device = Curve25519.KeyAgreement.PrivateKey()
    private var answers: [String: (Int, Any)] = [:]

    var paired: PairedMac { PairedMac(id: id, name: "Workbench", kind: .relay, relay: "ws://127.0.0.1:1", macKey: own.publicKey.rawRepresentation) }

    /// Who answers at the computer's address in this network.
    static func near(_ who: PretendComputer) -> RelayConnection.Near {
        .init(ends: { _ in [.hostPort(host: "192.168.1.5", port: 47433)] }, socket: { _ in who.socket() }, proof: 0.2)
    }
    func socket() -> Socket { lock.withLock { let s = Socket(self); sockets.append(s); return s } }
    var link: PairLink { PairLink("lunokod://pair?relay=ws://127.0.0.1:1&mac=\(id)&key=\(own.publicKey.rawRepresentation.base64URL)&secret=c2VjcmV0&name=Workbench")! }

    func connection(near: RelayConnection.Near = .init(), _ change: (inout RelayConnection.Timing) -> Void = { _ in }) async -> RelayConnection {
        var t = RelayConnection.Timing(handshake: 2, ping: 0.1, idle: 60, offlinePause: 0.01)
        change(&t)
        let c = RelayConnection(mac: paired, timing: t, near: near) { [self] _ in socket() }
        await c.keep(device.rawRepresentation)
        return c
    }

    func requests(_ method: String, _ path: String) -> [Request] { lock.withLock { came.filter { $0.method == method && $0.path == path } } }

    /// Says something without being asked.
    func push(_ message: [String: Any]) { lock.withLock { sockets.last?.say(message) } }
    /// The connection breaks.
    func cut() { lock.withLock { sockets.last?.close() } }

    fileprivate func hello(_ data: Data, _ s: Socket) throws {
        if let refusal { s.give(try JSONSerialization.data(withJSONObject: refusal)); return }
        let o = try JSONSerialization.jsonObject(with: data) as! [String: Any]
        if o["t"] as? String == "pair", hellos.contains("pair") {
            s.give(try JSONSerialization.data(withJSONObject: ["t": "error", "code": "pairing_over", "error": "used up"]))
            return
        }
        hellos.append(o["t"] as! String)
        let key = Data(base64Encoded: o["key"] as! String)!, eph = Data(base64Encoded: o["eph"] as! String)!
        let ownEph = Curve25519.KeyAgreement.PrivateKey(), me = impostor ? other : own
        // The same three secrets as the device's, from this side.
        let its = try Curve25519.KeyAgreement.PublicKey(rawRepresentation: key), itsEph = try Curve25519.KeyAgreement.PublicKey(rawRepresentation: eph)
        var ikm = Data()
        for x in [try me.sharedSecretFromKeyAgreement(with: its), try ownEph.sharedSecretFromKeyAgreement(with: itsEph), try me.sharedSecretFromKeyAgreement(with: itsEph)] {
            x.withUnsafeBytes { ikm.append(contentsOf: $0) }
        }
        let salt = Data(SHA256.hash(data: Data("hangar-v1".utf8) + key + eph + ownEph.publicKey.rawRepresentation))
        func derive(_ info: String) -> SymmetricKey {
            HKDF<SHA256>.deriveKey(inputKeyMaterial: SymmetricKey(data: ikm), salt: salt, info: Data(info.utf8), outputByteCount: 32)
        }
        s.parts = parts && o["parts"] as? Bool == true
        s.keys = (derive("phone→mac"), derive("mac→phone"))
        var welcome: [String: Any] = ["t": "welcome", "eph": ownEph.publicKey.rawRepresentation.base64EncodedString(), "compress": "deflate", "api": 16]
        if let run { welcome["run"] = run }
        if s.parts { welcome["parts"] = true }
        s.give(try JSONSerialization.data(withJSONObject: welcome))
    }

    fileprivate func take(_ frame: Data, _ s: Socket) {
        guard !mute, !s.hangs else { return }
        guard let keys = s.keys else { try? hello(frame, s); return }
        guard var plain = try? ChaChaPoly.open(ChaChaPoly.SealedBox(combined: frame), using: keys.receive) else { return }
        if s.parts, let flag = plain.first, flag > 1 {
            partsCame += 1
            s.coming += plain.dropFirst()
            if tells { s.say(["t": "got"]) }
            if flag == 2 { return }
            (plain, s.coming) = (s.coming, Data())
        }
        guard
              let o = try? JSONSerialization.jsonObject(with: Data(plain.dropFirst())) as? [String: Any], let id = o["id"] as? Int else { return }
        var r = Request(id: id, method: o["method"] as! String, path: o["path"] as! String, key: o["key"] as? String, body: o["body"] as? [String: Any] ?? [:], json: o)
        r.on = (sockets.firstIndex { $0 === s } ?? -1) + 1
        came.append(r)
        if run != nil, let k = r.key, let a = answers[k] { s.say(["id": id, "status": a.0, "body": a.1]); return }
        switch fate(r) {
        case .answer(let status, let body, let etag):
            done.append(r)
            if let k = r.key { answers[k] = (status, body) }
            var a: [String: Any] = ["id": id, "status": status, "body": body]
            if let etag { a["etag"] = etag }
            s.say(a)
            after(r)
        case .doneAndLost(let body):
            done.append(r)
            if let k = r.key { answers[k] = (200, body) }
            after(r)
            s.close()
        case .lost: s.close()
        case .silence: break
        }
    }

    final class Socket: RelaySocket, @unchecked Sendable {
        private let computer: PretendComputer
        fileprivate var parts = false, coming = Data()
        fileprivate let hangs: Bool
        fileprivate var keys: (receive: SymmetricKey, send: SymmetricKey)?
        private var number: UInt64 = 0
        private var waiting: CheckedContinuation<Data, Error>?
        private var queue: [Data] = []
        private var code = 0

        fileprivate init(_ c: PretendComputer) {
            computer = c
            code = c.closes ?? 0
            hangs = c.hangs > 0
            if hangs { c.hangs -= 1 }
        }
        private var lock: NSRecursiveLock { computer.lock }
        var closeCode: Int { lock.withLock { code } }

        func send(_ data: Data, completion: @escaping @Sendable (Error?) -> Void) {
            lock.withLock {
                guard code == 0 else { completion(URLError(.networkConnectionLost)); return }
                completion(nil)
                computer.take(data, self)
            }
        }
        func receive() async throws -> Data {
            try await withCheckedThrowingContinuation { c in
                lock.withLock {
                    if !queue.isEmpty { c.resume(returning: queue.removeFirst()) }
                    else if code != 0 { c.resume(throwing: URLError(.networkConnectionLost)) }
                    else { waiting = c }
                }
            }
        }
        func ready() async throws {
            let no = lock.withLock { defer { if computer.refuses > 0 { computer.refuses -= 1 } }; return computer.refuses > 0 }
            if no { throw RelayConnection.Refused() }
        }
        func ping() async throws {
            if lock.withLock({ computer.deaf }) { try await Task.sleep(for: .seconds(30)) }
            if closeCode != 0 { throw URLError(.networkConnectionLost) }
        }
        func close() {
            lock.withLock {
                if code == 0 { code = 1001 }
                waiting?.resume(throwing: URLError(.networkConnectionLost))
                waiting = nil
            }
        }

        /// A sealed message, to be given as it is or spoiled first.
        func sealed(_ message: [String: Any]) -> Data {
            lock.withLock {
                defer { number += 1 }
                return try! RelayConnection.seal(Data([0]) + JSONSerialization.data(withJSONObject: message), number: number, key: keys!.send)
            }
        }
        func say(_ message: [String: Any]) {
            guard parts, let d = try? JSONSerialization.data(withJSONObject: message), d.count > computer.partBytes else { return give(sealed(message)) }
            for f in inParts(d) { give(f) }
        }
        /// A long message as the frames it goes in.
        func inParts(_ message: Data) -> [Data] {
            lock.withLock {
                var rest = Data([0]) + message, out: [Data] = []
                while !rest.isEmpty {
                    let p = rest.prefix(computer.partBytes)
                    out.append(try! RelayConnection.seal(Data([p.count == rest.count ? 3 : 2]) + p, number: number, key: keys!.send))
                    number += 1
                    rest = Data(rest.dropFirst(p.count))
                }
                return out
            }
        }
        func give(_ data: Data) {
            lock.withLock {
                guard code == 0 else { return }
                if let w = waiting { waiting = nil; w.resume(returning: data) } else { queue.append(data) }
            }
        }
    }
}

private extension Data {
    var base64URL: String { base64EncodedString().replacingOccurrences(of: "+", with: "-").replacingOccurrences(of: "/", with: "_").replacingOccurrences(of: "=", with: "") }
}
