import XCTest

/// The names of commands Claude gave no description, and thinking in its own words: a tap opens the rest.
/// TOWER_CHAT=<a chat whose last screen has a thinking row longer than three lines>, TOWER_SHOTS=<dir>. testSession
/// wants a running task in the list (docs/testing.md, RunningTask).
final class StepNames: XCTestCase {
    private let app = XCUIApplication()

    func testChat() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT") }
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let rows = app.buttons.matching(identifier: "thinking")
        XCTAssertTrue(rows.firstMatch.waitForExistence(timeout: 20), "no thinking row")
        sleep(2)
        XCTAssertFalse(app.staticTexts["Run a command"].exists, "a command without a name")
        Tasks.shot(app, "steps")
        let row = rows.element(boundBy: rows.count - 1)
        let closed = row.frame.height
        row.tap()
        sleep(1)
        XCTAssertGreaterThan(row.frame.height, closed + 10, "it didn't open")
        Tasks.shot(app, "steps-open")
        row.tap()
        sleep(1)
        XCTAssertEqual(row.frame.height, closed, accuracy: 1, "it didn't close")
    }

    func testSession() {
        app.launch()
        let line = app.buttons["row.task"].firstMatch
        XCTAssertTrue(line.waitForExistence(timeout: 20), "no running task in the list")
        sleep(1)
        line.tap()
        XCTAssertTrue(app.textFields["composer.field.session"].firstMatch.waitForExistence(timeout: 10), "no session")
        sleep(2)
        let row = app.buttons.matching(identifier: "thinking").firstMatch
        for _ in 0..<12 where !(row.exists && row.isHittable) { app.swipeDown() } // past the message that brought it here
        XCTAssertTrue(row.isHittable, "no steps in the session")
        sleep(2)
        XCTAssertFalse(app.staticTexts["Run a command"].exists, "a command without a name")
        Tasks.shot(app, "steps-session")
    }
}
