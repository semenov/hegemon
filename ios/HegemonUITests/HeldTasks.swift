import XCTest

/// The queue waits for the server's restart onto a new version (backend/update.go): the project's tasks, a task's page
/// and all the tasks say so, and Start doesn't wait. How to stage it: docs/testing.md. TOWER_SHOTS=<dir>.
final class HeldTasks: XCTestCase {
    private func shot(_ app: XCUIApplication, _ n: String) {
        usleep(900_000)
        if let dir = ProcessInfo.processInfo.environment["TOWER_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("held-" + n + ".png"))
        }
    }

    private func meds(_ args: [String] = []) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = args
        app.launch()
        let open = app.buttons.matching(NSPredicate(format: "identifier IN %@", ["today.Open", "today.Открыты"])).firstMatch
        XCTAssertTrue(open.waitForExistence(timeout: 20), "no Today")
        sleep(2)
        open.tap()
        let p = app.buttons.matching(identifier: "all.project").matching(NSPredicate(format: "label CONTAINS 'meds'")).firstMatch
        XCTAssertTrue(p.waitForExistence(timeout: 5))
        return app
    }

    private func toProject(_ app: XCUIApplication) -> XCUIElement {
        app.buttons.matching(identifier: "all.project").matching(NSPredicate(format: "label CONTAINS 'meds'")).firstMatch.tap()
        let sw = app.switches["tasks.auto"].firstMatch
        XCTAssertTrue(sw.waitForExistence(timeout: 15))
        return sw
    }

    /// The one that is held, the last card on the project's list.
    private func card(_ app: XCUIApplication) throws -> XCUIElement {
        XCTAssertTrue(app.descendants(matching: .any).matching(identifier: "task.row").firstMatch.waitForExistence(timeout: 10))
        return try XCTUnwrap(app.descendants(matching: .any).matching(identifier: "task.row").allElementsBoundByIndex.last)
    }

    func testHeld() throws {
        var app = meds()
        var sw = toProject(app)
        sleep(2)
        if sw.value as? String == "0" { sw.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap() }
        let said = NSPredicate(format: "label CONTAINS 'Hegemon waits for'")
        expectation(for: said, evaluatedWith: sw)
        waitForExpectations(timeout: 20)
        shot(app, "project")

        app = meds(["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"])
        XCTAssertTrue(app.staticTexts["all.held"].waitForExistence(timeout: 5))
        shot(app, "ru-all")
        sw = toProject(app)
        shot(app, "ru-project")
        try card(app).tap()
        XCTAssertTrue(app.switches["task.auto"].waitForExistence(timeout: 5))
        shot(app, "ru-page")

        app = meds()
        _ = toProject(app)
        try card(app).swipeRight()
        if app.buttons["Start"].waitForExistence(timeout: 2) { app.buttons["Start"].tap() }
        XCTAssertTrue(app.descendants(matching: .any)["tasks.section.In progress"].waitForExistence(timeout: 15), "Start waits too")
        shot(app, "started")
    }
}
