import XCTest

/// The New button opens a new sketch's draft straight away (no panel).
/// TOWER_SHOTS=<dir> saves screenshots there.
final class NewSketch: XCTestCase {
    func testNew() throws {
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
        sleep(1)
        shot("1-list")
        new.tap()
        XCTAssertTrue(app.staticTexts["New sketch"].waitForExistence(timeout: 5))
        shot("2-draft")
    }
}
