import XCTest

/// A task's text written by Claude is Markdown: on its page, in its session, without the marks on cards and in the
/// history; the user's own stays as typed. Staged by `tools/stage-task-markdown.py`. LUNOKOD_CHAT=<lunokod's chat>; LUNOKOD_SHOTS=<dir>.
final class TaskMarkdown: XCTestCase {
    private var app: XCUIApplication!

    override func setUp() { continueAfterFailure = false }

    private func start() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        Tasks.open(app)
        sleep(2)
    }

    private func page(_ title: String) {
        let titles = app.staticTexts.matching(identifier: "task.title").matching(NSPredicate(format: "label == %@", title))
        for _ in 0..<4 where !(titles.allElementsBoundByIndex.last?.isHittable ?? false) { app.swipeUp(velocity: .slow); sleep(1) }
        titles.allElementsBoundByIndex.last!.tap()
        XCTAssertTrue(app.buttons["task.menu"].firstMatch.waitForExistence(timeout: 5))
        sleep(1)
    }

    private func values() -> String {
        app.textViews.allElementsBoundByIndex.map { $0.value as? String ?? "" }.joined(separator: "\n")
    }

    /// Without marks; those that are the code itself in the staged text stay.
    private func clean(_ s: String, _ what: String) {
        let s = s.replacingOccurrences(of: "видны **", with: "").replacingOccurrences(of: "**не жирный**", with: "")
        for mark in ["**", "`", "## ", "](", "|--"] { XCTAssertFalse(s.contains(mark), "\(what) has \(mark): \(s)") }
    }

    func testCards() throws {
        try start()
        Tasks.shot(app, "md-list")
        let details = app.staticTexts.matching(identifier: "task.detail").allElementsBoundByIndex.map(\.label)
        XCTAssertGreaterThan(details.count, 2)
        for d in details where !d.contains("Мои слова") { clean(d, "a card") }
        XCTAssertTrue(details.contains { $0.contains("Мои слова: 2*3*4, __init__ и `код`") }, "the user's words changed: \(details)")
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "md-list-end")
    }

    func testPage() throws {
        try start()
        page("Markdown open")
        Tasks.shot(app, "md-page")
        let all = values()
        XCTAssertTrue(all.contains("\u{25CF}\tТекст"), "no list: \(all)")
        XCTAssertTrue(all.contains("Первая строка\nвторая строка"), "the line break is gone")
        // The menu gives all of the text as written (`simctl pbpaste`).
        app.buttons["task.menu"].firstMatch.tap()
        app.buttons["Copy text"].firstMatch.tap()
        sleep(1)
        let key = app.links.matching(NSPredicate(format: "label CONTAINS %@", "Своё хранилище для задач")).firstMatch
        XCTAssertTrue(key.exists, "no link to a task")
        key.tap()
        XCTAssertTrue(app.staticTexts["Своё хранилище для задач"].waitForExistence(timeout: 5), "the key didn't open its task")
        sleep(1)
        app.buttons["task.back"].firstMatch.tap()
        sleep(1)
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "md-page-end")
    }

    func testOwn() throws {
        try start()
        page("Typed by the user")
        Tasks.shot(app, "md-own")
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "`код`\n\n\n- как набрал\n    с отступом\n# не")).firstMatch.exists, "not as typed")
    }

    func testDone() throws {
        try start()
        page("Markdown done")
        Tasks.shot(app, "md-done")
        app.swipeUp(); sleep(1); app.swipeUp(); sleep(1)
        Tasks.shot(app, "md-done-end")
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "Да, 2*3*4")).firstMatch.exists, "the user's answer changed")
    }

    func testSession() throws {
        try start()
        page("Markdown running")
        app.buttons["task.session"].firstMatch.tap()
        sleep(3)
        Tasks.shot(app, "md-session")
        XCTAssertTrue(values().contains("\u{25CF}\tТекст"), "no list in the session")
        app.swipeDown(); sleep(1)
        Tasks.shot(app, "md-session-top")
    }
}
