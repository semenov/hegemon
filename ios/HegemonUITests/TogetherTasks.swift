import XCTest

/// Several small tasks done in one session (backend/together.go): each is in progress by itself, its page names the
/// others and leads to them, Stop says it's for all. On a server where hegemon's hgm-uuzmj6 took hgm-tt22bb and
/// hgm-tt33cc along (docs/testing.md). TOWER_SHOTS=<dir>; TOWER_RU=1 for the interface in Russian.
final class TogetherTasks: XCTestCase {
    private let app = XCUIApplication()
    private var ru: Bool { ProcessInfo.processInfo.environment["TOWER_RU"] == "1" }
    private func shot(_ n: String) { sleep(1); Tasks.shot(app, "together-" + n + (ru ? "-ru" : "")) }

    override func setUp() {
        continueAfterFailure = false
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
    }

    func testTogether() {
        let line = app.buttons["row.task"].firstMatch
        XCTAssertTrue(line.waitForExistence(timeout: 20), "no running task in the list")
        XCTAssertEqual(app.buttons.matching(identifier: "row.task").count, 3)
        shot("list")
        line.tap()
        let header = app.buttons["session.title"].firstMatch
        XCTAssertTrue(header.waitForExistence(timeout: 10))
        XCTAssertTrue(header.label.contains(ru ? "+ ещё 2" : "+2 more"), header.label)
        shot("session")
        header.tap()
        let other = app.buttons["task.together.hgm-tt22bb"].firstMatch
        XCTAssertTrue(other.waitForExistence(timeout: 10), "the page doesn't name the others")
        shot("page")
        app.buttons["task.menu"].firstMatch.tap()
        XCTAssertTrue(app.buttons[ru ? "Остановить все 3 задачи" : "Stop all 3 tasks"].waitForExistence(timeout: 5))
        shot("menu")
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.95)).tap()
        sleep(1)
        other.tap()
        XCTAssertTrue(app.buttons["task.together.hgm-uuzmj6"].firstMatch.waitForExistence(timeout: 10), "the other's page didn't open")
        app.swipeUp()
        shot("other")
    }

    func testCards() {
        let n = app.buttons["today.In progress"].firstMatch
        let count = ru ? app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH 'today.'")).element(boundBy: 1) : n
        XCTAssertTrue(count.waitForExistence(timeout: 20))
        sleep(1)
        count.tap()
        sleep(1)
        shot("cards")
        // A card is one button, with all its words.
        let words = ru ? "В одной сессии, ещё 2" : "In one session with 2 more"
        XCTAssertTrue(app.buttons.matching(identifier: "all.task").matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch.waitForExistence(timeout: 10))
    }
}
