import XCTest

/// Sent without a connection (hgm-v4d2nd): the message stays in the chat after Back and after a new start, and Send again sends it, once; the first message of
/// a project is in its box again. Beside tools/break-connection.sh with a chat from stage-chat.py: TOWER_CHAT=<its id>, TOWER_SHOTS=<dir>/shots, TOWER_RU=1.
final class NotSent: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    override func setUp() { continueAfterFailure = false }

    private func ask(_ what: String) throws {
        let f = URL(fileURLWithPath: try XCTUnwrap(env["TOWER_SHOTS"])).appendingPathComponent("ask-" + what)
        try Data().write(to: f)
        for _ in 0..<60 where FileManager.default.fileExists(atPath: f.path) { usleep(300_000) }
    }

    func testStays() throws {
        let ru = env["TOWER_RU"] != nil
        let app = XCUIApplication()
        let base = ["-directAsked", "YES"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launchArguments = base + ["-openChat", env["TOWER_CHAT"] ?? ""]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        let field = app.descendants(matching: .any)["composer.field"].firstMatch, again = app.buttons["message.again"]
        let mine = app.descendants(matching: .any).matching(NSPredicate(format: "label == 'Paint the gate' OR value == 'Paint the gate'"))
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(4)
        try ask("server-off") // not the relay: there is a direct way past it
        sleep(1)
        field.tap()
        field.typeText("Paint the gate")
        app.buttons["composer.send"].tap()
        app.navigationBars.buttons.firstMatch.tap() // Back at once, while it's on its way
        let row = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", ru ? "сообщение не отправлено" : "message wasn't sent")).firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 60), "the list doesn't say it")
        Tasks.shot(app, "not-sent-list")

        // The first message of a project.
        app.buttons["list.new"].tap()
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        field.tap()
        field.typeText("Plant a tree")
        app.buttons["composer.send"].tap()
        let back = NSPredicate { _, _ in field.value as? String == "Plant a tree" }
        sleep(1)
        XCTAssertEqual(XCTWaiter().wait(for: [XCTNSPredicateExpectation(predicate: back, object: nil)], timeout: 60), .completed, "not in the box again")
        Tasks.shot(app, "not-sent-draft")

        app.terminate()
        app.launch()
        XCTAssertTrue(again.waitForExistence(timeout: 20), "gone with the app")
        sleep(1)
        Tasks.shot(app, "not-sent-chat")
        app.buttons["message.remove"].tap()
        XCTAssertTrue(app.alerts.firstMatch.waitForExistence(timeout: 5))
        Tasks.shot(app, "not-sent-remove")
        app.alerts.buttons[ru ? "Отмена" : "Cancel"].tap()

        try ask("server-on")
        sleep(12)
        // Beside it the one of stage-chat.py that the computer has and its agent never got.
        let all = app.buttons.matching(identifier: "message.again")
        XCTAssertEqual(all.count, 2, "gone with the connection")
        Tasks.shot(app, "not-sent-both")
        for left in [1, 0] {
            all.element(boundBy: left).tap()
            let fewer = NSPredicate { _, _ in all.count == left }
            XCTAssertEqual(XCTWaiter().wait(for: [XCTNSPredicateExpectation(predicate: fewer, object: nil)], timeout: 30), .completed)
            sleep(3)
            XCTAssertEqual(all.count, left)
        }
        Tasks.shot(app, "not-sent-sent")
        XCTAssertGreaterThan(mine.count, 0)
    }
}
