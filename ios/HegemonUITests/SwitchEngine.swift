import XCTest

/// Switches a Claude chat to an OpenRouter model from the composer's menu: the OpenRouter
/// submenu, the confirmation, then the notice in the chat (backend/handoff.go).
/// TEST_RUNNER_TOWER_CHAT=<a Claude chat>, TEST_RUNNER_TOWER_SHOTS=<dir>.
final class SwitchEngine: XCTestCase {
    func testSwitch() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["TOWER_CHAT"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        sleep(4)
        app.textFields.firstMatch.tap()
        sleep(1)
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        pill.tap()
        shot("switch1")
        app.buttons["OpenRouter"].firstMatch.tap()
        shot("switch2")
        app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'DeepSeek Flash'")).firstMatch.tap()
        XCTAssertTrue(app.buttons["Switch"].waitForExistence(timeout: 5))
        shot("switch3")
        app.buttons["Switch"].tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'Switched to DeepSeek Flash'")).firstMatch.waitForExistence(timeout: 10))
        app.textFields.firstMatch.tap()
        sleep(1)
        shot("switch4")
    }
}
