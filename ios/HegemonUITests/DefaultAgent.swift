import XCTest

/// The agent and model of new chats, picked in the settings among all agents, and New on them. For a scratch server with
/// all four agents staged (docs/testing.md); puts Claude back. TOWER_SHOTS=<dir>; TOWER_RU=1 looks in Russian.
/// `testLook` only opens New and the settings, for a staged state: an agent signed out, no Claude; TOWER_NAME names its pictures.
final class DefaultAgent: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var ru: Bool { env["TOWER_RU"] != nil }

    private func start() -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []
        app.launch()
        XCTAssertTrue(app.buttons["list.settings"].waitForExistence(timeout: 20))
        sleep(3) // the list from the Mac
        return app
    }

    private func shot(_ app: XCUIApplication, _ n: String) {
        sleep(1)
        Tasks.shot(app, (ru ? "ru-" : "") + n)
    }

    /// The row, scrolled to where its menu fits.
    private func row(_ app: XCUIApplication) -> XCUIElement {
        app.buttons["list.settings"].tap()
        let row = app.buttons["settings.model"]
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        for _ in 0..<4 where !row.isHittable || row.frame.maxY > app.frame.height * 0.8 { app.swipeUp(velocity: .slow) }
        sleep(1)
        return row
    }

    private func close(_ app: XCUIApplication) {
        if app.buttons["sheet.close"].exists { app.buttons["sheet.close"].tap() } else {
            for _ in 0..<5 where app.buttons["settings.model"].exists { app.swipeDown(velocity: .fast) }
        }
        sleep(1)
    }

    func testPick() {
        let app = start(), row = row(app)
        func pick(_ agent: String, _ model: String, _ name: String) {
            row.tap()
            let a = app.buttons[agent].firstMatch
            XCTAssertTrue(a.waitForExistence(timeout: 5), agent)
            if name == "codex" { shot(app, "default-menu") }
            a.tap()
            let m = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", model)).firstMatch
            XCTAssertTrue(m.waitForExistence(timeout: 5), model)
            shot(app, "default-menu-" + name)
            m.tap()
            sleep(2)
            XCTAssertTrue((row.value as? String ?? "").hasPrefix(agent + ", " + model), "\(row.value ?? "")")
            shot(app, "default-" + name)
        }
        pick("Codex", "GPT-5.6", "codex")
        pick("OpenCode", "DeepSeek Flash", "paid")
        pick("Antigravity", "Gemini", "google")
        close(app)
        app.buttons["list.new"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["draft.google"].waitForExistence(timeout: 5), "New doesn't say what Google does")
        shot(app, "default-new")
        if !app.buttons["list.settings"].isHittable { app.navigationBars.buttons.firstMatch.tap() } // on the iPad the list stays
        sleep(1)
        _ = self.row(app)
        pick("Claude", ru ? "По умолчанию" : "Default", "claude")
    }

    func testLook() {
        let app = start(), name = env["TOWER_NAME"] ?? "look"
        _ = row(app)
        shot(app, "start-" + name)
        app.buttons["settings.model"].tap()
        shot(app, "start-" + name + "-menu")
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.02)).tap()
        sleep(1)
        close(app)
        app.buttons["list.new"].firstMatch.tap()
        sleep(1)
        shot(app, "start-" + name + "-new")
    }

    /// Tasks for money: the list and the pages of those that wait, ran out of money and are done. TOWER_CHAT=<a chat on an
    /// OpenRouter model>, TOWER_TASKS="<title>=<words on its page>|…".
    func testPaid() throws {
        guard let chat = env["TOWER_CHAT"], let tasks = env["TOWER_TASKS"] else { throw XCTSkip("TOWER_CHAT, TOWER_TASKS not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        for (i, pair) in tasks.split(separator: "|").enumerated() {
            let p = pair.split(separator: "=").map(String.init)
            let title = app.staticTexts.matching(NSPredicate(format: "identifier == 'task.title' AND label == %@", p[0]))
            XCTAssertTrue(app.staticTexts.matching(identifier: "task.title").firstMatch.waitForExistence(timeout: 5))
            for _ in 0..<4 where !title.firstMatch.exists { app.swipeUp(velocity: .slow) }
            XCTAssertTrue(title.firstMatch.exists, p[0])
            if i == 0 { shot(app, "paid-list") }
            Tasks.tapSeen(title)
            let words = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", p[1], p[1])).firstMatch
            XCTAssertTrue(words.waitForExistence(timeout: 5), p[1])
            shot(app, "paid-page\(i)")
            app.navigationBars.buttons.firstMatch.tap()
            sleep(1)
        }
    }
}
