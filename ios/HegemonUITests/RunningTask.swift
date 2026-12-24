import XCTest

/// The task under way below its project's message: a tap on it opens its session, the session's header the task's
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

    /// Both sides of the border: down to the project's last points it's its chat, from the task's first ones to
    /// its last the session. Full size to tap, and apart from the message.
    func testRow() {
        let row = app.buttons["row.hegemon"].firstMatch
        XCTAssertGreaterThanOrEqual(line.frame.height, 44)
        XCTAssertGreaterThanOrEqual(line.frame.minY, row.frame.maxY - 0.5, "the two overlap")
        for (what, el, y, session) in [("the project's bottom", row, 0.96, false), ("the task's top", line, 0.06, true),
                                       ("the task's bottom", line, 0.94, true), ("the project's top", row, 0.05, false),
                                       ("the project's middle", row, 0.5, false)] {
            el.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: y)).tap()
            sleep(2)
            XCTAssertEqual(field.exists, session, what)
            if session {
                app.buttons["task.back"].tap()
                home(what)
            } else {
                XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 10), "no chat: " + what)
                if !line.isHittable { app.navigationBars.buttons.firstMatch.tap() } // the iPad has the list beside
                XCTAssertTrue(line.waitForExistence(timeout: 5))
            }
            sleep(1)
        }
    }

    /// The row's swipes and its menu work from the task too, and are the project's.
    func testSwipes() {
        // Launched anew after each: a row left swiped aside can't be taken again.
        func again() { app.launch(); XCTAssertTrue(line.waitForExistence(timeout: 20)); sleep(1) }
        for (n, el) in [("project", app.buttons["row.hegemon"].firstMatch), ("task", line)] {
            el.swipeLeft()
            XCTAssertTrue(app.buttons["swipe.archive"].waitForExistence(timeout: 3), "no swipe to the left: " + n)
            Tasks.shot(app, "running-swipe-" + n)
            again()
            el.swipeRight()
            XCTAssertTrue(app.buttons["swipe.pin"].waitForExistence(timeout: 3), "no swipe to the right: " + n)
            XCTAssertFalse(field.exists, "a swipe opened the session")
            again()
            el.press(forDuration: 1.2)
            XCTAssertTrue(app.buttons["About the project"].waitForExistence(timeout: 3), "no menu: " + n)
            Tasks.shot(app, "running-menu-" + n)
            again()
        }
    }

    /// It ends while its session is open: the header says so, and the project's row is without it. The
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
