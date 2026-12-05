import XCTest

/// Swipes a chat in the list whose Claude is running and presses Stop; the Stop action goes
/// away once the Mac reports Claude is down. TOWER_SHOTS=<dir> saves screenshots there;
/// TOWER_ROW=<n> picks another row (cells count the connection badge and the section headers too).
final class ListStop: XCTestCase {
    func testStop() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let row = app.cells.element(boundBy: Int(env["TOWER_ROW"] ?? "") ?? 2) // 0 the connection badge, 1 "Running · n"
        XCTAssertTrue(row.waitForExistence(timeout: 15))
        sleep(2)
        row.swipeLeft()
        let stop = app.buttons["Stop"]
        XCTAssertTrue(stop.waitForExistence(timeout: 5))
        shot("stop1")
        stop.tap()
        sleep(2)
        row.swipeLeft()
        shot("stop2")
        XCTAssertFalse(app.buttons["Stop"].exists)
    }
}
