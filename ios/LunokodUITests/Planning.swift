import XCTest

/// The chat over all the projects: first in the list, opens a draft before its first message (and the chat after
/// it), and its panel has no Pin, Archive or Delete. LUNOKOD_SEND=<text> sends a first message.
/// LUNOKOD_SHOTS=<dir> saves screenshots there. `testLook`: before the first message or after it (cases many and hq of tools/person.sh), LUNOKOD_RU=1.
final class Planning: XCTestCase {
    func testLook() throws {
        let env = ProcessInfo.processInfo.environment
        guard let name = env["LUNOKOD_CASE"] else { throw XCTSkip("LUNOKOD_CASE not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-startAtList", "YES"] + (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        func shot(_ n: String) { sleep(1); Tasks.shot(app, name + "-planning-" + n) }
        let row = app.buttons["row.planning"]
        XCTAssertTrue(row.waitForExistence(timeout: 20))
        XCTAssertTrue(row.label.contains(env["LUNOKOD_RU"] != nil ? "Про все проекты" : "About all projects"), row.label)
        shot("list")
        row.tap()
        shot("open")
        guard name == "hq" else { return }
        app.buttons["tasks.open"].firstMatch.tap()
        XCTAssertTrue(app.buttons["tasks.close"].waitForExistence(timeout: 5))
        shot("tasks")
        app.buttons["tasks.close"].tap()
        app.buttons["chat.title"].firstMatch.tap()
        XCTAssertTrue(app.buttons["session.model"].waitForExistence(timeout: 5))
        shot("panel")
        XCTAssertFalse(app.buttons["session.delete"].exists)
        XCTAssertFalse(app.buttons["session.archive"].exists)
    }

    func testPlanning() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launch()
        func shot(_ n: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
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
        guard let text = env["LUNOKOD_SEND"] else { return }
        let field = app.textFields["composer.field"]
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
