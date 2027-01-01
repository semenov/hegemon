import XCTest

/// The feed of what happened: by the last line of the tasks' block, a row leads to its task and Back is at the feed, the older come on
/// the way down, a new project leads to its chat, and the second time what's new since is marked.
/// Needs a scratch server with tools/stage-feed.py after stage-tasks.py. LUNOKOD_SHOTS=<dir>; LUNOKOD_RU=1: in Russian.
final class Feed: XCTestCase {
    private let app = XCUIApplication()
    private let ru = ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil

    override func setUp() { continueAfterFailure = false }

    private func shot(_ n: String) { sleep(1); Tasks.shot(app, (ru ? "ru-" : "") + "feed-" + n) }
    private func rows(_ kind: String) -> XCUIElementQuery { app.buttons.matching(identifier: "feed." + kind) }

    private func open(_ more: [String] = []) {
        app.launchArguments = (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []) + more
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        let line = app.buttons["today.feed"]
        XCTAssertTrue(line.waitForExistence(timeout: 20), "no line of the feed")
        shot("home")
        line.tap()
        XCTAssertTrue(app.staticTexts["feed.day"].waitForExistence(timeout: 10), "no feed")
    }

    func testFeed() {
        open()
        shot("top")
        XCTAssertFalse(app.descendants(matching: .any)["feed.seen"].exists)
        let page = app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN %@", ["task.text", "task.words"])).firstMatch
        let done = rows("done").firstMatch, name = done.label
        done.tap()
        XCTAssertTrue(page.waitForExistence(timeout: 15), "not on the task's page")
        Tasks.back(app)
        XCTAssertTrue(done.waitForExistence(timeout: 5))
        XCTAssertEqual(done.label, name)
        // One the list doesn't have any more is asked for; the pages come.
        for _ in 0..<14 { app.swipeUp(velocity: .fast) }
        shot("far")
        let old = rows("done").allElementsBoundByIndex.first { $0.isHittable && !$0.label.contains("old-site") }
        old?.tap()
        XCTAssertTrue(page.waitForExistence(timeout: 15), "an old one doesn't open")
        shot("old-task")
        Tasks.back(app)
    }

    /// The project's row leads to its chat, Back to the feed.
    func testProject() {
        open()
        let p = rows("project").firstMatch
        for _ in 0..<12 where !(p.exists && p.isHittable) { app.swipeUp(velocity: .slow) }
        shot("project")
        p.tap()
        XCTAssertTrue(app.textViews.firstMatch.waitForExistence(timeout: 10), "no chat")
        shot("chat")
    }

    /// With `-feedSeen.<computer>` older than the latest: what's new is marked. LUNOKOD_MAC=<its ID>, LUNOKOD_SEEN=<unix ms>.
    func testSeen() throws {
        let env = ProcessInfo.processInfo.environment
        open(["-feedSeen." + (try XCTUnwrap(env["LUNOKOD_MAC"])), try XCTUnwrap(env["LUNOKOD_SEEN"])])
        let line = app.descendants(matching: .any)["feed.seen"].firstMatch
        for _ in 0..<6 where !(line.exists && line.isHittable) { app.swipeUp(velocity: .slow) }
        XCTAssertTrue(line.exists, "nothing marked")
        shot("seen")
    }

    /// Something happens while the feed is open: a task with the text LUNOKOD_LIVE is added elsewhere in the next minute (another
    /// simulator with `-openChat <id> -demoTasks "<text>"`), and comes in on top by itself.
    func testLive() throws {
        let text = try XCTUnwrap(ProcessInfo.processInfo.environment["LUNOKOD_LIVE"])
        open()
        let row = rows("added").matching(NSPredicate(format: "label CONTAINS %@", text)).firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 60), "it didn't come")
        XCTAssertTrue(row.isHittable)
        shot("live")
    }
}
