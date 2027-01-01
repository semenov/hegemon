import CryptoKit
import XCTest
@testable import Hegemon

/// The direct way counts only once the computer has shown that it's itself: in somebody else's network anybody can be at its address, say "welcome"
/// and answer pings.
final class DirectTests: XCTestCase {
    private let computer = PretendComputer(), stranger = PretendComputer()
    private let phone = Curve25519.KeyAgreement.PrivateKey()

    override func setUp() { Direct.forget(computer.id) }
    override func tearDown() { Direct.forget(computer.id) }

    private func way(_ c: RelayConnection) async -> Way? {
        for await e in c.events { if case .on(let way, _, _) = e { return way } }
        return nil
    }
    private func get(_ c: RelayConnection) async throws { _ = try await c.request("GET", "/api/x", body: nil, timeout: 2) }

    func testStranger() async throws {
        let c = await computer.connection(near: PretendComputer.near(stranger))
        try await get(c)
        let way = await way(c)
        XCTAssertEqual(way, .relay)
        XCTAssertEqual(stranger.sockets.count, 1, "it was tried")
        XCTAssertTrue(stranger.came.isEmpty)
        XCTAssertEqual(computer.done.map(\.path), ["/api/x"], "no proof is asked of the relay's way")
    }

    func testComputer() async throws {
        let relay = PretendComputer()
        relay.closes = 4404
        let near = PretendComputer.near(computer)
        let c = RelayConnection(mac: computer.paired, near: near) { _ in relay.socket() }
        await c.keep(phone.rawRepresentation)
        for _ in 0..<3 { try await get(c) } // the numbers of the messages go on after the proof's
        computer.push(["t": "one"])
        var way: Way?
        for await e in c.events {
            if case .on(let w, _, _) = e { way = w }
            if case .push = e { break }
        }
        XCTAssertEqual(way, .direct)
        XCTAssertEqual(computer.done.map(\.path), ["/api/version", "/api/x", "/api/x", "/api/x"])
    }

    /// The server starts anew: nobody listens for a moment, and the relay says the computer is away. It's tried again there, not waited for.
    func testRefusedThenThere() async throws {
        let relay = PretendComputer()
        relay.closes = 4404
        computer.refuses = 3
        let c = RelayConnection(mac: computer.paired, near: PretendComputer.near(computer)) { _ in relay.socket() }
        await c.keep(phone.rawRepresentation)
        let t = Date.now
        try await c.connectIfNeeded()
        XCTAssertLessThan(Date.now.timeIntervalSince(t), 2)
        let way = await way(c)
        XCTAssertEqual(way, .direct)
        XCTAssertEqual(relay.sockets.count, 1)
        XCTAssertEqual(computer.sockets.count, 4)
    }

    /// Refused for good: the relay is there at once, without the direct way's head start, and nothing hangs without it either.
    func testRefused() async throws {
        Macs.defaults.set(Way.direct.rawValue, forKey: "directLast." + computer.id) // 1.2 s ahead
        let nobody = PretendComputer()
        nobody.refuses = 1000
        let c = await computer.connection(near: PretendComputer.near(nobody))
        var t = Date.now
        try await get(c)
        XCTAssertLessThan(Date.now.timeIntervalSince(t), 0.8)
        let away = PretendComputer()
        away.closes = 4404
        let d = await away.connection(near: PretendComputer.near(nobody))
        t = .now
        do { try await d.connectIfNeeded(); XCTFail("nobody is there") } catch { XCTAssertEqual(error as? RelayConnection.RelayError, .offline) }
        XCTAssertLessThan(Date.now.timeIntervalSince(t), 3.2)
    }

    /// Going over from the relay: the stranger isn't gone to, the computer is.
    func testGoingOver() async throws {
        for (who, count) in [(stranger, 1), (computer, 2)] {
            Direct.forget(computer.id)
            computer.closes = nil
            let near = PretendComputer.near(who), there = Box(false)
            let c = await computer.connection(near: .init(ends: { there.value ? near.ends($0) : [] }, socket: near.socket, proof: near.proof))
            try await get(c)
            there.value = true
            await c.tryDirect(soon: true)
            try await get(c)
            let n = try await c.connectIfNeeded()
            XCTAssertEqual(n, count)
        }
    }

    func testTying() async throws {
        // The code isn't used up by a stranger.
        _ = try await RelayConnection.tie(computer.link, phone: phone, name: "Phone", ends: PretendComputer.near(stranger).ends(""), near: PretendComputer.near(stranger)) { [computer] _ in computer.socket() }
        XCTAssertEqual(computer.hellos, ["pair"])
        XCTAssertEqual(stranger.hellos, ["pair"])
    }

    func testTyingDirectly() async throws {
        let near = PretendComputer.near(computer)
        _ = try await RelayConnection.tie(computer.link, phone: phone, name: "Phone", ends: near.ends(""), near: near) { _ in XCTFail("no relay is needed"); return PretendComputer().socket() }
        XCTAssertEqual(computer.hellos, ["pair"])
    }

    /// It has taken the device, but its answer was lost: the code is used up, and the device is on the list.
    func testTyingAnswerLost() async throws {
        computer.fate = { _ in .silence }
        let near = PretendComputer.near(computer)
        _ = try await RelayConnection.tie(computer.link, phone: phone, name: "Phone", ends: near.ends(""), near: near) { [computer] _ in computer.socket() }
        XCTAssertEqual(computer.hellos, ["pair", "hello"])
    }
}

private final class Box<T>: @unchecked Sendable {
    var value: T
    init(_ v: T) { value = v }
}
