import XCTest

/// Search in a chat (docs/chat-ui.md): from the panel under its name to an old message that the app hasn't loaded, and on from there. On a server
/// staged by tools/stage-search.py; LUNOKOD_SHOTS=<dir>.
final class ChatSearching: XCTestCase {
    @MainActor func testFind() throws {
        guard let shots = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "cccccccc-5555-4222-8333-444444444444", "-directAsked", "YES", "-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap(); sleep(1); app.terminate(); app.launch() }
        func shot(_ name: String) throws { try XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(shots)/search-\(name).png")) }

        XCTAssertTrue(app.buttons["chat.title"].waitForExistence(timeout: 20))
        sleep(2)
        app.buttons["chat.title"].tap()
        XCTAssertTrue(app.buttons["session.search"].waitForExistence(timeout: 5))
        sleep(1)
        try shot("1-panel")
        app.buttons["session.search"].tap()
        let field = app.textFields["chatsearch.query"]
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5), "one can type at once")
        field.typeText("бирюзовый")
        let found = app.buttons.matching(identifier: "chatsearch.found")
        XCTAssertTrue(found.firstMatch.waitForExistence(timeout: 10))
        XCTAssertEqual(found.count, 3)
        try shot("2-found")

        // The oldest: its words are far down in a long answer.
        found.element(boundBy: 2).tap()
        XCTAssertTrue(app.descendants(matching: .any)["chat.place"].firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        try shot("3-place")
        sleep(3)
        try shot("4-settled")
        let words = app.textViews.containing(NSPredicate(format: "value CONTAINS 'бирюзовый'")).firstMatch
        XCTAssertTrue(words.exists)

        // Earlier: what's on the screen stays.
        let earlier = app.buttons["place.earlier"], later = app.buttons["place.later"]
        for _ in 0..<15 where !(earlier.exists && earlier.isHittable) { app.swipeDown(velocity: 5000) }
        XCTAssertTrue(earlier.isHittable)
        try shot("5-top")
        earlier.tap()
        sleep(2)
        try shot("6-earlier")
        for _ in 0..<25 where !(later.exists && later.isHittable) { app.swipeUp(velocity: 5000) }
        XCTAssertTrue(later.isHittable)
        later.tap()
        sleep(2)
        try shot("7-later")

        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(found.firstMatch.waitForExistence(timeout: 5), "back at what was found")
        found.element(boundBy: 1).tap()
        sleep(3)
        try shot("8-code")
        app.navigationBars.buttons.firstMatch.tap()
        sleep(1)
        app.buttons["tasks.close"].firstMatch.tap()
        XCTAssertTrue(app.buttons["chat.title"].waitForExistence(timeout: 5))
        sleep(1)
        try shot("9-chat")
    }
}
