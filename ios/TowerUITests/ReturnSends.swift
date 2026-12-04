import XCTest

/// Mac: Return sends what was typed and empties the field. TOWER_CHAT=<id>.
final class ReturnSends: XCTestCase {
    func testReturn() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let field = app.textViews.firstMatch.exists ? app.textViews.firstMatch : app.textFields.firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        field.click()
        let tag = String(Int.random(in: 1000...9999))
        field.typeText("one \(tag)")
        field.typeKey(.return, modifierFlags: .shift)
        field.typeText("two \(tag)")
        sleep(1)
        // Shift-Return can't be checked here: the app reads Shift from the hardware keyboard.
        field.typeKey(.return, modifierFlags: [])
        let sent = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS[c] %@", "two \(tag)")).firstMatch
        XCTAssertTrue(sent.waitForExistence(timeout: 10))
        XCTAssertEqual((field.value as? String) ?? "", "")
    }
}
