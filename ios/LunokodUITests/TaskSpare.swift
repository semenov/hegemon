import XCTest

/// Tasks paused with little left of the agent's limit: the list, both pages, "Go on now". LUNOKOD_SPARE=1 on a server staged by
/// tools/stage-spare.py; LUNOKOD_SHOTS=<dir>; LUNOKOD_RU=1 in Russian.
final class TaskSpare: XCTestCase {
    func testPaused() throws {
        let env = ProcessInfo.processInfo.environment
        guard env["LUNOKOD_SPARE"] != nil else { throw XCTSkip("LUNOKOD_SPARE not set") }
        let ru = env["LUNOKOD_RU"] != nil, pre = ru ? "ru-" : ""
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

    /// Nothing at all is left (stage-spare.py --used-up): said so, not "1%". Then the lists with no connection: why, not "No tasks".
    /// Beside tools/break-connection.sh, LUNOKOD_SHOTS=<dir>/shots.
    func testUsedUp() throws {
        let env = ProcessInfo.processInfo.environment
        guard env["LUNOKOD_USED_UP"] != nil, let dir = env["LUNOKOD_SHOTS"] else { throw XCTSkip("LUNOKOD_USED_UP not set") }
        let ru = env["LUNOKOD_RU"] != nil, pre = ru ? "ru-" : "", lang = ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []
        let app = XCUIApplication(), chat = ["-openChat", "d0e00000-1111-4222-8333-444444444444"]
        app.launchArguments = ["-directAsked", "YES"] + chat + lang
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        app.buttons["tasks.open"].tap()
        XCTAssertTrue(app.staticTexts.matching(identifier: "task.title").firstMatch.waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, pre + "used-up-list")
        let says = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", ru ? "Лимит агента исчерпан" : "limit is used up"))
        XCTAssertTrue(says.firstMatch.exists)
        XCTAssertFalse(app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS '1%'")).firstMatch.exists)
        Tasks.tapSeen(app.staticTexts.matching(identifier: "task.title").matching(NSPredicate(format: "label == 'Paused in the middle'")))
        sleep(2)
        Tasks.shot(app, pre + "used-up-page")
        FileManager.default.createFile(atPath: dir + "/ask-server-off", contents: nil)
        sleep(3)
        app.terminate()
        app.launchArguments = ["-directAsked", "YES"] + lang
        app.launch()
        let tasks = app.buttons["tasks.open"].firstMatch // the general chat's: all the tasks
        XCTAssertTrue(app.descendants(matching: .any)["offline.note"].firstMatch.waitForExistence(timeout: 30))
        Tasks.shot(app, pre + "away-home")
        tasks.tap()
        sleep(2)
        Tasks.shot(app, pre + "away-all")
        XCTAssertFalse(app.staticTexts[ru ? "Задач нет" : "No tasks"].exists)
        FileManager.default.createFile(atPath: dir + "/ask-server-on", contents: nil)
    }
}
