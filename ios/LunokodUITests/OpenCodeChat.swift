import XCTest

/// A new chat on OpenCode: opens a project's draft, picks DeepSeek V4.1 Flash in the
/// composer's menu (the OpenCode section), sends a message and waits for the answer. Needs
/// LUNOKOD_PROJECT=<a project without a chat>; LUNOKOD_SHOTS=<dir> saves screenshots there.
final class OpenCodeChat: XCTestCase {
    func testNewChat() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", "draft:" + (env["LUNOKOD_PROJECT"] ?? "")]
        app.launch()
        func shot(_ name: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        field.tap()
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        pill.tap()
        sleep(1)
        shot("or-menu")
        ModelPanel.pick(app, "OpenCode", "DeepSeek V4.1 Flash", close: false)
        shot("or-submenu")
        app.buttons["model.done"].tap()
        XCTAssertTrue(app.buttons["DeepSeek V4.1 Flash"].waitForExistence(timeout: 5), "the pill didn't change")
        field.tap()
        field.typeText("Reply with one word: pong")
        app.buttons["composer.send"].firstMatch.tap()
        // The answer is a text view (prose is one UITextView), not a label.
        let answer = app.textViews.matching(NSPredicate(format: "value CONTAINS[c] 'pong'")).firstMatch
        XCTAssertTrue(answer.waitForExistence(timeout: 90), "no answer")
        sleep(2)
        shot("or-answer")
    }
}
