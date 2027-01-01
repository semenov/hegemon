import XCTest

/// The line for a shared thing on a task's card and page (backend/line_move.go), on `tools/stage-long.py` and `tools/stage-line.py`:
/// LUNOKOD_LINE=1, LUNOKOD_SHOTS, LUNOKOD_RU=1.
final class ThingLineLook: XCTestCase {
    func testLook() throws {
        continueAfterFailure = false
        let env = ProcessInfo.processInfo.environment
        try XCTSkipUnless(env["LUNOKOD_LINE"] != nil, "a staged server")
        let app = XCUIApplication()
        app.launchArguments = (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []) + ["-openChat", "a1000000-1111-4222-8333-444444444444"]
        app.launch()
        Tasks.open(app)
        let notes = app.descendants(matching: .any).matching(identifier: "task.lineNote")
        XCTAssertTrue(notes.firstMatch.waitForExistence(timeout: 15))
        sleep(1)
        Tasks.shot(app, "line-list")
        XCTAssertEqual(notes.count, 2, "the one that holds it, and the one that waits")
        notes.element(boundBy: 1).tap()
        XCTAssertTrue(app.descendants(matching: .any)["line.test-stand"].firstMatch.waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "line-page")
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "line-history")
    }

    /// Room on the computer (`stage-line.py $S room`): what waits for memory, and a new task that an overloaded computer holds. LUNOKOD_ROOM=1.
    func testRoom() throws {
        continueAfterFailure = false
        let env = ProcessInfo.processInfo.environment
        try XCTSkipUnless(env["LUNOKOD_ROOM"] != nil, "a staged server")
        let app = XCUIApplication()
        app.launchArguments = (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []) + ["-openChat", "a1000000-1111-4222-8333-444444444444"]
        app.launch()
        Tasks.open(app)
        let note = app.descendants(matching: .any).matching(identifier: "task.lineNote").firstMatch
        XCTAssertTrue(note.waitForExistence(timeout: 15))
        sleep(1)
        Tasks.shot(app, "room-list")
        note.tap()
        XCTAssertTrue(app.descendants(matching: .any)["line.this-computer"].firstMatch.waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "room-page")
    }
}
