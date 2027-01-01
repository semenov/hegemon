import XCTest

/// Drives the picture viewer with real touches, for recording: pull down and let go (the
/// viewer stays), then pull down to close it. Needs a chat whose first message has a picture:
///   TEST_RUNNER_LUNOKOD_CHAT=<chat id> xcodebuild test ... -only-testing:LunokodUITests/ViewerGestures
final class ViewerGestures: XCTestCase {
    func testPullDown() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat, "-demoViewer", "YES"]
        app.launch()
        let close = app.buttons["viewer.close"]
        XCTAssertTrue(close.waitForExistence(timeout: 15))
        sleep(2)
        let mid = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
        // Pull a little, hold, let go: the viewer should stay and the button come back.
        mid.press(forDuration: 0.1, thenDragTo: mid.withOffset(CGVector(dx: 0, dy: 60)),
                  withVelocity: .slow, thenHoldForDuration: 1.5)
        sleep(2)
        XCTAssertTrue(close.exists)
        // Pull far and fast: it closes.
        mid.press(forDuration: 0.05, thenDragTo: mid.withOffset(CGVector(dx: 0, dy: 400)),
                  withVelocity: .fast, thenHoldForDuration: 0)
        sleep(2)
        XCTAssertFalse(close.exists)
    }

    /// Up closes it too: a short slow push doesn't, a long one and a short flick do.
    func testPushUp() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat, "-demoViewer", "YES"]
        let close = app.buttons["viewer.close"]
        for flick in [false, true] {
            app.launch()
            XCTAssertTrue(close.waitForExistence(timeout: 15))
            sleep(2)
            let mid = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
            if !flick {
                mid.press(forDuration: 0.1, thenDragTo: mid.withOffset(CGVector(dx: 0, dy: -60)),
                          withVelocity: .slow, thenHoldForDuration: 1)
                sleep(1)
                XCTAssertTrue(close.exists && close.isHittable, "a short push closed it")
                mid.press(forDuration: 0.1, thenDragTo: mid.withOffset(CGVector(dx: 0, dy: -260)),
                          withVelocity: .slow, thenHoldForDuration: 0.5)
            } else {
                mid.press(forDuration: 0.05, thenDragTo: mid.withOffset(CGVector(dx: 0, dy: -110)),
                          withVelocity: 1500, thenHoldForDuration: 0)
            }
            XCTAssertTrue(close.waitForNonExistence(timeout: 4), flick ? "the flick didn't close it" : "the push didn't close it")
        }
    }
}
