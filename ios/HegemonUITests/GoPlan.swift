import XCTest

/// OpenCode Go: a new chat on one of its models (the menu's two parts, the answer, the limit's ring and what
/// it opens), then a paid model in the same chat, with the coin. TOWER_PROJECT=<a project without a chat>.
/// testLimit: TOWER_CHAT=<a chat whose last turn ran into the limit>. TOWER_RU=1: in Russian. TOWER_SHOTS=<dir>.
/// Real models: a little of the subscription's limit and a fraction of a cent.
final class GoPlan: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var russian: Bool { env["TOWER_RU"] != nil }

    private func launch(_ open: String) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", open]
        if russian { app.launchArguments += ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        return app
    }

    private func shot(_ app: XCUIApplication, _ name: String) {
        guard let dir = env["TOWER_SHOTS"] else { return }
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + (russian ? "-ru" : "") + ".png"))
    }

    /// The composer's field: on the iPad the list's search is a field too.
    private func message(_ app: XCUIApplication) -> XCUIElement {
        app.textFields.matching(NSPredicate(format: "placeholderValue BEGINSWITH %@", russian ? "Сообщение" : "Message")).firstMatch
    }

    /// The sheet: a tap above it.
    private func close(_ app: XCUIApplication) {
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.2)).tap()
        sleep(2)
    }

    func testNewChat() throws {
        let app = launch("draft:" + (env["TOWER_PROJECT"] ?? ""))
        let field = message(app)
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        field.tap()
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default|По умолчанию).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        sleep(1) // the keyboard comes up under it
        pill.tap()
        let engine = app.buttons["OpenCode"].firstMatch
        if !engine.waitForExistence(timeout: 3) { shot(app, "go-no-menu"); pill.tap() }
        engine.tap()
        let model = app.buttons["DeepSeek V4.1 Flash"].firstMatch
        XCTAssertTrue(model.waitForExistence(timeout: 5), "no Go models")
        sleep(1)
        shot(app, "go-menu")
        model.tap()
        field.tap()
        field.typeText("Reply with one word: pong")
        app.buttons["composer.send"].firstMatch.tap()
        let answer = app.textViews.matching(NSPredicate(format: "value CONTAINS[c] 'pong'")).firstMatch
        XCTAssertTrue(answer.waitForExistence(timeout: 60), "no answer")
        let ring = app.descendants(matching: .any).matching(NSPredicate(format: "label BEGINSWITH %@", russian ? "Лимит OpenCode Go" : "OpenCode Go limit")).firstMatch
        XCTAssertTrue(ring.waitForExistence(timeout: 5), "no ring")
        sleep(1)
        shot(app, "go-answer")
        app.buttons["chat.menu"].firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["go.limits"].waitForExistence(timeout: 5))
        sleep(1)
        shot(app, "go-limits")
        close(app)
        app.buttons["chat.title"].firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["session.cost"].waitForExistence(timeout: 5))
        sleep(1)
        shot(app, "go-session")
        close(app)
        // The same session on a paid model: the coin instead of the ring.
        message(app).tap() // the pill is there while writing
        sleep(1)
        app.buttons["DeepSeek V4.1 Flash"].firstMatch.tap()
        let paid = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'DeepSeek Flash'")).firstMatch
        XCTAssertTrue(paid.waitForExistence(timeout: 5))
        sleep(1)
        shot(app, "go-menu-chat")
        paid.tap()
        let coin = app.descendants(matching: .any).matching(NSPredicate(format: "label BEGINSWITH %@", russian ? "Баланс OpenRouter" : "OpenRouter balance")).firstMatch
        XCTAssertTrue(coin.waitForExistence(timeout: 10), "no coin")
        sleep(1)
        shot(app, "go-paid")
    }

    func testLimit() throws {
        let app = launch(env["TOWER_CHAT"] ?? "")
        XCTAssertTrue(app.descendants(matching: .any)["turn.error"].firstMatch.waitForExistence(timeout: 15))
        sleep(2)
        shot(app, "go-limit-hit")
    }
}
