import XCTest

/// The chat's bar says which agent and model work there; the session panel's Model row changes them, another agent's
/// after a confirmation. TEST_RUNNER_TOWER_CHAT=<a Claude chat; it ends up on OpenCode>, TEST_RUNNER_TOWER_SHOTS=<dir>.
/// Wants the real model lists in the scratch server's state and an OpenRouter key on the Mac; no model is called.
/// Not on the Mac: a test's click doesn't reach the header there.
final class ChatAgent: XCTestCase {
    func testChange() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat, "-AppleLanguages", "(en)"]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let title = app.buttons["chat.title"].firstMatch
        func says(_ words: String) {
            let e = expectation(for: NSPredicate(format: "label CONTAINS %@", words), evaluatedWith: title)
            wait(for: [e], timeout: 20)
        }
        says("Claude, Opus")
        title.tap()
        let row = app.buttons["session.model"].firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        shot("agent-panel")
        row.tap()
        shot("agent-menu")
        app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Sonnet'")).firstMatch.tap()
        says("Claude, Sonnet") // the panel stays, the bar behind it changes
        row.tap()
        app.buttons["OpenCode"].firstMatch.tap()
        app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'DeepSeek Flash'")).firstMatch.tap()
        XCTAssertTrue(app.buttons["Switch"].waitForExistence(timeout: 5))
        shot("agent-ask")
        app.buttons["Switch"].tap()
        says("OpenCode, DeepSeek Flash")
        shot("agent-after")
    }
}
