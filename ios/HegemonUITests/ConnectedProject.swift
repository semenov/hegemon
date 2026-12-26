import XCTest

/// A project connected in a terminal (`hegemon add`), against tools/stage-places.sh (docs/testing.md): the app itself connects no
/// folders, but such a one has to work in it: its row, renaming, removing, a folder that was moved. The app has to be new
/// (`simctl uninstall`). TOWER_RELAY, TOWER_DIGITS, TOWER_SHOTS=<dir>/shots, TOWER_RU=1.
final class ConnectedProject: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var ru: Bool { env["TOWER_RU"] != nil }
    private var app: XCUIApplication!

    private func shot(_ n: String) {
        sleep(1)
        guard let dir = env["TOWER_SHOTS"] else { return }
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("places-" + n + (ru ? "-ru" : "") + ".png"))
    }

    private func tap(_ id: String, _ wait: TimeInterval = 10, line: UInt = #line) {
        let b = app.buttons[id].firstMatch
        XCTAssertTrue(b.waitForExistence(timeout: wait), id, line: line)
        for _ in 0..<5 where !b.isHittable { app.swipeUp() }
        b.tap()
    }

    private func pair() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = ["-relay", try XCTUnwrap(env["TOWER_RELAY"])] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let field = app.digitsField()
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        field.tap()
        for d in try XCTUnwrap(env["TOWER_DIGITS"]) { field.typeText(String(d)) } // at once, a busy Mac loses some
        app.buttons["pair.go"].tap()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 6) { allow.tap() }
        // No agent there: the first launch asks for one, and for nothing else.
        XCTAssertTrue(app.buttons["launch.done"].waitForExistence(timeout: 20))
        shot("1-first")
        tap("launch.done")
        XCTAssertTrue(app.buttons["list.new"].waitForExistence(timeout: 10))
        XCTAssertTrue(app.buttons["row.api"].waitForExistence(timeout: 10))
    }

    /// A folder made, renamed and deleted in the projects' folder past the app: the open list follows by itself.
    func testFolders() throws {
        try pair()
        let dir = try XCTUnwrap(env["TOWER_SHOTS"])
        func ask(_ what: String) throws { try "".write(toFile: dir + "/ask-" + what, atomically: true, encoding: .utf8) }
        let fresh = app.buttons["row.fresh"], newer = app.buttons["row.newer"]
        XCTAssertTrue(app.buttons["row.api"].waitForExistence(timeout: 10))
        let all = app.buttons["list.all"].firstMatch
        if all.exists { all.tap() }
        XCTAssertTrue(app.buttons["row.notes"].waitForExistence(timeout: 10))
        XCTAssertFalse(fresh.exists)
        shot("21-before")
        try ask("new")
        XCTAssertTrue(fresh.waitForExistence(timeout: 8))
        shot("22-new")
        try ask("rename")
        XCTAssertTrue(newer.waitForExistence(timeout: 8))
        XCTAssertFalse(fresh.exists)
        shot("23-renamed")
        try ask("delete")
        XCTAssertTrue(newer.waitForNonExistence(timeout: 8))
        shot("24-deleted")
    }

    func testAll() throws {
        try pair()
        shot("2-list")
        tap("list.new")
        let title = app.staticTexts[ru ? "Новый проект" : "New project"]
        XCTAssertTrue(title.waitForExistence(timeout: 10))
        shot("3-new")
        app.navigationBars.buttons.firstMatch.tap()
        tap("row.api")
        let about = app.buttons["draft.about"]
        XCTAssertTrue(about.waitForExistence(timeout: 10))

        // All about it, a free name, removing asks and says the folder stays.
        about.tap()
        XCTAssertTrue(app.buttons["project.delete"].waitForExistence(timeout: 5))
        sleep(2)
        shot("11-about")
        tap("project.delete")
        shot("12-remove")
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.05)).tap()
        sleep(1)
        if !app.buttons["project.rename"].exists { about.tap() }
        tap("project.rename")
        let name = app.alerts.textFields.firstMatch
        XCTAssertTrue(name.waitForExistence(timeout: 5))
        name.typeText(" Магазина")
        shot("13-rename")
        app.alerts.buttons[ru ? "Переименовать" : "Rename"].tap()
        XCTAssertTrue(app.buttons["row.api Магазина"].waitForExistence(timeout: 15))

        // Its folder moved to another place under another name: the app says what to do.
        guard let dir = env["TOWER_SHOTS"] else { return }
        try "".write(toFile: dir + "/ask-move", atomically: true, encoding: .utf8)
        sleep(2)
        app.terminate()
        app.launch()
        XCTAssertTrue(app.buttons["row.api Магазина"].waitForExistence(timeout: 20))
        sleep(3)
        shot("14-gone-row")
        tap("row.api Магазина")
        XCTAssertTrue(about.waitForExistence(timeout: 10))
        about.tap()
        let how = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'hegemon add'")).firstMatch
        XCTAssertTrue(how.waitForExistence(timeout: 10))
        shot("15-gone")
        try "".write(toFile: dir + "/ask-place", atomically: true, encoding: .utf8) // what it says, done in a terminal
        XCTAssertTrue(how.waitForNonExistence(timeout: 20))
        shot("17-found")
        tap("project.delete")
        let remove = app.buttons[ru ? "Убрать из списка" : "Remove from the list"]
        XCTAssertTrue(remove.waitForExistence(timeout: 5))
        remove.tap()
        XCTAssertTrue(app.buttons["row.api Магазина"].waitForNonExistence(timeout: 15))
    }
}
