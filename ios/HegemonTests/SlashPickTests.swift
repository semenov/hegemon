import XCTest
@testable import Hegemon

final class SlashPickTests: XCTestCase {
    func testArrows() {
        var p = SlashPick(names: ["compact", "context", "cost"])
        XCTAssertEqual(p.lit, "compact")
        p.chosen = p.moved(1)
        XCTAssertEqual(p.lit, "context")
        p.chosen = p.moved(2)
        XCTAssertEqual(p.lit, "compact", "past the end from the top")
        p.chosen = p.moved(-1)
        XCTAssertEqual(p.lit, "cost")
        XCTAssertNil(SlashPick(names: []).moved(1))
    }

    /// The next letter took the lit one out of the list.
    func testGone() {
        XCTAssertEqual(SlashPick(names: ["compact"], chosen: "cost").lit, "compact")
        XCTAssertNil(SlashPick(names: [], chosen: "cost").lit)
    }

    func testReturn() {
        XCTAssertEqual(SlashPick(names: ["compact", "context"]).onReturn(typed: "/co"), "compact")
        XCTAssertNil(SlashPick(names: ["compact"]).onReturn(typed: "/compact"), "typed in full: it's sent")
        XCTAssertEqual(SlashPick(names: ["review", "review-pr"], chosen: "review-pr").onReturn(typed: "/review"), "review-pr")
        XCTAssertNil(SlashPick(names: []).onReturn(typed: "/Users/me"))
    }
}
