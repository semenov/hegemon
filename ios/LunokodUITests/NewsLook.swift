import XCTest

/// News of the tasks in the chats: a quiet card that says what happened and what the chat did, never the user's bubble.
/// On a server staged by tools/stage-news.py; LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class NewsLook: XCTestCase {
    override func setUp() { continueAfterFailure = false }

    private var ru: Bool { ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil }
    private var p: String { ru ? "news-ru-" : "news-" }

    private func open(_ n: Int) throws -> XCUIApplication {
        guard ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "eeeeeeee-\(n)\(n)\(n)\(n)-4222-8333-555555555555"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap(); sleep(1); app.terminate(); app.launch() }
        return app
    }

    private func cards(_ app: XCUIApplication) -> XCUIElementQuery { app.descendants(matching: .any).matching(identifier: "news.card") }

    func testLook() throws {
        let app = try open(1)
        XCTAssertTrue(cards(app).firstMatch.waitForExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, p + "1-end")
        XCTAssertFalse(app.descendants(matching: .any)["message.from"].exists)
        cards(app).element(boundBy: cards(app).count - 1).tap()
        XCTAssertTrue(app.descendants(matching: .any)["news.sheet"].waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, p + "2-open")
        app.swipeDown(velocity: .fast)
        sleep(1)
        app.swipeDown()
        sleep(1)
        Tasks.shot(app, p + "3-above")
    }

    func testOthers() throws {
        for n in [2, 3, 4] {
            let app = try open(n)
            sleep(4)
            Tasks.shot(app, p + "chat\(n)")
            app.terminate()
        }
    }
}
