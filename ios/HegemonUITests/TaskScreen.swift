import XCTest

/// The tasks' screen by hand: a tap on the list puts its box's keyboard away; a task dragged in
/// "Next" (record video for its look); a new task's page box adds with a plus, not Send.
/// TOWER_CHAT=<a chat with two new tasks>; TOWER_SHOTS=<dir>.
final class TaskScreen: XCTestCase {
    /// A task's page shows its key (hgm-xxxxxx, backend/tasks.go). TOWER_CHAT=<a chat with a task>.
    func testKey() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let row = app.descendants(matching: .any).matching(identifier: "task.row").element(boundBy: 0)
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        Tasks.shot(app, "key-list")
        row.tap()
        let key = app.staticTexts["task.key"]
        XCTAssertTrue(key.waitForExistence(timeout: 5))
        XCTAssertTrue(key.label.hasPrefix("hgm-") && key.label.count == 10, key.label)
        sleep(1)
        Tasks.shot(app, "key-page")
    }

    func testByHand() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let field = app.textFields["composer.field.tasks"]
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        field.tap()
        app.typeText("Half a thought")
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 3))
        sleep(1)
        Tasks.shot(app, "typing")
        // A tap on the title, away from the rows.
        app.staticTexts["Tasks"].tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForNonExistence(timeout: 3), "the keyboard stayed")
        // Again, put away by a drag on the list.
        field.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 3))
        let title = app.staticTexts["Tasks"].coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
        title.press(forDuration: 0.05, thenDragTo: title.withOffset(CGVector(dx: 0, dy: 250)))
        XCTAssertTrue(app.keyboards.firstMatch.waitForNonExistence(timeout: 3), "a drag didn't put it away")

        let rows = app.descendants(matching: .any).matching(identifier: "task.row")
        XCTAssertGreaterThanOrEqual(rows.count, 2)
        let first = rows.element(boundBy: 0), second = rows.element(boundBy: 1)
        sleep(1)
        second.press(forDuration: 0.8, thenDragTo: first, withVelocity: .slow, thenHoldForDuration: 1.5)
        sleep(2)

        rows.element(boundBy: 0).tap()
        let more = app.textFields["composer.field.task"]
        XCTAssertTrue(more.waitForExistence(timeout: 5))
        more.tap()
        app.typeText("one more thing")
        let add = app.buttons["composer.send.task"]
        XCTAssertEqual(add.label, "Add to the task")
        sleep(1)
        Tasks.shot(app, "add")
        // A tap off the field on the page puts the keyboard away too.
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.19)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForNonExistence(timeout: 3), "the page's keyboard stayed")
        Tasks.shot(app, "page-down")
        // The task's own text still takes a tap.
        let text = app.descendants(matching: .any)["task.text"].firstMatch
        XCTAssertFalse((text.value as? String ?? "").isEmpty, "\(text.value ?? "")")
        text.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 3), "the text didn't take focus")
        sleep(1)
        XCTAssertTrue(app.keyboards.firstMatch.exists, "the keyboard went at once")
    }
}
