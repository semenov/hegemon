import XCTest

/// Switches a Claude chat to OpenCode from the composer's menu: the OpenCode
/// submenu, the confirmation, then the notice in the chat (backend/handoff.go).
/// TEST_RUNNER_LUNOKOD_CHAT=<a Claude chat>, TEST_RUNNER_LUNOKOD_CHAT_RU=<another, for testRussian>, TEST_RUNNER_LUNOKOD_SHOTS=<dir>.
final class SwitchEngine: XCTestCase {
    func testSwitch() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        sleep(4)
        app.textFields["composer.field"].tap()
        sleep(1)
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        pill.tap()
        shot("switch1")
        ModelPanel.pick(app, "OpenCode", "DeepSeek V4.1 Flash", close: false)
        shot("switch2")
        app.buttons["model.done"].tap()
        XCTAssertTrue(app.buttons["Switch"].waitForExistence(timeout: 5))
        shot("switch3")
        // Cancel leaves the chat where it was.
        app.buttons["Cancel"].tap()
        XCTAssertTrue(app.buttons["Switch"].waitForNonExistence(timeout: 5))
        shot("switch3-cancelled")
        ModelPanel.pick(app, "OpenCode", "DeepSeek V4.1 Flash") // Cancel leads back to the models
        XCTAssertTrue(app.buttons["Switch"].waitForExistence(timeout: 5))
        app.buttons["Switch"].tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'Switched to DeepSeek V4.1 Flash'")).firstMatch.waitForExistence(timeout: 10))
        app.textFields["composer.field"].tap()
        sleep(1)
        shot("switch4")
    }

    /// The same in Russian: OpenCode is the agent.
    func testRussian() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", env["LUNOKOD_CHAT_RU"] ?? "", "-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        sleep(4)
        app.textFields["composer.field"].tap()
        sleep(1)
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|По умолчанию).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        pill.tap()
        shot("ru-switch1")
        ModelPanel.pick(app, "OpenCode", "DeepSeek V4.1 Flash")
        let ask = app.staticTexts.matching(NSPredicate(format: "label CONTAINS 'получит этот разговор'")).firstMatch
        XCTAssertTrue(ask.waitForExistence(timeout: 5))
        shot("ru-switch2")
        app.buttons["Переключить"].tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'Теперь DeepSeek V4.1 Flash на OpenCode'")).firstMatch.waitForExistence(timeout: 10))
        shot("ru-switch3")
    }
}
