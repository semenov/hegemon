import XCTest

/// New tasks that wait for the even pace, why, "Start now", and the settings on the agent's page. LUNOKOD_PACE=1 on a server staged by
/// tools/stage-pace.py; LUNOKOD_SHOTS=<dir>; LUNOKOD_RU=1 in Russian.
final class TaskPaced: XCTestCase {
    func testPace() throws {
        let env = ProcessInfo.processInfo.environment
        guard env["LUNOKOD_PACE"] != nil else { throw XCTSkip("LUNOKOD_PACE not set") }
        let ru = env["LUNOKOD_RU"] != nil, pre = ru ? "ru-" : ""
        let lang = ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "d0e00000-1111-4222-8333-444444444444"] + lang
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        app.buttons["tasks.open"].tap()
        let title = app.staticTexts.matching(identifier: "task.title").firstMatch
        XCTAssertTrue(title.waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, pre + "pace-list")
        Tasks.tapSeen(app.staticTexts.matching(identifier: "task.title"))
        XCTAssertTrue(app.descendants(matching: .any)["task.limit"].firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, pre + "pace-task")
        app.buttons["task.spare.go"].firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["task.limit"].firstMatch.waitForNonExistence(timeout: 20), "it doesn't start")

        app.terminate()
        app.launchArguments = ["-demoScreen", "usage"] + lang
        app.launch()
        let agent = app.buttons["agent.Claude"]
        XCTAssertTrue(agent.waitForExistence(timeout: 20))
        sleep(2)
        Tasks.shot(app, pre + "pace-agents")
        agent.tap()
        let cap = app.buttons["pace.cap"]
        XCTAssertTrue(cap.waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, pre + "pace-held")
        cap.tap()
        app.buttons["60%"].tap()
        sleep(3)
        XCTAssertEqual(cap.value as? String, "60%", "the computer didn't take it")
        Tasks.shot(app, pre + "pace-capped")
        cap.tap()
        app.buttons["90%"].tap()
        app.buttons["pace.even.false"].tap()
        sleep(3)
        Tasks.shot(app, pre + "pace-stops")
    }
}
