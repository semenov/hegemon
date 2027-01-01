import XCTest

/// A chat's question is a card in the feed, with its buttons whatever comes after it, and "Questions" by the field leads to it. On a server staged by
/// tools/stage-questions.py; LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1. testLive wants news meanwhile: lunokod send steno, to the scratch server (its
/// LUNOKOD_SOCKET, see the stage script).
/// Each test but testLook changes its chat: stage again before another run.
final class QuestionStays: XCTestCase {
    override func setUp() { continueAfterFailure = false }

    private var ru: Bool { ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil }
    private var p: String { ru ? "stays-ru-" : "stays-" }

    private func open(_ n: Int) throws -> XCUIApplication {
        guard ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "ffffffff-\(n)\(n)\(n)\(n)-4222-8333-444444444444"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap(); sleep(1); app.terminate(); app.launch() }
        return app
    }

    private func said(_ app: XCUIApplication, _ words: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", words, words)).firstMatch
    }

    /// News and the chat's words stand after the question.
    func testLook() throws {
        let app = try open(1)
        let reply = app.buttons["reply.Оставь номер"], field = app.textViews["composer.field"].firstMatch
        XCTAssertTrue(reply.waitForExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, p + "1-held")
        XCTAssertTrue(app.buttons["questions.open"].exists)
        (field.exists ? field : app.textFields["composer.field"].firstMatch).tap()
        sleep(1)
        Tasks.shot(app, p + "2-keyboard")
        XCTAssertTrue(reply.exists)
        XCTAssertTrue(app.buttons["questions.open"].isHittable, "no way to the question with the keyboard up")
    }

    /// The answer says what it's to; the app starts again without the question.
    func testAnswer() throws {
        let app = try open(1)
        let reply = app.buttons["reply.Оставь номер"]
        XCTAssertTrue(reply.waitForExistence(timeout: 20))
        sleep(1)
        seen(app, reply)
        reply.tap()
        XCTAssertTrue(app.staticTexts["message.re"].waitForExistence(timeout: 5))
        XCTAssertTrue(reply.waitForNonExistence(timeout: 2))
        XCTAssertTrue(said(app, "так и сделаю").waitForExistence(timeout: 15))
        sleep(2)
        Tasks.shot(app, p + "3-answered")
        XCTAssertFalse(app.buttons["questions.open"].exists)
        app.terminate()
        let again = try open(1)
        XCTAssertTrue(again.staticTexts["message.re"].waitForExistence(timeout: 20), "the server lost what it was to")
        XCTAssertFalse(again.buttons["reply.Оставь номер"].exists)
    }

    private func seen(_ app: XCUIApplication, _ e: XCUIElement) {
        for _ in 0..<5 where !e.isHittable { app.swipeDown(velocity: .slow); sleep(1) }
    }

    func testTwo() throws {
        let app = try open(2)
        let first = app.buttons["reply.Подожди до ночи"], second = app.buttons["reply.Да, удали"]
        XCTAssertTrue(second.waitForExistence(timeout: 20))
        sleep(1)
        XCTAssertTrue(first.exists, "each stands where it was asked")
        XCTAssertEqual(app.buttons["questions.open"].label, ru ? "Вопросы: 2" : "Questions: 2")
        Tasks.shot(app, p + "4-two")
        seen(app, second)
        second.tap()
        XCTAssertTrue(second.waitForNonExistence(timeout: 3))
        XCTAssertTrue(first.exists, "the other one went too")
        XCTAssertTrue(said(app, "Понял.").waitForExistence(timeout: 15))
        sleep(1)
        Tasks.shot(app, p + "6-one-left")
        app.buttons["question.close"].firstMatch.tap()
        XCTAssertTrue(first.waitForNonExistence(timeout: 3))
        sleep(2)
        app.terminate()
        let again = try open(2)
        XCTAssertTrue(again.staticTexts["meds"].firstMatch.waitForExistence(timeout: 20))
        sleep(3)
        XCTAssertFalse(again.buttons["reply.Подожди до ночи"].exists)
    }

    /// The buttons are where they were, to a point, while news come and the chat speaks of them.
    func testLive() throws {
        let app = try open(3)
        let reply = app.buttons["reply.Да, поставь"]
        XCTAssertTrue(reply.waitForExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, p + "7-last-word")
        let at = reply.frame
        for _ in 0..<150 where !app.buttons["chat.down"].exists {
            XCTAssertEqual(reply.frame.minY, at.minY, accuracy: 1)
            usleep(300_000)
        }
        XCTAssertTrue(app.buttons["chat.down"].exists, "no news came")
        for _ in 0..<15 { XCTAssertEqual(reply.frame.minY, at.minY, accuracy: 1); usleep(300_000) }
        sleep(1)
        Tasks.shot(app, p + "8-after-news")
        reply.tap()
        XCTAssertTrue(app.staticTexts["message.re"].waitForExistence(timeout: 5))
        XCTAssertTrue(reply.waitForNonExistence(timeout: 3))
    }

    /// So many cards after it that it's out of sight at the chat's end: "Questions" leads to it, whole.
    func testFar() throws {
        let app = try open(7)
        let open = app.buttons["questions.open"], page = app.descendants(matching: .any)["entry.page"].firstMatch
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        sleep(2)
        Tasks.shot(app, p + "far-a")
        open.tap()
        XCTAssertTrue(page.waitForExistence(timeout: 5))
        sleep(1)
        XCTAssertTrue(said(app, "Когда ты прокручиваешь").exists)
        XCTAssertTrue(app.buttons["reply.Всё ещё тормозит"].firstMatch.isHittable)
        Tasks.shot(app, p + "far-b")
        app.buttons["entry.toChat"].tap()
        XCTAssertTrue(page.waitForNonExistence(timeout: 5))
        sleep(2)
        Tasks.shot(app, p + "far-c")
        XCTAssertTrue(app.buttons["reply.Всё ещё тормозит"].isHittable, "the chat isn't at the question")
    }

    /// With the keyboard up.
    func testKeys() throws { try keys(4, "keys", "Займусь позже") }
    func testKeysCard() throws { try keys(6, "keys-card", "Плавно, и всё понятно") }

    private func keys(_ n: Int, _ shot: String, _ name: String) throws {
        let app = try open(n)
        XCTAssertTrue(app.buttons["reply." + name].waitForExistence(timeout: 20))
        let field = app.textViews["composer.field"].firstMatch
        (field.exists ? field : app.textFields["composer.field"].firstMatch).tap()
        sleep(2)
        Tasks.shot(app, p + shot)
    }
}
