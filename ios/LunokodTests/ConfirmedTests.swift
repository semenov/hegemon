import XCTest
@testable import Lunokod

/// An answer to a request, Stop and another model: shown as done only once the computer has said so, and what didn't get there can be sent again.
@MainActor final class ConfirmedTests: XCTestCase {
    private let computer = PretendComputer()
    private var s: AppStore!
    /// What the computer says to the call in question.
    private var fate: PretendComputer.Fate = .answer(200, ["ok": true])

    private func until(_ what: String, _ line: UInt = #line, _ ok: () -> Bool) async {
        for _ in 0..<600 { if ok() { return }; try? await Task.sleep(for: .milliseconds(5)) }
        XCTFail("waited in vain: \(what)", line: line)
    }

    private func ask(_ state: String) -> [String: Any] {
        ["id": "k-1", "kind": "ask", "tool": "Bash", "input": ["command": "make"], "request_id": "r1", "state": state, "ts": "2026-03-01T09:40:00Z"]
    }
    private func snap(_ seq: Int, _ state: String) -> [String: Any] {
        ["t": "snap", "chat": "a", "seq": seq, "items": [ask(state)], "state": ["status": "working", "running": true],
         "meta": ["id": "a", "project": "Garden", "title": "Garden", "model": "opus", "effort": "high"]]
    }

    private func chat() async -> ChatModel {
        let path = "/api/chats/a"
        computer.fate = { [unowned self] r in
            if ["/api/projects", "/api/models"].contains(r.path) { return .answer(200, []) }
            return r.path.hasPrefix(path) && !r.path.hasSuffix("/read") ? fate : .answer(200, ["ok": true])
        }
        computer.after = { [computer, unowned self] r in
            guard r.method == "SUB" else { return }
            if r.path == "/chats" { computer.push(["t": "list", "rev": 1, "chats": [["id": "a", "project": "Garden", "title": "Garden", "status": "working"]], "tasks": [], "topics": []]) }
            else { computer.push(snap(1, "pending")) }
        }
        RelayConnection.use(await computer.connection(), for: computer.id)
        s = AppStore(mac: computer.paired)
        s.start()
        let c = s.chat("a")
        await until("the chat") { c.boxes.count == 1 && self.s.connection == .online }
        return c
    }

    func testAnswer() async {
        let c = await chat()
        fate = .answer(502, ["error": "Not now"])
        var taken = await c.answer(c.boxes[0].item, allow: true)
        XCTAssertFalse(taken)
        XCTAssertEqual(c.boxes[0].item.state, "pending")
        XCTAssertEqual(c.answering["k-1"], .failed("Not now"))
        // Again: the computer takes it, and the card waits for its word.
        fate = .answer(200, ["ok": true])
        taken = await c.answer(c.boxes[0].item, allow: true)
        XCTAssertTrue(taken)
        XCTAssertEqual(c.boxes[0].item.state, "pending")
        XCTAssertEqual(c.answering["k-1"], .taken)
        let sent = computer.requests("POST", "/api/chats/a/answer").count
        taken = await c.answer(c.boxes[0].item, allow: false)
        XCTAssertFalse(taken, "a second one")
        XCTAssertEqual(computer.requests("POST", "/api/chats/a/answer").count, sent)
        computer.push(["t": "evs", "chat": "a", "events": [["seq": 2, "op": "put", "item": ask("allowed")]]])
        await until("its word") { c.boxes[0].item.state == "allowed" }
        XCTAssertNil(c.answering["k-1"])
        s.pause()
    }

    /// The answer got there and only the word of it was lost: what the computer says of the request counts, and the error goes.
    func testAnswerGotThere() async {
        let c = await chat()
        fate = .answer(502, ["error": "Not now"])
        await c.answer(c.boxes[0].item, allow: true)
        computer.push(snap(2, "pending"))
        await until("the chat anew") { c.seq == 2 }
        XCTAssertEqual(c.answering["k-1"], .failed("Not now"), "it's still to be sent")
        computer.push(snap(3, "allowed"))
        await until("the chat anew") { c.seq == 3 }
        XCTAssertNil(c.answering["k-1"])
        s.pause()
    }

    func testStop() async {
        let c = await chat()
        fate = .answer(409, ["error": "Not now"])
        c.interrupt(); c.interrupt()
        XCTAssertTrue(c.stopping)
        await until("it's said") { c.problem?.hasSuffix("Not now") == true }
        XCTAssertFalse(c.stopping)
        XCTAssertEqual(computer.requests("POST", "/api/chats/a/interrupt").count, 1, "two taps are one")
        let stopped = await c.stopTask("b1")
        XCTAssertFalse(stopped)
        s.pause()
    }

    func testModel() async {
        let c = await chat()
        let was = c.pick
        fate = .answer(409, ["error": "Not now"])
        c.setModel(ModelPick("sonnet", "low"))
        XCTAssertEqual(c.pick, was)
        XCTAssertEqual(c.comingModel, ModelPick("sonnet", "low"))
        await until("it's said") { c.problem?.hasSuffix("Not now") == true }
        XCTAssertEqual(c.pick, was)
        XCTAssertNil(c.comingModel)
        fate = .answer(200, ["ok": true])
        c.setModel(ModelPick("sonnet", "low"))
        await until("it's changed") { c.pick == ModelPick("sonnet", "low") }
        XCTAssertNil(c.comingModel)
        s.pause()
    }
}
