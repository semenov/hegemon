import XCTest
@testable import Lunokod

/// What goes by the clock: read from the computer, and sent back as it's changed.
@MainActor final class ScheduleTests: XCTestCase {
    private func read(_ more: String) throws -> Schedule {
        try Coding.decoder.decode(Schedule.self, from: Data(#"{"id":"sch-a","chat":"c","project":"shop","title":"T","text":"Do","runs":[],\#(more)}"#.utf8))
    }

    func testWhen() throws {
        var w = Schedule.When(try read(#""at":["09:00","18:00"],"next":1798704000000"#))
        XCTAssertEqual(w.kind, .daily)
        XCTAssertTrue(w.words.hasSuffix("09:00, 18:00"))
        w.kind = .weekly
        XCTAssertFalse(w.isWhole, "no day is picked")
        w.days = [5, 1]
        XCTAssertEqual(w.body["days"] as? [Int], [1, 5])
        XCTAssertEqual(w.body["dates"] as? [Int], [])
        XCTAssertEqual(Schedule.When(try read(#""at":["09:00"],"dates":[31]"#)).kind, .monthly)
        let once = Schedule.When(try read(#""once":4102444800000"#))
        XCTAssertEqual(once.kind, .once)
        XCTAssertEqual(once.body["once"] as? Int, 4102444800000)
        XCTAssertNil(once.body["at"])
    }

    func testRuns() throws {
        let s = try Coding.decoder.decode(Schedule.self, from: Data(#"""
        {"id":"sch-a","chat":"c","project":"shop","title":"T","text":"Do","paused":true,"at":["09:00"],"runs":[
          {"due":1000000,"at":9000000,"task":"t","key":"hgm-aaaaaa","stage":"done"},{"nothing":1},{"due":1000000,"at":1000100,"over":"hgm-aaaaaa"}]}
        """#.utf8))
        XCTAssertEqual(s.runs.count, 2, "one that can't be read is left out")
        XCTAssertNotNil(s.runs[0].late)
        XCTAssertNil(s.runs[1].late)
        XCTAssertTrue(s.isPaused)
    }
}
