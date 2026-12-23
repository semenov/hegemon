import XCTest

/// Puts two messages aside as tasks ("+ Task" above the composer), edits one, moves the other above it,
/// deletes one and starts the last. TOWER_CHAT=<an idle chat with an answer and no tasks>; TOWER_SHOTS=<dir>.
final class Tasks: XCTestCase {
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
            field.tap()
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

        app.buttons["task.more"].firstMatch.tap()
        app.buttons["Edit"].tap()
        let text = app.descendants(matching: .any)["task.text"].firstMatch
        XCTAssertTrue(text.waitForExistence(timeout: 5))
        sleep(1)
        app.typeText(", please")
        shot("edit")
        app.buttons["task.save"].tap()
        XCTAssertTrue(app.staticTexts["Fix the typo in the README, please"].waitForExistence(timeout: 5))

        sleep(1)
        let first = app.staticTexts["Fix the typo in the README, please"], second = app.staticTexts["Say only the word \(word)"]
        second.press(forDuration: 0.8, thenDragTo: first, withVelocity: .slow, thenHoldForDuration: 0.5)
        sleep(2)
        shot("moved")
        XCTAssertLessThan(second.frame.minY, first.frame.minY, "it didn't move")

        app.buttons.matching(identifier: "task.more").element(boundBy: 1).tap()
        app.buttons["Delete"].firstMatch.tap()
        XCTAssertTrue(first.waitForNonExistence(timeout: 5))
        let ready = XCTNSPredicateExpectation(predicate: NSPredicate(format: "isEnabled == true"), object: app.buttons["task.start"].firstMatch)
        XCTAssertEqual(XCTWaiter.wait(for: [ready], timeout: 60), .completed)
        // Start asks where: TOWER_HERE=1 goes on in this conversation.
        app.buttons["task.start"].firstMatch.tap()
        let here = env["TOWER_HERE"] != nil
        let choice = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", here ? "Continue here" : "New session")).firstMatch
        XCTAssertTrue(choice.waitForExistence(timeout: 5), app.debugDescription)
        sleep(1)
        shot("choice")
        choice.tap()
        sleep(2)
        shot("starting")
        XCTAssertTrue(open.waitForNonExistence(timeout: 120), "the task didn't start")
        XCTAssertTrue(app.staticTexts["From tasks"].waitForExistence(timeout: 10))
        sleep(8)
        shot("started")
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
        let row = app.descendants(matching: .any)["task.row"].firstMatch
        let height = row.frame.height
        title.tap()
        sleep(1)
        shot("whole")
        XCTAssertGreaterThan(row.frame.height, height + 10, "a tap didn't show the whole text")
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
        XCTAssertEqual(field.placeholderValue, "New task")
        sleep(1)
        field.tap()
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
