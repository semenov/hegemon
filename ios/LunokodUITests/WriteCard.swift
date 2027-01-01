import XCTest

/// Opens the last Write card in the chat (its file, colored as code) and screenshots it.
/// LUNOKOD_SHOTS=<dir> saves the screenshot there.
final class WriteCard: XCTestCase {
    func testOpen() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let card = app.buttons.containing(NSPredicate(format: "label BEGINSWITH 'Write'")).firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 20), app.debugDescription)
        sleep(2)
        card.tap()
        sleep(1)
        let start = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.3))
        start.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.75)))
        sleep(2)
        if let dir = env["LUNOKOD_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("write.png"))
        }
    }
}
