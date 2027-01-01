import XCTest

/// Tasks that wait for a long command of theirs (backend/long.go), on `tools/stage-long.py`: LUNOKOD_LONG=1, LUNOKOD_SHOTS, LUNOKOD_RU=1.
final class LongRuns: XCTestCase {
    private let app = XCUIApplication()

    override func setUpWithError() throws {
        continueAfterFailure = false
        try XCTSkipUnless(ProcessInfo.processInfo.environment["LUNOKOD_LONG"] != nil, "a staged server")
    }

    private func open(_ chat: String) {
        app.launchArguments = (ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
            + ["-openChat", chat + "000000-1111-4222-8333-444444444444"]
        app.launch()
        Tasks.open(app)
    }

    private func any(_ id: String) -> XCUIElement { app.descendants(matching: .any)[id].firstMatch }

    func testLook() {
        open("a1")
        XCTAssertTrue(any("task.longNote").waitForExistence(timeout: 15))
        let last = app.staticTexts["task.lastLine"].firstMatch
        XCTAssertTrue(last.waitForExistence(timeout: 15), "the last line of its output")
        XCTAssertTrue(last.label.contains("/200"), last.label)
        sleep(1)
        Tasks.shot(app, "long-list")
        any("task.longNote").tap()
        XCTAssertTrue(any("task.long").waitForExistence(timeout: 10))
        XCTAssertTrue(any("bg.output").waitForExistence(timeout: 10))
        XCTAssertTrue(any("long.then").exists && any("long.note").exists)
        XCTAssertFalse(any("task.change").exists, "one can write to it instead")
        sleep(2)
        Tasks.shot(app, "long-page")
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "long-history")
    }

    /// What was begun and waits has a section of its own, in the project's list, on the screen of all tasks and in the counts;
    /// in Open are only those not begun, and dragged there they keep to it (hgm-9tcqy7).
    func testSections() {
        let ru = ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil, name = ru ? "ru-" : ""
        let waiting = ru ? "В ожидании" : "Waiting", new = ru ? "Не начаты" : "Not started"
        app.launchArguments = ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []
        app.launch()
        Tasks.allowNotifications(app)
        let count = app.buttons["today." + waiting]
        XCTAssertTrue(count.waitForExistence(timeout: 20), "no count of the waiting ones")
        sleep(2)
        Tasks.shot(app, name + "sections-today")
        let n = count.label
        count.tap()
        let title = any("all.section." + waiting)
        XCTAssertTrue(title.waitForExistence(timeout: 10))
        XCTAssertEqual(title.label.filter(\.isNumber), n.filter(\.isNumber))
        sleep(1)
        Tasks.shot(app, name + "sections-all")
        app.terminate()

        open("a1")
        let wait = any("tasks.section." + waiting), begun = any("tasks.section." + new)
        XCTAssertTrue(wait.waitForExistence(timeout: 15))
        XCTAssertLessThan(wait.frame.minY, any("task.longNote").frame.minY)
        sleep(1)
        Tasks.shot(app, name + "sections-list")
        app.swipeUp()
        sleep(1)
        XCTAssertTrue(begun.waitForExistence(timeout: 5))
        Tasks.shot(app, name + "sections-list-end")
        let note = any("task.longNote")
        XCTAssertTrue(!note.exists || note.frame.minY < begun.frame.minY, "the long process is among the open ones")
        func y(_ words: String) -> CGFloat { app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch.frame.midY }
        let first = "Добавить график", second = "Проверить модель на", was = y(first) < y(second)
        let from = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", was ? second : first)).firstMatch
        let to = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", was ? first : second)).firstMatch
        from.press(forDuration: 1, thenDragTo: to, withVelocity: .slow, thenHoldForDuration: 0.5)
        sleep(3) // the Mac's own order is back
        XCTAssertNotEqual(y(first) < y(second), was, "not moved")
        XCTAssertGreaterThan(min(y(first), y(second)), begun.frame.minY)
        Tasks.shot(app, name + "sections-moved")
    }

    /// The project's own folder: it keeps its place and says why.
    func testFolder() {
        open("b1")
        XCTAssertTrue(any("task.longNote").waitForExistence(timeout: 15))
        sleep(1)
        Tasks.shot(app, "long-folder-list")
        any("task.longNote").tap()
        XCTAssertTrue(any("long.note").waitForExistence(timeout: 10))
        sleep(2)
        Tasks.shot(app, "long-folder-page")
    }

    /// Last: it stops the command of the first.
    func testStop() {
        open("a1")
        XCTAssertTrue(any("task.longNote").waitForExistence(timeout: 15))
        any("task.longNote").tap()
        let stop = app.buttons["bg.stop"].firstMatch
        XCTAssertTrue(stop.waitForExistence(timeout: 10))
        stop.tap()
        XCTAssertTrue(any("task.long").waitForNonExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, "long-stopped")
    }
}
