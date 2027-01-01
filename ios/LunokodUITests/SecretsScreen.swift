import XCTest

/// The screen "Secrets" from a chat's panel: one added for the project, seen, copied, made everybody's, renamed, deleted.
/// LUNOKOD_CHAT=<a chat in a project of a scratch server>, LUNOKOD_SHOTS=<dir>. The simulator has no passcode, or any is typed.
final class SecretsScreen: XCTestCase {
    func testAll() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let made = "made-up-token-5678"
        let app = XCUIApplication()
        func any(_ id: String) -> XCUIElement { app.descendants(matching: .any)[id].firstMatch }
        func shot(_ name: String) {
            guard let dir = env["LUNOKOD_SHOTS"] else { return }
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
        }
        app.launchArguments = ["-openChat", chat, "-directAsked", "YES"]
        app.launch()
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        if springboard.buttons["Allow"].waitForExistence(timeout: 3) { springboard.buttons["Allow"].tap() }
        XCTAssertTrue(any("chat.title").waitForExistence(timeout: 15))
        any("chat.title").tap()
        XCTAssertTrue(any("session.secrets").waitForExistence(timeout: 5))
        sleep(1)
        shot("panel")
        any("session.secrets").tap()
        XCTAssertTrue(any("secrets.add").waitForExistence(timeout: 10))
        any("secrets.add").tap()
        let field = app.secureTextFields["secret.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        field.tap()
        field.typeText(made)
        app.textFields["newSecret.name"].tap()
        app.typeText("Test bot token")
        sleep(1)
        shot("new")
        any("newSecret.add").tap()

        let row = app.buttons["secrets.row.TEST_BOT_TOKEN"]
        XCTAssertTrue(row.waitForExistence(timeout: 10))
        sleep(1)
        row.tap()
        sleep(2)
        shot("lock")
        let code = springboard.secureTextFields.firstMatch
        if code.waitForExistence(timeout: 3) { code.typeText("1234\n") }
        XCTAssertTrue(any("secrets.value").waitForExistence(timeout: 10))
        XCTAssertEqual(any("secrets.value").label, made)
        any("secrets.copy").tap()
        sleep(1)
        shot("open")

        func choose(_ item: String, of name: String) {
            app.buttons["secrets.more." + name].tap()
            XCTAssertTrue(app.buttons[item].waitForExistence(timeout: 5), item)
            sleep(1)
            if item == "For all projects" { shot("menu") }
            app.buttons[item].tap()
            sleep(2)
        }
        choose("For all projects", of: "TEST_BOT_TOKEN")
        shot("shared")
        choose("Rename", of: "TEST_BOT_TOKEN")
        app.typeText("_2")
        app.alerts.buttons["Save"].tap()
        XCTAssertTrue(app.buttons["secrets.row.TEST_BOT_TOKEN_2"].waitForExistence(timeout: 10))
        choose("Only for this project", of: "TEST_BOT_TOKEN_2")
        choose("Delete", of: "TEST_BOT_TOKEN_2")
        shot("delete")
        app.buttons.matching(NSPredicate(format: "label == 'Delete'")).allElementsBoundByIndex.last { $0.isHittable }?.tap()
        XCTAssertTrue(app.buttons["secrets.row.TEST_BOT_TOKEN_2"].waitForNonExistence(timeout: 10))
    }
}
