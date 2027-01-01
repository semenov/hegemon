import XCTest

#if !targetEnvironment(macCatalyst) // notifications
/// Two computers, tied one after the other (`tools/two-computers.sh`, which answers what this asks for): a notification of either opens its chat or task
/// on it, drafts of projects with one name stay apart, one may be off, and one forgotten leaves the other.
final class SeveralComputers: XCTestCase {
    private let app = XCUIApplication()
    private let board = XCUIApplication(bundleIdentifier: "com.apple.springboard")
    private var dir: String { ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"]! }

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

    private var badge: XCUIElement { app.buttons["list.computer"].firstMatch }
    private func pick(_ name: String) -> XCUIElement { app.buttons["computers." + name].firstMatch }

    /// Forgets the computer on the screen, by the settings.
    private func forget() {
        app.buttons["list.settings"].firstMatch.tap()
        let forget = app.buttons["settings.forget"]
        XCTAssert(forget.waitForExistence(timeout: 10))
        for _ in 0..<8 where !forget.isHittable { app.swipeUp() }
        forget.tap()
        app.alerts.buttons.matching(NSPredicate(format: "label IN {'Forget', 'Забыть'}")).firstMatch.tap()
    }

    /// The menu under the computer's name: there and back; with one computer there's no button; the second one added by digits.
    func testMenu() throws {
        guard ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS") }
        continueAfterFailure = false
        app.launchArguments = ["-AppleLanguages", "(ru)", "-relay", ProcessInfo.processInfo.environment["LUNOKOD_RELAY"] ?? ""]
        app.launch()
        let allow = board.buttons["Allow"]
        if allow.waitForExistence(timeout: 4) { allow.tap() }
        on("backups", "the last one tied is on the screen")
        shot("menu-0")
        badge.tap()
        XCTAssert(pick("MacBook Pro").waitForExistence(timeout: 5))
        app.buttons["computers.close"].coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.95)).tap()
        XCTAssert(pick("MacBook Pro").waitForNonExistence(timeout: 5), "a tap beside it closes it")
        badge.tap()
        XCTAssert(pick("MacBook Pro").waitForExistence(timeout: 5)); pick("MacBook Pro").tap()
        on("notes", "the other one's list"); XCTAssertFalse(row("backups").exists)
        badge.tap()
        XCTAssert(says("Ждут вас: 1").waitForExistence(timeout: 10), "base waits for the user")
        shot("menu-1")
        ask("a-off"); sleep(1)
        shot("menu-off")
        pick("base").tap(); on("backups", "back")
        badge.tap()
        XCTAssert(says("Не в сети").waitForExistence(timeout: 30), "the one that's off says so")
        shot("menu-2")
        ask("a-on")
        XCTAssert(says("На связи").waitForExistence(timeout: 40) || says("Новых ответов").exists, "it's back")
        pick("base").tap()
        XCTAssert(pick("base").waitForNonExistence(timeout: 5))

        forget()
        on("notes", "the one that's left")
        XCTAssertFalse(badge.exists, "one computer: no button")
        shot("menu-one")
        app.buttons["list.settings"].firstMatch.tap()
        let add = app.buttons["settings.addComputer"]
        XCTAssert(add.waitForExistence(timeout: 10))
        for _ in 0..<8 where !add.isHittable { app.swipeUp() }
        shot("menu-settings")
        add.tap()
        let digits = app.digitsField()
        XCTAssert(digits.waitForExistence(timeout: 10))
        sleep(1); shot("menu-add")
        ask("code")
        digits.tap(); digits.typeText(try String(contentsOfFile: dir + "/code.txt", encoding: .utf8).filter(\.isNumber))
        app.buttons["pair.go"].tap()
        on("backups", "the new one is on the screen")
        sleep(1)
        XCTAssertFalse(digits.exists, "the panels are gone")
        XCTAssert(badge.isHittable)
        shot("menu-added")
        badge.tap()
        XCTAssert(pick("MacBook Pro").waitForExistence(timeout: 5), "the first one is still there"); pick("MacBook Pro").tap()
        on("notes", "and works")
        badge.tap(); app.buttons["computers.add"].tap()
        XCTAssert(app.buttons["pair.byHand"].waitForExistence(timeout: 10), "adding from the menu")
    }

    /// The iPad: the list and the chat side by side change together, and the chat that was open is there on the way back.
    func testWide() throws {
        guard ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS") }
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
        badge.tap()
        XCTAssert(pick("MacBook Pro").waitForExistence(timeout: 5)); sleep(1); shot("wide-menu")
        pick("MacBook Pro").tap()
        on("notes", "the first one's list"); XCTAssert(says("гибрид").waitForExistence(timeout: 15), "and the chat that was open")
        badge.tap(); pick("base").tap(); on("monitoring", "back")
        tapPush("push-a-task")
        XCTAssert(says("Починить звонок").waitForExistence(timeout: 15), "the first one's task")
        shot("wide-task")
    }

    func testTwo() throws {
        guard ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS") }
        continueAfterFailure = false
        app.launch()
        let allow = board.buttons["Allow"]
        if allow.waitForExistence(timeout: 4) { allow.tap() }
        on("backups", "the last one tied is on the screen")

        // A draft in this computer's project; the other has one of the same name.
        row("lunokod").tap()
        let field = app.textFields["composer.field"]
        XCTAssert(field.waitForExistence(timeout: 10))
        field.tap(); field.typeText("for base")
        back.tap(); on("backups", "back to the list")

        tapPush("push-a-chat") // city-bike's chat on the first computer
        XCTAssert(says("гибрид").waitForExistence(timeout: 15), "the chat of the other computer")
        shot("chat-on-a")
        back.tap(); on("notes", "its list"); XCTAssertFalse(row("backups").exists)
        shot("list-a")
        row("lunokod").tap()
        XCTAssert(field.waitForExistence(timeout: 10))
        XCTAssertFalse((field.value as? String ?? "").contains("for base"), "the other one's draft")

        tapPush("push-b-chat") // backups, with a chat of the first one open
        XCTAssert(says("30 дней").waitForExistence(timeout: 15), "back on the second")
        back.tap(); on("backups", "the second one's list")
        row("lunokod").tap()
        XCTAssert(field.waitForExistence(timeout: 10))
        XCTAssert((field.value as? String ?? "").contains("for base"), "its draft is there")
        back.tap(); on("backups", "the list")

        // The app started anew: on the same computer.
        app.terminate(); app.launch()
        on("backups", "the last one is remembered")

        ask("a-off")
        XCTAssertEqual(badge.value as? String, "base", "the one on the screen is connected with the other off")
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
        app.alerts.buttons.matching(NSPredicate(format: "label IN {'Forget', 'Забыть'}")).firstMatch.tap()
        on("backups", "one forgotten, the other is there")
        shot("after-forget")
        ask("devices")
    }
}
#endif
