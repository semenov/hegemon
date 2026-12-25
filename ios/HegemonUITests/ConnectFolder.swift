import XCTest

/// Projects from any folder, against tools/stage-places.sh (docs/testing.md): the first launch's step, the folders gone through from the
/// phone, one guarded, removing, a folder that was moved. The app has to be new (`simctl uninstall`).
/// TOWER_RELAY, TOWER_DIGITS, TOWER_SHOTS=<dir>/shots, TOWER_RU=1.
final class ConnectFolder: XCTestCase {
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

    func testAll() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = ["-relay", try XCTUnwrap(env["TOWER_RELAY"])] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let field = app.digitsField()
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        field.tap()
        field.typeText(try XCTUnwrap(env["TOWER_DIGITS"]))
        app.buttons["pair.go"].tap()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 6) { allow.tap() }
        XCTAssertTrue(app.buttons["launch.done"].waitForExistence(timeout: 20))
        sleep(4)
        tap("launch.done")

        // The first launch: the recent ones are ticked, the one of the summer isn't.
        XCTAssertTrue(app.buttons["place.flower-shop"].waitForExistence(timeout: 10))
        XCTAssertTrue(app.buttons["place.flower-shop"].isSelected)
        XCTAssertTrue(app.buttons["place.Диплом"].isSelected)
        XCTAssertFalse(app.buttons["place.old-site"].isSelected)
        shot("1-first")
        tap("launch.connect")
        XCTAssertTrue(app.buttons["list.new"].waitForExistence(timeout: 40))
        XCTAssertTrue(app.buttons["row.flower-shop"].waitForExistence(timeout: 10))
        XCTAssertTrue(app.buttons["row.Диплом"].exists)
        shot("2-list")

        // New, then a folder.
        tap("list.new")
        XCTAssertTrue(app.buttons["draft.connect"].waitForExistence(timeout: 10))
        shot("3-draft")
        tap("draft.connect")
        XCTAssertTrue(app.buttons["folder.work"].waitForExistence(timeout: 10))
        XCTAssertTrue(app.buttons["folder.old-site"].waitForExistence(timeout: 10))
        shot("4-start")
        tap("folder.Documents")
        XCTAssertTrue(app.buttons["guarded.open"].waitForExistence(timeout: 5))
        shot("5-guarded")
        tap("guarded.open")
        sleep(2)
        shot("6-asking") // with a server that takes its time over Documents
        XCTAssertTrue(app.buttons["folder.Letters"].waitForExistence(timeout: 30))
        shot("7-documents")
        tap("folders.back")
        tap("folder.Dev")
        XCTAssertTrue(app.staticTexts["folders.hint"].waitForExistence(timeout: 10))
        XCTAssertFalse(app.buttons["folders.connect"].exists)
        shot("8-dev")
        tap("folders.back")
        tap("folder.work")
        XCTAssertTrue(app.buttons["folder.api"].waitForExistence(timeout: 10))
        shot("9-work")
        tap("folder.api")
        XCTAssertTrue(app.buttons["folder.docs"].waitForExistence(timeout: 10))
        tap("folders.connect")
        XCTAssertTrue(app.staticTexts["api"].waitForExistence(timeout: 15))
        let about = app.buttons["draft.about"]
        XCTAssertTrue(about.waitForExistence(timeout: 10))
        shot("10-connected")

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

        // Its folder moved to another place under another name: found by hand.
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
        XCTAssertTrue(app.buttons["project.find"].waitForExistence(timeout: 10))
        shot("15-gone")
        tap("project.find")
        tap("folder.moved")
        tap("folder.backend")
        XCTAssertTrue(app.buttons["folder.docs"].waitForExistence(timeout: 10))
        shot("16-here")
        tap("folders.connect")
        XCTAssertTrue(app.buttons["project.find"].waitForNonExistence(timeout: 15))
        shot("17-found")
        tap("project.delete")
        let remove = app.buttons[ru ? "Убрать из списка" : "Remove from the list"]
        XCTAssertTrue(remove.waitForExistence(timeout: 5))
        remove.tap()
        XCTAssertTrue(app.buttons["row.api Магазина"].waitForNonExistence(timeout: 15))
    }
}
