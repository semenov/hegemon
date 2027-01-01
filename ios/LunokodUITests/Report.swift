import XCTest

/// "Report a problem" (docs/control.md) against a scratch relay with MAIL_FILE and REPORT_MAIL: LUNOKOD_RELAY, LUNOKOD_SHOTS; LUNOKOD_LINK for the one with a computer.
final class Report: XCTestCase {
    private let env = ProcessInfo.processInfo.environment

    /// A new app: no computer yet.
    @MainActor func testFirst() throws {
        try go(["-relay", try XCTUnwrap(env["LUNOKOD_RELAY"])], "first") { app in app.buttons["pair.report"].firstMatch.tap() }
    }

    @MainActor func testSettings() throws {
        guard let link = env["LUNOKOD_LINK"] else { throw XCTSkip("LUNOKOD_LINK") }
        try go(["-relay", try XCTUnwrap(env["LUNOKOD_RELAY"]), "-pairLink", link, "-directAsked", "YES", "-demoSettings", "YES"], "settings") { app in
            let row = app.buttons["settings.report"].firstMatch
            XCTAssertTrue(row.waitForExistence(timeout: 30))
            let on = app.staticTexts[self.env["LUNOKOD_RU"] == nil ? "Connected" : "На связи"].firstMatch
            XCTAssertTrue(on.waitForExistence(timeout: 30))
            self.shot(app, "settings-row")
            row.tap()
        }
    }

    /// Nobody answers at the relay's address: it says so, the words stay, and all of it can be copied.
    @MainActor func testNotSent() throws {
        guard env["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS") }
        let app = XCUIApplication()
        app.launchArguments = ["-relay", "ws://127.0.0.1:9"] + (env["LUNOKOD_RU"] == nil ? [] : ["-AppleLanguages", "(ru)"])
        app.launch()
        app.buttons["pair.report"].firstMatch.tap()
        let words = app.descendants(matching: .any)["report.words"].firstMatch
        XCTAssertTrue(words.waitForExistence(timeout: 10))
        words.tap()
        words.typeText("It never came")
        app.buttons["report.send"].firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["report.failed"].firstMatch.waitForExistence(timeout: 40))
        XCTAssertTrue(app.buttons["report.copy"].firstMatch.exists)
        XCTAssertTrue((words.value as? String ?? "").contains("It never came"))
        shot(app, "not-sent")
    }

    @MainActor private func go(_ args: [String], _ name: String, _ open: (XCUIApplication) -> Void) throws {
        guard env["LUNOKOD_SHOTS"] != nil, env["LUNOKOD_RELAY"] != nil else { throw XCTSkip("LUNOKOD_SHOTS, LUNOKOD_RELAY") }
        let app = XCUIApplication()
        app.launchArguments = args + (env["LUNOKOD_RU"] == nil ? [] : ["-AppleLanguages", "(ru)"])
        app.launch()
        open(app)
        let words = app.descendants(matching: .any)["report.words"].firstMatch
        XCTAssertTrue(words.waitForExistence(timeout: 10))
        words.tap()
        words.typeText("The chat stops when I open it")
        shot(app, name + "-typed")
        app.buttons["report.attached"].firstMatch.tap()
        sleep(2)
        shot(app, name + "-attached")
        app.swipeUp(velocity: .slow)
        shot(app, name + "-log")
        app.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.08)).press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.95)))
        let send = app.buttons["report.send"].firstMatch
        XCTAssertTrue(send.waitForExistence(timeout: 5))
        sleep(1)
        send.tap()
        XCTAssertTrue(app.descendants(matching: .any)["report.sent"].firstMatch.waitForExistence(timeout: 15))
        shot(app, name + "-sent")
    }

    @MainActor private func shot(_ app: XCUIApplication, _ name: String) {
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: env["LUNOKOD_SHOTS"]!).appendingPathComponent(name + ".png"))
    }
}
