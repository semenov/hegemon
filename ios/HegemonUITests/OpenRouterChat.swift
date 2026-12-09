import XCTest

/// A new chat on an OpenRouter model: opens a project's draft, picks DeepSeek Flash in the
/// composer's menu (the OpenRouter section), sends a message and waits for the answer. Needs
/// TOWER_PROJECT=<a project without a chat>; TOWER_SHOTS=<dir> saves screenshots there.
final class OpenRouterChat: XCTestCase {
    func testNewChat() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", "draft:" + (env["TOWER_PROJECT"] ?? "")]
        app.launch()
        func shot(_ name: String) {
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let field = app.textFields.firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        field.tap()
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        pill.tap()
        sleep(1)
        shot("or-menu")
        app.buttons["OpenRouter"].firstMatch.tap()
        sleep(1)
        shot("or-submenu")
        let flash = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'DeepSeek Flash'")).firstMatch
        XCTAssertTrue(flash.waitForExistence(timeout: 5), "no OpenRouter section")
        flash.tap()
        XCTAssertTrue(app.buttons["DeepSeek Flash"].waitForExistence(timeout: 5), "the pill didn't change")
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
