import XCTest

/// The tasks' screen by hand: a tap on the list puts its box's keyboard away; a task dragged in
/// "Not started" (record video for its look); a new task's page has Change instead of a box.
/// LUNOKOD_CHAT=<a chat with two new tasks>; LUNOKOD_SHOTS=<dir>.
final class TaskScreen: XCTestCase {
    /// A task's page shows its key (hgm-xxxxxx, backend/tasks.go). LUNOKOD_CHAT=<a chat with a task>.
    func testKey() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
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
        let key = app.buttons.matching(identifier: "task.key").firstMatch
        XCTAssertTrue(key.waitForExistence(timeout: 5))
        XCTAssertTrue(key.label.hasPrefix("hgm-") && key.label.count == 10, key.label)
        sleep(1)
        Tasks.shot(app, "key-page")
        // A tap copies it (`simctl pbpaste`), near its edge too, and moves nothing.
        let was = key.frame, text = app.descendants(matching: .any)["task.text"], place = text.frame
        key.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.95)).tap()
        Tasks.shot(app, "key-copied")
        XCTAssertEqual(text.frame.minY, place.minY, accuracy: 0.5) // the key's own frame takes in the label over it
        sleep(2)
        Tasks.shot(app, "key-copied-after")
        XCTAssertGreaterThanOrEqual(was.height, 43)
    }

    /// What's attached is a paperclip on the card, read aloud in words, and the IDs stay in one column.
    /// LUNOKOD_CHAT=<lunokod's chat of tools/stage-tasks.py>.
    func testAttached() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, "attached-chat")
        open.tap()
        let rows = app.descendants(matching: .any).matching(identifier: "task.row")
        XCTAssertTrue(rows.firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, "attached-list")
        let clip = rows.descendants(matching: .any).matching(identifier: "task.attached")
        XCTAssertEqual(Set(clip.allElementsBoundByIndex.map(\.label)), ["Attached: 2 pictures · notes.txt", "Attached: 1 picture"])
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "attached-done")
        // The finished ones have no grip: with a picture or without, the ID ends at the same place.
        let ends = ["hgm-m2xf7c", "hgm-c6hd2p"].map { key in
            rows.staticTexts.matching(NSPredicate(format: "label == %@", key)).firstMatch.frame.maxX
        }
        XCTAssertGreaterThan(ends[0], 0)
        XCTAssertEqual(ends[0], ends[1], accuracy: 1)
        Tasks.tapSeen(app.staticTexts.matching(identifier: "task.title").matching(NSPredicate(format: "label == %@", "Своё хранилище для задач")))
        XCTAssertTrue(app.staticTexts["1 picture"].waitForExistence(timeout: 5), "the page doesn't say it")
        sleep(1)
        Tasks.shot(app, "attached-page")
    }

    func testByHand() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        XCTAssertTrue(app.buttons["tasks.close"].waitForExistence(timeout: 5))
        sleep(1)
        Tasks.noBox(app)
        Tasks.shot(app, "no-box")

        let rows = app.descendants(matching: .any).matching(identifier: "task.row")
        XCTAssertGreaterThanOrEqual(rows.count, 2)
        let first = rows.element(boundBy: 0), second = rows.element(boundBy: 1)
        sleep(1)
        second.press(forDuration: 0.8, thenDragTo: first, withVelocity: .slow, thenHoldForDuration: 1.5)
        sleep(2)

        rows.element(boundBy: 0).tap()
        // A new one's text is only read here: no field, and a tap on it does nothing.
        XCTAssertTrue(app.buttons["task.change"].waitForExistence(timeout: 5))
        app.descendants(matching: .any)["task.text"].firstMatch.tap()
        XCTAssertFalse(app.keyboards.firstMatch.waitForExistence(timeout: 2), "the text is a field")
        XCTAssertFalse(app.textFields["composer.field.task"].exists)
        app.buttons["task.menu"].tap()
        sleep(1)
        Tasks.shot(app, "menu")
    }

    /// A task that needs the user: the question with its answers and how to answer.
    /// LUNOKOD_CHAT=<a chat whose one open task asks, with replies>, LUNOKOD_TAP=<the reply to press at the end>.
    func testQuestion() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        Tasks.open(app)
        let card = app.staticTexts["task.skipped"].firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 10))
        XCTAssertTrue(card.label.hasSuffix("?"), "the card doesn't show the question: \(card.label)")
        Tasks.shot(app, "question-card")
        // the chat behind the list may have the task's card too
        (app.staticTexts.matching(identifier: "task.skipped").allElementsBoundByIndex.first { $0.isHittable } ?? card).tap()
        let how = app.staticTexts["task.how"], reply = app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH 'reply.'")).firstMatch
        XCTAssertTrue(how.waitForExistence(timeout: 5))
        sleep(1)
        if !reply.isHittable || !how.isHittable { app.buttons["task.toQuestion"].firstMatch.tap(); sleep(1) }
        XCTAssertTrue(reply.isHittable && how.isHittable, "can't be got to")
        XCTAssertTrue(app.textFields["composer.field.task"].isHittable, "no box to answer in")
        Tasks.shot(app, "question")
        guard let tap = ProcessInfo.processInfo.environment["LUNOKOD_TAP"] else { return }
        app.buttons["reply.\(tap)"].firstMatch.tap()
        XCTAssertTrue(how.waitForNonExistence(timeout: 5), "the page stays")
    }

    /// With nothing in it the list says where tasks come from. LUNOKOD_CHAT=<a chat without tasks>, LUNOKOD_WORDS=<in the hint>.
    func testEmpty() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        Tasks.open(app)
        let hint = app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", env["LUNOKOD_WORDS"] ?? "Ask Claude")).firstMatch
        XCTAssertTrue(hint.waitForExistence(timeout: 10), "no hint")
        Tasks.noBox(app)
        Tasks.shot(app, "empty-" + chat.prefix(4))
    }

    /// A swipe to the right offers Start, on a task that waits. LUNOKOD_CHAT=<an idle chat with a new task>.
    func testSwipe() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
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

    /// A card in the chat opens its task, and Back or a swipe from the edge leads to the chat, not the list. LUNOKOD_CHAT=<a chat where Claude added one>.
    func testChatCard() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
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
    /// text, and says how it stands. LUNOKOD_CHAT=<a chat>, LUNOKOD_TASKS="<title>=<the card's words, or none>|...".
    func testPages() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"], let tasks = env["LUNOKOD_TASKS"] else { throw XCTSkip("LUNOKOD_CHAT, LUNOKOD_TASKS not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat] + (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        Tasks.allowNotifications(app)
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
                XCTAssertTrue(app.staticTexts["task.place"].firstMatch.label.contains(parts[1]), parts[0])
            }
            Tasks.shot(app, "pages-\(chat.prefix(1))\(i)-top")
            for _ in 0..<4 { app.swipeUp(velocity: .fast) }
            sleep(1)
            Tasks.shot(app, "pages-\(chat.prefix(1))\(i)-end")
            Tasks.back(app)
        }
    }

    /// The history's entries are whole; one of eight lines or more is folded to four, and a tap opens it.
    /// LUNOKOD_CHAT=<the chat of tools/stage-task-history.py>.
    func testHistory() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        let row = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, "history-list")
        row.tap()
        let steps = app.buttons["comments.steps"].firstMatch // only the last one shows till then
        XCTAssertTrue(steps.waitForExistence(timeout: 5))
        steps.tap()
        sleep(1)
        let all = app.buttons.matching(identifier: "comment.more"), more = all.element(boundBy: 2) // the longest
        XCTAssertTrue(more.waitForExistence(timeout: 5))
        XCTAssertEqual(all.count, 3, "those of eight lines and more are folded")
        sleep(1)
        Tasks.shot(app, "history-top")
        for _ in 0..<4 where !more.isHittable || more.frame.maxY > app.frame.height * 0.85 { app.swipeUp(velocity: .slow); sleep(1) } // not under the box
        let long = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'Long:'")).firstMatch
        let folded = long.frame.height
        Tasks.shot(app, "history-folded")
        more.tap()
        sleep(1)
        Tasks.shot(app, "history-open")
        XCTAssertGreaterThan(long.frame.height, folded * 1.4)
        for _ in 0..<4 where !more.isHittable || more.frame.maxY > app.frame.height * 0.85 { app.swipeUp(velocity: .slow); sleep(1) } // not under the box
        more.tap()
        sleep(1)
        XCTAssertEqual(long.frame.height, folded, accuracy: 1)
        Tasks.shot(app, "history-again")
        // The text itself opens it too.
        for _ in 0..<4 where !long.isHittable { app.swipeDown(velocity: .slow) }
        long.tap()
        sleep(1)
        XCTAssertGreaterThan(long.frame.height, folded * 1.4)
    }

    /// Every entry's text begins at the same place, the first of a day too, with the 24-hour clock and AM/PM.
    /// The chat of tools/stage-task-history.py $S days; LUNOKOD_RU=1.
    func testHistoryDays() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let ru = env["LUNOKOD_RU"] == "1"
        for clock in ["24", "12"] { // by the region: Germany's, America's
            let app = XCUIApplication()
            app.launchArguments = ["-openChat", chat, "-AppleLanguages", ru ? "(ru)" : "(en)", "-AppleLocale", (ru ? "ru_" : "en_") + (clock == "24" ? "DE" : "US")]
            app.launch()
            let open = app.buttons["tasks.open"]
            XCTAssertTrue(open.waitForExistence(timeout: 20))
            open.tap()
            let row = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
            XCTAssertTrue(row.waitForExistence(timeout: 5))
            sleep(1)
            row.tap()
            let texts = app.descendants(matching: .any).matching(identifier: "history.text")
            XCTAssertTrue(texts.firstMatch.waitForExistence(timeout: 5))
            sleep(1)
            let lefts = texts.allElementsBoundByIndex.map(\.frame.minX), days = app.descendants(matching: .any).matching(identifier: "comments.day")
            print("history: texts at \(lefts), days \(days.allElementsBoundByIndex.map(\.label))")
            XCTAssertGreaterThanOrEqual(lefts.count, 10)
            for x in lefts { XCTAssertEqual(x, lefts[0], accuracy: 1) } // a step's dot is a point smaller
            XCTAssertGreaterThanOrEqual(days.count, 3)
            Tasks.shot(app, "days-\(clock)-top")
            app.swipeUp(velocity: .slow)
            sleep(1)
            Tasks.shot(app, "days-\(clock)-below")
            app.terminate()
        }
    }

    /// A finished or blocked task's commits, and its conversation opened as a chat; LUNOKOD_WRITE sends
    /// a message there and waits for LUNOKOD_EXPECT in the answer. LUNOKOD_CHAT=<a chat>, LUNOKOD_TASK=<its title>.
    func testSession() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"], let task = env["LUNOKOD_TASK"] else { throw XCTSkip("LUNOKOD_CHAT, LUNOKOD_TASK not set") }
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
        let field = app.buttons["session.write"]
        XCTAssertTrue(field.waitForExistence(timeout: 8))
        sleep(2)
        Tasks.shot(app, "session-\(chat.prefix(1))")
        let other = app.staticTexts["Something else entirely"] // in the chat below, which is still there
        XCTAssertFalse(other.exists && other.isHittable, "the chat's other work shows")
        guard let words = env["LUNOKOD_WRITE"], let expect = env["LUNOKOD_EXPECT"] else { return }
        field.tap() // to the page: what's said to the agent is written there, and answered
        let box = app.textFields["composer.field.task"].firstMatch
        XCTAssertTrue(box.waitForExistence(timeout: 5))
        sleep(1)
        box.tap()
        app.typeText(words)
        app.buttons["composer.send.task"].tap()
        sleep(3)
        Tasks.shot(app, "session-live")
        let said = app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", expect)).firstMatch
        XCTAssertTrue(said.waitForExistence(timeout: 120), "no answer")
        sleep(1)
        Tasks.shot(app, "session-after")
    }
}
