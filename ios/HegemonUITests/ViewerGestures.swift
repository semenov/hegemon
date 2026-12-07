import XCTest

/// Drives the picture viewer with real touches, for recording: pull down and let go (the
/// viewer stays), then pull down to close it. Needs a chat whose first message has a picture:
///   TEST_RUNNER_TOWER_CHAT=<chat id> xcodebuild test ... -only-testing:HegemonUITests/ViewerGestures
final class ViewerGestures: XCTestCase {
    func testPullDown() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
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
}
