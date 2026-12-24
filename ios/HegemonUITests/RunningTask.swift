import XCTest

/// The task under way in its project's row: a tap on its line opens its session, the session's header the task's
/// page, and Back leads the same way; the rest of the row is the project's chat. On a server staged by
/// stage-tasks.py with hegemon's hgm-uuzmj6 running (docs/testing.md). TOWER_SHOTS=<dir>.
final class RunningTask: XCTestCase {
    private let app = XCUIApplication()
    private var line: XCUIElement { app.buttons["row.task"].firstMatch }
    private var field: XCUIElement { app.textFields["composer.field.session"].firstMatch }
    private var header: XCUIElement { app.buttons["session.title"].firstMatch }
    private var page: XCUIElement { app.buttons["task.menu"].firstMatch }

    override func setUp() {
        continueAfterFailure = false
        app.launch()
        XCTAssertTrue(line.waitForExistence(timeout: 20), "no running task in the list")
        sleep(1)
    }

    private func swipe() {
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.01, dy: 0.5))
            .press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.7, dy: 0.5)))
    }

    private func home(_ after: String) {
        XCTAssertTrue(field.waitForNonExistence(timeout: 5), "the session is still there: " + after)
        XCTAssertFalse(page.exists, "the page is still there: " + after)
        XCTAssertTrue(line.isHittable, "not on the main screen: " + after)
    }

    func testSession() {
        Tasks.shot(app, "running-list")
        line.tap()
        XCTAssertTrue(field.waitForExistence(timeout: 10), "no session")
        XCTAssertFalse(app.buttons["tasks.open"].exists, "the project's chat opened")
        sleep(1)
        Tasks.shot(app, "running-session")
        header.tap()
        XCTAssertTrue(page.waitForExistence(timeout: 5), "the header didn't open the page")
        sleep(1)
        Tasks.shot(app, "running-page")
        // The page's Session is the one below, not another.
        app.buttons["task.session"].tap()
        XCTAssertTrue(page.waitForNonExistence(timeout: 5), "still on the page")
        XCTAssertTrue(header.isHittable, "not in the session")
        sleep(1)
        Tasks.shot(app, "running-session-again")
        app.buttons["task.back"].tap()
        home("Back")
        line.tap()
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        sleep(1)
        swipe()
        home("a swipe")
    }

    /// From the task's page: its session, and the header leads back to the page.
    func testFromPage() {
        app.buttons["today.In progress"].tap()
        let card = app.buttons.matching(identifier: "all.task").matching(NSPredicate(format: "label CONTAINS 'In progress'")).firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 5))
        sleep(1)
        card.tap()
        let session = app.buttons["task.session"]
        XCTAssertTrue(session.waitForExistence(timeout: 10))
        sleep(1)
        session.tap()
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        sleep(1)
        header.tap()
        sleep(1)
        XCTAssertTrue(session.isHittable, "the header didn't lead back to the page")
        app.buttons["task.back"].tap()
        XCTAssertTrue(page.waitForNonExistence(timeout: 5))
        XCTAssertTrue(card.isHittable, "not in all the tasks")
    }

    /// Above the line, its middle too, it's the project's chat; on the line and under it, the session.
    func testRow() {
        let row = app.buttons["row.hegemon"].firstMatch
        for (y, session) in [(0.93, true), (0.7, true), (0.5, false), (0.25, false), (0.05, false)] {
            row.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: y)).tap()
            sleep(2)
            XCTAssertEqual(field.exists, session, "at \(y)")
            if session {
                app.buttons["task.back"].tap()
                home("at \(y)")
            } else {
                XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 10), "no chat at \(y)")
                if !line.isHittable { app.navigationBars.buttons.firstMatch.tap() } // the iPad has the list beside
                XCTAssertTrue(line.waitForExistence(timeout: 5))
            }
            sleep(1)
        }
    }

    /// It ends while its session is open: the header says so, and the row keeps its height without the line. The
    /// shell answers running-finish in TOWER_SHOTS: HEGEMON_CHAT=<the task's room> hegemon task done. Run it last.
    func testEnds() throws {
        guard let dir = ProcessInfo.processInfo.environment["TOWER_SHOTS"] else { throw XCTSkip("TOWER_SHOTS") }
        let row = app.buttons["row.hegemon"].firstMatch, was = row.frame.height
        line.tap()
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        FileManager.default.createFile(atPath: dir + "/running-finish", contents: nil)
        let done = app.buttons.matching(identifier: "session.title").matching(NSPredicate(format: "label CONTAINS 'Done'")).firstMatch
        XCTAssertTrue(done.waitForExistence(timeout: 45), "the header doesn't say it's done")
        Tasks.shot(app, "running-done")
        app.buttons["task.back"].tap()
        XCTAssertTrue(line.waitForNonExistence(timeout: 5), "the line is still there")
        sleep(1)
        Tasks.shot(app, "running-after")
        XCTAssertEqual(row.frame.height, was, accuracy: 0.5, "the row's height changed")
    }
}
