import XCTest

/// What you read above stays where it is while new items come at the end (each one took the oldest of the 120 laid out away, and
/// all moved up by its height). LUNOKOD_CHAT: a chat with more than 120 items that gets new ones, for 40 s after the start.
final class ScrollStays: XCTestCase {
    @MainActor func testReading() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", try XCTUnwrap(env["LUNOKOD_CHAT"])] + (env["LUNOKOD_ARGS"] ?? "").split(separator: " ").map(String.init)
        app.launch()
        XCTAssert(app.textFields["composer.field"].waitForExistence(timeout: 15))
        sleep(2)
        let a = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.3)), b = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.75))
        for _ in 0..<2 { a.press(forDuration: 0.05, thenDragTo: b, withVelocity: .fast, thenHoldForDuration: 0.1) }
        sleep(2)
        // The middle of the screen, as a picture: the rows of a long chat aren't all in the accessibility tree.
        func middle() throws -> Data {
            let i = try XCTUnwrap(XCUIScreen.main.screenshot().image.cgImage), w = CGFloat(i.width), h = CGFloat(i.height)
            let part = try XCTUnwrap(i.cropping(to: CGRect(x: w * 0.05, y: h * 0.25, width: w * 0.6, height: h * 0.4)))
            return try XCTUnwrap(UIImage(cgImage: part).pngData())
        }
        let was = try middle()
        var moved = 0
        for n in 1...8 {
            sleep(2)
            let now = try middle()
            if now != was { moved += 1 }
            if let dir = env["LUNOKOD_SHOTS"] { try now.write(to: URL(fileURLWithPath: "\(dir)/stays-\(n).png")) }
        }
        for _ in 0..<8 where app.buttons["chat.down"].exists { app.swipeUp(velocity: 6000) } // as many as the new steps need
        sleep(2)
        if let dir = env["LUNOKOD_SHOTS"] { try XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/end.png")) }
        XCTAssertFalse(app.buttons["chat.down"].exists)
        print("MOVED", moved, "of 8")
        XCTAssertEqual(moved, 0)
    }

    /// "Show earlier" at the top adds above; what's on the screen stays. Two pictures to compare in LUNOKOD_SHOTS.
    @MainActor func testEarlier() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", try XCTUnwrap(env["LUNOKOD_CHAT"])]
        app.launch()
        XCTAssert(app.textFields["composer.field"].waitForExistence(timeout: 15))
        sleep(2)
        let more = app.buttons["Show earlier"]
        for _ in 0..<12 where !more.isHittable { for _ in 0..<4 { app.swipeDown(velocity: 6000) } }
        XCTAssert(more.isHittable)
        sleep(2)
        let dir = try XCTUnwrap(env["LUNOKOD_SHOTS"])
        try XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/earlier1.png"))
        more.tap()
        sleep(2)
        try XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/earlier2.png"))
    }
}
