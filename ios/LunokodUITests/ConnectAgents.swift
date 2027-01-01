import XCTest

/// Agents that aren't there or aren't signed in (Views/AgentSetup.swift), with `tools/stage-agents.sh <dir> "<agents>"`
/// (docs/testing.md). LUNOKOD_STAGE=<dir>, pictures go to its shots; LUNOKOD_LINK=<a pairing link>: tied anew; LUNOKOD_RU=1.
final class ConnectAgents: XCTestCase {
    private let app = XCUIApplication()
    private var env: [String: String] { ProcessInfo.processInfo.environment }
    private var ru: Bool { env["LUNOKOD_RU"] == "1" }
    private func shot(_ n: String) {
        usleep(700_000)
        try? FileManager.default.createDirectory(atPath: env["LUNOKOD_STAGE"]! + "/shots", withIntermediateDirectories: true)
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: env["LUNOKOD_STAGE"]! + "/shots/" + n + (ru ? "-ru" : "") + ".png"))
    }
    /// As if the person had finished in the browser (in), or refused there (no).
    private func mark(_ s: String) { FileManager.default.createFile(atPath: env["LUNOKOD_STAGE"]! + "/in/" + s, contents: nil) }
    private func unmark(_ s: String) { try? FileManager.default.removeItem(atPath: env["LUNOKOD_STAGE"]! + "/in/" + s) }
    private func el(_ id: String) -> XCUIElement { app.descendants(matching: .any)[id].firstMatch }
    private func wait(_ id: String, _ t: TimeInterval = 20, _ line: UInt = #line) { XCTAssertTrue(el(id).waitForExistence(timeout: t), id, line: line) }
    private func title(_ s: String, _ t: TimeInterval = 30, _ line: UInt = #line) {
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "identifier == 'connect.title' AND label == %@", s)).firstMatch.waitForExistence(timeout: t), s, line: line)
    }

    override func setUp() {
        continueAfterFailure = false
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        if let l = env["LUNOKOD_LINK"] { app.launchArguments += ["-pairLink", l, "-demoLaunch", "agents"] }
        if let o = env["LUNOKOD_OPEN"] { app.launchArguments += ["-openChat", o] } // draft:lunokod for testDraft
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
    }

    /// The first launch with codex and claude there, signed out: which subscription, a code, a refusal, again, ready.
    func testFirst() {
        wait("pick.Codex", 40)
        shot("pick")
        el("pick.Claude").tap()
        title(ru ? "Вход в Claude" : "Signing in to Claude")
        shot("elsewhere")
        el("connect.later").tap()
        el("pick.Codex").tap()
        wait("connect.code")
        shot("code")
        mark("codex.no")
        title(ru ? "Войти не получилось" : "The sign-in didn't work")
        shot("failed")
        el("connect.again").tap()
        wait("connect.code")
        mark("codex.in")
        wait("connect.done")
        shot("ready")
        el("connect.done").tap()
        wait("list.settings") // begins by itself
        XCTAssertFalse(el("launch.done").exists)
        shot("begins")
    }

    /// A message to Claude, signed out: the card in place of the field, then the chat goes on by itself.
    func testChat() {
        unmark("claude.in")
        wait("noagent", 40) // LUNOKOD_OPEN is the stage's chat
        shot("card")
        XCTAssertFalse(el("composer.field").exists, "the field is there too")
        el("noagent.go").tap()
        wait("connect.later")
        mark("claude.in") // in the terminal there
        wait("connect.done", 60)
        el("connect.done").tap()
        wait("composer.field")
        XCTAssertTrue(app.textViews.matching(NSPredicate(format: "value CONTAINS 'Heard'")).firstMatch.waitForExistence(timeout: 20), "it didn't go on")
        shot("goes-on")
    }

    /// The failed task's page, and a chat not begun yet.
    func testTask() {
        unmark("claude.in")
        let need = el("today." + (ru ? "Ждёт вас" : "Needs you"))
        if !need.waitForExistence(timeout: 8) { app.navigationBars.buttons.firstMatch.tap() } // the only project's chat opens by itself
        XCTAssertTrue(need.waitForExistence(timeout: 10))
        need.tap()
        let card = app.staticTexts["Поиск по чатам"].firstMatch
        XCTAssertTrue(card.waitForExistence(timeout: 20))
        shot("task-card")
        card.tap()
        wait("task.signin")
        shot("task")
        el("task.signin").tap()
        wait("connect.title")
    }

    /// With no agent there (the stage's agents are "") and LUNOKOD_OPEN=draft:lunokod.
    func testDraft() {
        wait("noagent", 30)
        shot("draft")
        el("noagent.go").tap()
        wait("pick.Claude")
    }

    /// The real installer of Codex, into the stage's own HOME, and its real page's code; nobody signs in.
    func testInstall() {
        wait("pick.Codex", 40)
        el("pick.Codex").tap()
        title(ru ? "Ставлю Codex" : "Installing Codex")
        shot("installing")
        wait("connect.code", 180)
        shot("real-code")
        el("connect.later").tap()
    }
}
