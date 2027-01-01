import XCTest

/// The list names a chat's model where its agent isn't the one new projects start on; VoiceOver says both.
/// The scratch server staged by tools/stage-list.py; LUNOKOD_LIST=1, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1; LUNOKOD_HOLD=1 waits 20 s
/// in landscape on the iPad.
final class ListModels: XCTestCase {
    func testTags() throws {
        let env = ProcessInfo.processInfo.environment
        guard let list = env["LUNOKOD_LIST"], list != "codex" else { throw XCTSkip("LUNOKOD_LIST not set") }
        let ru = env["LUNOKOD_RU"] != nil, pad = UIDevice.current.userInterfaceIdiom == .pad
        if pad { XCUIDevice.shared.orientation = .landscapeLeft }
        let app = XCUIApplication()
        app.launchArguments = ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []
        app.launch()
        let long = "a-project-with-quite-a-long-name-for-a-row"
        XCTAssertTrue(app.buttons["row.meds"].waitForExistence(timeout: 40))
        sleep(3)
        for (row, said) in [("meds", "Antigravity, Gemini Neon"), ("hangar", "Codex, GPT-6.3 Astra"), ("garden-planner", "Antigravity, Gemini Neon"),
                            (long, "Antigravity, Gemini Neon"), (long + "-2", "Codex, GPT-6.3 Astra"), ("home-inventory-app", "Codex, GPT-6.3 Astra"),
                            ("old-router", "OpenCode, DeepSeek V4.1 Flash"), ("gone-model", "Codex"), ("on-claude", nil)] {
            let b = app.buttons["row." + row]
            for _ in 0..<4 where !b.exists { drag(app, 0.7, 0.4) }
            print("row: \(b.label)")
            if let said { XCTAssertTrue(b.label.contains(", " + said + ","), b.label) } else { XCTAssertFalse(b.label.contains("Claude"), b.label) }
            XCTAssertFalse(b.label.contains("(High)"), b.label)
        }
        for _ in 0..<3 { drag(app, 0.4, 0.9) }
        sleep(1)
        if let dir = env["LUNOKOD_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent((ru ? "ru-" : "") + (pad ? "pad" : "phone") + "-list.png"))
        }
        if env["LUNOKOD_HOLD"] != nil { sleep(20) }
        if pad { XCUIDevice.shared.orientation = .portrait }
    }

    /// Staged with new chats on Codex (`stage-list.py $S cx:gpt-6-luna`): Claude's are the ones named. LUNOKOD_LIST=codex.
    func testStartsOnCodex() throws {
        guard ProcessInfo.processInfo.environment["LUNOKOD_LIST"] == "codex" else { throw XCTSkip("LUNOKOD_LIST isn't codex") }
        let app = XCUIApplication()
        app.launch()
        XCTAssertTrue(app.buttons["row.hangar"].waitForExistence(timeout: 40))
        sleep(3)
        XCTAssertFalse(app.buttons["row.hangar"].label.contains("Codex"))
        let b = app.buttons["row.on-claude"]
        for _ in 0..<4 where !b.exists { drag(app, 0.7, 0.4) }
        XCTAssertTrue(b.label.contains(", Claude, Opus 5.6,"), b.label)
    }

    /// Over the list, which on the iPad is only the left side.
    private func drag(_ app: XCUIApplication, _ from: CGFloat, _ to: CGFloat) {
        func at(_ y: CGFloat) -> XCUICoordinate { app.coordinate(withNormalizedOffset: CGVector(dx: 0.15, dy: y)) }
        at(from).press(forDuration: 0.05, thenDragTo: at(to))
        sleep(1)
    }
}
