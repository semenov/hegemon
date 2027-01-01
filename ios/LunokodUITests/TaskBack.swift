import XCTest

/// A task opened from anywhere is a page over that place, and Back or a swipe from the left edge leads there again.
/// On a server staged by stage-tasks.py, stage-task-page.py and stage-task-links.py. LUNOKOD_SHOTS=<dir>.
/// The chat's card and the keys in texts have tests of their own: TaskScreen/testChatCard, TaskLinks.
final class TaskBack: XCTestCase {
    private let app = XCUIApplication()
    private var menu: XCUIElement { app.buttons["task.menu"].firstMatch }

    override func setUp() { continueAfterFailure = false }

    private func onPage(_ what: String) {
        XCTAssertTrue(menu.waitForExistence(timeout: 10), "no page: " + what)
        XCTAssertTrue(app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN %@", ["task.text", "task.words"]))
            .firstMatch.waitForExistence(timeout: 10), "an empty page: " + what)
        sleep(1)
        Tasks.shot(app, "back-" + what)
    }

    private func back() {
        let b = app.buttons.matching(identifier: "task.back")
        b.element(boundBy: b.count - 1).tap()
        sleep(1)
    }

    /// From the page's own left edge: on the iPad the list is before it.
    private func swipe() {
        let b = app.buttons.matching(identifier: "task.back"), x = max(5, b.element(boundBy: b.count - 1).frame.minX - 8)
        let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0.5)).withOffset(CGVector(dx: x, dy: 0))
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: app.frame.width * 0.45, dy: 0)))
        sleep(1)
    }

    /// From Today: Back, the swipe, and from the task's session to its page first.
    func testToday() throws {
        app.launch()
        let line = app.buttons["today.task"].firstMatch
        XCTAssertTrue(line.waitForExistence(timeout: 20), "no task in Today")
        sleep(2)
        func home(_ after: String) {
            XCTAssertFalse(menu.exists, "the page is still there: " + after)
            XCTAssertTrue(line.isHittable, "not on the main screen: " + after)
        }
        line.tap()
        onPage("today")
        back()
        home("Back")
        line.tap()
        onPage("today-again")
        swipe()
        home("a swipe")
        line.tap()
        onPage("today-session")
        app.buttons["task.session"].tap()
        XCTAssertTrue(app.buttons["session.write"].waitForExistence(timeout: 8), "no session")
        sleep(1)
        Tasks.back(app)
        XCTAssertTrue(app.buttons["task.session"].isHittable, "Back from the session isn't the page")
        back()
        home("the session")
    }

    /// An answer on a page opened from Today closes it onto the main screen, and the task goes on. Changes the
    /// staged state: run it last.
    func testAnswer() throws {
        app.launch()
        let line = app.buttons["today.task"].firstMatch
        XCTAssertTrue(line.waitForExistence(timeout: 20), "no task in Today")
        sleep(2)
        let need = app.buttons["today.Needs you"], was = need.label
        line.tap()
        onPage("answer")
        app.buttons["No, once"].firstMatch.tap()
        sleep(3)
        XCTAssertFalse(menu.exists, "the page is still there")
        XCTAssertFalse(app.alerts.firstMatch.exists, "an error")
        XCTAssertTrue(need.isHittable, "not on the main screen")
        XCTAssertNotEqual(need.label, was, "the answer didn't get there")
        Tasks.shot(app, "back-answered")
    }

    /// From all projects' tasks, scrolled: the same place again.
    func testAll() throws {
        app.launch()
        let open = app.buttons["today.Not started"]
        XCTAssertTrue(open.waitForExistence(timeout: 20), "no Today")
        sleep(2)
        open.tap()
        XCTAssertTrue(app.buttons["all.task"].firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        app.swipeUp(velocity: .slow)
        sleep(2)
        let seen = app.buttons.matching(identifier: "all.task").allElementsBoundByIndex.filter { $0.isHittable && $0.frame.minY > 150 }
        let card = try XCTUnwrap(seen.first, "no card on the screen")
        let place = card.frame
        for (name, leave) in [("Back", back), ("a swipe", swipe)] {
            card.tap()
            onPage("all")
            leave()
            XCTAssertFalse(menu.exists, "the page is still there: " + name)
            XCTAssertTrue(card.isHittable, "not in the list: " + name)
            XCTAssertEqual(card.frame.minY, place.minY, accuracy: 1, "another place: " + name)
        }
        Tasks.shot(app, "back-all-after")
        // A project's name: its tasks over the list, one of them, and back twice.
        app.swipeDown(velocity: .fast)
        sleep(1)
        let name = app.buttons.matching(identifier: "all.project").allElementsBoundByIndex.first { $0.isHittable && $0.frame.minY > 150 }
        try XCTUnwrap(name, "no project's name").tap()
        let row = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 10), "not the project's tasks")
        sleep(1)
        row.tap()
        onPage("project")
        Tasks.back(app)
        Tasks.close(app)
        sleep(1)
        XCTAssertTrue(app.buttons["all.task"].firstMatch.exists, "not in all the tasks")
        XCTAssertFalse(app.buttons["tasks.open"].exists, "in the project's chat")
        if !open.isHittable { app.navigationBars.buttons.firstMatch.tap() } // the iPad has the list beside
        XCTAssertTrue(open.waitForExistence(timeout: 5), "not on the main screen")
    }

    /// The project's name on the page: its tasks over the page, and Close is the page again; on a page opened from
    /// those tasks it leads back to them, without another list over it.
    /// The first and the last card in all the tasks on the screen (stage-tasks.py: of two projects).
    func testProject() throws {
        app.launch()
        Tasks.allowNotifications(app)
        let open = app.buttons["today.Not started"]
        XCTAssertTrue(open.waitForExistence(timeout: 20), "no Today")
        sleep(2)
        open.tap()
        let cards = app.buttons.matching(identifier: "all.task")
        XCTAssertTrue(cards.firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        app.swipeDown(velocity: .fast) // from Open, where it begins, to the top
        sleep(1)
        let name = app.buttons.matching(identifier: "task.project")
        let row = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
        let seen = cards.allElementsBoundByIndex.filter { $0.isHittable && $0.frame.minY > 100 && $0.frame.maxY < app.frame.maxY - 60 }
        var titles: Set<String> = []
        for (i, card) in [try XCTUnwrap(seen.first), try XCTUnwrap(seen.last)].enumerated() {
            card.tap()
            onPage("project-\(i)")
            XCTAssertTrue(name.firstMatch.isHittable, "no project's name on the page")
            let title = name.firstMatch.label
            titles.insert(title)
            name.firstMatch.tap()
            XCTAssertTrue(row.waitForExistence(timeout: 10), "not the project's tasks")
            sleep(1)
            Tasks.shot(app, "back-project-\(i)-list")
            row.tap()
            sleep(2)
            let inner = try XCTUnwrap(name.allElementsBoundByIndex.last { $0.isHittable }, "no name on the page from the list")
            XCTAssertEqual(inner.label, title)
            inner.tap()
            sleep(1)
            XCTAssertTrue(row.isHittable, "not back in the list")
            Tasks.close(app)
            sleep(1)
            XCTAssertTrue(name.firstMatch.isHittable, "Close isn't the page")
            back()
            XCTAssertFalse(menu.exists, "the page is still there")
            XCTAssertTrue(card.isHittable, "not in all the tasks")
        }
        XCTAssertEqual(titles.count, 2, "one project's name on both")
    }

    #if !targetEnvironment(macCatalyst)
    /// A notification's task over the main screen, another project's chat, that chat's open tasks and another
    /// task's page, and from a cold start; then a chat's own notification, which opens the chat over none of them.
    /// The shell answers each back-push-<step> in LUNOKOD_SHOTS with `xcrun simctl push`: "task-<step>" with a
    /// task, "chat-<step>" without. LUNOKOD_CHAT=<another project's chat>.
    func testPush() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"], let dir = env["LUNOKOD_SHOTS"] else { throw XCTSkip("LUNOKOD_CHAT, LUNOKOD_SHOTS") }
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        func push(_ step: String) {
            FileManager.default.createFile(atPath: dir + "/back-push-" + step, contents: nil)
            let b = springboard.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", "Push " + step + ".")).firstMatch
            XCTAssertTrue(b.waitForExistence(timeout: 15), "no banner: " + step)
            b.tap()
            XCTAssertTrue(app.wait(for: .runningForeground, timeout: 10))
        }
        app.launch()
        let allow = springboard.buttons["Allow"]
        if allow.waitForExistence(timeout: 5) { allow.tap() }
        let line = app.buttons["today.task"].firstMatch
        XCTAssertTrue(line.waitForExistence(timeout: 20))
        sleep(1)
        push("task-home")
        onPage("push-home")
        back()
        XCTAssertFalse(menu.exists)
        XCTAssertTrue(line.isHittable, "not on the main screen")

        // Over a page opened from Today: that page is under it.
        line.tap()
        onPage("push-under")
        push("task-page")
        onPage("push-page")
        swipe()
        XCTAssertTrue(app.buttons["task.session"].isHittable, "not on the page below")
        back()
        XCTAssertTrue(line.isHittable, "not on the main screen after two pages")

        // A chat's own, with a page over the main screen: the chat, not hidden.
        line.tap()
        onPage("push-chat-under")
        push("chat-a")
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 10), "the chat didn't open")
        sleep(1)
        XCTAssertFalse(menu.exists, "the page is over the chat")
        XCTAssertTrue(app.buttons["tasks.open"].isHittable, "the chat is covered")

        // From the home screen, over a chat with its tasks open.
        app.terminate()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(1)
        app.buttons["tasks.open"].tap()
        XCTAssertTrue(app.buttons["tasks.close"].waitForExistence(timeout: 5))
        XCUIDevice.shared.press(.home)
        sleep(2)
        push("task-list")
        onPage("push-list")
        back()
        XCTAssertTrue(app.buttons["tasks.close"].isHittable, "not in the chat's tasks")
        Tasks.close(app)
        XCTAssertTrue(app.buttons["tasks.open"].isHittable, "not in the chat")

        // From nothing.
        app.terminate()
        sleep(1)
        push("task-cold")
        onPage("push-cold")
        back()
        XCTAssertFalse(menu.exists)
        Tasks.shot(app, "back-push-after")
    }
    #endif
}
