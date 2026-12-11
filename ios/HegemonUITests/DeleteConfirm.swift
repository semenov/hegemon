import XCTest

/// Opens a project's panel and presses Delete, without confirming: on iOS 26 the confirmation
/// is a popover, and it must point at the Delete button, not the panel's top edge. Needs
/// TOWER_PROJECT=<a project with no chat>; TOWER_SHOTS=<dir> saves the screenshot.
final class DeleteConfirm: XCTestCase {
    func testDeleteConfirm() throws {
        let env = ProcessInfo.processInfo.environment
        guard let name = env["TOWER_PROJECT"] else { throw XCTSkip("TOWER_PROJECT not set") }
        let app = XCUIApplication()
        app.launch()
        let all = app.buttons["list.all"]
        XCTAssertTrue(all.waitForExistence(timeout: 15))
        let row = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", name)).firstMatch
        sleep(2)
        if !row.exists { all.tap() }
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        row.press(forDuration: 1.0)
        app.buttons["About the project"].tap()
        let delete = app.buttons["project.delete"]
        XCTAssertTrue(delete.waitForExistence(timeout: 5))
        sleep(2) // the folder from the Mac
        delete.tap()
        let confirm = app.buttons.matching(NSPredicate(format: "label IN {'Move to Trash', 'Delete'} AND identifier != 'project.delete'")).firstMatch
        XCTAssertTrue(confirm.waitForExistence(timeout: 10))
        sleep(1)
        if let dir = env["TOWER_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("delete-confirm.png"))
        }
        // The popover hangs from the button: its Move to Trash sits above it, close by.
        XCTAssertLessThan(confirm.frame.maxY, delete.frame.minY)
        XCTAssertLessThan(delete.frame.minY - confirm.frame.maxY, 120)
    }
}
