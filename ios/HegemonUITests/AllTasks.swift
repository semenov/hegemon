import XCTest

/// The row at the top of the list opens every project's tasks; a task opens on its own chat's task screen.
/// Needs a scratch server with tasks in a few chats, a finished one among them. TOWER_SHOTS=<dir>.
final class AllTasks: XCTestCase {
    func testAll() throws {
        let app = XCUIApplication()
        app.launch()
        let row = app.buttons["row.tasks"]
        XCTAssertTrue(row.waitForExistence(timeout: 20), "no Tasks row")
        sleep(2)
        Tasks.shot(app, "all-list")
        row.tap()
        XCTAssertTrue(app.staticTexts["all.section.Next"].firstMatch.waitForExistence(timeout: 5) ||
                      app.descendants(matching: .any)["all.section.Next"].firstMatch.exists, app.debugDescription)
        XCTAssertTrue(app.descendants(matching: .any)["all.section.Done"].firstMatch.exists, "no finished ones")
        sleep(1)
        Tasks.shot(app, "all")
        let task = app.buttons["all.task"].firstMatch
        task.tap()
        let page = app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN %@", ["task.text", "task.words"])).firstMatch
        XCTAssertTrue(page.waitForExistence(timeout: 15), "not on the task's page")
        sleep(1)
        Tasks.shot(app, "all-opened")
        Tasks.back(app)
        Tasks.close(app)
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["all.section.Next"].firstMatch.waitForExistence(timeout: 5), "not back on all the tasks")
    }
}
