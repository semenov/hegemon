import XCTest

/// Taps the first quick reply under the last answer (the list with arrows Claude ended it with)
/// and checks it went out as your message and the buttons are gone. LUNOKOD_CHAT=<a chat whose
/// last answer has them>; LUNOKOD_SHOTS=<dir> saves screenshots there.
final class QuickReply: XCTestCase {
    func testTap() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        // On a fresh install the question about notifications keeps the app from connecting.
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        let reply = app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH 'reply.'")).firstMatch
        XCTAssertTrue(reply.waitForExistence(timeout: 20), app.debugDescription)
        let text = String(reply.identifier.dropFirst("reply.".count))
        if let dir = env["LUNOKOD_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("reply-1.png"))
        }
        reply.tap()
        let said = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", text, text)).firstMatch // a bubble is no plain text
        XCTAssertTrue(said.waitForExistence(timeout: 5), "the reply isn't in the chat")
        sleep(1)
        XCTAssertFalse(reply.exists, "the buttons stayed")
        if let dir = env["LUNOKOD_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("reply-2.png"))
        }
    }
}
