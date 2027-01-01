import XCTest

/// Undoing what a finished task changed, and bringing it back (docs/task-store.md): the server of tools/stage-undo.py. LUNOKOD_UNDO=<the chat it printed>,
/// LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1 (staged without `en`). testUndo once a staging; testWaits with `busy`.
final class UndoTask: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()
    private var ru: Bool { env["LUNOKOD_RU"] != nil }

    override func setUpWithError() throws { continueAfterFailure = false }

    private func tr(_ e: String, _ r: String) -> String { ru ? r : e }
    private func one(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }
    private func shot(_ n: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        sleep(1)
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("undo-" + (ru ? "ru-" : "") + n + ".png"))
    }

    private func open(_ key: String) throws {
        guard let chat = env["LUNOKOD_UNDO"] else { throw XCTSkip("LUNOKOD_UNDO") }
        app.launchArguments = ["-demoTask", chat + "/T-hgm-" + key] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label BEGINSWITH 'Don' OR label BEGINSWITH 'Не разр' OR label BEGINSWITH 'Запр'")).firstMatch
        if ask.waitForExistence(timeout: 3) { ask.tap() }
        XCTAssertTrue(app.staticTexts["task.place"].waitForExistence(timeout: 25))
        sleep(1)
    }

    private func item(_ s: String) -> XCUIElement {
        app.buttons["task.menu"].tap()
        XCTAssertTrue(app.buttons[tr("Copy number", "Скопировать номер")].waitForExistence(timeout: 5))
        return app.buttons[s]
    }
    private var undo: String { tr("Undo changes", "Убрать изменения") }

    func testUndo() throws {
        try open("undo22")
        let i = item(undo)
        XCTAssertTrue(i.exists)
        shot("1-menu")
        i.tap()
        XCTAssertTrue(one("undo.go").waitForExistence(timeout: 10))
        for x in ["undo.files", "undo.next", "undo.outside", "undo.pushed", "undo.kept", "undo.later"] { XCTAssertTrue(one(x).exists, x) }
        shot("2-panel")
        one("undo.go").tap()
        XCTAssertTrue(one("task.undone").waitForExistence(timeout: 15))
        XCTAssertEqual(app.staticTexts["task.state"].firstMatch.label, tr("Undone", "Изменения убраны"))
        shot("3-undone")
        app.swipeUp(); shot("4-history"); app.swipeDown()
        one("undone.button").tap()
        XCTAssertTrue(one("undo.go").waitForExistence(timeout: 10))
        XCTAssertFalse(one("undo.next").exists)
        shot("5-back")
        one("undo.go").tap()
        XCTAssertTrue(one("task.undone").waitForNonExistence(timeout: 15))
        XCTAssertEqual(app.staticTexts["task.state"].firstMatch.label, tr("Done", "Готово"))
        // And out once more, for a look at the lists.
        item(undo).tap()
        XCTAssertTrue(one("undo.go").waitForExistence(timeout: 10))
        one("undo.go").tap()
        XCTAssertTrue(one("task.undone").waitForExistence(timeout: 15))
        app.launchArguments = ["-openChat", env["LUNOKOD_UNDO"]!] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        sleep(3)
        shot("6-chat")
    }

    func testCannot() throws {
        try open("undo44")
        item(undo).tap()
        XCTAssertTrue(one("undo.agent").waitForExistence(timeout: 10))
        XCTAssertTrue(one("undo.clash").exists)
        XCTAssertFalse(one("undo.go").exists)
        shot("7-cannot")
        try open("undo77")
        XCTAssertTrue(one("task.undone").exists)
        shot("8-failed")
        for key in ["undo55", "undo66"] {
            try open(key)
            XCTAssertFalse(item(undo).exists, key)
        }
    }

    func testWaits() throws {
        try open("undo22")
        item(undo).tap()
        XCTAssertTrue(one("undo.after").waitForExistence(timeout: 10))
        shot("9-after")
        one("undo.go").tap()
        XCTAssertTrue(one("undone.button").waitForExistence(timeout: 15))
        shot("10-waits")
        XCTAssertFalse(item(undo).exists)
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.1, dy: 0.95)).tap()
        one("undone.button").tap()
        XCTAssertTrue(one("task.undone").waitForNonExistence(timeout: 15))
    }
}
