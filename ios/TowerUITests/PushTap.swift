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
}
#endif
