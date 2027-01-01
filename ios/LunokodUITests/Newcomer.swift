import XCTest

/// What only somebody new sees (docs/few-projects.md, Hints for somebody new), on a server staged by tools/person.sh and tied already.
/// LUNOKOD_CASE=empty|fresh|begun|one|many, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class Newcomer: XCTestCase {
    func testHints() throws {
        let env = ProcessInfo.processInfo.environment
        guard let name = env["LUNOKOD_CASE"] else { throw XCTSkip("LUNOKOD_CASE not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-startAtList", "YES"] + (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        func shot(_ n: String) { sleep(1); Tasks.shot(app, "new-" + name + "-" + n) }
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        XCTAssertTrue(app.buttons["list.new"].firstMatch.waitForExistence(timeout: 20))
        let row = app.buttons["row.flower-shop"], example = app.buttons["composer.example"].firstMatch
        if name != "empty" { XCTAssertTrue(row.waitForExistence(timeout: 10)) }
        sleep(2)
        if name == "begun" || name == "one" {
            row.tap()
            XCTAssertTrue(app.buttons["chat.title"].waitForExistence(timeout: 10))
            shot("chat")
            XCTAssertEqual(app.staticTexts.matching(identifier: "chat.firstTask").count, name == "begun" ? 1 : 0)
            return
        }
        if name == "fresh" { row.tap() } else { app.buttons["list.new"].firstMatch.tap() }
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        shot("draft")
        XCTAssertEqual(app.buttons["draft.repos"].exists, name == "many")
        XCTAssertEqual(example.exists, name != "many")
        XCTAssertEqual(app.buttons.matching(identifier: "composer.example").count, name == "many" ? 0 : 3)
        guard example.exists else { return }
        let line = field.frame.height
        example.tap()
        shot("taken")
        if name == "fresh" { XCTAssertGreaterThan(field.frame.height, line * 1.5, "the field didn't grow to two lines") }
        XCTAssertFalse(example.exists)
        XCTAssertGreaterThan((field.value as? String ?? "").count, 20)
        XCTAssertFalse(app.buttons["chat.title"].exists, "sent by itself")
    }
}
