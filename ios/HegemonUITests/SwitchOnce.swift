import XCTest

/// A switch is explained once, before the first; money and Google are warned of once each, on a task's page or in the chat; what
/// runs in the background is asked about each time (SwitchSheet.swift). Both tests in this order on one fresh server:
/// tools/stage-doer.py with --switch (docs/testing.md). TOWER_SWITCH=1, TOWER_SHOTS=<dir>, TOWER_RU=1.
final class SwitchOnce: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var ru: Bool { env["TOWER_RU"] != nil }
    private let app = XCUIApplication()

    private func open() throws {
        guard env["TOWER_SWITCH"] != nil else { throw XCTSkip("TOWER_SWITCH not set") }
        continueAfterFailure = false
        app.launchArguments = ["-quietPush", "YES", "-openChat", "d0e00000-1111-4222-8333-444444444444"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
    }

    private func shot(_ n: String) { sleep(1); Tasks.shot(app, (ru ? "ru-" : "") + "once-" + n) }
    private func says(_ en: String, _ russian: String) -> Bool {
        app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", ru ? russian : en)).firstMatch.exists
    }
    private var go: XCUIElement { app.buttons["switch.go"] }
    private var done: XCUIElement { app.buttons["model.done"] }

    /// Picks and presses the button; whether a question came. `mark` is the picture's name.
    private func pick(_ agent: String, _ model: String, asks: Bool, _ mark: String) {
        app.buttons["composer.model"].tap()
        ModelPanel.pick(app, agent, model, close: false)
        XCTAssertEqual(done.label.hasSuffix("…"), asks, done.label)
        done.tap()
        if asks {
            XCTAssertTrue(go.waitForExistence(timeout: 5), mark)
        } else {
            XCTAssertTrue(done.waitForNonExistence(timeout: 5), mark)
            XCTAssertFalse(go.exists, mark)
            sleep(1)
            XCTAssertTrue(app.buttons["composer.model"].label.hasPrefix(model), app.buttons["composer.model"].label)
        }
        shot(mark)
    }

    func test1Task() throws {
        try open()
        let list = app.buttons["tasks.open"]
        XCTAssertTrue(list.waitForExistence(timeout: 20))
        list.tap()
        let title = app.staticTexts.matching(identifier: "task.title").matching(NSPredicate(format: "label == 'As the chat'"))
        XCTAssertTrue(title.firstMatch.waitForExistence(timeout: 5))
        Tasks.tapSeen(title)
        let who = app.buttons["task.model"]
        XCTAssertTrue(who.waitForExistence(timeout: 5))
        let was = who.value as? String
        who.tap()
        let paid = app.buttons.matching(NSPredicate(format: "identifier == 'model.row' AND label CONTAINS '$'")).firstMatch
        XCTAssertTrue(app.buttons["model.agent.OpenCode"].waitForExistence(timeout: 5))
        app.buttons["model.agent.OpenCode"].tap()
        for _ in 0..<6 where !paid.isHittable { app.buttons.matching(identifier: "model.row").element(boundBy: 2).swipeUp(velocity: .slow) }
        paid.tap()
        XCTAssertEqual(done.label, ru ? "Далее" : "Next")
        // Closed without an answer: nothing is taken.
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.2)).tap()
        XCTAssertTrue(done.waitForNonExistence(timeout: 5))
        sleep(1)
        XCTAssertEqual(who.value as? String, was)
        who.tap()
        app.buttons["model.agent.OpenCode"].tap()
        for _ in 0..<6 where !paid.isHittable { app.buttons.matching(identifier: "model.row").element(boundBy: 2).swipeUp(velocity: .slow) }
        paid.tap()
        done.tap()
        XCTAssertTrue(go.waitForExistence(timeout: 5))
        XCTAssertTrue(says("OpenRouter balance", "с баланса OpenRouter"))
        shot("1-task-paid")
        go.tap()
        XCTAssertTrue(go.waitForNonExistence(timeout: 5))
        sleep(2)
        XCTAssertNotEqual(who.value as? String, was)
        shot("1-task-after")
    }

    func test2Chat() throws {
        try open()
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        field.tap()
        XCTAssertTrue(app.buttons["composer.model"].waitForExistence(timeout: 10))
        pick("Codex", "GPT-6 Luna", asks: true, "2-first")
        XCTAssertTrue(says("gets this conversation", "получит этот разговор"))
        app.buttons["switch.cancel"].tap()
        XCTAssertTrue(done.waitForExistence(timeout: 5))
        done.tap()
        XCTAssertTrue(go.waitForExistence(timeout: 5), "cancelled: it hasn't been the first yet")
        go.tap()
        XCTAssertTrue(go.waitForNonExistence(timeout: 5))
        shot("3-switched")
        let went = ru ? "Вместе с чатом переходят" : "The project's tasks go over"
        let told = app.descendants(matching: .any).matching(NSPredicate(format: "label BEGINSWITH %@ OR value BEGINSWITH %@", went, went)).element(boundBy: 0)
        XCTAssertTrue(told.waitForExistence(timeout: 5))
        XCTAssertLessThan(told.frame.maxY, field.frame.minY, "what went over is under the field")
        pick("Claude", "Haiku", asks: false, "4-second")
        pick("Antigravity", "Gemini Helium", asks: true, "5-google")
        XCTAssertTrue(says("Google keeps", "Google хранит"))
        XCTAssertFalse(says("gets this conversation", "получит этот разговор"))
        go.tap()
        XCTAssertTrue(go.waitForNonExistence(timeout: 5))
        sleep(1)
        pick("Claude", "Haiku", asks: false, "6-back")
        pick("Antigravity", "Gemini Helium", asks: false, "7-google-again")
        pick("Claude", "Haiku", asks: false, "8-back")
        field.tap()
        field.typeText("<<<[{\"bg\":\"Dev server\"},{\"say\":\"It runs\"}]>>>")
        app.buttons["composer.send"].tap()
        XCTAssertTrue(app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS 'It runs' OR value CONTAINS 'It runs'")).element(boundBy: 0).waitForExistence(timeout: 20))
        sleep(3)
        field.tap()
        for n in 1...2 {
            pick("Codex", "GPT-6 Luna", asks: true, "9-background-\(n)")
            XCTAssertTrue(says("background is ended", "в фоне, остановится"))
            XCTAssertFalse(says("gets this conversation", "получит этот разговор"))
            if n == 1 { // away without an answer: it stays with Claude
                app.buttons["switch.cancel"].tap()
                XCTAssertTrue(done.waitForExistence(timeout: 5))
                app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.2)).tap()
                XCTAssertTrue(done.waitForNonExistence(timeout: 5))
                sleep(1)
                XCTAssertTrue(app.buttons["composer.model"].label.hasPrefix("Haiku"))
            }
        }
        go.tap()
        XCTAssertTrue(go.waitForNonExistence(timeout: 5))
        shot("10-after")
    }
}
