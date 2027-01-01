import XCTest

/// What runs in the background, at the end of the chat: a tap opens it with its output, which grows; then
/// the tasks, where the queue says what it waits for. LUNOKOD_CHAT=<a chat with a command running that
/// writes on, and a task waiting>; LUNOKOD_SHOTS=<dir>.
final class BackgroundLive: XCTestCase {
    func testChat() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let lines = app.buttons["bg.lines"]
        XCTAssertTrue(lines.waitForExistence(timeout: 20))
        Tasks.shot(app, "bg-chat")
        lines.tap()
        let output = app.descendants(matching: .any).matching(identifier: "bg.output").firstMatch
        XCTAssertTrue(output.waitForExistence(timeout: 5))
        sleep(2)
        let text = { output.staticTexts.allElementsBoundByIndex.map(\.label).joined() }
        let before = text()
        Tasks.shot(app, "bg-sheet")
        sleep(4)
        XCTAssertNotEqual(before, text(), "the output doesn't grow")
        app.swipeDown(velocity: .fast)
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 5))
        sleep(1)
        open.tap()
        sleep(2)
        Tasks.shot(app, "bg-tasks")
    }

    /// The running task's card, page and session. LUNOKOD_CHAT=<its project's chat>.
    func testTask() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let row = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, "bg-card")
        row.tap()
        let session = app.buttons["task.session"]
        XCTAssertTrue(session.waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, "bg-page")
        session.tap()
        XCTAssertTrue(app.buttons["bg.lines"].waitForExistence(timeout: 10))
        sleep(2)
        Tasks.shot(app, "bg-session")
    }
}
