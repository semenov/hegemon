import XCTest
@testable import Hegemon

/// A chat and the list while the connection breaks and comes back: nothing is lost, nothing is there twice.
@MainActor final class LostTests: XCTestCase {
    private let ts = "2026-03-01T09:40:00Z"
    private func item(_ id: String, _ kind: String, _ text: String, _ state: String = "done") -> [String: Any] { ["id": id, "kind": kind, "text": text, "state": state, "ts": ts] }
    private func put(_ seq: Int, _ it: [String: Any]) -> [String: Any] { ["seq": seq, "op": "put", "item": it] }
    private func snap(_ seq: Int, _ items: [[String: Any]]) -> [String: Any] {
        ["t": "snap", "chat": "a", "seq": seq, "items": items, "state": ["status": "idle", "running": false], "meta": ["id": "a", "project": "Garden", "title": "Garden"]]
    }
    private func texts(_ c: ChatModel) -> [String] { c.boxes.map { $0.item.text ?? "" } }

    private func until(_ what: String, _ line: UInt = #line, _ ok: () -> Bool) async {
        for _ in 0..<600 { if ok() { return }; try? await Task.sleep(for: .milliseconds(5)) }
        XCTFail("waited in vain: \(what)", line: line)
    }

    // MARK: A chat by itself

    /// A chat holds it only weakly.
    private let alone = AppStore(mac: nil)
    private func chat() throws -> ChatModel {
        let c = ChatModel(id: "a", store: alone)
        c.apply(try decoded(SnapPush.self, snap(5, [item("u-1", "user", "Hello"), item("t-1", "text", "The", "streaming")])))
        return c
    }
    private func events(_ evs: [[String: Any]]) throws -> [ChatEvent] { try decoded(EventsPush.self, ["chat": "a", "events": evs]).events }

    func testOverlap() throws {
        let c = try chat()
        let grow: [[String: Any]] = [["seq": 6, "op": "append", "id": "t-1", "field": "text", "s": " gate"], put(7, item("u-2", "user", "And?"))]
        c.apply(try events(grow))
        c.apply(try events(grow + [["seq": 8, "op": "append", "id": "t-1", "field": "text", "s": " is dry"]]))
        XCTAssertEqual(texts(c), ["Hello", "The gate is dry", "And?"])
        XCTAssertEqual(c.seq, 8)
        // The chat whole, over what's there; what was on its way before it is passed over.
        c.apply(try decoded(SnapPush.self, snap(9, [item("u-1", "user", "Hello"), item("t-1", "text", "The gate is dry.")])))
        c.apply(try events([["seq": 9, "op": "append", "id": "t-1", "field": "text", "s": "."]]))
        XCTAssertEqual(texts(c), ["Hello", "The gate is dry."])
    }

    /// There's no connection. The chat whole, once it's back, mustn't take away what wasn't sent (till Dec 31 it did, without a word).
    func testNotSentStays() async throws {
        let c = try chat()
        c.send("Paint it", images: [])
        XCTAssertEqual(c.boxes.last?.item.state, "sending")
        await until("it failed") { c.boxes.last?.item.state == "failed" }
        c.apply(try decoded(SnapPush.self, snap(9, [item("u-1", "user", "Hello")])))
        XCTAssertEqual(texts(c), ["Hello", "Paint it"])
        XCTAssertEqual(c.boxes.last?.item.state, "failed")
    }

    /// "Not sent", but it had got there: the computer's word counts, whether it comes alone or with the whole chat.
    func testItGotThere() async throws {
        for whole in [false, true] {
            let c = try chat()
            c.send("Paint it", images: [])
            await until("it failed") { c.boxes.last?.item.state == "failed" }
            let id = "u-" + (try XCTUnwrap(c.boxes.last?.id.dropFirst("local-".count)))
            let it = item(id, "user", "Paint it", "sent")
            if whole { c.apply(try decoded(SnapPush.self, snap(9, [item("u-1", "user", "Hello"), it]))) } else { c.apply(try events([put(6, it)])) }
            XCTAssertEqual(c.boxes.filter { $0.item.text == "Paint it" }.map(\.id), [id], "whole: \(whole)")
        }
    }

    /// Two alike are two.
    func testTwoAlike() throws {
        let c = try chat()
        c.send("Yes", images: []); c.send("Yes", images: [])
        let mine = c.boxes.suffix(2).map { "u-" + $0.id.dropFirst("local-".count) }
        c.apply(try events([put(6, item(mine[0], "user", "Yes", "sent")), put(7, item(mine[1], "user", "Yes", "queued"))]))
        XCTAssertEqual(c.boxes.suffix(2).map(\.id), mine)
        XCTAssertEqual(c.boxes.count, 4)
    }

    // MARK: Over a connection

    private let computer = PretendComputer()
    /// What the computer has of the chat: all its events; and how many it still has at hand.
    private var log: [[String: Any]] = []

    /// Subscriptions as backend/subscribe.go answers them.
    private func store(remembers: Bool = true) async -> AppStore {
        let list: [String: Any] = ["t": "list", "rev": 1, "chats": [["id": "a", "project": "Garden", "title": "Garden", "status": "idle"]], "tasks": [], "topics": []]
        computer.fate = { r in ["/api/projects", "/api/models"].contains(r.path) ? .answer(200, []) : .answer(200, ["ok": true]) }
        computer.after = { [computer, unowned self] r in
            guard r.method == "SUB" else { return }
            if r.path == "/chats" { computer.push(list); return }
            let after = r.body["after"] as? Int ?? 0
            if after > 0, remembers { computer.push(["t": "evs", "chat": "a", "events": log.filter { $0["seq"] as! Int > after }]) }
            else { computer.push(snap(log.last?["seq"] as? Int ?? 1, log.map { $0["item"] as! [String: Any] })) }
        }
        RelayConnection.use(await computer.connection(), for: computer.id)
        return AppStore(mac: computer.paired)
    }

    func testAway() async throws {
        log = [put(1, item("u-1", "user", "Hello")), put(2, item("t-1", "text", "Hi"))]
        let s = await store()
        s.start()
        let c = s.chat("a")
        await until("the chat") { c.boxes.count == 2 && s.connection == .online }
        // It breaks, and two more come meanwhile.
        log += [put(3, item("u-3", "user", "And?")), put(4, item("t-2", "text", "Done"))]
        computer.cut()
        await until("the rest") { c.seq == 4 }
        XCTAssertEqual(texts(c), ["Hello", "Hi", "And?", "Done"])
        XCTAssertEqual(computer.requests("SUB", "/chats/a").last?.body["after"] as? Int, 2)
        XCTAssertEqual(s.chats.map(\.id), ["a"])
        s.pause()
    }

    /// The answer to a message is lost, with a server that remembers its events and one that sends the chat whole.
    func testMessageWhileItBreaks() async throws {
        for remembers in [true, false] {
            log = [put(1, item("u-1", "user", "Hello"))]
            let s = await store(remembers: remembers)
            let answers = computer.fate
            var n = 0
            computer.fate = { [unowned self] r in
                guard r.path == "/api/chats/a/messages" else { return answers(r) }
                n += 1
                let id = "u-" + (r.body["client_id"] as! String)
                if !log.contains(where: { ($0["item"] as! [String: Any])["id"] as! String == id }) { log.append(put(2, item(id, "user", "Paint it", "sent"))) }
                return n == 1 ? .doneAndLost(["ok": true]) : .answer(200, ["ok": true])
            }
            s.start()
            let c = s.chat("a")
            await until("the chat") { c.boxes.count == 1 && s.connection == .online }
            c.send("Paint it", images: [])
            await until("it's there") { c.boxes.last?.item.state == "sent" }
            XCTAssertEqual(texts(c), ["Hello", "Paint it"], "remembers: \(remembers)")
            s.pause()
        }
    }

    /// A change of the list that isn't to the one here: all of it is asked for, and shown.
    func testListThatDoesNotFit() async throws {
        let s = await store()
        s.start()
        await until("the list") { s.listLoaded && s.connection == .online }
        let asked = computer.requests("SUB", "/chats").count
        computer.push(["t": "list+", "from": 7, "rev": 8, "chats": ["gone": ["a"], "n": 0]])
        await until("it's asked for again") { self.computer.requests("SUB", "/chats").count == asked + 1 }
        XCTAssertEqual(s.chats.map(\.id), ["a"])
        s.pause()
    }
}
