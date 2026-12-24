import XCTest

#if !targetEnvironment(macCatalyst) // the phone only: pushes and the home screen

/// Notifications, with pushes sent by the shell (`xcrun simctl push`) when this writes
/// push-<step> into TOWER_SHOTS: (a) the open chat's own push doesn't show, (b) another chat's
/// does, (c) from the home screen, tapping one opens its chat.
final class PushTap: XCTestCase {
    func testPush() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"], let dir = env["TOWER_SHOTS"] else { throw XCTSkip("TOWER_CHAT, TOWER_SHOTS") }
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let allow = springboard.buttons["Allow"]
        if allow.waitForExistence(timeout: 5) { allow.tap() }
        XCTAssertTrue(app.buttons["composer.plus"].waitForExistence(timeout: 15))
        func step(_ name: String) {
            FileManager.default.createFile(atPath: dir + "/push-" + name, contents: nil)
        }
        func shot(_ name: String) {
            try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/" + name + ".png"))
        }
        func banner(_ text: String) -> XCUIElement {
            springboard.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", text)).firstMatch
        }

        step("a")
        XCTAssertFalse(banner("Same chat").waitForExistence(timeout: 6), "the open chat's push showed")
        shot("push-a")

        step("b")
        XCTAssertTrue(banner("Other chat").waitForExistence(timeout: 10), "another chat's push didn't show")
        shot("push-b")
        sleep(6) // the banner goes away

        app.navigationBars.buttons.firstMatch.tap() // back to the list
        sleep(1)
        XCUIDevice.shared.press(.home)
        sleep(2)
        step("c")
        let b = banner("From home")
        XCTAssertTrue(b.waitForExistence(timeout: 10), "no banner on the home screen")
        shot("push-c")
        b.tap()
        XCTAssertTrue(app.wait(for: .runningForeground, timeout: 5))
        XCTAssertTrue(app.buttons["composer.plus"].waitForExistence(timeout: 10), "the chat didn't open")
        sleep(1)
        shot("push-c-opened")
    }

    /// A real one, through a relay with Apple's key, decrypted on the way (docs/testing.md): tools/push-check.sh sends
    /// what this waits for. The app isn't running when they come.
    func testReal() throws {
        let env = ProcessInfo.processInfo.environment
        guard let link = env["TOWER_PAIR_LINK"], let dir = env["TOWER_SHOTS"] else { throw XCTSkip("TOWER_PAIR_LINK, TOWER_SHOTS") }
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let app = XCUIApplication()
        app.launchArguments = ["-pairLink", link]
        app.launch()
        let allow = springboard.buttons["Allow"]
        if allow.waitForExistence(timeout: 20) { allow.tap() }
        sleep(12) // Apple gives the token, the computer hears of it
        app.terminate()
        for (step, text) in [("real", "Read only here"), ("sealed", "New message"), ("tap", "Tap here")] {
            FileManager.default.createFile(atPath: dir + "/push-" + step, contents: nil)
            let banner = springboard.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", text)).firstMatch
            let came = banner.waitForExistence(timeout: 40)
            sleep(1) // it slides in
            try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/" + step + ".png"))
            XCTAssertTrue(came, "\(step): no banner with \(text)")
            XCTAssertEqual(app.state, .notRunning)
            if step == "tap" { banner.tap(); break }
            sleep(7) // the banner goes away
        }
        XCTAssertTrue(app.staticTexts["The chat of the push"].waitForExistence(timeout: 20) || app.textViews["The chat of the push"].exists, "the chat didn't open")
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/tapped.png"))
    }
}
#endif
