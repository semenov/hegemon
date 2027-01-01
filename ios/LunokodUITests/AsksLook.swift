import XCTest

/// Every question before something that's hard to undo (`asks`, Views/Asks.swift): a window in the middle with Cancel, on the iPhone and the iPad; Cancel leaves all as it was,
/// and at the end three are done for real. `tools/person.sh <dir> <port> <sim> topics`, then another device tied (docs/testing.md); LUNOKOD_SHOTS, LUNOKOD_RU=1.
final class AsksLook: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()
    private var ru: Bool { env["LUNOKOD_RU"] != nil }
    private var wide: Bool { UIDevice.current.userInterfaceIdiom != .phone }
    private func say(_ en: String, _ rus: String) -> String { ru ? rus : en }
    private func row(_ n: Int) -> XCUIElement { app.buttons["topic.0\(n)bbbbbb-1111-4222-8333-444444444444"] }

    private func launch(_ more: [String] = []) {
        app.terminate()
        app.launchArguments = ["-startAtList", "YES"] + more + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        XCTAssertTrue(app.buttons["list.settings"].firstMatch.waitForExistence(timeout: 20))
        sleep(2)
    }

    private func tap(_ id: String) {
        let b = app.buttons[id].firstMatch
        XCTAssertTrue(b.waitForExistence(timeout: 10), id)
        for _ in 0..<8 where !b.isHittable { app.swipeUp() }
        b.tap()
    }

    /// The question is there, in the middle, with both answers; then the one given.
    private func asked(_ name: String, _ yes: String, _ answer: Bool = false) {
        let a = app.alerts.firstMatch
        guard a.waitForExistence(timeout: 30) else { return XCTFail("\(name): nothing asked") }
        sleep(1)
        Tasks.shot(app, "asks-" + (ru ? "ru-" : "") + (wide ? "wide-" : "") + name)
        XCTAssertEqual(a.buttons.count, 2, name)
        let screen = app.windows.firstMatch.frame
        XCTAssertEqual(a.frame.midX, screen.midX, accuracy: 2, name)
        XCTAssertEqual(a.frame.midY, screen.midY, accuracy: 60, name)
        let b = a.buttons[answer ? yes : say("Cancel", "Отмена")]
        XCTAssertTrue(a.buttons[yes].exists && b.exists, "\(name): \(a.buttons.allElementsBoundByIndex.map(\.label))")
        b.tap()
        XCTAssertTrue(a.waitForNonExistence(timeout: 5), name)
    }

    func testAll() {
        continueAfterFailure = true
        launch()
        tap("list.settings")
        tap("settings.speech"); asked("speech", say("Remove", "Удалить"))
        XCTAssertEqual(app.buttons["settings.speech"].label, say("Remove", "Удалить"))
        tap("settings.forget"); asked("forget", say("Forget", "Забыть"))
        tap("settings.devices")
        let more = app.buttons["devices.more.e2e test phone"].firstMatch
        if more.waitForExistence(timeout: 10) {
            more.tap()
            app.buttons[say("Remove", "Убрать")].firstMatch.tap()
            asked("device", say("Remove", "Убрать"))
            XCTAssertTrue(more.exists)
        } else { XCTFail("no other device") }

        // A project: from its row's menu, and from its chat's panel.
        launch()
        let shop = app.buttons["row.flower-shop"].firstMatch
        XCTAssertTrue(shop.waitForExistence(timeout: 10))
        shop.press(forDuration: 1)
        app.buttons[say("About the project", "О проекте")].firstMatch.tap()
        XCTAssertTrue(app.buttons["project.delete"].waitForExistence(timeout: 5)); sleep(2)
        tap("project.delete"); asked("project", say("Move to Trash", "В Корзину"))
        launch()
        app.buttons["row.thesis"].firstMatch.tap() // nobody at work there: else the buttons are grey
        tap("chat.title"); tap("session.reset"); asked("reset", say("Start fresh", "Начать заново"))
        tap("session.delete"); asked("chat", say("Move to Trash", "В Корзину"))
        tap("session.reset"); asked("reset-yes", say("Start fresh", "Начать заново"), true)
        XCTAssertTrue(app.buttons["session.reset"].waitForNonExistence(timeout: 5), "the panel stays")

        // Topics: a swipe on the row, and the panel; both are deleted.
        launch()
        app.buttons["home.topics"].tap()
        XCTAssertTrue(row(3).waitForExistence(timeout: 5))
        row(3).swipeLeft(); app.buttons["swipe.delete"].tap()
        asked("topic", say("Delete", "Удалить"))
        XCTAssertTrue(row(3).exists)
        if !app.buttons["swipe.delete"].isHittable { row(3).swipeLeft() }
        app.buttons["swipe.delete"].tap()
        asked("topic-yes", say("Delete", "Удалить"), true)
        XCTAssertTrue(row(3).waitForNonExistence(timeout: 8))
        row(2).tap()
        tap("chat.title"); tap("session.delete"); asked("topic-panel", say("Delete", "Удалить"), true)
        XCTAssertTrue(app.buttons["session.delete"].waitForNonExistence(timeout: 8))
        XCTAssertTrue(row(2).waitForNonExistence(timeout: 8))
        sleep(1)
        Tasks.shot(app, "asks-" + (ru ? "ru-" : "") + (wide ? "wide-" : "") + "end")
    }
}
