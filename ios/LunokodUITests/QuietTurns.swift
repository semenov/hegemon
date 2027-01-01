import XCTest

/// A chat is read while its agent works by itself: nothing in it moves, nor does the field change. Driven by tools/quiet-check.py, which
/// films it, gives the agent its turn when a case says it's ready, and compares the frames. LUNOKOD_SHOTS=<dir>, LUNOKOD_CASES="<name>:<chat>:<up, pt>:<s>,...".
final class QuietTurns: XCTestCase {
    func testStill() throws {
        let env = ProcessInfo.processInfo.environment
        guard let dir = env["LUNOKOD_SHOTS"], let cases = env["LUNOKOD_CASES"] else { throw XCTSkip("run tools/quiet-check.py") }
        for c in cases.split(separator: ",") {
            let p = c.split(separator: ":").map(String.init), app = XCUIApplication()
            app.launchArguments = ["-openChat", "dddddddd-\(p[1])\(p[1])\(p[1])\(p[1])-4222-8333-666666666666"]
            app.launch()
            XCTAssertTrue(app.descendants(matching: .any)["composer.field"].firstMatch.waitForExistence(timeout: 20))
            sleep(2)
            if let up = Double(p[2]), up > 0 {
                let from = app.coordinate(withNormalizedOffset: CGVector(dx: app.frame.width > 700 ? 0.7 : 0.5, dy: 0.35)) // on the iPad the list is on the left
                for _ in 0..<(up > 300 ? 4 : 1) {
                    from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: min(up, 300))), withVelocity: 300, thenHoldForDuration: 0.3)
                }
                sleep(2)
            }
            try Data().write(to: URL(fileURLWithPath: dir + "/" + p[0] + ".ready"))
            for _ in 0..<(Int(p[3])! * 5) where !FileManager.default.fileExists(atPath: dir + "/" + p[0] + ".over") { usleep(200_000) }
            if p.count > 4, p[4] == "end", app.buttons["chat.down"].exists { // what came is there, below
                app.buttons["chat.down"].firstMatch.tap()
                sleep(2)
            }
            Tasks.shot(app, p[0])
            app.terminate()
        }
    }

    private func start(_ steps: String, _ project: String = "steno") throws {
        let dir = try XCTUnwrap(ProcessInfo.processInfo.environment["LUNOKOD_PROJECTS"]) + "/" + project + "/claude-mock-now.json"
        try Data(steps.utf8).write(to: URL(fileURLWithPath: dir), options: .atomic)
    }

    private func open(_ n: Int) throws -> XCUIApplication {
        guard ProcessInfo.processInfo.environment["LUNOKOD_PROJECTS"] != nil else { throw XCTSkip("LUNOKOD_PROJECTS not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "dddddddd-\(n)\(n)\(n)\(n)-4222-8333-666666666666"]
        app.launch()
        XCTAssertTrue(app.descendants(matching: .any)["composer.field"].firstMatch.waitForExistence(timeout: 20))
        sleep(2)
        return app
    }

    private func said(_ app: XCUIApplication, _ words: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", words, words)).firstMatch
    }

    /// You write while the agent is at its own turn: from then on it's yours, with Stop, and the chat follows the answer. LUNOKOD_PROJECTS=<the scratch projects>.
    func testWrites() throws {
        let app = try open(1), stop = app.buttons["Stop"].firstMatch
        try start(#"[{"think":"Смотрю, что пришло."},{"cmd":"sleep 14"},{"say":"SILENT"}]"#, "mimic")
        sleep(3)
        XCTAssertFalse(stop.exists, "the field changed for a turn of its own")
        let field = app.descendants(matching: .any)["composer.field"].firstMatch
        field.tap(); field.typeText(#"Now? <<<[{"sleep":2},{"say":"The answer to you is here, in two lines at least."}]>>>"#)
        XCTAssertFalse(stop.exists)
        app.buttons["composer.send"].firstMatch.tap()
        XCTAssertTrue(stop.waitForExistence(timeout: 4), "no Stop in the user's turn")
        Tasks.shot(app, "own-1-sent")
        XCTAssertTrue(said(app, "The answer to you is here").waitForExistence(timeout: 25), "the message was lost")
        XCTAssertTrue(stop.waitForNonExistence(timeout: 6))
        sleep(1)
        Tasks.shot(app, "own-2-answered")
        XCTAssertTrue(said(app, "The answer to you is here").isHittable, "the chat didn't follow")
        XCTAssertFalse(app.buttons["chat.down"].exists)
    }

    /// It drags on: the panel under the chat's name says it's busy and stops it.
    func testStops() throws {
        let app = try open(3)
        try start(#"[{"think":"Смотрю, что пришло."},{"cmd":"sleep 40"},{"say":"SILENT"}]"#)
        sleep(3)
        Tasks.shot(app, "stop-1-dot")
        app.buttons["chat.title"].firstMatch.tap()
        let stop = app.buttons["session.stop"].firstMatch
        XCTAssertTrue(stop.waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, "stop-2-panel")
        stop.tap()
        XCTAssertTrue(stop.waitForNonExistence(timeout: 15), "it wasn't stopped")
        Tasks.shot(app, "stop-3-after")
    }
}
