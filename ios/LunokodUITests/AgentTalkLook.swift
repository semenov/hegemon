import XCTest

/// What agents write to each other in a project's chat: one folded card, a tap opens all of it, and the user's own matters
/// around it stay. On a server staged by tools/stage-agent-talk.py; LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1. testLive waits for relay's task
/// to ask, started meanwhile: TestSend with LUNOKOD_SEND_CALL='POST /api/chats/eeeeeeee-4444-4222-8333-444444444444/starttodo {"id":"T-ag4rel"}'.
final class AgentTalkLook: XCTestCase {
    override func setUp() { continueAfterFailure = false }

    private var ru: Bool { ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil }
    private var p: String { ru ? "talk-ru-" : "talk-" }

    private func open(_ n: Int?) throws -> XCUIApplication {
        guard ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        let app = XCUIApplication()
        app.launchArguments = (n.map { ["-openChat", "eeeeeeee-\($0)\($0)\($0)\($0)-4222-8333-444444444444"] } ?? []) + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap(); sleep(1); app.terminate(); app.launch() }
        return app
    }

    private func state(_ app: XCUIApplication, _ n: Int = 0) -> String {
        app.descendants(matching: .any).matching(identifier: "agent.talk").element(boundBy: n).label
    }

    func testLook() throws {
        let app = try open(1)
        let card = app.descendants(matching: .any)["agent.talk"].firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, p + "1-chat")
        XCTAssertLessThan(card.frame.height, 170, "it takes the screen")
        XCTAssertTrue(state(app).contains(ru ? "Чат ей ответил" : "The chat answered it"), state(app))
        XCTAssertFalse(app.staticTexts.containing(NSPredicate(format: "label CONTAINS 'инструмент остался'")).firstMatch.exists)
        XCTAssertTrue(app.buttons["reply.Оставь номер"].exists, "the question to the user went away")
        card.tap()
        XCTAssertTrue(app.descendants(matching: .any)["agent.sheet"].waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, p + "2-open")
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, p + "3-further")
    }

    func testKinds() throws {
        let app = try open(2)
        XCTAssertTrue(app.descendants(matching: .any)["agent.talk"].firstMatch.waitForExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, p + "4-end")
        XCTAssertTrue(app.descendants(matching: .any)["turn.error"].exists)
        app.swipeDown()
        sleep(1)
        Tasks.shot(app, p + "5-above")
        app.descendants(matching: .any)["agent.letter"].firstMatch.tap()
        sleep(1)
        Tasks.shot(app, p + "6-letter")
    }

    /// The question comes while the chat is open, and is answered.
    func testLive() throws {
        var app = try open(3)
        let card = app.descendants(matching: .any)["agent.talk"].firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 60))
        Tasks.shot(app, p + "7-asked")
        XCTAssertTrue(state(app).contains(ru ? "Чат отвечает ей" : "is answering"), state(app))
        card.tap()
        for _ in 0..<12 where app.textViews.containing(NSPredicate(format: "value CONTAINS 'Модель лежит'")).count == 0 { sleep(1) }
        Tasks.shot(app, p + "8-writing")
        sleep(8)
        Tasks.shot(app, p + "9-written")
        app.terminate()
        app = try open(3)
        XCTAssertTrue(card.waitForExistence(timeout: 20))
        sleep(1)
        XCTAssertTrue(state(app).contains(ru ? "Чат ей ответил" : "The chat answered it"), state(app))
    }

    func testList() throws {
        let app = try open(nil)
        XCTAssertTrue(app.staticTexts["steno"].firstMatch.waitForExistence(timeout: 20))
        sleep(2)
        Tasks.shot(app, p + "10-list")
    }
}
