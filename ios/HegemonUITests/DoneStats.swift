import XCTest

/// The statistics beside the done tasks, and what's usual on a running task's card.
/// Needs a scratch server with tools/stage-stats.py after stage-tasks.py, and for testCard hgm-uuzmj6 running (the sleeping
/// `claude`, docs/testing.md). TOWER_SHOTS=<dir>; TOWER_RU=1 for Russian.
/// testFew: only a few done (stage-stats.py <dir> 1 3). testOlder: a server from before the statistics, TOWER_OLD=1.
final class DoneStats: XCTestCase {
    private let app = XCUIApplication()
    private let env = ProcessInfo.processInfo.environment
    private var ru: Bool { env["TOWER_RU"] != nil }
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
        guard let relay = env["TOWER_USAGE_RELAY"] else { throw XCTSkip("Needs usage records") }
        app.launchArguments = ["-relay", relay, "-demoScreen", "usage", "-AppleLanguages", "(ru)"]
        start()
        let codex = app.buttons["usage.row.Codex"]
        XCTAssertTrue(codex.waitForExistence(timeout: 12))
        XCTAssertTrue(app.buttons["usage.axis.project"].exists)
        shot("usage")
        codex.tap()
        XCTAssertTrue(app.buttons["usage.row.Example"].waitForExistence(timeout: 8))
        app.buttons["usage.row.Example"].tap()
        XCTAssertTrue(app.buttons["usage.row.garden"].waitForExistence(timeout: 8))
        app.buttons["usage.row.garden"].tap()
        XCTAssertTrue(app.buttons["usage.row.hgm-123456"].waitForExistence(timeout: 8))
        shot("usage-task")
        app.buttons["usage.filter.reset"].tap()
        XCTAssertTrue(codex.waitForExistence(timeout: 8))
        app.swipeUp(velocity: 700)
        shot("usage-limits")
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
        guard env["TOWER_OLD"] != nil else { throw XCTSkip("TOWER_OLD not set") }
        open()
        app.buttons["history.tab.stats"].tap()
        XCTAssertTrue(app.staticTexts["stats.empty"].waitForExistence(timeout: 10))
        shot("older")
    }
}
