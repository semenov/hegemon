import XCTest

/// The planning chat: first in the list, opens a draft before its first message (and the chat after
/// it), and its panel has no Pin, Archive or Delete. TOWER_SEND=<text> sends a first message.
/// TOWER_SHOTS=<dir> saves screenshots there.
final class Planning: XCTestCase {
    func testPlanning() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("planning-" + n + ".png"))
            }
        }
        let row = app.buttons["row.planning"]
        XCTAssertTrue(row.waitForExistence(timeout: 20))
        sleep(2)
        shot("1-list")
        row.tap()
        sleep(2)
        shot("2-open")
        guard let text = env["TOWER_SEND"] else { return }
        let field = app.textFields.firstMatch.exists ? app.textFields.firstMatch : app.textViews.firstMatch
        XCTAssertFalse(app.buttons["composer.send"].exists, "a draft from another chat (a new project's) is in the composer")
        field.tap()
        field.typeText(text)
        app.buttons["composer.send"].firstMatch.tap()
        XCTAssertTrue(app.buttons["chat.title"].waitForExistence(timeout: 20))
        sleep(8)
        shot("3-answer")
        app.buttons["chat.title"].firstMatch.tap()
        sleep(2)
        shot("4-panel")
        XCTAssertFalse(app.buttons["session.delete"].exists)
        XCTAssertFalse(app.buttons["session.archive"].exists)
    }
}
