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
        XCTAssertTrue(app.textFields["composer.field"].exists, "no composer")
        if ProcessInfo.processInfo.environment["TOWER_HOLD"] != nil { sleep(20) } // for `simctl io screenshot`
        XCUIDevice.shared.orientation = .portrait
    }

    /// A chat scrolled up from its end stays over the field, in the same column, when the screen is turned and the list hidden
    /// (hgm-3wt9ga: on the Mac it went to the right by the list's width). TOWER_CHAT: a long chat; stage-questions.py's booster.
    func testTurns() throws {
        let env = ProcessInfo.processInfo.environment
        try XCTSkipIf(env["TOWER_TURNS"] == nil, "wants the stage of tools/stage-questions.py")
        XCUIDevice.shared.orientation = .landscapeLeft
        defer { XCUIDevice.shared.orientation = .portrait }
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["TOWER_CHAT"] ?? ""]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        let field = app.textFields["composer.field"].exists ? app.textFields["composer.field"] : app.descendants(matching: .any)["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 20), "no composer")
        sleep(2)
        let w = app.windows.firstMatch
        w.coordinate(withNormalizedOffset: .init(dx: 0.7, dy: 0.3)).press(forDuration: 0.05, thenDragTo: w.coordinate(withNormalizedOffset: .init(dx: 0.7, dy: 0.6)))
        sleep(1)
        func check(_ name: String) {
            sleep(2)
            shot(app, name)
            // Either of its last answers: in the narrowest window the card in the feed leaves room for the later one alone.
            let texts = app.textViews.matching(NSPredicate(format: "value CONTAINS 'замеры лежат' OR label CONTAINS 'замеры лежат' OR value CONTAINS 'проверить их на обычном' OR label CONTAINS 'проверить их на обычном'"))
            let seen = texts.allElementsBoundByIndex.map(\.frame).filter { $0.width > 0 && $0.midY > 0 && $0.midY < w.frame.height }
            print("turns: \(name) window \(w.frame) field \(field.frame) answers \(seen)")
            XCTAssertFalse(seen.isEmpty, "\(name): no answer on the screen")
            for f in seen {
                XCTAssertLessThanOrEqual(f.maxX, w.frame.maxX, "\(name): cut at the right")
                XCTAssertLessThan(abs(f.minX - field.frame.minX), 80, "\(name): not over the field")
            }
        }
        check("turns-1-landscape")
        XCUIDevice.shared.orientation = .portrait
        check("turns-2-portrait")
        XCUIDevice.shared.orientation = .landscapeLeft
        check("turns-3-landscape")
        XCUIDevice.shared.orientation = .portrait
        XCUIDevice.shared.orientation = .landscapeRight
        check("turns-4-landscape")
        // A window of its own (iPadOS 26): made narrower by its corner, and wide again.
        func corner(_ x: CGFloat) {
            let at = w.coordinate(withNormalizedOffset: .init(dx: 1, dy: 1)).withOffset(.init(dx: -6, dy: -6))
            at.press(forDuration: 0.3, thenDragTo: at.withOffset(.init(dx: x, dy: 0)), withVelocity: .slow, thenHoldForDuration: 0.3)
        }
        corner(-300)
        check("turns-5-narrower")
        corner(-300)
        check("turns-6-half")
        corner(600)
        check("turns-7-wide")
    }

    private func shot(_ app: XCUIApplication, _ name: String) {
        guard let dir = ProcessInfo.processInfo.environment["TOWER_SHOTS"] else { return }
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
    }
}
