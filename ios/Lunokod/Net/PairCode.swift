import CryptoKit
import Foundation

/// The digits a computer shows for tying a device, "481 052 937": which computer (the relay knows that part), and
/// a secret of six that the relay must not be able to guess. The exchange is CPace on P-256, described in backend/code.go;
/// what comes of it is the link the QR code holds.
struct PairCode: Equatable, Sendable {
    let room: String, digits: String

    /// Nil unless it can be a code: the last six are the secret, at least three before it the room.
    init?(_ typed: String) {
        let all = typed.filter { !$0.isWhitespace && $0 != "-" }
        guard (9...12).contains(all.count), all.allSatisfy({ $0.isASCII && $0.isNumber }) else { return nil }
        room = String(all.dropLast(6))
        digits = String(all.suffix(6))
    }

    private static let context = "hegemon-code-v1"

    /// Only x is sent; the sign of y changes nothing in what the sides get.
    static func lift(_ x: Data) -> P256.KeyAgreement.PublicKey? {
        x.count == 32 ? try? P256.KeyAgreement.PublicKey(compressedRepresentation: Data([2]) + x) : nil
    }

    /// The point both sides multiply, made from the digits: hashes with a counter until one is the x of a point.
    func point(mac: String) -> P256.KeyAgreement.PublicKey? {
        var seed = Data()
        for s in [Self.context, digits, room, mac] {
            withUnsafeBytes(of: UInt16(s.utf8.count).bigEndian) { seed.append(contentsOf: $0) }
            seed.append(contentsOf: s.utf8)
        }
        for i in UInt8.min...UInt8.max {
            if let p = Self.lift(Data(SHA256.hash(data: seed + [i]))) { return p }
        }
        return nil
    }

    private static func x(_ own: P256.KeyAgreement.PrivateKey, _ point: P256.KeyAgreement.PublicKey) throws -> Data {
        try own.sharedSecretFromKeyAgreement(with: point).withUnsafeBytes { Data($0) }
    }

    /// One exchange, the device's side.
    struct Exchange {
        let own: P256.KeyAgreement.PrivateKey
        let share: Data

        init(_ code: PairCode, mac: String, own: P256.KeyAgreement.PrivateKey = .init()) throws {
            guard let point = code.point(mac: mac) else { throw CryptoKitError.incorrectParameterSize }
            self.own = own
            share = try PairCode.x(own, point)
        }

        func keys(_ theirs: Data) throws -> (proof: Data, box: SymmetricKey) {
            guard let point = PairCode.lift(theirs) else { throw CryptoKitError.incorrectParameterSize }
            let k = SymmetricKey(data: try PairCode.x(own, point))
            let salt = Data(SHA256.hash(data: Data(PairCode.context.utf8) + share + theirs))
            func key(_ info: String) -> SymmetricKey {
                HKDF<SHA256>.deriveKey(inputKeyMaterial: k, salt: salt, info: Data(info.utf8), outputByteCount: 32)
            }
            return (Data(HMAC<SHA256>.authenticationCode(for: Data("device".utf8), using: key("proof"))), key("link"))
        }
    }

    #if DEBUG
    /// The numbers of the server's TestCodeVector, worked out here: both sides have to get the same.
    static var selfCheck: Bool {
        let mac = String(repeating: "0123456789abcdef", count: 2)
        guard let code = PairCode("481 052 937"),
              let a = try? Exchange(code, mac: mac, own: .init(rawRepresentation: Data(repeating: 7, count: 32))),
              let b = try? Exchange(code, mac: mac, own: .init(rawRepresentation: Data(repeating: 9, count: 32))),
              let k = try? a.keys(b.share) else { return false }
        let sum = SHA256.hash(data: a.share + b.share + k.proof + k.box.withUnsafeBytes { Data($0) })
        return sum.map { String(format: "%02x", $0) }.joined() == "0e655966f911ebf7271da73d121ffab7e4ad8791caa01bfc77a876ca5f68aacb"
    }
    #endif

    // MARK: Asking the computer

    private static var wrong: RelayConnection.RelayError {
        .refused(tr("That code is wrong or no longer works. Look at the computer, it may show a new one.", "Код неверный или уже не работает. Посмотрите на компьютер, там может быть новый."))
    }

    /// The link this code stands for, from the computer that shows it.
    func link(relay: String = Macs.newRelay) async throws -> PairLink {
        let base = relay.trimmingCharacters(in: CharacterSet(charactersIn: "/"))
        guard let ask = URL(string: base.replacingOccurrences(of: "ws", with: "http", options: .anchored) + "/v1/code/" + room) else { throw Self.wrong }
        let data: Data, answer: URLResponse
        do {
            (data, answer) = try await URLSession.shared.data(for: URLRequest(url: ask, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 15))
        } catch { throw RelayConnection.plain(error) }
        switch (answer as? HTTPURLResponse)?.statusCode {
        case 200: break
        case 429: throw RelayConnection.RelayError.refused(tr("Too many tries. Wait a minute.", "Слишком много попыток. Подождите минуту."))
        default: throw Self.wrong
        }
        guard let mac = (try? JSONSerialization.jsonObject(with: data) as? [String: String])?["mac"], PairLink.isID(mac),
              let url = URL(string: base + "/v1/phone?id=" + mac) else { throw Self.wrong }

        let socket = URLSessionSocket(url: url)
        defer { socket.close() }
        let exchange = try Exchange(self, mac: mac)
        do {
            return try await RelayConnection.within(20, on: socket) {
                func say(_ m: [String: String]) async throws -> [String: Any] {
                    let out = try JSONSerialization.data(withJSONObject: m)
                    try await withCheckedThrowingContinuation { (c: CheckedContinuation<Void, Error>) in
                        socket.send(out) { e in if let e { c.resume(throwing: e) } else { c.resume() } }
                    }
                    let reply = try JSONSerialization.jsonObject(with: try await socket.receive()) as? [String: Any] ?? [:]
                    if let why = reply["error"] as? String { throw RelayConnection.refusal(why, code: reply["code"] as? String) }
                    return reply
                }
                func bytes(_ v: Any?) throws -> Data {
                    guard let d = (v as? String).flatMap({ Data(base64Encoded: $0) }) else { throw RelayConnection.RelayError.protocolError("unexpected reply") }
                    return d
                }
                let theirs = try bytes(try await say(["t": "code", "room": room, "share": exchange.share.base64EncodedString()])["share"])
                let keys = try exchange.keys(theirs)
                let box = try bytes(try await say(["t": "proof", "proof": keys.proof.base64EncodedString()])["box"])
                // Only who knows the digits can have sealed it: this is what tells the computer from somebody in the middle.
                let text = String(decoding: try ChaChaPoly.open(ChaChaPoly.SealedBox(combined: box), using: keys.box), as: UTF8.self)
                guard let link = PairLink(text), link.macID == mac else { throw RelayConnection.RelayError.protocolError("unexpected reply") }
                return link
            }
        } catch {
            if socket.closeCode == 4404 { throw RelayConnection.RelayError.offline }
            throw RelayConnection.plain(error)
        }
    }
}
