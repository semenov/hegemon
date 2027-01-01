import XCTest

/// A chat that compacted itself (backend/autocompact.go): it isn't folded, the last question keeps its buttons, the summary
/// opens on a tap. LUNOKOD_CHAT=<id> is a staged one (docs/testing.md); LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
/// testReal: LUNOKOD_CHAT is a real one with a question, about to compact itself (LUNOKOD_COMPACT_AT=20000): its reply is tapped in the
/// middle and answered after.
final class SelfCompact: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var ru: Bool { env["LUNOKOD_RU"] != nil }

    private func open() throws -> XCUIApplication {
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat] + (ru ? ["-AppleLanguages", "(ru)"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        return app
    }

    private func shot(_ app: XCUIApplication, _ n: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("compact-\(env["LUNOKOD_NAME"] ?? "")\(ru ? "ru-" : "")\(n).png"))
    }

    private func reply(_ app: XCUIApplication) -> XCUIElement {
        app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH 'reply.'")).firstMatch
    }

    func testStaged() throws {
        let app = try open()
        XCTAssertTrue(reply(app).waitForExistence(timeout: 20), "the question lost its buttons")
        sleep(1)
        shot(app, "1")
        XCTAssertFalse(app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Earlier conversation' OR label BEGINSWITH 'Раньше'")).firstMatch.exists, "the chat is folded")
        let summary = app.buttons[ru ? "Показать пересказ" : "Show the summary"]
        guard summary.exists else { return }
        summary.tap()
        sleep(2)
        shot(app, "2-summary")
        XCTAssertTrue(app.buttons[ru ? "Скрыть" : "Hide"].exists)
    }

    func testReal() throws {
        let app = try open()
        XCTAssertTrue(reply(app).waitForExistence(timeout: 20))
        let working = app.staticTexts.matching(NSPredicate(format: "label CONTAINS 'Compacting' OR label CONTAINS 'Сжимаю'")).firstMatch
        XCTAssertTrue(working.waitForExistence(timeout: 170), "it doesn't compact itself")
        XCTAssertTrue(reply(app).exists, "no buttons while it's compacted")
        shot(app, "3-during")
        reply(app).tap()
        sleep(1)
        shot(app, "4-held")
        XCTAssertTrue(app.descendants(matching: .any)["chat.compacted"].firstMatch.waitForExistence(timeout: 90))
        sleep(12)
        shot(app, "5-after")
    }
}
