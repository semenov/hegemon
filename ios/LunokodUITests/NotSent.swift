import XCTest

/// Sent without a connection (hgm-v4d2nd): the message waits in the chat after Back and after a new start, and goes by itself, once (docs/bad-network.md); one its
/// agent never got goes by Send again; the first message of a project is in its box again. Beside tools/break-connection.sh with a chat from stage-chat.py: LUNOKOD_CHAT=<its id>, LUNOKOD_SHOTS=<dir>/shots, LUNOKOD_RU=1.
final class NotSent: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    override func setUp() { continueAfterFailure = false }

    private func ask(_ what: String) throws {
        let f = URL(fileURLWithPath: try XCTUnwrap(env["LUNOKOD_SHOTS"])).appendingPathComponent("ask-" + what)
        try Data().write(to: f)
        for _ in 0..<60 where FileManager.default.fileExists(atPath: f.path) { usleep(300_000) }
    }

    func testStays() throws {
        let ru = env["LUNOKOD_RU"] != nil
        let app = XCUIApplication()
        let base = ["-directAsked", "YES"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launchArguments = base + ["-openChat", env["LUNOKOD_CHAT"] ?? ""]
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
        XCTAssertTrue(app.buttons["list.new"].waitForExistence(timeout: 10))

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
        let waits = app.descendants(matching: .any).matching(identifier: "message.waits")
        XCTAssertTrue(waits.firstMatch.waitForExistence(timeout: 30), "gone with the app")
        sleep(1)
        Tasks.shot(app, "not-sent-chat")
        app.buttons["message.remove"].tap()
        XCTAssertTrue(app.alerts.firstMatch.waitForExistence(timeout: 5))
        Tasks.shot(app, "not-sent-remove")
        app.alerts.buttons[ru ? "Отмена" : "Cancel"].tap()

        try ask("server-on")
        let gone = NSPredicate { _, _ in waits.count == 0 }
        XCTAssertEqual(XCTWaiter().wait(for: [XCTNSPredicateExpectation(predicate: gone, object: nil)], timeout: 40), .completed, "it doesn't go by itself")
        // The one of stage-chat.py that the computer has and its agent never got: only by a tap.
        XCTAssertTrue(again.waitForExistence(timeout: 10))
        again.tap()
        let none = NSPredicate { _, _ in !again.exists }
        XCTAssertEqual(XCTWaiter().wait(for: [XCTNSPredicateExpectation(predicate: none, object: nil)], timeout: 30), .completed)
        Tasks.shot(app, "not-sent-sent")
        XCTAssertGreaterThan(mine.count, 0)
    }
}
