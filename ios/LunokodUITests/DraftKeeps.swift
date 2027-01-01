import XCTest

/// Text typed in a chat and not sent is there again after going back to the list (on the iPad: to
/// another chat) and opening the chat (`Drafts`). TEST_RUNNER_LUNOKOD_CHAT=<id>, TEST_RUNNER_LUNOKOD_PROJECT=<its name>.
final class DraftKeeps: XCTestCase {
    func testDraft() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        sleep(2)
        field.tap()
        field.typeKey("a", modifierFlags: .command) // what an earlier run left
        field.typeText("half-written thought")
        shot("draft1")
        let row = app.descendants(matching: .any)["row." + (env["LUNOKOD_PROJECT"] ?? "")]
        if UIDevice.current.userInterfaceIdiom == .pad { // the list is beside the chat: to another one and back
            app.buttons["row.planning"].tap()
            sleep(2)
            XCTAssertNotEqual(field.value as? String, "half-written thought", "the draft is in the other chat")
        } else {
            app.navigationBars.buttons.firstMatch.tap() // Back
        }
        XCTAssertTrue(row.waitForExistence(timeout: 10))
        sleep(1)
        row.tap()
        XCTAssertTrue(app.textFields["composer.field"].waitForExistence(timeout: 10))
        sleep(2)
        shot("draft2")
        XCTAssertEqual(app.textFields["composer.field"].value as? String, "half-written thought")
    }
}
