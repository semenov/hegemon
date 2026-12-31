import XCTest
@testable import Hegemon

/// The microphone taken away in the middle of a dictation (`MicrophoneCut`).
@MainActor final class CutTests: XCTestCase {
    func testCall() {
        var c = MicrophoneCut(held: true, at: 100)
        XCTAssertTrue(c.shows)
        XCTAssertEqual(c.step(at: 101), .wait)
        XCTAssertEqual(c.step(at: 219), .wait, "nothing is tried while the call lasts")
        c.over(at: 219)
        XCTAssertEqual(c.step(at: 219), .open)
        c.didNotOpen(at: 219)
        XCTAssertEqual(c.step(at: 219.5), .wait)
        XCTAssertEqual(c.step(at: 220), .open, "the line isn't free at once")
        XCTAssertEqual(c.step(at: 229), .giveUp)
    }

    func testLongCall() {
        let c = MicrophoneCut(held: true, at: 100)
        XCTAssertEqual(c.step(at: 220), .giveUp)
    }

    func testTakenAgain() {
        var c = MicrophoneCut(held: true, at: 0)
        c.over(at: 50)
        c.taken(at: 51)
        XCTAssertEqual(c.step(at: 60), .wait)
        XCTAssertEqual(c.step(at: 171), .giveUp)
    }

    /// Siri went away and nobody said so: one try each time the app is back.
    func testNotSaid() {
        var c = MicrophoneCut(held: true, at: 0)
        c.back(at: 5)
        XCTAssertEqual(c.step(at: 5), .open)
        c.didNotOpen(at: 5)
        XCTAssertEqual(c.step(at: 60), .wait)
        c.back(at: 61)
        XCTAssertEqual(c.step(at: 61), .open)
    }

    func testHeadset() {
        var c = MicrophoneCut(held: false, at: 0)
        XCTAssertFalse(c.shows)
        XCTAssertEqual(c.step(at: 0), .open)
        c.didNotOpen(at: 0)
        XCTAssertTrue(c.shows)
        XCTAssertEqual(c.step(at: 1), .open)
        c.didNotOpen(at: 9.5)
        XCTAssertEqual(c.step(at: 10), .giveUp, "it doesn't go on forever")
    }
}
