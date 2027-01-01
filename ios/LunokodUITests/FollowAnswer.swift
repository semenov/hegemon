import XCTest

/// The chat goes along with a long answer (ChatEnd, docs/chat-ui.md), without a server: the app writes one itself (-demoAnswer).
final class FollowAnswer: XCTestCase {
    @MainActor private func start(_ more: [String] = []) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = ["-demoAnswer", "text", "-demoAnswerLength", "9000", "-demoAnswerBefore", "10"] + more
        app.launch()
        XCTAssert(app.textFields["composer.field"].waitForExistence(timeout: 15))
        sleep(6)
        return app
    }

    @MainActor private func middle(_ name: String) throws -> Data {
        let shot = XCUIScreen.main.screenshot(), i = try XCTUnwrap(shot.image.cgImage), w = CGFloat(i.width), h = CGFloat(i.height)
        if let dir = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] { try shot.pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/follow-\(name).png")) }
        return try XCTUnwrap(UIImage(cgImage: XCTUnwrap(i.cropping(to: CGRect(x: w * 0.05, y: h * 0.25, width: w * 0.6, height: h * 0.4)))).pngData())
    }

    /// Scrolled up in the middle of it, the chat stays; the arrow takes it along again, and so does your own way back to the end.
    @MainActor func testReading() throws {
        let app = start()
        XCTAssertNotEqual(try middle("1"), try middle("2"), "it goes along")
        app.swipeDown(velocity: .fast)
        sleep(2)
        let was = try middle("3")
        sleep(2)
        XCTAssertEqual(was, try middle("4"), "what's read stays")
        app.buttons["chat.down"].tap()
        sleep(2)
        XCTAssertFalse(app.buttons["chat.down"].exists)
        let a = try middle("5")
        sleep(1)
        XCTAssertNotEqual(a, try middle("6"), "it goes along again")
        app.swipeDown(velocity: .slow)
        for _ in 0..<3 where app.buttons["chat.down"].exists { app.swipeUp(velocity: .fast) }
        sleep(2)
        let b = try middle("7")
        sleep(1)
        XCTAssertNotEqual(b, try middle("8"), "and after a way back by hand")
        XCTAssertFalse(app.buttons["chat.down"].exists)
    }

    /// The keyboard comes and goes meanwhile: the end stays over the field. The frames are in follow.csv.
    @MainActor func testKeyboard() throws {
        let app = start()
        app.textFields["composer.field"].tap()
        sleep(3)
        _ = try middle("keyboard")
        XCTAssertFalse(app.buttons["chat.down"].exists)
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.3)).tap() // hides it
        sleep(3)
        _ = try middle("no-keyboard")
        XCTAssertFalse(app.buttons["chat.down"].exists)
        sleep(22)
        _ = try middle("end")
    }
}
