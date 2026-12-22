import XCTest

/// A task moved to another chat (backend/focus.go): the link opens that chat, whose message says
/// where it came from. TOWER_CHAT=<the chat it was moved from>, TOWER_TO=<the other's name>,
/// TOWER_SHOTS=<dir>.
final class MovedLink: XCTestCase {
    func testOpens() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let to = try XCTUnwrap(env["TOWER_TO"])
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
        if let dir = env["TOWER_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("moved.png"))
        }
    }
}
