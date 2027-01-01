import XCTest

/// The box on a task's page and in its session is the chat's own, whole: the plus, pictures, files, a secret, a pasted
/// picture. Beside it tools/task-answer.sh; what reached the sessions is in <dir>/sent. LUNOKOD_SHOTS=<dir>/shots.
/// Each test once a staging: an answered task isn't there to be answered again.
final class TaskAnswer: XCTestCase {
    private let app = XCUIApplication()
    private let lunokod = "aaaaaaaa-1111-4222-8333-444444444444", meds = "bbbbbbbb-1111-4222-8333-444444444444"

    override func setUp() { continueAfterFailure = false }

    private func one(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }

    /// The project's list, then the page of the task with this title. `more`: launch arguments.
    private func page(_ chat: String, _ title: String, _ more: [String] = []) {
        app.launchArguments = ["-openChat", chat] + more
        app.launch()
        Tasks.open(app)
        sleep(1)
        row(title)
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5))
        XCTAssertTrue(app.buttons["composer.plus.task"].waitForExistence(timeout: 5), "no plus on the page")
        sleep(1)
    }

    /// Taps it in the list, further down if it isn't in sight.
    private func row(_ title: String) {
        let q = app.staticTexts.matching(NSPredicate(format: "label == %@", title))
        for _ in 0..<3 where !q.allElementsBoundByIndex.contains(where: \.isHittable) { app.swipeUp(); sleep(1) }
        Tasks.tapSeen(q)
    }

    /// In the box in sight: the chat's own is under the page.
    private func seen(_ id: String) -> Bool { app.descendants(matching: .any).matching(identifier: id).allElementsBoundByIndex.contains { $0.isHittable } }

    private func secret(_ suffix: String, _ value: String) {
        UIPasteboard.general.string = value
        app.buttons["composer.plus" + suffix].tap()
        let photos = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow Full Access"]
        if photos.waitForExistence(timeout: 2) { photos.tap() }
        XCTAssertTrue(app.buttons["attach.secret"].waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, "answer-panel" + suffix)
        app.buttons["attach.secret"].tap()
        XCTAssertTrue(app.secureTextFields["secret.field"].waitForExistence(timeout: 5))
        sleep(1)
        app.buttons["secret.paste"].firstMatch.tap()
        XCTAssertTrue(one("composer.secret").waitForExistence(timeout: 5), "not attached")
        sleep(1)
    }

    /// One that asks: what's attached is there again after the page was left, and goes with a ready answer.
    func testReply() throws {
        page(meds, "Напоминания на часах")
        Tasks.shot(app, "answer-asked")
        secret(".task", "asked-token-1234")
        Tasks.shot(app, "answer-secret")
        let field = app.textFields["composer.field.task"]
        field.tap()
        sleep(1)
        field.typeText("The token from Telegram")
        Tasks.shot(app, "answer-typed")
        Tasks.back(app)
        row("Напоминания на часах")
        XCTAssertTrue(one("composer.secret").waitForExistence(timeout: 5), "lost with the page")
        XCTAssertEqual(field.value as? String, "The token from Telegram")
        app.buttons["reply.Да, повторять"].tap()
        XCTAssertTrue(app.buttons["tasks.close"].waitForExistence(timeout: 5), "the page stays")
        sleep(3)
        row("Напоминания на часах")
        sleep(2)
        XCTAssertFalse(seen("composer.secret"), "it's still in the box")
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "answer-taken")
        // Among the comments, as the user's decision: the words, and what was attached on a line of its own.
        let words = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS 'The token from Telegram' OR value CONTAINS 'The token from Telegram'"))
        XCTAssertTrue(words.allElementsBoundByIndex.contains { $0.isHittable }, "not among the comments")
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label == 'a secret'")).allElementsBoundByIndex.contains { $0.isHittable }, "no word of the secret")
    }

    /// One being done: pictures and a file, and a pasted picture; its session has no box, only the way back to the page; then a secret.
    func testRunning() throws {
        let title = "Сообщать Claude о смене рабочей папки"
        page(lunokod, title, ["-demoAttach", "YES", "-demoFile", "YES"])
        XCTAssertTrue(app.images["composer.image"].waitForExistence(timeout: 5))
        Tasks.shot(app, "answer-files")
        let field = app.textFields["composer.field.task"]
        field.tap()
        sleep(1)
        field.typeText("Look at these")
        Tasks.shot(app, "answer-files-typed")
        app.buttons["composer.send.task"].tap()
        XCTAssertTrue(app.staticTexts["2 pictures · simulator notes.txt"].firstMatch.waitForExistence(timeout: 20), "not on the page")
        XCTAssertTrue(one("comment.say.user").exists)
        XCTAssertFalse(seen("composer.image"), "still in the box")
        Tasks.shot(app, "answer-files-sent")
        app.buttons["task.session"].tap()
        XCTAssertTrue(app.buttons["session.write"].waitForExistence(timeout: 5), "no way to write")
        XCTAssertFalse(seen("composer.plus.session"), "two places to write to it")
        sleep(3)
        Tasks.shot(app, "answer-session")
        app.buttons["session.write"].tap()
        sleep(1)
        secret(".task", "session-token-1234")
        app.textFields["composer.field.task"].tap()
        sleep(1)
        app.textFields["composer.field.task"].typeText("For the relay")
        app.buttons["composer.send.task"].tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label CONTAINS 'For the relay'")).firstMatch.waitForExistence(timeout: 10))
        sleep(2)
        Tasks.shot(app, "answer-session-sent")
    }

    /// A finished one, with a picture pasted into its field and nothing written.
    func testDone() throws {
        let img = UIGraphicsImageRenderer(size: CGSize(width: 300, height: 200)).image { ctx in
            UIColor.systemTeal.setFill(); ctx.fill(CGRect(x: 0, y: 0, width: 300, height: 200))
        }
        page(lunokod, "Своё хранилище для задач")
        UIPasteboard.general.image = img
        let field = app.textFields["composer.field.task"]
        field.tap()
        sleep(1)
        field.tap()
        let paste = app.descendants(matching: .any).matching(NSPredicate(format: "label == 'Paste' AND NOT identifier BEGINSWITH 'assistant' AND (elementType == %d OR elementType == %d)", XCUIElement.ElementType.menuItem.rawValue, XCUIElement.ElementType.button.rawValue)).firstMatch
        if !paste.waitForExistence(timeout: 3) { field.press(forDuration: 1) }
        XCTAssertTrue(paste.waitForExistence(timeout: 5), "no Paste")
        paste.tap()
        XCTAssertTrue(app.images["composer.image"].waitForExistence(timeout: 5), "the picture isn't in the box")
        Tasks.shot(app, "answer-pasted")
        app.buttons["composer.send.task"].tap()
        XCTAssertTrue(one("comment.say.user").waitForExistence(timeout: 10), "the picture isn't on the page")
        Tasks.shot(app, "answer-waits")
    }

    /// What can't be sent is back in the box: the test stops the server (<shots>/ask-off; the shell answers).
    func testBack() throws {
        page(lunokod, "Поиск по чатам")
        secret(".task", "lost-token-1234")
        let dir = try XCTUnwrap(ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"])
        FileManager.default.createFile(atPath: dir + "/ask-off", contents: nil)
        for _ in 0..<40 where FileManager.default.fileExists(atPath: dir + "/ask-off") { usleep(250_000) }
        sleep(2)
        let field = app.textFields["composer.field.task"]
        field.tap()
        sleep(1)
        field.typeText("And this")
        app.buttons["composer.send.task"].tap()
        XCTAssertTrue(app.alerts.firstMatch.waitForExistence(timeout: 60), "no word of it")
        Tasks.shot(app, "answer-failed")
        app.alerts.buttons.firstMatch.tap()
        XCTAssertTrue(one("composer.secret").waitForExistence(timeout: 5), "the secret is lost")
        XCTAssertEqual(field.value as? String, "And this")
        Tasks.shot(app, "answer-back")
    }
}
