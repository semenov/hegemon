import XCTest

/// Search ranks names first (homebase, then photos), then descriptions (gamma: "home server"),
/// and doesn't find "ho" inside a word of a message (alpha: "iPhone"); New project comes last.
/// Needs the scratch projects homebase, photos, gamma, alpha; LUNOKOD_SHOTS=<dir>.
final class SearchOrder: XCTestCase {
    func testSearchOrder() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launch()
        XCTAssertTrue(app.buttons["list.new"].waitForExistence(timeout: 15))
        sleep(2)
        app.buttons["list.search"].tap() // widens into the field, focused
        let search = app.textFields["list.query"]
        XCTAssertTrue(search.waitForExistence(timeout: 3))
        search.typeText("ho")
        sleep(1)
        if let dir = env["LUNOKOD_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("search-ho.png"))
        }
        let ys = ["homebase", "photos", "gamma"].map { app.buttons["row." + $0].frame.minY }
        XCTAssertEqual(ys, ys.sorted(), "names first, then descriptions")
        XCTAssertFalse(app.buttons["row.alpha"].exists, "\"ho\" inside iPhone isn't a match")
        XCTAssertGreaterThan(app.buttons["search.new"].frame.minY, ys.last!)
    }
}
