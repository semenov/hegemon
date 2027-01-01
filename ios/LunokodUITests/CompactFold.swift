import XCTest

/// Scrolls a chat that was compacted to its top: the "Earlier conversation" row and the compact
/// card, unfolds the earlier history (nothing on screen should move), then opens the summary. Needs LUNOKOD_CHAT=<id>;
/// LUNOKOD_SHOTS=<dir> saves screenshots there.
final class CompactFold: XCTestCase {
    func testFold() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let earlier = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Earlier conversation'")).firstMatch
        sleep(4)
        for _ in 0..<12 where !earlier.isHittable { for _ in 0..<4 { app.swipeDown(velocity: 6000) } }
        XCTAssertTrue(earlier.isHittable)
        shot("fold1")
        sleep(2) // LUNOKOD_SHOTS + a recording: the frames around the tap show whether anything moves
        let folded = try ScreenRows.of(app)
        earlier.tap()
        sleep(2)
        shot("fold2")
        XCTAssertLessThanOrEqual(abs(ScreenRows.moved(folded, try ScreenRows.of(app))), 1, "Earlier conversation moved what was on screen, by pixels")
        XCTAssertFalse(earlier.exists)
        app.buttons["Show the summary"].firstMatch.tap()
        shot("fold3")
        // Then "Show earlier" above what's laid out: it too should leave the screen in place.
        let more = app.buttons["Show earlier"]
        for _ in 0..<30 where !more.isHittable { for _ in 0..<4 { app.swipeDown(velocity: 6000) } }
        XCTAssert(more.isHittable, "no Show earlier: the chat wants more than 120 items above the compact")
        sleep(3)
        shot("fold4")
        let above = try ScreenRows.of(app)
        more.tap()
        sleep(2)
        shot("fold5")
        XCTAssertLessThanOrEqual(abs(ScreenRows.moved(above, try ScreenRows.of(app))), 1, "Show earlier moved what was on screen, by pixels")
    }
}
