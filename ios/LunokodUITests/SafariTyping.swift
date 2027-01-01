import XCTest

/// The box where one writes in the iPhone's Safari, with the keyboard on the screen (docs/web-app.md, On a phone): the page of a scratch server, run by
/// tools/safari-typing.sh. LUNOKOD_PAGE=<the one-time link>, LUNOKOD_CHAT=<id>, LUNOKOD_SHOTS=<dir>.
final class SafariTyping: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let s = XCUIApplication(bundleIdentifier: "com.apple.mobilesafari")
    private var page: XCUIElement { s.webViews.firstMatch }
    private var field: XCUIElement { page.textViews.firstMatch }
    private var keys: XCUIElement { s.keyboards.firstMatch }

    private func shot(_ n: String) { try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: env["LUNOKOD_SHOTS"]! + "/typing-" + n + ".png")) }
    private func button(_ en: String, _ ru: String) -> XCUIElement { page.buttons.matching(NSPredicate(format: "label == %@ OR label == %@", en, ru)).firstMatch }
    /// The head is where it was, the box is over the keyboard.
    private func stands(_ n: String, _ head: CGRect, line: UInt = #line) {
        shot(n)
        let back = button("Back", "Назад").frame
        print("STANDS \(n): head \(back.minY) field \(field.frame) keys \(keys.exists ? keys.frame.minY : -1)")
        XCTAssertEqual(back.minY, head.minY, accuracy: 2, "the head has moved: " + n, line: line)
        if keys.exists { XCTAssertLessThan(field.frame.maxY, keys.frame.minY, n, line: line) }
    }

    func testTyping() throws {
        continueAfterFailure = true
        let link = env["LUNOKOD_PAGE"]!, chat = "#/chat/" + env["LUNOKOD_CHAT"]!
        s.launch()
        s.open(URL(string: link)!); sleep(3)
        shot("home")
        s.open(URL(string: link.components(separatedBy: "#")[0] + "?x" + chat)!)
        XCTAssertTrue(field.waitForExistence(timeout: 20), s.debugDescription)
        sleep(2)
        let head = button("Back", "Назад").frame
        shot("rest")
        XCTAssertTrue(button("Dictate", "Диктовать").exists)
        XCTAssertFalse(button("Send", "Отправить").exists, "an arrow with nothing to send")
        field.tap()
        XCTAssertTrue(keys.waitForExistence(timeout: 5)); sleep(1)
        stands("empty", head)
        XCTAssertTrue(button("Send", "Отправить").exists)
        field.typeText("Hello, a line that is long enough to go over to the second one"); sleep(1)
        stands("text", head)
        // The feed goes up and down under the keyboard, and it stays; a tap puts it away
        let feed = page.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.3))
        feed.press(forDuration: 0.05, thenDragTo: page.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.45))); sleep(1)
        stands("scrolled", head)
        XCTAssertTrue(keys.exists)
        page.coordinate(withNormalizedOffset: CGVector(dx: 0.985, dy: 0.25)).tap(); sleep(1)
        XCTAssertFalse(keys.exists, "a tap on the feed leaves the keyboard")
        stands("away", head)
        field.tap()
        XCTAssertTrue(keys.waitForExistence(timeout: 5)); sleep(1)
        stands("again", head)
        button("Send", "Отправить").tap(); sleep(2)
        XCTAssertFalse(keys.exists, "after sending the answer is to be seen")
        stands("sent", head)
    }
}
