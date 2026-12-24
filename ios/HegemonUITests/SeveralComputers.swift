import XCTest

#if !targetEnvironment(macCatalyst) // notifications
/// Two computers, tied one after the other (`tools/two-computers.sh`, which answers what this asks for): a notification of either opens its chat or task
/// on it, drafts of projects with one name stay apart, one may be off, and one forgotten leaves the other.
final class SeveralComputers: XCTestCase {
    private let app = XCUIApplication()
    private let board = XCUIApplication(bundleIdentifier: "com.apple.springboard")
    private var dir: String { ProcessInfo.processInfo.environment["TOWER_SHOTS"]! }

    private func shot(_ name: String) { try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/two-\(name).png")) }

    /// Asks the shell and waits until it has done it.
    private func ask(_ what: String) {
        let f = "\(dir)/ask-\(what)"
        FileManager.default.createFile(atPath: f, contents: nil)
        for _ in 0..<100 where FileManager.default.fileExists(atPath: f) { Thread.sleep(forTimeInterval: 0.2) }
        XCTAssertFalse(FileManager.default.fileExists(atPath: f), "nobody did \(what)")
    }

    private func tapPush(_ what: String) {
        ask(what)
        let note = board.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", what.hasPrefix("push-a") ? "From a" : "From b")).firstMatch
        XCTAssert(note.waitForExistence(timeout: 10), what)
        note.tap()
    }

    private func says(_ words: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", words, words)).firstMatch
    }
    private func row(_ name: String) -> XCUIElement { app.buttons["row." + name].firstMatch }
    private func on(_ project: String, _ why: String) { XCTAssert(row(project).waitForExistence(timeout: 15), why) }
    private var back: XCUIElement { app.navigationBars.buttons.element(boundBy: 0) }

    /// The iPad: the list and the chat side by side change together, and the chat that was open is there on the way back.
    func testWide() throws {
        guard ProcessInfo.processInfo.environment["TOWER_SHOTS"] != nil else { throw XCTSkip("TOWER_SHOTS") }
        continueAfterFailure = false
        app.launch()
        let allow = board.buttons["Allow"]
        if allow.waitForExistence(timeout: 4) { allow.tap() }
        on("backups", "the last one tied is on the screen")
        tapPush("push-a-chat")
        XCTAssert(says("гибрид").waitForExistence(timeout: 15), "the chat of the other computer"); on("notes", "its list beside it")
        shot("wide-a")
        tapPush("push-b-chat")
        XCTAssert(says("30 дней").waitForExistence(timeout: 15)); on("monitoring", "the second one's list")
        XCTAssertFalse(row("notes").exists)
        shot("wide-b")
        tapPush("push-a-task")
        XCTAssert(says("Починить звонок").waitForExistence(timeout: 15), "the first one's task")
        shot("wide-task")
    }

    func testTwo() throws {
        guard ProcessInfo.processInfo.environment["TOWER_SHOTS"] != nil else { throw XCTSkip("TOWER_SHOTS") }
        continueAfterFailure = false
        app.launch()
        let allow = board.buttons["Allow"]
        if allow.waitForExistence(timeout: 4) { allow.tap() }
        on("backups", "the last one tied is on the screen")

        // A draft in this computer's project; the other has one of the same name.
        row("hegemon").tap()
        let field = app.textFields["composer.field"]
        XCTAssert(field.waitForExistence(timeout: 10))
        field.tap(); field.typeText("for base")
        back.tap(); on("backups", "back to the list")

        tapPush("push-a-chat") // city-bike's chat on the first computer
        XCTAssert(says("гибрид").waitForExistence(timeout: 15), "the chat of the other computer")
        shot("chat-on-a")
        back.tap(); on("notes", "its list"); XCTAssertFalse(row("backups").exists)
        shot("list-a")
        row("hegemon").tap()
        XCTAssert(field.waitForExistence(timeout: 10))
        XCTAssertFalse((field.value as? String ?? "").contains("for base"), "the other one's draft")

        tapPush("push-b-chat") // backups, with a chat of the first one open
        XCTAssert(says("30 дней").waitForExistence(timeout: 15), "back on the second")
        back.tap(); on("backups", "the second one's list")
        row("hegemon").tap()
        XCTAssert(field.waitForExistence(timeout: 10))
        XCTAssert((field.value as? String ?? "").contains("for base"), "its draft is there")
        back.tap(); on("backups", "the list")

        // The app started anew: on the same computer.
        app.terminate(); app.launch()
        on("backups", "the last one is remembered")

        ask("a-off")
        XCTAssert(app.staticTexts["base"].waitForExistence(timeout: 10), "the one on the screen is connected with the other off")
        row("backups").tap()
        XCTAssert(field.waitForExistence(timeout: 10)); back.tap()
        ask("a-on")

        tapPush("push-a-task")
        XCTAssert(says("Починить звонок").waitForExistence(timeout: 15), "the first one's task")
        shot("task-on-a")
        app.buttons.element(boundBy: 0).tap()
        on("notes", "under it, the first one's list")

        app.buttons["list.settings"].tap()
        let forget = app.buttons["settings.forget"]
        XCTAssert(forget.waitForExistence(timeout: 10))
        for _ in 0..<8 where !forget.isHittable { app.swipeUp() }
        forget.tap()
        app.buttons.matching(NSPredicate(format: "label IN {'Forget', 'Забыть'}")).firstMatch.tap()
        on("backups", "one forgotten, the other is there")
        shot("after-forget")
        ask("devices")
    }
}
#endif
