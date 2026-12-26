import XCTest

/// Topics, the light chats outside the projects (docs/topics.md). `testLook` goes over staged ones (tools/person.sh, case topics): the switch, the list,
/// search, renaming, deleting, "Discuss separately" from an answer. `testReal` begins one with a real agent and passes it on to a project, and makes a project of it.
/// TOWER_SHOTS=<dir>, TOWER_RU=1; for testReal TOWER_PROJECT=<a project to pass it on to>, TOWER_NAME=<the new project's name>.
final class Topics: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()
    private var ru: Bool { env["TOWER_RU"] != nil }
    private var wide: Bool { UIDevice.current.userInterfaceIdiom != .phone }

    private func launch() {
        app.launchArguments = ["-startAtList", "YES"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
    }
    private func shot(_ n: String) { sleep(1); Tasks.shot(app, "topics-" + (ru ? "ru-" : "") + (wide ? "wide-" : "") + n) }
    private func back() { if !wide { app.navigationBars.buttons.firstMatch.tap() } }
    private func row(_ n: Int) -> XCUIElement { app.buttons["topic.0\(n)bbbbbb-1111-4222-8333-444444444444"] }

    func testLook() throws {
        launch()
        let topics = app.buttons["home.topics"], projects = app.buttons["home.projects"]
        XCTAssertTrue(topics.waitForExistence(timeout: 20))
        XCTAssertTrue(projects.isSelected, "the app doesn't begin on the projects")
        XCTAssertFalse(row(1).exists, "a topic among the projects")
        XCTAssertNotEqual(topics.value as? String ?? "", "", "nothing says that a topic has answered")
        shot("1-projects")
        topics.tap()
        XCTAssertTrue(row(1).waitForExistence(timeout: 5))
        XCTAssertTrue(app.staticTexts["topics.older"].exists || app.otherElements["topics.older"].exists)
        XCTAssertFalse(row(4).exists, "an old one is in the list")
        shot("2-topics")

        // An old one is found, by what was said in it.
        if wide {
            app.buttons["list.search"].firstMatch.tap()
        } else { app.buttons["list.search"].tap() }
        app.textFields["list.query"].typeText("дешевле")
        XCTAssertTrue(row(5).waitForExistence(timeout: 5), "an old topic isn't found")
        shot("3-found")
        row(5).tap()
        XCTAssertTrue(app.buttons["chat.title"].waitForExistence(timeout: 10))
        sleep(3)
        XCTAssertTrue(app.buttons["chat.title"].exists, "a found topic closed by itself")
        shot("4-old")
        if wide { app.buttons["list.search.close"].tap() } // beside the list the search stays
        back()
        XCTAssertTrue(row(2).waitForExistence(timeout: 5), "Back doesn't lead to the topics")

        // Begun from a message: what it's about, and the panel.
        row(2).tap()
        XCTAssertTrue(app.buttons["notice.about"].waitForExistence(timeout: 10))
        shot("5-about")
        app.buttons["chat.title"].firstMatch.tap()
        XCTAssertTrue(app.buttons["session.model"].waitForExistence(timeout: 5))
        XCTAssertFalse(app.buttons["session.archive"].exists)
        shot("6-panel")
        app.buttons["session.rename"].tap()
        let field = app.alerts.textFields.firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        field.typeText(" 2")
        app.alerts.buttons[ru ? "Переименовать" : "Rename"].tap()
        sleep(2) // the panel goes
        app.buttons["notice.about"].tap() // to the project's chat, and Back leads to the projects
        XCTAssertTrue(app.buttons["answer.discuss"].firstMatch.waitForExistence(timeout: 10))
        back()
        XCTAssertTrue(app.buttons["row.flower-shop"].waitForExistence(timeout: 5), "Back from the project's chat leads elsewhere")
        XCTAssertTrue(projects.isSelected)

        // From an answer in the project's chat: a draft over it, Back leads to the chat.
        app.buttons["row.flower-shop"].tap()
        app.buttons["answer.discuss"].firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["draft.aside"].waitForExistence(timeout: 5))
        shot("7-aside")
        if !wide {
            back()
            XCTAssertTrue(app.buttons["answer.discuss"].firstMatch.waitForExistence(timeout: 5))
            back()
        }
        // An empty one by the button, and deleting.
        if topics.isHittable { topics.tap() }
        app.buttons["list.new"].tap()
        shot("8-new")
        back()
        XCTAssertTrue(row(3).waitForExistence(timeout: 5))
        row(3).swipeLeft()
        app.buttons["swipe.delete"].tap()
        shot("9-delete")
        app.buttons.matching(identifier: ru ? "Удалить" : "Delete").allElementsBoundByIndex.last { $0.isHittable }?.tap()
        XCTAssertTrue(row(3).waitForNonExistence(timeout: 5))
        shot("a-deleted")
    }

    /// The menu of selected text, in the project's chat.
    func testMenu() throws {
        launch()
        app.buttons["row.flower-shop"].tap()
        XCTAssertTrue(app.buttons["answer.discuss"].firstMatch.waitForExistence(timeout: 10))
        let text = app.textViews.element(boundBy: 0)
        text.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.3)).press(forDuration: 1)
        shot("menu")
        let item = app.menuItems[ru ? "Обсудить отдельно" : "Discuss separately"]
        XCTAssertTrue(item.waitForExistence(timeout: 5))
        item.tap()
        XCTAssertTrue(app.descendants(matching: .any)["draft.aside"].waitForExistence(timeout: 5))
        shot("menu-draft")
    }

    private func say(_ t: String) {
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        field.tap()
        field.typeText(t)
        app.buttons["composer.send"].firstMatch.tap()
    }
    private func answered(_ n: Int, _ why: String) {
        let ends = app.buttons.matching(NSPredicate(format: "label == %@", ru ? "Скопировать ответ" : "Copy answer"))
        let done = NSPredicate { _, _ in ends.count >= n }
        sleep(3)
        XCTAssertEqual(XCTWaiter().wait(for: [XCTNSPredicateExpectation(predicate: done, object: nil)], timeout: 120), .completed, why)
        shot("real-\(n)")
    }

    func testReal() throws {
        guard let project = env["TOWER_PROJECT"], let name = env["TOWER_NAME"] else { throw XCTSkip("TOWER_PROJECT, TOWER_NAME not set") }
        launch()
        XCTAssertTrue(app.buttons["home.topics"].waitForExistence(timeout: 20))
        app.buttons["home.topics"].tap()
        app.buttons["list.new"].tap()
        say("Remember the word heron. How many legs has a spider? One short sentence.")
        XCTAssertTrue(app.buttons["chat.title"].waitForExistence(timeout: 30))
        answered(1, "no answer")
        if let gate = env["TOWER_SHOTS"] { // the shell stops the agent, as after its 15 minutes
            FileManager.default.createFile(atPath: gate + "/stop-it", contents: nil)
            sleep(6)
        }
        say("Which word did I ask you to remember? Only the word.")
        answered(2, "no answer after the agent was stopped")
        XCTAssertTrue(app.textViews.containing(NSPredicate(format: "value CONTAINS[c] 'heron'")).firstMatch.exists, "the conversation was lost")
        say("Pass on to \(project): a spider has eight legs, answer there with OK only.")
        answered(3, "not passed on")
        XCTAssertTrue(app.buttons["notice.chat"].waitForExistence(timeout: 30), "no link to that project's chat")
        say("Make a project of it named \(name), nothing more to keep than the word.")
        answered(4, "no project")
        sleep(5)
        shot("real-5")
        back()
        XCTAssertTrue(app.buttons["home.projects"].waitForExistence(timeout: 5))
        XCTAssertTrue(app.buttons["row." + name].waitForExistence(timeout: 10), "the new project isn't among the projects")
        shot("real-6")
    }
}
