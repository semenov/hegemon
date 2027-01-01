import XCTest

/// Claude's limit ran out: the chat's last answer, its tasks and the running task's page offer the agents that can go
/// on (ContinueOn.swift), and the question before a switch says what goes over. A scratch server staged with a used-up
/// limit (docs/testing.md). LUNOKOD_CHAT, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1. `testGo` really goes on, with OpenCode Go.
final class ContinueElsewhere: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var ru: Bool { env["LUNOKOD_RU"] != nil }

    private func open() -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", env["LUNOKOD_CHAT"] ?? ""] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        // A new simulator doesn't connect until this is answered.
        let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").alerts.buttons.element(boundBy: 0)
        if ask.waitForExistence(timeout: 4) { ask.tap() }
        return app
    }

    private func shot(_ name: String) {
        sleep(1)
        if let dir = env["LUNOKOD_SHOTS"] {
            try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent((ru ? "ru-" : "") + name + ".png"))
        }
    }

    private func dismiss(_ app: XCUIApplication) {
        app.buttons["switch.cancel"].firstMatch.tap()
        XCTAssertTrue(app.buttons["switch.cancel"].waitForNonExistence(timeout: 5))
        sleep(1)
        if app.buttons["model.done"].exists { // the question came in the panel of models: nothing is changed there
            app.buttons["model.agent.Claude"].tap()
            app.buttons["model.done"].tap()
            sleep(1)
        }
    }

    func testLook() throws {
        let app = open()
        XCTAssertTrue(app.buttons["continue.Codex"].firstMatch.waitForExistence(timeout: 20))
        XCTAssertFalse(app.buttons["continue.Claude"].exists)
        shot("limit-1-chat")
        app.buttons["continue.Antigravity"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label CONTAINS 'Google'")).firstMatch.waitForExistence(timeout: 5))
        shot("limit-2-antigravity")
        dismiss(app)
        // The menu: what goes over is said before a switch.
        app.textFields["composer.field"].tap()
        sleep(1)
        app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default|По умолчанию).*'")).firstMatch.tap()
        ModelPanel.pick(app, "Codex", "GPT")
        XCTAssertTrue(app.buttons[ru ? "Переключить" : "Switch"].waitForExistence(timeout: 5))
        shot("limit-3-question")
        dismiss(app)
        shot("limit-3-after")
        // The same without the keyboard, over the session panel; Antigravity's is the longest.
        app.buttons["chat.title"].firstMatch.tap()
        let row = app.buttons["session.model"].firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        row.tap()
        ModelPanel.pick(app, "Antigravity", "Gemini")
        XCTAssertTrue(app.buttons["switch.go"].waitForExistence(timeout: 5))
        shot("limit-3-panel")
        dismiss(app)
    }

    /// The chat's list of tasks and the page of the one that waits for the limit.
    func testTasks() throws {
        let app = open()
        XCTAssertTrue(app.buttons["tasks.open"].firstMatch.waitForExistence(timeout: 20))
        sleep(2)
        app.buttons["tasks.open"].firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["tasks.limit"].firstMatch.waitForExistence(timeout: 5))
        shot("limit-4-tasks")
        app.staticTexts.matching(NSPredicate(format: "label CONTAINS 'Сообщать Claude'")).firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["task.limit"].firstMatch.waitForExistence(timeout: 5))
        shot("limit-5-task")
    }

    func testGo() throws {
        let app = open()
        let go = app.buttons["continue.OpenCode"].firstMatch
        XCTAssertTrue(go.waitForExistence(timeout: 20))
        go.tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", ru ? "работа продолжается" : "goes on from here")).firstMatch.waitForExistence(timeout: 20))
        sleep(12)
        XCTAssertFalse(go.exists)
        shot("go-1-chat")
    }
}
