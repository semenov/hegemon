import XCTest

/// Chats on Codex (backend/codex.go), with the stand-in model of docs/engines.md, "Codex, trying it".
/// testNewChat: TOWER_PROJECT=<a project without a chat>, picks a Codex model in the menu and sends a
/// message. testAsk: TOWER_CHAT=<a Codex chat that waits for a permission>, allows it, then opens the
/// limits and the session. testSwitch: TOWER_CHAT=<a Codex chat>, goes to Claude's Haiku in the menu and
/// back. TOWER_SHOTS=<dir> saves screenshots there.
final class CodexChat: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()

    private func open(_ chat: String) {
        app.launchArguments += ["-openChat", chat]
        app.launch()
    }

    private func shot(_ name: String) {
        sleep(1)
        if let dir = env["TOWER_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
        }
    }

    private func button(_ start: String) -> XCUIElement {
        app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", start)).firstMatch
    }

    private func openMenu() {
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        field.tap()
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default|GPT).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        pill.tap()
        sleep(1)
    }

    func testNewChat() throws {
        open("draft:" + (env["TOWER_PROJECT"] ?? ""))
        openMenu()
        shot("cx-menu")
        app.buttons["Codex"].firstMatch.tap()
        shot("cx-submenu")
        button("GPT-5.6 Sol").tap()
        XCTAssertTrue(button("GPT-5.6 Sol").waitForExistence(timeout: 5), "the pill didn't change")
        shot("cx-draft")
        let field = app.textFields["composer.field"]
        field.tap()
        field.typeText("Say pong")
        app.buttons["composer.send"].firstMatch.tap()
        let answer = app.textViews.matching(NSPredicate(format: "value CONTAINS 'Heard:'")).firstMatch
        XCTAssertTrue(answer.waitForExistence(timeout: 30), "no answer")
        shot("cx-answer")
    }

    func testAsk() throws {
        open(env["TOWER_CHAT"] ?? "")
        let allow = app.buttons["Allow"].firstMatch
        XCTAssertTrue(allow.waitForExistence(timeout: 15), "no card")
        shot("cx-ask")
        allow.tap()
        sleep(4)
        shot("cx-allowed")
        let ring = app.buttons.matching(NSPredicate(format: "label CONTAINS 'Codex limit'")).firstMatch
        XCTAssertTrue(ring.waitForExistence(timeout: 5), "the ring isn't Codex's")
        ring.tap()
        shot("cx-limits")
        XCTAssertTrue(app.descendants(matching: .any)["codex.limits"].exists)
    }

    /// In Russian: the session's panel, and the list's limits with Codex's own section.
    func testRussian() throws {
        app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        open(env["TOWER_CHAT"] ?? "")
        let name = app.buttons["chat.title"].firstMatch
        XCTAssertTrue(name.waitForExistence(timeout: 15))
        sleep(2)
        shot("cx-ru-chat")
        name.tap()
        shot("cx-ru-session")
        app.terminate()
        app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launch()
        let ring = app.buttons["list.limits"].firstMatch
        XCTAssertTrue(ring.waitForExistence(timeout: 15))
        ring.tap()
        shot("cx-ru-list")
    }

    func testSwitch() throws {
        open(env["TOWER_CHAT"] ?? "")
        openMenu()
        shot("cx-own-menu")
        app.buttons["Claude"].firstMatch.tap()
        sleep(1)
        button("Haiku").tap()
        XCTAssertTrue(app.buttons["Switch"].waitForExistence(timeout: 5))
        shot("cx-to-claude")
        app.buttons["Switch"].tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'Switched to'")).firstMatch.waitForExistence(timeout: 10))
        sleep(1)
        openMenu()
        app.buttons["Codex"].firstMatch.tap()
        sleep(1)
        button("GPT-5.6 Terra").tap()
        XCTAssertTrue(app.buttons["Switch"].waitForExistence(timeout: 5))
        shot("cx-to-codex")
        app.buttons["Switch"].tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'Switched to GPT-5.6 Terra'")).firstMatch.waitForExistence(timeout: 10))
        shot("cx-switched")
    }
}
