import XCTest

/// The tasks' screen: "3 tasks" by the chat's box opens it, it only lists them (new ones come from the chat), a task opens as a page.
/// TOWER_CHAT=<an idle chat with an answer and no tasks>; TOWER_SHOTS=<dir>.
final class Tasks: XCTestCase {
    static func shot(_ app: XCUIApplication, _ name: String) {
        guard let dir = ProcessInfo.processInfo.environment["TOWER_SHOTS"] else { return }
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("tasks-\(name).png"))
    }

    /// Adds tasks and opens the list. The app has no box for it (Claude files them), so it's started again
    /// with `-demoTasks`, which calls the server as the box did; it has to be launched with `-openChat`.
    static func add(_ app: XCUIApplication, _ texts: [String]) {
        let args = app.launchArguments
        app.launchArguments = args + ["-demoTasks", texts.joined(separator: "|")]
        app.launch()
        app.launchArguments = args
        open(app)
        for t in texts { XCTAssertTrue(app.staticTexts[t].waitForExistence(timeout: 10), "not in the list: \(t)") }
    }

    /// The list only shows tasks: nothing to type or dictate a new one into.
    static func noBox(_ app: XCUIApplication) {
        XCTAssertFalse(app.textFields["composer.field.tasks"].exists, "a box for a new task")
        XCTAssertFalse(app.textFields.allElementsBoundByIndex.contains { $0.isHittable }, "a box in the list")
        XCTAssertFalse(app.buttons["dictation.discard"].exists, "it listens by itself")
    }

    static func open(_ app: XCUIApplication) {
        guard !app.buttons["tasks.close"].exists else { return }
        let line = app.buttons["tasks.open"]
        XCTAssertTrue(line.waitForExistence(timeout: 20), "no tasks button")
        line.tap()
        XCTAssertTrue(app.buttons["tasks.close"].waitForExistence(timeout: 5), "the tasks didn't open")
    }

    static func close(_ app: XCUIApplication) {
        app.buttons["tasks.close"].tap()
        XCTAssertTrue(app.buttons["tasks.close"].waitForNonExistence(timeout: 5))
    }

    /// The project's switch: its tasks start by themselves, or are on hold.
    static func auto(_ app: XCUIApplication, _ on: Bool) {
        open(app)
        let sw = app.switches["tasks.auto"].firstMatch
        XCTAssertTrue(sw.waitForExistence(timeout: 5))
        for _ in 0..<20 where !sw.isEnabled { usleep(300_000) } // till the chat is loaded
        guard (sw.value as? String == "1") != on else { return }
        sw.coordinate(withNormalizedOffset: CGVector(dx: 1, dy: 0.5)).withOffset(CGVector(dx: -29, dy: 0)).tap() // the knob, also on the iPad
        sleep(1)
        XCTAssertEqual(sw.value as? String, on ? "1" : "0")
    }

    /// Starts the first task that waits: a swipe to the right, then Start.
    static func start(_ app: XCUIApplication) {
        let row = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        XCTAssertTrue(app.staticTexts["To start one yourself, swipe it right."].exists, "it can't start")
        row.swipeRight()
        app.buttons["Start"].firstMatch.tap()
    }

    /// Taps the one that can be seen: the chat behind the tasks has cards of the same tasks.
    static func tapSeen(_ q: XCUIElementQuery) {
        let seen = q.allElementsBoundByIndex.first { $0.isHittable }
        XCTAssertNotNil(seen, "nothing to tap")
        seen?.tap()
    }

    static func back(_ app: XCUIApplication) {
        app.navigationBars.buttons.firstMatch.tap()
        sleep(1)
    }

    func testTasks() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        Self.auto(app, false)
        let word = "pineapple\(Int.random(in: 100...999))"
        Self.noBox(app)
        Self.add(app, ["Fix the typo in the README", "Write the word \(word) to word.txt"])
        sleep(1)
        Self.shot(app, "list")
        Self.close(app)
        XCTAssertTrue(app.buttons["2 tasks"].waitForExistence(timeout: 10))
        app.buttons["tasks.open"].tap()

        app.staticTexts["Fix the typo in the README"].tap()
        let text = app.descendants(matching: .any)["task.text"].firstMatch
        XCTAssertTrue(text.waitForExistence(timeout: 5))
        sleep(1)
        Self.shot(app, "page")
        // More to it from the page's box.
        let more = app.textFields["composer.field.task"]
        XCTAssertTrue(more.exists, app.debugDescription)
        more.tap()
        app.typeText("in the second paragraph")
        app.buttons["composer.send.task"].tap()
        let both = NSPredicate(format: "label == %@", "Fix the typo in the README\n\nin the second paragraph")
        XCTAssertEqual(XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: both, object: text)], timeout: 10), .completed, text.label)
        // And by hand in the text.
        text.tap()
        sleep(1)
        app.typeText(", please")
        Self.shot(app, "edit")
        app.buttons["task.save"].tap()
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5), "not saved")
        Self.back(app)
        let first = app.staticTexts.containing(NSPredicate(format: "label BEGINSWITH %@", "Fix the typo in the README")).firstMatch
        let second = app.staticTexts["Write the word \(word) to word.txt"]
        XCTAssertTrue(first.waitForExistence(timeout: 5))

        second.press(forDuration: 0.8, thenDragTo: first, withVelocity: .slow, thenHoldForDuration: 0.5)
        sleep(2)
        Self.shot(app, "moved")
        XCTAssertLessThan(second.frame.minY, first.frame.minY, "it didn't move")

        first.tap()
        app.buttons["task.menu"].tap()
        app.buttons["Delete"].tap()
        XCTAssertTrue(first.waitForNonExistence(timeout: 5))
        Self.start(app)
        sleep(2)
        Self.shot(app, "started")
        XCTAssertTrue(app.staticTexts["Done · 1"].waitForExistence(timeout: 90), "it wasn't done")
        Self.close(app)
        XCTAssertTrue(app.buttons["chat.task"].waitForExistence(timeout: 5), "no card in the chat")
        sleep(1)
        Self.shot(app, "done")
    }

    /// A task's page dictates more to it.
    /// TOWER_CHAT=<an idle chat>, TOWER_WAV=<16 kHz mono wav, speech after 4 s of silence>; `simctl privacy <sim> grant microphone` first.
    func testDictates() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"], let wav = env["TOWER_WAV"] else { throw XCTSkip("TOWER_CHAT, TOWER_WAV not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat, "-demoDictateFile", wav]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        Self.auto(app, false) // or it starts, and the page's box talks to Claude
        Self.add(app, ["Fix the typo in the README"])
        app.staticTexts["Fix the typo in the README"].tap()
        let text = app.descendants(matching: .any)["task.text"].firstMatch
        XCTAssertTrue(text.waitForExistence(timeout: 5))
        sleep(1)
        let discard = app.buttons["dictation.discard"]
        XCTAssertFalse(discard.exists, "it listens by itself")
        let before = text.label.count
        app.buttons["composer.mic.task"].tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(9)
        Self.shot(app, "heard")
        app.buttons["composer.send.task"].tap()
        let longer = XCTNSPredicateExpectation(predicate: NSPredicate(format: "label.length > %d", before + 10), object: text)
        XCTAssertEqual(XCTWaiter.wait(for: [longer], timeout: 30), .completed, "nothing added: \(text.label)")
        sleep(1)
        Self.shot(app, "more")
    }

    /// A long task gets a title from DeepSeek; a tap shows its whole text. TOWER_CHAT=<a chat with a long task>.
    func testTitle() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let title = app.staticTexts["task.title"].firstMatch
        XCTAssertTrue(title.waitForExistence(timeout: 20), "no title")
        sleep(1)
        Self.shot(app, "title-list")
        Self.tapSeen(app.staticTexts.matching(identifier: "task.title"))
        XCTAssertTrue(app.descendants(matching: .any)["task.text"].firstMatch.waitForExistence(timeout: 5), "a tap didn't open it")
        sleep(1)
        Self.shot(app, "title-whole")
    }

    /// Work asked for in the chat becomes a task by itself; the chat answers while it's being done, and
    /// what's written in the task's session reaches it. TOWER_CHAT=<a git project's idle chat, tasks not on hold>.
    func testWorkInChat() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        let n = Int.random(in: 100...999), cards = app.buttons.matching(identifier: "chat.task").count
        field.tap()
        app.typeText("Make a file count\(n).txt: run a script that sleeps 25 seconds, then writes the number \(n) to it. Commit it")
        app.buttons["composer.send"].tap()
        XCTAssertTrue(app.buttons.matching(identifier: "chat.task").element(boundBy: cards).waitForExistence(timeout: 60), "no task")
        hideKeyboard(app)
        let running = app.staticTexts["In progress"]
        XCTAssertTrue(running.waitForExistence(timeout: 40), "it didn't start")
        sleep(1)
        Self.shot(app, "chat-running")
        app.buttons.matching(identifier: "chat.task").element(boundBy: cards).tap()
        XCTAssertTrue(app.buttons["task.session"].waitForExistence(timeout: 5))
        sleep(1)
        Self.shot(app, "page-running")
        app.buttons["task.session"].tap()
        let talk = app.textFields["composer.field.session"]
        XCTAssertTrue(talk.waitForExistence(timeout: 8))
        talk.tap()
        app.typeText("Write the word mango under the number too")
        app.buttons["composer.send.session"].tap()
        sleep(3)
        Self.shot(app, "session-running")
        Self.back(app)
        XCTAssertTrue(app.descendants(matching: .any)["task.commits"].waitForExistence(timeout: 120), "no commits")
        sleep(1)
        Self.shot(app, "page-done")
        Self.back(app) // opened from its card: the chat, not the list
        XCTAssertFalse(app.buttons["tasks.close"].exists, "the list instead of the chat")
        Self.shot(app, "chat-done")
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "mango")).firstMatch.exists)
    }

    private func hideKeyboard(_ app: XCUIApplication) {
        guard app.keyboards.firstMatch.exists else { return }
        app.navigationBars.firstMatch.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 1.2)).press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.4))) // not a tap: that opens a card
        sleep(1)
    }
}
