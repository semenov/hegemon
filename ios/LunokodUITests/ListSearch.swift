import XCTest

/// The list's search button widens into the field with the keyboard up, finds, and closes back
/// into the two buttons: with its close button, and by itself when the keyboard goes away with
/// nothing typed. Needs a few chats; LUNOKOD_QUERY=<text>, LUNOKOD_ROW=<the project it finds>,
/// LUNOKOD_SHOTS=<dir>.
final class ListSearch: XCTestCase {
    func testSearch() throws {
        let env = ProcessInfo.processInfo.environment
        guard let q = env["LUNOKOD_QUERY"], let name = env["LUNOKOD_ROW"] else { throw XCTSkip("LUNOKOD_QUERY, LUNOKOD_ROW not set") }
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("bar-" + n + ".png"))
            }
        }
        let open = app.buttons["list.search"], new = app.buttons["list.new"], close = app.buttons["list.search.close"]
        let field = app.textFields["list.query"], row = app.buttons["row." + name]
        XCTAssertTrue(open.waitForExistence(timeout: 15))
        XCTAssertTrue(row.waitForExistence(timeout: 15))
        sleep(1)
        shot("1-closed")
        open.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5), "the field took no focus")
        XCTAssertFalse(new.exists && new.isHittable)
        sleep(1)
        shot("2-open")
        field.typeText(q)
        XCTAssertTrue(row.waitForExistence(timeout: 3))
        sleep(1)
        shot("3-found")
        close.tap()
        XCTAssertTrue(open.waitForExistence(timeout: 3))
        XCTAssertTrue(new.isHittable)
        sleep(1)
        shot("4-closed")
        // Scrolling puts the keyboard away; nothing was typed, so the field goes too.
        open.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.45)).press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.25)))
        XCTAssertTrue(open.waitForExistence(timeout: 3), "the empty field stayed")
        // Found and opened, then back.
        open.tap()
        field.typeText(q)
        row.tap()
        XCTAssertTrue(row.waitForNonExistence(timeout: 5))
        shot("5-chat")
        // Back leads to the list, not to what was found.
        sleep(1)
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(open.waitForExistence(timeout: 5), "the search stayed after Back")
        XCTAssertTrue(new.isHittable)
        XCTAssertFalse(app.keyboards.firstMatch.exists)
        sleep(1)
        shot("6-back")
    }
}
