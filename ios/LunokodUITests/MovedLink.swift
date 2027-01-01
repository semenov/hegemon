import XCTest

/// A task moved to another chat (backend/focus.go): the link opens that chat, whose message says
/// where it came from. LUNOKOD_CHAT=<the chat it was moved from>, LUNOKOD_TO=<the other's name>,
/// LUNOKOD_SHOTS=<dir>.
final class MovedLink: XCTestCase {
    func testOpens() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let to = try XCTUnwrap(env["LUNOKOD_TO"])
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let link = app.buttons["notice.chat"].firstMatch
        XCTAssertTrue(link.waitForExistence(timeout: 15))
        sleep(1)
        link.tap()
        let bar = app.buttons.matching(NSPredicate(format: "label CONTAINS %@ AND identifier != 'notice.chat'", to)).firstMatch
        XCTAssertTrue(bar.waitForExistence(timeout: 10), "the other chat didn't open")
        let from = app.descendants(matching: .any)["message.from"].firstMatch
        XCTAssertTrue(from.waitForExistence(timeout: 10))
        for _ in 0..<8 where !from.isHittable { app.swipeDown() }
        sleep(1)
        if let dir = env["LUNOKOD_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("moved.png"))
        }
    }
}
