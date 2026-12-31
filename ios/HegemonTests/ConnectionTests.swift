import XCTest
@testable import Hegemon

/// Requests over a connection that breaks: each is done once, or it's said that it isn't known.
final class ConnectionTests: XCTestCase {
    private typealias Err = RelayConnection.RelayError
    private let computer = PretendComputer()

    private func fails(_ why: RelayConnection.RelayError, _ line: UInt = #line, _ op: () async throws -> Void) async {
        do { try await op(); XCTFail("no error", line: line) } catch { XCTAssertEqual(error as? RelayConnection.RelayError, why, line: line) }
    }
    private let body = Data(#"{"text":"Paint the gate"}"#.utf8)

    /// The first time as `first` says, then well.
    private func once(_ first: PretendComputer.Fate) {
        var n = 0
        computer.fate = { _ in n += 1; return n == 1 ? first : .answer(200, ["n": n]) }
    }

    func testAnswer() async throws {
        let c = await computer.connection()
        let (status, data) = try await c.request("POST", "/api/x", body: body, timeout: 2)
        XCTAssertEqual(status, 200)
        XCTAssertEqual(String(decoding: data, as: UTF8.self), #"{"ok":true}"#)
        XCTAssertEqual(computer.done.first?.body["text"] as? String, "Paint the gate")
    }

    func testAnswerLost() async throws {
        once(.doneAndLost(["n": 1]))
        let c = await computer.connection()
        let (_, data) = try await c.request("POST", "/api/x", body: body, timeout: 2)
        XCTAssertEqual(String(decoding: data, as: UTF8.self), #"{"n":1}"#, "the answer it gave the first time")
        XCTAssertEqual(computer.done.count, 1)
        XCTAssertEqual(computer.came.count, 2)
        XCTAssertEqual(Set(computer.came.map(\.key)).count, 1, "under one key")
    }

    /// A subscription stays with its connection.
    func testOnOneConnection() async throws {
        let c = await computer.connection()
        let one = try await c.connectIfNeeded()
        _ = try await c.request("SUB", "/chats", body: nil, timeout: 2, on: one)
        computer.fate = { _ in .lost }
        await fails(.connectionLost) { _ = try await c.request("SUB", "/chats/a", body: nil, timeout: 2, on: one) }
        XCTAssertEqual(computer.sockets.count, 1, "it isn't sent again")
        let two = try await c.connectIfNeeded()
        XCTAssertNotEqual(one, two)
        await fails(.connectionLost) { _ = try await c.request("SUB", "/chats/a", body: nil, timeout: 2, on: one) }
        XCTAssertEqual(computer.came.count, 2)
    }

    func testRequestLost() async throws {
        once(.lost)
        let c = await computer.connection()
        _ = try await c.request("POST", "/api/x", body: body, timeout: 2)
        XCTAssertEqual(computer.done.count, 1)
    }

    /// The new one remembers nothing: whether it was done isn't known, so it isn't sent again.
    func testServerStartedAnew() async {
        once(.doneAndLost([:]))
        computer.after = { [computer] _ in computer.run = "second" }
        let c = await computer.connection()
        await fails(.connectionLost) { _ = try await c.request("POST", "/api/x", body: body, timeout: 2) }
        XCTAssertEqual(computer.came.count, 1)
    }

    func testOldServer() async throws {
        computer.run = nil
        once(.doneAndLost([:]))
        var c = await computer.connection()
        await fails(.connectionLost) { _ = try await c.request("POST", "/api/x", body: body, timeout: 2) }
        XCTAssertEqual(computer.came.count, 1)
        // A message has its own number, by which any server knows it.
        once(.doneAndLost([:]))
        c = await computer.connection()
        _ = try await c.request("POST", "/api/chats/a/messages", body: Data(#"{"client_id":"m1","text":"a"}"#.utf8), timeout: 2)
        XCTAssertEqual(computer.came.dropFirst().map { $0.body["client_id"] as? String }, ["m1", "m1"])
    }

    /// The computer is only slow: asking once more wouldn't help.
    func testSlow() async {
        computer.fate = { _ in .silence }
        let c = await computer.connection()
        await fails(.timeout) { _ = try await c.request("GET", "/api/x", body: nil, timeout: 0.05) }
        XCTAssertEqual(computer.came.count, 1)
    }

    /// iOS has killed the socket without a word.
    func testDead() async throws {
        once(.silence)
        let c = await computer.connection()
        computer.deaf = true
        _ = try await c.request("GET", "/api/x", body: nil, timeout: 0.05)
        XCTAssertEqual(computer.came.count, 2)
        XCTAssertEqual(computer.sockets.count, 2)
    }

    func testUnchanged() async throws {
        computer.fate = { r in r.json["if_none_match"] as? String == "e1" ? .answer(304, NSNull()) : .answer(200, ["name": "Garden"], etag: "e1") }
        let c = await computer.connection()
        let first = try await c.request("GET", "/api/x", body: nil, timeout: 2), again = try await c.request("GET", "/api/x", body: nil, timeout: 2)
        XCTAssertEqual(again.0, 200)
        XCTAssertEqual(first.1, again.1)
    }

    /// What was changed on the way, or comes a second time, is passed over.
    func testSpoiled() async throws {
        let c = await computer.connection()
        try await c.connectIfNeeded()
        let s = try XCTUnwrap(computer.sockets.last), one = s.sealed(["t": "one"])
        var bad = s.sealed(["t": "bad"])
        bad[bad.count - 1] ^= 1
        for f in [one, one, bad, Data(), Data("{}".utf8), s.sealed(["t": "two"])] { s.give(f) }
        s.close()
        var came: [String] = []
        for await ev in c.events {
            if case .lost = ev { break }
            guard case .push(let d) = ev else { continue }
            came.append(try XCTUnwrap((JSONSerialization.jsonObject(with: d) as? [String: Any])?["t"] as? String))
        }
        XCTAssertEqual(came, ["one", "two"])
    }

    func testAnotherComputer() async {
        computer.impostor = true
        let c = await computer.connection()
        await fails(.timeout) { _ = try await c.request("GET", "/api/x", body: nil, timeout: 0.05) }
        XCTAssertTrue(computer.came.isEmpty, "it can't read what's sent")
    }

    func testRefusals() async {
        for (says, why) in [(["error": "gone", "code": "not_paired"], Err.notPaired), (["error": "old", "code": "app_too_old"], .oldApp),
                            (["error": "not paired"], .notPaired), (["error": "This app is too old for it"], .oldApp), (["error": "Busy", "code": "later"], .refused("Busy"))] {
            computer.refusal = says
            let c = await computer.connection()
            await fails(why) { try await c.connectIfNeeded() }
        }
    }

    func testOffline() async {
        computer.closes = 4404
        let c = await computer.connection()
        await fails(.offline) { _ = try await c.request("GET", "/api/x", body: nil, timeout: 2) }
        XCTAssertEqual(computer.sockets.count, 2, "it may just be connecting anew")
    }
}
