import XCTest

/// Taps the status bar in an open chat: it must stay where it is (the user: the jump to the first
/// message was never wanted). Needs TOWER_CHAT=<id> of a chat longer than a screen.
final class StatusBarTap: XCTestCase {
    func testStays() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["TOWER_CHAT"] ?? ""]
        app.launch()
        sleep(4)
        let earlier = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Earlier conversation'")).firstMatch
        if earlier.isHittable { // the chat starts at the last compact: open the rest for a long chat
            earlier.tap()
            sleep(2)
            for _ in 0..<5 { app.swipeUp(velocity: .fast) }
            sleep(2)
        }
        let before = app.screenshot().pngRepresentation
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.005)).tap()
        sleep(2)
        XCTAssertEqual(before, app.screenshot().pngRepresentation, "the chat moved")
    }
}
