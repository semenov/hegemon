import XCTest
@testable import Hegemon

/// How a task stands, by what the computer says of it: a new one, one from before it said so, one from after this app.
final class TaskTests: XCTestCase {
    private func task(_ more: [String: Any]) throws -> Todo { try decoded(["id": "t", "text": "Paint the gate"].merging(more) { $1 }) }

    func testStages() throws {
        for (stage, standing, status) in [("new", Todo.Stage.new, Todo.Status.new), ("running", .running, .running), ("waiting", .waiting, .new), ("needs_you", .needsYou, .needsYou),
                                          ("done", .done, .done), ("cancelled", .cancelled, .cancelled)] {
            let t = try task(["stage": stage])
            XCTAssertEqual(t.standing, standing)
            XCTAssertEqual(t.status, status)
        }
        XCTAssertEqual(try task(["stage": "waiting", "running": true]).status, .running, "at its long command")
    }

    func testWithoutStage() throws {
        for more in [[:], ["stage": "dreaming"]] as [[String: Any]] {
            func standing(_ m: [String: Any]) throws -> Todo.Stage { try task(m.merging(more) { $1 }).standing }
            XCTAssertEqual(try standing([:]), .new)
            XCTAssertEqual(try standing(["running": true]), .running)
            XCTAssertEqual(try standing(["skipped": "Which color?"]), .needsYou)
            XCTAssertEqual(try standing(["done": 1772355600000, "skipped": "Which color?"]), .done)
        }
    }

    func testWaits() throws {
        let soon = (Date().timeIntervalSince1970 + 600) * 1000
        XCTAssertTrue(try task(["running": true, "until": soon]).isLater)
        XCTAssertFalse(try task(["running": true, "until": 1000]).isLater)
        XCTAssertTrue(try task(["parked": true]).isParked)
        XCTAssertFalse(try task(["parked": true, "answer": "Green"]).isParked, "the user has answered")
        XCTAssertTrue(try task(["finished": 1772355600000]).toMerge)
        XCTAssertFalse(try task(["finished": 1772355600000, "enclosed": ["pictures": 1]]).toMerge)
        XCTAssertTrue(try task(["running": true, "keeps": "folder", "long": [["task": "r1", "type": "command"]]]).waitsForRun)
    }

    func testAgents() throws {
        for (tag, engine) in [("claude", Engine.claude), ("codex", .codex), ("opencode", .openCode), ("antigravity", .antigravity), ("another", .claude)] {
            XCTAssertEqual(try task(["engine": tag]).doer, engine)
        }
        XCTAssertEqual(try task([:]).doer, .claude)
        XCTAssertEqual(["haiku", "cx:gpt-6-luna", "or:x/y", "go:glm-5.3", "ag:gemini"].map { Engine($0) }, [.claude, .codex, .openCode, .openCode, .antigravity])
    }
}
