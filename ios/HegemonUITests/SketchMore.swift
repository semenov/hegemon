import XCTest

/// A sketch's row has More too: a left swipe opens its panel, with its folder, Open the chat,
/// Pin, Rename, Make it a project, Archive and Delete. Needs TOWER_SKETCH=<its name>;
/// TOWER_SHOTS=<dir>.
final class SketchMore: XCTestCase {
    func testSketchMore() throws {
        let env = ProcessInfo.processInfo.environment
        guard let name = env["TOWER_SKETCH"] else { throw XCTSkip("TOWER_SKETCH not set") }
        let app = XCUIApplication()
        app.launch()
        let row = app.buttons["row." + name]
        XCTAssertTrue(row.waitForExistence(timeout: 15))
        sleep(1)
        row.swipeLeft()
        let more = app.buttons["swipe.more"]
        XCTAssertTrue(more.waitForExistence(timeout: 3))
        more.tap()
        XCTAssertTrue(app.buttons["project.promote"].waitForExistence(timeout: 5))
        XCTAssertTrue(app.buttons["project.open"].exists)
        XCTAssertFalse(app.buttons["project.describe"].exists)
        sleep(2) // the folder from the Mac
        if let dir = env["TOWER_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("sketch-more.png"))
        }
        app.buttons["project.open"].tap()
        XCTAssertTrue(app.buttons["chat.title"].waitForExistence(timeout: 10), "the chat opens")
    }
}
