import XCTest

/// Opens the chat's menu (context, limit, compact, start fresh) and starts a new session.
/// TOWER_SHOTS=<dir> saves screenshots there.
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
        let menu = app.buttons["chat.menu"]
        XCTAssertTrue(menu.waitForExistence(timeout: 15))
        sleep(2)
        shot("menu0")
        menu.tap()
        XCTAssertTrue(app.buttons["Compact"].waitForExistence(timeout: 5))
        shot("menu1")
        app.buttons["Start fresh"].tap()
        let confirm = app.buttons["Start fresh"].firstMatch
        XCTAssertTrue(confirm.waitForExistence(timeout: 5))
        shot("menu2")
        confirm.tap()
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS 'New session'")).firstMatch.waitForExistence(timeout: 10))
        shot("menu3")
    }
}
