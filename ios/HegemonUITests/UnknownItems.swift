import XCTest

/// What the app can't show, or can't read, says so and takes nothing else with it (hgm-de9zhq). `testDemo` needs no server; `testReal`: TOWER_CHAT, a chat
/// with items of kinds there aren't (tools/stage-unknown.py), and with TOWER_LIST the list of a server that sends broken rows.
final class UnknownItems: XCTestCase {
    private func lines(_ app: XCUIApplication) -> XCUIElementQuery { app.buttons.matching(identifier: "item.unknown") }

    func testDemo() {
        let app = XCUIApplication()
        app.launchArguments = ["-demoUnknown", "YES"]
        app.launch()
        let verdict = app.staticTexts["unknown.verdict"]
        XCTAssertTrue(verdict.waitForExistence(timeout: 20))
        XCTAssertEqual(verdict.label, "unknown: all as it should be")
        XCTAssertTrue(lines(app).firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        XCTAssertEqual(lines(app).count, 4, "one line for those in a row")
        Tasks.shot(app, "unknown-1")
        lines(app).element(boundBy: 0).tap()
        sleep(1)
        XCTAssertTrue(lines(app).element(boundBy: 0).label.contains("TestFlight"), "how to update")
        Tasks.shot(app, "unknown-2-how")
    }

    func testRussian() {
        let app = XCUIApplication()
        app.launchArguments = ["-demoUnknown", "YES", "-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launch()
        XCTAssertTrue(lines(app).firstMatch.waitForExistence(timeout: 20))
        XCTAssertTrue(lines(app).element(boundBy: 0).label.contains("3 сообщения здесь не поддерживаются"))
        sleep(1)
        Tasks.shot(app, "unknown-3-ru")
    }

    /// TOWER_UNKNOWN=<how many lines there have to be>.
    func testReal() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        XCTAssertTrue(app.descendants(matching: .any)["composer.field"].firstMatch.waitForExistence(timeout: 20))
        sleep(4)
        XCTAssertEqual(lines(app).count, Int(env["TOWER_UNKNOWN"] ?? "0"))
        Tasks.shot(app, "unknown-real-" + chat.prefix(8))
    }

    func testList() throws {
        guard ProcessInfo.processInfo.environment["TOWER_LIST"] != nil else { throw XCTSkip("TOWER_LIST not set") }
        let app = XCUIApplication()
        app.launch()
        sleep(8)
        Tasks.shot(app, "unknown-list")
    }
}
