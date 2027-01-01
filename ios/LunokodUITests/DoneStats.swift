import XCTest

/// The statistics beside the done tasks, and what's usual on a running task's card.
/// Needs a scratch server with tools/stage-stats.py after stage-tasks.py, and for testCard hgm-uuzmj6 running (the sleeping
/// `claude`, docs/testing.md). LUNOKOD_SHOTS=<dir>; LUNOKOD_RU=1 for Russian.
/// testFew: only a few done (stage-stats.py <dir> 1 3). testOlder: a server from before the statistics, LUNOKOD_OLD=1.
final class DoneStats: XCTestCase {
    private let app = XCUIApplication()
    private let env = ProcessInfo.processInfo.environment
    private var ru: Bool { env["LUNOKOD_RU"] != nil }
    private var share: XCUIElement { app.staticTexts["stats.share"] }

    override func setUp() { continueAfterFailure = false }

    private func shot(_ n: String) { sleep(1); Tasks.shot(app, (ru ? "ru-" : "") + "stats-" + n) }
    private func card(_ id: String) -> XCUIElement { app.staticTexts["stats.card." + id] }

    private func start() {
        app.launch()
        // A new simulator's question about notifications.
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label IN {'Allow', 'Разрешить'}")).firstMatch
        if allow.waitForExistence(timeout: 2) { allow.tap() }
    }

    private func open() {
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        start()
        let done = app.buttons["today.Done"]
        XCTAssertTrue(done.waitForExistence(timeout: 20), "no Today")
        sleep(2)
        done.tap()
        XCTAssertTrue(app.buttons["history.task"].firstMatch.waitForExistence(timeout: 10), "no tasks")
    }

    /// Paired with a scratch server containing the sample in tools/stage-usage.py.
    func testUsage() throws {
        guard let relay = env["LUNOKOD_USAGE_RELAY"] else { throw XCTSkip("Needs usage records") }
        app.launchArguments = ["-relay", relay, "-demoScreen", "usage"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        start()
        let verdict = app.staticTexts["usage.verdict"]
        XCTAssertTrue(verdict.waitForExistence(timeout: 12))
        XCTAssertTrue(verdict.label.contains("Codex"), verdict.label)
        shot("usage")
        app.buttons["agent.Claude"].tap()
        let detail = app.descendants(matching: .any)["usage.detail"]
        XCTAssertTrue(detail.waitForExistence(timeout: 8))
        shot("usage-limit")
        app.swipeUp(velocity: 700)
        shot("usage-limit-below")
        close(detail)
        // An agent with two subscriptions has a switch on its page.
        app.buttons["agent.Antigravity"].tap()
        let others = app.buttons["usage.pool.Antigravity · others"]
        XCTAssertTrue(others.waitForExistence(timeout: 8))
        others.tap()
        shot("usage-limit-two")
        close(detail)
        for _ in 0..<3 where !app.buttons["usage.row.garden"].isHittable { app.swipeUp() }
        // The projects are there at once; a task's name and what's in it.
        XCTAssertTrue(app.buttons["usage.row.garden"].exists)
        app.buttons["usage.axis.task"].tap()
        let task = app.buttons["usage.row.hgm-123456"]
        XCTAssertTrue(task.waitForExistence(timeout: 8))
        app.swipeUp(velocity: 700)
        shot("usage-tasks")
        app.buttons["usage.details"].tap()
        XCTAssertTrue(detail.waitForExistence(timeout: 8))
        shot("usage-details")
        close(detail)
        app.buttons["usage.axis.model"].tap()
        XCTAssertTrue(app.buttons["usage.row.gpt-6.2-sol"].waitForExistence(timeout: 8))
        app.buttons["usage.all.model"].tap()
        XCTAssertTrue(app.buttons["usage.row.claude-haiku-5-5"].waitForExistence(timeout: 8))
        app.buttons["usage.period"].tap()
        sleep(1)
        shot("usage-period")
    }

    /// The limits where a chat and the agents' lines show them, the same server: each agent's chat, its ring and what's behind it.
    func testLimits() throws {
        guard let relay = env["LUNOKOD_USAGE_RELAY"] else { throw XCTSkip("Needs usage records") }
        let plain = env["LUNOKOD_PLAIN"] != nil // stage-usage.py <dir> plain
        for (n, who) in ["claude", "codex", "antigravity", "go"].enumerated() {
            let id = String(repeating: "\(n + 1)", count: 8) + "-1111-4222-8333-444444444444"
            app.launchArguments = ["-relay", relay, "-openChat", id] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
            start()
            let ring = app.buttons["chat.menu"]
            XCTAssertTrue(ring.waitForExistence(timeout: 15))
            sleep(2)
            ring.tap()
            XCTAssertTrue(app.descendants(matching: .any)[who + ".limits"].waitForExistence(timeout: 5), who)
            shot("limits-" + who)
            let said = app.descendants(matching: .any).matching(identifier: "limit.bar").allElementsBoundByIndex.map(\.label).joined(separator: "\n")
            print("LIMITS \(who): \(said)")
            if n == 0 { XCTAssertEqual(said.contains(ru ? "Закончится около" : "Runs out around"), !plain, said) }
        }
        app.launchArguments = ["-relay", relay] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        start()
        XCTAssertTrue(app.buttons["list.agents"].firstMatch.waitForExistence(timeout: 15))
        shot("limits-list")
        app.buttons["list.agents"].firstMatch.tap()
        XCTAssertTrue(app.buttons["agent.Claude"].waitForExistence(timeout: 10))
        shot("limits-agents")
        app.swipeUp()
        shot("limits-agents-below")
    }

    private func close(_ detail: XCUIElement) {
        app.swipeDown(velocity: .fast)
        if !detail.waitForNonExistence(timeout: 2) { app.swipeDown(velocity: .fast) }
        XCTAssertTrue(detail.waitForNonExistence(timeout: 5))
    }

    func testAll() throws {
        open()
        shot("tasks")
        let query = app.textFields["history.query"]
        query.tap()
        query.typeText("menu")
        sleep(1)
        app.buttons["history.tab.stats"].tap()
        XCTAssertTrue(card("time").waitForExistence(timeout: 10), "no statistics")
        XCTAssertTrue(app.keyboards.firstMatch.waitForNonExistence(timeout: 5), "the keyboard stayed")
        shot("week")
        XCTAssertGreaterThan(app.descendants(matching: .any).matching(identifier: "stats.week").count, 1)
        let since = app.staticTexts["stats.since"].label
        app.buttons["stats.period.all"].tap()
        sleep(1)
        XCTAssertNotEqual(app.staticTexts["stats.since"].label, since)
        for i in 1...4 {
            app.swipeUp(velocity: 700)
            shot("all-\(i)")
        }
        let more = app.buttons["stats.all"]
        if more.exists {
            let n = app.descendants(matching: .any).matching(identifier: "stats.project").count
            more.tap()
            sleep(1)
            XCTAssertGreaterThan(app.descendants(matching: .any).matching(identifier: "stats.project").count, n)
            shot("projects")
        }
        // The search is as it was.
        app.buttons["history.tab.tasks"].tap()
        XCTAssertTrue(query.waitForExistence(timeout: 5))
        XCTAssertEqual(query.value as? String, "menu")
        shot("back")
    }

    func testFew() throws {
        open()
        app.buttons["history.tab.stats"].tap()
        XCTAssertTrue(card("time").waitForExistence(timeout: 10), "no statistics")
        XCTAssertFalse(share.exists, "a percent of a few")
        XCTAssertFalse(card("goes").exists)
        shot("few")
    }

    func testCard() throws {
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        start()
        XCTAssertTrue(app.buttons["today.all"].waitForExistence(timeout: 20))
        app.buttons["today.all"].tap()
        shot("card")
        let words = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", ru ? "обычно" : "usually")).firstMatch
        XCTAssertTrue(words.waitForExistence(timeout: 10), "no forecast")
    }

    func testOlder() throws {
        guard env["LUNOKOD_OLD"] != nil else { throw XCTSkip("LUNOKOD_OLD not set") }
        open()
        app.buttons["history.tab.stats"].tap()
        XCTAssertTrue(app.staticTexts["stats.empty"].waitForExistence(timeout: 10))
        shot("older")
    }
}
