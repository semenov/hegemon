import XCTest

/// Text typed in a chat and not sent is there again after going back to the list and opening
/// the chat (`Drafts`). TEST_RUNNER_TOWER_CHAT=<id>, TEST_RUNNER_TOWER_PROJECT=<its name>.
final class DraftKeeps: XCTestCase {
    func testDraft() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["TOWER_CHAT"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let field = app.textFields.firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        sleep(2)
        field.tap()
        field.typeKey("a", modifierFlags: .command) // what an earlier run left
        field.typeText("half-written thought")
        shot("draft1")
        app.navigationBars.buttons.firstMatch.tap() // Back
        let row = app.descendants(matching: .any)["row." + (env["TOWER_PROJECT"] ?? "")]
        XCTAssertTrue(row.waitForExistence(timeout: 10))
        sleep(1)
        row.tap()
        XCTAssertTrue(app.textFields.firstMatch.waitForExistence(timeout: 10))
        sleep(2)
        shot("draft2")
        XCTAssertEqual(app.textFields.firstMatch.value as? String, "half-written thought")
    }
}
