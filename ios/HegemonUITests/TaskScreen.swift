import XCTest

/// The tasks' screen by hand: a tap on the list puts its box's keyboard away; a task dragged in
/// "Open" (record video for its look); a new task's page box adds with a plus, not Send.
/// TOWER_CHAT=<a chat with two new tasks>; TOWER_SHOTS=<dir>.
final class TaskScreen: XCTestCase {
    /// A task's page shows its key (hgm-xxxxxx, backend/tasks.go). TOWER_CHAT=<a chat with a task>.
    func testKey() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let row = app.descendants(matching: .any).matching(identifier: "task.row").element(boundBy: 0)
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        Tasks.shot(app, "key-list")
        row.tap()
        let key = app.staticTexts.matching(identifier: "task.key").firstMatch
        XCTAssertTrue(key.waitForExistence(timeout: 5))
        XCTAssertTrue(key.label.hasPrefix("hgm-") && key.label.count == 10, key.label)
        sleep(1)
        Tasks.shot(app, "key-page")
    }

    func testByHand() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let field = app.textFields["composer.field.tasks"]
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        field.tap()
        app.typeText("Half a thought")
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 3))
        sleep(1)
        Tasks.shot(app, "typing")
        // A tap on the title, away from the rows.
        app.staticTexts["Tasks"].tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForNonExistence(timeout: 3), "the keyboard stayed")
        // Again, put away by a drag on the list.
        field.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 3))
        let title = app.staticTexts["Tasks"].coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
        title.press(forDuration: 0.05, thenDragTo: title.withOffset(CGVector(dx: 0, dy: 250)))
        XCTAssertTrue(app.keyboards.firstMatch.waitForNonExistence(timeout: 3), "a drag didn't put it away")

        let rows = app.descendants(matching: .any).matching(identifier: "task.row")
        XCTAssertGreaterThanOrEqual(rows.count, 2)
        let first = rows.element(boundBy: 0), second = rows.element(boundBy: 1)
        sleep(1)
        second.press(forDuration: 0.8, thenDragTo: first, withVelocity: .slow, thenHoldForDuration: 1.5)
        sleep(2)

        rows.element(boundBy: 0).tap()
        let more = app.textFields["composer.field.task"]
        XCTAssertTrue(more.waitForExistence(timeout: 5))
        more.tap()
        app.typeText("one more thing")
        let add = app.buttons["composer.send.task"]
        XCTAssertEqual(add.label, "Add to the task")
        sleep(1)
        Tasks.shot(app, "add")
        // A tap off the field on the page puts the keyboard away too.
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.19)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForNonExistence(timeout: 3), "the page's keyboard stayed")
        Tasks.shot(app, "page-down")
        // Its text turns into a field on a tap; Cancel leaves it as it was.
        let text = app.staticTexts["task.text"]
        let was = text.label
        text.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 3), "the text didn't take focus")
        app.typeText("zzz")
        sleep(1)
        Tasks.shot(app, "edit")
        app.buttons["task.cancel"].tap()
        XCTAssertTrue(text.waitForExistence(timeout: 3))
        XCTAssertEqual(text.label, was)
        app.buttons["task.menu"].tap()
        sleep(1)
        Tasks.shot(app, "menu")
    }

    /// A swipe to the right offers Start, on a task that waits. TOWER_CHAT=<an idle chat with a new task>.
    func testSwipe() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let row = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        row.swipeRight(velocity: .slow)
        XCTAssertTrue(app.buttons["Start"].waitForExistence(timeout: 3), "no Start")
        Tasks.shot(app, "swipe")
    }

    /// A card in the chat opens its task, and Back or a swipe from the edge leads to the chat, not the list. TOWER_CHAT=<a chat where Claude added one>.
    func testChatCard() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let card = app.buttons["chat.task"].firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 20), "no card")
        sleep(2)
        Tasks.shot(app, "chat-card")
        card.tap()
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5), "a tap didn't open it")
        sleep(1)
        Tasks.shot(app, "chat-card-page")
        Tasks.back(app)
        inChat(app, card)
        Tasks.shot(app, "chat-card-back")
        card.tap()
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5), "it didn't open again")
        sleep(1)
        let edge = app.coordinate(withNormalizedOffset: CGVector(dx: 0.01, dy: 0.5))
        edge.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.7, dy: 0.5)))
        sleep(1)
        inChat(app, card)
        // The capsule still opens the list, and Back from a task there is the list.
        app.buttons["tasks.open"].tap()
        let row = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 5), "no list")
        row.tap()
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5))
        sleep(1)
        Tasks.back(app)
        XCTAssertTrue(app.buttons["tasks.close"].isHittable, "Back from the list's task isn't the list")
    }

    private func inChat(_ app: XCUIApplication, _ card: XCUIElement) {
        XCTAssertFalse(app.buttons["task.menu"].exists, "the page is still there")
        XCTAssertFalse(app.buttons["tasks.close"].exists, "the list instead of the chat")
        XCTAssertTrue(card.isHittable, "not in the chat")
    }

    /// The pages of tasks in different states, their top and end: the session's card is seen at once, however long the
    /// text, and says how it stands. TOWER_CHAT=<a chat>, TOWER_TASKS="<title>=<the card's words, or none>|...".
    func testPages() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"], let tasks = env["TOWER_TASKS"] else { throw XCTSkip("TOWER_CHAT, TOWER_TASKS not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        for (i, one) in tasks.split(separator: "|").enumerated() {
            let parts = one.split(separator: "=").map(String.init)
            XCTAssertTrue(app.staticTexts[parts[0]].firstMatch.waitForExistence(timeout: 5), parts[0])
            sleep(1)
            // The chat below may have its card too: the list's is the last one.
            let titles = app.staticTexts.matching(identifier: "task.title").matching(NSPredicate(format: "label == %@", parts[0]))
            if let t = titles.allElementsBoundByIndex.last, t.frame.maxY > app.frame.height * 0.8 { app.swipeUp(); sleep(1) } // under the box
            Tasks.tapSeen(titles)
            XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5))
            sleep(1)
            let session = app.buttons["task.session"]
            if parts[1] == "none" {
                XCTAssertFalse(session.exists, "a session before it began")
            } else {
                XCTAssertTrue(session.isHittable, "the session isn't seen at once: " + parts[0])
                XCTAssertTrue(session.label.contains(parts[1]), session.label)
            }
            Tasks.shot(app, "pages-\(chat.prefix(1))\(i)-top")
            for _ in 0..<4 { app.swipeUp(velocity: .fast) }
            sleep(1)
            Tasks.shot(app, "pages-\(chat.prefix(1))\(i)-end")
            Tasks.back(app)
        }
    }

    /// A finished or blocked task's commits, and its conversation opened as a chat; TOWER_WRITE sends
    /// a message there and waits for TOWER_EXPECT in the answer. TOWER_CHAT=<a chat>, TOWER_TASK=<its title>.
    func testSession() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"], let task = env["TOWER_TASK"] else { throw XCTSkip("TOWER_CHAT, TOWER_TASK not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let title = app.staticTexts[task].firstMatch
        XCTAssertTrue(title.waitForExistence(timeout: 5))
        sleep(1)
        Tasks.tapSeen(app.staticTexts.matching(NSPredicate(format: "label == %@", task)))
        let row = app.buttons["task.session"]
        XCTAssertTrue(row.waitForExistence(timeout: 5), "no Session")
        XCTAssertTrue(app.descendants(matching: .any)["task.commits"].exists, "no commits")
        sleep(1)
        Tasks.shot(app, "page-\(chat.prefix(1))")
        row.tap()
        let field = app.textFields["composer.field.session"]
        XCTAssertTrue(field.waitForExistence(timeout: 8))
        sleep(2)
        Tasks.shot(app, "session-\(chat.prefix(1))")
        let other = app.staticTexts["Something else entirely"] // in the chat below, which is still there
        XCTAssertFalse(other.exists && other.isHittable, "the chat's other work shows")
        guard let words = env["TOWER_WRITE"], let expect = env["TOWER_EXPECT"] else { return }
        field.tap()
        app.typeText(words)
        app.buttons["composer.send.session"].tap()
        sleep(3)
        Tasks.shot(app, "session-live")
        let said = app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", expect)).firstMatch
        XCTAssertTrue(said.waitForExistence(timeout: 120), "no answer")
        sleep(1)
        Tasks.shot(app, "session-after")
    }
}
