import XCTest

/// OpenCode Go: a new chat on one of its models (the menu, the answer, the limit's ring and what
/// it opens). LUNOKOD_PROJECT=<a project without a chat>.
/// testLimit: LUNOKOD_CHAT=<a chat whose last turn ran into the limit>. LUNOKOD_RU=1: in Russian. LUNOKOD_SHOTS=<dir>.
/// Real models: a little of the subscription's limit.
final class GoPlan: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var russian: Bool { env["LUNOKOD_RU"] != nil }

    private func launch(_ open: String) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", open]
        if russian { app.launchArguments += ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        return app
    }

    private func shot(_ app: XCUIApplication, _ name: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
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
        let app = launch("draft:" + (env["LUNOKOD_PROJECT"] ?? ""))
        let field = message(app)
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        field.tap()
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default|По умолчанию).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        sleep(1) // the keyboard comes up under it
        pill.tap()
        ModelPanel.pick(app, "OpenCode", "DeepSeek V4.1 Flash", close: false)
        shot(app, "go-menu")
        app.buttons["model.done"].tap()
        sleep(1)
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
    }

    func testLimit() throws {
        let app = launch(env["LUNOKOD_CHAT"] ?? "")
        XCTAssertTrue(app.descendants(matching: .any)["turn.error"].firstMatch.waitForExistence(timeout: 15))
        sleep(2)
        shot(app, "go-limit-hit")
    }
}
