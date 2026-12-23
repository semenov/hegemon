import XCTest

/// Puts two messages aside as tasks ("+ Task" above the composer), edits one, moves the other above it,
/// deletes one and starts the last. TOWER_CHAT=<an idle chat with an answer and no tasks>; TOWER_SHOTS=<dir>.
final class Tasks: XCTestCase {
    /// "+ Task" listens at once, unless the keyboard is up; a tap on the box brings the keyboard.
    private func typeInstead(_ app: XCUIApplication) {
        let box = app.descendants(matching: .any)["dictation.text"].firstMatch
        if box.waitForExistence(timeout: 2) { box.tap() } else { app.textFields.firstMatch.tap() }
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5), "no keyboard")
    }

    /// "+ Task" starts the dictation: off again or a tap on the box ends it, Send adds what was said, and a
    /// typed text isn't talked over. TOWER_CHAT=<an idle chat>, TOWER_WAV=<16 kHz mono wav, speech after 4 s of silence>;
    /// `simctl privacy <sim> grant microphone` first.
    func testDictates() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"], let wav = env["TOWER_WAV"] else { throw XCTSkip("TOWER_CHAT, TOWER_WAV not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat, "-demoDictateFile", wav]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        func shot(_ name: String) {
            guard let dir = env["TOWER_SHOTS"] else { return }
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("task-mic-\(name).png"))
        }
        let field = app.textFields.firstMatch, new = app.buttons["tasks.new"]
        let discard = app.buttons["dictation.discard"], send = app.buttons["composer.send"]
        XCTAssertTrue(new.waitForExistence(timeout: 20))
        sleep(2)

        new.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 3), "it doesn't listen")
        new.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 3), "off, it still listens")
        XCTAssertFalse(new.isSelected)

        new.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 3))
        sleep(1)
        shot("listening")
        typeInstead(app)
        XCTAssertFalse(discard.exists)
        XCTAssertTrue(new.isSelected, "typing, it's no task any more")
        sleep(1)
        shot("typing")
        app.typeText("Typed")
        new.tap()
        new.tap()
        sleep(1)
        XCTAssertFalse(discard.exists, "it talks over a typed text")
        XCTAssertEqual(field.value as? String, "Typed")
        for _ in 0..<5 { app.typeText(XCUIKeyboardKey.delete.rawValue) }
        new.tap()
        app.swipeDown(velocity: .fast)
        XCTAssertTrue(app.keyboards.firstMatch.waitForNonExistence(timeout: 5))

        new.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 3))
        sleep(9)
        shot("heard")
        send.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 10), "no task")
        XCTAssertFalse(new.isSelected)
        sleep(1)
        shot("added")
    }

    func testTasks() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        func shot(_ name: String) {
            guard let dir = env["TOWER_SHOTS"] else { return }
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("tasks-\(name).png"))
        }
        let field = app.textFields.firstMatch
        let new = app.buttons["tasks.new"]
        func add(_ text: String) {
            XCTAssertTrue(field.waitForExistence(timeout: 20))
            XCTAssertTrue(new.waitForExistence(timeout: 10), "no + Task")
            new.tap()
            typeInstead(app)
            app.typeText(text)
            let send = app.buttons["composer.send"]
            XCTAssertTrue(send.waitForExistence(timeout: 5), app.debugDescription)
            send.tap()
            XCTAssertFalse(new.isSelected, "the next message would be a task too")
        }
        // "+ Task" is there while Claude works.
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        field.tap()
        app.typeText("Run the command: sleep 12")
        app.buttons["composer.send"].tap()
        // Its own words each run: the chat keeps the last run's message.
        let word = "pineapple\(Int.random(in: 100...999))"
        add("Fix the typo in the README")
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 10), "no line above the composer")
        sleep(1)
        shot("line")
        add("Say only the word \(word)")
        XCTAssertTrue(app.buttons["Tasks · 2"].waitForExistence(timeout: 10))
        open.tap()
        XCTAssertTrue(app.buttons["task.start"].firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        shot("list")

        app.staticTexts["Fix the typo in the README"].tap()
        let text = app.descendants(matching: .any)["task.text"].firstMatch
        XCTAssertTrue(text.waitForExistence(timeout: 5))
        sleep(1)
        shot("details")
        text.coordinate(withNormalizedOffset: CGVector(dx: 0.95, dy: 0.5)).tap()
        sleep(1)
        app.typeText(", please")
        shot("edit")
        app.buttons["task.save"].tap()
        XCTAssertTrue(app.buttons["task.begin"].waitForExistence(timeout: 5), "not saved")
        app.swipeDown(velocity: .fast)
        XCTAssertTrue(app.staticTexts["Fix the typo in the README, please"].waitForExistence(timeout: 5))

        sleep(1)
        let first = app.staticTexts["Fix the typo in the README, please"], second = app.staticTexts["Say only the word \(word)"]
        second.press(forDuration: 0.8, thenDragTo: first, withVelocity: .slow, thenHoldForDuration: 0.5)
        sleep(2)
        shot("moved")
        XCTAssertLessThan(second.frame.minY, first.frame.minY, "it didn't move")

        first.tap()
        app.buttons["task.delete"].tap()
        XCTAssertTrue(first.waitForNonExistence(timeout: 5))
        let ready = XCTNSPredicateExpectation(predicate: NSPredicate(format: "isEnabled == true"), object: app.buttons["task.start"].firstMatch)
        XCTAssertEqual(XCTWaiter.wait(for: [ready], timeout: 60), .completed)
        // Claude decides where: this has nothing to do with the conversation, so either will do.
        app.buttons["task.start"].firstMatch.tap()
        sleep(2)
        shot("starting")
        XCTAssertTrue(open.waitForNonExistence(timeout: 120), "the task didn't start")
        XCTAssertTrue(app.staticTexts["From tasks"].waitForExistence(timeout: 10))
        sleep(8)
        shot("started")
    }

    /// A task that leans on the conversation stays in it, another moves: Claude decides that itself.
    /// TOWER_CHAT=<an idle chat with no tasks>.
    func testDecides() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let field = app.textFields.firstMatch, send = app.buttons["composer.send"], new = app.buttons["tasks.new"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        let n = Int.random(in: 1000...9999)
        field.tap()
        app.typeText("The number for now is \(n). Answer only: noted, and don't save it anywhere")
        send.tap()
        sleep(1)
        new.tap()
        typeInstead(app)
        app.typeText("Add 1 to that number and say only the sum")
        send.tap()
        app.buttons["tasks.open"].tap()
        let start = app.buttons["task.start"].firstMatch
        XCTAssertTrue(start.waitForExistence(timeout: 5))
        let ready = XCTNSPredicateExpectation(predicate: NSPredicate(format: "isEnabled == true"), object: start)
        XCTAssertEqual(XCTWaiter.wait(for: [ready], timeout: 60), .completed)
        start.tap()
        let sum = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", "\(n + 1)", "\(n + 1)")).firstMatch
        XCTAssertTrue(sum.waitForExistence(timeout: 60), "no sum")
        // Its first message is still on the screen: no new session came between.
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "for now is \(n)")).firstMatch.exists)

        // A bigger one about something else moves to a new session, by itself.
        new.tap()
        typeInstead(app)
        app.typeText("Write moon.py: the moon's phase for a given date, no libraries, and a few tests in test_moon.py")
        send.tap()
        app.buttons["tasks.open"].tap()
        XCTAssertTrue(start.waitForExistence(timeout: 5))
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
        func shot(_ name: String) {
            guard let dir = env["TOWER_SHOTS"] else { return }
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("title-\(name).png"))
        }
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let title = app.staticTexts["task.title"].firstMatch
        XCTAssertTrue(title.waitForExistence(timeout: 20), "no title")
        sleep(1)
        shot("list")
        title.tap()
        XCTAssertTrue(app.descendants(matching: .any)["task.text"].firstMatch.waitForExistence(timeout: 5), "a tap didn't open it")
        sleep(1)
        shot("whole")
    }

    /// A tap on Send still sends; a task added while Claude works waits, and can't start until
    /// it's done. The task stays in the list.
    func testWhileWorking() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let field = app.textFields.firstMatch, send = app.buttons["composer.send"], open = app.buttons["tasks.open"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        field.tap()
        app.typeText("Run the command: sleep 25")
        send.tap()
        XCTAssertTrue(app.staticTexts["Run the command: sleep 25"].waitForExistence(timeout: 5), "a tap didn't send")
        let new = app.buttons["tasks.new"]
        XCTAssertTrue(new.waitForExistence(timeout: 5), "no + Task while Claude works")
        sleep(1)
        new.tap()
        typeInstead(app)
        XCTAssertEqual(field.placeholderValue, "New task")
        app.typeText("Something else")
        // Off and on again: the text and the keyboard stay.
        new.tap()
        XCTAssertFalse(new.isSelected)
        sleep(1)
        new.tap()
        XCTAssertTrue(new.isSelected)
        XCTAssertEqual(field.value as? String, "Something else")
        XCTAssertTrue(app.keyboards.firstMatch.exists, "the keyboard went away")
        sleep(1)
        send.tap()
        XCTAssertTrue(open.waitForExistence(timeout: 10))
        XCTAssertFalse(app.staticTexts["Something else"].exists, "it went to the chat")
        open.tap()
        let start = app.buttons["task.start"].firstMatch
        XCTAssertTrue(start.waitForExistence(timeout: 5))
        XCTAssertFalse(start.isEnabled, "it can start while Claude works")
        sleep(1)
        if let dir = env["TOWER_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("busy.png"))
        }
        let ready = XCTNSPredicateExpectation(predicate: NSPredicate(format: "isEnabled == true"), object: start)
        XCTAssertEqual(XCTWaiter.wait(for: [ready], timeout: 60), .completed)
    }
}
