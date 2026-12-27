import XCTest

/// A chat's question stays over the field with its buttons whatever comes after it. On a server staged by
/// tools/stage-questions.py; TOWER_SHOTS=<dir>, TOWER_RU=1. testLive wants news meanwhile: hegemon send steno, to the scratch server (its
/// HEGEMON_SOCKET, see the stage script).
/// Each test but testLook changes its chat: stage again before another run.
final class QuestionStays: XCTestCase {
    override func setUp() { continueAfterFailure = false }

    private var ru: Bool { ProcessInfo.processInfo.environment["TOWER_RU"] != nil }
    private var p: String { ru ? "stays-ru-" : "stays-" }

    private func open(_ n: Int) throws -> XCUIApplication {
        guard ProcessInfo.processInfo.environment["TOWER_SHOTS"] != nil else { throw XCTSkip("TOWER_SHOTS not set") }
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
        XCTAssertTrue(app.buttons["question.text"].exists)
        XCTAssertFalse(app.buttons["question.next"].exists)
        (field.exists ? field : app.textFields["composer.field"].firstMatch).tap()
        sleep(1)
        Tasks.shot(app, p + "2-keyboard")
        XCTAssertTrue(reply.exists)
    }

    /// The answer says what it's to; the app starts again without the question.
    func testAnswer() throws {
        let app = try open(1)
        let reply = app.buttons["reply.Оставь номер"]
        XCTAssertTrue(reply.waitForExistence(timeout: 20))
        sleep(1)
        reply.tap()
        XCTAssertTrue(app.staticTexts["message.re"].waitForExistence(timeout: 5))
        XCTAssertFalse(app.buttons["question.text"].waitForExistence(timeout: 1))
        XCTAssertTrue(said(app, "так и сделаю").waitForExistence(timeout: 15))
        sleep(2)
        Tasks.shot(app, p + "3-answered")
        XCTAssertFalse(reply.exists)
        app.terminate()
        let again = try open(1)
        XCTAssertTrue(again.staticTexts["message.re"].waitForExistence(timeout: 20), "the server lost what it was to")
        XCTAssertFalse(again.buttons["reply.Оставь номер"].exists)
    }

    func testTwo() throws {
        let app = try open(2)
        let first = app.buttons["reply.Подожди до ночи"], second = app.buttons["reply.Да, удали"]
        XCTAssertTrue(first.waitForExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, p + "4-two")
        XCTAssertFalse(second.exists)
        app.buttons["question.next"].tap()
        XCTAssertTrue(second.waitForExistence(timeout: 3))
        sleep(1)
        Tasks.shot(app, p + "5-second")
        second.tap()
        XCTAssertTrue(first.waitForExistence(timeout: 3), "the other one went too")
        XCTAssertTrue(said(app, "Понял.").waitForExistence(timeout: 15))
        sleep(1)
        Tasks.shot(app, p + "6-one-left")
        app.buttons["question.close"].tap()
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
        XCTAssertFalse(app.buttons["question.text"].exists, "the question is there twice")
        let at = reply.frame
        for _ in 0..<150 where !app.buttons["chat.down"].exists {
            XCTAssertEqual(reply.frame.minY, at.minY, accuracy: 1)
            usleep(300_000)
        }
        XCTAssertTrue(app.buttons["chat.down"].exists, "no news came")
        XCTAssertFalse(app.buttons["question.text"].exists, "the question can still be read above, the chat didn't move")
        for _ in 0..<15 { XCTAssertEqual(reply.frame.minY, at.minY, accuracy: 1); usleep(300_000) }
        sleep(1)
        Tasks.shot(app, p + "8-after-news")
        reply.tap()
        XCTAssertTrue(app.staticTexts["message.re"].waitForExistence(timeout: 5))
        XCTAssertTrue(reply.waitForNonExistence(timeout: 3))
    }

    /// Scrolled up from the end by a finger, slowly: the question comes out of the card, the buttons don't move, nor does the chat jump.
    private func scrolls(_ n: Int, _ name: String, _ shots: String) throws {
        let app = try open(n)
        let reply = app.buttons["reply." + name], words = app.buttons["question.text"]
        XCTAssertTrue(reply.waitForExistence(timeout: 20))
        sleep(2)
        Tasks.shot(app, p + shots + "a-end")
        XCTAssertFalse(words.exists, "the question is there twice")
        let at = reply.frame, all = app.scrollViews.firstMatch
        let from = all.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.35))
        for (i, d) in [40.0, 60, 120, 400].enumerated() {
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: d)), withVelocity: 150, thenHoldForDuration: 0.2)
            usleep(700_000)
            XCTAssertEqual(reply.frame, at, "the buttons moved")
            Tasks.shot(app, p + shots + "b\(i)")
        }
        XCTAssertTrue(words.exists, "it isn't clear what's asked")
        XCTAssertLessThan(at.maxY - words.frame.minY, 260, "too high")
        words.tap()
        sleep(1)
        XCTAssertEqual(reply.frame, at)
        Tasks.shot(app, p + shots + "c-whole")
        words.tap()
        for _ in 0..<6 where words.exists { // above the card: a drag on it isn't the chat's
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: -220)), withVelocity: 900, thenHoldForDuration: 0)
            usleep(600_000)
        }
        XCTAssertTrue(words.waitForNonExistence(timeout: 3))
        XCTAssertEqual(reply.frame, at)
        sleep(1)
        Tasks.shot(app, p + shots + "d-back")
    }

    func testScroll() throws { try scrolls(4, "Займусь позже", "scroll-") }
    func testScrollLong() throws { try scrolls(5, "Убери", "long-") }

    /// A finished task's card after the question, which can still be read: it isn't said twice, and four replies stay low.
    func testCard() throws {
        try scrolls(6, "Всё ещё тормозит", "card-")
    }

    /// Too much after it: the card says it, from its beginning, and it doesn't come and go as the chat is scrolled.
    func testFar() throws {
        let app = try open(7)
        let reply = app.buttons["reply.Всё ещё тормозит"], words = app.buttons["question.text"]
        XCTAssertTrue(reply.waitForExistence(timeout: 20))
        sleep(2)
        Tasks.shot(app, p + "far-a")
        XCTAssertTrue(words.exists)
        XCTAssertTrue(words.label.hasPrefix("Когда ты"), words.label)
        let at = reply.frame, was = words.frame
        let from = app.scrollViews.firstMatch.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.35))
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: 260)), withVelocity: 300, thenHoldForDuration: 0.2)
        sleep(1)
        XCTAssertEqual(reply.frame, at)
        XCTAssertEqual(words.frame, was)
        Tasks.shot(app, p + "far-b")
    }

    /// With the keyboard up: a drag in the chat puts it away, so the question is looked for without one.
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
