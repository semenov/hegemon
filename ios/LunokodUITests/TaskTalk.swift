import XCTest

/// A task's page in every state looks the same way, and what's written there to one that waits is a talk: it's answered on
/// the page, and the question stays with its buttons till the user decides. Wants only tools/stage-talk.py and its server;
/// LUNOKOD_TALK=1, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1 for one staged with `ru`. testTalk once a staging.
final class TaskTalk: XCTestCase {
    private let app = XCUIApplication()
    private var ru: Bool { ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil }

    override func setUpWithError() throws {
        continueAfterFailure = false
        guard ProcessInfo.processInfo.environment["LUNOKOD_TALK"] != nil else { throw XCTSkip("LUNOKOD_TALK not set") }
        app.launchArguments = ["-openChat", "eeeeeeee-1111-4222-8333-444444444444"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        Tasks.open(app)
        sleep(2)
    }

    private func tr(_ en: String, _ r: String) -> String { ru ? r : en }
    private func one(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }

    private func page(_ title: String) {
        let q = app.staticTexts.matching(NSPredicate(format: "label == %@", title))
        for _ in 0..<4 where !q.allElementsBoundByIndex.contains(where: { $0.isHittable && $0.frame.maxY < app.frame.height * 0.9 }) { app.swipeUp(velocity: .slow); sleep(1) }
        Tasks.tapSeen(q)
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5))
        sleep(1)
    }

    func testStates() {
        Tasks.shot(app, "talk-list")
        let pages = [("new", tr("Paint the garden shed", "Покрасить сарай"), tr("Not started yet", "Ещё не начата")),
                     ("asks", tr("Water the garden without us", "Поливать сад без нас"), tr("Question", "Вопрос")),
                     ("talked", tr("A bench by the pond", "Скамейка у пруда"), tr("Question", "Вопрос")),
                     ("failed", tr("Order seeds for the spring", "Заказать семена на весну"), tr("What went wrong", "Что пошло не так")),
                     ("done", tr("A plan of the beds", "План грядок"), tr("Result", "Результат"))]
        for (name, title, place) in pages {
            page(title)
            Tasks.shot(app, "talk-\(name)")
            XCTAssertEqual(app.staticTexts["task.place"].firstMatch.label, place)
            XCTAssertLessThan(one("task.text").frame.minY, app.staticTexts["task.place"].firstMatch.frame.minY, "what was asked for isn't first")
            if name != "new" { XCTAssertTrue(app.staticTexts["task.place"].firstMatch.isHittable, "the agent's words aren't seen at once: " + name) }
            for i in 1...3 { app.swipeUp(velocity: .slow); sleep(1); Tasks.shot(app, "talk-\(name)-\(i)") }
            Tasks.back(app)
            for _ in 0..<3 { app.swipeDown(velocity: .fast) }
            if !app.buttons["tasks.close"].exists { Tasks.open(app) }
            sleep(1)
        }
    }

    func testTalk() {
        page(tr("Water the garden without us", "Поливать сад без нас"))
        let field = app.textFields["composer.field.task"], hose = app.buttons["reply." + tr("The drip hose", "Капельный шланг")]
        if app.buttons["task.toQuestion"].waitForExistence(timeout: 2) {
            app.buttons["task.toQuestion"].tap()
            sleep(1)
        }
        XCTAssertTrue(hose.isHittable, "the question can't be got to")
        Tasks.shot(app, "talk-question")
        field.tap()
        field.typeText(tr("How much more is the hose?", "Насколько шланг дороже?"))
        app.buttons["composer.send.task"].tap()
        XCTAssertTrue(one("comments.answering").waitForExistence(timeout: 10), "nobody answers")
        sleep(1)
        Tasks.shot(app, "talk-answering")
        XCTAssertTrue(one("comment.say.agent").waitForExistence(timeout: 30), "no answer on the page")
        sleep(1)
        Tasks.shot(app, "talk-answered")
        XCTAssertTrue(hose.exists, "the answers are gone")
        XCTAssertEqual(app.staticTexts["task.place"].firstMatch.label, tr("Question", "Вопрос"))
        if !hose.isHittable { app.buttons["task.toQuestion"].firstMatch.tap(); sleep(1) }
        XCTAssertTrue(hose.isHittable)
        Tasks.shot(app, "talk-back")
        field.tap()
        field.typeText(tr("Yes, the hose then", "Тогда да, шланг"))
        app.buttons["composer.send.task"].tap()
        XCTAssertTrue(hose.waitForNonExistence(timeout: 40), "it still asks")
        sleep(4)
        Tasks.shot(app, "talk-decided")
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "identifier == 'task.place' AND label == %@", tr("Result", "Результат"))).firstMatch.waitForExistence(timeout: 90), "it didn't go on")
        sleep(1)
        Tasks.shot(app, "talk-finished")
        // A finished one is asked too, and stays finished; its log is only to read, and leads back here.
        field.tap()
        field.typeText(tr("And in winter?", "А зимой?"))
        app.buttons["composer.send.task"].tap()
        XCTAssertTrue(one("comment.say.agent").waitForExistence(timeout: 30), "a finished one doesn't answer")
        sleep(1)
        Tasks.shot(app, "talk-after")
        XCTAssertEqual(app.staticTexts["task.place"].firstMatch.label, tr("Result", "Результат"))
        for _ in 0..<3 where !app.buttons["task.session"].isHittable { app.swipeDown(velocity: .slow); sleep(1) }
        app.buttons["task.session"].tap()
        XCTAssertTrue(app.buttons["session.write"].waitForExistence(timeout: 10), "no log")
        sleep(2)
        Tasks.shot(app, "talk-log")
        XCTAssertFalse(app.textFields["composer.field.session"].exists)
        app.buttons["session.write"].tap()
        XCTAssertTrue(field.waitForExistence(timeout: 5), "not back on the page")
    }
}
