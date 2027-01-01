import XCTest

/// The list of projects (with a chat or not): unfolds "Other projects", pins a project that has no
/// chat from its row's menu (it moves to Recent), opens its panel ("About the project"),
/// archives it from there, and searches. Needs LUNOKOD_PROJECT=<a project with no chat, not
/// pinned>; LUNOKOD_SHOTS=<dir> saves screenshots there.
final class ProjectList: XCTestCase {
    func testProjectList() throws {
        let env = ProcessInfo.processInfo.environment
        guard let name = env["LUNOKOD_PROJECT"] else { throw XCTSkip("LUNOKOD_PROJECT not set") }
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            sleep(1)
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("projects-" + n + ".png"))
            }
        }
        let all = app.buttons["list.all"]
        XCTAssertTrue(all.waitForExistence(timeout: 15))
        let row = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", name)).firstMatch
        sleep(2)
        if row.exists { all.tap(); sleep(1) } // unfolded from last time: fold it first
        XCTAssertFalse(row.exists, "folded under All projects")
        all.tap()
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        shot("1-all")

        // Pin it: it goes up into Recent, above "Other projects".
        row.press(forDuration: 1.0)
        let pin = app.buttons["Pin"]
        XCTAssertTrue(pin.waitForExistence(timeout: 5))
        shot("2-menu")
        pin.tap()
        sleep(2)
        XCTAssertLessThan(row.frame.minY, all.frame.minY, "pinned is in Recent")
        all.tap() // fold the rest: it stays
        sleep(1)
        XCTAssertTrue(row.exists)
        shot("3-pinned")

        // Its panel: the description, the folder, and Archive.
        row.press(forDuration: 1.0)
        app.buttons["About the project"].tap()
        let archive = app.buttons["project.archive"]
        XCTAssertTrue(archive.waitForExistence(timeout: 5))
        XCTAssertTrue(app.buttons["project.open"].exists)
        sleep(2) // the folder's size from the Mac
        shot("4-panel")
        archive.tap()
        XCTAssertTrue(archive.waitForNonExistence(timeout: 10))
        sleep(1)
        XCTAssertFalse(row.exists, "archived: out of Recent")
        let archived = app.buttons["list.archived"]
        archived.tap()
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        shot("5-archived")
        // Back as it was.
        row.press(forDuration: 1.0)
        app.buttons["Unarchive"].tap()
        sleep(1)

        // Search: names and descriptions, and a new project by name.
        app.buttons["list.search"].tap() // widens into the field, focused
        let search = app.textFields["list.query"]
        XCTAssertTrue(search.waitForExistence(timeout: 3))
        search.typeText("brand new")
        XCTAssertTrue(app.buttons.matching(NSPredicate(format: "label CONTAINS 'brand-new'")).firstMatch.waitForExistence(timeout: 5))
        shot("6-search")
    }
}
