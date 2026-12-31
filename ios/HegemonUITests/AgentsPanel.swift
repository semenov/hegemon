import XCTest

/// The agents' panel over the list and the one screen of the agents and the usage, from its card over the list and from the settings. TOWER_SHOTS=<dir>
/// saves screenshots there, TOWER_RU=1 in Russian. TOWER_PANEL=<what VoiceOver hears of the panel has this in it, "Claude: 14% used"; with an only agent "5 hours: 14% used">.
/// TOWER_AGENTS="Claude=Connected|Codex=Not installed": the words on their lines (Connected, a state, a plan). TOWER_NONE=1: no agent is there. TOWER_PAGE=OpenCode: its page too. A scratch server with TOWER_AGENTS=staged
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
        let check = env["TOWER_NONE"] == nil ? app.buttons["agents.check"] : app.staticTexts["agents.none"]
        XCTAssertTrue(check.waitForExistence(timeout: 60), "it never ends asking")
        shot("2-screen")
        if let page = env["TOWER_PAGE"] { // an agent's page: TOWER_PAGE=OpenCode
            app.buttons["agent." + page].tap()
            XCTAssertTrue(app.descendants(matching: .any)["usage.detail"].waitForExistence(timeout: 8))
            sleep(2)
            shot("2-page")
            for _ in 0..<3 where !check.isHittable { app.swipeDown(velocity: .fast); sleep(1) }
        }
        for pair in (env["TOWER_AGENTS"] ?? "").split(separator: "|") {
            let p = pair.split(separator: "=").map(String.init)
            let card = app.descendants(matching: .any)["agent." + p[0]].firstMatch
            XCTAssertTrue(card.exists, p[0])
            XCTAssertTrue(card.label.contains(p[1]) || card.staticTexts[p[1]].exists, "\(p[0]) isn't \(p[1]): \(card.label)")
        }
        let add = app.buttons["agents.add"]
        if add.exists {
            add.tap()
            sleep(1)
            shot("3-add")
            for _ in 0..<3 where !check.isHittable { app.swipeDown(velocity: .fast); sleep(1) }
        }
        app.swipeUp(); shot("4-screen-end")
        let pad = UIDevice.current.userInterfaceIdiom == .pad // there it's beside the list
        func back() { if !pad { app.navigationBars.buttons.firstMatch.tap(); XCTAssertTrue(check.waitForNonExistence(timeout: 5), "it doesn't close") } }
        back()
        app.buttons["list.settings"].tap()
        let row = app.buttons["settings.agents"]
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        for _ in 0..<8 where !row.isHittable { app.swipeUp() }
        shot("5-settings")
        row.tap()
        XCTAssertTrue(check.waitForExistence(timeout: 60), "not from the settings")
        shot("6-from-settings")
    }

    /// The card with every set of agents, without a server (UsageCardDemo): what VoiceOver hears has all that's on it.
    func testCards() throws {
        let want = [1: ["Claude: limits will last", "5 hours: 62% used", "Month: 71% used", "OpenRouter: balance $12.40", "Gemini: 22% used"],
                    2: ["in 2 h", "Used up: Claude", "not being used", "Month: 35% used, Lasts until", "Limits not known yet", "Paid by use"],
                    3: ["Claude: 7% used", "Gemini 22%, Claude 58%", "Week, till", "Month 71%", "Codex: not known yet"],
                    4: ["OpenCode: 31% used, resets", "Antigravity: 58% used, resets", "OpenCode: balance $12.40", "Antigravity: 58% used. "]]
        for (page, words) in want.sorted(by: { $0.key < $1.key }) {
            let app = XCUIApplication()
            app.launchArguments = ["-demoUsageCard", "\(page)", "-AppleLanguages", "(en)", "-AppleLocale", "en_US"]
            app.launch()
            XCTAssertTrue(app.buttons["list.agents"].firstMatch.waitForExistence(timeout: 10))
            let heard = app.buttons.matching(identifier: "list.agents").allElementsBoundByIndex.map(\.label).joined(separator: "\n")
            for w in words { XCTAssertTrue(heard.contains(w), "\(page): no \"\(w)\" in\n\(heard)") }
        }
    }

    /// The other ways to the screen: a chat whose agent can't work (TOWER_CHAT, its agent signed out in state/agents.json), and the
    /// history of the tasks.
    func testOtherWays() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let ru = env["TOWER_RU"] != nil, app = XCUIApplication()
        let words = ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []
        func shot(_ n: String) { sleep(1); Tasks.shot(app, "agents-" + (ru ? "ru-" : "") + n) }
        app.launchArguments = ["-openChat", chat] + words
        app.launch()
        let all = app.buttons["noagent.all"].firstMatch
        XCTAssertTrue(all.waitForExistence(timeout: 30))
        shot("7-chat")
        all.tap()
        let screen = app.staticTexts["usage.verdict"].firstMatch
        XCTAssertTrue(screen.waitForExistence(timeout: 20), "not from the chat")
        shot("8-from-chat")
        let go = app.buttons["agent.go.Claude"].firstMatch // from another device only words come, nothing is started
        if go.exists {
            go.tap()
            XCTAssertTrue(app.staticTexts["connect.title"].firstMatch.waitForExistence(timeout: 15), "no sign-in from the screen")
            shot("8-signing-in")
        }
        app.terminate()
        app.launchArguments = words
        app.launch()
        let done = app.buttons["today.Done"].firstMatch
        XCTAssertTrue(done.waitForExistence(timeout: 20))
        done.tap()
        let tab = app.buttons["history.tab.usage"].firstMatch
        XCTAssertTrue(tab.waitForExistence(timeout: 10))
        tab.tap()
        XCTAssertTrue(screen.waitForExistence(timeout: 20), "not from the history")
        shot("9-from-history")
    }
}
