import XCTest

/// Tasks of different projects that wait for one another: the chat with other agents' words, the cards and the pages
/// from both ends. On a server staged by tools/stage-tasks.py and stage-links.py; LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class LinkedTasksLook: XCTestCase {
    override func setUp() { continueAfterFailure = false }

    func testLook() throws {
        let env = ProcessInfo.processInfo.environment
        guard env["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        let ru = env["LUNOKOD_RU"] != nil, p = ru ? "links-ru-" : "links-"
        func page(_ chat: String, _ title: String, _ words: String, _ name: String, key: String? = nil) {
            let app = XCUIApplication()
            app.launchArguments = ["-openChat", chat] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
            app.launch()
            // A new simulator doesn't connect until this is answered.
            let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
            if allow.waitForExistence(timeout: 3) { allow.tap(); sleep(1); app.terminate(); app.launch() }
            let open = app.buttons["tasks.open"]
            XCTAssertTrue(open.waitForExistence(timeout: 20))
            sleep(3)
            Tasks.shot(app, p + name + "-chat")
            open.tap()
            let titles = app.staticTexts.matching(identifier: "task.title").matching(NSPredicate(format: "label == %@", title))
            XCTAssertTrue(titles.firstMatch.waitForExistence(timeout: 5), title)
            sleep(1)
            Tasks.shot(app, p + name + "-list")
            if let t = titles.allElementsBoundByIndex.last, t.frame.maxY > app.frame.height * 0.8 { app.swipeUp(); sleep(1) }
            Tasks.tapSeen(titles)
            let linked = app.descendants(matching: .any)["task.linked"]
            XCTAssertTrue(linked.waitForExistence(timeout: 5), "nothing on what it's tied to")
            XCTAssertTrue(app.staticTexts[words].exists, words)
            sleep(1)
            Tasks.shot(app, p + name + "-top")
            for _ in 0..<3 { app.swipeUp(velocity: .fast) }
            sleep(1)
            Tasks.shot(app, p + name + "-end")
            guard let key else { return }
            for _ in 0..<3 { app.swipeDown(velocity: .fast) }
            // The other end opens by its number.
            linked.links.firstMatch.tap()
            let shown = app.buttons.matching(NSPredicate(format: "identifier == 'task.key' AND label == %@", key)).firstMatch
            XCTAssertTrue(shown.waitForExistence(timeout: 8), "\(key) didn't open")
            sleep(1)
            Tasks.shot(app, p + name + "-other")
        }
        page("cccccccc-1111-4222-8333-444444444444", "Выложить сайт", ru ? "Ждёт" : "Waits for", "site", key: "hgm-fr2mnp")
        page("bbbbbbbb-1111-4222-8333-444444444444", "Разделить домен между двумя приложениями", ru ? "После неё продолжится" : "Goes on after it", "meds")
    }
}
