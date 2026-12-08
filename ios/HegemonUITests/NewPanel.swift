import XCTest

/// The New button grows into its panel: opens it, closes it with a tap above, opens it again
/// and picks New sketch (its draft opens). Record a video alongside to look at the motion.
/// TOWER_SHOTS=<dir> saves screenshots there.
final class NewPanel: XCTestCase {
    func testNewPanel() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("new-" + n + ".png"))
            }
        }
        let new = app.buttons["list.new"]
        XCTAssertTrue(new.waitForExistence(timeout: 15))
        sleep(2)
        new.tap()
        let sketch = app.buttons["new.sketch"]
        XCTAssertTrue(sketch.waitForExistence(timeout: 3))
        XCTAssertTrue(app.buttons["new.project"].isHittable)
        sleep(1)
        shot("1-open")
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.3)).tap() // above: closes
        sleep(1)
        XCTAssertTrue(new.isHittable)
        shot("2-closed")
        new.tap()
        sleep(1)
        sketch.tap()
        XCTAssertTrue(app.staticTexts["New sketch"].waitForExistence(timeout: 5))
        shot("3-draft")
    }
}
