import XCTest

/// The agents' panel over the list and the screen it opens, from the list and from the settings. TOWER_SHOTS=<dir>
/// saves screenshots there, TOWER_RU=1 in Russian. TOWER_PANEL=<what VoiceOver hears of the panel has this in it, "Claude: 14% used">.
/// TOWER_AGENTS="Claude=Connected|Codex=Not installed": the words on their cards. A scratch server with TOWER_AGENTS=staged
/// takes them from state/agents.json (docs/testing.md).
final class AgentsPanel: XCTestCase {
    func testAgents() throws {
        let env = ProcessInfo.processInfo.environment
        let ru = env["TOWER_RU"] != nil
        let app = XCUIApplication()
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        #if !targetEnvironment(macCatalyst)
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"] // a new simulator asks about notifications
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        #endif
        func shot(_ n: String) {
            sleep(1)
            if let dir = env["TOWER_SHOTS"] {
                try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("agents-" + n + ".png"))
            }
        }
        let panel = app.buttons["list.agents"].firstMatch
        XCTAssertTrue(panel.waitForExistence(timeout: 20))
        shot("1-list")
        if let want = env["TOWER_PANEL"] { XCTAssertTrue(panel.label.contains(want), panel.label) }
        panel.tap()
        let check = app.buttons["agents.check"]
        XCTAssertTrue(check.waitForExistence(timeout: 60), "it never ends asking")
        shot("2-sheet")
        for pair in (env["TOWER_AGENTS"] ?? "").split(separator: "|") {
            let p = pair.split(separator: "=").map(String.init)
            let card = app.descendants(matching: .any)["agent." + p[0]].firstMatch
            XCTAssertTrue(card.exists, p[0])
            XCTAssertTrue(card.staticTexts[p[1]].exists, "\(p[0]) isn't \(p[1])")
        }
        app.swipeUp(); shot("3-sheet-down")
        app.swipeUp(); shot("4-sheet-end")
        for _ in 0..<4 where !check.isHittable { app.swipeDown() }
        for _ in 0..<3 where check.exists { app.swipeDown(velocity: .fast); sleep(1) } // the first may only finish the scroll
        XCTAssertTrue(check.waitForNonExistence(timeout: 5), "it doesn't close")
        app.buttons["list.settings"].tap()
        let row = app.buttons["settings.agents"]
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        for _ in 0..<8 where !row.isHittable { app.swipeUp() }
        shot("5-settings")
        row.tap()
        XCTAssertTrue(check.waitForExistence(timeout: 60), "not from the settings")
    }
}
