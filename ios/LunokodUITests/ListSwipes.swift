import XCTest

/// Swipes on the list: right pins a chat (and unpins), left shows Archive and More (the
/// project's panel), and Archive moves it under Archived, where a swipe brings it back.
/// Needs LUNOKOD_PROJECT=<a project with a chat in Recent, not pinned>; LUNOKOD_SHOTS=<dir>.
final class ListSwipes: XCTestCase {
    func testListSwipes() throws {
        let env = ProcessInfo.processInfo.environment
        guard let name = env["LUNOKOD_PROJECT"] else { throw XCTSkip("LUNOKOD_PROJECT not set") }
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("swipe-" + n + ".png"))
            }
        }
        let row = app.buttons["row." + name]
        XCTAssertTrue(row.waitForExistence(timeout: 15))
        sleep(2)

        row.swipeRight()
        let pin = app.buttons["swipe.pin"]
        XCTAssertTrue(pin.waitForExistence(timeout: 3))
        shot("1-pin")
        pin.tap()
        sleep(2)
        XCTAssertTrue(row.label.contains("Pinned"), row.label)
        row.swipeRight()
        XCTAssertTrue(app.buttons["swipe.pin"].waitForExistence(timeout: 3))
        XCTAssertEqual(app.buttons["swipe.pin"].label, "Unpin")
        app.buttons["swipe.pin"].tap()
        sleep(2)
        XCTAssertFalse(row.label.contains("Pinned"), row.label)

        row.swipeLeft()
        let more = app.buttons["swipe.more"]
        XCTAssertTrue(more.waitForExistence(timeout: 3))
        XCTAssertTrue(app.buttons["swipe.archive"].exists)
        shot("2-left")
        more.tap()
        XCTAssertTrue(app.buttons["project.archive"].waitForExistence(timeout: 5))
        shot("3-more")
        app.swipeDown(velocity: .fast) // close the panel
        sleep(1)

        row.swipeLeft()
        app.buttons["swipe.archive"].tap()
        sleep(2)
        XCTAssertFalse(row.exists, "archived: out of Recent")
        app.buttons["list.archived"].tap()
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        row.swipeLeft()
        XCTAssertTrue(app.buttons["swipe.archive"].waitForExistence(timeout: 3))
        XCTAssertEqual(app.buttons["swipe.archive"].label, "Unarchive")
        shot("4-unarchive")
        app.buttons["swipe.archive"].tap()
        sleep(2)
        app.buttons["list.archived"].firstMatch.tap()
        sleep(1)
        XCTAssertTrue(row.exists, "back in Recent")
        shot("5-back")
    }
}
