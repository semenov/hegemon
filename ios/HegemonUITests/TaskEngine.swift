import XCTest

/// Who does a task: the chat's model, or another agent's, with an effort of its own, picked on its page. TOWER_CHAT=<hegemon's
/// chat of tools/stage-tasks.py>, on a server that sees Codex and has the subscription; TOWER_SHOTS=<dir>; TOWER_RU=1 looks in Russian.
final class TaskEngine: XCTestCase {
    /// "Who does it" on the pages of tools/stage-doer.py: the title and the model on one line, or the model whole under it; the note
    /// takes the card's width; no card where it's asked or done. TOWER_DOER=1, TOWER_SHOTS=<dir>; TOWER_RU=1 in Russian.
    func testLooks() throws {
        let env = ProcessInfo.processInfo.environment
        guard env["TOWER_DOER"] != nil else { throw XCTSkip("TOWER_DOER not set") }
        let ru = env["TOWER_RU"] != nil, pre = ru ? "ru-" : ""
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "d0e00000-1111-4222-8333-444444444444"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        for (name, shown) in [("Asks", false), ("Running", true), ("As the chat", true), ("Codex", true), ("Go", true), ("Paid", true), ("Google", true), ("Very long", true), ("Finished", false)] {
            let titles = app.staticTexts.matching(identifier: "task.title").matching(NSPredicate(format: "label == %@", name))
            XCTAssertTrue(titles.firstMatch.waitForExistence(timeout: 5), name)
            for _ in 0..<4 where !titles.allElementsBoundByIndex.contains(where: { $0.isHittable && $0.frame.maxY < app.frame.height * 0.85 }) { app.swipeUp(velocity: .slow); sleep(1) }
            Tasks.tapSeen(titles)
            XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5))
            sleep(1)
            let who = app.buttons["task.model"]
            XCTAssertEqual(who.exists, shown, name)
            if shown { print("card: \(name): \(who.frame.height) pt, \(who.label)") }
            Tasks.shot(app, pre + "doer-" + name)
            Tasks.back(app)
        }
    }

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
