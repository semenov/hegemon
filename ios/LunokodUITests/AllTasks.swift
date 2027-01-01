import XCTest

/// The Today block at the top of the list: its counts open every project's tasks at their section, its
/// lines a task's page; there a project's name opens that project's tasks.
/// Needs a scratch server with tasks in a few chats (tools/stage-tasks.py), a finished one among them. LUNOKOD_SHOTS=<dir>.
final class AllTasks: XCTestCase {
    func testAll() throws {
        let app = XCUIApplication()
        app.launch()
        Tasks.allowNotifications(app)
        let need = app.buttons["today.Needs you"]
        XCTAssertTrue(need.waitForExistence(timeout: 20), "no Today")
        sleep(2)
        Tasks.shot(app, "today")
        let page = app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN %@", ["task.text", "task.words"])).firstMatch
        app.buttons["home.entry"].firstMatch.tap() // what waits is in the inbox's block (hgm-bhm8v2)
        XCTAssertTrue(page.waitForExistence(timeout: 15), "not on the task's page")
        Tasks.back(app)

        XCTAssertTrue(app.buttons["today.Not started"].waitForExistence(timeout: 5))
        app.buttons["today.Not started"].tap()
        let next = app.descendants(matching: .any)["all.section.Not started"].firstMatch
        XCTAssertTrue(next.waitForExistence(timeout: 5), app.debugDescription)
        sleep(1)
        Tasks.shot(app, "all")
        let bar = app.textFields["all.query"].frame
        // Opened at Open: it's under the search box, or as near to it as the list goes, on a screen that holds the rest (or all) of it.
        // Then the list is at its end: a drag up moves nothing.
        let at = next.frame.minY, near = at - bar.maxY < 60
        print("all: Open \(at - bar.maxY) under the search box, the window \(app.windows.firstMatch.frame.height)")
        XCTAssertTrue(next.isHittable, "Open isn't in sight")
        if !near {
            let w = app.windows.firstMatch
            w.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.7)).press(forDuration: 0.05, thenDragTo: w.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.4)))
            sleep(1)
            XCTAssertEqual(next.frame.minY, at, accuracy: 2, "not opened at Open: the list goes on")
        }
        // Not the first: opened at Open, a card that needs the user is under the title bar.
        let under = app.buttons.matching(identifier: "all.task").allElementsBoundByIndex.first { $0.frame.minY > next.frame.maxY }
        try XCTUnwrap(under, "no card under Open").tap()
        XCTAssertTrue(page.waitForExistence(timeout: 15), "not on the task's page")
        Tasks.back(app)
        XCTAssertTrue(next.waitForExistence(timeout: 5), "not back on all the tasks")
        app.buttons["all.project"].firstMatch.tap()
        XCTAssertTrue(app.switches["tasks.auto"].waitForExistence(timeout: 15), "not the project's tasks")
        sleep(1)
        Tasks.shot(app, "project")
        // A task's own switch.
        app.descendants(matching: .any).matching(identifier: "task.row").firstMatch.tap()
        let sw = app.switches["task.auto"].firstMatch
        XCTAssertTrue(sw.waitForExistence(timeout: 5), "no switch")
        let was = sw.value as? String
        sleep(1)
        Tasks.shot(app, "page-auto")
        sw.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(2)
        XCTAssertNotEqual(sw.value as? String, was)
        Tasks.shot(app, "page-switch")
        sw.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(1)
        XCTAssertEqual(sw.value as? String, was)
    }

    /// A new task from here: the project picked, the words, it's followed till the agent has made the task; then one that ends in words alone.
    /// The server with claude-mock.py as `claude`, and tools/stage-new-task.py after stage-tasks.py. LUNOKOD_RU=1: in Russian.
    func testNew() throws {
        let app = XCUIApplication()
        if ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        Tasks.allowNotifications(app)
        XCTAssertTrue(app.buttons["today.all"].waitForExistence(timeout: 20), "no block")
        app.buttons["today.all"].tap()
        let new = app.buttons["all.new"], field = app.descendants(matching: .any)["composer.field.newtask"].firstMatch
        XCTAssertTrue(new.waitForExistence(timeout: 5), "no way to add one")
        sleep(1)
        Tasks.shot(app, "new-button")
        new.tap()
        XCTAssertTrue(field.waitForExistence(timeout: 5), "no field")
        app.buttons["newtask.project.meds"].tap()
        XCTAssertTrue(app.buttons["newtask.project.meds"].isSelected)
        sleep(1)
        Tasks.shot(app, "new-sheet")
        field.tap()
        field.typeText("Починить забор")
        sleep(1)
        Tasks.shot(app, "new-typed")
        app.buttons["composer.send.newtask"].firstMatch.tap()
        let asked = app.descendants(matching: .any)["all.asked"].firstMatch
        XCTAssertTrue(asked.waitForExistence(timeout: 10), "it isn't followed")
        XCTAssertFalse(field.exists, "the panel stays")
        sleep(1)
        Tasks.shot(app, "new-asked")
        let made = app.buttons.matching(identifier: "all.task").matching(NSPredicate(format: "label CONTAINS %@", "Забор у дома")).firstMatch
        XCTAssertTrue(made.waitForExistence(timeout: 20), "no task")
        XCTAssertTrue(asked.waitForNonExistence(timeout: 3), "still followed")
        Tasks.shot(app, "new-made")

        new.tap() // the same project is first now
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        XCTAssertTrue(app.buttons["newtask.project.meds"].isSelected, "the last one isn't kept")
        app.buttons["newtask.project.lunokod"].tap()
        field.tap()
        field.typeText("What is here?")
        app.buttons["composer.send.newtask"].firstMatch.tap()
        XCTAssertTrue(app.buttons["all.asked.drop"].waitForExistence(timeout: 20), "it isn't said that the agent only answered")
        sleep(1)
        Tasks.shot(app, "new-answered")
        asked.tap()
        XCTAssertTrue(app.descendants(matching: .any)["composer.field"].firstMatch.waitForExistence(timeout: 10), "not in the chat")
        sleep(1)
        Tasks.shot(app, "new-chat")
    }

    /// The block's Done, the card over the done ones and the history say the same number (the day starts at 5:00);
    /// the title opens all the tasks, the line of done ones the history at once. LUNOKOD_RU=1: in Russian.
    func testDone() throws {
        let app = XCUIApplication()
        let ru = ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil, name = ru ? "ru-" : ""
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        Tasks.allowNotifications(app)
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"] // a new simulator asks of notifications
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        let done = app.buttons["today.Done"], card = app.buttons["all.history"]
        XCTAssertTrue(done.waitForExistence(timeout: 20), "no block")
        sleep(3)
        Tasks.shot(app, name + "block")
        let n = try XCTUnwrap(done.label.split(separator: " ").last.map(String.init))
        app.buttons["today.all"].tap()
        XCTAssertTrue(app.textFields["all.query"].waitForExistence(timeout: 5), "no search over the tasks")
        sleep(1)
        Tasks.shot(app, name + "tasks")
        for _ in 0..<12 where !(card.exists && card.isHittable) { app.swipeUp() }
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, name + "tasks-done")
        XCTAssertTrue(card.label.contains(": \(n)."), card.label)
        XCTAssertLessThanOrEqual(app.buttons.matching(identifier: "all.task").matching(NSPredicate(format: "label CONTAINS %@", ru ? "Готов" : "Done")).count, 5)
        app.buttons["all.earlier"].tap()
        XCTAssertEqual(app.staticTexts["done.count"].waitForExistence(timeout: 10) ? app.staticTexts["done.count"].label : "", n)
    }

    /// The search over all the tasks: open ones, those going on and done long ago, by the whole text too; a found one opens and
    /// Back is on the search; cleared, the screen is as it was. Wants stage-days.py's hundreds of days.
    func testSearch() throws {
        let app = XCUIApplication()
        app.launch()
        Tasks.allowNotifications(app)
        XCTAssertTrue(app.buttons["today.all"].waitForExistence(timeout: 20), "no block")
        sleep(2)
        app.buttons["today.all"].tap()
        let query = app.textFields["all.query"], found = app.buttons.matching(identifier: "found.task")
        XCTAssertTrue(query.waitForExistence(timeout: 5))
        query.tap()
        query.typeText("часах")
        XCTAssertTrue(app.staticTexts["found.section.Done"].waitForExistence(timeout: 8), "no done ones")
        XCTAssertTrue(app.staticTexts["found.section.Needs you"].exists, "none that needs the user")
        sleep(1)
        Tasks.shot(app, "found")
        found.firstMatch.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.2)).tap()
        let page = app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN %@", ["task.text", "task.words"])).firstMatch
        XCTAssertTrue(page.waitForExistence(timeout: 15), "not on the task's page")
        Tasks.back(app)
        XCTAssertTrue(found.firstMatch.waitForExistence(timeout: 5), "not back on the search")
        XCTAssertEqual(query.value as? String, "часах")
        for _ in 0..<12 { app.swipeUp(velocity: 5000) } // older pages come
        sleep(1)
        Tasks.shot(app, "found-far")
        XCTAssertTrue(found.firstMatch.exists)
        app.buttons["all.clear"].tap()
        query.tap()
        query.typeText("осьминог") // deep in reports
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "identifier == 'task.detail' AND label CONTAINS 'осьминог'")).firstMatch.waitForExistence(timeout: 8))
        app.buttons["all.clear"].tap()
        query.tap()
        query.typeText("qqqq")
        XCTAssertTrue(app.descendants(matching: .any)["found.empty"].waitForExistence(timeout: 8))
        Tasks.shot(app, "found-nothing")
        app.buttons["all.clear"].tap()
        XCTAssertTrue(app.descendants(matching: .any)["all.section.Not started"].firstMatch.waitForExistence(timeout: 5), "the tasks aren't back")
    }
}
