import XCTest

/// The iPad in landscape: the list beside the chat, the chat a column of reading width. Needs
/// LUNOKOD_CHAT=<id>; with LUNOKOD_SHOTS=<dir> it writes wide-list.png and wide-chat.png there.
final class WideChat: XCTestCase {
    func testLandscape() throws {
        let env = ProcessInfo.processInfo.environment
        XCUIDevice.shared.orientation = .landscapeLeft
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? ""]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 5) { allow.tap() }
        sleep(12)
        shot(app, "wide-chat")
        XCTAssertTrue(app.textFields["composer.field"].exists, "no composer")
        if ProcessInfo.processInfo.environment["LUNOKOD_HOLD"] != nil { sleep(20) } // for `simctl io screenshot`
        XCUIDevice.shared.orientation = .portrait
    }

    /// A chat scrolled up from its end stays over the field, in the same column, when the screen is turned and the list hidden
    /// (hgm-3wt9ga: on the Mac it went to the right by the list's width). LUNOKOD_CHAT: a long chat; stage-questions.py's booster.
    func testTurns() throws {
        let env = ProcessInfo.processInfo.environment
        try XCTSkipIf(env["LUNOKOD_TURNS"] == nil, "wants the stage of tools/stage-questions.py")
        XCUIDevice.shared.orientation = .landscapeLeft
        defer { XCUIDevice.shared.orientation = .portrait }
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? ""]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        let field = app.textFields["composer.field"].exists ? app.textFields["composer.field"] : app.descendants(matching: .any)["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 20), "no composer")
        sleep(2)
        let w = app.windows.firstMatch
        w.coordinate(withNormalizedOffset: .init(dx: 0.7, dy: 0.3)).press(forDuration: 0.05, thenDragTo: w.coordinate(withNormalizedOffset: .init(dx: 0.7, dy: 0.6)))
        sleep(1)
        func check(_ name: String) {
            sleep(2)
            shot(app, name)
            // Either of its last answers: in the narrowest window the card in the feed leaves room for the later one alone.
            let texts = app.textViews.matching(NSPredicate(format: "value CONTAINS 'замеры лежат' OR label CONTAINS 'замеры лежат' OR value CONTAINS 'проверить их на обычном' OR label CONTAINS 'проверить их на обычном'"))
            let seen = texts.allElementsBoundByIndex.map(\.frame).filter { $0.width > 0 && $0.midY > 0 && $0.midY < w.frame.height }
            print("turns: \(name) window \(w.frame) field \(field.frame) answers \(seen)")
            XCTAssertFalse(seen.isEmpty, "\(name): no answer on the screen")
            for f in seen {
                XCTAssertLessThanOrEqual(f.maxX, w.frame.maxX, "\(name): cut at the right")
                XCTAssertLessThan(abs(f.minX - field.frame.minX), 80, "\(name): not over the field")
            }
        }
        check("turns-1-landscape")
        XCUIDevice.shared.orientation = .portrait
        check("turns-2-portrait")
        XCUIDevice.shared.orientation = .landscapeLeft
        check("turns-3-landscape")
        XCUIDevice.shared.orientation = .portrait
        XCUIDevice.shared.orientation = .landscapeRight
        check("turns-4-landscape")
        // A window of its own (iPadOS 26): made narrower by its corner, and wide again.
        func corner(_ x: CGFloat) {
            let at = w.coordinate(withNormalizedOffset: .init(dx: 1, dy: 1)).withOffset(.init(dx: -6, dy: -6))
            at.press(forDuration: 0.3, thenDragTo: at.withOffset(.init(dx: x, dy: 0)), withVelocity: .slow, thenHoldForDuration: 0.3)
        }
        corner(-300)
        check("turns-5-narrower")
        corner(-300)
        check("turns-6-half")
        corner(600)
        check("turns-7-wide")
    }

    /// The tasks as a third column (docs/mac-ipad.md): it comes by the width and only with tasks, a task opens beside it, it's put away and
    /// comes back, and a scrolled chat keeps its place meanwhile. The stage: tools/stage-column.py.
    func testColumn() throws {
        let env = ProcessInfo.processInfo.environment
        try XCTSkipIf(env["LUNOKOD_COLUMN"] == nil, "wants the stage of tools/stage-column.py")
        XCUIDevice.shared.orientation = .landscapeLeft
        defer { XCUIDevice.shared.orientation = .portrait }
        let ru = env["LUNOKOD_RU"] != nil
        let app = XCUIApplication()
        func launch(_ chat: String, _ more: [String] = []) {
            app.terminate()
            app.launchArguments = ["-openChat", chat, "-AppleLanguages", ru ? "(ru)" : "(en)"] + more
            app.launch()
            let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
            if allow.waitForExistence(timeout: 2) { allow.tap() }
            XCTAssertTrue(app.descendants(matching: .any)["composer.field"].firstMatch.waitForExistence(timeout: 20), "no composer")
            sleep(2)
        }
        let column = app.descendants(matching: .any)["tasks.column"].firstMatch
        let row = column.descendants(matching: .any).matching(identifier: "task.row")
        let w = app.windows.firstMatch
        let field = app.descendants(matching: .any)["composer.field"].firstMatch
        func look(_ name: String, _ there: Bool) {
            sleep(2)
            shot(app, "column-" + name)
            print("column: \(name) window \(w.frame.size) column \(column.exists ? "\(column.frame)" : "none") field \(field.exists ? "\(field.frame)" : "none")")
            XCTAssertEqual(column.exists, there, name)
        }
        let booster = "ffffffff-4444-4222-8333-444444444444"
        launch(booster, ["-tasksColumnAway", "NO"])
        look("1-landscape", true)
        XCTAssertTrue(row.element(boundBy: 0).exists, "not this project's tasks")
        // A task opens over the chat, another in its place, and the column stays.
        row.element(boundBy: 0).tap()
        look("2-task", true)
        XCTAssertTrue(app.buttons["task.back"].exists, "no page")
        row.element(boundBy: 1).tap()
        look("3-another", true)
        app.buttons["task.back"].tap()
        sleep(1)
        XCTAssertFalse(app.buttons["task.back"].exists, "one cross closes it")
        // Scrolled up, then put away and back, turned and turned back: the same words are on the screen.
        w.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.3)).press(forDuration: 0.05, thenDragTo: w.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.6)))
        look("4-scrolled", true)
        func words() -> Set<String> {
            Set(app.textViews.allElementsBoundByIndex.filter { $0.frame.midY > 60 && $0.frame.midY < field.frame.minY && $0.frame.midX < w.frame.maxX - 300 }.compactMap { ($0.value as? String).map { String($0.prefix(40)) } })
        }
        let before = words()
        func same(_ at: String) { let now = words(); print("words: \(at) \(before.intersection(now).count) of \(before.count)"); XCTAssertFalse(before.intersection(now).isEmpty, "\(at): the chat lost its place") }
        app.buttons["tasks.open"].firstMatch.tap()
        look("5-away", false); same("away")
        app.buttons["tasks.open"].firstMatch.tap()
        look("6-back", true); same("back")
        XCUIDevice.shared.orientation = .portrait
        look("7-portrait", false); same("portrait")
        // There's no room: the button opens the page, as before.
        app.buttons["tasks.open"].firstMatch.tap()
        sleep(1)
        XCTAssertTrue(app.buttons["tasks.close"].exists, "no page of tasks upright")
        app.descendants(matching: .any).matching(identifier: "task.row").element(boundBy: 0).tap()
        look("8-portrait-task", false)
        XCUIDevice.shared.orientation = .landscapeLeft
        look("9-turned-with-task", true)
        XCTAssertTrue(app.buttons["task.back"].exists, "the open task was lost")
        app.buttons["task.back"].tap()
        look("10-closed", true); same("closed")
        // Put away by its own button, and that's remembered.
        app.buttons["tasks.column.hide"].tap()
        look("11-hidden", false)
        launch(booster)
        look("12-remembered", false)
        app.buttons["tasks.open"].firstMatch.tap()
        look("13-again", true)
        launch("eeeeeeee-1111-4222-8333-444444444444")
        look("14-no-tasks", false)
        launch("eeeeeeee-2222-4222-8333-444444444444")
        look("15-general", true)
        column.descendants(matching: .any).matching(identifier: "all.task").element(boundBy: 0).tap()
        look("16-general-task", true)
    }

    /// The window made narrower by its corner, to half a screen and back (iPadOS 26).
    func testColumnWindow() throws {
        let env = ProcessInfo.processInfo.environment
        try XCTSkipIf(env["LUNOKOD_COLUMN"] == nil, "wants the stage of tools/stage-column.py")
        XCUIDevice.shared.orientation = .landscapeLeft
        defer { XCUIDevice.shared.orientation = .portrait }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "ffffffff-4444-4222-8333-444444444444", "-tasksColumnAway", "NO"]
        app.launch()
        XCTAssertTrue(app.descendants(matching: .any)["composer.field"].firstMatch.waitForExistence(timeout: 20), "no composer")
        sleep(2)
        let w = app.windows.firstMatch
        let column = app.descendants(matching: .any)["tasks.column"].firstMatch
        for (i, x) in [-25, -30, 25, -300, -300, 700].enumerated() {
            let at = w.coordinate(withNormalizedOffset: .init(dx: 1, dy: 1)).withOffset(.init(dx: -6, dy: -6))
            at.press(forDuration: 0.3, thenDragTo: at.withOffset(.init(dx: CGFloat(x), dy: 0)), withVelocity: .slow, thenHoldForDuration: 0.3)
            sleep(2)
            shot(app, "window-\(i + 1)")
            print("window: \(w.frame.width) column \(column.exists ? "\(column.frame.width)" : "none")")
        }
        XCTAssertTrue(column.exists, "wide again, and no column")
    }

    private func shot(_ app: XCUIApplication, _ name: String) {
        guard let dir = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] else { return }
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
    }
}
