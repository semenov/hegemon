import XCTest

/// A question the project's chat asked about a task: answered in the task, its buttons in the chat go dim; answered in the
/// chat, the task no longer asks. On a server staged by tools/stage-settled.py; LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
/// Each test changes its own chat: stage again before another run.
final class SettledLook: XCTestCase {
    override func setUp() { continueAfterFailure = false }

    private var ru: Bool { ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil }
    private var p: String { ru ? "settled-ru-" : "settled-" }

    private func open(_ chat: String) throws -> XCUIApplication {
        guard ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        // A new simulator doesn't connect until this is answered.
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap(); sleep(1); app.terminate(); app.launch() }
        return app
    }

    private func openTask(_ app: XCUIApplication) {
        app.buttons["tasks.open"].tap()
        let titles = app.staticTexts.matching(identifier: "task.title")
        XCTAssertTrue(titles.firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        Tasks.tapSeen(titles)
        sleep(1)
    }

    func testInTask() throws {
        let app = try open("dddddddd-2222-4222-8333-444444444444")
        XCTAssertTrue(app.buttons["reply.Возьми цветные"].waitForExistence(timeout: 20))
        XCTAssertFalse(app.staticTexts["reply.settled"].exists)
        sleep(1)
        Tasks.shot(app, p + "1-asks")
        openTask(app)
        let reply = app.buttons["reply.Цветные"]
        XCTAssertTrue(reply.waitForExistence(timeout: 5))
        reply.tap()
        sleep(2)
        Tasks.shot(app, p + "2-task")
        app.terminate()
        let again = try open("dddddddd-2222-4222-8333-444444444444")
        let mark = again.descendants(matching: .any)["reply.settled"].firstMatch
        XCTAssertTrue(mark.waitForExistence(timeout: 20), "the question isn't marked")
        XCTAssertEqual(mark.label, ru ? "Отвечено в задаче" : "Answered in the task")
        sleep(6) // the chat hears of it, and says nothing
        XCTAssertTrue(mark.exists)
        Tasks.shot(again, p + "3-dim")
        let dim = again.descendants(matching: .any)["reply.Возьми цветные"].firstMatch
        dim.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
        sleep(2)
        XCTAssertTrue(mark.exists, "a dim button was sent")
    }

    func testInChat() throws {
        let app = try open("dddddddd-3333-4222-8333-444444444444")
        let reply = app.buttons["reply.Сделай стрелки"]
        XCTAssertTrue(reply.waitForExistence(timeout: 20))
        sleep(1)
        reply.tap()
        XCTAssertTrue(app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", "Передал в задачу", "Передал в задачу")).firstMatch.waitForExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, p + "4-passed")
        openTask(app)
        Tasks.shot(app, p + "5-answered")
        XCTAssertFalse(app.buttons["reply.Стрелки"].exists, "the task still asks")
        XCTAssertFalse(app.staticTexts["task.how"].exists)
    }
}
