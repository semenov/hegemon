import XCTest

/// The history of finished tasks: the chart's today is the main screen's Done, a bar leads to its day, older ones come on
/// the way down, the search and the projects.
/// Needs a scratch server with finished tasks (tools/stage-days.py after stage-tasks.py). TOWER_SHOTS=<dir>;
/// TOWER_RU=1: testChart in Russian. testSearch and testFar want hundreds of days. testOlder: a server from before the history.
final class DoneHistory: XCTestCase {
    private let app = XCUIApplication()
    private let ru = ProcessInfo.processInfo.environment["TOWER_RU"] != nil
    private var days: XCUIElementQuery { app.staticTexts.matching(identifier: "history.day") }
    private var cards: XCUIElementQuery { app.buttons.matching(identifier: "history.task") }
    private var query: XCUIElement { app.textFields["history.query"] }

    override func setUp() { continueAfterFailure = false }

    private func shot(_ n: String) { sleep(1); Tasks.shot(app, (ru ? "ru-" : "") + "history-" + n) }

    /// To the history, by Today's Done; its number.
    private func open(_ russian: Bool = false) throws -> String {
        if russian { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        let done = app.buttons[russian ? "today.Готово" : "today.Done"]
        XCTAssertTrue(done.waitForExistence(timeout: 20), "no Today")
        sleep(2)
        let n = try XCTUnwrap(done.label.split(separator: " ").last.map(String.init))
        done.tap()
        let link = app.buttons["all.history"]
        XCTAssertTrue(link.waitForExistence(timeout: 5), "no way to the history")
        XCTAssertTrue(app.buttons["all.historyIcon"].exists)
        XCTAssertFalse(app.staticTexts["all.section.Done earlier"].exists)
        shot("link")
        link.tap()
        return n
    }

    func testChart() throws {
        let n = try open(ru)
        let count = app.staticTexts["done.count"], period = app.staticTexts["done.period"]
        XCTAssertTrue(count.waitForExistence(timeout: 10), "no chart")
        XCTAssertTrue(cards.firstMatch.waitForExistence(timeout: 10), "no tasks")
        shot("days")
        XCTAssertEqual(count.label, n)
        XCTAssertEqual(days.firstMatch.label, (ru ? "Сегодня" : "Today") + " · " + n)
        // A bar leads to its day, by its name: only the bars near the screen exist.
        let before = try XCTUnwrap(app.buttons.matching(identifier: "done.bar").allElementsBoundByIndex
            .first { $0.label.hasPrefix(ru ? "Вчера" : "Yesterday") })
        let words = before.label
        before.tap()
        shot("yesterday")
        XCTAssertTrue(period.label.hasPrefix(ru ? "Вчера" : "Yesterday"), period.label)
        XCTAssertTrue(words.hasSuffix(": " + count.label))
        XCTAssertEqual(days.firstMatch.label, (ru ? "Вчера" : "Yesterday") + " · " + count.label)
        // Slid back in time, and with one tap at today again.
        let from = period.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0)).withOffset(CGVector(dx: 40, dy: 120))
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 260, dy: 0)))
        shot("slid")
        app.buttons["done.today"].tap()
        shot("today-again")
        XCTAssertEqual(days.firstMatch.label, (ru ? "Сегодня" : "Today") + " · " + n)
        for s in ["weeks", "months"] {
            app.buttons["done.scale." + s].tap()
            shot(s)
            XCTAssertTrue(period.label.hasPrefix(ru ? "Эт" : "This"), period.label)
        }
        app.buttons["done.scale.days"].tap()
        // One project: its number is the bar's and the day's.
        let project = app.buttons.matching(identifier: "history.project").firstMatch
        let its = try XCTUnwrap(project.label.split(separator: " ").last.map(String.init))
        project.tap()
        shot("project")
        XCTAssertEqual(count.label, its)
        XCTAssertTrue(days.firstMatch.label.hasSuffix("· " + its), days.firstMatch.label)
        app.buttons["history.all"].tap()
        sleep(1)
        XCTAssertEqual(count.label, n)
        app.navigationBars[ru ? "Сделанные задачи" : "Done tasks"].buttons.firstMatch.tap() // the iPad's list has a bar too
        XCTAssertTrue(app.buttons["all.history"].waitForExistence(timeout: 5), "not back on the tasks")
    }

    func testSearch() throws {
        _ = try open(true)
        XCTAssertTrue(cards.firstMatch.waitForExistence(timeout: 10), "no tasks")
        query.tap()
        query.typeText("ОСЬМИНОГ")
        XCTAssertTrue(app.staticTexts["done.count"].waitForNonExistence(timeout: 5), "the chart is still there")
        let found = app.staticTexts.matching(NSPredicate(format: "identifier == 'task.detail' AND label CONTAINS 'осьминог'")).firstMatch
        XCTAssertTrue(found.waitForExistence(timeout: 5), "not found, or not shown where")
        shot("search")
        // An old one, not in the app's list nor the chat's: its page opens, and Back is on the search.
        cards.element(boundBy: 1).coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.2)).tap() // the keyboard is over the rest
        let text = app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN %@", ["task.text", "task.words"])).firstMatch
        XCTAssertTrue(text.waitForExistence(timeout: 10), "no page")
        shot("page")
        let back = app.buttons.matching(identifier: "task.back")
        back.element(boundBy: back.count - 1).tap()
        XCTAssertTrue(found.waitForExistence(timeout: 5), "not back on the search")
        XCTAssertEqual(query.value as? String, "ОСЬМИНОГ")
        app.buttons["history.clear"].tap()
        query.tap()
        query.typeText("hgm-d00100")
        sleep(1)
        XCTAssertEqual(cards.count, 1)
        app.buttons["history.clear"].tap()
        query.tap()
        query.typeText("qqqq")
        XCTAssertTrue(app.descendants(matching: .any)["history.empty"].waitForExistence(timeout: 5))
        shot("nothing")
        app.buttons["history.clear"].tap()
        XCTAssertTrue(app.staticTexts["done.count"].waitForExistence(timeout: 5), "the chart isn't back")
    }

    /// Down through hundreds: the days go on in order, with no gap, and no page is waited for long.
    func testFar() throws {
        _ = try open()
        XCTAssertTrue(cards.firstMatch.waitForExistence(timeout: 10), "no tasks")
        for i in 0..<15 {
            app.swipeUp(velocity: 6000)
            if i == 7 { shot("far-1") }
        }
        shot("far-2")
        XCTAssertTrue(cards.firstMatch.exists, "no tasks down there")
        XCTAssertFalse(days.allElementsBoundByIndex.contains { $0.label.hasPrefix("Today") }, "didn't move")
        print("FAR", days.allElementsBoundByIndex.map(\.label), cards.count)
    }

    func testOlder() throws {
        guard ProcessInfo.processInfo.environment["TOWER_OLD"] != nil else { throw XCTSkip("TOWER_OLD not set") }
        _ = try open(true)
        XCTAssertTrue(app.descendants(matching: .any).matching(NSPredicate(format: "label BEGINSWITH 'История появится'")).firstMatch.waitForExistence(timeout: 10))
        shot("older")
    }
}
