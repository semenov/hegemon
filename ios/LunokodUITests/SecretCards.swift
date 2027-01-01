import XCTest

/// Cards with secrets in a chat: a secret and a file the agent gives, and two keys it asks for, one given in the feed, one on its page.
/// A scratch server with tools/claude-mock.py and the rules in docs/secrets-push.md (Cards in the chat), which answer "cards please".
/// LUNOKOD_CHAT=<its chat>, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1. The simulator has no passcode, or any is typed.
final class SecretCards: XCTestCase {
    func testAll() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let key = "made-up-key-\(Int.random(in: 1000...9999))"
        let app = XCUIApplication(), springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        func any(_ id: String) -> XCUIElement { app.descendants(matching: .any)[id].firstMatch }
        func all(_ id: String) -> XCUIElementQuery { app.descendants(matching: .any).matching(identifier: id) }
        func shot(_ name: String) {
            guard let dir = env["LUNOKOD_SHOTS"] else { return }
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
        }
        app.launchArguments = ["-openChat", chat, "-directAsked", "YES"] + (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        if springboard.buttons["Allow"].waitForExistence(timeout: 3) { springboard.buttons["Allow"].tap() }
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        field.tap()
        app.typeText("cards please")
        app.buttons["composer.send"].tap()
        XCTAssertTrue(app.buttons["key.give"].waitForExistence(timeout: 30), "no card")
        sleep(3)
        shot("cards")

        // Given in the feed: typed in the sheet.
        XCTAssertFalse(app.buttons["key.give"].firstMatch.isEnabled)
        let before = all("key.type").count
        all("key.type").element(boundBy: before - 1).tap()
        let secure = app.secureTextFields["secret.field"]
        XCTAssertTrue(secure.waitForExistence(timeout: 5))
        sleep(1)
        shot("type")
        secure.tap()
        secure.typeText(key)
        any("secret.add").tap()
        XCTAssertTrue(secure.waitForNonExistence(timeout: 5))
        sleep(1)
        shot("typed")
        let give = app.buttons.matching(identifier: "key.give")
        give.element(boundBy: give.count - 1).tap()
        XCTAssertTrue(any("key.given").waitForExistence(timeout: 10), "not given")
        XCTAssertTrue(app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS 'goes on' OR value CONTAINS 'goes on'")).firstMatch.waitForExistence(timeout: 30), "the agent didn't go on")
        sleep(1)
        shot("given")
        XCTAssertFalse(app.debugDescription.contains(key), "the value is on the screen")

        // The other, on its page.
        app.swipeDown(velocity: .slow)
        sleep(1)
        let talk = app.buttons.matching(identifier: "question.discuss")
        if talk.firstMatch.exists {
            talk.firstMatch.tap()
            XCTAssertTrue(any("entry.page").waitForExistence(timeout: 10))
            sleep(1)
            shot("page")
            UIPasteboard.general.string = key
            let page = any("entry.page")
            sleep(1)
            page.buttons["key.type"].firstMatch.tap()
            XCTAssertTrue(app.buttons["secret.paste"].firstMatch.waitForExistence(timeout: 5))
            sleep(1)
            app.buttons["secret.paste"].firstMatch.tap()
            let ready = expectation(for: NSPredicate(format: "isEnabled == true"), evaluatedWith: page.buttons["key.give"].firstMatch)
            let pasted = XCTWaiter.wait(for: [ready], timeout: 8) == .completed
            shot("pasted")
            XCTAssertTrue(pasted, "nothing pasted")
            page.buttons["key.give"].tap()
            XCTAssertTrue(any("entry.page").waitForNonExistence(timeout: 10), "the page stays")
        }

        // The agent's secret.
        let show = any("given.show")
        for _ in 0..<6 where !(show.exists && show.isHittable) { app.swipeDown(velocity: .slow); sleep(1) }
        show.tap()
        let code = springboard.secureTextFields.firstMatch
        if code.waitForExistence(timeout: 3) { code.typeText("1234\n") }
        sleep(2)
        shot("shown")
        any("given.copy").tap()
        sleep(1)
        shot("copied")
        let share = all("given.share")
        share.element(boundBy: share.count - 1).tap()
        if code.waitForExistence(timeout: 3) { code.typeText("1234\n") }
        let panel = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS 'upload-key'"))
        XCTAssertTrue(app.otherElements["ActivityListView"].firstMatch.waitForExistence(timeout: 10) || panel.count > 1, "no share panel")
        sleep(2)
        shot("share")
    }
}
