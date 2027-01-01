import XCTest

/// A queued message is taken back into the box, and the agent never hears of it (docs/chat-ui.md, Take back). A scratch server with a live
/// agent and its chat's id in LUNOKOD_CHAT; LUNOKOD_SHOTS for the pictures.
final class TakeBack: XCTestCase {
    @MainActor func testTakeBack() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("needs a scratch server") }
        let app = XCUIApplication()
        app.launchArguments = ["-directAsked", "YES", "-openChat", chat] + (env["LUNOKOD_RU"] == nil ? [] : ["-AppleLanguages", "(ru)"])
        app.launch()
        func shot(_ name: String) {
            guard let dir = env["LUNOKOD_SHOTS"] else { return }
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
        }
        let box = app.descendants(matching: .any)["composer.field"].firstMatch
        XCTAssertTrue(box.waitForExistence(timeout: 30))
        func say(_ s: String) {
            box.tap()
            box.typeText(s)
            app.buttons["composer.send"].firstMatch.tap()
        }
        say("Run the shell command: sleep 25. Then answer with one word, APPLE, and do whatever else I ask meanwhile.")
        sleep(8)
        say("Also say BANANA")
        let back = app.buttons["message.takeBack"].firstMatch
        XCTAssertTrue(back.waitForExistence(timeout: 10))
        shot("queued")
        back.tap()
        let there = NSPredicate(format: "value CONTAINS 'BANANA'")
        XCTAssertEqual(XCTWaiter.wait(for: [expectation(for: there, evaluatedWith: box)], timeout: 10), .completed)
        XCTAssertFalse(back.exists)
        shot("back")
        sleep(30)
        shot("after")
    }
}
