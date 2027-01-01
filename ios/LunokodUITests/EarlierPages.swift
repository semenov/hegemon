import XCTest

/// A long chat whose old part is in pages on the computer (docs/storage.md): "Earlier conversation", then "Show earlier" at the top again and
/// again, brings all of it. LUNOKOD_CHAT: such a chat; LUNOKOD_FIRST: words of one of its first messages; LUNOKOD_SHOTS.
final class EarlierPages: XCTestCase {
    @MainActor func testToTheBeginning() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", try XCTUnwrap(env["LUNOKOD_CHAT"])]
        app.launch()
        XCTAssert(app.textFields["composer.field"].waitForExistence(timeout: 20))
        sleep(2)
        let first = app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", try XCTUnwrap(env["LUNOKOD_FIRST"]))).firstMatch
        let folded = app.buttons.containing(NSPredicate(format: "label BEGINSWITH 'Earlier conversation'")).firstMatch, more = app.buttons["Show earlier"]
        func shot(_ name: String) throws {
            if let dir = env["LUNOKOD_SHOTS"] { try XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/\(name).png")) }
        }
        var taps = 0
        for _ in 0..<150 {
            if folded.exists && folded.isHittable {
                if taps < 3 { try shot("before-\(taps)") }
                folded.tap(); sleep(1); taps += 1
                if taps < 4 { try shot("after-\(taps)") }
            } else if more.exists && more.isHittable {
                more.tap()
            } else if !folded.exists && !more.exists { // nothing above any more
                break
            } else {
                for _ in 0..<4 { app.swipeDown(velocity: 8000) }
            }
        }
        for _ in 0..<12 where !(first.exists && first.isHittable) { app.swipeDown(velocity: 8000) }
        try shot("first")
        print("LOADED", taps, "times")
        XCTAssert(first.exists)
    }
}
