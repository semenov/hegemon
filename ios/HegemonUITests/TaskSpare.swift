import XCTest

/// Tasks paused with little left of the agent's limit: the list, both pages, "Go on now". TOWER_SPARE=1 on a server staged by
/// tools/stage-spare.py; TOWER_SHOTS=<dir>; TOWER_RU=1 in Russian.
final class TaskSpare: XCTestCase {
    func testPaused() throws {
        let env = ProcessInfo.processInfo.environment
        guard env["TOWER_SPARE"] != nil else { throw XCTSkip("TOWER_SPARE not set") }
        let ru = env["TOWER_RU"] != nil, pre = ru ? "ru-" : ""
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "d0e00000-1111-4222-8333-444444444444"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        app.buttons["tasks.open"].tap()
        let state = app.staticTexts.matching(identifier: "task.state").matching(NSPredicate(format: "label BEGINSWITH %@", ru ? "Пауза до" : "Paused till"))
        XCTAssertTrue(state.firstMatch.waitForExistence(timeout: 10))
        XCTAssertFalse(app.descendants(matching: .any)["tasks.limit"].exists, "it isn't used up")
        sleep(1)
        Tasks.shot(app, pre + "spare-list")
        for title in ["Waits its turn", "Paused in the middle"] {
            Tasks.tapSeen(app.staticTexts.matching(identifier: "task.title").matching(NSPredicate(format: "label == %@", title)))
            XCTAssertTrue(app.descendants(matching: .any)["task.limit"].firstMatch.waitForExistence(timeout: 5), title)
            sleep(1)
            Tasks.shot(app, pre + "spare-" + title)
            if title == "Waits its turn" { Tasks.back(app) }
        }
        app.buttons["task.spare.go"].firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["task.limit"].firstMatch.waitForNonExistence(timeout: 20), "still on pause")
        sleep(1)
        Tasks.shot(app, pre + "spare-goes")
    }
}
