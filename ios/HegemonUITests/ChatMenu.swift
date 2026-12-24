import XCTest

/// Opens the chat's menu (context, limit, compact, start fresh) and starts a new session.
/// TOWER_SHOTS=<dir> saves screenshots there. iOS only: on the Mac the test's click doesn't reach
/// the pill in the chat's header (a real click does).
final class ChatMenu: XCTestCase {
    func testMenu() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        // The phone: the limit ring opens only the limits, the name the session; the Mac: one pill.
        // Right away, as the user did: the first tap once showed the whole session panel.
        XCTAssertTrue(app.buttons["chat.menu"].waitForExistence(timeout: 15))
        let title = app.buttons["chat.title"]
        let menu = title.exists ? title : app.buttons["chat.menu"]
        if title.exists {
            app.buttons["chat.menu"].tap()
            XCTAssertTrue(app.staticTexts["Claude usage"].waitForExistence(timeout: 5))
            XCTAssertFalse(app.buttons["session.compact"].exists)
            XCTAssertFalse(app.staticTexts["Context"].exists)
            shot("limits")
            app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.4)).tap() // above the panel
            XCTAssertTrue(app.staticTexts["Claude usage"].waitForNonExistence(timeout: 5))
            sleep(1)
        }
        shot("menu0")
        menu.tap()
        XCTAssertTrue(app.buttons["session.compact"].waitForExistence(timeout: 5))
        shot("menu1")
        if app.buttons["sheet.close"].exists { // the Mac: closes with its button
            app.buttons["sheet.close"].tap()
            XCTAssertTrue(app.buttons["session.compact"].waitForNonExistence(timeout: 5))
            shot("menu1closed")
            menu.tap()
            XCTAssertTrue(app.buttons["session.compact"].waitForExistence(timeout: 5))
        }
        if env["TOWER_NO_RESET"] != nil { return }
        app.buttons["session.reset"].tap()
        let confirm = app.buttons.matching(NSPredicate(format: "label == 'Start fresh' AND identifier != 'session.reset'")).firstMatch
        XCTAssertTrue(confirm.waitForExistence(timeout: 5))
        shot("menu2")
        confirm.tap()
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS 'New session'")).firstMatch.waitForExistence(timeout: 10))
        shot("menu3")
    }
}
