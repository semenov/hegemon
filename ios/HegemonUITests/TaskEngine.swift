import XCTest

/// Who does a task: Claude, or one of Codex's or OpenCode Go's models, picked on its page. TOWER_CHAT=<hegemon's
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
        XCTAssertEqual(who.value as? String, "Claude")
        sleep(1)
        Tasks.shot(app, pre + "engine-claude")
        who.tap()
        let luna = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Codex · ' AND label CONTAINS 'Luna'")).firstMatch
        XCTAssertTrue(luna.waitForExistence(timeout: 5), "Codex's models aren't in the menu")
        sleep(1)
        Tasks.shot(app, pre + "engine-menu")
        luna.tap()
        sleep(2)
        XCTAssertTrue((who.value as? String ?? "").contains("Luna"), "\(who.value ?? "")")
        Tasks.shot(app, pre + "engine-codex")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(app.staticTexts["task.engine"].firstMatch.waitForExistence(timeout: 5), "the card doesn't say it")
        sleep(1)
        Tasks.shot(app, pre + "engine-list")
        // OpenCode's, on the subscription: its models and not OpenRouter's.
        Tasks.tapSeen(title)
        XCTAssertTrue(who.waitForExistence(timeout: 5))
        who.tap()
        let flash = app.buttons.matching(NSPredicate(format: "label == 'OpenCode · DeepSeek V4.1 Flash'")).firstMatch
        XCTAssertTrue(flash.waitForExistence(timeout: 5), "the subscription's models aren't in the menu")
        XCTAssertFalse(app.buttons["OpenCode · Kimi Pro"].exists, "a model that takes money is offered")
        let money = app.buttons[ru ? "OpenCode, за деньги" : "OpenCode, for money"].firstMatch
        for _ in 0..<3 where !money.exists {
            app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.6)).press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.2)))
            sleep(1) // the menu is longer than the screen
        }
        if money.exists { // only with OpenRouter's key; the task doesn't start, so nothing is spent
            money.tap()
            let kimi = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Kimi Pro'")).firstMatch
            XCTAssertTrue(kimi.waitForExistence(timeout: 5), "the paid models aren't in their menu")
            Tasks.shot(app, pre + "engine-money")
            kimi.tap()
            sleep(2)
            XCTAssertEqual(who.value as? String, "Kimi Pro")
            XCTAssertTrue(who.label.contains("OpenRouter"), "it doesn't say it takes money")
            Tasks.shot(app, pre + "engine-paid")
            who.tap()
            XCTAssertTrue(flash.waitForExistence(timeout: 5))
        }
        flash.tap()
        sleep(2)
        XCTAssertEqual(who.value as? String, "DeepSeek V4.1 Flash")
        Tasks.shot(app, pre + "engine-opencode")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "identifier == 'task.engine' AND label == 'OpenCode'")).firstMatch.waitForExistence(timeout: 5), "the card doesn't say it")
        sleep(1)
        Tasks.shot(app, pre + "engine-opencode-list")
        // Claude by name, whatever the chat goes on to.
        Tasks.tapSeen(title)
        XCTAssertTrue(who.waitForExistence(timeout: 5))
        who.tap()
        app.buttons["Claude"].firstMatch.tap()
        sleep(2)
        XCTAssertEqual(who.value as? String, "Claude")
        // And back to the chat's: as it was.
        who.tap()
        app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", ru ? "Как в чате" : "As the chat")).firstMatch.tap()
        sleep(2)
        XCTAssertEqual(who.value as? String, "Claude")
        XCTAssertFalse(app.alerts.firstMatch.exists)
    }
}
