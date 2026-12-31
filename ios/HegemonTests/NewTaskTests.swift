import XCTest
@testable import Hegemon

/// A task given from the screen of all tasks, until it's among them.
final class NewTaskTests: XCTestCase {
    private func chat(_ status: String) throws -> ChatSummary { try decoded(["id": "c", "project": "garden", "title": "garden", "status": status]) }
    private func task(_ created: Double, chat: String = "c") throws -> TaskRow { try decoded(["id": "t\(created)", "text": "Paint the gate", "created": created, "chat": chat, "project": "garden"]) }

    func testFollowed() throws {
        let old = try task(100), asked = AskedTask(id: "m", project: "garden", chat: "c", text: "Mend the fence", after: AskedTask.latest(in: "c", [old]))
        let idle = try chat("idle"), busy = try chat("thinking")
        XCTAssertEqual(asked.now(idle, [old])?.state, .sent, "the agent hasn't begun")
        let writing = try XCTUnwrap(asked.now(busy, [old, task(200, chat: "another")]))
        XCTAssertEqual(writing.state, .writing)
        XCTAssertNil(try writing.now(busy, [old, task(200)]), "its task is there")
        let answered = try XCTUnwrap(writing.now(idle, [old]))
        XCTAssertEqual(answered.state, .answered)
        XCTAssertEqual(answered.now(idle, [old])?.state, .answered, "till it's read or put away")
        XCTAssertNil(answered.now(nil, [old]), "the chat is gone")
    }

    func testFirstTask() throws {
        let asked = AskedTask(id: "m", project: "garden", chat: "c", text: "Mend the fence", after: AskedTask.latest(in: nil, []))
        XCTAssertNil(asked.now(try chat("thinking"), [try task(100)]))
    }
}
