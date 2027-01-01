import XCTest

/// A chat with tasks running in the background: the name's second line counts them, the
/// session panel lists them, and Stop ends one (its card then says "stopped"). Needs
/// LUNOKOD_CHAT=<id> with at least one task running; LUNOKOD_SHOTS=<dir> saves screenshots.
/// iOS only (the name opens the panel).
final class BackgroundStop: XCTestCase {
    func testBackgroundStop() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("bg-" + name + ".png"))
            }
        }
        let title = app.buttons["chat.title"]
        XCTAssertTrue(title.waitForExistence(timeout: 15))
        let counted = NSPredicate { _, _ in title.label.contains("in background") }
        wait(for: [XCTNSPredicateExpectation(predicate: counted, object: nil)], timeout: 30)
        shot("1-chat")
        title.tap()
        let stop = app.buttons.matching(identifier: "bg.stop")
        XCTAssertTrue(stop.firstMatch.waitForExistence(timeout: 5))
        let before = stop.count
        shot("2-panel")
        stop.firstMatch.tap()
        let fewer = NSPredicate { _, _ in stop.count < before }
        wait(for: [XCTNSPredicateExpectation(predicate: fewer, object: nil)], timeout: 15)
        shot("3-stopped")
        app.swipeDown(velocity: .fast) // the panel away
        sleep(2)
        shot("4-chat")
    }
}
