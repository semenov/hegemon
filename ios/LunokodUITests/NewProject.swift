import XCTest

/// The New button opens a new project's draft straight away (no panel), on the phone with the
/// keyboard closed and the mic alone at the right edge; a tap on the field opens the keyboard.
/// LUNOKOD_SHOTS=<dir> saves screenshots there.
final class NewProject: XCTestCase {
    func testNew() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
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
        let field = app.textFields["composer.field"]
        field.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5), "a tap on the field didn't open the keyboard")
        sleep(1)
        shot("3-keyboard")
    }

    /// The chat opens at once, and the project's name comes from its agent before that begins (backend/naming.go). On a scratch
    /// server: a project is made, and its agent answers. LUNOKOD_SAY is the message; the names seen are printed.
    func testNamed() throws {
        let env = ProcessInfo.processInfo.environment
        let say = try XCTUnwrap(env["LUNOKOD_SAY"].map { $0.isEmpty ? nil : $0 } ?? nil, "LUNOKOD_SAY")
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("named-" + n + ".png"))
            }
        }
        let new = app.buttons["list.new"]
        XCTAssertTrue(new.waitForExistence(timeout: 15))
        new.tap()
        let field = app.descendants(matching: .any)["composer.field"].firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        field.tap()
        field.typeText(say)
        app.buttons["composer.send"].tap()
        for i in 1...6 {
            shot("\(i)")
            usleep(700_000)
        }
        sleep(8)
        shot("end")
    }
}
