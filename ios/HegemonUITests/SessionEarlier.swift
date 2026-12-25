import XCTest

/// "Show earlier" in a task's own conversation leaves what's on screen in place, also when the earlier part comes from the Mac and
/// its pictures after it. Wants tools/stage-session.py; TOWER_CHAT=<the id it prints>; TOWER_SHOTS=<dir>.
final class SessionEarlier: XCTestCase {
    private func open() throws -> XCUIApplication {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        Tasks.open(app)
        let row = app.staticTexts.matching(NSPredicate(format: "label == 'A long conversation'"))
        XCTAssertTrue(row.firstMatch.waitForExistence(timeout: 10), "no task")
        sleep(1)
        Tasks.tapSeen(row)
        XCTAssertTrue(app.buttons["task.session"].firstMatch.waitForExistence(timeout: 5))
        app.buttons["task.session"].firstMatch.tap()
        XCTAssertTrue(app.textFields["composer.field.session"].waitForExistence(timeout: 10), "no session")
        sleep(3)
        return app
    }

    func testStays() throws {
        let app = try open()
        let more = app.buttons["Show earlier"]
        // What the phone has already, then from the Mac.
        for step in ["laid out", "from the Mac"] {
            for _ in 0..<30 where !more.isHittable { for _ in 0..<4 { app.swipeDown(velocity: 6000) } }
            XCTAssertTrue(more.isHittable, "no Show earlier: " + step)
            sleep(2)
            let was = try ScreenRows.of(app)
            Tasks.shot(app, "earlier-\(step)-1")
            more.tap()
            var seen: [[Double]] = [] // compared after: that takes its time
            for _ in 0..<6 {
                seen.append(try ScreenRows.of(app))
                usleep(300_000)
            }
            Tasks.shot(app, "earlier-\(step)-2")
            let by = seen.map { ScreenRows.moved(was, $0) }
            print("MOVED", step, by)
            XCTAssertLessThanOrEqual(by.map(abs).max()!, 1, "\(step): what was on screen moved, by pixels: \(by)")
        }
    }

    /// While the task goes on (stage-session.py --going), new items at the end don't move what's read above.
    func testReading() throws {
        let app = try open()
        for _ in 0..<2 { app.swipeDown(velocity: .fast) }
        sleep(2)
        let was = try ScreenRows.of(app)
        var seen: [[Double]] = []
        for _ in 0..<8 { sleep(1); seen.append(try ScreenRows.of(app)) }
        Tasks.shot(app, "reading")
        let by = seen.map { ScreenRows.moved(was, $0) }
        print("MOVED reading", by)
        XCTAssertLessThanOrEqual(by.map(abs).max()!, 1, "what's read moved, by pixels: \(by)")
    }
}
