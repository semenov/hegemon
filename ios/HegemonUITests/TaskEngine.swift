import XCTest

/// Who does a task: the chat's model, or another agent's, with an effort of its own, picked on its page. TOWER_CHAT=<hegemon's
/// chat of tools/stage-tasks.py>, on a server that sees Codex and has the subscription; TOWER_SHOTS=<dir>; TOWER_RU=1 looks in Russian.
final class TaskEngine: XCTestCase {
    func testPick() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let ru = env["TOWER_RU"] != nil, pre = ru ? "ru-" : ""
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let title = app.staticTexts.matching(identifier: "task.title")
        XCTAssertTrue(title.firstMatch.waitForExistence(timeout: 5))
        Tasks.tapSeen(title)
        let who = app.buttons["task.model"]
        XCTAssertTrue(who.waitForExistence(timeout: 10), "no choice of who does it")
        let own = who.value as? String ?? ""
        XCTAssertTrue(own.hasPrefix("Opus"), own)
        sleep(1)
        Tasks.shot(app, pre + "engine-claude")
        who.tap()
        XCTAssertTrue(app.buttons["model.asChat"].waitForExistence(timeout: 5))
        XCTAssertTrue(app.buttons["model.asChat"].isSelected)
        ModelPanel.pick(app, "Codex", "GPT-6 Luna", effort: "high", close: false)
        sleep(1)
        Tasks.shot(app, pre + "engine-menu")
        app.buttons["model.done"].tap()
        sleep(2)
        XCTAssertEqual(who.value as? String, "GPT-6 Luna · High")
        Tasks.shot(app, pre + "engine-codex")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(app.staticTexts["task.engine"].firstMatch.waitForExistence(timeout: 5), "the card doesn't say it")
        sleep(1)
        Tasks.shot(app, pre + "engine-list")
        // OpenCode's: on the subscription, and for money, with OpenRouter's key; the task doesn't start, so nothing is spent.
        Tasks.tapSeen(title)
        XCTAssertTrue(who.waitForExistence(timeout: 5))
        who.tap()
        ModelPanel.pick(app, "OpenCode", "DeepSeek V4.1 Flash")
        sleep(2)
        XCTAssertEqual(who.value as? String, "DeepSeek V4.1 Flash")
        Tasks.shot(app, pre + "engine-opencode")
        who.tap()
        if ModelPanel.row(app, "Kimi Pro").exists {
            ModelPanel.pick(app, "OpenCode", "Kimi Pro")
            sleep(2)
            XCTAssertEqual(who.value as? String, "Kimi Pro")
            XCTAssertTrue(who.label.contains("OpenRouter"), "it doesn't say it takes money")
            Tasks.shot(app, pre + "engine-paid")
            who.tap()
        }
        // One of Claude's by name, whatever the chat goes on to.
        ModelPanel.pick(app, "Claude", "Haiku")
        sleep(2)
        XCTAssertTrue((who.value as? String ?? "").hasPrefix("Haiku"), "\(who.value ?? "")")
        // And back to the chat's: as it was.
        who.tap()
        XCTAssertTrue(app.buttons["model.asChat"].waitForExistence(timeout: 5))
        app.buttons["model.asChat"].tap()
        app.buttons["model.done"].tap()
        sleep(2)
        XCTAssertEqual(who.value as? String, own)
        XCTAssertFalse(app.alerts.firstMatch.exists)
    }
}
