import XCTest

/// The 5-hour limit's ring over the list, and the limits it opens. TOWER_SHOTS=<dir> saves screenshots there.
/// TOWER_LIMIT=<what the ring should say, "28% used">; "none": there's no ring.
final class ListLimit: XCTestCase {
    func testLimit() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            sleep(1)
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("limit-" + n + ".png"))
            }
        }
        XCTAssertTrue(app.buttons["list.settings"].waitForExistence(timeout: 20))
        sleep(4) // the list from the Mac
        shot("1-list")
        let ring = app.buttons["list.limits"]
        if env["TOWER_LIMIT"] == "none" { XCTAssertFalse(ring.exists); return }
        XCTAssertTrue(ring.exists)
        if let want = env["TOWER_LIMIT"] { XCTAssertTrue(ring.label.hasSuffix(want), ring.label) }
        ring.tap()
        XCTAssertTrue(app.staticTexts["Usage"].waitForExistence(timeout: 5))
        XCTAssertTrue(app.staticTexts["Current session"].exists)
        shot("2-usage")
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.3)).tap() // above the panel
        XCTAssertTrue(app.staticTexts["Usage"].waitForNonExistence(timeout: 5))
        app.swipeUp()
        shot("3-scrolled")
    }
}
