import CryptoKit
import Network
import UIKit
import XCTest
@testable import Lunokod

/// The app's own connection, store and outbox over a network that's spoiled on purpose, with a real relay and a real server behind it: tools/bad-net.sh
/// (docs/testing.md, A bad network). Without that stand these are skipped. Each case writes a line of the table: was the message there once, was the
/// answer read to its end, how soon it all went on once the network could.
@MainActor final class BadNetTests: XCTestCase {
    private static let base = ProcessInfo.processInfo.environment["BAD_NET"].flatMap(Int.init)
    private static var links = 0
    private var port: Int { Self.base! }

    private func order(_ what: String) async throws -> String {
        let (d, r) = try await URLSession(configuration: .ephemeral).data(from: URL(string: "http://127.0.0.1:\(port + 9)/" + what)!)
        let s = String(decoding: d, as: UTF8.self)
        XCTAssertEqual((r as? HTTPURLResponse)?.statusCode, 200, s)
        return s
    }
    private func net(_ way: String = "phone", _ state: String = "ok", _ more: String = "") async throws { _ = try await order("net?way=\(way)&state=\(state)" + more) }
    private func heard(_ tag: String) async throws -> Int { Int(try await order("heard?text=\(tag)")) ?? -1 }

    /// One device of the user's.
    @MainActor final class Phone {
        let store: AppStore, conn: RelayConnection
        var chat: ChatModel!
        private(set) var seen: [(Double, String)] = []
        private var watch: Task<Void, Never>?
        init(_ s: AppStore, _ c: RelayConnection) {
            (store, conn) = (s, c)
            let began = Date.now
            watch = Task { [weak self] in
                while let self, !Task.isCancelled {
                    let now = switch self.store.connection { case .online: "online"; case .connecting: "connecting"; case .offline(let t): "offline(\(t))" }
                    if self.seen.last?.1 != now { self.seen.append((Date.now.timeIntervalSince(began), now)) }
                    try? await Task.sleep(for: .milliseconds(20))
                }
            }
            self.began = began
        }
        private var began = Date.now
        /// What the screen said from now on.
        func said(since: Date) -> String { seen.filter { $0.0 >= since.timeIntervalSince(began) }.map { String(format: "%@ %.1f", $0.1, $0.0 - since.timeIntervalSince(began)) }.joined(separator: ", ") }
        func leave() { store.pause(); watch?.cancel() }
    }
    private var phones: [Phone] = []

    /// `near`: at home, where the computer can be reached directly.
    /// `bare`: there, with nothing in between, so that a server that isn't there refuses.
    private func phone(near: Bool = false, bare: Bool = false, chat: String? = nil, patience: Double = 20) async throws -> Phone {
        let said = try await order("link")
        let link = try XCTUnwrap(PairLink(said))
        let key = Curve25519.KeyAgreement.PrivateKey()
        Self.links += 1
        try await RelayConnection.tie(link, phone: key, name: "Phone \(Self.links)", ends: []).socket.close()
        let own = bare ? UInt16(try await order("port")) : nil, p = own ?? UInt16(port + 3)
        let c = RelayConnection(mac: link.mac, near: .init(ends: { _ in near ? [.hostPort(host: "127.0.0.1", port: .init(integerLiteral: p))] : [] }))
        await c.keep(key.rawRepresentation)
        RelayConnection.use(c, for: link.macID)
        let ph = Phone(AppStore(mac: link.mac), c)
        phones.append(ph)
        ph.store.start()
        if patience > 20 { ph.chat = ph.store.chat(chat!) }
        try await until("online", patience) { ph.store.connection == .online }
        let id: String
        if let chat { id = chat } else { id = try await ph.store.createChat(project: "shop", text: "hello", images: [], model: nil) }
        ph.chat = ph.store.chat(id)
        try await until("the chat", patience) { ph.chat.loaded && !ph.chat.boxes.isEmpty && !ph.chat.state.busy }
        return ph
    }

    override func setUp() async throws {
        try XCTSkipIf(Self.base == nil, "needs tools/bad-net.sh")
        continueAfterFailure = true
        for w in ["phone", "mac", "direct"] { try await net(w) }
    }
    override func tearDown() async throws { for p in phones { p.leave() }; phones = [] }

    struct InVain: Error { let what: String }
    @discardableResult
    private func until(_ what: String, _ seconds: Double, _ ok: () -> Bool) async throws -> Double {
        let t = Date.now
        while Date.now.timeIntervalSince(t) < seconds {
            if ok() { return Date.now.timeIntervalSince(t) }
            try? await Task.sleep(for: .milliseconds(20))
        }
        throw InVain(what: what)
    }

    /// A message whose answer takes some `words`/45 seconds.
    private func ask(_ p: Phone, _ tag: String, words: Int = 20, images: [Attachment] = [], files: [FileAttachment] = []) {
        let say = (1...words).map { "w\($0)" }.joined(separator: " ")
        p.chat.send("\(tag) <<<[{\"say\": \"\(say) end-\(tag)\"}]>>>", images: images, files: files)
    }
    private func text(_ p: Phone, _ s: String) -> Bool { p.chat.boxes.contains { $0.item.kind == "text" && ($0.item.text ?? "").contains(s) } }
    private func mine(_ p: Phone, _ tag: String) -> [Item] { p.chat.boxes.map(\.item).filter { $0.kind == "user" && ($0.text ?? "").hasPrefix(tag + " ") } }

    /// Waits till all is as it should be, and writes the line. `since`: when the network could again.
    private func row(_ name: String, _ p: Phone, _ tags: [String], since: Date, within: Double = 90, _ other: [Phone] = []) async throws {
        var online = -1.0, there = -1.0, whole = -1.0
        let t = Date.now
        while Date.now.timeIntervalSince(t) < within, whole < 0 {
            let passed = Date.now.timeIntervalSince(since)
            if online < 0, p.store.connection == .online { online = passed }
            let all = [p] + other
            if there < 0, tags.allSatisfy({ tag in all.allSatisfy { mine($0, tag).contains { $0.id.hasPrefix("u-") } } }) { there = passed }
            if there >= 0, tags.allSatisfy({ tag in all.allSatisfy { text($0, "end-" + tag) } }) { whole = passed }
            try? await Task.sleep(for: .milliseconds(20))
        }
        var twice: [String] = []
        for tag in tags {
            let n = try await heard(tag + " "), here = ([p] + other).map { mine($0, tag).count }
            if n != 1 || here != here.map({ _ in 1 }) { twice.append("\(tag): agent \(n), screens \(here)") }
        }
        let state = mine(p, tags.last!).map { "\($0.state ?? "")" }.joined(separator: "+")
        let line = String(format: "%@ | online %.1f | message %.1f | answer %.1f | %@ | %@ | %@", name, online, there, whole, twice.isEmpty ? "once" : twice.joined(separator: "; "), state, p.said(since: since))
        print("ROW " + line)
        if let f = ProcessInfo.processInfo.environment["BAD_NET_TABLE"], let h = FileHandle(forWritingAtPath: f) { h.seekToEndOfFile(); h.write(Data((line + "\n").utf8)); try? h.close() }
        XCTAssertTrue(twice.isEmpty, "\(name): \(twice)")
        XCTAssertGreaterThanOrEqual(whole, 0, "\(name): the answer isn't whole")
    }
    private func pause(_ s: Double) async { try? await Task.sleep(for: .seconds(s)) }

    // MARK: Another network

    func testCutInAnswer() async throws {
        let p = try await phone()
        ask(p, "A1", words: 300)
        try await until("the answer", 20) { text(p, "w50") }
        try await net("phone", "cut")
        try await row("broken in the middle of an answer", p, ["A1"], since: .now)
    }
    /// The old connection says nothing of its end.
    func testDeadInAnswer() async throws {
        let p = try await phone()
        ask(p, "A2", words: 300)
        try await until("the answer", 20) { text(p, "w50") }
        try await net("phone", "dead")
        try await row("dead without a word in the middle of an answer", p, ["A2"], since: .now)
    }
    func testDeadBeforeSending() async throws {
        let p = try await phone()
        await pause(13)
        try await net("phone", "dead")
        ask(p, "A3")
        try await row("dead without a word, then a message", p, ["A3"], since: .now)
    }
    func testCutWhileSending() async throws {
        let p = try await phone()
        try await net("phone", "ok", "&delay=400")
        ask(p, "A4")
        await pause(0.6) // it's there, the answer to it on its way
        try await net("phone", "cut")
        try await row("broken in the middle of sending", p, ["A4"], since: .now)
    }
    func testDeadWhileSending() async throws {
        let p = try await phone()
        try await net("phone", "ok", "&delay=400")
        ask(p, "A5")
        await pause(0.6)
        try await net("phone", "dead")
        try await row("dead without a word in the middle of sending", p, ["A5"], since: .now)
    }

    // MARK: Home and out

    func testOutOfTheHouse() async throws {
        let p = try await phone(near: true)
        XCTAssertEqual(p.store.way, .direct)
        ask(p, "B1", words: 300)
        try await until("the answer", 20) { text(p, "w50") }
        try await net("direct", "dead"); try await net("direct", "hole")
        ask(p, "B2")
        try await row("from the direct way to the relay, answer and message", p, ["B1", "B2"], since: .now)
        XCTAssertEqual(p.store.way, .relay)
        try await net("direct")
        let t = Date.now
        ask(p, "B3", words: 600)
        await p.conn.tryDirect(soon: true)
        try await row("home again, in the middle of an answer", p, ["B3"], since: t)
        XCTAssertEqual(p.store.way, .direct)
    }

    // MARK: Nothing passes

    func testLift() async throws {
        let p = try await phone()
        ask(p, "C1", words: 200)
        try await until("the answer", 20) { text(p, "w50") }
        try await net("phone", "hole")
        await pause(2)
        ask(p, "C2")
        await pause(20)
        try await net("phone")
        try await row("a lift, 22 s, in an answer; a message from there", p, ["C1", "C2"], since: .now)
    }
    func testLongLift() async throws {
        let p = try await phone()
        try await net("phone", "hole")
        ask(p, "C3")
        await pause(60)
        try await net("phone")
        try await row("60 s nothing passes, a message from there", p, ["C3"], since: .now)
    }
    func testNoNetwork() async throws {
        let p = try await phone()
        try await net("phone", "refuse")
        ask(p, "C4")
        await pause(40)
        try await net("phone")
        try await row("no network for 40 s, a message from there", p, ["C4"], since: .now)
    }
    func testHotel() async throws {
        let p = try await phone()
        try await net("phone", "hotel")
        ask(p, "C5")
        await pause(30)
        try await net("phone")
        try await row("a hotel's sign-in page, 30 s", p, ["C5"], since: .now)
    }
    func testSlowAndLossy() async throws {
        let p = try await phone()
        try await net("phone", "ok", "&delay=1000&loss=0.1")
        let t = Date.now
        ask(p, "C6", words: 200)
        try await row("2 s there and back, every tenth lost", p, ["C6"], since: t)
    }
    /// Connecting where an answer takes 3 s.
    func testSlowConnecting() async throws {
        let p = try await phone()
        try await net("phone", "cut", "&delay=1500")
        let t = Date.now
        ask(p, "C7")
        try await row("connecting anew, 3 s there and back", p, ["C7"], since: t)
    }

    // MARK: Much to carry, slowly

    private func picture(_ n: Int) -> Attachment {
        var g = SystemRandomNumberGenerator()
        let f = UIGraphicsImageRendererFormat(); f.scale = 1
        let im = UIGraphicsImageRenderer(size: CGSize(width: 1200, height: 900), format: f).image { c in
            for y in stride(from: 0, to: 900, by: 6) { for x in stride(from: 0, to: 1200, by: 6) {
                UIColor(hue: .random(in: 0...1, using: &g), saturation: 1, brightness: .random(in: 0...1, using: &g), alpha: 1).setFill(); c.fill(CGRect(x: x, y: y, width: 6, height: 6))
            } }
        }
        return Attachment(image: im)!
    }
    func testPicturesSlowly() async throws {
        let p = try await phone()
        let all = (0..<4).map(picture)
        print("pictures: \(all.map(\.data.count))")
        try await net("phone", "ok", "&delay=100&rate=30000")
        let t = Date.now
        ask(p, "D1", images: all)
        try await row("4 pictures at 30 KB/s", p, ["D1"], since: t, within: 200)
    }
    func testPictureBreaks() async throws {
        let p = try await phone()
        try await net("phone", "ok", "&rate=100000")
        ask(p, "D2", images: [picture(0), picture(1)])
        await pause(3)
        try await net("phone", "cut", "&rate=100000")
        try await row("pictures, broken in the middle", p, ["D2"], since: .now)
    }
    func testFileBreaks() async throws {
        let p = try await phone()
        try await net("phone", "ok", "&rate=300000")
        ask(p, "D3", files: [FileAttachment(name: "a.bin", data: Data((0..<3_000_000).map { _ in UInt8.random(in: 0...255) }))])
        for _ in 0..<3 { await pause(3); try await net("phone", "cut", "&rate=300000") }
        try await row("a file of 3 MB, broken three times", p, ["D3"], since: .now, within: 120)
    }
    func testFileStands() async throws {
        let p = try await phone()
        try await net("phone", "ok", "&rate=300000")
        ask(p, "D4", files: [FileAttachment(name: "a.bin", data: Data((0..<3_000_000).map { _ in UInt8.random(in: 0...255) }))])
        await pause(3)
        try await net("phone", "dead")
        try await row("a file, its connection dead without a word", p, ["D4"], since: .now, within: 120)
    }
    /// A long chat comes whole over a slow network, while the app asks for this and that.
    func testLongChatSlowly() async throws {
        let p = try await phone()
        for n in 0..<5 {
            let junk = Data((0..<110_000).map { _ in UInt8.random(in: 0...255) }).base64EncodedString()
            p.chat.send("E\(n) <<<[{\"say\": \"\(junk) end-E\(n)\"}]>>>", images: [])
            try await until("E\(n)", 60) { text(p, "end-E\(n)") }
        }
        try await net("phone", "ok", "&delay=100&rate=30000")
        let t = Date.now
        // A project has one chat, so this one is told which, and opens it only now.
        let q = try await phone(chat: p.chat.id, patience: 100)
        XCTAssertGreaterThan(q.chat.boxes.reduce(0) { $0 + ($1.item.text ?? "").count }, 500_000)
        try await row("a long chat opened at 30 KB/s", q, ["E4"], since: t, within: 200)
    }

    // MARK: The computer

    func testServerRestarts() async throws {
        let p = try await phone()
        ask(p, "F1", words: 400)
        try await until("the answer", 20) { text(p, "w50") }
        _ = try await order("server?do=restart")
        let t = Date.now
        ask(p, "F2")
        try await row("the server started anew, a message right then", p, ["F2"], since: t)
    }
    /// At home, by the direct way: the server goes over to a new version, and then it's away for 6 s, as after a crash.
    func testServerRestartsAtHome() async throws {
        let p = try await phone(near: true, bare: true)
        XCTAssertEqual(p.store.way, .direct)
        for n in 1...3 {
            _ = try await order("server?do=restart")
            let t = Date.now
            ask(p, "F6\(n)")
            try await row("at home, the server started anew", p, ["F6\(n)"], since: t)
        }
        _ = try await order("server?do=off")
        await pause(6)
        _ = try await order("server?do=on")
        let t = Date.now
        ask(p, "F7")
        try await row("at home, the server away for 6 s", p, ["F7"], since: t)
        XCTAssertEqual(p.store.way, .direct)
    }
    func testComputerSleeps() async throws {
        let p = try await phone()
        _ = try await order("server?do=sleep")
        ask(p, "F3")
        await pause(70)
        _ = try await order("server?do=wake")
        try await row("the computer slept 70 s, a message meanwhile", p, ["F3"], since: .now)
    }
    /// Only the computer is without a network, longer than its first tries.
    func testComputerOffline() async throws {
        let p = try await phone()
        try await net("mac", "refuse")
        await pause(75)
        try await net("mac")
        ask(p, "F4")
        try await row("the computer was offline for 75 s", p, ["F4"], since: .now)
    }
    func testComputersNetworkDies() async throws {
        let p = try await phone()
        try await net("mac", "dead")
        ask(p, "F5")
        try await row("the computer's connection dead without a word", p, ["F5"], since: .now)
    }
    func testRelayRestarts() async throws {
        let p = try await phone()
        ask(p, "G1", words: 300)
        try await until("the answer", 20) { text(p, "w50") }
        _ = try await order("relay?do=off")
        ask(p, "G2")
        await pause(20)
        _ = try await order("relay?do=on")
        try await row("the relay away for 20 s, a message meanwhile", p, ["G1", "G2"], since: .now)
    }

    // MARK: The app leaves the screen

    func testBackLater() async throws {
        let p = try await phone()
        ask(p, "H1", words: 100)
        await pause(1)
        p.store.pause()
        await pause(14)
        try await net("phone", "dead")
        p.store.start()
        ask(p, "H2")
        try await row("back to the app, its connection dead, a message at once", p, ["H1", "H2"], since: .now)
    }

    // MARK: Two devices

    func testTwo() async throws {
        let p = try await phone(), q = try await phone(near: true, chat: p.chat.id)
        try await net("phone", "refuse") // only p goes that way
        ask(p, "I1")
        ask(q, "I2")
        try await until("the other's answer", 30) { text(q, "end-I2") }
        await pause(5)
        try await net("phone")
        try await row("two devices, one without a network", p, ["I1", "I2"], since: .now, [q])
    }
}
