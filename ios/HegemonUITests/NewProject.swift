import XCTest

/// The New button opens a new project's draft straight away (no panel), on the phone with the
/// keyboard closed and the mic alone at the right edge; a tap on the field opens the keyboard.
/// TOWER_SHOTS=<dir> saves screenshots there.
final class NewProject: XCTestCase {
    func testNew() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("new-" + n + ".png"))
            }
        }
        let new = app.buttons["list.new"]
        XCTAssertTrue(new.waitForExistence(timeout: 15))
        sleep(1)
        shot("1-list")
        new.tap()
        XCTAssertTrue(app.staticTexts["New project"].waitForExistence(timeout: 5))
        sleep(1)
        shot("2-draft")
        guard UIDevice.current.userInterfaceIdiom == .phone else { return }
        XCTAssertFalse(app.keyboards.firstMatch.exists, "the keyboard opened by itself")
        let field = app.textFields.firstMatch.exists ? app.textFields.firstMatch : app.textViews.firstMatch
        field.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5), "a tap on the field didn't open the keyboard")
        sleep(1)
        shot("3-keyboard")
    }
}
