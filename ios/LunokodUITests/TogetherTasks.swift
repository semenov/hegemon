import XCTest

/// Several small tasks done in one session (backend/together.go): one card and one work in every count, each opens from
/// it, their pages name the others, Stop says it's for all. With `tools/stage-together.sh` (docs/testing.md).
/// LUNOKOD_SHOTS=<its dir>/shots; LUNOKOD_RU=1 for the interface in Russian. testEnds last: it ends two of the three.
final class TogetherTasks: XCTestCase {
    private let app = XCUIApplication()
    private var ru: Bool { ProcessInfo.processInfo.environment["LUNOKOD_RU"] == "1" }
    private func shot(_ n: String) { sleep(1); Tasks.shot(app, "together-" + n + (ru ? "-ru" : "")) }
    private var inProgress: String { ru ? "В работе" : "In progress" }
    private var count: XCUIElement { app.buttons["today.\(inProgress)"].firstMatch }
    private var rows: XCUIElementQuery { app.buttons.matching(identifier: "shared.task") }
    private func title(_ screen: String, _ n: Int) -> XCUIElement {
        app.staticTexts.matching(identifier: "\(screen).section.\(inProgress)").matching(NSPredicate(format: "label == %@", "\(inProgress) · \(n)")).firstMatch
    }

    override func setUp() {
        continueAfterFailure = false
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        // A newly installed app asks about notifications, and isn't active until it's answered.
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
    }

    func testTogether() {
        let line = app.buttons["row.task"].firstMatch
        XCTAssertTrue(line.waitForExistence(timeout: 20), "no running task in the list")
        XCTAssertEqual(app.buttons.matching(identifier: "row.task").count, 2, "a line for each work")
        shot("list")
        let shared = app.buttons.matching(identifier: "row.task").matching(NSPredicate(format: "label CONTAINS 'TestMoveSketches' AND label CONTAINS 'GitHub'")).firstMatch
        XCTAssertTrue(shared.exists, "the titles aren't in one line's card")
        shared.tap()
        let header = app.buttons["session.title"].firstMatch
        XCTAssertTrue(header.waitForExistence(timeout: 10))
        XCTAssertTrue(header.label.contains(ru ? "+ ещё 2" : "+2 more"), header.label)
        shot("session")
        header.tap()
        let other = app.buttons["task.together.hgm-tt22bb"].firstMatch
        XCTAssertTrue(other.waitForExistence(timeout: 10), "the page doesn't name the others")
        shot("page")
        app.buttons["task.menu"].firstMatch.tap()
        XCTAssertTrue(app.buttons[ru ? "Остановить все 3" : "Stop all 3"].waitForExistence(timeout: 5))
        shot("menu")
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.95)).tap()
        sleep(1)
        other.tap()
        XCTAssertTrue(app.buttons["task.together.hgm-uuzmj6"].firstMatch.waitForExistence(timeout: 10), "the other's page didn't open")
        app.swipeUp()
        shot("other")
    }

    /// All projects' tasks: the count is the main screen's, each task opens its own page, the rest their session.
    func testCards() {
        XCTAssertTrue(count.waitForExistence(timeout: 20))
        sleep(1)
        XCTAssertEqual(count.label, "\(inProgress): 2")
        count.tap()
        XCTAssertTrue(title("all", 2).waitForExistence(timeout: 10), "another number than on the main screen")
        XCTAssertEqual(rows.count, 3)
        shot("cards")
        let row = rows.matching(NSPredicate(format: "label CONTAINS 'Гонка в тесте TestMoveSketches'")).firstMatch
        row.tap()
        XCTAssertTrue(app.buttons["task.together.hgm-uuzmj6"].firstMatch.waitForExistence(timeout: 10), "its page didn't open")
        XCTAssertFalse(app.buttons["task.together.hgm-tt22bb"].exists, "another one's page")
        app.buttons["task.back"].firstMatch.tap()
        XCTAssertTrue(app.buttons["shared.session"].firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        app.buttons["shared.session"].firstMatch.tap()
        XCTAssertTrue(app.buttons["session.title"].firstMatch.waitForExistence(timeout: 10), "their session didn't open")
    }

    /// A search shows each apart, marked as one of three.
    func testSearch() {
        XCTAssertTrue(count.waitForExistence(timeout: 20))
        sleep(1)
        count.tap()
        let field = app.textFields.firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        field.tap()
        field.typeText("TestMove")
        let hit = app.buttons.matching(identifier: "found.task").firstMatch
        XCTAssertTrue(hit.waitForExistence(timeout: 10))
        XCTAssertTrue(hit.label.contains(ru ? "Вместе с ней ещё 2" : "Together with 2 more"), hit.label)
        shot("search")
    }

    /// The project's own list: the same card and count, a page and the session with the way back.
    func testProject() {
        openProject()
        XCTAssertTrue(title("tasks", 1).waitForExistence(timeout: 10))
        XCTAssertEqual(rows.count, 3)
        shot("project")
        rows.element(boundBy: 1).tap()
        XCTAssertTrue(app.buttons["task.menu"].firstMatch.waitForExistence(timeout: 10), "the page didn't open")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(app.buttons["shared.session"].firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        app.buttons["shared.session"].firstMatch.tap()
        let header = app.buttons["session.title"].firstMatch
        XCTAssertTrue(header.waitForExistence(timeout: 10), "their session didn't open")
        header.tap()
        XCTAssertTrue(app.buttons["task.menu"].firstMatch.waitForExistence(timeout: 10), "no page over the session")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(header.waitForExistence(timeout: 5))
        sleep(1)
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(app.buttons["shared.session"].firstMatch.waitForExistence(timeout: 5), "not back in the list")
    }

    /// One is done, then one needs the user: they leave the card, the last one has an ordinary card.
    func testEnds() throws {
        let dir = try XCTUnwrap(ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"])
        XCTAssertTrue(count.waitForExistence(timeout: 20))
        sleep(1)
        count.tap()
        XCTAssertTrue(title("all", 2).waitForExistence(timeout: 10))
        try Data().write(to: URL(fileURLWithPath: dir + "/end-done"))
        let gone = expectation(for: NSPredicate(format: "count == 2"), evaluatedWith: rows)
        wait(for: [gone], timeout: 20)
        XCTAssertTrue(title("all", 2).exists)
        shot("ends-two")
        try Data().write(to: URL(fileURLWithPath: dir + "/end-blocked"))
        let alone = expectation(for: NSPredicate(format: "count == 0"), evaluatedWith: rows)
        wait(for: [alone], timeout: 20)
        XCTAssertTrue(title("all", 2).exists, "the last one is still a work")
        XCTAssertFalse(app.buttons.matching(identifier: "all.task").matching(NSPredicate(format: "label CONTAINS %@", ru ? "Вместе с ней" : "Together with")).firstMatch.exists, "it's alone now")
        shot("ends-one")
    }

    private func openProject() {
        let row = app.buttons["row.lunokod"].firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 20))
        row.tap()
        Tasks.open(app)
    }
}
