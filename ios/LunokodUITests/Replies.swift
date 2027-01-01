import XCTest

/// Replying to a place and writing about lines of code (docs/chat-ui.md): the server of tools/stage-changes.py, claude-mock.py as `claude`.
/// LUNOKOD_CHANGES=<the chat it printed>, LUNOKOD_SHOTS=<dir>. In Russian.
final class Replies: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var app: XCUIApplication!

    private func launch(_ args: [String]) {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = args + ["-AppleLanguages", "(ru)", "-directAsked", "YES"]
        app.launch()
        let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label BEGINSWITH 'Don'")).firstMatch
        if ask.waitForExistence(timeout: 2) { ask.tap() }
    }

    private func shot(_ n: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        sleep(1)
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("reply-" + n + ".png"))
    }

    private func any(_ id: String) -> XCUIElement { app.descendants(matching: .any)[id].firstMatch }

    private func pick(_ v: XCUIElement, _ at: CGVector, _ item: String, _ n: String) {
        v.coordinate(withNormalizedOffset: at).press(forDuration: 1)
        let i = app.menuItems[item]
        XCTAssertTrue(i.waitForExistence(timeout: 5), item)
        shot(n)
        i.tap()
    }

    func testChat() throws {
        guard let chat = env["LUNOKOD_CHANGES"] else { throw XCTSkip("LUNOKOD_CHANGES") }
        launch(["-openChat", chat])
        let text = app.textViews.matching(NSPredicate(format: "value BEGINSWITH 'Полив'")).firstMatch
        XCTAssertTrue(text.waitForExistence(timeout: 25))
        pick(text, CGVector(dx: 0.3, dy: 0.25), "Ответить", "1-menu")
        XCTAssertTrue(any("composer.quote").waitForExistence(timeout: 5))
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        app.textFields["composer.field"].typeText("why so")
        shot("2-box")
        app.terminate()
        launch(["-openChat", chat])
        XCTAssertTrue(any("composer.quote").waitForExistence(timeout: 25))
        XCTAssertEqual(app.textFields["composer.field"].value as? String, "why so")
        app.buttons["composer.send"].firstMatch.tap()
        XCTAssertTrue(any("message.quote").waitForExistence(timeout: 10))
        XCTAssertFalse(any("composer.quote").exists)
        shot("3-sent")
    }

    func testChange() throws {
        guard let chat = env["LUNOKOD_CHANGES"] else { throw XCTSkip("LUNOKOD_CHANGES") }
        launch(["-demoTask", chat + "/T-hgm-chng22"])
        XCTAssertTrue(app.buttons["task.changes"].waitForExistence(timeout: 25))
        app.buttons["task.changes"].tap()
        app.buttons["file:Sources/Garden/Garden.swift"].tap()
        let text = app.textViews["file.text"]
        XCTAssertTrue(text.waitForExistence(timeout: 10))
        pick(text, CGVector(dx: 0.4, dy: 0.2), "Написать об этом", "4-lines")
        XCTAssertTrue(any("composer.quote").waitForExistence(timeout: 5))
        app.textFields["composer.field.change"].typeText("make it minutes")
        shot("5-lines-box")
        app.buttons["composer.send.change"].tap()
        XCTAssertTrue(any("about.sent").waitForExistence(timeout: 10))
        shot("6-lines-sent")
        XCTAssertFalse(app.textFields["composer.field.change"].exists)
        app.navigationBars.buttons.element(boundBy: 0).tap()
        app.navigationBars.buttons.element(boundBy: 0).tap()
        for _ in 0..<5 where !any("message.quote").exists { app.swipeUp() }
        XCTAssertTrue(any("message.quote").exists)
        shot("7-task")
    }

    func testFile() throws {
        guard let chat = env["LUNOKOD_CHANGES"] else { throw XCTSkip("LUNOKOD_CHANGES") }
        launch(["-demoFiles", "garden", "-demoOpenFile", "Sources/Garden/Water.swift"])
        let text = app.textViews["file.text"]
        XCTAssertTrue(text.waitForExistence(timeout: 25))
        sleep(1)
        pick(text, CGVector(dx: 0.35, dy: 0.12), "Написать об этом", "8-file")
        XCTAssertTrue(any("composer.quote").waitForExistence(timeout: 5))
        any("composer.unquote").tap()
        XCTAssertTrue(app.textFields["composer.field.files"].waitForNonExistence(timeout: 5)) // nothing left to write about
        pick(text, CGVector(dx: 0.35, dy: 0.12), "Написать об этом", "8-file")
        app.textFields["composer.field.files"].typeText("rename this")
        shot("9-file-box")
        app.buttons["composer.send.files"].tap() // the word about it is gone before the test can look
        XCTAssertTrue(app.textFields["composer.field.files"].waitForNonExistence(timeout: 5))
        app.terminate()
        launch(["-openChat", chat])
        XCTAssertTrue(app.staticTexts["Sources/Garden/Water.swift:4"].firstMatch.waitForExistence(timeout: 25) || any("message.quote").exists)
        shot("b-in-chat")
    }

    /// One with keys, shown: nothing of it goes anywhere.
    func testKeys() throws {
        guard env["LUNOKOD_CHANGES"] != nil else { throw XCTSkip("LUNOKOD_CHANGES") }
        launch(["-demoFiles", "garden", "-demoOpenFile", ".env"])
        XCTAssertTrue(app.buttons["file.unlock"].waitForExistence(timeout: 25))
        app.buttons["file.unlock"].tap()
        let text = app.textViews["file.text"]
        XCTAssertTrue(text.waitForExistence(timeout: 10))
        text.coordinate(withNormalizedOffset: CGVector(dx: 0.2, dy: 0.03)).press(forDuration: 1)
        XCTAssertTrue(app.menuItems.firstMatch.waitForExistence(timeout: 5))
        shot("a-keys")
        XCTAssertFalse(app.menuItems["Написать об этом"].exists)
    }
}
