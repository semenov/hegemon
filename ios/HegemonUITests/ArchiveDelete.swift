import XCTest

/// Archives a chat from its session panel (back in the list it's under "Archived", unfolded in
/// place), then opens it from there and asks to delete it: the confirmation names the folder that
/// would go to the Mac's Trash. Doesn't delete unless TOWER_DELETE=1. Needs TOWER_CHAT=<id>;
/// TOWER_SHOTS=<dir> saves screenshots there. iOS only (the name opens the panel).
final class ArchiveDelete: XCTestCase {
    func testArchiveDelete() throws {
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
        let title = app.buttons["chat.title"]
        XCTAssertTrue(title.waitForExistence(timeout: 15))
        title.tap()
        let archive = app.buttons["session.archive"]
        XCTAssertTrue(archive.waitForExistence(timeout: 5))
        shot("archive1-panel")
        archive.tap()

        // Back in the list, folded under "Archived".
        let folded = app.buttons["list.archived"]
        XCTAssertTrue(folded.waitForExistence(timeout: 10))
        shot("archive2-list")
        folded.tap()
        shot("archive3-unfolded")

        // Open it from there; the panel now offers Unarchive, and Delete asks first.
        app.cells.allElementsBoundByIndex.last?.tap()
        XCTAssertTrue(title.waitForExistence(timeout: 10))
        title.tap()
        XCTAssertTrue(app.buttons["session.archive"].waitForExistence(timeout: 5))
        XCTAssertEqual(app.buttons["session.archive"].label, "Unarchive")
        app.buttons["session.delete"].tap()
        let confirm = app.buttons.matching(NSPredicate(format: "label IN {'Move to Trash', 'Delete'} AND identifier != 'session.delete'")).firstMatch
        XCTAssertTrue(confirm.waitForExistence(timeout: 30))
        shot("archive4-confirm")
        if env["TOWER_DELETE"] != nil {
            confirm.tap()
            XCTAssertTrue(app.buttons["chat.title"].waitForNonExistence(timeout: 30))
            shot("archive5-deleted")
        }
    }
}
