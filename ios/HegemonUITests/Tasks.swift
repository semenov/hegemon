import XCTest

/// The tasks' screen: "+ Task" opens it, its own box adds one (typed or dictated), a task opens as a page.
/// TOWER_CHAT=<an idle chat with an answer and no tasks>; TOWER_SHOTS=<dir>.
final class Tasks: XCTestCase {
    static func shot(_ app: XCUIApplication, _ name: String) {
        guard let dir = ProcessInfo.processInfo.environment["TOWER_SHOTS"] else { return }
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("tasks-\(name).png"))
    }

    /// Opens the tasks if they aren't open, and adds one by typing.
    static func add(_ app: XCUIApplication, _ text: String) {
        open(app)
        let field = app.textFields["composer.field.tasks"]
        XCTAssertTrue(field.waitForExistence(timeout: 5), app.debugDescription)
        field.tap()
        app.typeText(text)
        app.buttons["composer.send.tasks"].tap()
        XCTAssertTrue(app.staticTexts[text].waitForExistence(timeout: 10), "not in the list: \(text)")
    }

    static func open(_ app: XCUIApplication) {
        guard !app.buttons["tasks.close"].exists else { return }
        let new = app.buttons["tasks.new"]
        XCTAssertTrue(new.waitForExistence(timeout: 20), "no + Task")
        new.tap()
        XCTAssertTrue(app.buttons["tasks.close"].waitForExistence(timeout: 5), "the tasks didn't open")
    }

    static func close(_ app: XCUIApplication) {
        app.buttons["tasks.close"].tap()
        XCTAssertTrue(app.buttons["tasks.close"].waitForNonExistence(timeout: 5))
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
        field.tap()
        app.typeText("Run the command: sleep 12")
        app.buttons["composer.send"].tap()
        let word = "pineapple\(Int.random(in: 100...999))"
        Self.add(app, "Fix the typo in the README")
        XCTAssertFalse(app.buttons["dictation.discard"].exists, "it listens by itself")
        Self.add(app, "Say only the word \(word)")
        sleep(1)
        Self.shot(app, "list")
        Self.close(app)
        XCTAssertTrue(app.buttons["Tasks · 2"].waitForExistence(timeout: 10))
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
        let both = NSPredicate(format: "value == %@", "Fix the typo in the README\n\nin the second paragraph")
        XCTAssertEqual(XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: both, object: text)], timeout: 10), .completed, "\(text.value ?? "")")
        // And by hand in the text.
        text.coordinate(withNormalizedOffset: CGVector(dx: 0.95, dy: 0.9)).tap()
        sleep(1)
        app.typeText(", please")
        Self.shot(app, "edit")
        app.buttons["task.save"].tap()
        XCTAssertTrue(app.buttons["task.begin"].waitForExistence(timeout: 5), "not saved")
        Self.back(app)
        let first = app.staticTexts.containing(NSPredicate(format: "label BEGINSWITH %@", "Fix the typo in the README")).firstMatch
        let second = app.staticTexts["Say only the word \(word)"]
        XCTAssertTrue(first.waitForExistence(timeout: 5))

        second.press(forDuration: 0.8, thenDragTo: first, withVelocity: .slow, thenHoldForDuration: 0.5)
        sleep(2)
        Self.shot(app, "moved")
        XCTAssertLessThan(second.frame.minY, first.frame.minY, "it didn't move")

        first.tap()
        app.buttons["task.delete"].tap()
        XCTAssertTrue(first.waitForNonExistence(timeout: 5))
        let start = app.buttons["task.start"].firstMatch
        let ready = XCTNSPredicateExpectation(predicate: NSPredicate(format: "isEnabled == true"), object: start)
        XCTAssertEqual(XCTWaiter.wait(for: [ready], timeout: 60), .completed)
        start.tap()
        sleep(2)
        XCTAssertTrue(app.buttons["tasks.close"].waitForNonExistence(timeout: 120), "the task didn't start")
        XCTAssertTrue(app.staticTexts["From tasks"].waitForExistence(timeout: 10))
        sleep(8)
        Self.shot(app, "started")
    }

    /// The tasks' box dictates a task, and a task's page dictates more to it.
    /// TOWER_CHAT=<an idle chat>, TOWER_WAV=<16 kHz mono wav, speech after 4 s of silence>; `simctl privacy <sim> grant microphone` first.
    func testDictates() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"], let wav = env["TOWER_WAV"] else { throw XCTSkip("TOWER_CHAT, TOWER_WAV not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat, "-demoDictateFile", wav]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        Self.open(app)
        sleep(1)
        Self.shot(app, "open")
        let discard = app.buttons["dictation.discard"]
        XCTAssertFalse(discard.exists, "it listens by itself")
        app.buttons["composer.mic.tasks"].tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(9)
        Self.shot(app, "heard")
        app.buttons["composer.send.tasks"].tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        let row = app.staticTexts.containing(NSPredicate(format: "label CONTAINS[c] %@", "опечатк")).firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 15), "no dictated task")
        sleep(1)
        Self.shot(app, "added")

        row.tap()
        let text = app.descendants(matching: .any)["task.text"].firstMatch
        XCTAssertTrue(text.waitForExistence(timeout: 5))
        let before = (text.value as? String ?? "").count
        app.buttons["composer.mic.task"].tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(9)
        app.buttons["composer.send.task"].tap()
        let longer = XCTNSPredicateExpectation(predicate: NSPredicate(format: "value.length > %d", before + 20), object: text)
        XCTAssertEqual(XCTWaiter.wait(for: [longer], timeout: 30), .completed, "nothing added: \(text.value ?? "")")
        sleep(1)
        Self.shot(app, "more")
    }

    /// A task that leans on the conversation stays in it, another moves: Claude decides that itself.
    /// TOWER_CHAT=<an idle chat with no tasks>.
    func testDecides() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let field = app.textFields["composer.field"], send = app.buttons["composer.send"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        let n = Int.random(in: 1000...9999)
        field.tap()
        app.typeText("The number for now is \(n). Answer only: noted, and don't save it anywhere")
        send.tap()
        sleep(1)
        Self.add(app, "Add 1 to that number and say only the sum")
        let start = app.buttons["task.start"].firstMatch
        XCTAssertEqual(XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: NSPredicate(format: "isEnabled == true"), object: start)], timeout: 60), .completed)
        start.tap()
        let sum = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", "\(n + 1)", "\(n + 1)")).firstMatch
        XCTAssertTrue(sum.waitForExistence(timeout: 60), "no sum")
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "for now is \(n)")).firstMatch.exists)

        Self.add(app, "Write moon.py: the moon's phase for a given date, no libraries, and a few tests in test_moon.py")
        XCTAssertEqual(XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: NSPredicate(format: "isEnabled == true"), object: start)], timeout: 60), .completed)
        start.tap()
        let old = app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "for now is \(n)")).firstMatch
        XCTAssertTrue(old.waitForNonExistence(timeout: 90), "it stayed in this conversation")
        XCTAssertTrue(app.staticTexts["From tasks"].waitForExistence(timeout: 20))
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
        title.tap()
        XCTAssertTrue(app.descendants(matching: .any)["task.text"].firstMatch.waitForExistence(timeout: 5), "a tap didn't open it")
        sleep(1)
        Self.shot(app, "title-whole")
    }

    /// A task added while Claude works waits, and can't start until it's done.
    func testWhileWorking() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let field = app.textFields["composer.field"], send = app.buttons["composer.send"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        field.tap()
        app.typeText("Run the command: sleep 25")
        send.tap()
        XCTAssertTrue(app.staticTexts["Run the command: sleep 25"].waitForExistence(timeout: 5), "a tap didn't send")
        Self.add(app, "Something else")
        let start = app.buttons["task.start"].firstMatch
        XCTAssertTrue(start.waitForExistence(timeout: 5))
        XCTAssertFalse(start.isEnabled, "it can start while Claude works")
        Self.shot(app, "busy")
        Self.close(app)
        XCTAssertFalse(app.staticTexts["Something else"].exists, "it went to the chat")
        app.buttons["tasks.open"].tap()
        let ready = XCTNSPredicateExpectation(predicate: NSPredicate(format: "isEnabled == true"), object: start)
        XCTAssertEqual(XCTWaiter.wait(for: [ready], timeout: 60), .completed)
    }
}
