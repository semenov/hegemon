import XCTest

/// Before the first words to an agent (docs/first-launch.md, Consent): refused, they stay in the box and nothing is sent; agreed, they go; taken back in
/// the settings, it asks anew. Beside tools/break-connection.sh with a chat from stage-chat.py and claude-mock.py as `claude`: LUNOKOD_CHAT, LUNOKOD_SHOTS=<dir>/shots, LUNOKOD_RU=1.
final class ConsentAsk: XCTestCase {
    override func setUp() { continueAfterFailure = false }

    func testAsk() throws {
        let env = ProcessInfo.processInfo.environment
        let chat = try XCTUnwrap(env["LUNOKOD_CHAT"])
        let app = XCUIApplication()
        app.launchArguments = ["-directAsked", "YES", "-demoConsent", "YES", "-openChat", chat] + (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        let field = app.descendants(matching: .any)["composer.field"].firstMatch, agree = app.buttons["consent.agree"], send = app.buttons["composer.send"]
        let mine = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS 'Paint the fence' AND identifier != 'composer.field'"))
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(3)
        field.tap()
        field.typeText("Paint the fence")
        send.tap()
        XCTAssertTrue(agree.waitForExistence(timeout: 5), "it doesn't ask")
        sleep(1)
        Tasks.shot(app, "consent-card")
        app.buttons["consent.later"].tap()
        XCTAssertTrue(agree.waitForNonExistence(timeout: 5))
        sleep(1)
        XCTAssertEqual(field.value as? String, "Paint the fence", "the words are lost")
        XCTAssertEqual(mine.count, 0, "it was sent")
        send.tap()
        XCTAssertTrue(agree.waitForExistence(timeout: 5))
        app.swipeDown(velocity: .fast) // closed like any sheet: a no as well
        XCTAssertTrue(agree.waitForNonExistence(timeout: 5))
        XCTAssertEqual(field.value as? String, "Paint the fence")
        send.tap()
        XCTAssertTrue(agree.waitForExistence(timeout: 5))
        agree.tap()
        XCTAssertTrue(mine.firstMatch.waitForExistence(timeout: 10), "agreed, and not sent")
        XCTAssertNotEqual(field.value as? String, "Paint the fence")
        sleep(2)
        field.tap()
        field.typeText("And the gate")
        send.tap()
        sleep(2)
        XCTAssertFalse(agree.exists, "it asks twice")
        Tasks.shot(app, "consent-sent")
        app.navigationBars.buttons.firstMatch.tap()
        app.buttons["list.settings"].tap()
        let row = app.buttons["settings.consent"]
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        row.tap()
        let claude = app.switches["consent.claude"]
        XCTAssertTrue(claude.waitForExistence(timeout: 5))
        sleep(1)
        XCTAssertEqual(claude.value as? String, "1")
        Tasks.shot(app, "consent-settings")
        claude.switches.firstMatch.tap()
        sleep(1)
        XCTAssertEqual(claude.value as? String, "0", "not taken back")
        claude.switches.firstMatch.tap()
        XCTAssertTrue(agree.waitForExistence(timeout: 5), "turned on without the card")
    }
}
