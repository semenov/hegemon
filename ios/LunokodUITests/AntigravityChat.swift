import XCTest

/// Chats and tasks on Antigravity (backend/antigravity.go), with the stand-in tools/agy-mock.py first in the
/// server's PATH as `agy`. testNewChat: LUNOKOD_PROJECT=<a project without a chat>: the menu with its warning, an
/// answer, a permission card, the limits. testSwitch: LUNOKOD_CHAT=<a Claude chat>, the question before the switch.
/// testTask: LUNOKOD_CHAT=<lunokod's chat of tools/stage-tasks.py>. LUNOKOD_RU=1 in Russian, LUNOKOD_SHOTS=<dir>.
final class AntigravityChat: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()
    private var ru: Bool { env["LUNOKOD_RU"] != nil }

    private func open(_ chat: String) {
        app.launchArguments = ["-openChat", chat] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
    }

    private func shot(_ name: String) {
        sleep(1)
        Tasks.shot(app, (ru ? "ru-" : "") + "ag-" + name)
    }

    private func text(_ part: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", part, part)).firstMatch
    }

    private func openMenu() {
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        field.tap()
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default|По умолчанию|Gemini).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        pill.tap()
        let ag = app.buttons["model.agent.Antigravity"]
        XCTAssertTrue(ag.waitForExistence(timeout: 5), "Antigravity isn't in the menu")
        ag.tap()
        XCTAssertTrue(text(ru ? "Google хранит разговоры" : "Google keeps the conversations").waitForExistence(timeout: 5), "no warning in the menu")
    }

    private func send(_ words: String) {
        let field = app.textFields["composer.field"]
        field.tap()
        field.typeText(words)
        app.buttons["composer.send"].firstMatch.tap()
    }

    func testNewChat() throws {
        open("draft:" + (env["LUNOKOD_PROJECT"] ?? ""))
        openMenu()
        shot("menu")
        ModelPanel.pick(app, nil, "Gemini Helium", effort: "high")
        send("Hi")
        XCTAssertTrue(text("You said: Hi").waitForExistence(timeout: 30), "no answer")
        shot("answer")
        send("Go <<<[{\"cmd\":\"echo asked\",\"ask\":1},{\"say\":\"After it\"}]>>>")
        let allow = app.buttons[ru ? "Разрешить" : "Allow"].firstMatch
        XCTAssertTrue(allow.waitForExistence(timeout: 15), "no card")
        shot("ask")
        allow.tap()
        XCTAssertTrue(text("After it").waitForExistence(timeout: 15), "the turn didn't go on")
        let ring = app.buttons["chat.menu"].firstMatch
        XCTAssertTrue(ring.label.contains("Antigravity"), "the ring isn't Antigravity's: \(ring.label)")
        ring.tap()
        XCTAssertTrue(app.descendants(matching: .any)["antigravity.limits"].waitForExistence(timeout: 5))
        shot("limits")
        app.terminate() // and the list's, where each of its groups has its own
        app.launchArguments = ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []
        app.launch()
        let all = app.buttons["list.agents"].firstMatch
        XCTAssertTrue(all.waitForExistence(timeout: 15))
        sleep(3)
        all.tap()
        let card = app.descendants(matching: .any)["agent.Antigravity"].firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 5))
        shot("list-limits")
        card.tap()
        XCTAssertTrue(app.descendants(matching: .any)["antigravity.limits"].waitForExistence(timeout: 5), "no page of its own")
        shot("list-limits-page")
    }

    func testSwitch() throws {
        open(env["LUNOKOD_CHAT"] ?? "")
        openMenu()
        ModelPanel.pick(app, nil, "Gemini Helium", effort: "high")
        XCTAssertTrue(text(ru ? "Google хранит эти разговоры" : "Google keeps these conversations").waitForExistence(timeout: 5), "no warning before the switch")
        shot("switch")
        app.buttons[ru ? "Переключить" : "Switch"].firstMatch.tap()
        XCTAssertTrue(text("Gemini Helium · High").waitForExistence(timeout: 10))
        shot("switched")
    }

    func testTask() throws {
        open(env["LUNOKOD_CHAT"] ?? "")
        let tasks = app.buttons["tasks.open"]
        XCTAssertTrue(tasks.waitForExistence(timeout: 20))
        tasks.tap()
        let title = app.staticTexts.matching(identifier: "task.title")
        XCTAssertTrue(title.firstMatch.waitForExistence(timeout: 5))
        Tasks.tapSeen(title)
        let who = app.buttons["task.model"]
        XCTAssertTrue(who.waitForExistence(timeout: 10))
        who.tap()
        ModelPanel.pick(app, "Antigravity", "Gemini Helium", effort: "high", close: false)
        XCTAssertTrue(text(ru ? "Google хранит разговоры" : "Google keeps the conversations").exists, "no warning in the menu")
        shot("task-menu")
        app.buttons["model.done"].tap()
        sleep(2)
        XCTAssertEqual(who.value as? String, "Gemini Helium · High")
        XCTAssertTrue(who.label.contains("Google"), "no warning on the page: \(who.label)")
        shot("task")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "identifier == 'task.engine' AND label == 'Antigravity'")).firstMatch.waitForExistence(timeout: 5), "the card doesn't say it")
        shot("task-list")
        Tasks.tapSeen(title) // as it was
        XCTAssertTrue(who.waitForExistence(timeout: 5))
        who.tap()
        app.buttons["model.asChat"].tap()
        app.buttons["model.done"].tap()
        sleep(2)
        XCTAssertFalse((who.value as? String ?? "").contains("Gemini"))
    }
}
