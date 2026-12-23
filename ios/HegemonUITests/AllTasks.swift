import XCTest

/// The Today block at the top of the list: its counts open every project's tasks at their section, its
/// lines a task on its own chat's task screen; there a project's name opens that project's tasks.
/// Needs a scratch server with tasks in a few chats (tools/stage-tasks.py), a finished one among them. TOWER_SHOTS=<dir>.
final class AllTasks: XCTestCase {
    func testAll() throws {
        let app = XCUIApplication()
        app.launch()
        let need = app.buttons["today.Needs you"]
        XCTAssertTrue(need.waitForExistence(timeout: 20), "no Today")
        sleep(2)
        Tasks.shot(app, "today")
        let page = app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN %@", ["task.text", "task.words"])).firstMatch
        app.buttons["today.task"].firstMatch.tap()
        XCTAssertTrue(page.waitForExistence(timeout: 15), "not on the task's page")
        Tasks.back(app)
        Tasks.close(app)
        app.navigationBars.buttons.firstMatch.tap()

        XCTAssertTrue(app.buttons["today.Open"].waitForExistence(timeout: 5))
        app.buttons["today.Open"].tap()
        let next = app.descendants(matching: .any)["all.section.Open"].firstMatch
        XCTAssertTrue(next.waitForExistence(timeout: 5), app.debugDescription)
        sleep(1)
        Tasks.shot(app, "all")
        // Not the first: opened at Open, a card that needs the user is under the title bar.
        let under = app.buttons.matching(identifier: "all.task").allElementsBoundByIndex.first { $0.frame.minY > next.frame.maxY }
        try XCTUnwrap(under, "no card under Open").tap()
        XCTAssertTrue(page.waitForExistence(timeout: 15), "not on the task's page")
        Tasks.back(app)
        Tasks.close(app)
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(next.waitForExistence(timeout: 5), "not back on all the tasks")
        app.buttons["all.project"].firstMatch.tap()
        XCTAssertTrue(app.switches["tasks.auto"].waitForExistence(timeout: 15), "not the project's tasks")
        sleep(1)
        Tasks.shot(app, "project")
        // A task's own switch.
        app.descendants(matching: .any).matching(identifier: "task.row").firstMatch.tap()
        let sw = app.switches["task.auto"].firstMatch
        XCTAssertTrue(sw.waitForExistence(timeout: 5), "no switch")
        let was = sw.value as? String
        sleep(1)
        Tasks.shot(app, "page-auto")
        sw.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(2)
        XCTAssertNotEqual(sw.value as? String, was)
        Tasks.shot(app, "page-switch")
        sw.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(1)
        XCTAssertEqual(sw.value as? String, was)
    }

    /// Today's Done and the section it opens say the same number (the day starts at 5:00).
    func testDone() throws {
        let app = XCUIApplication()
        app.launch()
        let done = app.buttons["today.Done"]
        XCTAssertTrue(done.waitForExistence(timeout: 20), "no Today")
        sleep(2)
        Tasks.shot(app, "today-done")
        let n = try XCTUnwrap(done.label.split(separator: " ").last.map(String.init))
        done.tap()
        let title = app.descendants(matching: .any)["all.section.Done today"].firstMatch
        XCTAssertTrue(title.waitForExistence(timeout: 5), "no Done today")
        sleep(1)
        Tasks.shot(app, "all-done")
        XCTAssertEqual(title.label, "Done today · \(n)")
    }
}
