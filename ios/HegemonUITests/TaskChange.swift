import XCTest

/// Change on a new task's page opens the project's chat with the task's number in its box (the user, Dec 24).
/// TOWER_CHAT=<a chat with a new task>; TOWER_SHOTS=<dir>.
final class TaskChange: XCTestCase {
    private var chat: String { ProcessInfo.processInfo.environment["TOWER_CHAT"] ?? "" }

    private func waitValue(_ field: XCUIElement, _ format: String, _ arg: String) {
        let e = XCTNSPredicateExpectation(predicate: NSPredicate(format: format, arg), object: field)
        XCTAssertEqual(XCTWaiter.wait(for: [e], timeout: 10), .completed, "\(field.value ?? "")")
    }

    /// The first new task's page, from the chat's list.
    private func page(_ app: XCUIApplication) -> String {
        Tasks.open(app)
        app.descendants(matching: .any).matching(identifier: "task.row").firstMatch.tap()
        XCTAssertTrue(app.buttons["task.change"].waitForExistence(timeout: 5), app.debugDescription)
        return app.buttons.matching(identifier: "task.key").firstMatch.label.replacingOccurrences(of: "\u{2011}", with: "-")
    }

    /// From the chat itself: what's typed there stays, before the number; the number comes once.
    func testDraft() throws {
        guard !chat.isEmpty else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        field.tap()
        app.typeText("half-written thought")
        let key = page(app)
        sleep(1)
        Tasks.shot(app, "change-page")
        for _ in 0..<2 {
            app.buttons["task.change"].tap()
            XCTAssertTrue(app.buttons["tasks.close"].waitForNonExistence(timeout: 5), "the page stayed")
            waitValue(field, "value == %@", "half-written thought\n\n\(key): ")
            XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5), "no keyboard")
            sleep(1)
            Tasks.shot(app, "change-draft")
            _ = page(app)
        }
    }

    /// From all projects' tasks, the chat not open yet: it opens, live, and Claude there (real, or Codex) rewrites
    /// the task. TOWER_TITLE=<the task's>.
    func testChange() throws {
        guard let title = ProcessInfo.processInfo.environment["TOWER_TITLE"] else { throw XCTSkip("TOWER_TITLE not set") }
        let app = XCUIApplication()
        app.launch()
        let today = app.buttons["today.Open"]
        XCTAssertTrue(today.waitForExistence(timeout: 20), app.debugDescription)
        today.tap()
        let card = app.staticTexts[title].firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 10))
        card.tap()
        XCTAssertTrue(app.buttons["task.change"].waitForExistence(timeout: 10))
        app.buttons["task.change"].tap()
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        waitValue(field, "value BEGINSWITH %@", "hgm-")
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5), "no keyboard")
        app.typeText("also mention the word pineapple")
        sleep(1)
        Tasks.shot(app, "change-typed")
        app.buttons["composer.send"].tap()
        let changed = app.descendants(matching: .any).matching(identifier: "chat.task")
            .containing(NSPredicate(format: "label CONTAINS %@", "pineapple")).firstMatch
        XCTAssertTrue(changed.waitForExistence(timeout: 90), "no card of the changed task")
        sleep(3)
        Tasks.shot(app, "change-card")
    }

    /// An OpenCode chat can't: it says so, and the page stays.
    func testOpenCode() throws {
        guard !chat.isEmpty else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        XCTAssertTrue(app.textFields["composer.field"].waitForExistence(timeout: 20))
        sleep(1)
        _ = page(app)
        app.buttons["task.change"].tap()
        XCTAssertTrue(app.alerts.firstMatch.waitForExistence(timeout: 5))
        Tasks.shot(app, "change-opencode")
        app.alerts.buttons["OK"].tap()
        XCTAssertTrue(app.buttons["task.change"].isHittable)
    }
}
