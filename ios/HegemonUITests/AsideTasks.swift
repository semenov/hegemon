import XCTest

/// Several tasks of a project at once: a line for each in the project's row, each to its own session, and the
/// switch on a task's page that says it changes no files. On a server staged by stage-tasks.py with hegemon's
/// hgm-uuzmj6 running and, marked `readonly`, hgm-xtz35c and hgm-aa22bb; hgm-cc33dd waits (docs/testing.md).
/// TOWER_SHOTS=<dir>.
final class AsideTasks: XCTestCase {
    private let app = XCUIApplication()
    private var lines: XCUIElementQuery { app.buttons.matching(identifier: "row.task") }
    private var field: XCUIElement { app.textFields["composer.field.session"].firstMatch }
    private var header: XCUIElement { app.buttons["session.title"].firstMatch }

    override func setUp() {
        continueAfterFailure = false
        app.launch()
        XCTAssertTrue(lines.firstMatch.waitForExistence(timeout: 20), "no running task in the list")
        sleep(1)
    }

    func testLines() {
        Tasks.shot(app, "aside-list")
        XCTAssertEqual(lines.count, 3)
        for i in 0..<3 {
            let line = lines.element(boundBy: i)
            let title = String(line.label.dropFirst("Session: ".count))
            line.tap()
            XCTAssertTrue(field.waitForExistence(timeout: 10), "no session: " + title)
            XCTAssertTrue(header.label.contains(title), "\(header.label), not \(title)")
            app.buttons["task.back"].tap()
            XCTAssertTrue(field.waitForNonExistence(timeout: 5))
            sleep(1)
        }
        // Above the lines it's the project's chat.
        app.buttons["row.hegemon"].firstMatch.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.15)).tap()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 10))
        XCTAssertFalse(field.exists)
    }

    func testMark() {
        app.buttons["today.In progress"].tap()
        sleep(2)
        Tasks.shot(app, "aside-all")
        let running = app.buttons.matching(identifier: "all.task").matching(NSPredicate(format: "label CONTAINS 'Why the list jumps'")).firstMatch
        running.tap()
        XCTAssertTrue(app.buttons["task.session"].waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "aside-page-running")
        XCTAssertFalse(app.switches["task.readonly"].exists, "it can be changed while it runs")
        app.buttons["task.back"].tap()
        let open = app.buttons.matching(identifier: "all.task").matching(NSPredicate(format: "label CONTAINS 'Compare speech'")).firstMatch
        XCTAssertTrue(open.waitForExistence(timeout: 5))
        sleep(1)
        open.tap()
        let sw = app.switches["task.readonly"].firstMatch
        XCTAssertTrue(sw.waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "aside-page")
        XCTAssertEqual(sw.value as? String, "1")
        sw.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(2)
        XCTAssertEqual(sw.value as? String, "0")
        Tasks.shot(app, "aside-page-off")
        sw.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(2)
        XCTAssertEqual(sw.value as? String, "1")
        app.buttons["task.back"].tap()
    }

    /// The project's own list.
    func testList() {
        app.buttons["today.Open"].tap()
        app.buttons.matching(identifier: "all.project").firstMatch.tap()
        XCTAssertTrue(app.switches["tasks.auto"].waitForExistence(timeout: 15))
        sleep(1)
        Tasks.shot(app, "aside-project")
    }
}
