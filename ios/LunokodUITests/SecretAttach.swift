import XCTest

/// The plus, Secret, Paste: the clipboard's token is attached, and goes with a message. LUNOKOD_CHAT,
/// LUNOKOD_SECRET=<a made-up token> (put on the clipboard here: `simctl pbcopy` left it empty),
/// LUNOKOD_TEXT=<the message>, LUNOKOD_SHOTS=<dir>.
final class SecretAttach: XCTestCase {
    func testPasteAndSend() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        UIPasteboard.general.string = env["LUNOKOD_SECRET"] ?? "made-up-token-1234"
        let app = XCUIApplication()
        func shot(_ name: String) {
            guard let dir = env["LUNOKOD_SHOTS"] else { return }
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
        }
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        if springboard.buttons["Allow"].waitForExistence(timeout: 3) { springboard.buttons["Allow"].tap() }
        let plus = app.buttons["composer.plus"]
        XCTAssertTrue(plus.waitForExistence(timeout: 15))
        plus.tap()
        let photos = springboard.buttons["Allow Full Access"].firstMatch
        if photos.waitForExistence(timeout: 2) { photos.tap() }
        XCTAssertTrue(app.buttons["attach.secret"].waitForExistence(timeout: 5))
        sleep(1)
        shot("secret-1")
        app.buttons["attach.secret"].tap()
        let field = app.secureTextFields["secret.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        sleep(1)
        shot("secret-2")
        app.buttons["Paste"].firstMatch.tap()
        guard app.descendants(matching: .any)["composer.secret"].waitForExistence(timeout: 5) else { return XCTFail("not attached") }
        sleep(1)
        shot("secret-3")
        // The field is right of the plus; the chat above has text views of its own.
        plus.coordinate(withNormalizedOffset: CGVector(dx: 2.5, dy: 0.5)).tap()
        sleep(1)
        app.typeText(env["LUNOKOD_TEXT"] ?? "The token for the test service")
        app.buttons["composer.send"].tap()
        XCTAssertTrue(app.descendants(matching: .any)["message.secret"].waitForExistence(timeout: 5))
        XCTAssertFalse(app.descendants(matching: .any)["composer.secret"].exists)
        sleep(2)
        shot("secret-4")
    }
}
