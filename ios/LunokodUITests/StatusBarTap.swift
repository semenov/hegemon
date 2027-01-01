import XCTest

/// Taps the status bar in an open chat: it must stay where it is (the user: the jump to the first
/// message was never wanted). Needs LUNOKOD_CHAT=<id> of a chat longer than a screen.
final class StatusBarTap: XCTestCase {
    func testStays() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? ""]
        app.launch()
        sleep(4)
        let earlier = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Earlier conversation'")).firstMatch
        if earlier.isHittable { // the chat starts at the last compact: open the rest for a long chat
            earlier.tap()
            sleep(2)
            for _ in 0..<5 { app.swipeUp(velocity: .fast) }
            sleep(2)
        }
        // The place of an answer on the screen, not the whole picture: on the iPad the list is beside the chat,
        // and the light of a running task pulses there.
        let screen = app.frame
        let answers = app.textViews.allElementsBoundByIndex.map { ($0, $0.frame) }.filter { !$0.1.isEmpty }
        XCTAssertTrue(answers.contains { $0.1.minY < 0 }, "the chat isn't longer than a screen: nowhere to jump")
        let seen = answers.last { $0.1.intersects(screen) }
        let (answer, before) = try XCTUnwrap(seen, "no answer on the screen")
        app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: before.midX, dy: screen.height * 0.005)).tap()
        sleep(2)
        XCTAssertEqual(before.minY, answer.frame.minY, accuracy: 1, "the chat moved")
    }
}
