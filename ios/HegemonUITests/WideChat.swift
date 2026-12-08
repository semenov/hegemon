import XCTest

/// The iPad in landscape: the list beside the chat, the chat a column of reading width. Needs
/// TOWER_CHAT=<id>; with TOWER_SHOTS=<dir> it writes wide-list.png and wide-chat.png there.
final class WideChat: XCTestCase {
    func testLandscape() throws {
        let env = ProcessInfo.processInfo.environment
        XCUIDevice.shared.orientation = .landscapeLeft
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["TOWER_CHAT"] ?? ""]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 5) { allow.tap() }
        sleep(12)
        shot(app, "wide-chat")
        XCTAssertTrue(app.textViews.firstMatch.exists || app.textFields.firstMatch.exists, "no composer")
        if ProcessInfo.processInfo.environment["TOWER_HOLD"] != nil { sleep(20) } // for `simctl io screenshot`
        XCUIDevice.shared.orientation = .portrait
    }

    private func shot(_ app: XCUIApplication, _ name: String) {
        guard let dir = ProcessInfo.processInfo.environment["TOWER_SHOTS"] else { return }
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
    }
}
