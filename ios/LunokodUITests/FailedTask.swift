import XCTest

/// A task that broke says what happened, and one tap on its page takes it up again.
/// LUNOKOD_CHAT=<a chat with a failed task in it: tools/stage-tasks.py and a task file with "failed": true and "skipped">; LUNOKOD_SHOTS=<dir>.
final class FailedTask: XCTestCase {
    func testContinue() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let card = app.staticTexts["task.skipped"].firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 10), "no failed task")
        Tasks.shot(app, "failed-list")
        card.tap()
        let go = app.buttons["task.continue"]
        XCTAssertTrue(go.waitForExistence(timeout: 10), "no Continue")
        sleep(1)
        Tasks.shot(app, "failed-page")
        go.tap()
        XCTAssertTrue(go.waitForNonExistence(timeout: 10), "still failed")
        sleep(2)
        Tasks.shot(app, "failed-going")
    }
}
