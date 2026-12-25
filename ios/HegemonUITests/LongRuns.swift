import XCTest

/// Tasks that wait for a long command of theirs (backend/long.go), on `tools/stage-long.py`: TOWER_LONG=1, TOWER_SHOTS, TOWER_RU=1.
final class LongRuns: XCTestCase {
    private let app = XCUIApplication()

    override func setUpWithError() throws {
        continueAfterFailure = false
        try XCTSkipUnless(ProcessInfo.processInfo.environment["TOWER_LONG"] != nil, "a staged server")
    }

    private func open(_ chat: String) {
        app.launchArguments = (ProcessInfo.processInfo.environment["TOWER_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
            + ["-openChat", chat + "000000-1111-4222-8333-444444444444"]
        app.launch()
        Tasks.open(app)
    }

    private func any(_ id: String) -> XCUIElement { app.descendants(matching: .any)[id].firstMatch }

    func testLook() {
        open("a1")
        XCTAssertTrue(any("task.longNote").waitForExistence(timeout: 15))
        let last = app.staticTexts["task.lastLine"].firstMatch
        XCTAssertTrue(last.waitForExistence(timeout: 15), "the last line of its output")
        XCTAssertTrue(last.label.contains("/200"), last.label)
        sleep(1)
        Tasks.shot(app, "long-list")
        any("task.longNote").tap()
        XCTAssertTrue(any("task.long").waitForExistence(timeout: 10))
        XCTAssertTrue(any("bg.output").waitForExistence(timeout: 10))
        XCTAssertTrue(any("long.then").exists && any("long.note").exists)
        XCTAssertFalse(any("task.change").exists, "one can write to it instead")
        sleep(2)
        Tasks.shot(app, "long-page")
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "long-history")
    }

    /// The project's own folder: it keeps its place and says why.
    func testFolder() {
        open("b1")
        XCTAssertTrue(any("task.longNote").waitForExistence(timeout: 15))
        sleep(1)
        Tasks.shot(app, "long-folder-list")
        any("task.longNote").tap()
        XCTAssertTrue(any("long.note").waitForExistence(timeout: 10))
        sleep(2)
        Tasks.shot(app, "long-folder-page")
    }

    /// Last: it stops the command of the first.
    func testStop() {
        open("a1")
        XCTAssertTrue(any("task.longNote").waitForExistence(timeout: 15))
        any("task.longNote").tap()
        let stop = app.buttons["bg.stop"].firstMatch
        XCTAssertTrue(stop.waitForExistence(timeout: 10))
        stop.tap()
        XCTAssertTrue(any("task.long").waitForNonExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, "long-stopped")
    }
}
